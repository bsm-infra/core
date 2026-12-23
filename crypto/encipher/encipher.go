package encipher

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"github.com/bsm-infra/core/errcode"
	"github.com/bsm-infra/core/types"
	"github.com/bsm-infra/core/vars"
)

var (
	certBytes    *types.CertFileBytes = nil
	JwtSecret    []byte
	JwtSecretLen int
)

func New(secret string) {
	JwtSecret = []byte(secret)
	// 密钥长度校验必须针对实际参与加密的密钥，而非 env 里的另一个值。
	JwtSecretLen = len(JwtSecret)
}

func GenerateTokenAes(id uint, identity, client, role string, owner any, extend map[string]string) (string, error) {
	if !(JwtSecretLen == 16 || JwtSecretLen == 24 || JwtSecretLen == 32) {
		return "", errcode.ErrTokenSecretKey
	}
	expireTime := time.Now().Add(vars.JwtExpire)
	claims := types.JwtClaims{
		ID:        id,
		Identity:  identity,
		Client:    client,
		Extend:    extend,
		Owner:     owner,
		Role:      role,
		ExpiresAt: expireTime.Unix(),
	}

	byte, err := json.Marshal(claims)
	if err != nil {
		return "", errcode.ErrTokenJsonEncode
	}

	token, err := AesEncryptCBC(byte)
	if err != nil {
		return "", err
	}
	return token, nil
}

func AesEncryptCBC(plan []byte) (string, error) {

	// 分组秘钥
	// NewCipher该函数限制了输入k的长度必须为16, 24或者32
	block, err := aes.NewCipher(JwtSecret)
	if err != nil {
		return "", errcode.ErrTokenSecretKey
	}
	// 获取秘钥块的长度
	blockSize := block.BlockSize()
	// 补全码
	plan = PKCS7Padding(plan, blockSize)
	// 加密模式
	blockMode := cipher.NewCBCEncrypter(block, JwtSecret[:blockSize])
	// 创建数组
	cryted := make([]byte, len(plan))
	// 加密
	blockMode.CryptBlocks(cryted, plan)
	return base64.StdEncoding.EncodeToString(cryted), nil
}

func AesDecryptCBC(cryted string) (b []byte, err error) {
	if !(JwtSecretLen == 16 || JwtSecretLen == 24 || JwtSecretLen == 32) {
		return nil, errcode.ErrTokenSecretKey
	}
	// 转成字节数组
	crytedByte, err := base64.StdEncoding.DecodeString(cryted)
	if err != nil {
		return nil, errcode.ErrTokenBase64Decode
	}
	// 分组秘钥
	block, err := aes.NewCipher(JwtSecret)
	if err != nil {
		return nil, errcode.ErrTokenSecretKey
	}
	// 获取秘钥块的长度
	blockSize := block.BlockSize()
	// 密文必须非空且为块大小的整数倍，否则 CryptBlocks 会 panic
	if len(crytedByte) == 0 || len(crytedByte)%blockSize != 0 {
		return nil, errcode.ErrTokenDataInvalid
	}
	// 加密模式
	blockMode := cipher.NewCBCDecrypter(block, JwtSecret[:blockSize])
	// 创建数组
	orig := make([]byte, len(crytedByte))
	// 解密
	blockMode.CryptBlocks(orig, crytedByte)
	// 去补全码
	orig = PKCS7UnPadding(orig, blockSize)
	if orig == nil {
		return nil, errcode.ErrTokenAuthParseFail
	}
	return orig, nil
}

// PKCS7Padding 使用PKCS7填充法对明文进行填充
func PKCS7Padding(ciphertext []byte, blocksize int) []byte {
	padding := blocksize - len(ciphertext)%blocksize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

// PKCS7UnPadding 去除PKCS7填充。
// 填充字节数必须在 [1, blocksize] 之间，且所有填充字节必须等于填充长度，
// 否则视为非法填充（例如密钥错误导致的乱码），返回 nil。
func PKCS7UnPadding(origData []byte, blocksize int) []byte {
	// 检查块大小是否有效
	if blocksize <= 0 {
		return nil
	}

	// 检查原始数据是否为空
	if len(origData) == 0 {
		return nil
	}

	// 检查数据长度是否为块大小的整数倍
	if len(origData)%blocksize != 0 {
		return nil
	}

	length := len(origData)
	// 获取填充字节数
	unpadding := int(origData[length-1])

	// 填充长度必须在 [1, blocksize] 范围内
	if unpadding < 1 || unpadding > blocksize {
		return nil
	}

	// 校验所有填充字节
	for i := length - unpadding; i < length; i++ {
		if int(origData[i]) != unpadding {
			return nil
		}
	}

	// 返回去除填充后的数据（允许明文为空）
	return origData[:length-unpadding]
}

func ParseTokenAes(token string) (*types.JwtClaims, error) {
	token = strings.TrimSpace(token)
	data, err := AesDecryptCBC(token)
	if err != nil {
		return nil, err
	}

	// 使用值类型接收，避免明文为 "null" 时得到 nil 指针导致后续解引用 panic
	var ac types.JwtClaims
	if err := json.Unmarshal(data, &ac); err != nil {
		return nil, errcode.ErrTokenAuthParseFail
	}
	// 明文必须是一个 JSON 对象（而非 null / 空内容）
	if len(data) == 0 || strings.TrimSpace(string(data)) == "null" || ac.ExpiresAt == 0 {
		return nil, errcode.ErrTokenAuthParseFail
	}

	expireTime := time.Now().Unix()
	if expireTime > ac.ExpiresAt {
		return nil, errcode.ErrTokenAuthExpire
	}

	return &ac, nil
}
