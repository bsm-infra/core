package rsa

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
)

// RSA生成公私密钥
func RSAGenKey(bits int) (pub string, pri string, ok bool) {
	if bits%1024 != 0 {
		return
	}
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return
	}
	privateStream := x509.MarshalPKCS1PrivateKey(privateKey)
	block1 := pem.Block{Type: "private key", Bytes: privateStream}
	pri = string(pem.EncodeToMemory(&block1))
	publicKey := privateKey.PublicKey
	publicStream, err := x509.MarshalPKIXPublicKey(&publicKey)
	if err != nil {
		return
	}
	block2 := pem.Block{Type: "public key", Bytes: publicStream}
	pub = string(pem.EncodeToMemory(&block2))
	ok = true
	return
}

// RSA加密
func Encrypt(pubkey, data string) string {
	block, _ := pem.Decode([]byte(pubkey))
	if block == nil {
		return ""
	}
	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return ""
	}
	pub, ok := pubInterface.(*rsa.PublicKey)
	if !ok {
		return ""
	}
	res, err := rsa.EncryptPKCS1v15(rand.Reader, pub, []byte(data))
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(res)
}

// parseRSAPublicKey 解析 RSA 公钥，支持 PEM（PKIX PUBLIC KEY / PKCS1）与裸 DER。
func parseRSAPublicKey(publicKey []byte) (*rsa.PublicKey, error) {
	if block, _ := pem.Decode(publicKey); block != nil {
		publicKey = block.Bytes
	}
	if pub, err := x509.ParsePKIXPublicKey(publicKey); err == nil {
		rsaPub, ok := pub.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("not a valid RSA public key")
		}
		return rsaPub, nil
	}
	// 兼容 PKCS1 格式公钥
	if rsaPub, err := x509.ParsePKCS1PublicKey(publicKey); err == nil {
		return rsaPub, nil
	}
	return nil, errors.New("not a valid RSA public key")
}

// EncryptWithPublicKey 使用 RSA-OAEP(SHA-256) 加密。
// publicKeyPEM 可为 PEM 编码（PKIX / PKCS1）或裸 DER 字节。
func EncryptWithPublicKey(publicKeyPEM string, plaintext string) (string, error) {
	rsaPub, err := parseRSAPublicKey([]byte(publicKeyPEM))
	if err != nil {
		return "", err
	}
	// 将字符串转换为字节数组
	message := []byte(plaintext)
	// 使用OAEP填充和SHA-256哈希函数进行加密
	label := []byte("") // OAEP label, 可以根据需要设置
	hash := sha256.New()
	ciphertext, err := rsa.EncryptOAEP(hash, rand.Reader, rsaPub, message, label)
	if err != nil {
		return "", err
	}
	// 将密文编码为base64字符串
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptWithPrivateKey 使用 RSA-OAEP(SHA-256) 解密（与 EncryptWithPublicKey 配对）。
// privateKeyPEM 可为 PEM 编码（PKCS1 / PKCS8）或裸 DER 字节。
func DecryptWithPrivateKey(privateKeyPEM string, ciphertext string) (string, error) {
	raw := []byte(privateKeyPEM)
	if block, _ := pem.Decode(raw); block != nil {
		raw = block.Bytes
	}
	priv, err := x509.ParsePKCS1PrivateKey(raw)
	if err != nil {
		parsed, err2 := x509.ParsePKCS8PrivateKey(raw)
		if err2 != nil {
			return "", err
		}
		rsaPriv, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return "", errors.New("not a valid RSA private key")
		}
		priv = rsaPriv
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	plain, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, data, []byte(""))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// RSA解密
func Decrypt(prikey, data string) string {
	if len(data) < 4 {
		return ""
	}
	ciphertext, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return ""
	}
	block, _ := pem.Decode([]byte(prikey))
	if block == nil {
		return ""
	}
	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return ""
	}
	text, err := rsa.DecryptPKCS1v15(rand.Reader, priv, ciphertext)
	if err != nil {
		return ""
	}
	return string(text)
}
