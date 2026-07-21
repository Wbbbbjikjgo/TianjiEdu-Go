package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

// ES 初始化脚本
// 创建 course 索引（对齐Java的 tj-search 模块）

const (
	esURL      = "http://localhost:9200"
	esUser     = "elastic"
	esPassword = "123456"
	indexName  = "course"
)

func main() {
	// 检查索引是否已存在
	url := fmt.Sprintf("%s/%s", esURL, indexName)
	req, _ := http.NewRequest("HEAD", url, nil)
	req.SetBasicAuth(esUser, esPassword)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("ES连接失败:", err)
	}
	resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Printf("索引 %s 已存在，跳过创建\n", indexName)
		return
	}

	// 创建索引
	mapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":            map[string]string{"type": "long"},
				"name":          map[string]interface{}{"type": "text", "analyzer": "standard", "fields": map[string]interface{}{"keyword": map[string]string{"type": "keyword"}}},
				"categoryIdLv1": map[string]string{"type": "long"},
				"categoryIdLv2": map[string]string{"type": "long"},
				"categoryIdLv3": map[string]string{"type": "long"},
				"free":          map[string]string{"type": "boolean"},
				"type":          map[string]string{"type": "integer"},
				"sold":          map[string]string{"type": "integer"},
				"price":         map[string]string{"type": "integer"},
				"score":         map[string]string{"type": "integer"},
				"teacher":       map[string]string{"type": "long"},
				"sections":      map[string]string{"type": "integer"},
				"coverUrl":      map[string]string{"type": "keyword"},
				"publishTime":   map[string]interface{}{"type": "date", "format": "yyyy-MM-dd'T'HH:mm:ss||epoch_millis"},
			},
		},
	}

	body, _ := json.Marshal(mapping)
	req, _ = http.NewRequest("PUT", url, bytes.NewReader(body))
	req.SetBasicAuth(esUser, esPassword)
	req.Header.Set("Content-Type", "application/json")

	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("创建索引失败:", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		log.Fatalf("创建索引失败 [%d]: %s\n", resp.StatusCode, string(respBody))
	}

	fmt.Printf("索引 %s 创建成功: %s\n", indexName, string(respBody))
	fmt.Println("ES 初始化完成！")
}
