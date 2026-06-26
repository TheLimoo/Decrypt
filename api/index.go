package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"Pantegnos/modules"
	_ "Pantegnos/modules/impl"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var (
	bot     *tgbotapi.BotAPI
	once    sync.Once
	initErr error
)

func initializeBot() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		initErr = fmt.Errorf("TELEGRAM_BOT_TOKEN environment variable is not set")
		return
	}

	bot, initErr = tgbotapi.NewBotAPI(token)
}

func Handler(w http.ResponseWriter, r *http.Request) {
	// Initialize bot lazily
	once.Do(initializeBot)

	if initErr != nil {
		log.Printf("Bot initialization failed: %v", initErr)
		// Return 200 to Telegram to prevent it from retrying failed requests repeatedly
		// but log the error so it shows up in Vercel logs.
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var update tgbotapi.Update
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		log.Printf("Could not decode update: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if update.Message != nil {
		handleMessage(update.Message)
	} else if update.CallbackQuery != nil {
		handleCallbackQuery(update.CallbackQuery)
	}

	w.WriteHeader(http.StatusOK)
}

func handleMessage(message *tgbotapi.Message) {
	if message.IsCommand() {
		handleCommand(message)
		return
	}

	if message.Document != nil {
		handleDocument(message)
		return
	}

	// Default welcome message for non-command, non-document messages
	msg := tgbotapi.NewMessage(message.Chat.ID, "Welcome to Limoo Decrypter Bot! 🔓\n\nPlease upload a supported VPN configuration file to decrypt it.")
	msg.ReplyMarkup = getHomeKeyboard()
	bot.Send(msg)
}

func handleCommand(message *tgbotapi.Message) {
	switch message.Command() {
	case "start":
		msg := tgbotapi.NewMessage(message.Chat.ID, "Welcome to Limoo Decrypter Bot! 🔓\n\nI can decrypt various VPN configuration formats like .slip, .nm, .hat, .happ, and .npvt.\n\nJust send me the file, and I'll do the rest!")
		msg.ReplyMarkup = getHomeKeyboard()
		bot.Send(msg)
	case "help":
		sendHelp(message.Chat.ID)
	default:
		msg := tgbotapi.NewMessage(message.Chat.ID, "I don't know that command.")
		bot.Send(msg)
	}
}

func handleCallbackQuery(query *tgbotapi.CallbackQuery) {
	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)

	switch query.Data {
	case "help":
		sendHelp(query.Message.Chat.ID)
	case "formats":
		sendFormats(query.Message.Chat.ID)
	case "home":
		msg := tgbotapi.NewMessage(query.Message.Chat.ID, "Limoo Decrypter Bot Home 🏠\n\nReady to decrypt your configs!")
		msg.ReplyMarkup = getHomeKeyboard()
		bot.Send(msg)
	}
}

func sendHelp(chatID int64) {
	text := "How to use Limoo Decrypter: ℹ️\n\n" +
		"1. Obtain an encrypted VPN config file (.slip, .nm, .hat, .happ, or .npvt).\n" +
		"2. Send the file to this bot.\n" +
		"3. The bot will automatically detect the format and decrypt it for you.\n\n" +
		"Note: Password-protected SlipNet bundles are not yet supported via the bot."
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = getBackKeyboard()
	bot.Send(msg)
}

func sendFormats(chatID int64) {
	text := "Supported Formats: 📂\n\n" +
		"• SlipNet (.slip)\n" +
		"• HA Tunnel Plus (.hat)\n" +
		"• NetMod (.nm)\n" +
		"• NapsternetV (.npvt)\n" +
		"• Happ Proxy (.happ)"
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = getBackKeyboard()
	bot.Send(msg)
}

func handleDocument(message *tgbotapi.Message) {
	doc := message.Document
	fileConfig := tgbotapi.FileConfig{FileID: doc.FileID}
	file, err := bot.GetFile(fileConfig)
	if err != nil {
		replyWithError(message.Chat.ID, fmt.Sprintf("Failed to get file info: %v", err))
		return
	}

	downloadURL := file.Link(bot.Token)
	resp, err := http.Get(downloadURL)
	if err != nil {
		replyWithError(message.Chat.ID, fmt.Sprintf("Failed to download file: %v", err))
		return
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		replyWithError(message.Chat.ID, fmt.Sprintf("Failed to read file content: %v", err))
		return
	}

	content := strings.TrimSpace(string(data))
	fileExt := filepath.Ext(doc.FileName)

	// Create a temporary file to satisfy some modules that read from disk
	tmpFile, err := os.CreateTemp("", "pantegnos-*"+fileExt)
	if err != nil {
		log.Printf("Error creating temp file: %v", err)
		replyWithError(message.Chat.ID, "System error: could not process file.")
		return
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Write(data)
	tmpFile.Close()

	var protocol, payload string
	var decrypted string
	moduleFound := false

	// Try matching by extension first
	for _, module := range modules.Registry {
		if module.Extension == fileExt {
			if strings.Contains(content, "://") {
				parts := strings.SplitN(content, "://", 2)
				protocol = parts[0]
				payload = parts[1]
			} else {
				protocol = ""
				payload = content
			}

			decrypted, err = module.Decrypt(protocol, payload, fileExt, tmpFile.Name())
			moduleFound = true
			break
		}
	}

	// If not found by extension, try protocol matching
	if !moduleFound && strings.Contains(content, "://") {
		parts := strings.SplitN(content, "://", 2)
		protocol = parts[0]
		payload = parts[1]

		for _, module := range modules.Registry {
			matchFound := false
			for _, protoPattern := range module.Proto {
				if strings.HasSuffix(protoPattern, "*") {
					prefix := strings.TrimSuffix(protoPattern, "*")
					if strings.HasPrefix(protocol, prefix) {
						matchFound = true
						break
					}
				} else if protocol == protoPattern {
					matchFound = true
					break
				}
			}

			if matchFound {
				decrypted, err = module.Decrypt(protocol, payload, fileExt, tmpFile.Name())
				moduleFound = true
				break
			}
		}
	}

	if !moduleFound {
		replyWithError(message.Chat.ID, "Unsupported file format or protocol.")
		return
	}

	if err != nil {
		replyWithError(message.Chat.ID, fmt.Sprintf("Decryption error: %v", err))
		return
	}

	finalMsg := fmt.Sprintf("Decrypted Config:\n\n%s\n\nlimoo decrypter", decrypted)
	// If message is too long, send as file
	if len(finalMsg) > 4000 {
		sendAsFile(message.Chat.ID, finalMsg, "decrypted_"+doc.FileName+".txt")
	} else {
		msg := tgbotapi.NewMessage(message.Chat.ID, finalMsg)
		bot.Send(msg)
	}
}

func replyWithError(chatID int64, errStr string) {
	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ Error: %s\n\nlimoo decrypter", errStr))
	bot.Send(msg)
}

func sendAsFile(chatID int64, content string, fileName string) {
	fileBytes := []byte(content)
	fileData := tgbotapi.FileBytes{
		Name:  fileName,
		Bytes: fileBytes,
	}
	doc := tgbotapi.NewDocument(chatID, fileData)
	doc.Caption = "Result was too long for a message. limoo decrypter"
	bot.Send(doc)
}

func getHomeKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Help ℹ️", "help"),
			tgbotapi.NewInlineKeyboardButtonData("Supported Formats 📂", "formats"),
		),
	)
}

func getBackKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Back to Home 🏠", "home"),
		),
	)
}
