package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func If(condition bool, trueValue, falseValue any) any {
	if condition {
		return trueValue
	}
	return falseValue
}

// FirstToUpper 将字符串的首字母转为大写，其余字符保持不变。
// 按 rune 处理，支持 UTF-8 多字节字符，不会截断字符。
func FirstToUpper(str string) string {
	if str == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(str)
	return string(unicode.ToUpper(r)) + str[size:]
}

func ParseParams(in map[string]string) map[string]any {
	out := make(map[string]any)
	for k, v := range in {
		fv, err := strconv.ParseFloat(v, 64)
		if err == nil {
			out[k] = fv
		} else {
			out[k] = v
		}
	}
	return out
}

// workspacePattern 工作区命名规则（包级编译一次，避免重复编译开销）
var workspacePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

func MustString(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if !workspacePattern.MatchString(value) {
		return "", fmt.Errorf("workspace must match %s", workspacePattern.String())
	}
	return value, nil
}
