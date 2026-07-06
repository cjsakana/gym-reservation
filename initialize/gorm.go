package initialize

import (
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"grs/svc"
	"log"
	"os"
	"time"
)

// InitGorm 初始化并返回一个使用 MySQL 配置的 GORM 数据库连接
func InitGorm() *gorm.DB {
	mysqlCfg := svc.Config.Mysql

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,         //慢SQL阈值
			LogLevel:                  mysqlCfg.LogLevel(), //日志级别
			IgnoreRecordNotFoundError: true,
			//忽略ErrRecordNotFound（记录未找到）错误
			Colorful: true, //使用彩色打印
		},
	)

	// 使用给定的 DSN（数据源名称）和日志级别打开 MySQL 数据库连接
	db, err := gorm.Open(mysql.Open(mysqlCfg.Dsn()), &gorm.Config{
		Logger: newLogger, // 设置日志级别
	})
	if err != nil {
		svc.Log.Error("Failed to connect to MySQL:", zap.Error(err))
		os.Exit(1)
	}

	// 获取底层的 SQL 数据库连接对象
	sqlDB, _ := db.DB()
	// 设置数据库连接池中的最大空闲连接数
	sqlDB.SetMaxIdleConns(mysqlCfg.MaxIdleConns)
	// 设置数据库的最大打开连接数
	sqlDB.SetMaxOpenConns(mysqlCfg.MaxOpenConns)

	return db
}
