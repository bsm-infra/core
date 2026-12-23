package middleware

import (
	"github.com/bsm-infra/core/env"
	"github.com/bsm-infra/core/vars"
	"github.com/gin-gonic/gin"
)

func Mode(app *gin.Engine) {
	// 设置gin模式
	if env.Runtime.Mode == vars.RUN_MODE_PROD {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
}
