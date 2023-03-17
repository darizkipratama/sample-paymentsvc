package common

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io/ioutil"
	"log"
	"strconv"
)

const (
	keyFile       = "aes.key"
	encryptedFile = "aes.enc"
)

var cipherKey = []byte("ahsanbalance2023")

func readKey(filename string) ([]byte, error) {
	key, err := ioutil.ReadFile(filename)
	if err != nil {
		return key, err
	}
	block, _ := pem.Decode(key)
	return block.Bytes, nil
}

func createKey() []byte {
	genkey := make([]byte, 16)
	_, err := rand.Read(genkey)
	if err != nil {
		log.Fatalf("Failed to read new random key: %s", err)
	}
	return genkey
}

func saveKey(filename string, key []byte) {
	block := &pem.Block{
		Type:  "AES KEY",
		Bytes: key,
	}
	err := ioutil.WriteFile(filename, pem.EncodeToMemory(block), 0644)
	if err != nil {
		log.Fatalf("Failed in saving key to %s: %s", filename, err)
	}
}

func aesKey() []byte {
	file := fmt.Sprintf(keyFile)
	key, err := readKey(file)
	if err != nil {
		log.Println("Creating a new AES key")
		key = createKey()
		saveKey(file, key)
	}
	return key
}

func createCipher() cipher.Block {
	c, err := aes.NewCipher(aesKey())
	if err != nil {
		log.Fatalf("Failed to create the AES cipher: %s", err)
	}
	return c
}

func EncryBalance(input int) (result string, err error) {
	bytes := []byte(strconv.Itoa(input))

	blockCipher := createCipher()
	stream := cipher.NewCTR(blockCipher, cipherKey)
	stream.XORKeyStream(bytes, bytes)
	err = ioutil.WriteFile(fmt.Sprintf(encryptedFile), bytes, 0644)
	if err != nil {
		log.Fatalf("Writing encryption file: %s", err)
	} else {
		fmt.Printf("Message encrypted in file: %s\n\n", encryptedFile)
	}

	return string(bytes), err
}

func DecryBalance(encry string) (balance int, err error) {
	s := []byte(encry)
	blockCipher := createCipher()
	stream := cipher.NewCTR(blockCipher, cipherKey)
	stream.XORKeyStream(s, s)
	result, err := strconv.Atoi(string(s))
	return result, err
}
