package service

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/bsm-infra/core/vars"
)

// NewCmd 处理命令行版本查询参数（-v/--version/--json）。
// 仅当匹配到已支持的参数时才输出版本并退出；未知参数不退出，交由业务自行处理。
func NewCmd() {
	if len(os.Args) <= 1 {
		return
	}
	if parseArgs(os.Args[1]) {
		os.Exit(0)
	}
}

func parseArgs(cmd string) bool {
	switch strings.ToLower(strings.TrimSpace(cmd)) {
	case "-v", "--v", "-version", "--version":
		versionCmd()
		return true
	case "--json":
		versionCmdJson()
		return true
	default:
		return false
	}
}

func versionCmd() {
	fmt.Printf("[Blocks Service: %s] Version: %s \n", vars.ServiceKey, vars.VERSION)
	fmt.Printf("[Blocks Service: %s] Compile: %s by %s build.\n", vars.ServiceKey, vars.GO_VERSION, vars.BUILD_TIME)
}

func versionCmdJson() {
	out, _ := json.Marshal(struct {
		Version   string `json:"version"`
		BuildTime string `json:"build_time"`
	}{Version: vars.VERSION, BuildTime: vars.BUILD_TIME})
	fmt.Println(string(out))
}
