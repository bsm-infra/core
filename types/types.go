// Package types 提供通用数据类型定义
// 包括分页、ID、身份标识等常用结构体
package types

// Empty 空结构体
type Empty struct {
}

// Paginate 分页参数
type Paginate struct {
	Offset int `form:"offset,default=0,range=[0:)"`  // 偏移量
	Size   int `form:"size,default=10,range=[1:50]"` // 每页大小
}

// ID ID结构体
type ID struct {
	ID uint `json:"id"` // ID字段
}

// Identity 身份标识结构体
type Identity struct {
	Identity string `json:"identity"` // 身份标识
}

// Ident ID和身份标识组合结构体
type Ident struct {
	ID       uint   `json:"id"`       // ID字段
	Identity string `json:"identity"` // 身份标识
}

// FetchRequest 获取请求结构体
type FetchRequest struct {
	Params    map[string]string `json:"params,optional"`     // 查询参数
	TimeRange string            `json:"time_range,optional"` // 时间范围
	Paginate                    // 分页参数
}
