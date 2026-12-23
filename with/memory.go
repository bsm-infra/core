package with

import (
	"time"

	"github.com/bsm-infra/core/cache/memory"
	"github.com/bsm-infra/core/conf"
	"github.com/bsm-infra/core/printer"
	"github.com/bsm-infra/core/vars"
)

// Memory 创建进程内 TTL 内存缓存
// 底层为基于标准库的 cache/memory 实现，替代已停止维护的 patrickmn/go-cache。
func Memory(opts *conf.MemoryCacheConf) *memory.Cache {
	if opts == nil {
		opts = &conf.MemoryCacheConf{
			DefaultExpiration: 60 * 60,      // 1 hour
			CleanupInterval:   24 * 60 * 60, // 1 day
		}
	}

	printer.Success("[BSM - %s] Memory Cache: DefaultExpiration=%d, CleanupInterval=%d", vars.ServiceKey, opts.DefaultExpiration, opts.CleanupInterval)

	return memory.New(time.Duration(opts.DefaultExpiration)*time.Second, time.Duration(opts.CleanupInterval)*time.Second)
}
