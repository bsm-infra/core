package infra

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Health 健康检查接口
func Health(ctx *gin.Context) {
	ctx.String(http.StatusOK, "ok")
}
