package database

import (
	"blogsys/internal/config"
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis"
)

func InitRedis() (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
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

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	//测试连接
	if err := client.WithContext(ctx).Ping().Err(); err != nil {
		if closeErr := client.Close(); closeErr != nil {
			return nil, fmt.Errorf("ping redis: %w; close client: %v\n", err, closeErr)
		}
		return nil, fmt.Errorf("ping redis: %w\n", err)
	}

	return client, nil
}
