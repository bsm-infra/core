// Package conf 提供配置管理功能
// 支持YAML配置文件加载、环境变量替换、配置验证等
package conf

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"math/rand/v2"

	"github.com/bsm-infra/core/env"
	"github.com/bsm-infra/core/printer"
	"github.com/bsm-infra/core/utils"
	"github.com/bsm-infra/core/vars"
	yaml "gopkg.in/yaml.v3"
)

// New 加载配置文件
// srvKey: 服务键名
// cfg: 配置结构体指针
func New(srvKey string, cfg any) {
	env.NewEnv()

	// 设置服务键
	vars.ServiceKey = srvKey

	// 获取主机名
	vars.HostName, _ = os.Hostname()

	// 构造配置文件路径，输出配置文件信息
	cfp := fmt.Sprintf("%s_%s.yaml", strings.ToLower(srvKey), env.Runtime.Mode)
	cfp = filepath.Join(env.Runtime.Prefix, "etc", cfp)

	// 配置文件不存在则读取Workspace配置文件
	if !utils.PathExists(cfp) {
		printer.Info("[BSM - %s] Config File: %s Not Found, Read Workspace Public Config File...", srvKey, cfp)
		cfp = fmt.Sprintf("workspace_%s_%s.yaml", strings.ToLower(env.Runtime.Workspace), env.Runtime.Mode)
		cfp = filepath.Join(env.Runtime.Prefix, "etc", cfp)
	}

	printer.Info("[BSM - %s] Config File: %s", srvKey, cfp)
	printer.Info("[BSM - %s] Check Configure ...", vars.ServiceKey)

	// 读取配置文件内容
	yamlFile, err := os.ReadFile(cfp)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	// 替换环境变量：仅替换已定义的环境变量，未定义的 $VAR / ${VAR} 原样保留，
	// 避免 bcrypt 哈希（$2a$10$...）、密码、DSN 中的 $ 被误替换为空串。
	yamlString := expandEnvKeepMissing(string(yamlFile))

	// 解析为 YAML 节点，校验顶层 Service 字段存在后再解码到配置结构体
	var root yaml.Node
	if err = yaml.Unmarshal([]byte(yamlString), &root); err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	if !yamlHasTopKey(&root, "Service") {
		log.Fatalln("ERROR: Service Not Nil", cfp)
	}
	if err = root.Decode(cfg); err != nil {
		log.Fatalf("ERROR: %v", err)
	}
}

// yamlHasTopKey 判断 YAML 文档顶层映射是否包含指定 key。
func yamlHasTopKey(root *yaml.Node, key string) bool {
	if root == nil {
		return false
	}
	node := root
	if node.Kind == yaml.DocumentNode {
		if len(node.Content) == 0 {
			return false
		}
		node = node.Content[0]
	}
	if node.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return true
		}
	}
	return false
}

// expandEnvKeepMissing 展开 $VAR / ${VAR} 形式的环境变量；
// 仅当变量在环境中存在时才替换，否则保留原始文本。
func expandEnvKeepMissing(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '$' {
			b.WriteByte(s[i])
			i++
			continue
		}
		// ${NAME}
		if i+1 < len(s) && s[i+1] == '{' {
			if end := strings.IndexByte(s[i+2:], '}'); end >= 0 {
				name := s[i+2 : i+2+end]
				raw := s[i : i+2+end+1]
				if name != "" {
					if v, ok := os.LookupEnv(name); ok {
						b.WriteString(v)
						i += len(raw)
						continue
					}
				}
				// 未定义：原样保留
				b.WriteString(raw)
				i += len(raw)
				continue
			}
			b.WriteByte('$')
			i++
			continue
		}
		// $NAME（首字符必须是字母或下划线；$2a$10$ 这类哈希内容原样保留）
		if i+1 < len(s) && isShellNameStart(s[i+1]) {
			j := i + 1
			for j < len(s) && isShellNameChar(s[j]) {
				j++
			}
			name := s[i+1 : j]
			if v, ok := os.LookupEnv(name); ok {
				b.WriteString(v)
			} else {
				b.WriteString(s[i:j])
			}
			i = j
			continue
		}
		b.WriteByte('$')
		i++
	}
	return b.String()
}

func isShellNameStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isShellNameChar(c byte) bool {
	return isShellNameStart(c) || (c >= '0' && c <= '9')
}

// NotNil 验证必需配置项不为空
// values: 需要验证的配置值列表
func NotNil(values ...string) {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			log.Fatalln("ERROR:Must config key not nil")
		}
	}
}

// PrintInfo 打印配置信息
// addr: 服务地址
func PrintInfo(addr string) {
	printer.Success("[BSM - %s] Config Check Success.", vars.ServiceKey)
	printer.Info("[BSM - %s] Service Name: %s", vars.ServiceKey, vars.ServiceKey)
	printer.Info("[BSM - %s] Runtime Mode: %s", vars.ServiceKey, env.Runtime.Mode)
}

// CheckPort 检查端口配置，如果为空则生成随机端口
// port: 端口字符串
// 返回: 有效的端口字符串
func CheckPort(port string) string {
	if port == "" {
		// math/rand/v2 全局函数自动播种，无需手动构造 PCG 源。
		p := rand.IntN(65535-1024) + 1024 // 生成1024到65535之间的随机端口
		return utils.Int2String(p)
	}
	return port
}

// CheckIP 检查IP配置，如果为空则获取本机IP
// ip: IP地址字符串
// 返回: 有效的IP地址字符串
func CheckIP(ip string) string {
	if ip == "" {
		return utils.GetLocationIP()
	}
	return ip
}

// 初始化Logger配置
func InitLoggerConf(cfg *LogConf) *LogConf {
	if cfg == nil {
		return &LogConf{
			Name:     strings.ToLower(vars.ServiceKey),
			Level:    vars.LogLevel(vars.DEBUG),
			Dir:      "./logs/",
			Endpoint: "",
			Console:  true,
			File:     true,
			Remote:   false,
		}
	}
	return cfg
}
