package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"tjxt/app/aigc/rag"
)

// RAG知识库文档导入工具
// 用法: go run scripts/import_rag/main.go -dir <知识库目录> -qdrant <Qdrant地址>
func main() {
	var (
		kbDir      string
		qdrantURL  string
		collection string
		apiKey     string
		baseURL    string
		model      string
		dim        int
	)

	flag.StringVar(&kbDir, "dir", "", "知识库Markdown文件目录（必填）")
	flag.StringVar(&qdrantURL, "qdrant", "http://localhost:6333", "Qdrant REST API地址")
	flag.StringVar(&collection, "collection", "rag_knowledge", "Qdrant集合名称")
	flag.StringVar(&apiKey, "api-key", "", "DashScope API Key（或设置环境变量 DASHSCOPE_API_KEY）")
	flag.StringVar(&baseURL, "base-url", "https://dashscope.aliyuncs.com/compatible-mode/v1", "Embedding API Base URL")
	flag.StringVar(&model, "model", "text-embedding-v2", "Embedding模型名称")
	flag.IntVar(&dim, "dim", 1536, "向量维度")
	flag.Parse()

	if kbDir == "" {
		fmt.Println("错误: 请指定 -dir 参数（知识库目录路径）")
		fmt.Println()
		fmt.Println("用法:")
		fmt.Println("  go run scripts/import_rag/main.go -dir <知识库目录>")
		fmt.Println()
		fmt.Println("示例:")
		fmt.Println("  go run scripts/import_rag/main.go -dir ../../rag知识库")
		fmt.Println("  go run scripts/import_rag/main.go -dir ../../rag知识库 -qdrant http://localhost:6333")
		fmt.Println()
		fmt.Println("环境变量:")
		fmt.Println("  DASHSCOPE_API_KEY  DashScope API Key")
		os.Exit(1)
	}

	// 从环境变量获取API Key
	if apiKey == "" {
		apiKey = os.Getenv("DASHSCOPE_API_KEY")
	}
	if apiKey == "" {
		fmt.Println("错误: 请通过 -api-key 参数或 DASHSCOPE_API_KEY 环境变量指定API Key")
		os.Exit(1)
	}

	// 检查目录是否存在
	if _, err := os.Stat(kbDir); os.IsNotExist(err) {
		fmt.Printf("错误: 目录不存在: %s\n", kbDir)
		os.Exit(1)
	}

	ctx := context.Background()

	fmt.Println("========================================")
	fmt.Println("  天机学堂 RAG 知识库导入工具")
	fmt.Println("========================================")
	fmt.Printf("知识库目录: %s\n", kbDir)
	fmt.Printf("Qdrant地址: %s\n", qdrantURL)
	fmt.Printf("集合名称:   %s\n", collection)
	fmt.Printf("Embedding:  %s (%d维)\n", model, dim)
	fmt.Println("========================================")
	fmt.Println()

	// 初始化RAG组件
	chunker := rag.NewChunker(800)
	embedder := rag.NewEmbedder(apiKey, baseURL, model, dim)
	store := rag.NewQdrantStore(qdrantURL, collection, dim)
	importer := rag.NewImporter(chunker, embedder, store)

	// 执行导入
	result, err := importer.ImportDir(ctx, kbDir)
	if err != nil {
		fmt.Printf("\n导入失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("  导入完成!")
	fmt.Printf("  处理文件: %d\n", result.FilesProcessed)
	fmt.Printf("  知识块数: %d\n", result.TotalChunks)
	fmt.Printf("  向量化数: %d\n", result.TotalEmbedded)
	fmt.Printf("  错误数量: %d\n", result.Errors)
	fmt.Println("========================================")
}
