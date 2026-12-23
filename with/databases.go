package with

import (
	"github.com/bsm-infra/core/conf"
	"github.com/bsm-infra/core/database"
	"github.com/bsm-infra/core/printer"
	"github.com/bsm-infra/core/types"
	"github.com/bsm-infra/core/vars"
	"gorm.io/gorm"
)

func Databases(cfg *conf.DBConf, opts *types.SqlOptions) *gorm.DB {
	if cfg == nil || len(cfg.Source) == 0 {
		panic("No Database Source Found !")
	}

	// print inform.
	printer.Info("[BSM - %s] Databases: %v", vars.ServiceKey, cfg)

	var err error
	db, err := database.NewDatabase(cfg.Driver, cfg.Source, opts)
	if err != nil {
		printer.Error("Database Init Failed !")
		panic(err)
	}
	return db
}
