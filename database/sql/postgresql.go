package sql

import (
	"time"

	"github.com/bsm-infra/core/types"
	"github.com/bsm-infra/core/vars"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func DefaultOptions() *types.SqlOptions {
	return &types.SqlOptions{
		MaxIdleConns:    vars.SqlOptionMaxIdleConns,
		MaxOpenConns:    vars.SqlOptionMaxOpenConns,
		ConnMaxLifetime: vars.SqlOptionConnMaxLifetime,
		IsAutoMigrate:   true,
		LogStdout:       false,
		Debug:           true,
	}
}

func SetOptions(idle, open int, connMax time.Duration, migrate, logStout, debug bool) *types.SqlOptions {
	return &types.SqlOptions{
		MaxIdleConns:    idle,
		MaxOpenConns:    open,
		ConnMaxLifetime: connMax,
		IsAutoMigrate:   migrate,
		LogStdout:       logStout,
		Debug:           debug,
	}
}

// new grom db.
func NewPostgreSql(dsn string, options *types.SqlOptions) (*gorm.DB, error) {
	if options == nil {
		options = DefaultOptions()
	}
	var err error

	gormDb, err := gorm.Open(postgres.New(postgres.Config{
		DSN: dsn,
		// PreferSimpleProtocol: true,  disables implicit prepared statement usage

	}), &gorm.Config{
		//Logger:newLogger,
		DisableForeignKeyConstraintWhenMigrating: true,
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 使用单数表名，启用该选项，此时，`User` 的表名应该是 `t_user`
		}})
	if err != nil {
		return nil, err
	}

	if options.Debug {
		gormDb = gormDb.Debug()
	}

	// 获取通用数据库对象 sql.DB ，然后使用其提供的功能
	sqlDB, err := gormDb.DB()
	if err != nil {
		return nil, err
	}

	// SetMaxIdleConns 用于设置连接池中空闲连接的最大数量。
	sqlDB.SetMaxIdleConns(options.MaxIdleConns)
	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(options.MaxOpenConns)
	// SetConnMaxLifetime 设置了连接可复用的最大时间。
	sqlDB.SetConnMaxLifetime(options.ConnMaxLifetime)

	return gormDb, nil
}
