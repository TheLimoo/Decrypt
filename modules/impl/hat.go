package impl

import (
	"bytes"
	"crypto/aes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"Pantegnos/modules"
)

const HatImportKey = "8515D40BD04D8C97"

func init() {
	modules.Register(modules.Module{
		Name:      "HA Tunnel Plus (HAT)",
		ApkAuthor: "https://play.google.com/store/apps/details?id=com.hatunnel.plusl",
		Proto:     []string{""},
		Extension: ".hat",
		Decrypt: func(proto, payload, extension, file string) (string, error) {
			ciphertext, err := base64.StdEncoding.DecodeString(payload)
			if err != nil {
				return "", fmt.Errorf("base64 decode error: %v", err)
			}

			hasher := sha1.New()
			hasher.Write([]byte(HatImportKey))
			derivedKey := hasher.Sum(nil)[:16]

			plaintext, err := decryptAESECB(ciphertext, derivedKey)
			if err != nil {
				return "", fmt.Errorf("decrypt error: %v", err)
			}

			unpaddedPlaintext, err := pkcs7Unpad(plaintext, aes.BlockSize)
			if err != nil {
				return "", fmt.Errorf("unpadding error: %v", err)
			}

			var prettyJSON bytes.Buffer
			if err := json.Indent(&prettyJSON, unpaddedPlaintext, "", "    "); err == nil {
				unpaddedPlaintext = prettyJSON.Bytes()
			}

			return string(unpaddedPlaintext), nil
		},
	})
}

func decryptAESECB(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(ciphertext)%block.BlockSize() != 0 {
		return nil, fmt.Errorf("ciphertext length not multiple of block size")
	}

	plaintext := make([]byte, len(ciphertext))
	bs := block.BlockSize()
	for start := 0; start < len(ciphertext); start += bs {
		block.Decrypt(plaintext[start:start+bs], ciphertext[start:start+bs])
	}
	return plaintext, nil
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty padding data")
	}
	if len(data)%blockSize != 0 {
		return nil, fmt.Errorf("data length is not a multiple of block size")
	}

	paddingLen := int(data[len(data)-1])
	if paddingLen >= 1 && paddingLen <= blockSize {
		valid := true
		for i := len(data) - paddingLen; i < len(data); i++ {
			if int(data[i]) != paddingLen {
				valid = false
				break
			}
		}
		if valid {
			return data[:len(data)-paddingLen], nil
		}
	}

	result := data
	for len(result) > 0 {
		lastByte := result[len(result)-1]
		if lastByte < 32 || lastByte == ' ' {
			result = result[:len(result)-1]
		} else {
			break
		}
	}
	return result, nil
}
