package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
)

var (
	UKK_KEY_CIPHER = []byte("KEUEUXUWYEJDUEUE7383DJDU838CSDXN")
)

func Encode64String(content string) string {
	if len(content) > 0 {
		return base64.StdEncoding.EncodeToString([]byte(content))
	}
	return ""
}

func Decode64String(encoded string) (string, error) {
	if len(encoded) >= 4 {
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return "", err
		}
		return (string(decoded)), nil
	}
	return "", nil
}

// See alternate IV creation from ciphertext below
// var iv = []byte{35, 46, 57, 24, 85, 35, 24, 74, 87, 35, 88, 98, 66, 32, 14, 05}
func Encrypt(textString string) (string, error) {
	if len(textString) == 0 {
		return "", errors.New("textString cannot be empty")
	}
	text := []byte(textString)
	block, err := aes.NewCipher(UKK_KEY_CIPHER)
	if err != nil {
		return "", err
	}

	b := base64.StdEncoding.EncodeToString(text)
	ciphertext := make([]byte, aes.BlockSize+len(b))

	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(crand.Reader, iv); err != nil {
		return "", err
	}

	cfb := cipher.NewCFBEncrypter(block, iv)
	cfb.XORKeyStream(ciphertext[aes.BlockSize:], []byte(b))

	return string(ciphertext), nil
}

// [Decrypt description]
// @param {[type]} key  [description]
// @param {[type]} text []byte)       ([]byte, error [description]
func Decrypt(textString string) (string, error) {
	if len(textString) == 0 {
		return "", errors.New("textString cannot be empty")
	}
	text := []byte(textString)
	block, err := aes.NewCipher(UKK_KEY_CIPHER)
	if err != nil {
		return "", err
	}

	if len(text) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}

	iv := text[:aes.BlockSize]
	text = text[aes.BlockSize:]

	cfb := cipher.NewCFBDecrypter(block, iv)
	cfb.XORKeyStream(text, text)
	data, err := base64.StdEncoding.DecodeString(string(text))
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func HashSha256(data []byte) string {
	hash := sha256.Sum256(data)
	hashString := hex.EncodeToString(hash[:])
	return hashString
}
