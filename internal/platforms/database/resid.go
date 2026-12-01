package database

import (
	"blogsys/internal/config"
	"context"
	"strconv"
	"time"

	"github.com/go-redis/redis"
)

func InitRedis() error {
	rdb := redis.NewClient(&redis.Options{
		Network:      config.Cfg.Network,
		Addr:         "127.0.0.1:" + strconv.Itoa(config.Cfg.RedisPort),
		Password:     config.Cfg.Password,
		DB:           config.Cfg.Db,
		DialTimeout:  time.Duration(config.Cfg.Dialtimeout) * time.Second,
		ReadTimeout:  time.Duration(config.Cfg.Readtimeout) * time.Second,
		WriteTimeout: time.Duration(config.Cfg.Writetimeout) * time.Second,
		PoolSize:     config.Cfg.Poolsize,
		MinIdleConns: config.Cfg.Minidlecon,
		MaxConnAge:   time.Duration(config.Cfg.Conmaxidletime) * time.Second,
		MaxRetries:   config.Cfg.Maxretries,
	})
	defer rdb.Close()
	_, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// 测试连接
	_, err := rdb.Ping().Result()
	if err != nil {
		return err
	}
	return nil
}
