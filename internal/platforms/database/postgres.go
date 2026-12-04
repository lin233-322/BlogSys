package database

import (
	"fmt"
	"time"

	"blogsys/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

//数据库连接初始化、连接池配置、
// 连接状态检查，以及服务退出时的连接关闭

var Db *gorm.DB

func InitDB() error {
	// 连接初始化
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		config.Cfg.Host,
		config.Cfg.User,
		config.Cfg.DbPassword,
		config.Cfg.Dbname,
		config.Cfg.DbPort,
		config.Cfg.Sslmode,
	)
	var err error
	Db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {

		return err
	}
	db, err := Db.DB()
	if err != nil {

		return err
	}

	// 最大空闲连接数
	db.SetMaxIdleConns(config.Cfg.Maxidlecon)
	// 最大打开连接数
	db.SetMaxOpenConns(config.Cfg.Maxopencon)
	// 连接最大可复用时间
	db.SetConnMaxLifetime(time.Duration(config.Cfg.Conmaxlifetime) * time.Second)
	// 连接最大空闲时间
	db.SetConnMaxIdleTime(time.Duration(config.Cfg.Conmaxidtime) * time.Second)

	return nil
}
