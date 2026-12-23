// Package database 提供数据库连接和管理功能
// 支持MySQL和PostgreSQL数据库，包含连接池管理和自动迁移
package database

import (
	"fmt"
	"strings"

	dbsql "github.com/bsm-infra/core/database/sql"
	"github.com/bsm-infra/core/types"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	// MigrateTables 存储需要在数据库初始化时自动迁移的表
	MigrateTables []any
)

// NewDatabase 根据提供的驱动类型创建新的数据库连接
// 支持MySQL和PostgreSQL数据库
// driver: 数据库驱动类型 ("mysql" 或 "postgres")
// dsn: 数据源名称数组
// options: 数据库连接选项
// 返回: GORM数据库实例
func NewDatabase(driver string, dsn []string, options *types.SqlOptions) (db *gorm.DB, err error) {
	if options == nil {
		options = dbsql.DefaultOptions()
	}
	driver = strings.ToLower(driver)
	switch driver {
	case "mysql":
		db, err = NewMysql(dsn, options)
	case "postgres":
		db, err = NewPostgres(dsn, options)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}

	if err != nil {
		return nil, err
	}

	// 自动迁移表结构
	if len(MigrateTables) > 0 && options.IsAutoMigrate {
		err = db.AutoMigrate(MigrateTables...)
		if err != nil {
			return nil, err
		}
	}

	return db, nil
}

func firstDSN(dsn []string) (string, error) {
	if len(dsn) == 0 || strings.TrimSpace(dsn[0]) == "" {
		return "", fmt.Errorf("database dsn is empty")
	}
	return dsn[0], nil
}

func applySqlOptions(gormDb *gorm.DB, options *types.SqlOptions) (*gorm.DB, error) {
	if options == nil {
		options = dbsql.DefaultOptions()
	}
	if options.Debug {
		gormDb = gormDb.Debug()
	}

	sqlDB, err := gormDb.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(options.MaxIdleConns)
	sqlDB.SetMaxOpenConns(options.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(options.ConnMaxLifetime)

	return gormDb, nil
}

// NewMysql 创建MySQL数据库服务
// dsn: 数据源名称数组
// options: 数据库连接选项
// 返回: GORM数据库实例
func NewMysql(dsn []string, options *types.SqlOptions) (gormDb *gorm.DB, err error) {
	dsn0, err := firstDSN(dsn)
	if err != nil {
		return nil, err
	}

	gormDb, err = gorm.Open(mysql.Open(dsn0), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, err
	}

	return applySqlOptions(gormDb, options)
}

// NewPostgres 创建PostgreSQL数据库服务
// dsn: 数据源名称数组
// options: 数据库连接选项
// 返回: GORM数据库实例
func NewPostgres(dsn []string, options *types.SqlOptions) (gormDb *gorm.DB, err error) {
	dsn0, err := firstDSN(dsn)
	if err != nil {
		return nil, err
	}

	return dbsql.NewPostgreSql(dsn0, options)
}

// AppendMigrate 调用此函数后，会在数据库初始化时自动迁移表结构
//
// - table: 需要自动迁移的表
func AppendMigrate(table any) {
	if MigrateTables == nil {
		MigrateTables = make([]any, 0)
	}
	MigrateTables = append(MigrateTables, table)
}

// MigrateNames 获取自动迁移的表名称
//
// 仅收集实现了 TableName() string 的表（GORM 模型的常见形式），
// 未实现该方法的表会被跳过，不影响自动迁移本身。
func MigrateNames() (tn []string) {
	tn = make([]string, 0, len(MigrateTables))
	for _, v := range MigrateTables {
		if t, ok := v.(interface{ TableName() string }); ok {
			tn = append(tn, t.TableName())
		}
	}
	return
}
