package svc

import (
	"context"

	"tjxt/app/aigc/api/internal/config"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino-ext/components/model/dashscope"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ServiceContext struct {
	Config     config.Config
	MongoDB    *mongo.Database
	ChatModel  model.ChatModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化 MongoDB
	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(c.MongoDB.URI))
	if err != nil {
		panic("MongoDB连接失败: " + err.Error())
	}
	db := mongoClient.Database(c.MongoDB.DB)

	// 初始化 DashScope 模型（Eino框架）
	chatModel, err := dashscope.NewChatModel(context.Background(), &dashscope.Config{
		APIKey: c.AI.DashScope.ApiKey,
		Model:  c.AI.DashScope.Model,
	})
	if err != nil {
		panic("DashScope初始化失败: " + err.Error())
	}

	return &ServiceContext{
		Config:    c,
		MongoDB:   db,
		ChatModel: chatModel,
	}
}
