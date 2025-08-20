package sujok

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
	"log"
)

var (
	key = []byte("XIx/l//K8LGbpLWZDe5t2g==")
	iv  = []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0} //"1010101010101010"

)

// func main() {
// 	var plainText = "Abdelhakk Bakry Hassanien"
// 	encryptedData := AESEncrypt(plainText)
// 	println(encryptedData)
// 	decryptedText := AESDecrypt(encryptedData)
// 	fmt.Println(string(decryptedText))
// }

//AESEncrypt returns Base64 string of encryption
func AESEncrypt(src string) string {
	block, err := aes.NewCipher(key)
	if err != nil {
		fmt.Println("key error1", err)
	}
	if src == "" {
		// fmt.Println("plain content empty")
		return ""
	}
	ecb := cipher.NewCBCEncrypter(block, []byte(iv))
	content := []byte(src)
	content = pkcs5Padding(content, block.BlockSize())
	crypted := make([]byte, len(content))
	ecb.CryptBlocks(crypted, content)
	base64STR := bytesArrayToBase64Str(crypted)
	return base64STR
}

func AESDecrypt(Base64Str string) string {
	crypt := base64StrToBytesArray(Base64Str)
	block, err := aes.NewCipher(key)
	if err != nil {
		fmt.Println("key error1", err)
	}
	if len(crypt) == 0 {
		// fmt.Println("plain content empty")
		return ""
	}
	ecb := cipher.NewCBCDecrypter(block, []byte(iv))
	decrypted := make([]byte, len(crypt))
	ecb.CryptBlocks(decrypted, crypt)
	return string(pkcs5Trimming(decrypted))
}

func pkcs5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

func pkcs5Trimming(encrypt []byte) []byte {
	padding := encrypt[len(encrypt)-1]
	return encrypt[:len(encrypt)-int(padding)]
}

func base64StrToBytesArray(base64Str string) []byte {
	bytes, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		log.Fatal("error:", err)
	}
	return bytes
}

func bytesArrayToBase64Str(bytesArray []byte) string {
	base64Str := base64.StdEncoding.EncodeToString(bytesArray)
	return base64Str
}
