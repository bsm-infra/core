package vars

import "time"

var (
	// cache def value
	JwtExpire time.Duration = 1 * 24 * time.Hour

	// TokenRevocationChecker 会话吊销校验钩子（可选，默认 nil 零影响）。
	// 由需要"单会话/改密即失效"能力的服务在启动时注册（如 passport），
	// 所有鉴权入口（service.ParseMetaCtx / middleware.JwtAuth）在 JWT 签名校验通过后调用。
	// 返回非 nil error 即拒绝请求；Redis 不可用等降级策略由实现方自行决定（推荐 fail-open）。
	TokenRevocationChecker func(identity, token string) error
)
