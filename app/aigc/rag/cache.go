package rag

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache RAG查询结果缓存（Redis）
type Cache struct {
	client *redis.Client
	ttl    time.Duration
	prefix string
}

// NewCache 创建Redis缓存
// key格式: rag:query:{md5(query)}
func NewCache(addr, password string, ttl time.Duration) *Cache {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
	})
	return &Cache{
		client: client,
		ttl:    ttl,
		prefix: "rag:query:",
	}
}

// Get 获取缓存的查询结果
func (c *Cache) Get(ctx context.Context, query string) ([]Document, bool, error) {
	key := c.prefix + md5Hash(query)
	data, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, false, nil // 缓存未命中
		}
		return nil, false, fmt.Errorf("Redis读取失败: %w", err)
	}

	var docs []Document
	if err := json.Unmarshal([]byte(data), &docs); err != nil {
		return nil, false, fmt.Errorf("反序列化缓存失败: %w", err)
	}

	return docs, true, nil
}

// Set 缓存查询结果
func (c *Cache) Set(ctx context.Context, query string, docs []Document) error {
	key := c.prefix + md5Hash(query)
	data, err := json.Marshal(docs)
	if err != nil {
		return fmt.Errorf("序列化缓存失败: %w", err)
	}

	return c.client.Set(ctx, key, data, c.ttl).Err()
}

// Invalidate 清除指定查询的缓存
func (c *Cache) Invalidate(ctx context.Context, query string) error {
	key := c.prefix + md5Hash(query)
	return c.client.Del(ctx, key).Err()
}

// ClearAll 清除所有RAG缓存
func (c *Cache) ClearAll(ctx context.Context) error {
	iter := c.client.Scan(ctx, 0, c.prefix+"*", 100).Iterator()
	for iter.Next(ctx) {
		c.client.Del(ctx, iter.Val())
	}
	return iter.Err()
}

// Close 关闭Redis连接
func (c *Cache) Close() error {
	return c.client.Close()
}
