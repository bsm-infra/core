package env

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/bsm-infra/core/types"
	"github.com/bsm-infra/core/utils"
)

// devDefaultJwtSecret 仅用于 dev 模式的默认开发密钥。
// 非 dev 环境未配置 BSM_JwtSecretKey 时留空，由 token 层返回密钥错误，避免生产使用公开弱密钥。
const devDefaultJwtSecret = "Cblocksmesh2022C"

var (
	Runtime   *types.RuntimeEnv = nil
	runtimeMu sync.Mutex
)

// get system env.
func NewEnv() *types.RuntimeEnv {
	runtimeMu.Lock()
	defer runtimeMu.Unlock()
	if Runtime != nil {
		return Runtime
	}

	mode := strings.ToLower(strings.TrimSpace(GetEnvDefault("BSM_RuntimeMode", "dev")))
	jwtSecret := os.Getenv("BSM_JwtSecretKey")
	if jwtSecret == "" && mode == "dev" {
		jwtSecret = devDefaultJwtSecret
	}

	rt := &types.RuntimeEnv{
		Workspace:    GetEnvDefault("BSM_Workspace", "default"),
		JwtSecretKey: jwtSecret,
		Mode:         mode,
		// 路径区分大小写（Linux），不能做 ToLower
		LicencePath: strings.TrimSpace(GetEnvDefault("BSM_Licence", "")),
	}

	if rt.Mode == "dev" {
		rt.Prefix = GetEnvDefault("BSM_Prefix", utils.GetCurrentPath())
	} else {
		rt.Prefix = GetEnvDefault("BSM_Prefix", "/usr/local/bsm")
	}

	if rt.LicencePath == "" {
		rt.LicencePath = filepath.Join(rt.Prefix, "etc")
	}

	Runtime = rt
	return Runtime
}

func GetEnvDefault(key string, def string) string {
	value := os.Getenv(key)
	if value == "" {
		return def
	}
	return value
}
