// Package third 提供第三方平台（如微信）相关的工具函数。
package third

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
)

var (
	// ErrInvalidBlockSize 块大小不合法。
	ErrInvalidBlockSize = errors.New("invalid block size")
	// ErrInvalidPKCS7Data PKCS7 数据不合法。
	ErrInvalidPKCS7Data = errors.New("invalid PKCS7 data")
	// ErrInvalidPKCS7Padding PKCS7 填充校验失败。
	ErrInvalidPKCS7Padding = errors.New("invalid padding on input")
)

// WeChatDecrypt 解密微信加密数据（AES-128-CBC）。
// sessionKey / encryptedData / iv 均为 Base64 编码字符串。
func WeChatDecrypt(sessionKey, encryptedData, iv string) (string, error) {
	aesKey, err := base64.StdEncoding.DecodeString(sessionKey)
	if err != nil {
		return "", err
	}
	cipherText, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return "", err
	}
	ivBytes, err := base64.StdEncoding.DecodeString(iv)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", err
	}
	if len(ivBytes) != block.BlockSize() {
		return "", ErrInvalidBlockSize
	}
	if len(cipherText) == 0 || len(cipherText)%block.BlockSize() != 0 {
		return "", ErrInvalidPKCS7Data
	}
	mode := cipher.NewCBCDecrypter(block, ivBytes)
	mode.CryptBlocks(cipherText, cipherText)
	cipherText, err = WeChatPKCS7Unpad(cipherText, block.BlockSize())
	if err != nil {
		return "", err
	}

	return string(cipherText), nil
}

// WeChatPKCS7Unpad 去除 PKCS7 填充，返回填充前的数据。
func WeChatPKCS7Unpad(data []byte, blockSize int) ([]byte, error) {
	if blockSize <= 0 {
		return nil, ErrInvalidBlockSize
	}
	if len(data)%blockSize != 0 || len(data) == 0 {
		return nil, ErrInvalidPKCS7Data
	}
	c := data[len(data)-1]
	n := int(c)
	if n == 0 || n > blockSize || n > len(data) {
		return nil, ErrInvalidPKCS7Padding
	}
	for i := len(data) - n; i < len(data); i++ {
		if data[i] != c {
			return nil, ErrInvalidPKCS7Padding
		}
	}
	return data[:len(data)-n], nil
}

// WeChat_Decrypt 兼容旧的下划线命名。
// Deprecated: 使用 WeChatDecrypt 代替。
func WeChat_Decrypt(sessionKey, encryptedData, iv string) (string, error) {
	return WeChatDecrypt(sessionKey, encryptedData, iv)
}

// WeChat_Pkcs7Unpad 兼容旧的下划线命名。
// Deprecated: 使用 WeChatPKCS7Unpad 代替。
func WeChat_Pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	return WeChatPKCS7Unpad(data, blockSize)
}
