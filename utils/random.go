package utils

import (
	cryptorand "crypto/rand"
	encodingbase64 "encoding/base64"
	"encoding/hex"
	"math/rand/v2"
)

const (
	charsetAlphanumeric = "0123456789AaBbCcDdEeFfGgHhIiJjKkLlMmNnOoPpQqRrSsTtUuVvWwXxYyZz"
	charsetLetters      = "AaBbCcDdEeFfGgHhIiJjKkLlMmNnOoPpQqRrSsTtUuVvWwXxYyZz"
	charsetUpper        = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	charsetDigits       = "0123456789"
)

// randomFromCharset 从给定字符集中生成长度为 l 的随机字符串。
// l <= 0 时返回空串。
func randomFromCharset(l int, charset string) string {
	if l <= 0 {
		return ""
	}
	bytes := []byte(charset)
	result := make([]byte, l)
	for i := range result {
		result[i] = bytes[rand.IntN(len(bytes))]
	}
	return string(result)
}

// RandomString 生成字母数字混合的随机字符串（基于 math/rand/v2，非密码学安全；
// 令牌、密码、密钥等安全敏感场景请使用 CryptoRandomHex / CryptoRandomBase64）。
func RandomString(l int) string {
	return randomFromCharset(l, charsetAlphanumeric)
}

// RandomPureString 生成纯字母的随机字符串（非密码学安全，安全场景请使用 CryptoRandom*）
func RandomPureString(l int) string {
	return randomFromCharset(l, charsetLetters)
}

// RandomPureUpString 生成纯大写字母的随机字符串（非密码学安全，安全场景请使用 CryptoRandom*）
func RandomPureUpString(l int) string {
	return randomFromCharset(l, charsetUpper)
}

// RandomNumber 生成纯数字字符串（非密码学安全，安全场景请使用 CryptoRandom*）
func RandomNumber(l int) string {
	return randomFromCharset(l, charsetDigits)
}

// CryptoRandomBytes 返回 n 个密码学安全的随机字节。
func CryptoRandomBytes(n int) ([]byte, error) {
	if n <= 0 {
		return nil, nil
	}
	b := make([]byte, n)
	if _, err := cryptorand.Read(b); err != nil {
		return nil, err
	}
	return b, nil
}

// CryptoRandomHex 生成 n 字节随机数据的十六进制字符串（长度为 2n）。
// 适合生成密钥、Token 等安全敏感场景。
func CryptoRandomHex(n int) (string, error) {
	b, err := CryptoRandomBytes(n)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CryptoRandomBase64 生成 n 字节随机数据的标准 Base64 编码字符串。
func CryptoRandomBase64(n int) (string, error) {
	b, err := CryptoRandomBytes(n)
	if err != nil {
		return "", err
	}
	return encodingbase64.StdEncoding.EncodeToString(b), nil
}
