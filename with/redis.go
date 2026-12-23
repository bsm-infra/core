package with

import (
	"github.com/bsm-infra/core/cache/redis"
	"github.com/bsm-infra/core/printer"
	"github.com/bsm-infra/core/vars"
)

func RedisCache(cfg string) (cli *redis.RedisClient) {
	if cfg != "" {
		cli = redis.New(cfg, vars.ServiceKey)

		// print inform.
		printer.Info("[BSM - %s] Cache: %s, DBIndex: %d", vars.ServiceKey, cfg, cli.DB)
	}

	return
}
