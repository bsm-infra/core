package token

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/bsm-infra/core/errcode"
	"github.com/bsm-infra/core/vars"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	ID                   uint              `json:"id"`
	Identity             string            `json:"identity"`
	Extend               map[string]string `json:"extend"`
	Client               string            `json:"client"`
	Owner                any               `json:"owner"`
	Role                 string            `json:"role"`
	jwt.RegisteredClaims                   // v5版本新加的方法
}

type tokenJwt struct {
	SecretKey string
}

func New(secretKey string) *tokenJwt {
	return &tokenJwt{SecretKey: secretKey}
}

// 生成JWT
func (t *tokenJwt) GenerateJwt(id uint, identity, client, role string, owner any, extend map[string]string) (string, error) {
	keyLen := len(t.SecretKey)
	if !(keyLen == 16 || keyLen == 24 || keyLen == 32) {
		return "", errcode.ErrTokenSecretKey
	}

	now := time.Now()

	claims := Claims{
		ID:       id,
		Identity: identity,
		Client:   client,
		Extend:   extend,
		Owner:    owner,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(vars.JwtExpire)), // 过期时间24小时
			IssuedAt:  jwt.NewNumericDate(now),                     // 签发时间
			NotBefore: jwt.NewNumericDate(now),                     // 生效时间
		},
	}
	// 使用HS256签名算法
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString([]byte(t.SecretKey))
	if err != nil {
		return "", errcode.String(errcode.ErrTokenGenerate, err.Error())
	}
	return s, nil
}

// 解析JWT
// 同时校验签名算法（仅允许 HS256 系列），防止 alg confusion 攻击；
// 并对 token 为 nil、err 为 nil 等异常路径做了防护，避免 panic。
func (t *tokenJwt) ParseJwt(tokenstring string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenstring, &Claims{}, func(token *jwt.Token) (any, error) {
		// 仅允许 HS256，防止算法混淆（如降级为 none / 改用其他 HMAC 变体）
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(t.SecretKey), nil
	})
	if err != nil {
		return nil, errcode.String(errcode.ErrTokenParse, err.Error())
	}
	if token == nil || !token.Valid {
		return nil, errcode.ErrTokenParse
	}
	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errcode.ErrTokenParse
	}
	return claims, nil
}

// 验证JWT是否过期
func (t *tokenJwt) IsExpired(tokenstring string) (bool, error) {
	// 分割JWT的三个部分
	parts := strings.Split(tokenstring, ".")
	if len(parts) != 3 {
		return true, errcode.ErrTokenDataInvalid
	}

	// 解码Payload部分
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return true, errcode.String(errcode.ErrTokenBase64Decode, err.Error())
	}

	// 解析JSON
	var claims jwt.RegisteredClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return true, errcode.String(errcode.ErrTokenJsonDecode, err.Error())
	}

	// 检查过期时间；缺少 exp 声明时视为已过期，避免 nil 解引用 panic。
	if claims.ExpiresAt == nil {
		return true, nil
	}
	currentTime := time.Now().Unix()
	return claims.ExpiresAt.Unix() < currentTime, nil
}
