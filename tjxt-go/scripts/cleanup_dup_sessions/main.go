package main

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// 清理 tj_aigc 中重复的会话（同一 conversationId 只保留 updateTime 最大的一条）
func main() {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		panic(err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database("tj_aigc")
	coll := db.Collection("sessions")
	ctx := context.Background()

	// 按 conversationId 分组，找出有重复的
	pipeline := []bson.M{
		{"$group": bson.M{"_id": "$conversationId", "count": bson.M{"$sum": 1}, "ids": bson.M{"$push": "$_id"}, "times": bson.M{"$push": "$updateTime"}}},
		{"$match": bson.M{"count": bson.M{"$gt": 1}}},
	}
	cursor, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		panic(err)
	}
	var groups []struct {
		ID    string        `bson:"_id"`
		Count int           `bson:"count"`
		Ids   []interface{} `bson:"ids"`
		Times []int64       `bson:"times"`
	}
	if err := cursor.All(ctx, &groups); err != nil {
		panic(err)
	}

	removed := 0
	for _, g := range groups {
		// 保留 updateTime 最大的那条，删除其余
		keepIdx := 0
		for i := 1; i < len(g.Times); i++ {
			if g.Times[i] > g.Times[keepIdx] {
				keepIdx = i
			}
		}
		for i, id := range g.Ids {
			if i == keepIdx {
				continue
			}
			coll.DeleteOne(ctx, bson.M{"_id": id})
			removed++
		}
	}

	total, _ := coll.CountDocuments(ctx, bson.M{})
	fmt.Printf("清理重复会话 %d 条，剩余 %d 条\n", removed, total)
}
