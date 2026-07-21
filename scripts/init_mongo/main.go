package main

import (
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB 初始化脚本
// 创建 tj_aigc 数据库和 chat_record 集合
func main() {
	uri := "mongodb://localhost:27017"
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	// 检查连接
	if err := client.Ping(context.Background(), nil); err != nil {
		log.Fatal("MongoDB连接失败:", err)
	}
	fmt.Println("MongoDB连接成功")

	db := client.Database("tj_aigc")

	// 创建 chat_record 集合
	collections, _ := db.ListCollectionNames(context.Background(), bson.M{})
	hasCollection := false
	for _, c := range collections {
		if c == "chat_record" {
			hasCollection = true
			break
		}
	}

	if !hasCollection {
		if err := db.CreateCollection(context.Background(), "chat_record"); err != nil {
			log.Fatal("创建chat_record集合失败:", err)
		}
		fmt.Println("创建集合 chat_record 成功")
	} else {
		fmt.Println("集合 chat_record 已存在")
	}

	// 创建索引
	collection := db.Collection("chat_record")
	indexModel := mongo.IndexModel{
		Keys: bson.M{"conversationId": 1},
	}
	_, err = collection.Indexes().CreateOne(context.Background(), indexModel)
	if err != nil {
		log.Fatal("创建索引失败:", err)
	}
	fmt.Println("创建索引 conversationId 成功")

	fmt.Println("MongoDB 初始化完成！")
}
