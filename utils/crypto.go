package utils

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

// Md5 .
func Md5(src string) string {
	has := md5.Sum([]byte(src))
	return hex.EncodeToString(has[:])
}

func Sha256(src, privateKey string) string {
	s := []byte(src)
	key := []byte(privateKey)
	m := hmac.New(sha256.New, key)
	m.Write(s)
	return hex.EncodeToString(m.Sum(nil))
}

func BcryptHash(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(hash), err
}

func BcryptVerify(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
