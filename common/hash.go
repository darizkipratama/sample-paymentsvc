package common

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"strconv"
)

var cipherKey string = "abc&1*~#^2^#s0^=)^^74b34"
var bytes = []byte{35, 46, 57, 24, 85, 35, 24, 74, 87, 35, 88, 98, 66, 32, 14, 05}

func encode(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}

func EncryBalance(input int) (result string, err error) {
	bytesInput := []byte(strconv.Itoa(input))

	blockCipher, _ := aes.NewCipher([]byte(cipherKey))
	cfb := cipher.NewCFBEncrypter(blockCipher, bytes)
	cipherText := make([]byte, len(bytesInput))
	cfb.XORKeyStream(cipherText, bytesInput)
	return encode(cipherText), nil
}

func decode(s string) []byte {
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return data
}

func DecryBalance(encry string) (balance int, err error) {
	block, err := aes.NewCipher([]byte(cipherKey))
	if err != nil {
		panic(err)
	}
	cipherText := decode(encry)
	cfb := cipher.NewCFBDecrypter(block, bytes)
	plainText := make([]byte, len(cipherText))
	cfb.XORKeyStream(plainText, cipherText)

	returnValue, _ := strconv.Atoi(string(plainText))
	return returnValue, nil
}
