package impl

import (
	"Pantegnos/modules"
	"encoding/base64"
	"fmt"
	"strings"
)

const AesKey = "_netsyna_netmod_"

func init() {
	modules.Register(modules.Module{
		Name:      "NetMod VPN Client (V2Ray/SSH)",
		ApkAuthor: "https://play.google.com/store/apps/details?id=com.netmod.syna",
		Proto:     []string{"nm-*"},
		Extension: ".nm",
		Decrypt: func(proto, payload, extension, file string) (string, error) {
			ciphertext, err := base64.StdEncoding.DecodeString(payload)
			if err != nil {
				return "", fmt.Errorf("base64 decode error: %v", err)
			}

			plaintext, err := decryptAESECB(ciphertext, []byte(AesKey))
			if err != nil {
				return "", fmt.Errorf("decrypt error: %v", err)
			}

			decryptedString := proto + "://" + string(trimNullBytes(plaintext))
			return decryptedString, nil
		},
	})
}

func trimNullBytes(data []byte) []byte {
	return []byte(strings.TrimRight(string(data), "\x00"))
}
