// Package infra 提供基础设施功能
// 包括统一响应处理、健康检查、日志等
package infra

import (
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/status"
)

var Response Reply

// Reply 统一响应结构体
type Reply struct {
	Code    int32  `json:"code"`    // 响应码
	Message string `json:"message"` // 响应消息
	Details any    `json:"details"` // 响应数据
	Timeseq int64  `json:"timeseq"` // 时间戳序列
}

// Success 返回成功响应
// ctx: Gin上下文
// data: 响应数据
//
// 注意：每次构造新的 Reply 值返回，不再修改共享的全局实例，
// 避免并发请求时的数据竞争与响应串扰。
func (reply *Reply) Success(ctx *gin.Context, data any) {
	r := Reply{
		Code:    0,
		Message: "",
		Timeseq: time.Now().UnixMilli(),
	}
	if data == nil {
		r.Details = ""
	} else {
		r.Details = data
	}
	ctx.JSON(200, r)
}

// Error 返回错误响应
// ctx: Gin上下文
// err: 错误对象
//
// 与 Success 同样按请求构造独立值，不写共享全局实例。
func (reply *Reply) Error(ctx *gin.Context, err error) {
	r := Reply{
		Code:    500,
		Details: "",
		Message: "Internal Server Error",
		Timeseq: time.Now().UnixMilli(),
	}
	if err != nil {
		r.Message = err.Error()
		if e, ok := status.FromError(err); ok {
			r.Code = int32(e.Code())
			r.Message = e.Message()
		}
	}
	ctx.JSON(200, r)
}
