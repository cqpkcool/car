package redis

import (
	"context"
	"fmt"
	"mbs/config"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	// RDB是Redis客户端实例
	RDB *redis.Client
	// Ctx是上下文，用于控制Redis操作的生命周期
	Ctx = context.Background()
)

// InitRedis 初始化Redis连接
func InitRedis(cfg *config.Config) error {
	RDB = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// 测试连接
	_, err := RDB.Ping(Ctx).Result()
	if err != nil {
		return fmt.Errorf("failed to connect redis: %w", err)
	}

	return nil
}

// GetRedis 获取Redis客户端实例
func GetRedis() *redis.Client {
	return RDB
}

// Set 设置键值对
func Set(key string, value interface{}, expiration time.Duration) error {
	return RDB.Set(Ctx, key, value, expiration).Err()
}

// SetMap 设置哈希表的多个键值对
func SetMap(ctx context.Context, key string, values map[string]interface{}) error {
	return RDB.HMSet(ctx, key, values).Err()
}

// GetMap 获取哈希表的所有键值对
func GetMap(ctx context.Context, key string) (map[string]string, error) {
	return RDB.HGetAll(ctx, key).Result()
}

// Get 获取键值
func Get(key string) (string, error) {
	return RDB.Get(Ctx, key).Result()
}

// Del 删除键
func Del(key string) error {
	return RDB.Del(Ctx, key).Err()
}

// Exists 检查键是否存在
func Exists(key string) (bool, error) {
	result, err := RDB.Exists(Ctx, key).Result()
	return result > 0, err
}

// TTL 获取键的过期时间
func TTL(key string) (time.Duration, error) {
	return RDB.TTL(Ctx, key).Result()
}

// Close 关闭Redis连接
func Close() error {
	if RDB != nil {
		return RDB.Close()
	}
	return nil
}
