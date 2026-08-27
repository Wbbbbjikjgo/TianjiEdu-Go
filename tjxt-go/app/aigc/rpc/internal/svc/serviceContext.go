package svc

import (
	"context"

	"tjxt/app/aigc/rpc/internal/config"
	"tjxt/app/aigc/memory"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino-ext/components/model/qwen"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ServiceContext struct {
	Config     config.Config
	MongoDB    *mongo.Database
	ChatModel  model.ToolCallingChatModel
	RedisMem   *memory.RedisMemory
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化 MongoDB
	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(c.MongoDB.URI))
	if err != nil {
		panic("MongoDB连接失败: " + err.Error())
	}
	db := mongoClient.Database(c.MongoDB.DB)

	// 初始化 Qwen ChatModel（DashScope/通义千问）
	chatModel, err := qwen.NewChatModel(context.Background(), &qwen.ChatModelConfig{
		APIKey:  c.AI.DashScope.ApiKey,
		Model:   c.AI.DashScope.Model,
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
	})
	if err != nil {
		panic("Qwen初始化失败: " + err.Error())
	}

	// 初始化 Redis Memory
	redisMem := memory.NewRedisMemory(&memory.RedisMemoryConfig{
		Addr:     c.Redis.Host,
		Password: c.Redis.Pass,
	})

	return &ServiceContext{
		Config:    c,
		MongoDB:   db,
		ChatModel: chatModel,
		RedisMem:  redisMem,
	}
}
