package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"go-webhook/config"

	"github.com/redis/go-redis/v9"
)

var Client *redis.Client

// Init 初始化Redis连接
func Init() error {
	addr := config.GetRedisAddr()

	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: config.GlobalConfig.Redis.Password,
		DB:       config.GlobalConfig.Redis.DB,
		PoolSize: 10,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Redis connected successfully")
	return nil
}

// Close 关闭Redis连接
func Close() error {
	if Client == nil {
		return nil
	}
	return Client.Close()
}

// GetClient 获取Redis客户端
func GetClient() *redis.Client {
	return Client
}

// SetKey 设置键值对
func SetKey(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return Client.Set(ctx, key, value, expiration).Err()
}

// GetKey 获取键值
func GetKey(ctx context.Context, key string) (string, error) {
	return Client.Get(ctx, key).Result()
}

// DeleteKey 删除键
func DeleteKey(ctx context.Context, key string) error {
	return Client.Del(ctx, key).Err()
}

// KeyExists 检查键是否存在
func KeyExists(ctx context.Context, key string) (bool, error) {
	result, err := Client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// IncrKey 递增键值
func IncrKey(ctx context.Context, key string) (int64, error) {
	return Client.Incr(ctx, key).Result()
}

// SetNX 设置键值对（仅当键不存在时）
func SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return Client.SetNX(ctx, key, value, expiration).Result()
}
