package service

import (
	"context"

	"github.com/bsm-infra/core/crypto/token"
	"github.com/bsm-infra/core/env"
	"github.com/bsm-infra/core/errcode"
	"github.com/bsm-infra/core/utils"
	_vars "github.com/bsm-infra/core/vars"
	"google.golang.org/grpc/metadata"
)

// 解析Context中MetaData的数据
type ParseOptions struct {
	RoleValue        string // 判断角色的值
	MustPrivateAllow bool   // 是否只允许私有IP访问
}

func ParseMetaCtx(ctx context.Context, opts *ParseOptions) (*token.Claims, error) {
	// 解析metada中的信息并验证
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, errcode.ErrTokenAuthNotFound
	}

	var Authorizations []string = md.Get("authorization")
	if len(Authorizations) == 0 || Authorizations[0] == "" {
		return nil, errcode.ErrTokenAuthNotFound
	}

	claims, err := token.New(env.NewEnv().JwtSecretKey).ParseJwt(Authorizations[0])
	if err != nil {
		return nil, err
	}

	// 会话吊销校验：JWT 签名合法但已被吊销/被新会话替代时拒绝。
	if _vars.TokenRevocationChecker != nil {
		if err := _vars.TokenRevocationChecker(claims.Identity, Authorizations[0]); err != nil {
			return nil, err
		}
	}

	if opts != nil {
		if !checkRole(claims, "role", opts.RoleValue) {
			return nil, errcode.ErrPermissionDenied
		}
		if opts.MustPrivateAllow {
			if utils.IsPublicIP(claims.Client) {
				return nil, errcode.ErrPermissionDenied
			}
		}
	}

	return claims, nil

}

func checkRole(claims *token.Claims, roleKey, roleValue string) bool {
	if roleValue == "" {
		return true
	}
	// 优先匹配标准 Role 字段，兼容历史使用 Extend[roleKey] 存放角色的令牌
	if claims.Role == roleValue {
		return true
	}
	if claims.Extend != nil {
		if role, exists := claims.Extend[roleKey]; exists && role == roleValue {
			return true
		}
	}
	return false
}
