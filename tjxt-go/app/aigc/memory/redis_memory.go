package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/redis/go-redis/v9"
)

// RedisMemory 基于Redis的对话记忆实现
type RedisMemory struct {
	client      *redis.Client
	prefix      string        // key前缀
	maxMessages int           // 最大保留消息数
	ttl         time.Duration // 过期时间
}

// RedisMemoryConfig Redis记忆配置
type RedisMemoryConfig struct {
	Addr        string
	Password    string
	DB          int
	Prefix      string
	MaxMessages int
	TTL         time.Duration
}

// NewRedisMemory 创建Redis对话记忆
func NewRedisMemory(cfg *RedisMemoryConfig) *RedisMemory {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if cfg.Prefix == "" {
		cfg.Prefix = "aigc:chat:"
	}
	if cfg.MaxMessages <= 0 {
		cfg.MaxMessages = 20 // 默认保留最近20条消息(10轮对话)
	}
	if cfg.TTL <= 0 {
		cfg.TTL = 24 * time.Hour // 默认24小时过期
	}

	return &RedisMemory{
		client:      client,
		prefix:      cfg.Prefix,
		maxMessages: cfg.MaxMessages,
		ttl:         cfg.TTL,
	}
}

// GetMessages 获取对话历史
func (m *RedisMemory) GetMessages(ctx context.Context, conversationID string) ([]*schema.Message, error) {
	key := m.prefix + conversationID
	data, err := m.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Redis读取对话记忆失败: %w", err)
	}

	var messages []*schema.Message
	if err := json.Unmarshal([]byte(data), &messages); err != nil {
		return nil, fmt.Errorf("反序列化对话记忆失败: %w", err)
	}

	return messages, nil
}

// AddMessage 添加一条对话消息
func (m *RedisMemory) AddMessage(ctx context.Context, conversationID string, msg *schema.Message) error {
	key := m.prefix + conversationID

	// 先获取已有消息
	messages, err := m.GetMessages(ctx, conversationID)
	if err != nil {
		return err
	}

	// 追加新消息
	messages = append(messages, msg)

	// 限制消息数量（保留最新的）
	if len(messages) > m.maxMessages {
		messages = messages[len(messages)-m.maxMessages:]
	}

	// 序列化并存储
	data, err := json.Marshal(messages)
	if err != nil {
		return fmt.Errorf("序列化对话记忆失败: %w", err)
	}

	if err := m.client.Set(ctx, key, data, m.ttl).Err(); err != nil {
		return fmt.Errorf("Redis存储对话记忆失败: %w", err)
	}

	return nil
}

// AddMessages 批量添加对话消息
func (m *RedisMemory) AddMessages(ctx context.Context, conversationID string, msgs []*schema.Message) error {
	key := m.prefix + conversationID

	// 获取已有消息
	existing, err := m.GetMessages(ctx, conversationID)
	if err != nil {
		return err
	}

	// 合并
	allMessages := append(existing, msgs...)

	// 限制数量
	if len(allMessages) > m.maxMessages {
		allMessages = allMessages[len(allMessages)-m.maxMessages:]
	}

	data, err := json.Marshal(allMessages)
	if err != nil {
		return fmt.Errorf("序列化对话记忆失败: %w", err)
	}

	return m.client.Set(ctx, key, data, m.ttl).Err()
}

// ClearMemory 清除指定会话的对话记忆
func (m *RedisMemory) ClearMemory(ctx context.Context, conversationID string) error {
	key := m.prefix + conversationID
	return m.client.Del(ctx, key).Err()
}

// Close 关闭Redis连接
func (m *RedisMemory) Close() error {
	return m.client.Close()
}
