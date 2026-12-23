package sql

import (
	"sort"
	"strings"
)

// escapeLikePattern 转义 LIKE 模式中的通配符与单引号，防止 SQL 注入和通配符注入。
// 使用 '!' 作为 ESCAPE 字符（MySQL / PostgreSQL / SQLite 均支持）。
func escapeLikePattern(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '!', '%', '_':
			b.WriteByte('!')
			b.WriteRune(r)
		case '\'':
			b.WriteString("''")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Like 生成 LIKE 片段。val 中的通配符与引号会被转义，配合 ESCAPE '!' 使用。
// key,value To like sql
func Like(key, val string) string {
	key = strings.TrimSpace(key)
	val = strings.TrimSpace(val)
	if key == "" || val == "" {
		return ""
	}
	return key + " LIKE '%" + escapeLikePattern(val) + "%' ESCAPE '!'"
}

// Likes 将 map 转为 AND 连接的 LIKE 条件，按 key 排序保证输出稳定。
func Likes(in map[string]string) string {
	keys := make([]string, 0, len(in))
	for key := range in {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var ar []string
	for _, key := range keys {
		sql := Like(key, in[key])
		if sql != "" {
			ar = append(ar, sql)
		}
	}

	if len(ar) == 0 {
		return ""
	}

	return strings.Join(ar, " AND ")
}
