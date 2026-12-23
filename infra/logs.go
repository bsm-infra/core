package infra

import (
	"encoding/json"

	"github.com/bsm-infra/core/utils"
)

// 操作日志类型（推荐使用的驼峰命名常量）。
const (
	LogTypeLogin    = "login"
	LogTypeLogout   = "logout"
	LogTypeRegister = "register"
	LogTypeUpdate   = "update"
	LogTypeDelete   = "delete"
	LogTypeQuery    = "query"
	LogTypeOther    = "other"
	LogTypeCreate   = "create"
)

// 旧式下划线命名变量，保留以兼容既有调用方；新代码请使用上面的 LogType* 常量。
// Deprecated: 使用 LogTypeLogin 等驼峰常量代替。
var (
	Type_Login    = LogTypeLogin
	Type_Logout   = LogTypeLogout
	Type_Register = LogTypeRegister
	Type_Update   = LogTypeUpdate
	Type_Delete   = LogTypeDelete
	Type_Query    = LogTypeQuery
	Type_Other    = LogTypeOther
	Type_Create   = LogTypeCreate
)

type LogItem struct {
	OpID   uint   `json:"op_id"`
	OpName string `json:"op_name"`
	OpType string `json:"op_type"`
	Text   string `json:"text"`
	Code   string `json:"code"`
	Level  uint   `json:"level"`
	Ip     string `json:"ip"`
	Module string `json:"module"`
	Encry  bool   `json:"encry"`
}

// PushLog 异步上报操作日志。忽略序列化与网络错误，失败不影响主流程。
func PushLog(endpoint string, data []*LogItem) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	go func() { _, _ = utils.HttpPost(endpoint, nil, jsonBytes) }()
}
