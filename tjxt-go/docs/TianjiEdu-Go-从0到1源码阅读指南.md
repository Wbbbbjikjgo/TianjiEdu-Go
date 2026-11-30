# 天机学堂（TianjiEdu-Go）从 0 到 1 源码阅读指南（小白版）

> **写给谁看**：完全没接触过 Go 微服务、也没读过这个项目的人。
>
> **怎么读**：不要一上来就钻进 `aigc` 的 1000 行 handler。先按本文顺序，把“请求怎么进门 → 公共底座 → 一个最简单的业务服务 → 第二个业务服务 → AI 服务 → 前端”这条线走通。每个文件都按“**这个文件是大白话：……**”解释，代码逐行加注释。
>
> **阅读原则**：先看“被依赖”的文件，再看“依赖别人”的文件。文件 A 被文件 B `import`，A 就排在 B 前面。这样你看到 B 的时候，B 里出现的每个名字你都已经见过了。
>
> **标注约定**：
> - ⭐ = 主线必读，读不懂就停下来
> - 🔁 = 和前面某个文件是同一个模板，只需要看差异
> - 📦 = 当字典用，第一遍不用背
> - “大白话” = 用生活化语言说清楚它到底干嘛

---

## 0. 先用一句话认识这个项目

**天机学堂是一个在线教育平台**：用户可以看课程、买课程、学习、考试；平台有一个 AI 助手“小天”，能推荐课程、回答平台问题、查订单、甚至连接外部 MCP 工具。

它由三块组成：

```
TianjiEdu-Go/
├── tjxt-go/     ← 后端：Go + Go-Zero + gRPC + Eino（AI 框架）
├── tjxt-web/    ← 前端：Vue 3 + Vite + Element Plus + Pinia
├── rag知识库/    ← 给 AI 用的 Markdown 知识库（退款、活动、平台介绍…）
└── tjxt_all_tables.sql ← 数据库建表脚本
```

后端不是一个大程序，而是 **15 个小服务**：用户服务、课程服务、交易服务、AI 服务……每个服务只干一件事。它们都注册到 Nacos，前端只访问一个网关（10010），网关再按 URL 前缀把请求转发给对应服务。

```
浏览器
  │  http://localhost:10010/aigc/chat/stream
  ▼
┌─────────────────────┐
│ Gateway 网关 :10010 │  只看 URL 前缀，转发
└─────────┬───────────┘
          │ /aigc → aigc-api
          ▼
┌─────────────────────┐
│ aigc-api :8094      │  AI 对话、会话、RAG、Agent
└─────────┬───────────┘
          │ 查课程 / 查订单 / 查用户
          ▼
  MySQL / MongoDB / Redis / Qdrant / DashScope(通义千问)
```

---

## 1. 阅读路线总览（按依赖顺序，不要跳）

| 步骤 | 文件 | 大白话：这个文件干嘛的 | 为什么排这里 |
|---|---|---|---|
| 1 | `tjxt-go/go.mod` | 项目依赖清单：用了哪些库 | 先知道有哪些“零件” |
| 2 | `tjxt-go/.env.example` | 环境变量模板：数据库、API Key 放哪 | 知道系统要连哪些外部服务 |
| 3 | `app/gateway/etc/gateway.yaml` | 网关配置：端口、路由前缀 | 先看总入口的配置 |
| 4 | `app/gateway/gateway.go` | 总前台：所有请求先到它，再转发 | 理解“请求怎么进门” |
| 5 | `pkg/nacos/*.go` | 服务通讯录：谁在线、地址是多少 | 网关依赖它找服务 |
| 6 | `common/core/errorx/errorx.go` | 错误码字典 | 所有服务都会用 |
| 7 | `common/core/response/response.go` | 统一返回格式 `{code,msg,data}` | 所有接口都会用 |
| 8 | `common/core/ctxdata/ctxdata.go` | 从上下文里取当前用户 ID | 登录后业务要用 |
| 9 | `common/core/constants/redis_keys.go` | Redis key 命名规范 | 查缓存时要用 |
| 10 | `common/middleware/auth.go` | JWT 登录校验中间件 | 保护接口 |
| 11 | `app/user/api/*` | 最简单的业务服务：登录、查用户 | 用最小例子学会“服务骨架” |
| 12 | `app/course/api/*` | 第二个业务服务：课程 CRUD | 重复一遍骨架，加深印象 |
| 13 | `app/aigc/api/aigc.go` | AI 服务的启动入口和路由表 | 进入 AI 主线 |
| 14 | `app/aigc/api/internal/config/config.go` | AI 服务的配置结构 | 看它能配什么 |
| 15 | `app/aigc/api/internal/svc/serviceContext.go` | AI 服务的“装配车间” | 所有对象在这里被创建 |
| 16 | `app/aigc/model/model.go` | AI 会话、热门问题的数据结构 | handler 会用到 |
| 17 | `app/aigc/memory/redis_memory.go` | 把对话历史存 Redis | Agent 的“记忆” |
| 18 | `app/aigc/tool/course_tool.go` | 给 LLM 用的课程查询工具 | Agent 能查数据库 |
| 19 | `app/aigc/agent/route_agent.go` | 意图路由：判断该找哪个子 Agent | 对话第一步 |
| 20 | `app/aigc/agent/chat_agent.go` | 通用对话 Agent（ReAct） | 学会 Eino Agent 写法 |
| 21 | `app/aigc/agent/recommend_agent.go` | 课程推荐 Agent | 和 ChatAgent 同模板 |
| 22 | `app/aigc/agent/buy_agent.go` | 购买引导 Agent | 同模板 |
| 23 | `app/aigc/skill/skill.go` | Skill 技能文件管理（SKILL.md） | 让 AI 会“按文档办事” |
| 24 | `app/aigc/skill/tools.go` | 内部工具注册表（查课/订单/用户…） | ReAct 能调工具 |
| 25 | `app/aigc/skill/mcp_client.go` | MCP 客户端（启动外部工具子进程） | 连接外部能力 |
| 26 | `app/aigc/skill/mcp_registry.go` | MCP 服务器注册表 | 管理多个 MCP |
| 27 | `app/aigc/skill/react.go` | 子 Agent 的“思考→计划→执行”循环 | AI 主线核心 |
| 28 | `app/aigc/skill/init.go` | 一键初始化 Skill + Tool + MCP | 被 svc 调用 |
| 29 | `app/aigc/rag/embedder.go` | 把文字变成向量 | RAG 第一步 |
| 30 | `app/aigc/rag/chunker.go` | 把 Markdown 切成知识块 | 入库前处理 |
| 31 | `app/aigc/rag/qdrant_store.go` | 向量数据库读写 | 语义检索 |
| 32 | `app/aigc/rag/reranker.go` | 对检索结果精排 | 提高准确率 |
| 33 | `app/aigc/rag/cache.go` | 缓存 RAG 结果 | 省 token、提速 |
| 34 | `app/aigc/rag/pipeline.go` | 串起 RAG 全流程 | RAG 总调度 |
| 35 | `app/aigc/rag/import.go` | 把知识库导入 Qdrant | 一次性脚本会调用 |
| 36 | `app/aigc/api/internal/handler/chatHandler.go` | AI 接口总实现：SSE、会话、命令 | 前面都懂了再看它 |
| 37 | `app/aigc/rpc/*` | AI 服务的 gRPC 版本（备用） | 可选 |
| 38 | `tjxt-web/src/main.ts` | 前端启动入口 | 前端从这开始 |
| 39 | `tjxt-web/src/router/index.ts` | 前端路由表 | 页面怎么切 |
| 40 | `tjxt-web/src/utils/request.ts` | Axios 封装：统一带 token | 所有普通请求 |
| 41 | `tjxt-web/src/utils/sse.ts` | SSE 流式请求封装 | AI 打字机效果关键 |
| 42 | `tjxt-web/src/api/aigc.ts` | AI 接口的 TypeScript 函数 | 前端怎么调后端 |
| 43 | `tjxt-web/src/stores/chat.ts` | 聊天状态仓库（Pinia） | 消息怎么存 |
| 44 | `tjxt-web/src/views/chat/index.vue` | 聊天页面 | 用户看到的主界面 |
| 45 | `tjxt-web/src/components/ChatMessage/index.vue` | 单条消息气泡 | 消息怎么渲染 |

> 先读 1~15，你会知道“一个请求如何从浏览器走到 AI 服务”。
> 再读 16~36，你会知道“AI 服务内部如何思考、查资料、调工具”。
> 最后读 37~45，你会知道“前端如何把流式结果画出来”。

---

## 2. 先建立心智模型：一次 AI 对话到底发生了什么？

你先记住下面这条调用链，后面每读一个文件，就往这条链上挂一块拼图。

```
① 用户在聊天框输入：“推荐一门 Java 入门课”
        │
        ▼
② 前端 chat/index.vue 的 handleSend()
        │ 调用 utils/sse.ts 的 chatStream()
        ▼
③ POST http://localhost:10010/aigc/chat/stream
   body: {"question":"推荐一门 Java 入门课","conversationId":""}
        │
        ▼
④ Gateway 看到路径以 /aigc 开头
   → 去 Nacos 找 aigc-api 的实例
   → 转发到 http://127.0.0.1:8094/chat/stream
        │
        ▼
⑤ aigc 的 ChatHandler.ChatStream()
   5.1 QuickRoute()：关键词判断意图 = course
   5.2 handleCommand()：是不是“安装 skill / 添加 mcp”命令？
   5.3 IsRAGQuery()：是不是退款、活动、平台介绍？是就走 RAG
   5.4 ReActExecutor.Execute()：
        让 LLM 生成计划 → 加载 Skill / 调 Tool / 调 MCP
   5.5 buildSystemPrompt()：把工具结果塞进系统提示
   5.6 streamLLMResponse()：调用通义千问，流式吐字
   5.7 saveChatRecord()/updateSession()：写 MongoDB
        │
        ▼
⑥ 每一步都通过 SSE 发事件：
   data: {"type":"thinking","data":{...}}
   data: {"type":"tool_call","data":{...}}
   data: {"type":"tool_result","data":{...}}
   data: {"type":"content","data":"推荐"}
   data: {"type":"content","data":"你"}
   data: [DONE]
        │
        ▼
⑦ 前端 sse.ts 解析事件
   → chat.ts 更新消息
   → ChatMessage/index.vue 画出来
```

**你以后读任何文件，都问自己三个问题：**
1. 它在上面这条链的哪一步？
2. 它的输入是什么？输出是什么？
3. 它依赖谁？谁依赖它？

---

## 3. 第 1 步：`tjxt-go/go.mod` —— 大白话：项目的“零件清单”

> 这个文件不是代码逻辑，是 Go 的依赖声明。你只需要知道：**这个项目用了 Go-Zero 做微服务、Eino 做大模型 Agent、GORM 连 MySQL、Mongo 驱动存聊天记录、Redis 做记忆。** 后面看到 `import "github.com/..."` 就不会陌生。

```go
module tjxt                         // 整个后端模块名叫 tjxt；所有 import 都以 tjxt/ 开头

go 1.22                             // 使用 Go 1.22 语法和标准库

require (                            // 直接依赖（我们代码里直接 import 的）
	github.com/cloudwego/eino v0.9.2                                  // CloudWeGo 的 AI 应用框架：Agent、Tool、Schema 都靠它
	github.com/cloudwego/eino-ext/components/model/qwen v0.0.0-2025... // Eino 的通义千问模型适配器
	github.com/golang-jwt/jwt/v4 v4.5.2                               // JWT 令牌（v4，部分老代码用）
	github.com/golang-jwt/jwt/v5 v5.2.1                               // JWT 令牌（v5，新中间件用）
	github.com/google/uuid v1.6.0                                     // 生成 UUID，用作会话 ID / 简历 ID
	github.com/nacos-group/nacos-sdk-go/v2 v2.3.5                     // Nacos 服务注册与发现
	github.com/redis/go-redis/v9 v9.6.1                               // Redis 客户端
	github.com/zeromicro/go-zero v1.7.2                               // 微服务框架：HTTP 服务、配置加载、日志
	go.mongodb.org/mongo-driver v1.16.1                               // MongoDB 官方驱动，存聊天记录
	google.golang.org/grpc v1.67.3                                    // gRPC 通信框架
	google.golang.org/protobuf v1.36.5                                // Protobuf 序列化
	gorm.io/driver/mysql v1.5.7                                       // GORM 的 MySQL 驱动
	gorm.io/gorm v1.25.12                                             // GORM：用 Go 结构体操作数据库
)

require (                            // 间接依赖：上面库依赖的库，不用逐个看
	filippo.io/edwards25519 v1.1.0 // indirect                       // 间接依赖会标 // indirect
	// …… 这里省略了几十行间接依赖，第一遍完全不用看 ……
)
```

**小白理解**：`go.mod` 就像做菜前准备的食材清单。你不需要认识每一种调料，但要知道主料是“Go-Zero、Eino、GORM、Redis、Mongo”。

---

## 4. 第 2 步：`tjxt-go/.env.example` —— 大白话：敏感配置的“填写模板”

> 真实项目里会复制成 `.env`，填上自己的密码和 API Key。`.env` 不会提交到 Git。代码里通过 `os.Getenv` 或配置文件读取。

```env
# ============================================
# 天机学堂 Go 版本 环境变量配置模板
# ============================================
# 复制此文件为 .env 并填入真实值
# 注意：.env 文件已被 .gitignore 排除，不会提交到 Git
# ============================================

# ---------- AI 大模型 ----------
# DashScope API Key (通义千问)
DASHSCOPE_API_KEY=sk-your_dashscope_api_key_here        # 通义千问的钥匙；AI 对话、Embedding 都用它

# DeepSeek API Key (OpenAI 兼容接口)
DEEPSEEK_API_KEY=sk-your_deepseek_api_key_here          # DeepSeek 的钥匙；本项目主要用 Qwen，DeepSeek 备用

# ---------- 阿里云 OSS 对象存储 ----------
ALIYUN_OSS_ACCESS_KEY_ID=your_access_key_id_here        # 阿里云对象存储 AK
ALIYUN_OSS_ACCESS_KEY_SECRET=your_access_key_secret_here# 阿里云对象存储 SK
ALIYUN_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com        # OSS 区域地址
ALIYUN_OSS_BUCKET=your-bucket-name                      # 桶名（存图片/视频）

# ---------- 阿里云 SMS 短信服务（代码正常写，不测试） ----------
ALIYUN_SMS_ACCESS_KEY_ID=                               # 短信服务 AK（本项目未实际启用）
ALIYUN_SMS_ACCESS_KEY_SECRET=                           # 短信服务 SK
ALIYUN_SMS_SIGN_NAME=                                   # 短信签名
ALIYUN_SMS_TEMPLATE_CODE=                               # 短信模板编号

# ---------- 支付宝支付（代码正常写，不测试） ----------
ALIPAY_APP_ID=                                          # 支付宝应用 ID
ALIPAY_PRIVATE_KEY=                                     # 应用私钥
ALIPAY_PUBLIC_KEY=                                      # 支付宝公钥
ALIPAY_NOTIFY_URL=https://your-domain.com/api/pay/notify# 支付异步通知地址
ALIPAY_RETURN_URL=https://your-domain.com/pay/return    # 支付完成跳回地址

# ---------- 腾讯云 COS 对象存储（代码正常写，不测试） ----------
TENCENT_COS_SECRET_ID=                                  # 腾讯云 COS 密钥 ID
TENCENT_COS_SECRET_KEY=                                 # 腾讯云 COS 密钥 Key
TENCENT_COS_REGION=ap-guangzhou                         # COS 地域
TENCENT_COS_BUCKET=your-bucket-1234567890               # COS 桶名

# ---------- 腾讯云 VOD 视频点播（代码正常写，不测试） ----------
TENCENT_VOD_SECRET_ID=                                  # 视频点播密钥 ID
TENCENT_VOD_SECRET_KEY=                                 # 视频点播密钥 Key
TENCENT_VOD_REGION=ap-guangzhou                         # 点播地域
TENCENT_VOD_SUB_APP_ID=                                 # 点播子应用 ID

# ---------- MySQL 数据库 ----------
MYSQL_HOST=localhost                                    # MySQL 地址
MYSQL_PORT=3306                                         # MySQL 端口
MYSQL_USER=root                                         # MySQL 用户名
MYSQL_PASSWORD=your_mysql_password                      # MySQL 密码
MYSQL_DATABASE=tjxt                                     # 默认数据库名（实际各服务用自己的库，如 tj_user/tj_course）
MYSQL_CHARSET=utf8mb4                                   # 字符集，支持 emoji
MYSQL_MAX_IDLE_CONNS=10                                 # 连接池最大空闲连接数
MYSQL_MAX_OPEN_CONNS=100                                # 连接池最大打开连接数

# ---------- Redis 缓存 ----------
REDIS_HOST=localhost                                    # Redis 地址
REDIS_PORT=6379                                         # Redis 端口
REDIS_PASSWORD=                                         # Redis 密码（空=无密码）
REDIS_DB=0                                              # 使用第几个逻辑库
REDIS_POOL_SIZE=10                                      # 连接池大小

# ---------- MongoDB 文档数据库 ----------
MONGO_URI=mongodb://localhost:27017                     # MongoDB 连接串
MONGO_DB=tj_aigc                                        # AI 聊天记录使用的库
MONGO_USER=                                             # MongoDB 用户名
MONGO_PASSWORD=                                         # MongoDB 密码

# ---------- Elasticsearch 搜索引擎 ----------
ES_URL=http://localhost:9200                            # ES 地址
ES_USER=elastic                                         # ES 用户名
ES_PASSWORD=your_es_password                            # ES 密码
ES_INDEX_PREFIX=tjxt_                                   # 索引名前缀

# ---------- RabbitMQ 消息队列 ----------
RABBITMQ_URL=amqp://admin:admin123@localhost:5672       # RabbitMQ 连接串
RABBITMQ_EXCHANGE=tjxt.exchange                         # 交换机名
RABBITMQ_QUEUE_PREFIX=tjxt.                             # 队列名前缀

# ---------- Nacos 配置中心 & 服务注册 ----------
NACOS_ADDR=localhost:8848                               # Nacos 地址
NACOS_USER=nacos                                        # Nacos 用户名
NACOS_PASSWORD=nacos                                    # Nacos 密码
NACOS_NAMESPACE=                                        # 命名空间（空=public）
NACOS_GROUP=DEFAULT_GROUP                               # 分组

# ---------- JWT 认证 ----------
JWT_SECRET=your-jwt-secret-key-please-change-in-production # JWT 签名密钥（生产必须改）
JWT_EXPIRE_HOURS=24                                     # 访问令牌有效期（小时）
JWT_REFRESH_EXPIRE_DAYS=7                               # 刷新令牌有效期（天）

# ---------- RAG 知识库配置 ----------
RAG_ENABLED=true                                        # 是否启用 RAG 知识库
RAG_EMBEDDING_API_KEY=sk-your_embedding_api_key_here    # 向量化 API Key（空则复用 DashScope）
RAG_EMBEDDING_MODEL=text-embedding-v2                   # 向量模型
RAG_QDRANT_URL=http://localhost:6333                    # Qdrant 向量数据库地址
RAG_QDRANT_COLLECTION=rag_knowledge                     # Qdrant 集合名
RAG_COHERE_API_KEY=                                     # Cohere 精排 API Key（空则跳过精排）
RAG_RERANK_MODEL=rerank-multilingual-v2.0               # 精排模型
RAG_KNOWLEDGE_BASE_DIR=../../rag知识库                  # 知识库 Markdown 目录
RAG_CHUNK_SIZE=512                                      # 分块大小（字符）
RAG_CHUNK_OVERLAP=50                                    # 分块重叠（字符）

# ---------- 服务配置 ----------
SERVICE_NAME=tianji-gateway                             # 当前服务名
SERVICE_PORT=10010                                      # 当前服务端口

# ---------- 日志配置 ----------
LOG_LEVEL=info                                          # 日志级别：debug/info/warn/error
LOG_FILE_PATH=./logs                                    # 日志目录
LOG_MAX_SIZE=100                                        # 单个日志文件最大 MB
LOG_MAX_BACKUPS=7                                       # 保留几个备份
LOG_MAX_AGE=30                                          # 日志保留天数

# ---------- 限流配置 ----------
RATE_LIMIT_ENABLED=true                                 # 是否开启限流
RATE_LIMIT_RATE=100                                     # 每秒允许请求数
RATE_LIMIT_BURST=200                                    # 允许的突发量

# ---------- 其他配置 ----------
TZ=Asia/Shanghai                                        # 时区
```

---

## 5. 第 3 步：所有 `etc/*.yaml` —— 大白话：每个服务的“控制面板”

### 5.1 `app/gateway/etc/gateway.yaml` —— 网关的配置

```yaml
Name: tj-gateway                    # 服务名（注册到 Nacos 用）
Host: 0.0.0.0                       # 监听所有网卡，外部才能访问
Port: 10010                         # 网关端口；前端只认这个端口

# JWT 认证
Auth:
  AccessSecret: tjxt-go-jwt-secret-2024  # JWT 签名密钥（示例值，生产要改）
  AccessExpire: 86400                    # 过期时间：86400 秒 = 24 小时

# Nacos 服务注册中心
Nacos:
  Host: localhost                   # Nacos 地址
  Port: 8848                        # Nacos 端口
  NamespaceID: ""                   # 命名空间，空表示 public
  Group: DEFAULT_GROUP              # 分组
  Username: nacos                   # Nacos 用户名
  Password: nacos                   # Nacos 密码
  LogDir: /tmp/nacos/log            # Nacos 客户端日志目录
  CacheDir: /tmp/nacos/cache        # Nacos 客户端缓存目录
  LogLevel: info                    # 日志级别

# 服务名 -> 路由前缀映射（从 Nacos 动态发现实例）
Services:
  auth-api: /auth                   # 访问 /auth/...  → 转发到 auth-api 服务
  user-api: /user                   # 访问 /user/...  → 转发到 user-api 服务
  course-api: /course               # 访问 /course/... → 转发到 course-api 服务
  aigc-api: /aigc                   # 访问 /aigc/...  → 转发到 aigc-api 服务
  search-api: /search               # 访问 /search/... → 转发到 search-api 服务
  message-api: /message             # 访问 /message/... → 转发到 message-api 服务
  trade-api: /trade                 # 访问 /trade/... → 转发到 trade-api 服务
  learning-api: /learning           # 访问 /learning/... → 转发到 learning-api 服务
  remark-api: /remark               # 访问 /remark/... → 转发到 remark-api 服务
  media-api: /media                 # 访问 /media/... → 转发到 media-api 服务
  exam-api: /exam                   # 访问 /exam/... → 转发到 exam-api 服务
  pay-api: /pay                     # 访问 /pay/... → 转发到 pay-api 服务
  promotion-api: /promotion         # 访问 /promotion/... → 转发到 promotion-api 服务
  data-api: /data                   # 访问 /data/... → 转发到 data-api 服务

# 日志
Log:
  Mode: console                     # 输出到控制台
  Level: info                       # 日志级别
```

### 5.2 `app/user/api/etc/user.yaml` —— 用户服务的配置

```yaml
Name: user-api                      # 服务名
Host: 0.0.0.0                       # 监听地址
Port: 8082                          # 用户服务端口

Auth:
  AccessSecret: tjxt-go-jwt-secret-2024  # JWT 密钥
  AccessExpire: 86400                    # 过期 24 小时

MySQL:
  DataSource: root:12345678@tcp(localhost:3306)/tj_user?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai
  # 上面这行是 GORM 的 DSN：用户名:密码@tcp(地址:端口)/数据库?参数
  # tj_user 是用户库；parseTime=True 表示把数据库时间转成 Go 的 time.Time

Redis:
  Host: localhost:6379              # Redis 地址
  Type: node                        # 单机模式
  Pass: ""                          # 密码
  Key: user                         # key 前缀

UserRpc:
  Target: localhost:9082            # 用户 gRPC 服务地址（API 服务调用 RPC 用）

Log:
  Mode: console                     # 控制台日志
  Level: info                       # 日志级别

Nacos:
  Host: localhost                   # Nacos 地址
  Port: 8848                        # Nacos 端口
  NamespaceID: ""                   # 命名空间
  Group: DEFAULT_GROUP              # 分组
  Username: nacos                   # 用户名
  Password: nacos                   # 密码
  LogDir: /tmp/nacos/log            # 日志目录
  CacheDir: /tmp/nacos/cache        # 缓存目录
  LogLevel: info                    # 日志级别
```

### 5.3 `app/course/api/etc/course.yaml` —— 课程服务的配置

```yaml
Name: course-api                    # 服务名
Host: 0.0.0.0                       # 监听地址
Port: 8083                          # 课程服务端口

MySQL:
  DataSource: root:12345678@tcp(localhost:3306)/tj_course?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai
  # 课程库是 tj_course，注意和用户库 tj_user 分开

Redis:
  Host: localhost:6379              # Redis 地址
  Type: node                        # 单机
  Pass: ""                          # 密码
  Key: course                       # key 前缀

Nacos:
  Host: localhost                   # Nacos 地址
  Port: 8848                        # 端口
  NamespaceID: ""                   # 命名空间
  Group: DEFAULT_GROUP              # 分组
  Username: nacos                   # 用户名
  Password: nacos                   # 密码
  LogDir: /tmp/nacos/log            # 日志目录
  CacheDir: /tmp/nacos/cache        # 缓存目录
  LogLevel: info                    # 日志级别
```

### 5.4 `app/aigc/api/etc/aigc.yaml` —— AI 服务的配置（重点）

```yaml
Name: aigc-api                      # 服务名
Host: 0.0.0.0                       # 监听地址
Port: 8094                          # AI 服务端口
Timeout: 120000                     # 请求超时 120 秒；AI 生成慢，所以给很长

Auth:
  AccessSecret: tjxt-go-jwt-secret-2024  # JWT 密钥
  AccessExpire: 86400                    # 过期 24 小时

# AI 模型配置
AI:
  DashScope:
    ApiKey: sk-你的通义千问Key       # 这里原本是真实 Key，本文档已脱敏
    Model: qwen-max                  # 使用 qwen-max 模型（效果最好，也最贵）
  DeepSeek:
    ApiKey: sk-你的DeepSeekKey       # DeepSeek Key（备用）
    BaseUrl: https://api.deepseek.com# DeepSeek 接口地址
    Model: deepseek-chat             # DeepSeek 模型名

# MongoDB（对话记忆）
MongoDB:
  URI: mongodb://localhost:27017     # MongoDB 地址
  DB: tj_aigc                        # 数据库名

# MySQL（课程数据查询）
MySQL:
  DSN: root:12345678@tcp(127.0.0.1:3306)/tj_course?charset=utf8mb4&parseTime=True&loc=Local
  # AI 服务直连课程库，因为工具要查课程

Redis:
  Host: localhost:6379               # Redis 地址
  Type: node                         # 单机
  Pass: ""                           # 密码
  Key: aigc-api                      # key 前缀

Log:
  Mode: console                      # 控制台日志
  Level: info                        # 日志级别

Nacos:
  Host: localhost                    # Nacos 地址
  Port: 8848                         # 端口
  NamespaceID: ""                    # 命名空间
  Group: DEFAULT_GROUP               # 分组
  Username: nacos                    # 用户名
  Password: nacos                    # 密码
  LogDir: /tmp/nacos/log             # 日志目录
  CacheDir: /tmp/nacos/cache         # 缓存目录
  LogLevel: info                     # 日志级别

# MCP 外部工具服务器（可选）
MCP:
  server-filesystem: '{"command":"npx","args":["-y","@modelcontextprotocol/server-filesystem","C:\\agent\\go-天机学堂"]}'
  # 上面这行：启动一个文件系统 MCP 服务器，让 AI 能读写指定目录
  server-pdf: '{"command":"npx","args":["-y","@modelcontextprotocol/server-pdf"]}'
  # PDF 读取 MCP 服务器
  fetch-server: '{"command":"npx","args":["-y","mcp-fetch-server"]}'
  # 抓取网页的 MCP 服务器
  server-puppeteer: '{"command":"npx","args":["-y","@modelcontextprotocol/server-puppeteer"],"env":{"PUPPETEER_EXECUTABLE_PATH":"C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe"}}'
  # 浏览器自动化 MCP 服务器，指定 Edge 路径

# RAG 知识库配置
RAG:
  Enabled: true                      # 启用 RAG
  EmbeddingAPIKey: ""                # 空 = 复用 DashScope.ApiKey
  EmbeddingModel: text-embedding-v2  # 向量模型
  EmbeddingBase: https://dashscope.aliyuncs.com/compatible-mode/v1  # Embedding 接口
  EmbeddingDim: 1536                 # 向量维度
  QdrantURL: http://localhost:6333   # Qdrant 地址
  QdrantCollection: rag_knowledge    # 集合名
  CohereAPIKey: ""                   # Cohere Key（空=不精排）
  RerankModel: rerank-multilingual-v2.0 # 精排模型
  RerankTopN: 3                      # 精排后保留 3 条
  SearchTopK: 10                     # 先召回 10 条
  KnowledgeBaseDir: ""               # 知识库目录（运行时指定）
```

---

## 6. 第 4 步：`app/gateway/gateway.go` —— 大白话：整个系统的“总前台”

> 你只需要理解三件事：
> 1. 启动时去 Nacos 订阅所有服务（拿到每个服务的 IP:端口）。
> 2. 收到请求后，看 URL 前缀（`/aigc`、`/user`…）决定转发给谁。
> 3. 转发前把 `/aigc` 前缀去掉，所以后端实际收到的是 `/chat/stream`。

```go
package main                              // main 包：编译后是一个可执行程序

import (                                  // 导入需要用到的库
	"flag"                                // 解析命令行参数，比如 -f 指定配置文件
	"fmt"                                 // 格式化输出
	"net/http"                            // HTTP 服务器和反向代理
	"net/http/httputil"                   // 提供 ReverseProxy 反向代理
	"net/url"                             // 解析目标服务地址
	"strings"                             // 字符串处理，判断路径前缀
	"sync"                                // 并发安全的 Map（缓存代理对象）

	"github.com/zeromicro/go-zero/core/conf"  // go-zero 的配置加载
	"github.com/zeromicro/go-zero/core/logx"  // go-zero 的日志

	"tjxt/pkg/nacos"                      // 自己封装的 Nacos 客户端
)

type GatewayConfig struct {               // 对应 gateway.yaml 的结构
	Name     string                       // 服务名
	Host     string                       // 监听地址
	Port     int                          // 监听端口
	Nacos    nacos.NacosConfig            // Nacos 配置
	Services map[string]string            // key=服务名，value=路由前缀，如 aigc-api -> /aigc
	Log      struct {                     // 日志配置
		Mode  string                      // 输出模式
		Level string                      // 日志级别
	}
}

// dynamicProxyManager 动态代理管理器
type dynamicProxyManager struct {
	discovery *nacos.ServiceDiscovery     // 服务发现器：根据服务名找实例
	proxies   sync.Map                    // 缓存已经创建好的代理：serviceName -> *httputil.ReverseProxy，sync.Map 并发安全
}

func main() {                             // 程序入口
	var configFile string                 // 存放配置文件路径
	flag.StringVar(&configFile, "f", "app/gateway/etc/gateway.yaml", "config file")
	// 定义 -f 参数，默认值 app/gateway/etc/gateway.yaml
	flag.Parse()                          // 真正解析命令行参数

	var c GatewayConfig                   // 创建配置对象
	conf.MustLoad(configFile, &c)         // 读取 YAML 并填充到 c；失败会 panic

	// 1. 创建 Nacos NamingClient
	namingClient, err := nacos.NewNamingClient(c.Nacos) // 连接 Nacos
	if err != nil {                       // 连接失败
		logx.Errorf("创建 Nacos 客户端失败: %v", err) // 打日志
		panic(fmt.Sprintf("创建 Nacos 客户端失败: %v", err)) // 直接崩溃，因为网关没 Nacos 无法工作
	}

	// 2. 创建服务发现管理器
	discovery := nacos.NewServiceDiscovery(namingClient, c.Nacos.Group)
	// 传入 Nacos 客户端和分组，后续用它查实例

	// 3. 订阅所有服务
	serviceNames := make([]string, 0, len(c.Services)) // 预分配切片，容量=服务数量
	for name := range c.Services {                    // 遍历配置里的服务名
		serviceNames = append(serviceNames, name)     // 收集成列表
	}
	if err := discovery.Subscribe(serviceNames); err != nil { // 向 Nacos 订阅这些服务
		logx.Errorf("订阅 Nacos 服务失败: %v", err)   // 失败打日志
		panic(fmt.Sprintf("订阅 Nacos 服务失败: %v", err)) // 订阅失败也启动不了
	}

	// 4. 构建动态代理管理器
	dpm := &dynamicProxyManager{discovery: discovery} // 把服务发现器放进去

	// 5. 构建路由前缀 -> 服务名映射
	prefixToService := make(map[string]string)        // 创建 map
	for svcName, prefix := range c.Services {         // 遍历服务名->前缀
		prefixToService[prefix] = svcName             // 反过来存：/aigc -> aigc-api
	}

	mux := http.NewServeMux()                         // 创建 HTTP 路由多路复用器

	// 健康检查
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))                         // 访问 /health 直接返回 OK，供监控探活
	})

	// 处理所有代理请求
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handleDynamicProxy(w, r, prefixToService, dpm) // 所有其他路径都交给动态代理函数
	})

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)      // 拼出监听地址，如 0.0.0.0:10010
	fmt.Printf("网关启动在端口 %d (Nacos 动态路由)\n", c.Port)
	if err := http.ListenAndServe(addr, corsMiddleware(mux)); err != nil { // 启动 HTTP 服务，套上 CORS 中间件
		logx.Errorf("网关启动失败: %v", err)          // 启动失败打日志
	}
}

func corsMiddleware(next http.Handler) http.Handler { // CORS 中间件：允许浏览器跨域访问
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // 返回一个处理函数
		origin := r.Header.Get("Origin")              // 取出请求来源
		if origin == "" {                             // 没有 Origin（比如 curl）
			origin = "*"                              // 允许所有来源
		}
		w.Header().Set("Access-Control-Allow-Origin", origin) // 允许这个来源
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS") // 允许的方法
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, requestId") // 允许的请求头
		w.Header().Set("Access-Control-Allow-Credentials", "true") // 允许携带 Cookie
		w.Header().Set("Access-Control-Max-Age", "86400")          // 预检结果缓存 1 天

		if r.Method == http.MethodOptions {           // 浏览器预检请求
			w.WriteHeader(http.StatusNoContent)       // 返回 204，不进入业务
			return                                    // 结束
		}

		next.ServeHTTP(w, r)                          // 非预检请求，交给下一个处理器
	})
}

func handleDynamicProxy(
	w http.ResponseWriter, r *http.Request,
	prefixToService map[string]string,
	dpm *dynamicProxyManager,
) {
	path := r.URL.Path                               // 拿到请求路径，如 /aigc/chat/stream

	for prefix, serviceName := range prefixToService { // 遍历所有前缀
		if strings.HasPrefix(path, prefix+"/") || path == prefix { // 路径匹配前缀
			// 从 Nacos 获取一个健康实例
			instance, err := dpm.discovery.GetOneInstance(serviceName) // 让 Nacos 负载均衡挑一个
			if err != nil || instance == nil {                        // 没有可用实例
				logx.Errorf("服务 %s 无可用实例: %v", serviceName, err)
				http.Error(w, "service unavailable", http.StatusServiceUnavailable) // 返回 503
				return
			}

			target := fmt.Sprintf("http://%s:%d", instance.Ip, instance.Port) // 拼出目标地址
			targetURL, _ := url.Parse(target)                                 // 解析成 URL 对象

			// 获取或创建代理
			proxy, _ := dpm.proxies.LoadOrStore(serviceName, httputil.NewSingleHostReverseProxy(targetURL))
			// LoadOrStore：有就取，没有就创建；每个服务只创建一个代理
			p := proxy.(*httputil.ReverseProxy) // 类型断言成反向代理

			// 去掉前缀，例如 /auth/login -> /login
			r.URL.Path = strings.TrimPrefix(path, prefix) // 去掉 /aigc
			if r.URL.Path == "" {                          // 如果去完变空
				r.URL.Path = "/"                           // 补成根路径
			}
			r.URL.Host = targetURL.Host                    // 设置目标 Host
			r.Host = targetURL.Host                        // 设置请求 Host（有些服务会校验）

			fmt.Printf("转发: %s -> %s%s\n", path, target, r.URL.Path) // 控制台打印转发日志
			p.ServeHTTP(w, r)                              // 真正转发
			return                                         // 转发完就结束，不再匹配其他前缀
		}
	}

	fmt.Printf("未匹配任何服务: %s\n", path)               // 所有前缀都不匹配
	http.Error(w, "service not found", http.StatusNotFound) // 返回 404
}
```

**读完你要能回答**：
- 为什么前端访问 `/aigc/chat/stream`，后端 `aigc` 服务收到的却是 `/chat/stream`？
  - 因为网关在转发前执行了 `strings.TrimPrefix(path, prefix)`。
- 网关怎么知道 `aigc-api` 在哪台机器？
  - 启动时通过 Nacos 订阅，运行时 `GetOneInstance` 取健康实例。

---

## 7. 第 5 步：`pkg/nacos/` —— 大白话：微服务的“通讯录”

Nacos 有两个作用：
1. **注册**：每个服务启动时告诉 Nacos“我叫 user-api，我在 192.168.1.5:8082”。
2. **发现**：网关问 Nacos“aigc-api 现在有哪些可用实例？”

### 7.1 `pkg/nacos/config.go` —— Nacos 连接配置 & 创建客户端

```go
package nacos                            // 包名 nacos

import (                                 // 导入 Nacos SDK
	"github.com/nacos-group/nacos-sdk-go/v2/clients"          // 创建客户端的工厂
	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client" // 命名服务客户端接口
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"  // 常量（超时、命名空间等）
	"github.com/nacos-group/nacos-sdk-go/v2/vo"               // 值对象（请求参数）
)

// NacosConfig Nacos 连接配置
type NacosConfig struct {
	Host        string `json:",optional"` // Nacos 主机
	Port        uint64 `json:",optional"` // Nacos 端口
	NamespaceID string `json:",optional"` // 命名空间 ID
	Group       string `json:",optional"` // 分组
	Username    string `json:",optional"` // 用户名
	Password    string `json:",optional"` // 密码
	LogDir      string `json:",optional"` // 日志目录
	CacheDir    string `json:",optional"` // 缓存目录
	LogLevel    string `json:",optional"` // 日志级别
}

// DefaultNacosConfig 返回默认 Nacos 配置
func DefaultNacosConfig() NacosConfig { // 当配置为空时使用
	return NacosConfig{                  // 返回一个填好默认值的结构体
		Host:     "localhost",           // 默认地址
		Port:     8848,                  // 默认端口
		Group:    "DEFAULT_GROUP",       // 默认分组
		Username: "nacos",               // 默认用户名
		Password: "nacos",               // 默认密码
		LogDir:   "/tmp/nacos/log",      // 默认日志目录
		CacheDir: "/tmp/nacos/cache",    // 默认缓存目录
		LogLevel: "info",                // 默认日志级别
	}
}

// NewNamingClient 创建 Nacos NamingClient（服务注册/发现）
func NewNamingClient(c NacosConfig) (naming_client.INamingClient, error) { // 返回接口和错误
	if c.Host == "" {                    // 如果没配 Host
		c = DefaultNacosConfig()         // 用默认配置
	}

	serverConfigs := []constant.ServerConfig{ // Nacos 服务端地址列表
		*constant.NewServerConfig(c.Host, c.Port), // 根据 Host/Port 创建
	}

	opts := []constant.ClientOption{     // 客户端选项
		constant.WithNamespaceId(c.NamespaceID),     // 设置命名空间
		constant.WithTimeoutMs(5000),               // 超时 5 秒
		constant.WithNotLoadCacheAtStart(true),     // 启动时不加载本地缓存，避免读到旧数据
	}

	if c.LogDir != "" {                  // 如果配置了日志目录
		opts = append(opts, constant.WithLogDir(c.LogDir)) // 加进选项
	}
	if c.CacheDir != "" {                // 如果配置了缓存目录
		opts = append(opts, constant.WithCacheDir(c.CacheDir)) // 加进选项
	}
	if c.LogLevel != "" {                // 如果配置了日志级别
		opts = append(opts, constant.WithLogLevel(c.LogLevel)) // 加进选项
	}
	if c.Username != "" {                // 如果配置了用户名
		opts = append(opts, constant.WithUsername(c.Username)) // 加进选项
	}
	if c.Password != "" {                // 如果配置了密码
		opts = append(opts, constant.WithPassword(c.Password)) // 加进选项
	}

	clientConfig := *constant.NewClientConfig(opts...) // 根据选项创建客户端配置

	return clients.NewNamingClient(vo.NacosClientParam{ // 创建命名服务客户端
		ClientConfig:  &clientConfig,      // 客户端配置
		ServerConfigs: serverConfigs,      // 服务端地址
	})
}
```

### 7.2 `pkg/nacos/discovery.go` —— 网关用的“查通讯录”工具

```go
package nacos                            // 包名

import (                                 // 导入
	"fmt"                                // 格式化错误
	"sync"                               // 读写锁，保护缓存

	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client" // 命名客户端接口
	"github.com/nacos-group/nacos-sdk-go/v2/model"                 // 实例模型
	"github.com/nacos-group/nacos-sdk-go/v2/vo"                    // 请求参数
	"github.com/zeromicro/go-zero/core/logx"                       // 日志
)

// ServiceDiscovery 服务发现管理器（供网关使用）
type ServiceDiscovery struct {
	client naming_client.INamingClient    // Nacos 客户端
	group  string                         // 分组

	mu    sync.RWMutex                    // 读写锁：保护 cache
	cache map[string][]model.Instance     // 本地缓存：服务名 -> 实例列表
}

// NewServiceDiscovery 创建服务发现管理器
func NewServiceDiscovery(client naming_client.INamingClient, group string) *ServiceDiscovery {
	if group == "" {                      // 分组为空
		group = "DEFAULT_GROUP"           // 用默认分组
	}
	return &ServiceDiscovery{             // 返回对象
		client: client,                   // 保存客户端
		group:  group,                    // 保存分组
		cache:  make(map[string][]model.Instance), // 初始化缓存
	}
}

// Subscribe 订阅服务变化
func (sd *ServiceDiscovery) Subscribe(serviceNames []string) error { // 传入要订阅的服务名
	for _, name := range serviceNames {                               // 逐个订阅
		// 先拉取一次全量实例
		instances, err := sd.client.SelectAllInstances(vo.SelectAllInstancesParam{
			ServiceName: name,        // 服务名
			GroupName:   sd.group,    // 分组
		})
		if err != nil {               // 拉取失败
			logx.Errorf("首次拉取服务 %s 实例失败: %v", name, err)
			continue                  // 跳过这个服务，继续下一个
		}
		sd.mu.Lock()                  // 加写锁
		sd.cache[name] = filterHealthy(instances) // 只保留健康实例，写入缓存
		sd.mu.Unlock()                // 解锁
		logx.Infof("服务 %s 初始实例数: %d (健康: %d)", name, len(instances), len(filterHealthy(instances)))

		// 订阅后续变化
		err = sd.client.Subscribe(&vo.SubscribeParam{ // 向 Nacos 注册回调
			ServiceName: name,        // 服务名
			GroupName:   sd.group,    // 分组
			SubscribeCallback: func(services []model.Instance, err error) { // 实例变化时回调
				if err != nil {   // 回调报错
					logx.Errorf("服务 %s 订阅回调错误: %v", name, err)
					return        // 结束
				}
				healthy := filterHealthy(services) // 过滤健康实例
				sd.mu.Lock()                       // 加写锁
				sd.cache[name] = healthy           // 更新缓存
				sd.mu.Unlock()                     // 解锁
				logx.Infof("服务 %s 实例更新, 健康实例数: %d", name, len(healthy))
			},
		})
		if err != nil {               // 订阅失败
			return fmt.Errorf("订阅服务 %s 失败: %w", name, err) // 返回错误
		}
	}
	return nil                        // 全部成功
}

// GetOneInstance 获取一个健康实例（Nacos 内置负载均衡）
func (sd *ServiceDiscovery) GetOneInstance(serviceName string) (*model.Instance, error) {
	instance, err := sd.client.SelectOneHealthyInstance(vo.SelectOneHealthInstanceParam{
		ServiceName: serviceName,     // 服务名
		GroupName:   sd.group,        // 分组
	})
	if err != nil {                   // 查不到
		return nil, err               // 返回错误
	}
	return instance, nil              // 返回选中的实例
}

// GetInstances 获取某服务的所有健康实例
func (sd *ServiceDiscovery) GetInstances(serviceName string) []model.Instance {
	sd.mu.RLock()                     // 加读锁
	defer sd.mu.RUnlock()             // 函数结束解锁
	return sd.cache[serviceName]      // 从缓存返回
}

func filterHealthy(instances []model.Instance) []model.Instance { // 过滤健康且启用的实例
	var healthy []model.Instance      // 结果切片
	for _, inst := range instances {  // 遍历
		if inst.Healthy && inst.Enable { // 健康 且 启用
			healthy = append(healthy, inst) // 加入结果
		}
	}
	return healthy                    // 返回
}
```

### 7.3 `pkg/nacos/register.go` —— 每个服务启动时“登记自己”

```go
package nacos                            // 包名

import (                                 // 导入
	"fmt"                                // 格式化
	"net"                                // 获取本机 IP
	"os"                                 // 监听系统信号
	"os/signal"                          // 信号处理
	"syscall"                            // 系统调用常量
	"time"                               // 重试等待

	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client" // Nacos 客户端
	"github.com/nacos-group/nacos-sdk-go/v2/vo"                    // 请求参数
	"github.com/zeromicro/go-zero/core/logx"                       // 日志
)

// RegisterParams 服务注册参数
type RegisterParams struct {
	ServiceName string              // 服务名，如 aigc-api
	IP          string              // 本机 IP（空=自动获取）
	Port        uint64              // 服务端口
	Group       string              // 分组
	Metadata    map[string]string   // 元数据，如 {"type":"api","prefix":"/aigc"}
}

// RegisterAndDeregister 注册服务并监听退出信号自动注销
// 返回的函数用于手动注销
func RegisterAndDeregister(client naming_client.INamingClient, params RegisterParams) func() {
	ip := params.IP                 // 优先用传入的 IP
	if ip == "" {                   // 没传
		ip = getLocalIP()           // 自动获取本机出口 IP
	}

	group := params.Group           // 分组
	if group == "" {                // 没传
		group = "DEFAULT_GROUP"     // 默认
	}

	// 重试注册（Nacos 客户端 gRPC 连接建立需要时间，避免时序竞争）
	var success bool                // 是否成功
	var err error                   // 最后一次错误
	for i := 0; i < 10; i++ {       // 最多重试 10 次
		success, err = client.RegisterInstance(vo.RegisterInstanceParam{
			Ip:          ip,        // 本机 IP
			Port:        params.Port, // 端口
			ServiceName: params.ServiceName, // 服务名
			GroupName:   group,     // 分组
			Weight:      10,        // 权重（负载均衡用）
			Enable:      true,      // 启用
			Healthy:     true,      // 健康
			Ephemeral:   true,      // 临时实例（服务下线自动删除）
			Metadata:    params.Metadata, // 元数据
		})
		if success && err == nil {  // 成功
			break                   // 跳出重试
		}
		time.Sleep(500 * time.Millisecond) // 等 0.5 秒再试
	}
	if !success || err != nil {     // 最终失败
		logx.Errorf("注册 Nacos 服务失败: %s, err: %v", params.ServiceName, err)
		return func() {}            // 返回空函数，避免调用方 panic
	}
	logx.Infof("已注册到 Nacos: %s -> %s:%d", params.ServiceName, ip, params.Port)

	deregister := func() {          // 注销函数
		_, err := client.DeregisterInstance(vo.DeregisterInstanceParam{
			Ip:          ip,        // IP
			Port:        params.Port, // 端口
			ServiceName: params.ServiceName, // 服务名
			GroupName:   group,     // 分组
			Ephemeral:   true,      // 临时实例
		})
		if err != nil {             // 注销失败
			logx.Errorf("注销 Nacos 服务失败: %s, err: %v", params.ServiceName, err)
		} else {                    // 成功
			logx.Infof("已从 Nacos 注销: %s", params.ServiceName)
		}
	}

	go func() {                     // 开一个 goroutine 监听退出信号
		ch := make(chan os.Signal, 1) // 信号通道
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM) // 监听 Ctrl+C 和 kill
		<-ch                        // 阻塞等待信号
		deregister()                // 收到信号后注销
	}()

	return deregister               // 返回注销函数，调用方可手动注销
}

// getLocalIP 获取本机对外 IP
func getLocalIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80") // UDP 拨号不会真的发包，只用来拿出口 IP
	if err != nil {                 // 失败
		return "127.0.0.1"          // 退回本机回环地址
	}
	defer conn.Close()              // 关闭连接
	localAddr := conn.LocalAddr().(*net.UDPAddr) // 取本地地址
	return localAddr.IP.String()    // 转成字符串
}

// GetServiceAddress 获取服务的地址字符串
func GetServiceAddress(ip string, port uint64) string {
	return fmt.Sprintf("%s:%d", ip, port) // 拼成 ip:port
}
```

---

## 8. 第 6 步：`common/` 公共底座 —— 大白话：所有服务共用的“工具箱”

### 8.1 `common/core/errorx/errorx.go` —— 错误码字典

> 为什么先看它？因为后面每个 handler 都会 `return errorx.NewBadRequestError(...)`。先认识错误类型，后面就不慌。

```go
package errorx                           // 包名

import "fmt"                             // 格式化错误信息

// 错误码定义（对齐Java项目的错误体系）
const (                                  // 常量块
	CodeSuccess      = 200               // 成功
	CodeFailed       = 0                 // 通用失败
	CodeBadRequest   = 400               // 请求参数错误
	CodeUnauthorized = 401               // 未认证（没登录）
	CodeForbidden    = 403               // 无权限
	CodeNotFound     = 404               // 资源不存在
	CodeInternal     = 500               // 服务器内部错误
)

// CommonError 通用业务错误
type CommonError struct {
	Code    int                          // 业务错误码
	Message string                       // 错误消息
}

func (e *CommonError) Error() string {   // 实现 error 接口
	return fmt.Sprintf("[%d] %s", e.Code, e.Message) // 输出 [码] 消息
}

func NewCommonError(code int, msg string) *CommonError { // 构造函数
	return &CommonError{Code: code, Message: msg}       // 返回指针
}

// BadRequestError 请求参数错误
type BadRequestError struct {
	Message string                       // 错误消息
}

func (e *BadRequestError) Error() string { // 实现 error 接口
	return e.Message                     // 直接返回消息
}

func NewBadRequestError(msg string) *BadRequestError { // 构造函数
	return &BadRequestError{Message: msg}              // 返回指针
}

// UnauthorizedError 未认证错误
type UnauthorizedError struct {
	Message string                       // 错误消息
}

func (e *UnauthorizedError) Error() string { // 实现 error 接口
	return e.Message
}

func NewUnauthorizedError(msg string) *UnauthorizedError { // 构造函数
	return &UnauthorizedError{Message: msg}
}

// ForbiddenError 无权限错误
type ForbiddenError struct {
	Message string                       // 错误消息
}

func (e *ForbiddenError) Error() string { // 实现 error 接口
	return e.Message
}

func NewForbiddenError(msg string) *ForbiddenError { // 构造函数
	return &ForbiddenError{Message: msg}
}

// NotFoundError 资源未找到
type NotFoundError struct {
	Message string                       // 错误消息
}

func (e *NotFoundError) Error() string { // 实现 error 接口
	return e.Message
}

func NewNotFoundError(msg string) *NotFoundError { // 构造函数
	return &NotFoundError{Message: msg}
}

// GetErrorCode 获取错误码
func GetErrorCode(err error) int {       // 传入任意 error
	switch err.(type) {                  // 根据具体类型判断
	case *CommonError:                   // 通用业务错误
		return err.(*CommonError).Code   // 返回它自己的 Code
	case *BadRequestError:               // 参数错误
		return CodeBadRequest            // 400
	case *UnauthorizedError:             // 未认证
		return CodeUnauthorized          // 401
	case *ForbiddenError:                // 无权限
		return CodeForbidden             // 403
	case *NotFoundError:                 // 未找到
		return CodeNotFound              // 404
	default:                             // 其他未知错误
		return CodeInternal              // 500
	}
}

// GetErrorMessage 获取错误消息
func GetErrorMessage(err error) string { // 传入任意 error
	switch e := err.(type) {             // 类型 switch，同时拿到具体变量 e
	case *CommonError:                   // 通用错误
		return e.Message
	case *BadRequestError:               // 参数错误
		return e.Message
	case *UnauthorizedError:             // 未认证
		return e.Message
	case *ForbiddenError:                // 无权限
		return e.Message
	case *NotFoundError:                 // 未找到
		return e.Message
	default:                             // 未知错误
		return err.Error()               // 用 error 接口自带的方法
	}
}
```

### 8.2 `common/core/response/response.go` —— 统一返回格式

> 前端 `request.ts` 里判断 `res.code === 200`，就是靠这个文件保证格式一致。

```go
package response                         // 包名

import (                                 // 导入
	"net/http"                           // HTTP 响应

	"github.com/zeromicro/go-zero/rest/httpx" // go-zero 的 JSON 响应工具
)

// R 统一响应结构（严格对齐Java的 R<T>）
type R[T any] struct {                   // 泛型结构体，T 是 data 的类型
	Code      int    `json:"code"`       // 业务状态码：200 成功，其它失败
	Msg       string `json:"msg"`        // 提示消息
	Data      T      `json:"data"`       // 业务数据
	RequestID string `json:"requestId"`  // 请求追踪 ID，方便排查日志
}

// PageDTO 分页响应结构（严格对齐Java的 PageDTO<T>）
type PageDTO[T any] struct {
	Total int64 `json:"total"`           // 总条数
	Pages int64 `json:"pages"`           // 总页数
	List  []T   `json:"list"`            // 当前页数据
}

const (                                  // 常量
	SuccessCode = 200                    // 成功码
	FailedCode  = 0                      // 失败码
	SuccessMsg  = "OK"                   // 成功消息
)

// Ok 成功响应（无数据）
func Ok(w http.ResponseWriter, r *http.Request) {
	httpx.OkJson(w, R[any]{              // 返回 HTTP 200 + JSON
		Code:      SuccessCode,          // code=200
		Msg:       SuccessMsg,           // msg=OK
		Data:      nil,                  // data=null
		RequestID: r.Header.Get("requestId"), // 从请求头拿追踪 ID
	})
}

// OkWithData 成功响应（带数据）
func OkWithData(w http.ResponseWriter, r *http.Request, data any) {
	httpx.OkJson(w, R[any]{              // 返回 JSON
		Code:      SuccessCode,          // 200
		Msg:       SuccessMsg,           // OK
		Data:      data,                 // 真正的数据
		RequestID: r.Header.Get("requestId"),
	})
}

// Fail 失败响应
func Fail(w http.ResponseWriter, r *http.Request, msg string) {
	httpx.OkJson(w, R[any]{              // 注意：HTTP 状态码仍是 200，业务码在 body 里
		Code:      FailedCode,           // 0 表示失败
		Msg:       msg,                  // 失败原因
		Data:      nil,                  // 无数据
		RequestID: r.Header.Get("requestId"),
	})
}

// FailWithCode 带错误码的失败响应
func FailWithCode(w http.ResponseWriter, r *http.Request, code int, msg string) {
	httpx.OkJson(w, R[any]{              // 返回 JSON
		Code:      code,                 // 自定义业务码，如 401
		Msg:       msg,                  // 消息
		Data:      nil,                  // 无数据
		RequestID: r.Header.Get("requestId"),
	})
}

// OkPage 分页成功响应
func OkPage[T any](w http.ResponseWriter, r *http.Request, total, pages int64, list []T) {
	OkWithData(w, r, PageDTO[T]{         // 复用 OkWithData
		Total: total,                    // 总条数
		Pages: pages,                    // 总页数
		List:  list,                     // 当前页列表
	})
}
```

### 8.3 `common/core/ctxdata/ctxdata.go` —— 从 context 里取当前用户

> 中间件校验 JWT 后，会把 `userId` 放进 `context`。业务代码通过这两个函数取出来，不用每个接口都解析一遍 token。

```go
package ctxdata                          // 包名

import "context"                         // 标准库 context

// GetUserId 从context中获取用户ID
func GetUserId(ctx context.Context) int64 {
	val := ctx.Value("userId")           // 取出中间件放进去的 userId
	if val == nil {                      // 没有（未登录）
		return 0                         // 返回 0
	}
	switch v := val.(type) {             // 类型 switch
	case int64:                          // 如果本来就是 int64
		return v
	case float64:                        // JWT 解析出来常是 float64
		return int64(v)                  // 转成 int64
	case int:                            // 如果是 int
		return int64(v)                  // 转成 int64
	default:                             // 其他类型
		return 0                         // 当作 0
	}
}

// GetUserType 从context中获取用户类型
func GetUserType(ctx context.Context) int {
	val := ctx.Value("userType")         // 取出 userType
	if val == nil {                      // 没有
		return 0                         // 返回 0
	}
	switch v := val.(type) {             // 类型 switch
	case int:                            // int
		return v
	case float64:                        // float64
		return int(v)
	case int64:                          // int64
		return int(v)
	default:                             // 其他
		return 0
	}
}
```

### 8.4 `common/core/constants/redis_keys.go` —— Redis key 命名规范

> 你不需要背，只要知道“Redis 的 key 都是按模块加前缀，避免冲突”。

```go
package constants                        // 包名

// Redis key 前缀常量（对齐Java项目各模块RedisConstants）

// 用户模块
const (
	UserVerifyCodeKey = "sms:user:code:phone:" // 用户验证码 key 前缀
)

// 课程模块
const (
	CategoryThirdNumberKey     = "CATEGORY:THIRD_NUMBER"                 // 一二级分类拥有的三级分类数量
	CourseSubjectAnswerProcess = "COURSE:SUBJECT:ANSWER_PROCESS_#{id}"   // 考试答题进度
	CourseNumCategoryKey       = "COURSE:COURSE_NUM_CATEGORY"            // 课程分类统计
	CategoryIdWithCourseKey    = "COURSE:CATEGORY_ID_WITH_COURSE"        // 有课程的分类 ID 列表
)

// 评论/点赞模块
const (
	LikesBizKeyPrefix   = "likes:set:biz:"   // 点赞业务 key 前缀
	LikesTimesKeyPrefix = "likes:times:type:" // 点赞次数 key 前缀
)

// 学习模块
const (
	SignRecordKeyPrefix  = "sign:uid:"  // 签到记录 key：sign:uid:{uid}:{yyyyMM}
	PointsBoardKeyPrefix = "boards:"    // 积分排行榜 key：boards:{yyyyMM}
)

// 数据看板模块
const (
	DataBoardKey = "DATA:BORAD:"         // 数据看板 key
	DataTop10Key = "DATA:TOP10:"         // TOP10 数据 key
	DataTodayKey = "DATA:TODAY:"         // 今日数据 key
)

// 促销模块
const (
	CouponCacheKeyPrefix     = "prs:coupon:"      // 优惠券缓存 key
	UserCouponCacheKeyPrefix = "prs:user:coupon:" // 用户优惠券缓存 key
)

// 通用模块
const (
	LoginTokenKey = "token:login:"       // 登录 token key 前缀
)
```

### 8.5 `common/middleware/auth.go` —— JWT 登录校验中间件

> 执行顺序：请求进来 → 中间件取 `Authorization` → 解析 JWT → 把 `userId` 放进 context → 放行到业务 handler。失败就直接返回 401。

```go
package middleware                       // 包名

import (                                 // 导入
	"context"                            // 上下文
	"net/http"                           // HTTP
	"strings"                            // 字符串处理

	"tjxt/common/core/errorx"            // 错误码
	"tjxt/common/core/response"          // 统一响应

	"github.com/golang-jwt/jwt/v5"       // JWT v5
)

// JWT 认证中间件
type AuthMiddleware struct {
	Secret string                        // JWT 签名密钥
}

func NewAuthMiddleware(secret string) *AuthMiddleware { // 构造函数
	return &AuthMiddleware{Secret: secret} // 返回中间件
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc { // 包装下一个 handler
	return func(w http.ResponseWriter, r *http.Request) { // 返回新的处理函数
		// 从Header获取token
		tokenStr := r.Header.Get("Authorization") // 标准写法：Authorization: Bearer xxx
		if tokenStr == "" {                        // 没有 Authorization
			tokenStr = r.Header.Get("token")       // 兼容自定义 token 头
		}
		if tokenStr == "" {                        // 还是空
			response.FailWithCode(w, r, errorx.CodeUnauthorized, "请先登录") // 返回 401
			return
		}

		// 去掉Bearer前缀
		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ") // 只保留 JWT 本身

		// 解析token
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			return []byte(m.Secret), nil // 用密钥验证签名
		})
		if err != nil || !token.Valid {    // 解析失败或 token 无效
			response.FailWithCode(w, r, errorx.CodeUnauthorized, "登录已过期，请重新登录")
			return
		}

		// 将claims放入context
		claims, ok := token.Claims.(jwt.MapClaims) // 取出 claims
		if !ok {                                   // 类型不对
			response.FailWithCode(w, r, errorx.CodeUnauthorized, "无效的token")
			return
		}

		// 将用户信息写入request context
		ctx := r.Context()                          // 取原 context
		ctx = context.WithValue(ctx, "userId", claims["userId"]) // 放入 userId
		ctx = context.WithValue(ctx, "userType", claims["type"]) // 放入用户类型
		next(w, r.WithContext(ctx))                 // 带着新 context 放行
	}
}
```

**这一阶段你要记住的 3 件事：**
1. 所有接口返回格式都是 `{code, msg, data, requestId}`。
2. 登录信息通过 JWT 放在 `Authorization` 头里，中间件解析后放进 `context`。
3. 错误码统一用 `errorx` 里的常量，不要自己乱写数字。

---

## 9. 第 7 步：`app/user/api/` —— 大白话：最简单的业务服务，用来学“服务骨架”

> 为什么先看用户服务？因为它最短：只有“登录”和“查用户”两个接口。看懂它，你就知道所有 Go-Zero 服务的固定套路：
>
> ```
> main.go → 加载配置 → 创建 ServiceContext（连数据库）→ 注册路由 → 启动 → 注册 Nacos
> handler.go → 解析参数 → 查数据库 → 返回统一响应
> ```

### 9.1 `app/user/api/user.go` —— 用户服务的启动入口

```go
package main                              // main 包，编译成可执行文件

import (                                  // 导入
	"flag"                                // 命令行参数
	"fmt"                                 // 打印
	"net/http"                            // HTTP 方法和状态码

	"tjxt/app/user/api/internal/config"   // 用户服务配置结构
	"tjxt/app/user/api/internal/handler"  // 接口处理函数
	"tjxt/app/user/api/internal/svc"      // ServiceContext（装配数据库等）
	"tjxt/pkg/nacos"                      // Nacos 注册

	"github.com/zeromicro/go-zero/core/conf" // 配置加载
	"github.com/zeromicro/go-zero/rest"      // go-zero 的 HTTP 服务
)

var configFile = flag.String("f", "app/user/api/etc/user.yaml", "the config file")
// 定义 -f 参数，默认读取用户服务的 yaml

func main() {                             // 入口
	flag.Parse()                          // 解析参数

	var c config.Config                   // 创建配置对象
	conf.MustLoad(*configFile, &c)        // 读取 yaml 并填充；失败 panic

	server := rest.MustNewServer(c.RestConf) // 根据 RestConf 创建 HTTP 服务
	defer server.Stop()                      // 函数结束时停止服务（优雅退出）

	ctx := svc.NewServiceContext(c)          // 创建 ServiceContext，里面会连 MySQL

	// 注册路由
	server.AddRoutes([]rest.Route{           // 路由表
		{
			Method:  http.MethodPost,        // POST
			Path:    "/users/login",         // 路径；网关转发前会去掉 /user 前缀
			Handler: handler.NewLoginHandler(ctx).Login, // 处理函数
		},
		{
			Method:  http.MethodGet,         // GET
			Path:    "/users/:id",           // :id 是路径参数
			Handler: handler.NewQueryUserHandler(ctx).QueryUser, // 查询用户
		},
	})

	fmt.Printf("User API服务启动在端口 %d\n", c.Port) // 打印启动端口

	// 注册到 Nacos
	nc, err := nacos.NewNamingClient(c.Nacos) // 创建 Nacos 客户端
	if err != nil {                           // 失败
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err) // 只打印，不阻止启动
	} else {                                  // 成功
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,              // 服务名 user-api
			Port:        uint64(c.Port),      // 端口 8082
			Group:       c.Nacos.Group,       // 分组
			Metadata:    map[string]string{"type": "api", "prefix": "/user"}, // 元数据
		})
	}

	server.Start()                            // 阻塞运行，直到收到退出信号
}
```

### 9.2 `app/user/api/internal/config/config.go` —— 用户服务的配置结构

```go
package config                            // 包名

import (                                  // 导入
	"github.com/zeromicro/go-zero/rest"   // go-zero 的 RestConf（Host/Port/Timeout 等）
	"tjxt/pkg/nacos"                      // Nacos 配置
)

type Config struct {                      // 对应 user.yaml
	rest.RestConf                         // 内嵌 RestConf：自动拥有 Name/Host/Port/Timeout
	Nacos nacos.NacosConfig               // Nacos 配置
	MySQL struct {                        // MySQL 配置
		DataSource string                 // DSN 连接串
	}
	Redis struct {                        // Redis 配置
		Host string                       // 地址
		Type string                       // 类型（node）
		Pass string                       // 密码
	}
	Auth struct {                         // JWT 配置
		AccessSecret string               // 密钥
		AccessExpire int64                // 过期秒数
	}
	UserRpc struct {                      // 用户 RPC 配置
		Target string                     // RPC 地址
	}
}
```

### 9.3 `app/user/api/internal/svc/serviceContext.go` —— 用户服务的“装配车间”

```go
package svc                               // 包名

import (                                  // 导入
	"tjxt/app/user/api/internal/config"  // 配置

	"gorm.io/driver/mysql"                // GORM MySQL 驱动
	"gorm.io/gorm"                        // GORM
)

type ServiceContext struct {              // 服务上下文：handler 通过它拿依赖
	Config config.Config                  // 配置
	DB     *gorm.DB                       // 数据库连接
}

func NewServiceContext(c config.Config) *ServiceContext { // 创建上下文
	db, err := gorm.Open(mysql.Open(c.MySQL.DataSource), &gorm.Config{})
	// 用配置里的 DSN 打开 MySQL 连接
	if err != nil {                       // 连接失败
		panic("MySQL连接失败: " + err.Error()) // 直接崩溃，没有数据库没法工作
	}
	return &ServiceContext{               // 返回上下文
		Config: c,                        // 保存配置
		DB:     db,                       // 保存数据库连接
	}
}
```

### 9.4 `app/user/api/internal/handler/userHandler.go` —— 登录 & 查询用户

```go
package handler                           // 包名

import (                                  // 导入
	"net/http"                            // HTTP
	"strconv"                             // 字符串转数字

	"tjxt/app/user/api/internal/svc"      // 服务上下文
	"tjxt/common/core/response"           // 统一响应

	"github.com/zeromicro/go-zero/rest/httpx" // 解析请求参数
)

type LoginReq struct {                    // 登录请求体
	CellPhone string `json:"cellPhone"`   // 手机号
	Password  string `json:"password"`    // 密码（示例是明文比较，生产要加密）
}

type LoginHandler struct {                // 登录处理器
	svcCtx *svc.ServiceContext            // 依赖上下文
}

func NewLoginHandler(svcCtx *svc.ServiceContext) *LoginHandler { // 构造函数
	return &LoginHandler{svcCtx: svcCtx} // 返回处理器
}

func (h *LoginHandler) Login(w http.ResponseWriter, r *http.Request) { // 登录接口
	var req LoginReq                      // 请求对象
	if err := httpx.Parse(r, &req); err != nil { // 解析 JSON 到 req
		response.Fail(w, r, "参数错误: "+err.Error()) // 解析失败返回错误
		return
	}

	// 查询用户
	type User struct {                    // 临时结构体，对应 user 表
		ID        int64  `gorm:"column:id"`         // 主键
		Username  string `gorm:"column:username"`   // 用户名
		CellPhone string `gorm:"column:cell_phone"` // 手机号
		Password  string `gorm:"column:password"`   // 密码
		Status    int    `gorm:"column:status"`     // 状态：1 正常
		Type      int    `gorm:"column:type"`       // 类型：1 学生 2 老师 3 管理员
	}

	var user User                         // 用户对象
	err := h.svcCtx.DB.Where("cell_phone = ? AND password = ?", req.CellPhone, req.Password).First(&user).Error
	// 用手机号+密码查第一条记录
	if err != nil {                       // 查不到
		response.Fail(w, r, "手机号或密码错误") // 返回统一错误
		return
	}

	if user.Status != 1 {                 // 状态不是正常
		response.Fail(w, r, "账号已被禁用")  // 返回禁用提示
		return
	}

	// 返回用户信息（不返回密码）
	result := map[string]interface{}{     // 用 map 组装返回数据
		"id":       user.ID,              // 用户 ID
		"username": user.Username,        // 用户名
		"type":     user.Type,            // 用户类型
		"status":   user.Status,          // 状态
	}

	response.OkWithData(w, r, result)     // 成功返回
}

type QueryUserHandler struct {            // 查询用户处理器
	svcCtx *svc.ServiceContext            // 上下文
}

func NewQueryUserHandler(svcCtx *svc.ServiceContext) *QueryUserHandler { // 构造函数
	return &QueryUserHandler{svcCtx: svcCtx}
}

// 注意：路由写的是 /users/:id，但这里用 r.URL.Query().Get("id") 从查询参数取，
// 实际访问要写成 /users?id=1 才能取到；正确写法应该是 pathvar.Vars(r)["id"]。
func (h *QueryUserHandler) QueryUser(w http.ResponseWriter, r *http.Request) { // 查询用户
	idStr := r.URL.Query().Get("id")      // 从查询参数拿 id（这里和路由 :id 不一致，属于源码小瑕疵）
	id, err := strconv.ParseInt(idStr, 10, 64) // 转成 int64
	if err != nil {                       // 转换失败
		response.Fail(w, r, "无效的用户ID")
		return
	}

	type User struct {                    // 临时结构体
		ID        int64  `gorm:"column:id" json:"id"`               // ID
		Username  string `gorm:"column:username" json:"username"`   // 用户名
		CellPhone string `gorm:"column:cell_phone" json:"cellPhone"`// 手机号
		Status    int    `gorm:"column:status" json:"status"`        // 状态
		Type      int    `gorm:"column:type" json:"type"`            // 类型
	}

	var user User                         // 用户对象
	if err := h.svcCtx.DB.Where("id = ?", id).First(&user).Error; err != nil { // 按 ID 查
		response.Fail(w, r, "用户不存在")
		return
	}

	response.OkWithData(w, r, user)       // 返回用户（结构体自带 json tag）
}
```

### 9.5 `app/user/rpc/internal/model/user.go` —— 用户表模型（可选看）

> RPC 版本用的是完整 GORM 模型。你只需要注意：
> - `gorm:"column:xxx"` 告诉 GORM 这个字段对应哪一列。
> - `json:"-"` 表示密码永远不返回给前端。
> - `TableName()` 告诉 GORM 表名是 `user` / `user_detail`。

```go
package model                             // 包名

import "time"                             // 时间类型

// User 用户表（对齐Java的 User.java）
type User struct {
	ID         int64     `gorm:"column:id;primaryKey" json:"id"` // 主键
	Username   string    `gorm:"column:username" json:"username"` // 用户名
	CellPhone  string    `gorm:"column:cell_phone" json:"cellPhone"` // 手机号
	Password   string    `gorm:"column:password" json:"-"`       // 密码，json:"-" 表示不输出
	Status     int       `gorm:"column:status" json:"status"`    // 状态
	Type       int       `gorm:"column:type" json:"type"`        // 用户类型
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"` // 创建时间
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"` // 更新时间
	Creater    int64     `gorm:"column:creater" json:"creater"`  // 创建人
	Updater    int64     `gorm:"column:updater" json:"updater"`  // 更新人
}

func (User) TableName() string {          // GORM 的表名方法
	return "user"                         // 表名是 user
}

// UserDetail 用户详情表（对齐Java的 UserDetail.java）
type UserDetail struct {
	ID         int64     `gorm:"column:id;primaryKey" json:"id"` // 主键
	Type       int       `gorm:"column:type" json:"type"`        // 类型
	Name       string    `gorm:"column:name" json:"name"`        // 姓名
	Gender     int       `gorm:"column:gender" json:"gender"`    // 性别
	Icon       string    `gorm:"column:icon" json:"icon"`        // 头像
	Email      string    `gorm:"column:email" json:"email"`      // 邮箱
	QQ         string    `gorm:"column:qq" json:"qq"`            // QQ
	Birthday   *string   `gorm:"column:birthday" json:"birthday"`// 生日（可能为空，所以用指针）
	Job        string    `gorm:"column:job" json:"job"`          // 职位
	Province   string    `gorm:"column:province" json:"province"`// 省
	City       string    `gorm:"column:city" json:"city"`        // 市
	District   string    `gorm:"column:district" json:"district"`// 区
	Intro      string    `gorm:"column:intro" json:"intro"`      // 简介
	Photo      string    `gorm:"column:photo" json:"photo"`      // 照片
	RoleID     *int64    `gorm:"column:role_id" json:"roleId"`   // 角色 ID（可能为空）
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"` // 创建时间
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"` // 更新时间
	Creater    int64     `gorm:"column:creater" json:"creater"`  // 创建人
	Updater    int64     `gorm:"column:updater" json:"updater"`  // 更新人
	DepID      *int64    `gorm:"column:dep_id" json:"depId"`     // 部门 ID（可能为空）
}

func (UserDetail) TableName() string {    // 表名方法
	return "user_detail"                  // 表名 user_detail
}
```

**读完用户服务你要能说出 Go-Zero 服务的固定五步：**
1. `conf.MustLoad` 读 yaml。
2. `rest.MustNewServer` 创建服务。
3. `svc.NewServiceContext` 连数据库/Redis。
4. `server.AddRoutes` 注册路由。
5. `nacos.RegisterAndDeregister` 注册自己，然后 `server.Start()`。

---

## 10. 第 8 步：`app/course/api/` —— 大白话：第二个业务服务，骨架完全相同

> 课程服务比用户服务多了几个接口：课程详情、保存、上架/下架、分页、分类、章节。你不需要逐行背，重点看它和用户服务**到底哪里不一样**：
> - 数据库换成 `tj_course`。
> - handler 用 `svcCtx.DB` 直接查 `course`、`category`、`catalogue` 表。
> - 返回值用 `response.OkPage` 做分页。

### 10.1 `app/course/api/course.go` —— 课程服务启动入口

```go
package main                              // main 包

import (                                  // 导入
	"flag"                                // 命令行参数
	"fmt"                                 // 打印
	"net/http"                            // HTTP

	"tjxt/app/course/api/internal/config"  // 配置
	"tjxt/app/course/api/internal/handler" // handler
	"tjxt/app/course/api/internal/svc"     // 上下文
	"tjxt/common/core/response"            // 统一响应
	"tjxt/pkg/nacos"                       // Nacos

	"github.com/zeromicro/go-zero/core/conf" // 配置加载
	"github.com/zeromicro/go-zero/rest"      // HTTP 服务
)

var configFile = flag.String("f", "app/course/api/etc/course.yaml", "the config file")
// -f 指定配置文件

func main() {                             // 入口
	flag.Parse()                          // 解析参数

	var c config.Config                   // 配置对象
	conf.MustLoad(*configFile, &c)        // 加载 yaml

	server := rest.MustNewServer(c.RestConf) // 创建服务
	defer server.Stop()                      // 退出时停止

	ctx := svc.NewServiceContext(c)          // 连接 MySQL

	// 课程接口
	server.AddRoutes([]rest.Route{           // 第一批路由：课程
		{Method: http.MethodGet, Path: "/courses/baseInfo/:id", Handler: handler.GetCourseBaseInfo(ctx)}, // 查课程详情
		{Method: http.MethodPost, Path: "/courses/baseInfo/save", Handler: handler.SaveCourseBaseInfo(ctx)}, // 保存课程
		{Method: http.MethodPost, Path: "/courses/upShelf", Handler: handler.UpShelfCourse(ctx)},          // 上架
		{Method: http.MethodPost, Path: "/courses/downShelf", Handler: handler.DownShelfCourse(ctx)},      // 下架
		{Method: http.MethodDelete, Path: "/courses/delete/:id", Handler: handler.DeleteCourse(ctx)},      // 删除
		{Method: http.MethodGet, Path: "/courses/page", Handler: handler.CoursePage(ctx)},                 // 分页
		{Method: http.MethodGet, Path: "/courses/checkName", Handler: handler.CheckCourseName(ctx)},       // 校验名称
		{Method: http.MethodGet, Path: "/courses/catas/:id", Handler: handler.GetCourseCatalogs(ctx)},      // 章节目录
		{Method: http.MethodGet, Path: "/courses/teachers/:id", Handler: handler.GetCourseTeachers(ctx)},   // 课程教师
		{Method: http.MethodGet, Path: "/health", Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) }}, // 健康检查
	})

	// 分类接口
	server.AddRoutes([]rest.Route{           // 第二批路由：分类
		{Method: http.MethodGet, Path: "/categorys/list", Handler: handler.CategoryList(ctx)},          // 分类列表
		{Method: http.MethodPost, Path: "/categorys/add", Handler: handler.AddCategory(ctx)},           // 新增分类
		{Method: http.MethodDelete, Path: "/categorys/:id", Handler: handler.DeleteCategory(ctx)},      // 删除分类
		{Method: http.MethodPut, Path: "/categorys/update", Handler: handler.UpdateCategory(ctx)},      // 更新分类
		{Method: http.MethodGet, Path: "/categorys/all", Handler: handler.GetAllCategories(ctx)},       // 所有分类
		{Method: http.MethodGet, Path: "/categorys/getAllOfOneLevel", Handler: handler.GetAllOfOneLevel(ctx)}, // 一级分类
	})

	// 章节目录接口
	server.AddRoutes([]rest.Route{           // 第三批路由：章节
		{Method: http.MethodGet, Path: "/catalogues/batchQuery", Handler: handler.BatchQueryCatalogue(ctx)}, // 批量查询章节
	})

	fmt.Printf("Course API服务启动在端口 %d\n", c.Port) // 打印端口

	// 注册到 Nacos
	nc, err := nacos.NewNamingClient(c.Nacos) // 创建 Nacos 客户端
	if err != nil {                           // 失败
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {                                  // 成功
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,              // course-api
			Port:        uint64(c.Port),      // 8083
			Group:       c.Nacos.Group,       // 分组
			Metadata:    map[string]string{"type": "api", "prefix": "/course"}, // 元数据
		})
	}

	server.Start()                            // 启动
}
```

### 10.2 `app/course/api/internal/config/config.go` 和 `serviceContext.go` —— 和用户服务几乎一样

```go
package config                            // 配置包

import (                                  // 导入
	"github.com/zeromicro/go-zero/rest"   // RestConf
	"tjxt/pkg/nacos"                      // Nacos 配置
)

type Config struct {                      // 对应 course.yaml
	rest.RestConf                         // 内嵌 Host/Port/Name 等
	Nacos nacos.NacosConfig               // Nacos
	MySQL struct {                        // MySQL
		DataSource string                 // DSN
	}
	Redis struct {                        // Redis
		Host string                       // 地址
		Type string                       // 类型
	}
}
```

```go
package svc                               // 上下文包

import (                                  // 导入
	"tjxt/app/course/api/internal/config" // 配置

	"gorm.io/driver/mysql"                // MySQL 驱动
	"gorm.io/gorm"                        // GORM
)

type ServiceContext struct {              // 服务上下文
	Config config.Config                  // 配置
	DB     *gorm.DB                       // 数据库
}

func NewServiceContext(c config.Config) *ServiceContext { // 创建上下文
	db, err := gorm.Open(mysql.Open(c.MySQL.DataSource), &gorm.Config{}) // 连 MySQL
	if err != nil {                       // 失败
		panic("MySQL连接失败: " + err.Error()) // 崩溃
	}
	return &ServiceContext{Config: c, DB: db} // 返回
}
```

### 10.3 `app/course/api/internal/handler/courseHandler.go` —— 课程接口的核心写法

> 下面只挑 5 个最有代表性的函数。剩下的分类/章节接口都是同一个套路：`httpx.Parse` → `svcCtx.DB` → `response.OkWithData`。

```go
package handler                           // 包名

import (                                  // 导入
	"net/http"                            // HTTP
	"strconv"                             // 字符串转数字

	"tjxt/app/course/api/internal/svc"    // 上下文
	"tjxt/app/course/api/internal/model"  // GORM 模型
	"tjxt/common/core/response"           // 统一响应

	"github.com/zeromicro/go-zero/rest/httpx"   // 解析请求
	"github.com/zeromicro/go-zero/rest/pathvar" // 取路径参数
	"gorm.io/gorm"                              // GORM（文件末尾占位用）
)

// CourseBaseInfoVO 课程详情返回结构
type CourseBaseInfoVO struct {
	ID            int64  `json:"id"`            // 课程 ID
	Name          string `json:"name"`          // 课程名
	CourseType    int    `json:"courseType"`    // 课程类型
	CoverUrl      string `json:"coverUrl"`      // 封面图
	FirstCateId   int64  `json:"firstCateId"`   // 一级分类
	SecondCateId  int64  `json:"secondCateId"`  // 二级分类
	ThirdCateId   int64  `json:"thirdCateId"`   // 三级分类
	Free          int    `json:"free"`          // 是否免费
	Price         int    `json:"price"`         // 价格（单位：分）
	Status        int    `json:"status"`        // 状态
	Score         int    `json:"score"`         // 评分（可能是 0-100，前端除以 10）
	SectionNum    int    `json:"sectionNum"`    // 小节数
	MediaDuration int    `json:"mediaDuration"` // 视频总时长
}

// GetCourseBaseInfo 获取课程基础信息
func GetCourseBaseInfo(svcCtx *svc.ServiceContext) http.HandlerFunc { // 返回一个 handler
	return func(w http.ResponseWriter, r *http.Request) { // 真正的处理函数
		idStr := pathvar.Vars(r)["id"]    // 取路径中的 :id
		id, err := strconv.ParseInt(idStr, 10, 64) // 转 int64
		if err != nil {                   // 转换失败
			response.Fail(w, r, "无效的课程ID")
			return
		}

		var course model.Course          // 课程对象
		if err := svcCtx.DB.Where("id = ? AND deleted = 0", id).First(&course).Error; err != nil {
			// 按 ID 查，且未删除；First 只取第一条
			response.Fail(w, r, "课程不存在")
			return
		}

		vo := CourseBaseInfoVO{           // 组装返回结构
			ID: course.ID, Name: course.Name, CourseType: course.CourseType, // 基础字段
			CoverUrl: course.CoverUrl, FirstCateId: course.FirstCateId,      // 封面和分类
			SecondCateId: course.SecondCateId, ThirdCateId: course.ThirdCateId,
			Free: course.Free, Price: course.Price, Status: course.Status,   // 价格和状态
			Score: course.Score, SectionNum: course.SectionNum, MediaDuration: course.MediaDuration, // 评分等
		}
		response.OkWithData(w, r, vo)     // 返回
	}
}

// SaveCourseBaseInfo 保存课程基本信息
func SaveCourseBaseInfo(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {                  // 请求体
			Name         string `json:"name"`         // 课程名
			CourseType   int    `json:"courseType"`   // 类型
			CoverUrl     string `json:"coverUrl"`     // 封面
			FirstCateId  int64  `json:"firstCateId"`  // 一级分类
			SecondCateId int64  `json:"secondCateId"` // 二级分类
			ThirdCateId  int64  `json:"thirdCateId"`  // 三级分类
			Free         int    `json:"free"`         // 免费
			Price        int    `json:"price"`        // 价格
		}
		if err := httpx.Parse(r, &req); err != nil { // 解析 JSON
			response.Fail(w, r, "参数错误")
			return
		}

		course := model.Course{           // 构造 GORM 模型
			Name: req.Name, CourseType: req.CourseType, CoverUrl: req.CoverUrl, // 基础
			FirstCateId: req.FirstCateId, SecondCateId: req.SecondCateId,       // 分类
			ThirdCateId: req.ThirdCateId, Free: req.Free, Price: req.Price,     // 价格
			Status: 1, Step: 1,           // 新建课程默认状态 1（草稿），步骤 1
		}
		if err := svcCtx.DB.Create(&course).Error; err != nil { // 插入数据库
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": course.ID}) // 返回新 ID
	}
}

// UpShelfCourse 课程上架
func UpShelfCourse(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {                  // 请求体
			ID int64 `json:"id"`          // 要上架的课程 ID
		}
		if err := httpx.Parse(r, &req); err != nil { // 解析
			response.Fail(w, r, "参数错误")
			return
		}
		if err := svcCtx.DB.Model(&model.Course{}).Where("id = ?", req.ID).Update("status", 2).Error; err != nil {
			// 把 status 改成 2（已上架）
			response.Fail(w, r, "上架失败")
			return
		}
		response.Ok(w, r)                 // 成功无数据
	}
}

// CoursePage 管理端课程分页搜索
func CoursePage(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))     // 页码
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize")) // 每页数量
		keyword := r.URL.Query().Get("keyword")                // 搜索关键词
		if page < 1 { page = 1 }                               // 页码至少 1
		if pageSize < 1 { pageSize = 10 }                      // 默认每页 10

		var total int64                    // 总条数
		var courses []model.Course         // 课程列表
		query := svcCtx.DB.Model(&model.Course{}).Where("deleted = 0") // 基础查询：未删除
		if keyword != "" {                 // 有关键词
			query = query.Where("name LIKE ?", "%"+keyword+"%") // 模糊匹配课程名
		}
		query.Count(&total)                // 先查总数
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&courses)
		// 分页 + 按创建时间倒序

		pages := (total + int64(pageSize) - 1) / int64(pageSize) // 向上取整算总页数
		response.OkPage(w, r, total, pages, courses)             // 返回分页结构
	}
}

// CheckCourseName 校验课程名称是否存在
func CheckCourseName(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")  // 课程名
		idStr := r.URL.Query().Get("id")   // 课程 ID（编辑时排除自己）
		id, _ := strconv.ParseInt(idStr, 10, 64) // 转数字，失败当 0

		query := svcCtx.DB.Model(&model.Course{}).Where("name = ? AND deleted = 0", name) // 同名未删除
		if id > 0 {                        // 编辑模式
			query = query.Where("id != ?", id) // 排除自己
		}
		var count int64                    // 数量
		query.Count(&count)                // 统计
		response.OkWithData(w, r, map[string]bool{"exists": count > 0}) // 存在返回 true
	}
}
```

> 分类接口和章节接口的套路：
> - `CategoryList`：`Where("deleted=0 AND status=1")`，可选 `parent_id`，按 `priority` 排序。
> - `AddCategory`：`httpx.Parse` → `DB.Create`。
> - `DeleteCategory`：`Update("deleted", 1)` 软删除。
> - `UpdateCategory`：`Updates(map)` 局部更新。
> - `GetAllCategories` / `GetAllOfOneLevel`：查全部/一级分类。
> - `BatchQueryCatalogue`：`WHERE id IN (?)` 批量查章节。
>
> 你在用户服务已经学过一遍，这里只是换表名，不用再逐行读。

### 10.4 `app/course/api/internal/model/course.go` —— 课程表模型（只看字段）

```go
package model                             // 包名

import "time"                             // 时间

// Course 课程表（对齐Java的 Course.java）
type Course struct {
	ID                int64      `gorm:"column:id;primaryKey" json:"id"` // 主键
	Name              string     `gorm:"column:name" json:"name"`        // 课程名
	CourseType        int        `gorm:"column:course_type" json:"courseType"` // 类型
	CoverUrl          string     `gorm:"column:cover_url" json:"coverUrl"`     // 封面
	FirstCateId       int64      `gorm:"column:first_cate_id" json:"firstCateId"`   // 一级分类
	SecondCateId      int64      `gorm:"column:second_cate_id" json:"secondCateId"` // 二级分类
	ThirdCateId       int64      `gorm:"column:third_cate_id" json:"thirdCateId"`   // 三级分类
	Free              int        `gorm:"column:free" json:"free"`        // 是否免费
	Price             int        `gorm:"column:price" json:"price"`      // 价格（分）
	TemplateType      int        `gorm:"column:template_type" json:"templateType"` // 模板类型
	TemplateUrl       string     `gorm:"column:template_url" json:"templateUrl"`   // 模板地址
	Status            int        `gorm:"column:status" json:"status"`    // 状态：1 草稿 2 上架 3 下架
	PurchaseStartTime *time.Time `gorm:"column:purchase_start_time" json:"purchaseStartTime"` // 可购买开始时间
	PurchaseEndTime   *time.Time `gorm:"column:purchase_end_time" json:"purchaseEndTime"`     // 可购买结束时间
	Step              int        `gorm:"column:step" json:"step"`        // 录入步骤
	Score             int        `gorm:"column:score" json:"score"`      // 评分
	MediaDuration     int        `gorm:"column:media_duration" json:"mediaDuration"` // 视频时长
	ValidDuration     int        `gorm:"column:valid_duration" json:"validDuration"` // 有效期
	SectionNum        int        `gorm:"column:section_num" json:"sectionNum"`       // 小节数
	DepID             int64      `gorm:"column:dep_id" json:"depId"`     // 部门
	PublishTimes      int        `gorm:"column:publish_times" json:"publishTimes"` // 发布次数
	PublishTime       *time.Time `gorm:"column:publish_time" json:"publishTime"`   // 发布时间
	CreateTime        time.Time  `gorm:"column:create_time" json:"createTime"`     // 创建时间
	UpdateTime        time.Time  `gorm:"column:update_time" json:"updateTime"`     // 更新时间
	Creater           int64      `gorm:"column:creater" json:"creater"`  // 创建人
	Updater           int64      `gorm:"column:updater" json:"updater"`  // 更新人
	Deleted           int        `gorm:"column:deleted" json:"-"`        // 软删除标记
}

func (Course) TableName() string {        // 表名
	return "course"                       // course 表
}
```

---

## 11. 第 9 步：`app/aigc/` 全景 —— 大白话：AI 服务的“部门组织图”

在钻进代码前，先把目录当成一个公司：

```
app/aigc/
├── api/                 ← 对外营业大厅（HTTP 接口）
│   ├── aigc.go          ← 前台总入口：注册路由
│   ├── etc/aigc.yaml    ← 配置
│   └── internal/
│       ├── config/      ← 配置结构
│       ├── svc/         ← 装配车间：创建所有对象
│       └── handler/     ← 真正接待客户的经理（ChatHandler）
├── agent/               ← 四个“专家”：路由、通用、推荐、购买
├── memory/              ← 记忆部门：把对话存 Redis
├── tool/                ← 工具部门：课程查询工具（Eino Tool）
├── skill/               ← 技能部门：SKILL.md + 内部工具 + MCP + ReAct
├── rag/                 ← 资料室：Qdrant 向量检索 + 精排
├── model/               ← 数据模型：会话、热门问题
└── rpc/                 ← 后门（gRPC 版本，备用）
```

**建议阅读顺序**：先看 `api/aigc.go`（门在哪）→ `config`（能配什么）→ `svc`（谁被创建）→ `model`（数据长什么样）→ `memory`（记忆）→ `tool`（工具）→ `agent`（专家）→ `skill`（技能/ReAct）→ `rag`（资料室）→ 最后 `handler`（经理怎么把所有部门串起来）。

---

## 12. 第 10 步：`app/aigc/api/aigc.go` —— 大白话：AI 服务的“前台总入口”

```go
package main                              // main 包

import (                                  // 导入
	"flag"                                // 命令行参数
	"fmt"                                 // 打印
	"net/http"                            // HTTP 方法

	"tjxt/app/aigc/api/internal/config"   // 配置
	"tjxt/app/aigc/api/internal/handler"  // handler
	"tjxt/app/aigc/api/internal/svc"      // 上下文
	"tjxt/app/aigc/model"                 // 数据模型
	"tjxt/common/core/response"           // 统一响应
	"tjxt/pkg/nacos"                      // Nacos

	"github.com/zeromicro/go-zero/core/conf" // 配置加载
	"github.com/zeromicro/go-zero/rest"      // HTTP 服务
)

var configFile = flag.String("f", "app/aigc/api/etc/aigc.yaml", "the config file")
// -f 指定配置文件

func main() {                             // 入口
	flag.Parse()                          // 解析参数

	var c config.Config                   // 配置对象
	conf.MustLoad(*configFile, &c)        // 加载 yaml

	server := rest.MustNewServer(c.RestConf) // 创建 HTTP 服务
	defer server.Stop()                      // 退出时停止

	ctx := svc.NewServiceContext(c)          // 装配所有依赖（Mongo/MySQL/Qwen/Redis/Agent/RAG）
	chatHandler := handler.NewChatHandler(ctx) // 创建 AI 对话经理

	// 注册路由
	server.AddRoutes([]rest.Route{
		// ===== AI对话接口 =====
		{
			Method:  http.MethodPost,        // POST
			Path:    "/chat/text",           // 非流式对话；网关转发后是 /chat/text
			Handler: chatHandler.Chat,       // 处理函数
		},
		{
			Method:  http.MethodPost,        // POST
			Path:    "/chat/stream",         // 流式对话（SSE）
			Handler: chatHandler.ChatStream, // 处理函数
		},
		// ===== 会话管理接口 =====
		{
			Method:  http.MethodGet,         // GET
			Path:    "/session/list",        // 会话列表
			Handler: chatHandler.SessionList,
		},
		{
			Method:  http.MethodGet,         // GET
			Path:    "/session/:id/history", // 某会话历史
			Handler: chatHandler.ChatHistory,
		},
		{
			Method:  http.MethodDelete,      // DELETE
			Path:    "/session/:id",         // 删除会话
			Handler: chatHandler.DeleteSession,
		},
		// ===== 热门问题 =====
		{
			Method:  http.MethodGet,         // GET
			Path:    "/hot-questions",       // 热门问题
			Handler: getHotQuestions(ctx),   // 直接返回默认问题
		},
		// ===== 订单（AI助手购买流程） =====
		{
			Method:  http.MethodPost,        // POST
			Path:    "/order/create",        // 创建订单
			Handler: chatHandler.CreateOrder,
		},
		// ===== Skill/MCP 扩展能力管理 =====
		{
			Method:  http.MethodGet,         // GET
			Path:    "/skills",              // 列出技能/工具/MCP
			Handler: chatHandler.SkillList,
		},
		{
			Method:  http.MethodPost,        // POST
			Path:    "/skill/install",       // 从 URL 安装 Skill
			Handler: chatHandler.InstallSkill,
		},
		{
			Method:  http.MethodPost,        // POST
			Path:    "/mcp/add",             // 添加 MCP 服务器
			Handler: chatHandler.AddMCP,
		},
	})

	fmt.Printf("AIGC服务启动在端口 %d (Eino + DashScope + Agent)\n", c.Port) // 打印

	// 注册到 Nacos
	nc, err := nacos.NewNamingClient(c.Nacos) // 创建 Nacos 客户端
	if err != nil {                           // 失败
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {                                  // 成功
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,              // aigc-api
			Port:        uint64(c.Port),      // 8094
			Group:       c.Nacos.Group,       // 分组
			Metadata:    map[string]string{"type": "api", "prefix": "/aigc"}, // 元数据
		})
	}

	server.Start()                            // 启动
}

// getHotQuestions 获取热门问题
func getHotQuestions(svcCtx *svc.ServiceContext) http.HandlerFunc { // 返回 handler
	return func(w http.ResponseWriter, r *http.Request) {           // 处理函数
		response.OkWithData(w, r, model.DefaultHotQuestions)         // 直接返回默认热门问题
	}
}
```

---

## 13. 第 11 步：`app/aigc/api/internal/config/config.go` —— 大白话：AI 服务的“配置清单”

```go
package config                            // 包名

import (                                  // 导入
	"github.com/zeromicro/go-zero/rest"   // RestConf
	"tjxt/pkg/nacos"                      // Nacos 配置
)

type Config struct {                      // 对应 aigc.yaml
	rest.RestConf                         // 内嵌 Name/Host/Port/Timeout
	Nacos nacos.NacosConfig               // Nacos
	AI struct {                           // AI 模型
		DashScope struct {                // 通义千问
			ApiKey string                 // API Key
			Model  string                 // 模型名 qwen-max
		}
		DeepSeek struct {                 // DeepSeek（备用）
			ApiKey  string                // Key
			BaseUrl string                // 接口地址
			Model   string                // 模型名
		}
	}
	MongoDB struct {                      // MongoDB
		URI string                        // 连接串
		DB  string                        // 数据库名
	}
	MySQL struct {                        // MySQL
		DSN string                        // 连接串
	}
	Redis struct {                        // Redis
		Host string                       // 地址
		Type string                       // 类型
		Pass string                       // 密码
	}
	// MCP外部技能服务器（可选）name -> endpoint
	MCP map[string]string `json:",optional"` // MCP 配置：名字 -> JSON 字符串
	// Skill数据目录（.md技能文件存储位置）
	SkillDataDir string `json:",optional"`  // Skill 目录
	// RAG知识库配置
	RAG struct {                          // RAG 配置
		EmbeddingAPIKey  string `json:",optional"`      // Embedding Key
		EmbeddingModel   string `json:",default=text-embedding-v2"` // 向量模型
		EmbeddingBase    string `json:",default=https://dashscope.aliyuncs.com/compatible-mode/v1"` // 接口
		EmbeddingDim     int    `json:",default=1536"`  // 维度
		QdrantURL        string `json:",default=http://localhost:6333"` // Qdrant 地址
		QdrantCollection string `json:",default=rag_knowledge"`         // 集合
		CohereAPIKey     string `json:",optional"`      // Cohere Key
		RerankModel      string `json:",default=rerank-multilingual-v2.0"` // 精排模型
		RerankTopN       int    `json:",default=3"`     // 精排保留数
		SearchTopK       int    `json:",default=10"`    // 召回数
		KnowledgeBaseDir string `json:",optional"`      // 知识库目录
		Enabled          bool   `json:",default=false"` // 是否启用
	} `json:",optional"`
}
```

---

## 14. 第 12 步：`app/aigc/api/internal/svc/serviceContext.go` —— 大白话：AI 服务的“装配车间”

> 这是全项目最关键的“创建对象”文件。你把它看懂，就知道 AI 服务启动时到底连接了什么、创建了什么。

```go
package svc                               // 包名

import (                                  // 导入
	"context"                            // 上下文
	"time"                               // 时间

	"tjxt/app/aigc/agent"                // 四个 Agent
	"tjxt/app/aigc/api/internal/config"  // 配置
	"tjxt/app/aigc/memory"               // Redis 记忆
	"tjxt/app/aigc/rag"                  // RAG 管线
	"tjxt/app/aigc/skill"                // Skill/Tool/MCP
	aigctool "tjxt/app/aigc/tool"        // 课程工具

	"github.com/cloudwego/eino/components/model" // Eino 模型接口
	"github.com/cloudwego/eino/components/tool"  // Eino 工具接口
	"github.com/cloudwego/eino-ext/components/model/qwen" // 通义千问适配器
	"github.com/zeromicro/go-zero/core/logx"     // 日志
	"go.mongodb.org/mongo-driver/mongo"          // MongoDB
	"go.mongodb.org/mongo-driver/mongo/options"  // Mongo 选项
	"gorm.io/driver/mysql"                       // MySQL 驱动
	"gorm.io/gorm"                               // GORM
)

type ServiceContext struct {              // 服务上下文：所有依赖都放这里
	Config     config.Config              // 配置
	MongoDB    *mongo.Database            // MongoDB 数据库
	DB         *gorm.DB                   // MySQL
	ChatModel  model.ToolCallingChatModel // 支持工具调用的聊天模型
	RedisMem   *memory.RedisMemory        // Redis 记忆
	CourseTool tool.InvokableTool         // 课程查询工具
	// 多智能体
	RouteAgent     *agent.RouteAgent      // 路由 Agent
	ChatAgent      *agent.ChatAgent       // 通用对话 Agent
	RecommendAgent *agent.RecommendAgent  // 推荐 Agent
	BuyAgent       *agent.BuyAgent        // 购买 Agent
	// RAG知识库管线
	RAGPipeline *rag.Pipeline             // RAG 管线
}

func NewServiceContext(c config.Config) *ServiceContext { // 创建上下文
	// 初始化 MongoDB
	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(c.MongoDB.URI))
	// 用配置里的 URI 连接 MongoDB
	if err != nil {                       // 失败
		panic("MongoDB连接失败: " + err.Error()) // 崩溃
	}
	db := mongoClient.Database(c.MongoDB.DB) // 选择数据库 tj_aigc

	// 初始化 MySQL
	gormDB, err := gorm.Open(mysql.Open(c.MySQL.DSN), &gorm.Config{}) // 连接 MySQL
	if err != nil {                       // 失败
		panic("MySQL连接失败: " + err.Error()) // 崩溃
	}

	// 初始化 Qwen ChatModel（DashScope/通义千问）
	chatModel, err := qwen.NewChatModel(context.Background(), &qwen.ChatModelConfig{
		APIKey:  c.AI.DashScope.ApiKey, // Key
		Model:   c.AI.DashScope.Model,  // qwen-max
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", // OpenAI 兼容地址
	})
	if err != nil {                       // 失败
		panic("Qwen初始化失败: " + err.Error()) // 崩溃
	}

	// 初始化 Redis Memory
	redisMem := memory.NewRedisMemory(&memory.RedisMemoryConfig{
		Addr:     c.Redis.Host,           // Redis 地址
		Password: c.Redis.Pass,           // 密码
	})

	// 初始化课程查询工具
	courseTool := aigctool.NewCourseTool(func(ctx context.Context, params *aigctool.CourseQueryParams) (*aigctool.CourseQueryResult, error) {
		return queryCoursesFromDB(gormDB, params) // 真正的查询逻辑在下面
	})

	// ===== 初始化多智能体 =====
	// 路由Agent：根据用户意图分发到对应子智能体
	routeAgent := agent.NewRouteAgent(chatModel) // 创建路由 Agent

	// 通用对话Agent（携带课程查询工具）
	chatAgent, err := agent.NewChatAgent(context.Background(), &agent.ChatAgentConfig{
		ChatModel: chatModel,             // 模型
		RedisMem:  redisMem,              // 记忆
		Tools:     []tool.BaseTool{courseTool}, // 工具列表
	})
	if err != nil {                       // 创建失败
		logx.Errorf("创建ChatAgent失败: %v", err) // 只打日志，不崩溃
	}

	// 课程推荐Agent
	recommendAgent, err := agent.NewRecommendAgent(context.Background(), &agent.RecommendAgentConfig{
		ChatModel:  chatModel,            // 模型
		RedisMem:   redisMem,             // 记忆
		CourseTool: courseTool,           // 课程工具
	})
	if err != nil {                       // 失败
		logx.Errorf("创建RecommendAgent失败: %v", err)
	}

	// 购买引导Agent
	buyAgent, err := agent.NewBuyAgent(context.Background(), &agent.BuyAgentConfig{
		ChatModel:  chatModel,            // 模型
		RedisMem:   redisMem,             // 记忆
		CourseTool: courseTool,           // 课程工具
	})
	if err != nil {                       // 失败
		logx.Errorf("创建BuyAgent失败: %v", err)
	}

	// ===== 初始化 Skill + MCP + Tool 系统 =====
	mcpEndpoints := map[string]string{}   // 收集 MCP 配置
	if c.MCP != nil {                     // 如果配了 MCP
		for name, endpoint := range c.MCP { // 遍历
			mcpEndpoints[name] = endpoint // 复制
		}
	}
	skill.Init(gormDB, mcpEndpoints, c.SkillDataDir) // 初始化 Skill/工具/MCP

	// ===== 初始化 RAG 知识库管线 =====
	var ragPipeline *rag.Pipeline         // 默认 nil
	if c.RAG.Enabled {                    // 如果启用 RAG
		ragPipeline = initRAGPipeline(c)  // 创建管线
	}

	return &ServiceContext{               // 返回装配好的上下文
		Config:         c,
		MongoDB:        db,
		DB:             gormDB,
		ChatModel:      chatModel,
		RedisMem:       redisMem,
		CourseTool:     courseTool,
		RouteAgent:     routeAgent,
		ChatAgent:      chatAgent,
		RecommendAgent: recommendAgent,
		BuyAgent:       buyAgent,
		RAGPipeline:    ragPipeline,
	}
}

// initRAGPipeline 初始化RAG知识库管线
func initRAGPipeline(c config.Config) *rag.Pipeline {
	// Embedding API Key默认复用DashScope
	embeddingKey := c.RAG.EmbeddingAPIKey // 取 RAG 专用 Key
	if embeddingKey == "" {               // 如果没配
		embeddingKey = c.AI.DashScope.ApiKey // 复用 DashScope Key
	}

	embedder := rag.NewEmbedder(          // 创建向量化器
		embeddingKey,                     // Key
		c.RAG.EmbeddingBase,              // 接口地址
		c.RAG.EmbeddingModel,             // 模型
		c.RAG.EmbeddingDim,               // 维度
	)

	store := rag.NewQdrantStore(          // 创建 Qdrant 存储
		c.RAG.QdrantURL,                  // 地址
		c.RAG.QdrantCollection,           // 集合名
		c.RAG.EmbeddingDim,               // 维度
	)

	cache := rag.NewCache(                // 创建 Redis 缓存
		c.Redis.Host,                     // Redis 地址
		c.Redis.Pass,                     // 密码
		time.Hour,                        // 缓存 1 小时
	)

	reranker := rag.NewReranker(          // 创建精排器
		c.RAG.CohereAPIKey,               // Cohere Key
		c.RAG.RerankModel,                // 精排模型
		c.RAG.RerankTopN,                 // 保留条数
	)

	pipeline := rag.NewPipeline(          // 创建 RAG 管线
		embedder, store, cache, reranker, // 四个组件
		c.RAG.SearchTopK,                 // 召回数
		c.RAG.RerankTopN,                 // 精排数
	)

	logx.Infof("[RAG] 知识库管线初始化完成: Qdrant=%s, Collection=%s, Dim=%d",
		c.RAG.QdrantURL, c.RAG.QdrantCollection, c.RAG.EmbeddingDim) // 打日志

	return pipeline                       // 返回
}

// queryCoursesFromDB 从数据库查询课程（供Tool调用）
func queryCoursesFromDB(db *gorm.DB, params *aigctool.CourseQueryParams) (*aigctool.CourseQueryResult, error) {
	type Course struct {                  // 临时课程结构
		ID            int64  `gorm:"column:id"`            // ID
		Name          string `gorm:"column:name"`          // 名称
		CoverUrl      string `gorm:"column:cover_url"`     // 封面
		Price         int    `gorm:"column:price"`         // 价格
		Free          int    `gorm:"column:free"`          // 免费
		Score         int    `gorm:"column:score"`         // 评分
		SectionNum    int    `gorm:"column:section_num"`   // 小节数
		MediaDuration int    `gorm:"column:media_duration"`// 时长
	}

	query := db.Table("course").Where("deleted = 0 AND status = 2") // 只查已上架课程
	if params.Keyword != "" {             // 有关键词
		query = query.Where("name LIKE ?", "%"+params.Keyword+"%") // 模糊匹配
	}
	if params.Free != nil && *params.Free { // 只要免费课
		query = query.Where("free = 1")   // free=1
	}

	var courses []Course                 // 结果
	query.Limit(params.PageSize).Find(&courses) // 限制数量并查询

	result := &aigctool.CourseQueryResult{ // 构造工具返回
		Courses: make([]aigctool.CourseInfo, 0, len(courses)), // 初始化切片
		Total:   len(courses),            // 总数
	}
	for _, c := range courses {           // 遍历数据库结果
		result.Courses = append(result.Courses, aigctool.CourseInfo{
			ID:            c.ID,          // 复制字段
			Name:          c.Name,
			CoverUrl:      c.CoverUrl,
			Price:         c.Price,
			Free:          c.Free,
			Score:         c.Score,
			SectionNum:    c.SectionNum,
			MediaDuration: c.MediaDuration,
		})
	}
	return result, nil                    // 返回
}
```

**你要记住的创建顺序**：
```
MongoDB → MySQL → Qwen → RedisMemory → CourseTool → RouteAgent → ChatAgent
→ RecommendAgent → BuyAgent → skill.Init → RAGPipeline
```
这个顺序很重要：后面的对象依赖前面的对象。比如 Agent 依赖 ChatModel 和 RedisMem，RAG 依赖 Redis。

---

## 15. 第 13 步：`app/aigc/model/model.go` —— 大白话：会话和热门问题的数据结构

```go
package model                             // 包名

// Session 会话信息
type Session struct {
	ID             string `json:"id" bson:"_id,omitempty"` // MongoDB 主键；bson 是 Mongo 的字段名
	ConversationId string `json:"conversationId" bson:"conversationId"` // 会话 ID
	UserID         int64  `json:"userId" bson:"userId"`   // 用户 ID
	Title          string `json:"title" bson:"title"`     // 会话标题（取问题前 20 字）
	CreateTime     int64  `json:"createTime" bson:"createTime"` // 创建时间（毫秒）
	UpdateTime     int64  `json:"updateTime" bson:"updateTime"` // 更新时间（毫秒）
}

// SessionListResponse 会话列表响应
type SessionListResponse struct {
	Sessions []Session `json:"sessions"` // 会话列表
	Total    int       `json:"total"`    // 总数
}

// HotQuestion 热门问题
type HotQuestion struct {
	ID       int64  `json:"id"`       // 问题 ID
	Question string `json:"question"` // 问题文本
	Category string `json:"category"` // 分类
	Sort     int    `json:"sort"`     // 排序
}

// DefaultHotQuestions 默认热门问题
var DefaultHotQuestions = []HotQuestion{
	{ID: 1, Question: "有什么适合初学者的课程推荐吗？", Category: "推荐", Sort: 1}, // 问题 1
	{ID: 2, Question: "最新的Java课程有哪些？", Category: "课程", Sort: 2},       // 问题 2
	{ID: 3, Question: "如何学习Go语言？", Category: "学习", Sort: 3},             // 问题 3
	{ID: 4, Question: "有没有免费课程？", Category: "免费", Sort: 4},             // 问题 4
	{ID: 5, Question: "前端开发需要学哪些课程？", Category: "前端", Sort: 5},     // 问题 5
	{ID: 6, Question: "数据库课程推荐", Category: "数据库", Sort: 6},             // 问题 6
}
```

---

## 16. 第 14 步：`app/aigc/memory/redis_memory.go` —— 大白话：AI 的“记忆”

> 大模型本身不记得上一轮聊了什么。我们要把“用户问了什么、AI 答了什么”存进 Redis，下一次一起发给模型。这个文件就是做这件事。

```go
package memory                            // 包名

import (                                  // 导入
	"context"                            // 上下文
	"encoding/json"                      // JSON 序列化
	"fmt"                                // 格式化错误
	"time"                               // 时间

	"github.com/cloudwego/eino/schema"   // Eino 的消息结构
	"github.com/redis/go-redis/v9"       // Redis 客户端
)

// RedisMemory 基于Redis的对话记忆实现
type RedisMemory struct {
	client      *redis.Client             // Redis 客户端
	prefix      string                    // key 前缀
	maxMessages int                       // 最多保留多少条消息
	ttl         time.Duration             // 过期时间
}

// RedisMemoryConfig Redis记忆配置
type RedisMemoryConfig struct {
	Addr        string                    // Redis 地址
	Password    string                    // 密码
	DB          int                       // 逻辑库
	Prefix      string                    // key 前缀
	MaxMessages int                       // 最大消息数
	TTL         time.Duration             // 过期时间
}

// NewRedisMemory 创建Redis对话记忆
func NewRedisMemory(cfg *RedisMemoryConfig) *RedisMemory {
	client := redis.NewClient(&redis.Options{ // 创建 Redis 客户端
		Addr:     cfg.Addr,               // 地址
		Password: cfg.Password,           // 密码
		DB:       cfg.DB,                 // 库
	})

	if cfg.Prefix == "" {                 // 没配前缀
		cfg.Prefix = "aigc:chat:"         // 默认前缀
	}
	if cfg.MaxMessages <= 0 {             // 没配最大消息数
		cfg.MaxMessages = 20              // 默认 20 条（约 10 轮）
	}
	if cfg.TTL <= 0 {                     // 没配过期时间
		cfg.TTL = 24 * time.Hour          // 默认 24 小时
	}

	return &RedisMemory{                  // 返回记忆对象
		client:      client,              // Redis 客户端
		prefix:      cfg.Prefix,          // 前缀
		maxMessages: cfg.MaxMessages,     // 最大条数
		ttl:         cfg.TTL,             // 过期时间
	}
}

// GetMessages 获取对话历史
func (m *RedisMemory) GetMessages(ctx context.Context, conversationID string) ([]*schema.Message, error) {
	key := m.prefix + conversationID      // 拼接 key，如 aigc:chat:uuid
	data, err := m.client.Get(ctx, key).Result() // 从 Redis 取
	if err == redis.Nil {                 // key 不存在
		return nil, nil                   // 返回空，不报错
	}
	if err != nil {                       // 其他错误
		return nil, fmt.Errorf("Redis读取对话记忆失败: %w", err)
	}

	var messages []*schema.Message        // 消息列表
	if err := json.Unmarshal([]byte(data), &messages); err != nil { // 反序列化
		return nil, fmt.Errorf("反序列化对话记忆失败: %w", err)
	}

	return messages, nil                  // 返回
}

// AddMessage 添加一条对话消息
func (m *RedisMemory) AddMessage(ctx context.Context, conversationID string, msg *schema.Message) error {
	key := m.prefix + conversationID      // key

	// 先获取已有消息
	messages, err := m.GetMessages(ctx, conversationID) // 读旧消息
	if err != nil {                       // 失败
		return err
	}

	// 追加新消息
	messages = append(messages, msg)      // 加到最后

	// 限制消息数量（保留最新的）
	if len(messages) > m.maxMessages {    // 超过上限
		messages = messages[len(messages)-m.maxMessages:] // 只保留最后 N 条
	}

	// 序列化并存储
	data, err := json.Marshal(messages)   // 转 JSON
	if err != nil {                       // 失败
		return fmt.Errorf("序列化对话记忆失败: %w", err)
	}

	if err := m.client.Set(ctx, key, data, m.ttl).Err(); err != nil { // 写 Redis，带过期时间
		return fmt.Errorf("Redis存储对话记忆失败: %w", err)
	}

	return nil                            // 成功
}

// AddMessages 批量添加对话消息
func (m *RedisMemory) AddMessages(ctx context.Context, conversationID string, msgs []*schema.Message) error {
	key := m.prefix + conversationID      // key

	// 获取已有消息
	existing, err := m.GetMessages(ctx, conversationID) // 旧消息
	if err != nil {
		return err
	}

	// 合并
	allMessages := append(existing, msgs...) // 追加多条

	// 限制数量
	if len(allMessages) > m.maxMessages { // 超上限
		allMessages = allMessages[len(allMessages)-m.maxMessages:] // 保留最新
	}

	data, err := json.Marshal(allMessages) // 转 JSON
	if err != nil {
		return fmt.Errorf("序列化对话记忆失败: %w", err)
	}

	return m.client.Set(ctx, key, data, m.ttl).Err() // 写 Redis
}

// ClearMemory 清除指定会话的对话记忆
func (m *RedisMemory) ClearMemory(ctx context.Context, conversationID string) error {
	key := m.prefix + conversationID      // key
	return m.client.Del(ctx, key).Err()   // 删除
}

// Close 关闭Redis连接
func (m *RedisMemory) Close() error {
	return m.client.Close()               // 关闭客户端
}
```

**小白理解**：Redis 里存的是一个 JSON 数组，形如：
```json
[
  {"role":"user","content":"推荐Java课"},
  {"role":"assistant","content":"推荐《Java入门》……"},
  {"role":"user","content":"多少钱？"}
]
```
每次调用模型前 `GetMessages` 取出来，拼在用户新问题前面。

---

## 17. 第 15 步：`app/aigc/tool/` —— 大白话：给大模型准备的“工具箱”

> 大模型自己查不了数据库。我们把它包装成一个“工具”，告诉模型：“你有一个叫 `query_courses` 的工具，参数是 keyword/free/page_size，需要查课程就调用它。”

### 17.1 `app/aigc/tool/course_tool.go` —— 课程查询工具

```go
package tool                              // 包名

import (                                  // 导入
	"context"                            // 上下文

	"github.com/cloudwego/eino/components/tool"      // Eino 工具接口
	"github.com/cloudwego/eino/components/tool/utils" // 工具创建辅助
	"github.com/cloudwego/eino/schema"               // Eino schema
)

// CourseTool 课程查询工具 - 供AI Agent调用查询课程信息
type CourseTool struct {
	queryCourseFn func(ctx context.Context, params *CourseQueryParams) (*CourseQueryResult, error)
	// 真正执行查询的函数，由 svc 层注入（依赖倒置：工具不直接依赖数据库）
}

// CourseQueryParams 课程查询参数
type CourseQueryParams struct {
	Keyword  string `json:"keyword,omitempty" jsonschema:"description=搜索关键词,课程名称关键字"` // 关键词
	Category string `json:"category,omitempty" jsonschema:"description=课程分类名称"`            // 分类
	Free     *bool  `json:"free,omitempty" jsonschema:"description=是否免费课程"`                // 是否免费（指针区分“没传”和“false”）
	PageSize int    `json:"page_size,omitempty" jsonschema:"description=返回数量,默认5"`         // 返回数量
}

// CourseQueryResult 课程查询结果
type CourseQueryResult struct {
	Courses []CourseInfo `json:"courses"` // 课程列表
	Total   int          `json:"total"`   // 总数
}

// CourseInfo 课程简要信息
type CourseInfo struct {
	ID            int64  `json:"id"`            // 课程 ID
	Name          string `json:"name"`          // 名称
	CoverUrl      string `json:"coverUrl"`      // 封面
	Price         int    `json:"price"`         // 价格
	Free          int    `json:"free"`          // 免费
	Score         int    `json:"score"`         // 评分
	SectionNum    int    `json:"sectionNum"`    // 小节数
	MediaDuration int    `json:"mediaDuration"` // 时长
}

// NewCourseTool 创建课程查询工具
func NewCourseTool(queryFn func(ctx context.Context, params *CourseQueryParams) (*CourseQueryResult, error)) tool.InvokableTool {
	return utils.NewTool(                  // 用 Eino 的工具工厂创建
		&schema.ToolInfo{                 // 工具元信息
			Name: "query_courses",        // 工具名，LLM 会看到
			Desc: "查询课程信息，支持按关键词搜索、按分类筛选、按是否免费筛选。当用户询问课程推荐、课程搜索、有什么课程等问题时调用此工具。",
			// 上面是工具描述，LLM 根据它决定何时调用
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				// 参数 schema：告诉 LLM 每个参数叫什么、什么类型、什么含义
				"keyword": {
					Type: schema.String, // 字符串
					Desc: "搜索关键词，课程名称关键字",
				},
				"category": {
					Type: schema.String, // 字符串
					Desc: "课程分类名称",
				},
				"free": {
					Type: schema.Boolean, // 布尔
					Desc: "是否只看免费课程",
				},
				"page_size": {
					Type: schema.Integer, // 整数
					Desc: "返回数量，默认5",
				},
			}),
		},
		func(ctx context.Context, params *CourseQueryParams) (*CourseQueryResult, error) {
			if params.PageSize <= 0 {     // 没传数量
				params.PageSize = 5       // 默认 5
			}
			return queryFn(ctx, params)   // 调用注入的查询函数
		},
	)
}

// QueryCoursesFromDB 默认的课程查询实现（由service层注入实际DB查询）
func QueryCoursesFromDB(queryFn func(ctx context.Context, params *CourseQueryParams) (*CourseQueryResult, error)) tool.InvokableTool {
	return NewCourseTool(queryFn)         // 别名函数，语义更清楚
}
```

### 17.2 `app/aigc/tool/user_tool.go` —— 用户查询工具（结构和课程工具一模一样）

```go
package tool                              // 包名

import (                                  // 导入
	"context"                            // 上下文

	"github.com/cloudwego/eino/components/tool"      // 工具接口
	"github.com/cloudwego/eino/components/tool/utils" // 工具工厂
	"github.com/cloudwego/eino/schema"               // schema
)

// UserToolParams 用户查询参数
type UserToolParams struct {
	UserID   int64  `json:"user_id,omitempty" jsonschema:"description=用户ID"` // 用户 ID
	Username string `json:"username,omitempty" jsonschema:"description=用户名称"` // 用户名
}

// UserToolResult 用户查询结果
type UserToolResult struct {
	ID       int64  `json:"id"`       // ID
	Username string `json:"username"` // 用户名
	Type     int    `json:"type"`     // 1-学生 2-老师 3-管理员
	Status   int    `json:"status"`   // 1-正常 0-禁用
}

// NewUserTool 创建用户信息查询工具
func NewUserTool(queryFn func(ctx context.Context, params *UserToolParams) (*UserToolResult, error)) tool.InvokableTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "query_user",       // 工具名
			Desc: "查询用户信息，包括用户名、用户类型(学生/教师/管理员)等。当需要查看某个用户的详细信息时调用此工具。",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"user_id": {Type: schema.Integer, Desc: "用户ID"}, // 参数
				"username": {Type: schema.String, Desc: "用户名称"}, // 参数
			}),
		},
		func(ctx context.Context, params *UserToolParams) (*UserToolResult, error) {
			return queryFn(ctx, params) // 调用注入的实现
		},
	)
}
```

---

## 18. 第 16 步：`app/aigc/agent/` —— 大白话：四个“专家”

| 文件 | 大白话 | 关键点 |
|---|---|---|
| `route_agent.go` | 前台分诊：判断用户意图 | `QuickRoute` 用关键词，`Route` 用 LLM |
| `chat_agent.go` | 通用客服：什么都能聊 | 用 Eino `react.NewAgent`，可调工具 |
| `recommend_agent.go` | 课程顾问：推荐课程 | 和 ChatAgent 同模板，系统提示不同 |
| `buy_agent.go` | 购买顾问：引导下单 | 和 ChatAgent 同模板，系统提示不同 |

### 18.1 `app/aigc/agent/route_agent.go` —— 意图路由

```go
package agent                             // 包名

import (                                  // 导入
	"context"                            // 上下文
	"fmt"                                // 格式化
	"strings"                            // 字符串

	"github.com/cloudwego/eino/components/model" // 模型接口
	"github.com/cloudwego/eino/schema"           // 消息
)

// AgentType Agent类型（每个子Agent对应一个后端服务模块）
type AgentType string                    // 自定义字符串类型

const (                                  // 常量
	AgentTypeChat   AgentType = "chat"   // 通用对话
	AgentTypeCourse AgentType = "course" // 课程模块
	AgentTypeTrade  AgentType = "trade"  // 交易模块
	AgentTypeUser   AgentType = "user"   // 用户模块

	// 兼容旧名称
	AgentTypeRecommend = AgentTypeCourse // 旧名：推荐 = 课程
	AgentTypeBuy       = AgentTypeTrade  // 旧名：购买 = 交易
)

// RouteAgent 路由Agent - 根据用户意图分发到不同Agent
type RouteAgent struct {
	chatModel model.ChatModel             // 用来做意图分类的模型
}

// RouteResult 路由结果
type RouteResult struct {
	AgentType AgentType `json:"agent_type"` // 选中的 Agent
	Confidence float64  `json:"confidence"` // 置信度
	Summary   string    `json:"summary"`    // 意图摘要
}

// NewRouteAgent 创建路由Agent
func NewRouteAgent(chatModel model.ChatModel) *RouteAgent {
	return &RouteAgent{chatModel: chatModel} // 保存模型
}

const routePrompt = `你是一个意图分类器。根据用户的问题，判断应该由哪个子Agent来处理。

可选的子Agent（每个负责一个后端服务模块）：
1. "course" - 课程模块(CourseAgent)：查询课程、推荐课程、课程分类、课程详情
2. "trade" - 交易模块(TradeAgent)：购买课程、下单、支付、订单查询、退款、购物车
3. "user" - 用户模块(UserAgent)：用户信息、学习进度、学习记录、个人中心
4. "chat" - 通用对话(ChatAgent)：其他一般性问题、技术问答、学习建议

请只返回一个JSON对象：
{"agent_type": "course|trade|user|chat", "confidence": 0.9, "summary": "用户意图简述"}

注意：只返回JSON，不要有其他文字。` // 这是给 LLM 的分类提示词

// Route 分析用户意图并路由
func (a *RouteAgent) Route(ctx context.Context, question string) (*RouteResult, error) {
	messages := []*schema.Message{        // 构造消息
		schema.SystemMessage(routePrompt), // 系统提示：你是分类器
		schema.UserMessage(question),      // 用户问题
	}

	resp, err := a.chatModel.Generate(ctx, messages) // 调用 LLM
	if err != nil {                       // 失败
		return nil, fmt.Errorf("路由分析失败: %w", err)
	}

	// 解析返回的JSON
	content := strings.TrimSpace(resp.Content) // 去空格
	// 提取JSON部分
	if idx := strings.Index(content, "{"); idx >= 0 { // 找第一个 {
		content = content[idx:]          // 从 { 开始截
	}
	if idx := strings.LastIndex(content, "}"); idx >= 0 { // 找最后一个 }
		content = content[:idx+1]        // 截到 }
	}

	result := &RouteResult{}              // 结果对象
	// 简单解析
	if strings.Contains(content, "course") || strings.Contains(content, "recommend") {
		result.AgentType = AgentTypeCourse // 含 course → 课程
	} else if strings.Contains(content, "trade") || strings.Contains(content, "buy") {
		result.AgentType = AgentTypeTrade  // 含 trade/buy → 交易
	} else if strings.Contains(content, "user") {
		result.AgentType = AgentTypeUser    // 含 user → 用户
	} else {
		result.AgentType = AgentTypeChat    // 其他 → 通用
	}
	result.Confidence = 0.85              // 固定置信度（简化版）
	result.Summary = question             // 摘要

	return result, nil                    // 返回
}

// QuickRoute 快速路由（基于关键词匹配，不调用LLM）
func QuickRoute(question string) AgentType {
	q := strings.ToLower(question)        // 转小写，方便匹配

	// 交易模块关键词 → TradeAgent
	tradeKeywords := []string{"购买", "下单", "支付", "付款", "多少钱", "价格", "便宜", "优惠", "打折", "充值", "订单", "退款", "购物车", "买单"}
	for _, kw := range tradeKeywords {    // 遍历关键词
		if strings.Contains(q, kw) {      // 命中
			return AgentTypeTrade         // 交易
		}
	}

	// 用户模块关键词 → UserAgent
	userKeywords := []string{"我的", "学习进度", "学习记录", "个人信息", "账号", "头像", "昵称", "已购", "我的课程", "学习计划"}
	for _, kw := range userKeywords {     // 遍历
		if strings.Contains(q, kw) {      // 命中
			return AgentTypeUser          // 用户
		}
	}

	// 课程模块关键词 → CourseAgent
	courseKeywords := []string{"推荐", "有什么课", "哪些课", "学什么", "课程", "适合", "入门", "进阶", "找课", "搜课", "分类"}
	for _, kw := range courseKeywords {   // 遍历
		if strings.Contains(q, kw) {      // 命中
			return AgentTypeCourse        // 课程
		}
	}

	return AgentTypeChat                  // 都没命中 → 通用
}

// IsRAGQuery 判断是否需要RAG知识库检索
// 售后、平台介绍、活动福利、内容质量、社区互动、企业机构合作等问题走RAG
func IsRAGQuery(question string) bool {
	q := strings.ToLower(question)        // 转小写

	// RAG知识库关键词（覆盖售后、平台介绍、活动福利、内容质量、社区互动等）
	ragKeywords := []string{
		// 售后相关
		"退款", "退课", "售后", "发票", "换课", "下架", "转让",
		// 账号相关
		"注册", "登录", "密码", "验证码", "注销", "换绑", "账号被盗",
		// 支付相关
		"支付失败", "扣款", "掉单", "支付方式", "支付宝", "微信支付",
		// 平台介绍
		"天机学堂是什么", "平台介绍", "靠谱", "资质", "合作院校", "合作企业",
		"讲师", "师资", "学员规模", "课程数量", "区别", "竞品",
		"企业文化", "使命", "愿景", "价值观", "奖项", "荣誉",
		// 优惠券与活动
		"优惠券", "领券", "满减", "折扣", "秒杀", "拼团", "活动",
		"VIP", "会员", "积分", "签到", "邀请好友",
		// 考试与认证
		"考试", "结业", "认证", "补考", "证书", "成绩",
		// 技术问题
		"无法播放", "卡顿", "闪退", "崩溃", "进度不同步", "网络异常",
		// 客服相关
		"联系客服", "客服", "投诉", "反馈",
		// 平台规则
		"版权", "隐私", "个人信息", "数据安全",
		// 企业机构
		"企业培训", "团购", "企业账号", "定制",
		// 社区互动
		"社区", "论坛", "问答", "讨论",
	}

	for _, kw := range ragKeywords {      // 遍历
		if strings.Contains(q, kw) {      // 命中
			return true                   // 需要 RAG
		}
	}

	return false                          // 不需要
}
```

### 18.2 `app/aigc/agent/chat_agent.go` —— 通用对话 Agent（Eino ReAct 模板）

> 这是你第一次看到 Eino 的 `react.NewAgent`。你只需要理解：
> - `ToolCallingModel`：支持“调工具”的模型。
> - `Tools`：给模型哪些工具。
> - `MessageModifier`：每次调模型前，自动在最前面插入系统提示。
> - `MaxStep`：最多允许多少轮“思考→调工具→再思考”。

```go
package agent                             // 包名

import (                                  // 导入
	"context"                            // 上下文
	"fmt"                                // 格式化

	"tjxt/app/aigc/memory"               // 记忆

	"github.com/cloudwego/eino/components/model" // 模型接口
	"github.com/cloudwego/eino/components/tool"  // 工具接口
	"github.com/cloudwego/eino/compose"          // 编排
	"github.com/cloudwego/eino/flow/agent/react" // ReAct Agent
	"github.com/cloudwego/eino/schema"           // 消息
)

// ChatAgent 通用对话Agent - 处理一般性问答，可调用工具
type ChatAgent struct {
	agent     *react.Agent                // Eino 的 ReAct Agent
	mem       *memory.RedisMemory         // 记忆
	chatModel model.ToolCallingChatModel  // 模型（留存，方便以后直接用）
}

// ChatAgentConfig 对话Agent配置
type ChatAgentConfig struct {
	ChatModel model.ToolCallingChatModel // 模型
	RedisMem  *memory.RedisMemory        // 记忆
	Tools     []tool.BaseTool            // 工具列表
}

const chatSystemPrompt = `你是天机学堂的AI助手"小天"，一个友好、专业的智能助教。

你的职责：
1. 帮助学员解答课程相关问题
2. 推荐合适的课程
3. 解答技术疑问
4. 提供学习建议

回答规范：
- 使用简洁清晰的中文回答
- 对于课程相关问题，可以调用工具查询课程信息
- 如果不确定答案，诚实告知用户
- 保持友好、耐心的态度
- 回答要有条理，必要时使用列表或分点说明` // 系统提示词

// NewChatAgent 创建通用对话Agent
func NewChatAgent(ctx context.Context, cfg *ChatAgentConfig) (*ChatAgent, error) {
	tools := cfg.Tools                   // 取工具
	if len(tools) == 0 {                 // 如果没传
		// 默认工具
		tools = []tool.BaseTool{}        // 空列表
	}

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: cfg.ChatModel, // 使用支持工具调用的模型
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: tools,                // 把工具交给 Agent
		},
		MessageModifier: func(ctx context.Context, msgs []*schema.Message) []*schema.Message {
			// 插入系统提示
			sysMsg := schema.SystemMessage(chatSystemPrompt) // 系统消息
			return append([]*schema.Message{sysMsg}, msgs...) // 放在最前面
		},
		MaxStep: 5,                      // 最多 5 步工具调用
	})
	if err != nil {                      // 创建失败
		return nil, fmt.Errorf("创建ChatAgent失败: %w", err)
	}

	return &ChatAgent{                   // 返回
		agent:     agent,                // Eino Agent
		mem:       cfg.RedisMem,         // 记忆
		chatModel: cfg.ChatModel,        // 模型
	}, nil
}

// Chat 普通对话（非流式）
func (a *ChatAgent) Chat(ctx context.Context, conversationID, question string) (string, error) {
	// 加载历史
	history, _ := a.mem.GetMessages(ctx, conversationID) // 忽略错误，没有历史就当空

	// 构建消息
	messages := make([]*schema.Message, 0, len(history)+1) // 预分配
	messages = append(messages, history...)                // 先放历史
	messages = append(messages, schema.UserMessage(question)) // 再放新问题

	// 调用Agent
	resp, err := a.agent.Generate(ctx, messages) // Agent 自动决定是否调工具
	if err != nil {                              // 失败
		return "", fmt.Errorf("Agent对话失败: %w", err)
	}

	// 保存对话记录
	a.mem.AddMessage(ctx, conversationID, schema.UserMessage(question)) // 存用户问题
	a.mem.AddMessage(ctx, conversationID, schema.AssistantMessage(resp.Content, nil)) // 存 AI 回答

	return resp.Content, nil             // 返回回答
}

// ChatStream 流式对话
func (a *ChatAgent) ChatStream(ctx context.Context, conversationID, question string) (<-chan string, error) {
	// 加载历史
	history, _ := a.mem.GetMessages(ctx, conversationID) // 取历史

	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)                // 历史
	messages = append(messages, schema.UserMessage(question)) // 新问题

	// 流式调用
	stream, err := a.agent.Stream(ctx, messages) // 返回流
	if err != nil {                              // 失败
		return nil, fmt.Errorf("Agent流式对话失败: %w", err)
	}

	// 创建输出channel
	ch := make(chan string, 32)          // 带缓冲的字符串通道
	go func() {                          // 开协程读流
		defer close(ch)                  // 结束时关闭通道
		var fullAnswer string            // 累积完整回答
		for {
			chunk, err := stream.Recv()  // 读一块
			if err != nil {              // 读完了
				break
			}
			if chunk.Content != "" {     // 有内容
				fullAnswer += chunk.Content // 累积
				ch <- chunk.Content      // 发给调用方
			}
		}
		// 保存完整对话
		if fullAnswer != "" {            // 有回答才存
			a.mem.AddMessage(ctx, conversationID, schema.UserMessage(question))
			a.mem.AddMessage(ctx, conversationID, schema.AssistantMessage(fullAnswer, nil))
		}
	}()

	return ch, nil                        // 返回通道
}
```

### 18.3 `recommend_agent.go` 和 `buy_agent.go` —— 同模板，只换提示词

> 这两个文件的结构和 `chat_agent.go` **99% 一样**，你只需要对比它们的差异：

```go
// RecommendAgent 课程推荐Agent —— 和 ChatAgent 相比，只多了 CourseTool
type RecommendAgent struct {
	agent     *react.Agent               // Eino Agent
	mem       *memory.RedisMemory        // 记忆
	chatModel model.ToolCallingChatModel // 模型
}

const recommendSystemPrompt = `你是天机学堂的课程推荐专家"小天"。
你的职责：
1. 根据用户的需求和水平，推荐最合适的课程
2. 介绍课程的特点、难度、适合人群
3. 帮助用户了解课程体系和分类
推荐规范：
- 先了解用户的学习目标和当前水平
- 推荐时说明推荐理由
- 每次推荐2-5门课程为宜
- 使用工具查询课程信息来给出准确推荐
- 如果用户描述模糊，先引导用户明确需求
- 推荐格式：课程名称 + 简要介绍 + 推荐理由`

func NewRecommendAgent(ctx context.Context, cfg *RecommendAgentConfig) (*RecommendAgent, error) {
	tools := []tool.BaseTool{}           // 工具列表
	if cfg.CourseTool != nil {           // 有课程工具
		tools = append(tools, cfg.CourseTool) // 加进去
	}

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: cfg.ChatModel, // 模型
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: tools,                // 工具
		},
		MessageModifier: func(ctx context.Context, msgs []*schema.Message) []*schema.Message {
			sysMsg := schema.SystemMessage(recommendSystemPrompt) // 推荐提示词
			return append([]*schema.Message{sysMsg}, msgs...)
		},
		MaxStep: 3,                      // 推荐最多 3 步
	})
	if err != nil {
		return nil, fmt.Errorf("创建RecommendAgent失败: %w", err)
	}
	return &RecommendAgent{agent: agent, mem: cfg.RedisMem, chatModel: cfg.ChatModel}, nil
}

// Recommend 非流式推荐；RecommendStream 流式推荐
// 这两个方法的代码和 ChatAgent.Chat / ChatStream 完全一样，只是错误信息换成“推荐失败”
```

```go
// BuyAgent 购买引导Agent —— 和 RecommendAgent 几乎一样
const buySystemPrompt = `你是天机学堂的购买顾问"小天"。
你的职责：
1. 帮助用户了解课程价格和优惠信息
2. 引导用户完成购买流程
3. 解答支付、退款等相关问题
服务规范：
- 耐心解答价格和支付相关问题
- 主动告知当前优惠活动
- 引导用户加入购物车或直接下单
- 对于退款问题，说明退款政策和流程
- 使用工具查询课程价格信息
- 语气友好，不要给用户购买压力`

// NewBuyAgent 创建购买 Agent；BuyChat / BuyChatStream 和 ChatAgent 同模板
// 差异只在系统提示词和 MaxStep=3
```

**小白总结 Agent 模板**：
```
1. 定义结构体：agent + mem + chatModel
2. 定义系统提示词
3. NewXxxAgent：
   - 收集工具
   - react.NewAgent(... ToolsConfig, MessageModifier, MaxStep)
4. Xxx 非流式：GetMessages → 拼消息 → agent.Generate → AddMessage
5. XxxStream 流式：GetMessages → 拼消息 → agent.Stream → goroutine 读流 → AddMessage
```

---

## 19. 第 17 步：`app/aigc/skill/` —— 大白话：给 AI 装“技能包”和“外部工具”

> 这一层解决三个问题：
> 1. **Skill**：把“怎么处理某类任务”写成 Markdown（`SKILL.md`），AI 需要时再读，不用把一堆说明全塞进提示词。
> 2. **Tool**：内部工具，直接查天机学堂数据库（课程、订单、用户、学习统计、服务状态）。
> 3. **MCP**：外部工具服务器，用 JSON-RPC 启动子进程（比如 PDF 读取、网页抓取、浏览器自动化）。
>
> 最后 `react.go` 把这三者串起来：**让 LLM 先做计划，再按计划加载 Skill / 调 Tool / 调 MCP，最后把结果交给主模型生成回答。**

### 19.1 `app/aigc/skill/skill.go` —— Skill 目录管理

```go
package skill                             // 包名

import (                                  // 导入
	"context"                            // 上下文
	"fmt"                                // 格式化
	"io"                                 // 读取 HTTP 响应
	"net/http"                           // 下载 SKILL.md
	"os"                                 // 文件操作
	"path/filepath"                      // 路径拼接
	"strings"                            // 字符串
	"sync"                               // 读写锁
	"time"                               // 时间

	"github.com/zeromicro/go-zero/core/logx" // 日志
)

// Skill 是一个完整的技能目录包
// 目录结构:
//   skill-name/
//   ├── SKILL.md       ← 主指令文件（必须）
//   ├── scripts/       ← 脚本文件（可选）
//   ├── assets/        ← 模板/资源（可选）
//   └── ...            ← 其他文件
type Skill struct {
	Name        string   `json:"name"`        // 技能名称（目录名）
	DirPath     string   `json:"dirPath"`     // 目录绝对路径
	Description string   `json:"description"` // 描述（从 SKILL.md 提取）
	Content     string   `json:"content"`     // SKILL.md 完整内容
	Files       []string `json:"files"`       // 目录下所有文件
	Scripts     []string `json:"scripts"`     // scripts/ 下的脚本
	Source      string   `json:"source"`      // 来源：url / local
	InstalledAt int64    `json:"installedAt"` // 安装时间
}

// Manager 技能管理器（管理技能目录的安装、列表、读取、删除）
type Manager struct {
	mu      sync.RWMutex                 // 读写锁：保护 skills
	dataDir string                       // 技能根目录
	skills  map[string]*Skill            // 内存索引：名字 -> 技能
	client  *http.Client                 // 下载用 HTTP 客户端
}

var globalManager *Manager              // 全局单例

// InitManager 初始化技能管理器
func InitManager(dataDir string) *Manager {
	if dataDir == "" {                   // 没传目录
		dataDir = "app/aigc/skills"      // 默认目录
	}
	os.MkdirAll(dataDir, 0755)           // 确保目录存在

	m := &Manager{                       // 创建管理器
		dataDir: dataDir,                // 根目录
		skills:  make(map[string]*Skill), // 初始化索引
		client:  &http.Client{Timeout: 30 * time.Second}, // 30 秒超时
	}
	globalManager = m                    // 保存全局单例

	m.loadFromDisk()                     // 从磁盘加载已有技能
	return m
}

// GetManager 获取全局技能管理器
func GetManager() *Manager {
	return globalManager                 // 直接返回
}

// loadFromDisk 扫描skills目录，加载所有包含SKILL.md的子目录
func (m *Manager) loadFromDisk() {
	entries, err := os.ReadDir(m.dataDir) // 读目录
	if err != nil {                       // 读失败
		return                            // 直接返回（第一次可能目录为空）
	}

	for _, entry := range entries {       // 遍历每个条目
		if !entry.IsDir() {               // 不是目录
			// 兼容旧版: 单独的.md文件也加载
			if strings.HasSuffix(entry.Name(), ".md") { // 是 md 文件
				m.loadLegacyMdFile(entry.Name()) // 按旧格式加载
			}
			continue                      // 继续下一个
		}

		// 检查目录内是否有SKILL.md
		skillMdPath := filepath.Join(m.dataDir, entry.Name(), "SKILL.md") // 拼路径
		if _, err := os.Stat(skillMdPath); os.IsNotExist(err) { // 不存在
			continue                      // 跳过
		}

		s, err := m.loadSkillDir(entry.Name()) // 加载完整目录
		if err != nil {                   // 失败
			logx.Errorf("[Skill] 加载技能目录失败 %s: %v", entry.Name(), err)
			continue
		}
		m.skills[s.Name] = s              // 放进索引
	}

	logx.Infof("[Skill] 从磁盘加载了 %d 个技能", len(m.skills)) // 打日志
}

// loadSkillDir 加载一个技能目录
func (m *Manager) loadSkillDir(dirName string) (*Skill, error) {
	dirPath := filepath.Join(m.dataDir, dirName) // 技能目录
	skillMdPath := filepath.Join(dirPath, "SKILL.md") // 主文件

	content, err := os.ReadFile(skillMdPath) // 读 SKILL.md
	if err != nil {
		return nil, err
	}

	s := &Skill{                          // 构造技能对象
		Name:        dirName,             // 目录名就是技能名
		DirPath:     dirPath,             // 目录
		Description: extractDescription(string(content)), // 提取描述
		Content:     string(content),     // 完整内容
		Files:       make([]string, 0),   // 文件列表
		Scripts:     make([]string, 0),   // 脚本列表
		Source:      "local",             // 本地加载
		InstalledAt: time.Now().UnixMilli(), // 安装时间
	}

	// 扫描目录内所有文件
	filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {   // 出错或目录
			return nil                    // 跳过
		}
		relPath, _ := filepath.Rel(dirPath, path) // 相对路径
		s.Files = append(s.Files, relPath)        // 记录文件

		// 识别脚本文件
		if strings.HasPrefix(relPath, "scripts") { // 在 scripts 下
			s.Scripts = append(s.Scripts, relPath) // 记录脚本
		}
		return nil
	})

	return s, nil                         // 返回
}

// loadLegacyMdFile 兼容旧版单独.md文件
func (m *Manager) loadLegacyMdFile(fileName string) {
	content, err := os.ReadFile(filepath.Join(m.dataDir, fileName)) // 读文件
	if err != nil {
		return
	}
	name := strings.TrimSuffix(fileName, ".md") // 去掉 .md 当名字
	m.skills[name] = &Skill{                    // 放进索引
		Name:        name,
		DirPath:     filepath.Join(m.dataDir, fileName),
		Description: extractDescription(string(content)),
		Content:     string(content),
		Files:       []string{fileName},
		Scripts:     nil,
		Source:      "local",
		InstalledAt: time.Now().UnixMilli(),
	}
}

// InstallFromURL 从URL安装技能（下载.md文件，创建目录结构）
func (m *Manager) InstallFromURL(ctx context.Context, url string) (*Skill, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil) // 创建请求
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	resp, err := m.client.Do(req)        // 下载
	if err != nil {
		return nil, fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()              // 记得关闭

	if resp.StatusCode != 200 {          // 非 200
		return nil, fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)   // 读全部内容
	if err != nil {
		return nil, fmt.Errorf("读取内容失败: %w", err)
	}

	content := string(body)              // 转字符串
	name := extractNameFromURL(url)      // 从 URL 猜名字
	if name == "" {                      // 猜不到
		name = extractNameFromContent(content) // 从内容标题猜
	}
	if name == "" {                      // 还猜不到
		name = fmt.Sprintf("skill_%d", time.Now().Unix()) // 用时间戳
	}

	return m.Install(name, content, url) // 真正安装
}

// Install 安装技能（创建目录 + 写入SKILL.md）
func (m *Manager) Install(name, content, source string) (*Skill, error) {
	name = sanitizeName(name)            // 清理名字里的非法字符

	// 创建技能目录
	skillDir := filepath.Join(m.dataDir, name) // 目录
	if err := os.MkdirAll(skillDir, 0755); err != nil { // 创建
		return nil, fmt.Errorf("创建技能目录失败: %w", err)
	}

	// 写入SKILL.md
	skillMdPath := filepath.Join(skillDir, "SKILL.md") // 文件路径
	if err := os.WriteFile(skillMdPath, []byte(content), 0644); err != nil { // 写文件
		return nil, fmt.Errorf("保存SKILL.md失败: %w", err)
	}

	// 创建scripts目录（预留）
	os.MkdirAll(filepath.Join(skillDir, "scripts"), 0755) // 建 scripts 目录

	skill := &Skill{                     // 构造对象
		Name:        name,
		DirPath:     skillDir,
		Description: extractDescription(content),
		Content:     content,
		Files:       []string{"SKILL.md"},
		Scripts:     nil,
		Source:      source,
		InstalledAt: time.Now().UnixMilli(),
	}

	m.mu.Lock()                          // 加写锁
	m.skills[name] = skill               // 更新索引
	m.mu.Unlock()                        // 解锁

	logx.Infof("[Skill] 安装技能: %s -> %s (来源: %s)", name, skillDir, source)
	return skill, nil
}

// List 列出所有已安装技能
func (m *Manager) List() []*Skill {
	m.mu.RLock()                         // 读锁
	defer m.mu.RUnlock()                 // 解锁

	list := make([]*Skill, 0, len(m.skills)) // 结果
	for _, s := range m.skills {          // 遍历
		list = append(list, &Skill{       // 复制一份（不返回完整 Content，省流量）
			Name:        s.Name,
			DirPath:     s.DirPath,
			Description: s.Description,
			Files:       s.Files,
			Scripts:     s.Scripts,
			Source:      s.Source,
			InstalledAt: s.InstalledAt,
		})
	}
	return list
}

// Get 获取技能完整内容
func (m *Manager) Get(name string) (*Skill, bool) {
	m.mu.RLock()                         // 读锁
	defer m.mu.RUnlock()
	s, ok := m.skills[name]              // 查索引
	return s, ok
}

// Delete 删除技能（删除整个目录）
func (m *Manager) Delete(name string) error {
	m.mu.Lock()                          // 写锁
	defer m.mu.Unlock()

	s, ok := m.skills[name]              // 查
	if !ok {
		return fmt.Errorf("技能不存在: %s", name)
	}

	os.RemoveAll(s.DirPath)              // 删目录
	delete(m.skills, name)               // 删索引
	logx.Infof("[Skill] 删除技能: %s", name)
	return nil
}

// MatchSkills 根据用户问题匹配相关技能
func (m *Manager) MatchSkills(question string) []*Skill {
	m.mu.RLock()                         // 读锁
	defer m.mu.RUnlock()

	var matched []*Skill                 // 结果
	q := strings.ToLower(question)       // 转小写
	for _, s := range m.skills {          // 遍历技能
		if strings.Contains(q, strings.ToLower(s.Name)) || // 问题里有技能名
			containsAnyKeyword(q, s.Content) {              // 或内容里有关键词
			matched = append(matched, s) // 命中
		}
	}
	return matched
}

// GetRelevantContent 获取与问题相关的技能指导内容
func (m *Manager) GetRelevantContent(question string) string {
	matched := m.MatchSkills(question)   // 先匹配
	if len(matched) == 0 {               // 没有
		return ""                        // 返回空
	}

	var sb strings.Builder               // 拼字符串
	sb.WriteString("=== 可用技能指导 ===\n")
	for _, s := range matched {          // 遍历命中的技能
		sb.WriteString(fmt.Sprintf("\n【技能: %s】\n%s\n", s.Name, s.Content))
	}
	return sb.String()                   // 返回拼好的内容
}

// ===== 辅助函数 =====

func extractDescription(content string) string { // 从 SKILL.md 提取第一段非标题文字
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "---") {
			continue                     // 跳过空行、标题、分隔线
		}
		if len([]rune(line)) > 50 {      // 太长
			return string([]rune(line)[:50]) + "..."
		}
		return line                      // 第一段有效文字就是描述
	}
	return "无描述"
}

func extractNameFromURL(url string) string { // 从 URL 最后一段猜名字
	parts := strings.Split(url, "/")
	if len(parts) == 0 { return "" }
	last := parts[len(parts)-1]
	last = strings.TrimSuffix(last, ".md")
	last = strings.TrimSuffix(last, ".markdown")
	if idx := strings.Index(last, "?"); idx > 0 { last = last[:idx] }
	return last
}

func extractNameFromContent(content string) string { // 从第一个 # 标题猜名字
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return sanitizeName(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}

func sanitizeName(name string) string { // 清理名字
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, "\\", "-")
	if len([]rune(name)) > 30 {
		name = string([]rune(name)[:30])
	}
	return name
}

func containsAnyKeyword(question, content string) bool { // 简单关键词匹配
	keywords := []string{"推荐", "购买", "课程", "订单", "学习", "考试", "复习", "代码", "部署", "搜索"}
	for _, kw := range keywords {
		if strings.Contains(content, kw) && strings.Contains(question, kw) {
			return true
		}
	}
	return false
}
```

### 19.2 `app/aigc/skill/tools.go` —— 内部工具注册表

> 这里注册了 5 个内部工具。每个工具 = 名字 + 描述 + 关键词 + 执行函数。`ReActExecutor` 会通过 `ListTools` 把名字告诉 LLM，通过 `Execute` 真正执行。

```go
package skill                             // 包名

import (                                  // 导入
	"context"                            // 上下文
	"fmt"                                // 格式化
	"net"                                // 检查端口
	"strings"                            // 字符串
	"time"                               // 时间

	"gorm.io/gorm"                        // GORM
)

// InternalTool 内部工具（调用后端数据库接口）
type InternalTool struct {
	Name        string                    // 工具名
	Description string                    // 描述（给 LLM 看）
	API         string                    // 对应哪个后端接口（展示用）
	Keywords    []string                  // 关键词（回退匹配用）
	ExecuteFn   func(ctx context.Context, db *gorm.DB, params map[string]interface{}) (*ToolResult, error)
	// 执行函数：参数是 context、数据库、LLM 给的参数
}

// ToolResult 工具执行结果
type ToolResult struct {
	Render  string      `json:"render"`  // 前端渲染类型：course_list / order_list / ...
	Label   string      `json:"label"`   // 结果标签
	Count   int         `json:"count"`   // 数量
	Data    interface{} `json:"data"`    // 结构化数据（给前端）
	Summary string      `json:"summary"` // 文本摘要（给 LLM）
}

// ToolRegistry 内部工具注册表
type ToolRegistry struct {
	tools map[string]*InternalTool        // 名字 -> 工具
	db    *gorm.DB                        // 数据库连接
}

var globalToolRegistry *ToolRegistry     // 全局单例

// InitToolRegistry 初始化内部工具注册表
func InitToolRegistry(db *gorm.DB) *ToolRegistry {
	globalToolRegistry = &ToolRegistry{   // 创建
		tools: make(map[string]*InternalTool), // 初始化
		db:    db,                        // 保存数据库
	}
	globalToolRegistry.registerBuiltinTools() // 注册内置工具
	return globalToolRegistry
}

// GetToolRegistry 获取全局工具注册表
func GetToolRegistry() *ToolRegistry { return globalToolRegistry }

// Execute 执行工具
func (r *ToolRegistry) Execute(ctx context.Context, toolName string, params map[string]interface{}) (*ToolResult, error) {
	tool, ok := r.tools[toolName]        // 查工具
	if !ok {
		return nil, fmt.Errorf("工具不存在: %s", toolName)
	}
	return tool.ExecuteFn(ctx, r.db, params) // 调执行函数
}

// MatchTools 根据问题匹配工具
func (r *ToolRegistry) MatchTools(question string) []*InternalTool {
	var matched []*InternalTool          // 结果
	q := strings.ToLower(question)       // 小写
	for _, t := range r.tools {           // 遍历工具
		for _, kw := range t.Keywords {   // 遍历关键词
			if strings.Contains(q, strings.ToLower(kw)) { // 命中
				matched = append(matched, t) // 加入
				break                  // 一个工具只加一次
			}
		}
	}
	return matched
}

// ListTools 列出所有内部工具
func (r *ToolRegistry) ListTools() []ToolDescription {
	list := make([]ToolDescription, 0, len(r.tools)) // 结果
	for _, t := range r.tools {          // 遍历
		list = append(list, ToolDescription{ // 转成描述结构
			Server:      "internal",     // 来源：内部
			Name:        t.Name,         // 名字
			Description: t.Description,  // 描述
			Type:        "internal",     // 类型
		})
	}
	return list
}

// GetTool 获取工具信息
func (r *ToolRegistry) GetTool(name string) (*InternalTool, bool) {
	t, ok := r.tools[name]               // 查
	return t, ok
}

// ===== 注册内置工具 =====

func (r *ToolRegistry) registerBuiltinTools() {
	r.tools["course_search"] = &InternalTool{ // 工具：搜课程
		Name:        "course_search",
		Description: "搜索课程，按关键词匹配已上架课程",
		API:         "GET /course/list",
		Keywords:    []string{"课程", "推荐", "有什么课", "找课", "搜课", "入门", "Java", "Go", "Python", "Vue", "React", "MySQL", "Redis", "AI", "前端", "后端", "微服务"},
		ExecuteFn:   execCourseSearch,   // 执行函数
	}

	r.tools["order_query"] = &InternalTool{ // 工具：查订单
		Name:        "order_query",
		Description: "查询用户订单列表和状态",
		API:         "GET /trade/order/list",
		Keywords:    []string{"订单", "购买", "下单", "支付", "买", "退款", "交易", "消费"},
		ExecuteFn:   execOrderQuery,
	}

	r.tools["user_info"] = &InternalTool{ // 工具：查用户
		Name:        "user_info",
		Description: "查询当前用户个人信息",
		API:         "GET /user/info",
		Keywords:    []string{"我的", "个人", "信息", "账号", "用户", "我是谁"},
		ExecuteFn:   execUserInfo,
	}

	r.tools["learning_stats"] = &InternalTool{ // 工具：学习统计
		Name:        "learning_stats",
		Description: "查询学习进度和统计数据",
		API:         "GET /learning/progress",
		Keywords:    []string{"学习进度", "学了", "学习时长", "进度", "学习统计", "完成情况"},
		ExecuteFn:   execLearningStats,
	}

	r.tools["system_status"] = &InternalTool{ // 工具：服务状态
		Name:        "system_status",
		Description: "检查平台各微服务运行状态",
		API:         "GET /system/health",
		Keywords:    []string{"系统状态", "服务状态", "健康", "运行", "宕机", "挂了", "正常吗"},
		ExecuteFn:   execSystemStatus,
	}
}

// ===== 工具执行实现 =====

func execCourseSearch(ctx context.Context, db *gorm.DB, params map[string]interface{}) (*ToolResult, error) {
	keyword, _ := params["keyword"].(string) // 取关键词

	type Course struct {                 // 临时结构
		ID            int64  `gorm:"column:id"`
		Name          string `gorm:"column:name"`
		CoverUrl      string `gorm:"column:cover_url"`
		Price         int    `gorm:"column:price"`
		Free          int    `gorm:"column:free"`
		Score         int    `gorm:"column:score"`
		SectionNum    int    `gorm:"column:section_num"`
		MediaDuration int    `gorm:"column:media_duration"`
	}

	query := db.WithContext(ctx).Table("course").Where("deleted = 0 AND status = 2") // 已上架
	techKws := []string{"Java", "Go", "Python", "Vue", "React", "TypeScript", "MySQL", "Redis", "AI", "LLM", "微服务", "前端", "后端", "Spring", "Docker"}
	for _, kw := range techKws {          // 遍历技术关键词
		if strings.Contains(strings.ToLower(keyword), strings.ToLower(kw)) { // 命中
			query = query.Where("name LIKE ?", "%"+kw+"%") // 按该关键词模糊查
			break                        // 只用一个
		}
	}

	var courses []Course                 // 结果
	query.Order("score DESC").Limit(6).Find(&courses) // 按评分倒序取 6 条

	if len(courses) == 0 {               // 没找到
		return &ToolResult{Render: "empty", Label: "课程搜索完成", Count: 0, Data: "未找到相关课程", Summary: "未找到相关课程"}, nil
	}

	type CD struct {                     // 给前端的数据结构
		ID int64 `json:"id"`; Name string `json:"name"`; CoverUrl string `json:"coverUrl"`
		Price int `json:"price"`; Free int `json:"free"`; Score int `json:"score"`
		SectionNum int `json:"sectionNum"`; MediaDuration int `json:"mediaDuration"`
	}
	displays := make([]CD, 0, len(courses)) // 前端数据
	var sb strings.Builder               // 给 LLM 的文本摘要
	sb.WriteString(fmt.Sprintf("找到%d门课程:\n", len(courses)))
	for i, c := range courses {           // 遍历课程
		price := "免费"
		if c.Free == 0 {                 // 不是免费
			price = fmt.Sprintf("¥%.0f", float64(c.Price)/100) // 分转元
		}
		displays = append(displays, CD{c.ID, c.Name, c.CoverUrl, c.Price, c.Free, c.Score, c.SectionNum, c.MediaDuration})
		sb.WriteString(fmt.Sprintf("%d. %s | %s | 评分%.1f | %d节\n", i+1, c.Name, price, float64(c.Score)/10, c.SectionNum))
	}

	return &ToolResult{Render: "course_list", Label: "课程搜索完成", Count: len(courses), Data: displays, Summary: sb.String()}, nil
}

// execOrderQuery 查订单：查 tj_trade.order，取最近 5 条
// execUserInfo 查用户：查 tj_user.user + 已购数量
// execLearningStats 查学习统计：已购课程数、平台课程数、分类分布
// execSystemStatus 检查服务状态：对每个端口做 TCP 拨号，2 秒超时
// 这四个函数的结构和 execCourseSearch 一样：查库 → 组装 Data + Summary → 返回 ToolResult
```

### 19.3 `app/aigc/skill/mcp_client.go` —— MCP 客户端（启动子进程 + JSON-RPC）

> MCP 协议本质：启动一个子进程（如 `npx @modelcontextprotocol/server-filesystem`），通过它的 **stdin 发 JSON 请求**，从 **stdout 读 JSON 响应**。这个文件就是做“进程 + 管道 + 请求/响应配对”。

```go
package skill                             // 包名

import (                                  // 导入
	"bufio"                              // 缓冲读取
	"context"                            // 上下文
	"encoding/json"                      // JSON
	"fmt"                                // 格式化
	"io"                                 // 管道接口
	"os/exec"                            // 启动子进程
	"sync"                               // 锁
	"sync/atomic"                        // 原子计数
	"time"                               // 超时

	"github.com/zeromicro/go-zero/core/logx" // 日志
)

// MCPClient MCP协议客户端（JSON-RPC 2.0 over stdio）
// 通过启动子进程(npx/docker等) + stdin/stdout通信
type MCPClient struct {
	name    string                       // 服务器名
	command string                       // 启动命令：npx / docker / node
	args    []string                     // 参数
	env     map[string]string            // 环境变量

	cmd    *exec.Cmd                     // 子进程
	stdin  io.WriteCloser                // 写管道（发给子进程）
	stdout *bufio.Reader                 // 读管道（从子进程读）

	mu      sync.Mutex                   // 保护 running/stdin
	running bool                         // 是否运行中
	reqID   atomic.Int64                 // 请求 ID 自增

	// 响应等待队列
	pending   map[int64]chan *MCPResponse // 请求 ID -> 等待响应的通道
	pendingMu sync.Mutex                  // 保护 pending
}

// MCPRequest JSON-RPC 2.0 请求
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"` // 固定 "2.0"
	ID      int64       `json:"id"`      // 请求 ID
	Method  string      `json:"method"`  // 方法名，如 tools/call
	Params  interface{} `json:"params,omitempty"` // 参数
}

// MCPResponse JSON-RPC 2.0 响应
type MCPResponse struct {
	JSONRPC string          `json:"jsonrpc"` // "2.0"
	ID      int64           `json:"id"`      // 对应请求 ID
	Result  json.RawMessage `json:"result,omitempty"` // 成功结果
	Error   *MCPError       `json:"error,omitempty"`  // 错误
}

// MCPError JSON-RPC 错误
type MCPError struct {
	Code    int    `json:"code"`    // 错误码
	Message string `json:"message"` // 错误消息
}

// MCPToolInfo MCP工具声明
type MCPToolInfo struct {
	Name        string                 `json:"name"`        // 工具名
	Description string                 `json:"description"` // 描述
	InputSchema map[string]interface{} `json:"inputSchema,omitempty"` // 参数 schema
}

// NewMCPClient 创建MCP客户端（子进程模式）
func NewMCPClient(name, command string, args []string, env map[string]string) *MCPClient {
	return &MCPClient{
		name:    name,
		command: command,
		args:    args,
		env:     env,
		pending: make(map[int64]chan *MCPResponse), // 初始化等待表
	}
}

func (c *MCPClient) Name() string { return c.name } // 名字

// Start 启动MCP服务器子进程
func (c *MCPClient) Start(ctx context.Context) error {
	c.mu.Lock()                          // 加锁
	defer c.mu.Unlock()                  // 解锁

	if c.running {                       // 已经运行
		return nil                       // 直接返回
	}

	c.cmd = exec.Command(c.command, c.args...) // 创建子进程命令

	// 设置环境变量
	if len(c.env) > 0 {                  // 有额外环境变量
		env := c.cmd.Environ()           // 继承当前环境
		for k, v := range c.env {        // 遍历
			env = append(env, fmt.Sprintf("%s=%s", k, v)) // 追加
		}
		c.cmd.Env = env
	}

	// 获取stdin/stdout
	var err error
	c.stdin, err = c.cmd.StdinPipe()     // 拿到写管道
	if err != nil {
		return fmt.Errorf("创建stdin管道失败: %w", err)
	}

	stdoutPipe, err := c.cmd.StdoutPipe() // 拿到读管道
	if err != nil {
		return fmt.Errorf("创建stdout管道失败: %w", err)
	}
	c.stdout = bufio.NewReader(stdoutPipe) // 包一层缓冲

	// 启动进程
	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("启动MCP服务器失败[%s %v]: %w", c.command, c.args, err)
	}

	c.running = true                     // 标记运行中
	logx.Infof("[MCP] 启动服务器: %s (PID: %d, 命令: %s %v)", c.name, c.cmd.Process.Pid, c.command, c.args)

	// 后台读取stdout响应
	go c.readLoop()                      // 开协程读响应

	// 监控进程退出
	go func() {
		c.cmd.Wait()                     // 等进程结束
		c.mu.Lock()                      // 加锁
		c.running = false                // 标记停止
		c.mu.Unlock()                    // 解锁
		logx.Infof("[MCP] 服务器退出: %s", c.name)
	}()

	return nil
}

// Stop 停止MCP服务器子进程
func (c *MCPClient) Stop() {
	c.mu.Lock()                          // 加锁
	defer c.mu.Unlock()

	if !c.running {                      // 没运行
		return
	}

	if c.stdin != nil { c.stdin.Close() } // 关写管道
	if c.cmd != nil && c.cmd.Process != nil { // 有进程
		c.cmd.Process.Kill()             // 强杀
	}
	c.running = false                    // 标记停止
	logx.Infof("[MCP] 停止服务器: %s", c.name)
}

// IsRunning 检查进程是否运行中
func (c *MCPClient) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

// Initialize 初始化MCP连接（握手）
func (c *MCPClient) Initialize(ctx context.Context) error {
	params := map[string]interface{}{    // 握手参数
		"protocolVersion": "2024-11-05", // 协议版本
		"capabilities":    map[string]interface{}{}, // 能力（空）
		"clientInfo": map[string]interface{}{ // 客户端信息
			"name":    "tianji-xiaotian",
			"version": "1.0.0",
		},
	}
	_, err := c.call(ctx, "initialize", params) // 发 initialize 请求
	if err != nil {
		return err
	}

	// 发送 initialized 通知
	c.notify("notifications/initialized", nil) // 标准 MCP 流程
	return nil
}

// ListTools 列出MCP服务器提供的所有工具
func (c *MCPClient) ListTools(ctx context.Context) ([]MCPToolInfo, error) {
	result, err := c.call(ctx, "tools/list", nil) // 调 tools/list
	if err != nil {
		return nil, err
	}

	var resp struct {                     // 解析结果
		Tools []MCPToolInfo `json:"tools"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("解析工具列表失败: %w", err)
	}
	return resp.Tools, nil
}

// CallTool 调用MCP工具
func (c *MCPClient) CallTool(ctx context.Context, toolName string, arguments map[string]interface{}) (interface{}, error) {
	params := map[string]interface{}{    // 参数
		"name":      toolName,           // 工具名
		"arguments": arguments,           // 参数
	}
	result, err := c.call(ctx, "tools/call", params) // 调 tools/call
	if err != nil {
		return nil, err
	}

	var resp interface{}                 // 解析任意 JSON
	if err := json.Unmarshal(result, &resp); err != nil {
		return string(result), nil        // 不是 JSON 就返回原文字
	}
	return resp, nil
}

// call 发送JSON-RPC请求并等待响应
func (c *MCPClient) call(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	if !c.IsRunning() {                  // 没运行
		return nil, fmt.Errorf("MCP服务器[%s]未运行", c.name)
	}

	id := c.reqID.Add(1)                 // 自增请求 ID

	// 注册响应等待通道
	respCh := make(chan *MCPResponse, 1) // 缓冲 1
	c.pendingMu.Lock()                   // 锁
	c.pending[id] = respCh               // 登记
	c.pendingMu.Unlock()                 // 解锁

	defer func() {                       // 函数结束时清理
		c.pendingMu.Lock()
		delete(c.pending, id)            // 删除登记
		c.pendingMu.Unlock()
	}()

	// 发送请求
	reqBody := MCPRequest{               // 构造请求
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	data, err := json.Marshal(reqBody)   // 转 JSON
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	c.mu.Lock()                          // 锁住 stdin
	_, err = c.stdin.Write(append(data, '\n')) // 写一行给子进程
	c.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("写入stdin失败[%s]: %w", c.name, err)
	}

	// 等待响应（带超时）
	timeout := time.After(180 * time.Second) // 180 秒超时（工具可能很慢）
	select {
	case resp := <-respCh:               // 收到响应
		if resp.Error != nil {           // 有错误
			return nil, fmt.Errorf("MCP错误[%d]: %s", resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil           // 返回结果
	case <-timeout:                       // 超时
		return nil, fmt.Errorf("MCP请求超时[%s]: %s", c.name, method)
	case <-ctx.Done():                    // 上下文取消
		return nil, ctx.Err()
	}
}

// notify 发送通知（不需要响应）
func (c *MCPClient) notify(method string, params interface{}) {
	msg := map[string]interface{}{       // 通知没有 id
		"jsonrpc": "2.0",
		"method":  method,
	}
	if params != nil { msg["params"] = params }
	data, _ := json.Marshal(msg)
	c.mu.Lock()
	if c.stdin != nil {
		c.stdin.Write(append(data, '\n'))
	}
	c.mu.Unlock()
}

// readLoop 后台读取stdout响应
func (c *MCPClient) readLoop() {
	for {
		line, err := c.stdout.ReadBytes('\n') // 按行读
		if err != nil {
			return                        // 进程退出或管道关闭
		}

		if len(line) == 0 { continue }

		var resp MCPResponse             // 解析 JSON
		if err := json.Unmarshal(line, &resp); err != nil {
			continue                      // 跳过非 JSON 行
		}

		// 路由到对应的等待者
		c.pendingMu.Lock()
		ch, ok := c.pending[resp.ID]     // 按 ID 找等待通道
		c.pendingMu.Unlock()

		if ok {
			ch <- &resp                   // 把响应发给等待者
		}
	}
}
```

### 19.4 `app/aigc/skill/mcp_registry.go` —— MCP 服务器注册表

```go
package skill                             // 包名

import (                                  // 导入
	"context"                            // 上下文
	"fmt"                                // 格式化
	"sync"                               // 锁

	"github.com/zeromicro/go-zero/core/logx" // 日志
)

// MCPServerConfig MCP服务器配置（标准格式，兼容Cline/Claude Desktop）
type MCPServerConfig struct {
	Command string            `json:"command"`       // 启动命令
	Args    []string          `json:"args"`          // 参数
	Env     map[string]string `json:"env,omitempty"` // 环境变量
}

// MCPServer 已连接的MCP服务器信息
type MCPServer struct {
	Name   string          `json:"name"`   // 名字
	Config MCPServerConfig `json:"config"` // 配置
	Status string          `json:"status"` // running / stopped / error
	Tools  []MCPToolInfo   `json:"tools"`  // 工具列表
}

// MCPRegistry MCP服务器注册表
type MCPRegistry struct {
	mu      sync.RWMutex                  // 读写锁
	servers map[string]*mcpServerEntry    // 名字 -> 条目
}

type mcpServerEntry struct {
	info   MCPServer                      // 展示信息
	client *MCPClient                     // 客户端
}

var globalMCPRegistry *MCPRegistry        // 全局单例

// InitMCPRegistry 初始化MCP注册表
func InitMCPRegistry() *MCPRegistry {
	globalMCPRegistry = &MCPRegistry{servers: make(map[string]*mcpServerEntry)}
	return globalMCPRegistry
}

// GetMCPRegistry 获取全局MCP注册表
func GetMCPRegistry() *MCPRegistry { return globalMCPRegistry }

// AddServer 添加并启动MCP服务器（子进程模式）
func (r *MCPRegistry) AddServer(ctx context.Context, name string, config MCPServerConfig) (*MCPServer, error) {
	if old, ok := r.servers[name]; ok {  // 已存在
		old.client.Stop()                // 先停旧的
	}

	client := NewMCPClient(name, config.Command, config.Args, config.Env) // 创建客户端
	if err := client.Start(ctx); err != nil { // 启动子进程
		return r.saveError(name, config, client, fmt.Errorf("启动失败: %w", err)) // 保存错误状态
	}

	if err := client.Initialize(ctx); err != nil { // 握手
		client.Stop()
		return r.saveError(name, config, client, fmt.Errorf("初始化失败: %w", err))
	}

	tools, err := client.ListTools(ctx) // 发现工具
	if err != nil {
		tools = []MCPToolInfo{}          // 失败也继续，只是没工具
		logx.Errorf("[MCP] 发现工具失败[%s]: %v", name, err)
	}

	entry := &mcpServerEntry{             // 构造条目
		info: MCPServer{Name: name, Config: config, Status: "running", Tools: tools},
		client: client,
	}
	r.mu.Lock()                           // 写锁
	r.servers[name] = entry               // 注册
	r.mu.Unlock()

	logx.Infof("[MCP] 启动服务器 %s (%s %v) - 发现 %d 个工具", name, config.Command, config.Args, len(tools))
	return &entry.info, nil
}

// saveError 保存错误状态
func (r *MCPRegistry) saveError(name string, config MCPServerConfig, client *MCPClient, err error) (*MCPServer, error) {
	entry := &mcpServerEntry{             // 构造错误条目
		info: MCPServer{Name: name, Config: config, Status: "error", Tools: []MCPToolInfo{}},
		client: client,
	}
	r.mu.Lock()
	r.servers[name] = entry
	r.mu.Unlock()
	return &entry.info, err
}

// RemoveServer 停止并移除MCP服务器
func (r *MCPRegistry) RemoveServer(name string) error {
	r.mu.Lock()                           // 写锁
	defer r.mu.Unlock()

	entry, ok := r.servers[name]
	if !ok { return fmt.Errorf("MCP服务器不存在: %s", name) }

	entry.client.Stop()                   // 停进程
	delete(r.servers, name)               // 删条目
	logx.Infof("[MCP] 移除服务器: %s", name)
	return nil
}

// StopAll 停止所有MCP服务器（服务关闭时调用）
func (r *MCPRegistry) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for name, entry := range r.servers {
		entry.client.Stop()
		logx.Infof("[MCP] 停止服务器: %s", name)
	}
}

// ListServers 列出所有MCP服务器
func (r *MCPRegistry) ListServers() []MCPServer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]MCPServer, 0, len(r.servers))
	for _, entry := range r.servers {
		list = append(list, entry.info)
	}
	return list
}

// HasServer 检查MCP服务器是否存在
func (r *MCPRegistry) HasServer(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.servers[name]
	return ok
}

// CallTool 调用MCP工具
func (r *MCPRegistry) CallTool(ctx context.Context, serverName, toolName string, args map[string]interface{}) (interface{}, error) {
	r.mu.RLock()                          // 读锁
	entry, ok := r.servers[serverName]
	r.mu.RUnlock()

	if !ok { return nil, fmt.Errorf("MCP服务器不存在: %s", serverName) }
	if entry.info.Status != "running" {
		return nil, fmt.Errorf("MCP服务器[%s]未运行(状态: %s)", serverName, entry.info.Status)
	}
	return entry.client.CallTool(ctx, toolName, args) // 交给客户端
}

// GetAllTools 获取所有MCP服务器的所有工具
func (r *MCPRegistry) GetAllTools() []ToolDescription {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var tools []ToolDescription
	for _, entry := range r.servers {
		if entry.info.Status != "running" { continue }
		for _, t := range entry.info.Tools {
			tools = append(tools, ToolDescription{
				Server:      entry.info.Name,
				Name:        t.Name,
				Description: t.Description,
				Type:        "mcp",
				InputSchema: t.InputSchema,
			})
		}
	}
	return tools
}

// ToolDescription 工具描述
type ToolDescription struct {
	Server      string                 `json:"server"`      // 来源服务器
	Name        string                 `json:"name"`        // 工具名
	Description string                 `json:"description"` // 描述
	Type        string                 `json:"type"`        // internal / mcp
	InputSchema map[string]interface{} `json:"inputSchema,omitempty"` // 参数 schema
}
```

### 19.5 `app/aigc/skill/react.go` —— 子 Agent 的“思考→计划→执行”循环（核心）

> 这是 AI 主线最重要的一段。流程：
> 1. 把“可用 Skill 名称+描述、可用 Tool 名称+描述、可用 MCP 工具+schema”给 LLM。
> 2. 让 LLM 返回一个 JSON 计划：`[{action:"read_skill", target:"..."}, {action:"call_tool", target:"course_search"}]`。
> 3. 按计划逐个执行，把结果拼成 `Context`。
> 4. 最后主模型拿着 `Context` 生成自然语言回答。

```go
package skill                             // 包名

import (                                  // 导入
	"context"                            // 上下文
	"encoding/json"                      // 解析 LLM 返回的 JSON
	"fmt"                                // 格式化
	"strings"                            // 字符串

	"github.com/cloudwego/eino/components/model" // 模型接口
	"github.com/cloudwego/eino/schema"           // 消息
	"github.com/zeromicro/go-zero/core/logx"     // 日志
)

// ReAct配置
const (
	MaxToolRetries = 2                    // 单个工具最大重试次数
	MaxPlanSteps   = 4                    // 计划最多步骤数
)

// EventCallback SSE事件回调
type EventCallback func(eventType string, data interface{}) // 用来给前端发 thinking/tool_call/tool_result

// PlanStep 子Agent生成的计划步骤
type PlanStep struct {
	Step   int                    `json:"step"`   // 步骤序号
	Action string                 `json:"action"` // call_tool / call_mcp / read_skill / respond
	Target string                 `json:"target"` // 目标：工具名/skill名/mcp工具名
	Params map[string]interface{} `json:"params"` // 工具参数
	Reason string                 `json:"reason"` // 为什么这么做
	Status string                 `json:"status"` // pending/running/done/failed
	Result string                 `json:"result"` // 结果摘要
}

// ReActResult ReAct执行最终结果
type ReActResult struct {
	Success  bool       `json:"success"`  // 是否成功
	Plan     []PlanStep `json:"plan"`     // 执行计划
	Context  string     `json:"context"`  // 所有工具结果汇总（给主模型）
	Attempts int        `json:"attempts"` // 执行步数
}

// ReActExecutor ReAct循环执行器
type ReActExecutor struct {
	toolRegistry *ToolRegistry             // 内部工具
	mcpRegistry  *MCPRegistry              // MCP 工具
	skillManager *Manager                  // 技能
	chatModel    model.ToolCallingChatModel // 用来做计划的模型
}

// NewReActExecutor 创建ReAct执行器
func NewReActExecutor(chatModel model.ToolCallingChatModel) *ReActExecutor {
	return &ReActExecutor{
		toolRegistry: GetToolRegistry(),  // 全局工具表
		mcpRegistry:  GetMCPRegistry(),   // 全局 MCP 表
		skillManager: GetManager(),       // 全局技能管理器
		chatModel:    chatModel,          // 模型
	}
}

// Execute 执行ReAct循环（LLM自主决策）
func (e *ReActExecutor) Execute(ctx context.Context, question string, sendEvent EventCallback) *ReActResult {
	result := &ReActResult{Plan: make([]PlanStep, 0)} // 初始化结果

	// ===== 第1步：子Agent思考 - 只看名称列表，决定需要什么 =====
	sendEvent("thinking", map[string]string{"step": "react_think", "content": "子Agent: 分析任务，决策需要加载什么..."})

	// 构建可用能力摘要（只给名称+描述，不给全部内容）
	capabilitySummary := e.buildCapabilitySummary() // 生成能力清单

	// 让LLM决策: 需要什么skill + 什么tool + 执行计划
	plan, err := e.llmPlan(ctx, question, capabilitySummary) // 让 LLM 出计划
	if err != nil {                          // 计划失败
		logx.Infof("[ReAct] LLM规划失败: %v, 回退到关键词匹配", err)
		// 回退: 用关键词匹配工具
		return e.fallbackExecute(ctx, question, sendEvent) // 关键词兜底
	}

	// 广播计划给前端
	for i, step := range plan {
		sendEvent("thinking", map[string]string{
			"step":    fmt.Sprintf("plan_%d", i+1),
			"content": fmt.Sprintf("计划%d: [%s] %s (%s)", step.Step, step.Action, step.Target, step.Reason),
		})
	}

	// ===== 第2步：按计划逐步执行 =====
	var toolContext strings.Builder          // 汇总工具结果

	for i := range plan {
		step := &plan[i]                    // 取指针，方便改状态
		step.Status = "running"             // 标记运行中

		switch step.Action {
		case "read_skill":                  // 按需加载 Skill
			sendEvent("thinking", map[string]string{"step": "react_load", "content": fmt.Sprintf("子Agent: 加载Skill[%s]...", step.Target)})
			if s, ok := e.skillManager.Get(step.Target); ok { // 找到技能
				toolContext.WriteString(fmt.Sprintf("【Skill指导: %s】\n%s\n\n", s.Name, s.Content)) // 把 SKILL.md 内容拼进去
				step.Status = "done"
				step.Result = "Skill加载成功"
			} else {                         // 没找到
				step.Status = "failed"
				step.Result = "Skill不存在"
			}

		case "call_tool":                   // 调内部工具
			toolResult, err := e.executeToolWithRetry(ctx, step.Target, question, sendEvent) // 带重试执行
			if err != nil {
				step.Status = "failed"
				step.Result = err.Error()
			} else {
				step.Status = "done"
				step.Result = toolResult.Summary
				toolContext.WriteString(toolResult.Summary + "\n") // 汇总结果
			}

		case "call_mcp":                    // 调 MCP 工具
			mcpResult, err := e.executeMCPWithRetry(ctx, step.Target, step.Params, sendEvent) // 带参数执行
			if err != nil {
				step.Status = "failed"
				step.Result = err.Error()
			} else {
				step.Status = "done"
				step.Result = fmt.Sprintf("%v", mcpResult)
				toolContext.WriteString(fmt.Sprintf("MCP[%s]结果: %v\n", step.Target, mcpResult))
			}

		case "respond":                     // 直接回答，不调工具
			step.Status = "done"
			step.Result = "直接基于知识回答"
		}

		result.Attempts++                   // 步数 +1
	}

	result.Plan = plan
	result.Context = toolContext.String()   // 最终上下文
	result.Success = true
	return result
}

// buildCapabilitySummary 构建可用能力摘要（只给LLM看名称+描述，不给全部内容）
func (e *ReActExecutor) buildCapabilitySummary() string {
	var sb strings.Builder

	// Skill列表（只有名称+描述）
	skills := e.skillManager.List()
	if len(skills) > 0 {
		sb.WriteString("可用Skill(指令文档):\n")
		for _, s := range skills {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", s.Name, s.Description))
		}
	} else {
		sb.WriteString("可用Skill: 无\n")
	}

	// 内部工具列表
	tools := e.toolRegistry.ListTools()
	if len(tools) > 0 {
		sb.WriteString("可用Tool(内部接口):\n")
		for _, t := range tools {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", t.Name, t.Description))
		}
	}

	// MCP工具列表（包含 inputSchema，让 LLM 知道参数结构）
	mcpTools := e.mcpRegistry.GetAllTools()
	if len(mcpTools) > 0 {
		sb.WriteString("可用MCP(外部工具):\n")
		for _, t := range mcpTools {
			sb.WriteString(fmt.Sprintf("- %s:%s: %s\n", t.Server, t.Name, t.Description))
			if t.InputSchema != nil {
				schemaJSON, _ := json.Marshal(t.InputSchema)
				sb.WriteString(fmt.Sprintf("  inputSchema: %s\n", string(schemaJSON)))
			}
		}
	} else {
		sb.WriteString("可用MCP: 无（没有连接任何外部MCP服务器，不要编造MCP工具）\n")
	}

	return sb.String()
}

// llmPlan 让LLM决策并生成执行计划
func (e *ReActExecutor) llmPlan(ctx context.Context, question, capabilities string) ([]PlanStep, error) {
	planPrompt := fmt.Sprintf(`你是一个任务规划器。根据用户问题，决定需要加载什么Skill、调用什么Tool来完成。

以下是当前系统中实际可用的能力（只能使用这些，绝对不能编造不存在的工具）:
%s

用户问题: %s

请返回JSON格式的执行计划（最多%d步），格式:
[{"step":1,"action":"read_skill/call_tool/call_mcp/respond","target":"名称","params":{},"reason":"原因"}]

严格规则:
- 只能使用上面列出的工具，绝对不能编造不存在的工具名
- 如果没有合适的工具能完成任务，直接用action=respond回答
- 只选择真正需要的，不要全部加载
- 如果需要Skill指导，action=read_skill，target=skill名称
- 如果需要查数据，action=call_tool，target=工具名
- 如果有MCP工具且需要外部服务，action=call_mcp，target=服务器:工具名
- 对于call_mcp，必须根据工具的inputSchema在params中提供正确的参数（不要只传input）
- 如果不需要任何工具就能回答，action=respond，target=direct
- 只返回JSON数组，不要其他文字`, capabilities, question, MaxPlanSteps)

	messages := []*schema.Message{       // 构造消息
		schema.SystemMessage("你是一个JSON计划生成器，只输出JSON数组。"),
		schema.UserMessage(planPrompt),
	}

	resp, err := e.chatModel.Generate(ctx, messages) // 调 LLM
	if err != nil {
		return nil, err
	}

	// 解析JSON计划
	content := resp.Content
	start := strings.Index(content, "[") // 找 [
	end := strings.LastIndex(content, "]") // 找 ]
	if start < 0 || end < 0 || end <= start {
		return nil, fmt.Errorf("LLM未返回有效JSON")
	}
	jsonStr := content[start : end+1]    // 截出 JSON 数组

	var plan []PlanStep                  // 解析
	if err := json.Unmarshal([]byte(jsonStr), &plan); err != nil {
		return nil, fmt.Errorf("解析计划失败: %w", err)
	}

	// 验证计划: 过滤掉不存在的工具（防止LLM幻觉）
	validPlan := make([]PlanStep, 0, len(plan))
	for _, step := range plan {
		switch step.Action {
		case "read_skill":               // 检查 Skill 是否存在
			if _, ok := e.skillManager.Get(step.Target); !ok {
				logx.Infof("[ReAct] 跳过不存在的Skill: %s", step.Target)
				continue
			}
		case "call_tool":                // 检查 Tool 是否存在
			if _, ok := e.toolRegistry.GetTool(step.Target); !ok {
				logx.Infof("[ReAct] 跳过不存在的Tool: %s", step.Target)
				continue
			}
		case "call_mcp":                 // 检查 MCP target 格式 server:tool
			parts := strings.SplitN(step.Target, ":", 2)
			if len(parts) != 2 || !e.mcpRegistry.HasServer(parts[0]) {
				logx.Infof("[ReAct] 跳过不存在的MCP: %s", step.Target)
				continue
			}
		}
		validPlan = append(validPlan, step) // 通过验证
	}

	// 如果所有步骤都被过滤了，回退为直接回答
	if len(validPlan) == 0 {
		validPlan = []PlanStep{{Step: 1, Action: "respond", Target: "direct", Reason: "无可用工具"}}
	}

	// 初始化状态
	for i := range validPlan {
		validPlan[i].Step = i + 1        // 重新编号
		validPlan[i].Status = "pending"
	}

	logx.Infof("[ReAct] LLM生成计划: %d步(验证后%d步)", len(plan), len(validPlan))
	return validPlan, nil
}

// executeToolWithRetry 执行内部工具（失败重试）
func (e *ReActExecutor) executeToolWithRetry(ctx context.Context, toolName, question string, sendEvent EventCallback) (*ToolResult, error) {
	tool, ok := e.toolRegistry.GetTool(toolName) // 查工具
	if !ok {
		return nil, fmt.Errorf("工具不存在: %s", toolName)
	}

	var lastErr error
	for retry := 0; retry <= MaxToolRetries; retry++ { // 最多重试 2 次
		if retry > 0 {
			sendEvent("thinking", map[string]string{"step": "react_retry", "content": fmt.Sprintf("子Agent: 工具[%s]第%d次重试", toolName, retry)})
		}

		sendEvent("tool_call", map[string]interface{}{ // 通知前端：开始调工具
			"tool": tool.Name, "label": tool.Description,
			"api": tool.API, "params": map[string]string{"keyword": question}, "retry": retry,
		})

		result, err := e.toolRegistry.Execute(ctx, toolName, map[string]interface{}{"keyword": question, "userId": "1"})
		// 执行：把问题当 keyword 传进去；userId 暂时写死 1
		if err != nil {                  // 失败
			lastErr = err
			sendEvent("tool_result", map[string]interface{}{ // 通知前端失败
				"tool": toolName, "label": tool.Description,
				"render": "empty", "count": 0, "result": fmt.Sprintf("失败(第%d次): %v", retry+1, err),
			})
			continue                     // 重试
		}

		sendEvent("tool_result", map[string]interface{}{ // 通知前端成功
			"tool": toolName, "label": result.Label,
			"render": result.Render, "count": result.Count, "result": result.Data,
		})
		return result, nil               // 成功返回
	}
	return nil, fmt.Errorf("工具[%s]重试%d次后仍失败: %w", toolName, MaxToolRetries, lastErr)
}

// executeMCPWithRetry 执行MCP工具（失败重试，使用LLM生成的参数）
func (e *ReActExecutor) executeMCPWithRetry(ctx context.Context, target string, params map[string]interface{}, sendEvent EventCallback) (interface{}, error) {
	parts := strings.SplitN(target, ":", 2) // server:tool
	if len(parts) != 2 {
		return nil, fmt.Errorf("MCP目标格式错误: %s (应为 server:tool)", target)
	}
	serverName, toolName := parts[0], parts[1] // 拆开

	if params == nil { params = map[string]interface{}{} } // 参数兜底

	var lastErr error
	for retry := 0; retry <= MaxToolRetries; retry++ { // 重试
		if retry > 0 {
			sendEvent("thinking", map[string]string{"step": "react_retry", "content": fmt.Sprintf("子Agent: MCP[%s]第%d次重试", target, retry)})
		}

		sendEvent("tool_call", map[string]interface{}{ // 通知前端
			"tool": toolName, "label": fmt.Sprintf("MCP[%s]", serverName),
			"api": fmt.Sprintf("MCP://%s", target), "params": params, "retry": retry,
		})

		result, err := e.mcpRegistry.CallTool(ctx, serverName, toolName, params) // 调 MCP
		if err != nil {                  // 失败
			lastErr = err
			sendEvent("tool_result", map[string]interface{}{
				"tool": toolName, "label": fmt.Sprintf("MCP[%s]", serverName),
				"render": "empty", "count": 0, "result": fmt.Sprintf("MCP失败(第%d次): %v", retry+1, err),
			})
			continue
		}

		sendEvent("tool_result", map[string]interface{}{ // 成功
			"tool": toolName, "label": fmt.Sprintf("MCP[%s]", serverName),
			"render": "json", "count": 1, "result": result,
		})
		return result, nil
	}
	return nil, fmt.Errorf("MCP[%s]重试%d次后仍失败: %w", target, MaxToolRetries, lastErr)
}

// fallbackExecute 回退方案：关键词匹配工具执行
func (e *ReActExecutor) fallbackExecute(ctx context.Context, question string, sendEvent EventCallback) *ReActResult {
	result := &ReActResult{Plan: make([]PlanStep, 0)}
	matched := e.toolRegistry.MatchTools(question) // 关键词匹配
	if len(matched) == 0 {
		result.Context = ""              // 没有可用工具
		return result
	}

	tool := matched[0]                   // 只用第一个
	toolResult, err := e.executeToolWithRetry(ctx, tool.Name, question, sendEvent)
	if err != nil {
		result.Context = fmt.Sprintf("工具执行失败: %v", err)
		return result
	}

	result.Success = true
	result.Context = toolResult.Summary
	result.Plan = append(result.Plan, PlanStep{
		Step: 1, Action: "call_tool", Target: tool.Name,
		Reason: "关键词匹配", Status: "done", Result: toolResult.Summary,
	})
	return result
}
```

### 19.6 `app/aigc/skill/init.go` —— 一键初始化

```go
package skill                             // 包名

import (                                  // 导入
	"context"                            // 上下文
	"encoding/json"                      // 解析 MCP 配置 JSON

	"github.com/zeromicro/go-zero/core/logx" // 日志
	"gorm.io/gorm"                        // 数据库
)

// Init 初始化整个 Skill + MCP + Tool 系统
func Init(db *gorm.DB, mcpConfigs map[string]string, skillDataDir string) {
	// 1. 初始化 Skill 管理器（目录结构）
	InitManager(skillDataDir)

	// 2. 初始化内部工具注册表（后端接口调用）
	InitToolRegistry(db)

	// 3. 初始化 MCP 注册表（外部工具服务器）
	registry := InitMCPRegistry()

	// 启动配置中的 MCP 服务器
	// 配置格式: {"name": "{\"command\":\"npx\",\"args\":[\"-y\",\"@pkg/name\"]}"}
	ctx := context.Background()
	for name, configStr := range mcpConfigs { // 遍历配置
		var config MCPServerConfig
		if err := json.Unmarshal([]byte(configStr), &config); err != nil { // 解析 JSON
			logx.Errorf("[MCP] %s 配置解析失败: %v", name, err)
			continue
		}
		_, err := registry.AddServer(ctx, name, config) // 启动 MCP
		if err != nil {
			logx.Infof("[MCP] %s 启动失败，稍后可重试: %v", name, err)
		}
	}

	logx.Infof("[Skill+MCP] 初始化完成: %d个技能, %d个内部工具, %d个MCP服务器",
		len(GetManager().List()), len(GetToolRegistry().ListTools()), len(registry.ListServers()))
}
```

---

## 20. 第 18 步：`app/aigc/rag/` —— 大白话：AI 的“资料室”

> RAG = Retrieval-Augmented Generation，先查资料再回答。
> 完整链路：`问题 → 向量化 → Qdrant 相似度搜索 → Cohere 精排 → 拼进提示词 → LLM 回答`。
> 知识库是 `rag知识库/` 目录下的 Markdown 文件，需要先用 `scripts/import_rag` 导入 Qdrant。

### 20.1 `app/aigc/rag/config.go` —— RAG 配置

```go
package rag                               // 包名

import "time"                             // 时间

// Config RAG系统完整配置
type Config struct {
	// Embedding配置（DashScope OpenAI兼容接口）
	EmbeddingAPIKey string `json:",optional"`  // Key
	EmbeddingModel  string `json:",default=text-embedding-v2"` // 模型
	EmbeddingBase   string `json:",default=https://dashscope.aliyuncs.com/compatible-mode/v1"` // 接口
	EmbeddingDim    int    `json:",default=1536"` // 维度

	// Qdrant向量数据库
	QdrantURL        string `json:",default=http://localhost:6333"` // 地址
	QdrantCollection string `json:",default=rag_knowledge"`         // 集合

	// Cohere Rerank重排序
	CohereAPIKey string `json:",optional"` // Key
	RerankModel  string `json:",default=rerank-multilingual-v2.0"` // 模型
	RerankTopN   int    `json:",default=3"` // 精排保留数

	// Redis缓存
	RedisAddr     string        // Redis 地址
	RedisPassword string        // Redis 密码
	CacheTTL      time.Duration `json:",default=3600"` // 缓存 TTL（秒）

	// 知识库文档目录
	KnowledgeBaseDir string `json:",optional"` // 目录

	// 检索参数
	SearchTopK int `json:",default=10"` // 召回数量
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		EmbeddingModel:   "text-embedding-v2",
		EmbeddingBase:    "https://dashscope.aliyuncs.com/compatible-mode/v1",
		EmbeddingDim:     1536,
		QdrantURL:        "http://localhost:6333",
		QdrantCollection: "rag_knowledge",
		RerankModel:      "rerank-multilingual-v2.0",
		RerankTopN:       3,
		CacheTTL:         time.Hour,
		SearchTopK:       10,
	}
}
```

### 20.2 `app/aigc/rag/chunker.go` —— 把 Markdown 切成知识块

> 为什么切块？因为不能把整本知识库塞给模型。切成 500~800 字的小块，检索时只取最相关的几块。
> 这个项目优先按 `### Q1: 问题` 这种问答标题切；没有问答格式就按空行分段切。

```go
package rag                               // 包名

import (                                  // 导入
	"fmt"                                // 格式化
	"os"                                 // 读文件
	"path/filepath"                      // 路径
	"regexp"                             // 正则
	"strings"                            // 字符串

	"github.com/google/uuid"             // UUID
)

// Chunk 文档块（向量化和检索的最小单元）
type Chunk struct {
	ID        string            `json:"id"`       // 唯一 ID
	Content   string            `json:"content"`  // 块文本
	Source    string            `json:"source"`   // 来源文件
	Question  string            `json:"question"` // 原始问题（QA 格式）
	Section   string            `json:"section"`  // 章节
	Metadata  map[string]string `json:"metadata"` // 元数据
}

// Chunker Markdown文档分块器
type Chunker struct {
	maxChunkSize int                      // 最大块大小（字符数）
}

// NewChunker 创建分块器
func NewChunker(maxChunkSize int) *Chunker {
	if maxChunkSize <= 0 {
		maxChunkSize = 800               // 默认 800 字
	}
	return &Chunker{maxChunkSize: maxChunkSize}
}

// questionRegex 匹配 #### Q数字: 问题标题 或 ### Q数字: 问题标题
var questionRegex = regexp.MustCompile(`(?m)^#{3,4}\s+(Q\d+[:：].+)$`)

// headerRegex 匹配 ## 或 ### 章节标题
var headerRegex = regexp.MustCompile(`(?m)^#{2,3}\s+(.+)$`)

// ChunkMarkdown 将Markdown文件按Q&A分块
func (c *Chunker) ChunkMarkdown(filePath string) ([]Chunk, error) {
	data, err := os.ReadFile(filePath)   // 读文件
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	content := string(data)              // 转字符串
	fileName := filepath.Base(filePath)  // 文件名

	// 按问题标题分割文档
	matches := questionRegex.FindAllStringIndex(content, -1) // 找所有 Q 标题位置
	if len(matches) == 0 {               // 没有 QA 格式
		return c.chunkByParagraph(content, fileName), nil // 按段落切
	}

	var chunks []Chunk                   // 结果
	currentSection := ""                 // 当前章节

	for i, loc := range matches {        // 遍历每个 Q
		start := loc[0]                  // 当前 Q 起始位置

		// 提取当前section（从文件开头到当前Q之间的最近章节标题）
		if i == 0 {
			currentSection = c.extractSection(content[:start])
		}

		// 获取当前Q的文本块（从当前Q到下一个Q或文件末尾）
		var chunkText string
		if i+1 < len(matches) {
			chunkText = content[start:matches[i+1][0]] // 到下一个 Q
		} else {
			chunkText = content[start:]                 // 最后一个 Q 到末尾
		}

		// 提取问题文本
		question := strings.TrimSpace(content[loc[0]:loc[1]]) // 标题原文
		question = regexp.MustCompile(`^#{3,4}\s+`).ReplaceAllString(question, "") // 去掉 ### 前缀

		chunks = append(chunks, Chunk{    // 追加块
			ID:       generateChunkID(fileName, question),
			Content:  strings.TrimSpace(chunkText),
			Source:   fileName,
			Question: question,
			Section:  currentSection,
			Metadata: map[string]string{"source": fileName, "section": currentSection},
		})

		// 更新section
		if section := c.extractSection(content[:start]); section != "" {
			currentSection = section
		}
	}

	return chunks, nil
}

// chunkByParagraph 按段落分块（非QA格式的文档）
func (c *Chunker) chunkByParagraph(content, fileName string) []Chunk {
	paragraphs := strings.Split(content, "\n\n") // 按空行切段
	var chunks []Chunk
	var current strings.Builder        // 当前正在拼的块

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" { continue }

		if current.Len()+len(para)+2 > c.maxChunkSize && current.Len() > 0 {
			// 超过最大块大小，先把当前块存起来
			text := strings.TrimSpace(current.String())
			chunks = append(chunks, Chunk{
				ID:      generateChunkID(fileName, text[:min(100, len(text))]),
				Content: text,
				Source:  fileName,
				Section: c.extractSection(text),
				Metadata: map[string]string{"source": fileName},
			})
			current.Reset()              // 清空
		}
		current.WriteString(para)        // 拼段落
		current.WriteString("\n\n")
	}

	// 处理最后一个块
	if current.Len() > 0 {
		text := strings.TrimSpace(current.String())
		chunks = append(chunks, Chunk{
			ID:      generateChunkID(fileName, text[:min(100, len(text))]),
			Content: text,
			Source:  fileName,
			Section: c.extractSection(text),
			Metadata: map[string]string{"source": fileName},
		})
	}

	return chunks
}

// extractSection 提取文本中最后一个 ## 或 ### 标题
func (c *Chunker) extractSection(text string) string {
	matches := headerRegex.FindAllStringSubmatch(text, -1)
	if len(matches) > 0 {
		return strings.TrimSpace(matches[len(matches)-1][1]) // 最后一个标题
	}
	return ""
}

// generateChunkID 生成唯一块 ID
func generateChunkID(source, content string) string {
	return uuid.New().String()           // 用 UUID
}

func min(a, b int) int {                 // 取较小值
	if a < b { return a }
	return b
}
```

### 20.3 `app/aigc/rag/embedder.go` —— 文字转向量

```go
package rag                               // 包名

import (                                  // 导入
	"context"                            // 上下文
	"fmt"                                // 格式化

	"github.com/meguminnnnnnnnn/go-openai" // OpenAI 兼容客户端
)

// Embedder 文本向量化服务
type Embedder struct {
	client *openai.Client                // 客户端
	model  string                        // 模型名
	dim    int                           // 维度
}

// NewEmbedder 创建Embedding服务
func NewEmbedder(apiKey, baseURL, model string, dim int) *Embedder {
	cfg := openai.DefaultConfig(apiKey)  // 默认配置 + Key
	cfg.BaseURL = baseURL                // 改成 DashScope 兼容地址
	client := openai.NewClientWithConfig(cfg) // 创建客户端
	return &Embedder{client: client, model: model, dim: dim}
}

// EmbedTexts 批量文本向量化
// DashScope限制每次最多25条，自动分批处理
func (e *Embedder) EmbedTexts(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 { return nil, nil }

	const batchSize = 25                 // 每批 25 条
	var allEmbeddings [][]float32        // 所有向量

	for i := 0; i < len(texts); i += batchSize { // 分批
		end := i + batchSize
		if end > len(texts) { end = len(texts) }
		batch := texts[i:end]            // 当前批

		resp, err := e.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
			Model: openai.EmbeddingModel(e.model), // 模型
			Input: batch,                // 输入文本
		})
		if err != nil {
			return nil, fmt.Errorf("Embedding API调用失败(batch %d-%d): %w", i, end, err)
		}

		for _, embedding := range resp.Data { // 遍历返回
			vec := make([]float32, len(embedding.Embedding)) // 转 float32
			for j, v := range embedding.Embedding {
				vec[j] = float32(v)
			}
			allEmbeddings = append(allEmbeddings, vec)
		}
	}

	return allEmbeddings, nil
}

// EmbedQuery 单条查询文本向量化
func (e *Embedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	vecs, err := e.EmbedTexts(ctx, []string{text}) // 复用批量
	if err != nil { return nil, err }
	if len(vecs) == 0 { return nil, fmt.Errorf("Embedding返回空结果") }
	return vecs[0], nil                  // 返回第一条
}

// Dimension 向量维度
func (e *Embedder) Dimension() int { return e.dim }
```

### 20.4 `app/aigc/rag/qdrant_store.go` —— 向量数据库读写

> Qdrant 是一个专门存向量的数据库。你只需要知道它有三个操作：
> - `CreateCollection`：建集合（指定维度、余弦距离）。
> - `AddPoints`：写入“向量 + payload（原始文本、来源）”。
> - `Search`：给一个查询向量，返回最相似的 topK 条。

```go
package rag                               // 包名

import (                                  // 导入
	"bytes"                              // 请求体
	"context"                            // 上下文
	"encoding/json"                      // JSON
	"fmt"                                // 格式化
	"io"                                 // 读响应
	"net/http"                           // HTTP
	"time"                               // 超时
)

// Document 检索到的文档块
type Document struct {
	ID       string            `json:"id"`       // ID
	Content  string            `json:"content"`  // 内容
	Source   string            `json:"source"`   // 来源
	Question string            `json:"question"` // 问题
	Section  string            `json:"section"`  // 章节
	Score    float64           `json:"score"`    // 相似度分数
	Metadata map[string]string `json:"metadata,omitempty"` // 元数据
}

// QdrantStore Qdrant向量存储（REST API客户端）
type QdrantStore struct {
	baseURL    string                    // Qdrant 地址
	collection string                    // 集合名
	dim        int                       // 维度
	client     *http.Client              // HTTP 客户端
}

// NewQdrantStore 创建Qdrant向量存储
func NewQdrantStore(baseURL, collection string, dim int) *QdrantStore {
	return &QdrantStore{baseURL: baseURL, collection: collection, dim: dim, client: &http.Client{Timeout: 30 * time.Second}}
}

// qdrantPoint Qdrant点数据结构
type qdrantPoint struct {
	ID      string            `json:"id"`      // 点 ID
	Vector  []float32         `json:"vector"`  // 向量
	Payload map[string]string `json:"payload"` // 附加数据
}

// AddPoints 批量添加向量点
func (s *QdrantStore) AddPoints(ctx context.Context, points []qdrantPoint) error {
	if len(points) == 0 { return nil }

	body := map[string]interface{}{"points": points} // 请求体
	jsonData, err := json.Marshal(body)
	if err != nil { return fmt.Errorf("序列化失败: %w", err) }

	url := fmt.Sprintf("%s/collections/%s/points", s.baseURL, s.collection) // 写入地址
	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(jsonData))
	if err != nil { return err }
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)        // 发请求
	if err != nil { return fmt.Errorf("Qdrant请求失败: %w", err) }
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {          // 失败
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Qdrant返回错误(%d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// Search 向量相似度搜索（余弦相似度）
func (s *QdrantStore) Search(ctx context.Context, queryVector []float32, topK int, filter map[string]string) ([]Document, error) {
	body := map[string]interface{}{      // 请求体
		"vector":       queryVector,     // 查询向量
		"limit":        topK,            // 返回数量
		"with_payload": true,            // 带上 payload
	}

	if len(filter) > 0 {                 // 有过滤条件
		conditions := make([]map[string]interface{}, 0, len(filter))
		for k, v := range filter {
			conditions = append(conditions, map[string]interface{}{
				"key":   k,
				"match": map[string]interface{}{"value": v},
			})
		}
		body["filter"] = map[string]interface{}{"must": conditions}
	}

	jsonData, err := json.Marshal(body)
	if err != nil { return nil, fmt.Errorf("序列化失败: %w", err) }

	url := fmt.Sprintf("%s/collections/%s/points/search", s.baseURL, s.collection) // 搜索地址
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	if err != nil { return nil, err }
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil { return nil, fmt.Errorf("Qdrant搜索失败: %w", err) }
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil { return nil, fmt.Errorf("读取响应失败: %w", err) }

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Qdrant搜索错误(%d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {                  // 解析响应
		Result []struct {
			ID      interface{}       `json:"id"`
			Version int               `json:"version"`
			Score   float64           `json:"score"`
			Payload map[string]string `json:"payload"`
		} `json:"result"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	docs := make([]Document, 0, len(result.Result)) // 转成 Document
	for _, r := range result.Result {
		docs = append(docs, Document{
			ID:       fmt.Sprintf("%v", r.ID),
			Content:  r.Payload["content"],
			Source:   r.Payload["source"],
			Question: r.Payload["question"],
			Section:  r.Payload["section"],
			Score:    r.Score,
			Metadata: r.Payload,
		})
	}
	return docs, nil
}

// CreateCollection 创建Qdrant集合
func (s *QdrantStore) CreateCollection(ctx context.Context) error {
	body := map[string]interface{}{      // 集合配置
		"vectors": map[string]interface{}{
			"size":     s.dim,           // 维度
			"distance": "Cosine",        // 余弦距离
		},
	}
	jsonData, err := json.Marshal(body)
	if err != nil { return err }

	url := fmt.Sprintf("%s/collections/%s", s.baseURL, s.collection) // 建集合地址
	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(jsonData))
	if err != nil { return err }
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil { return fmt.Errorf("创建集合失败: %w", err) }
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("创建集合错误(%d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// CollectionExists 检查集合是否存在
func (s *QdrantStore) CollectionExists(ctx context.Context) (bool, error) {
	url := fmt.Sprintf("%s/collections/%s", s.baseURL, s.collection)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil { return false, err }
	resp, err := s.client.Do(req)
	if err != nil { return false, err }
	defer resp.Body.Close()
	return resp.StatusCode == 200, nil
}

// DeleteCollection 删除集合
func (s *QdrantStore) DeleteCollection(ctx context.Context) error {
	url := fmt.Sprintf("%s/collections/%s", s.baseURL, s.collection)
	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil { return err }
	resp, err := s.client.Do(req)
	if err != nil { return err }
	defer resp.Body.Close()
	return nil
}
```

### 20.5 `app/aigc/rag/cache.go` —— RAG 结果缓存

```go
package rag                               // 包名

import (                                  // 导入
	"context"                            // 上下文
	"encoding/json"                      // JSON
	"fmt"                                // 格式化
	"time"                               // 时间

	"github.com/redis/go-redis/v9"       // Redis
)

// Cache RAG查询结果缓存（Redis）
type Cache struct {
	client *redis.Client                 // Redis 客户端
	ttl    time.Duration                 // 过期时间
	prefix string                        // key 前缀
}

// NewCache 创建Redis缓存
// key格式: rag:query:{md5(query)}
func NewCache(addr, password string, ttl time.Duration) *Cache {
	client := redis.NewClient(&redis.Options{Addr: addr, Password: password}) // 连接
	return &Cache{client: client, ttl: ttl, prefix: "rag:query:"}
}

// Get 获取缓存的查询结果
func (c *Cache) Get(ctx context.Context, query string) ([]Document, bool, error) {
	key := c.prefix + md5Hash(query)     // key
	data, err := c.client.Get(ctx, key).Result() // 读
	if err != nil {
		if err == redis.Nil {            // 没命中
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("Redis读取失败: %w", err)
	}

	var docs []Document                  // 反序列化
	if err := json.Unmarshal([]byte(data), &docs); err != nil {
		return nil, false, fmt.Errorf("反序列化缓存失败: %w", err)
	}
	return docs, true, nil               // 命中
}

// Set 缓存查询结果
func (c *Cache) Set(ctx context.Context, query string, docs []Document) error {
	key := c.prefix + md5Hash(query)
	data, err := json.Marshal(docs)
	if err != nil { return fmt.Errorf("序列化缓存失败: %w", err) }
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

// Invalidate 清除指定查询的缓存
func (c *Cache) Invalidate(ctx context.Context, query string) error {
	return c.client.Del(ctx, c.prefix+md5Hash(query)).Err()
}

// ClearAll 清除所有RAG缓存
func (c *Cache) ClearAll(ctx context.Context) error {
	iter := c.client.Scan(ctx, 0, c.prefix+"*", 100).Iterator() // 扫描
	for iter.Next(ctx) {
		c.client.Del(ctx, iter.Val())     // 逐个删
	}
	return iter.Err()
}

// Close 关闭Redis连接
func (c *Cache) Close() error { return c.client.Close() }
```

### 20.6 `app/aigc/rag/reranker.go` —— Cohere 精排

> 向量检索是“粗排”，可能把意思相近但不够精确的块排前面。Reranker 把“问题 + 每个候选块”一起送进模型，重新打分，取最相关的 3 条。

```go
package rag                               // 包名

import (                                  // 导入
	"bytes"                              // 请求体
	"context"                            // 上下文
	"encoding/json"                      // JSON
	"fmt"                                // 格式化
	"io"                                 // 读响应
	"net/http"                           // HTTP
	"sort"                               // 排序
	"time"                               // 超时
)

// Reranker Cohere Rerank重排序服务
type Reranker struct {
	apiKey  string                       // Cohere Key
	model   string                       // 模型
	baseURL string                       // 地址
	topN    int                          // 保留条数
	client  *http.Client                 // HTTP 客户端
}

// NewReranker 创建Cohere Rerank服务
func NewReranker(apiKey, model string, topN int) *Reranker {
	return &Reranker{
		apiKey:  apiKey,
		model:   model,
		baseURL: "https://api.cohere.ai/v1",
		topN:    topN,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// Rerank 对候选文档进行重排序
func (r *Reranker) Rerank(ctx context.Context, query string, docs []Document) ([]Document, error) {
	if len(docs) == 0 { return nil, nil }

	if r.apiKey == "" {                  // 没配 Key
		if len(docs) > r.topN {          // 直接截前 N 个
			return docs[:r.topN], nil
		}
		return docs, nil
	}

	docTexts := make([]string, len(docs)) // 提取文本
	for i, doc := range docs {
		docTexts[i] = doc.Content
	}

	const maxBatch = 100                 // 每批最多 100 条
	type scoredDoc struct {
		doc   Document
		score float64
	}
	var allScored []scoredDoc            // 所有打分结果

	for i := 0; i < len(docTexts); i += maxBatch { // 分批
		end := i + maxBatch
		if end > len(docTexts) { end = len(docTexts) }
		batch := docTexts[i:end]

		reqBody := map[string]interface{}{ // Cohere 请求
			"query":            query,
			"documents":        batch,
			"model":            r.model,
			"top_n":            len(batch),
			"return_documents": false,
		}

		jsonData, err := json.Marshal(reqBody)
		if err != nil { return nil, fmt.Errorf("序列化Rerank请求失败: %w", err) }

		req, err := http.NewRequestWithContext(ctx, "POST", r.baseURL+"/rerank", bytes.NewReader(jsonData))
		if err != nil { return nil, err }
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+r.apiKey)

		resp, err := r.client.Do(req)
		if err != nil { return nil, fmt.Errorf("Cohere Rerank请求失败: %w", err) }

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil { return nil, fmt.Errorf("读取Rerank响应失败: %w", err) }

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("Cohere Rerank错误(%d): %s", resp.StatusCode, string(respBody))
		}

		var result struct {              // 解析
			Results []struct {
				Index          int     `json:"index"`
				RelevanceScore float64 `json:"relevance_score"`
			} `json:"results"`
		}
		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, fmt.Errorf("解析Rerank响应失败: %w", err)
		}

		for _, r := range result.Results { // 收集分数
			if r.Index+i < len(docs) {
				allScored = append(allScored, scoredDoc{doc: docs[r.Index+i], score: r.RelevanceScore})
			}
		}
	}

	sort.Slice(allScored, func(i, j int) bool { // 按分数降序
		return allScored[i].score > allScored[j].score
	})

	topN := r.topN                       // 取前 N
	if topN > len(allScored) { topN = len(allScored) }

	result := make([]Document, topN)
	for i := 0; i < topN; i++ {
		result[i] = allScored[i].doc
		result[i].Score = allScored[i].score
	}
	return result, nil
}
```

### 20.7 `app/aigc/rag/pipeline.go` —— 串起 RAG 全流程

```go
package rag                               // 包名

import (                                  // 导入
	"context"                            // 上下文
	"crypto/md5"                         // MD5
	"fmt"                                // 格式化
	"strings"                            // 字符串

	"github.com/cloudwego/eino/components/model" // 模型接口
	"github.com/cloudwego/eino/schema"           // 消息
	"github.com/zeromicro/go-zero/core/logx"     // 日志
)

// Pipeline RAG检索增强生成管线
type Pipeline struct {
	embedder   *Embedder                 // 向量化
	store      *QdrantStore              // 向量库
	cache      *Cache                    // 缓存
	reranker   *Reranker                 // 精排
	searchTopK int                       // 召回数
	rerankTopN int                       // 精排保留数
}

// NewPipeline 创建RAG管线
func NewPipeline(embedder *Embedder, store *QdrantStore, cache *Cache, reranker *Reranker, topK, topN int) *Pipeline {
	if topK <= 0 { topK = 10 }
	if topN <= 0 { topN = 3 }
	return &Pipeline{embedder: embedder, store: store, cache: cache, reranker: reranker, searchTopK: topK, rerankTopN: topN}
}

// QueryResult RAG查询结果
type QueryResult struct {
	Documents []Document `json:"documents"`  // 文档块
	FromCache bool       `json:"from_cache"` // 是否来自缓存
}

// Query 执行RAG检索
func (p *Pipeline) Query(ctx context.Context, query string) (*QueryResult, error) {
	// 1. 检查缓存
	if p.cache != nil {
		if docs, found, err := p.cache.Get(ctx, query); err == nil && found { // 命中
			logx.Infof("[RAG] 缓存命中: %q", query[:min(50, len(query))])
			return &QueryResult{Documents: docs, FromCache: true}, nil
		}
	}

	// 2. Query向量化
	queryVec, err := p.embedder.EmbedQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询向量化失败: %w", err)
	}

	// 3. 向量检索
	candidates, err := p.store.Search(ctx, queryVec, p.searchTopK, nil)
	if err != nil {
		return nil, fmt.Errorf("向量检索失败: %w", err)
	}

	if len(candidates) == 0 {            // 没结果
		return &QueryResult{Documents: nil, FromCache: false}, nil
	}

	// 4. 精排
	reranked, err := p.reranker.Rerank(ctx, query, candidates)
	if err != nil {
		logx.Errorf("[RAG] Rerank失败，使用原始排序: %v", err) // 降级
		if len(candidates) > p.rerankTopN {
			reranked = candidates[:p.rerankTopN]
		} else {
			reranked = candidates
		}
	}

	// 5. 缓存结果
	if p.cache != nil {
		if err := p.cache.Set(ctx, query, reranked); err != nil {
			logx.Errorf("[RAG] 缓存写入失败: %v", err)
		}
	}

	return &QueryResult{Documents: reranked, FromCache: false}, nil
}

// BuildRAGPrompt 基于检索结果构建RAG增强的系统提示
func BuildRAGPrompt(baseSystemPrompt string, docs []Document, userQuery string) string {
	if len(docs) == 0 { return baseSystemPrompt }

	var contextParts []string
	for i, doc := range docs {
		part := fmt.Sprintf("【参考知识%d】来源: %s", i+1, doc.Source)
		if doc.Question != "" {
			part += fmt.Sprintf("\n问题: %s", doc.Question)
		}
		part += fmt.Sprintf("\n内容:\n%s", doc.Content)
		contextParts = append(contextParts, part)
	}

	ragInstruction := `
【RAG知识库检索结果】
以下是从知识库中检索到的相关内容，请优先基于这些内容回答用户问题。
回答规则：
1. 优先使用知识库中的准确信息回答
2. 如果知识库内容不足以完整回答，可以补充你的知识，但要明确区分
3. 引用知识库内容时保持准确，不要篡改原始信息
4. 回答要简洁有条理，适当使用列表格式
`

	return baseSystemPrompt + ragInstruction + "\n" + strings.Join(contextParts, "\n\n") + "\n\n【用户问题】\n" + userQuery
}

// GenerateWithContext 使用检索上下文生成回答（非流式）
func (p *Pipeline) GenerateWithContext(ctx context.Context, chatModel model.ToolCallingChatModel, docs []Document, userQuery string, history []*schema.Message) (string, error) {
	systemPrompt := BuildRAGPrompt(ragSystemPrompt, docs, userQuery) // 拼系统提示

	messages := make([]*schema.Message, 0, len(history)+2)
	messages = append(messages, schema.SystemMessage(systemPrompt)) // 系统提示
	messages = append(messages, history...)                         // 历史
	messages = append(messages, schema.UserMessage(userQuery))      // 用户问题

	resp, err := chatModel.Generate(ctx, messages) // 调模型
	if err != nil {
		return "", fmt.Errorf("LLM生成失败: %w", err)
	}
	return resp.Content, nil
}

const ragSystemPrompt = `你是天机学堂的AI助手"小天"，一个友好、专业的智能助教。...` // RAG 场景系统提示

// md5Hash 生成MD5哈希（用于缓存key）
func md5Hash(text string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(text)))
}
```

### 20.8 `app/aigc/rag/import.go` —— 把知识库导入 Qdrant（脚本用）

> 这是“一次性入库”逻辑，不在用户请求链上。流程：
> `扫描 .md → ChunkMarkdown 切块 → EmbedTexts 向量化 → AddPoints 写入 Qdrant`。
> 实际执行入口在 `scripts/import_rag/main.go`。

```go
// 核心结构（完整代码见 app/aigc/rag/import.go）
type Importer struct {
	chunker  *Chunker                    // 切块器
	embedder *Embedder                   // 向量化
	store    *QdrantStore                // 向量库
}

func (imp *Importer) ImportDir(ctx context.Context, dir string) (*ImportResult, error) {
	// 1. 集合不存在就创建
	// 2. filepath.Walk 扫描所有 .md
	// 每一个文件：
	// 3. imp.chunker.ChunkMarkdown(file) 切块
	// 4. imp.embedder.EmbedTexts(ctx, texts) 向量化
	// 5. 组装 qdrantPoint{ID, Vector, Payload{content,source,question,section}}
	// 6. imp.store.AddPoints(ctx, points) 写入
	// 7. 统计 FilesProcessed / TotalChunks / TotalEmbedded / Errors
}
```

---

## 21. 第 19 步：`app/aigc/api/internal/handler/chatHandler.go` —— 大白话：AI 服务的“总调度经理”

> 这个文件有 1008 行，不要一口气读完。你按下面 6 块读：
> 1. `Chat`：非流式入口。
> 2. `ChatStream`：流式入口（核心，必须读）。
> 3. `SessionList / ChatHistory / DeleteSession / CreateOrder`：会话和订单 CRUD。
> 4. `handleCommand`：处理“安装 Skill / 添加 MCP”这类管理命令。
> 5. `buildSystemPrompt / streamLLMResponse / dispatchToAgent`：拼提示词、流式生成、路由。
> 6. `saveChatRecord / updateSession`：写 MongoDB。

### 21.1 `Chat` —— 非流式对话

```go
// Chat AI对话（非流式）
func (h *ChatHandler) Chat(w http.ResponseWriter, r *http.Request) {
	var req ChatReq                      // 请求体 {question, conversationId}
	if err := httpx.Parse(r, &req); err != nil { // 解析
		response.Fail(w, r, "参数错误: "+err.Error())
		return
	}

	if req.Question == "" {              // 问题为空
		response.Fail(w, r, "问题不能为空")
		return
	}

	conversationId := req.ConversationId // 会话 ID
	if conversationId == "" {            // 没传
		conversationId = uuid.New().String() // 新建 UUID
	}

	ctx := context.Background()          // 上下文

	// 多智能体路由：根据意图分发到对应子智能体（子智能体内部自动管理Redis记忆）
	answer, err := h.dispatchToAgent(ctx, conversationId, req.Question)
	if err != nil {
		response.Fail(w, r, "AI对话失败: "+err.Error())
		return
	}

	// 持久化到MongoDB + 更新会话
	h.saveChatRecord(ctx, conversationId, req.Question, answer) // 存聊天记录
	h.updateSession(ctx, conversationId, req.Question)          // 更新会话标题/时间

	result := map[string]interface{}{    // 返回
		"answer":         answer,
		"conversationId": conversationId,
	}
	response.OkWithData(w, r, result)
}
```

### 21.2 `ChatStream` —— 流式对话（SSE，核心中的核心）

```go
func (h *ChatHandler) ChatStream(w http.ResponseWriter, r *http.Request) {
	var req ChatReq                      // 请求体
	if err := httpx.Parse(r, &req); err != nil {
		response.Fail(w, r, "参数错误: "+err.Error())
		return
	}

	// 设置 SSE 响应头
	w.Header().Set("Content-Type", "text/event-stream") // 告诉浏览器这是事件流
	w.Header().Set("Cache-Control", "no-cache")         // 不缓存
	w.Header().Set("Connection", "keep-alive")          // 长连接

	conversationId := req.ConversationId // 会话 ID
	if conversationId == "" {            // 没传就新建
		conversationId = uuid.New().String()
	}

	flush := func() {                    // 刷新缓冲区
		defer func() { _ = recover() }() // 防止 flush 已关闭的 writer 崩溃
		if f, ok := w.(http.Flusher); ok { // 支持 Flush
			f.Flush()                    // 立即把数据推给浏览器
		}
	}

	sendEvent := func(eventType string, data interface{}) { // 发一个 SSE 事件
		payload, _ := json.Marshal(map[string]interface{}{"type": eventType, "data": data}) // 包成 JSON
		fmt.Fprintf(w, "data: %s\n\n", string(payload)) // SSE 格式：data: xxx + 空行
		flush()                          // 立刻刷新
	}

	sendEvent("session", map[string]string{"conversationId": conversationId}) // 先告诉前端会话 ID
	ctx := context.Background()          // 上下文

	// ===== 第1步：主Agent路由（意图识别） =====
	agentType := agent.QuickRoute(req.Question) // 关键词快速路由
	logx.Infof("主Agent路由: %q -> %s", req.Question, agentType)

	sendEvent("thinking", map[string]string{"step": "route", "content": "主Agent: 正在分析意图..."}) // 前端显示思考

	var routeLabel string
	switch agentType {                   // 根据意图选提示
	case agent.AgentTypeCourse:
		routeLabel = "主Agent: 意图=课程相关 → 分配给 CourseAgent（课程服务模块）"
	case agent.AgentTypeTrade:
		routeLabel = "主Agent: 意图=交易相关 → 分配给 TradeAgent（交易服务模块）"
	case agent.AgentTypeUser:
		routeLabel = "主Agent: 意图=用户相关 → 分配给 UserAgent（用户服务模块）"
	default:
		routeLabel = "主Agent: 意图=通用对话 → 分配给 ChatAgent"
	}
	sendEvent("thinking", map[string]string{"step": "dispatch", "content": routeLabel})

	// ===== 第1.5步：检测是否是管理命令（安装skill/连接MCP） =====
	if cmdResult := h.handleCommand(ctx, req.Question, sendEvent); cmdResult != "" {
		// 命令处理完毕，直接生成回答
		sendEvent("thinking", map[string]string{"step": "generate", "content": "子Agent: 正在生成回答..."})
		systemPrompt := h.buildSystemPrompt(agentType, cmdResult) // 拼系统提示
		streamCh, err := h.streamLLMResponse(ctx, conversationId, systemPrompt, req.Question) // 流式生成
		if err != nil {
			sendEvent("error", map[string]string{"message": err.Error()})
			fmt.Fprintf(w, "data: [DONE]\n\n") // 结束标记
			flush()
			return
		}
		var fullAnswer string
		for chunk := range streamCh {    // 读通道
			if r.Context().Err() != nil { break } // 客户端断开
			fullAnswer += chunk          // 累积
			sendEvent("content", chunk)  // 发内容
		}
		if fullAnswer != "" {            // 有回答
			h.saveChatRecord(ctx, conversationId, req.Question, fullAnswer)
			h.updateSession(ctx, conversationId, req.Question)
		}
		fmt.Fprintf(w, "data: [DONE]\n\n")
		flush()
		return
	}

	// ===== 第2步：RAG知识库检索（如果意图匹配知识库问题） =====
	var ragContext string
	if h.svcCtx.RAGPipeline != nil && agent.IsRAGQuery(req.Question) { // 启用且命中关键词
		sendEvent("thinking", map[string]string{"step": "rag", "content": "ChatAgent: 检测到知识库问题，正在检索RAG知识库..."})
		logx.Infof("[RAG] 触发知识库检索: %q", req.Question)

		ragResult, err := h.svcCtx.RAGPipeline.Query(ctx, req.Question) // 检索
		if err != nil {
			logx.Errorf("[RAG] 检索失败: %v", err)
			sendEvent("thinking", map[string]string{"step": "rag_error", "content": fmt.Sprintf("RAG检索失败: %v，回退到普通对话", err)})
		} else if ragResult != nil && len(ragResult.Documents) > 0 { // 有结果
			cacheHint := ""
			if ragResult.FromCache { cacheHint = "（缓存命中）" }
			sendEvent("thinking", map[string]string{
				"step":    "rag_result",
				"content": fmt.Sprintf("ChatAgent: 从知识库检索到 %d 个相关知识块%s，正在进行重排序...", len(ragResult.Documents), cacheHint),
			})

			// 构建RAG上下文
			for i, doc := range ragResult.Documents {
				ragContext += fmt.Sprintf("\n【参考知识%d】来源: %s\n", i+1, doc.Source)
				if doc.Question != "" {
					ragContext += fmt.Sprintf("问题: %s\n", doc.Question)
				}
				ragContext += fmt.Sprintf("内容: %s\n", doc.Content)
			}

			sendEvent("tool_result", map[string]interface{}{ // 前端展示 RAG 结果
				"tool":   "rag_search",
				"label":  "RAG知识库检索",
				"render": "json",
				"count":  len(ragResult.Documents),
				"result": ragResult.Documents,
			})
		}
	}

	// ===== 第3步：子Agent ReAct循环（LLM自主决策→按需加载→生成计划→逐步执行） =====
	var toolContext string

	executor := skill.NewReActExecutor(h.svcCtx.ChatModel) // 创建 ReAct 执行器
	reactResult := executor.Execute(ctx, req.Question, sendEvent) // 思考+执行计划

	if ragContext != "" {                 // 有 RAG 结果
		toolContext += "\n\n【RAG知识库检索结果】\n以下是从知识库中检索到的相关内容，请优先基于这些内容回答用户问题。\n回答规则：\n1. 优先使用知识库中的准确信息回答\n2. 如果知识库内容不足以完整回答，可以补充你的知识，但要明确区分\n3. 引用知识库内容时保持准确，不要篡改原始信息\n" + ragContext
	}

	if reactResult.Context != "" {        // 有工具结果
		toolContext += reactResult.Context
	}

	// ===== 第4步：LLM汇总生成回答（流式） =====
	sendEvent("thinking", map[string]string{"step": "generate", "content": "子Agent: 正在基于接口结果生成回答..."})

	systemPrompt := h.buildSystemPrompt(agentType, toolContext) // 拼最终系统提示
	streamCh, err := h.streamLLMResponse(ctx, conversationId, systemPrompt, req.Question) // 流式生成
	if err != nil {
		sendEvent("error", map[string]string{"message": err.Error()})
		fmt.Fprintf(w, "data: [DONE]\n\n")
		flush()
		return
	}

	var fullAnswer string
	for chunk := range streamCh {         // 逐块返回
		if r.Context().Err() != nil { break }
		fullAnswer += chunk
		sendEvent("content", chunk)
	}

	// ===== 第5步：持久化 =====
	if fullAnswer != "" {
		h.saveChatRecord(ctx, conversationId, req.Question, fullAnswer)
		h.updateSession(ctx, conversationId, req.Question)
	}

	fmt.Fprintf(w, "data: [DONE]\n\n")   // 结束
	flush()
}
```

### 21.3 会话/订单接口（略读，都是 MongoDB/GORM 操作）

```go
// SessionList 获取会话列表
func (h *ChatHandler) SessionList(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	collection := h.svcCtx.MongoDB.Collection("sessions") // sessions 集合

	opts := options.Find().SetSort(bson.M{"updateTime": -1}).SetLimit(50) // 按更新时间倒序，最多 50
	cursor, err := collection.Find(ctx, bson.M{}, opts)
	if err != nil { response.OkWithData(w, r, []interface{}{}); return } // 出错返回空
	defer cursor.Close(ctx)

	var sessions []model.Session
	if err := cursor.All(ctx, &sessions); err != nil { response.OkWithData(w, r, []interface{}{}); return }
	if sessions == nil { sessions = []model.Session{} } // 避免返回 null

	sort.Slice(sessions, func(i, j int) bool { return sessions[i].UpdateTime > sessions[j].UpdateTime })
	response.OkWithData(w, r, sessions)
}

// ChatHistory 获取会话聊天历史
func (h *ChatHandler) ChatHistory(w http.ResponseWriter, r *http.Request) {
	conversationId := pathvar.Vars(r)["id"] // 路径参数
	if conversationId == "" { response.Fail(w, r, "会话ID不能为空"); return }

	ctx := context.Background()
	collection := h.svcCtx.MongoDB.Collection("chat_record") // chat_record 集合

	var record ChatRecord
	err := collection.FindOne(ctx, bson.M{"conversationId": conversationId}).Decode(&record)
	if err != nil { response.OkWithData(w, r, []interface{}{}); return } // 没记录返回空

	type MsgItem struct { Role string `json:"role"`; Content string `json:"content"` }
	var result []MsgItem
	for i, msg := range record.Messages {   // messages 是 [问题, 回答, 问题, 回答...]
		role := "user"
		if i%2 == 1 { role = "assistant" }  // 奇数下标是 AI
		result = append(result, MsgItem{Role: role, Content: msg})
	}
	if result == nil { result = []MsgItem{} }
	response.OkWithData(w, r, result)
}

// DeleteSession 删除会话：Mongo sessions + Mongo chat_record + Redis 记忆
func (h *ChatHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	id := pathvar.Vars(r)["id"]
	if id == "" { response.Fail(w, r, "会话ID不能为空"); return }

	ctx := context.Background()
	h.svcCtx.MongoDB.Collection("sessions").DeleteOne(ctx, bson.M{"conversationId": id})     // 删会话
	h.svcCtx.MongoDB.Collection("chat_record").DeleteOne(ctx, bson.M{"conversationId": id}) // 删记录
	h.svcCtx.RedisMem.ClearMemory(ctx, id)                                                  // 删 Redis 记忆
	response.Ok(w, r)
}

// CreateOrder 创建订单（示例代码，user_id 写死 1）
func (h *ChatHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req struct { CourseId int64 `json:"courseId"` }
	if err := httpx.Parse(r, &req); err != nil || req.CourseId == 0 { response.Fail(w, r, "参数错误"); return }

	// 查课程
	type Course struct { ID int64 `gorm:"column:id"`; Name string `gorm:"column:name"`; CoverUrl string `gorm:"column:cover_url"`; Price int `gorm:"column:price"`; Free int `gorm:"column:free"` }
	var course Course
	if err := h.svcCtx.DB.Table("course").Where("id = ? AND deleted = 0", req.CourseId).First(&course).Error; err != nil {
		response.Fail(w, r, "课程不存在"); return
	}

	// 生成订单并写 tj_trade.order / order_detail（示例，未接支付）
	orderId := time.Now().UnixNano() / 1e6
	now := time.Now()
	h.svcCtx.DB.Exec("INSERT INTO tj_trade.`order` ...", orderId, course.Price, course.Price, now, now)
	h.svcCtx.DB.Exec("INSERT INTO tj_trade.order_detail ...", orderId+1, orderId, course.ID, course.Price, course.Name, course.CoverUrl, now, now)

	response.OkWithData(w, r, map[string]interface{}{"orderId": orderId, "courseName": course.Name, "price": course.Price, "status": "待支付"})
}
```

### 21.4 `handleCommand` —— 管理命令解析（略读）

> 用户说“查看 skill 列表”“安装 https://xxx/SKILL.md”“添加 mcp …”时，不走 RAG/Agent，直接在这里处理，然后把结果交给 LLM 生成一句自然语言。
> 里面大量 `strings.Contains` 判断关键词，以及 URL/JSON 解析。你第一遍只要知道它存在即可。

```go
// handleCommand 检测并处理管理命令（安装skill/连接MCP/查看列表）
// 返回 "" 表示不是命令，返回非空表示命令结果（给LLM生成回答）
func (h *ChatHandler) handleCommand(ctx context.Context, question string, sendEvent sendEventFn) string {
	q := strings.ToLower(question)       // 小写

	// ===== 查看Skill列表 =====
	if (strings.Contains(q, "查看") || strings.Contains(q, "列出") || strings.Contains(q, "显示") || strings.Contains(q, "list") || strings.Contains(q, "多少") || strings.Contains(q, "有哪些") || strings.Contains(q, "有那些") || strings.Contains(q, "有什么") || strings.Contains(q, "哪些")) &&
		(strings.Contains(q, "skill") || strings.Contains(q, "技能")) { // 同时命中“查看类”和“skill类”
		skills := skill.GetManager().List() // 列出技能
		sendEvent("thinking", map[string]string{"step": "command", "content": "子Agent: 查询已安装的Skill列表..."})
		// ……把技能列表转成文本返回……
	}

	// ===== 安装Skill =====
	// 如果问题里有 http(s):// 和 .md，就调用 skill.GetManager().InstallFromURL

	// ===== 查看/添加MCP =====
	// 如果问题里有 “mcp” + URL/名称，就解析成 MCPServerConfig，调用 AddServer

	return ""                            // 不是命令
}
```

### 21.5 拼提示词、流式生成、路由、持久化（必读）

```go
func (h *ChatHandler) buildSystemPrompt(agentType agent.AgentType, toolContext string) string {
	var base string
	switch agentType {                   // 不同意图用不同人设
	case agent.AgentTypeCourse:
		base = `你是天机学堂的CourseAgent（课程模块子Agent），负责调用课程服务接口。
根据工具查询到的真实课程数据，给用户推荐合适的课程。说明推荐理由，语气友好专业。不要编造数据。`
	case agent.AgentTypeTrade:
		base = `你是天机学堂的TradeAgent（交易模块子Agent），负责调用交易服务接口。
根据工具查询到的订单和课程数据，解答用户购买、支付、订单相关问题。耐心引导用户完成购买。`
	case agent.AgentTypeUser:
		base = `你是天机学堂的UserAgent（用户模块子Agent），负责调用用户服务接口。
根据工具查询到的用户数据，告知用户个人信息、学习进度、已购课程等。`
	default:
		base = `你是天机学堂的AI助手"小天"，一个友好、专业的智能助教。
帮助学员解答课程、技术、学习相关问题。如果有工具查询结果，请基于真实数据回答。`
	}

	// 加入本系统的Skill/Tool/MCP概念说明（让LLM知道这些是什么）
	base += `

【本系统能力架构】
你拥有三层能力：
1. Skill（技能）: .md指令文件，教你如何处理特定任务的步骤文档。用户可通过"安装 <url>"安装新Skill。
2. Tool（内部工具）: 调用天机学堂后端接口查询数据（课程搜索、订单查询、用户信息等）。
3. MCP（外部工具服务器）: 连接外部服务（天气、PDF读取等），用户可通过"添加 mcp <url>"连接。

当用户问"你有什么skill/工具/mcp"时，请基于下方实际列表回答，不要编造。
`

	base += "\n当前已安装Skill: " + h.getSkillListDesc()        // 实际 Skill 列表
	base += "\n当前可用Tool: " + h.getAvailableToolsDesc()      // 实际工具列表
	base += "\n当前MCP服务器: " + h.getMCPListDesc()            // 实际 MCP 列表

	if toolContext != "" {               // 有工具/RAG 结果
		return base + "\n\n以下是工具执行结果和技能指导：\n" + toolContext
	}
	return base
}

// streamLLMResponse 调用LLM流式生成回答（基于工具结果上下文）
func (h *ChatHandler) streamLLMResponse(ctx context.Context, conversationId, systemPrompt, question string) (<-chan string, error) {
	history, _ := h.svcCtx.RedisMem.GetMessages(ctx, conversationId) // 取历史

	messages := make([]*schema.Message, 0, len(history)+2)
	messages = append(messages, schema.SystemMessage(systemPrompt)) // 系统提示
	messages = append(messages, history...)                         // 历史
	messages = append(messages, schema.UserMessage(question))      // 用户问题

	stream, err := h.svcCtx.ChatModel.Stream(ctx, messages) // 流式调用模型
	if err != nil {
		return nil, fmt.Errorf("LLM流式调用失败: %w", err)
	}

	ch := make(chan string, 32)          // 输出通道
	go func() {
		defer close(ch)
		var fullAnswer string
		for {
			chunk, err := stream.Recv()  // 读一块
			if err != nil { break }
			if chunk.Content != "" {
				fullAnswer += chunk.Content
				ch <- chunk.Content      // 发给 handler
			}
		}
		// 保存记忆
		if fullAnswer != "" {
			h.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.UserMessage(question))
			h.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.AssistantMessage(fullAnswer, nil))
		}
	}()

	return ch, nil
}

// dispatchToAgent 路由到对应子智能体（非流式）
func (h *ChatHandler) dispatchToAgent(ctx context.Context, conversationId, question string) (string, error) {
	agentType := agent.QuickRoute(question) // 路由
	logx.Infof("多智能体路由: %q -> %s", question, agentType)

	// 如果是RAG知识库问题，优先使用RAG检索增强回答
	if h.svcCtx.RAGPipeline != nil && agent.IsRAGQuery(question) {
		ragResult, err := h.svcCtx.RAGPipeline.Query(ctx, question)
		if err == nil && ragResult != nil && len(ragResult.Documents) > 0 {
			history, _ := h.svcCtx.RedisMem.GetMessages(ctx, conversationId)
			answer, err := h.svcCtx.RAGPipeline.GenerateWithContext(ctx, h.svcCtx.ChatModel, ragResult.Documents, question, history)
			if err == nil && answer != "" {
				h.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.UserMessage(question))
				h.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.AssistantMessage(answer, nil))
				return answer, nil
			}
		}
	}

	switch agentType {                   // 按意图选 Agent
	case agent.AgentTypeRecommend:
		return h.svcCtx.RecommendAgent.Recommend(ctx, conversationId, question)
	case agent.AgentTypeBuy:
		return h.svcCtx.BuyAgent.BuyChat(ctx, conversationId, question)
	default:
		return h.svcCtx.ChatAgent.Chat(ctx, conversationId, question)
	}
}

// saveChatRecord 把“问题 + 回答”push 到 MongoDB 的 messages 数组
func (h *ChatHandler) saveChatRecord(ctx context.Context, conversationId, question, answer string) {
	collection := h.svcCtx.MongoDB.Collection("chat_record")

	filter := bson.M{"conversationId": conversationId}
	update := bson.M{
		"$push": bson.M{
			"messages": bson.M{
				"$each": []string{question, answer}, // 一次 push 两条
			},
		},
	}
	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil || result.MatchedCount == 0 { // 没有旧记录
		record := ChatRecord{
			ID:             primitive.NewObjectID(),
			ConversationId: conversationId,
			Messages:       []string{question, answer},
		}
		collection.InsertOne(ctx, record) // 插入新文档
	}
}

// updateSession 更新会话标题和更新时间；不存在则创建（upsert）
func (h *ChatHandler) updateSession(ctx context.Context, conversationId, question string) {
	collection := h.svcCtx.MongoDB.Collection("sessions")
	now := time.Now().UnixMilli()

	title := question
	if len([]rune(title)) > 20 {         // 标题最多 20 个字
		title = string([]rune(title)[:20]) + "..."
	}

	filter := bson.M{"conversationId": conversationId}
	update := bson.M{
		"$set": bson.M{"updateTime": now}, // 更新最后时间
		"$setOnInsert": bson.M{            // 只有插入时才设置
			"conversationId": conversationId,
			"title":          title,
			"createTime":     now,
		},
	}

	opts := options.Update().SetUpsert(true) // 不存在就插入
	_, _ = collection.UpdateOne(ctx, filter, update, opts)
}
```

---

## 22. 第 20 步：`app/aigc/rpc/` —— 大白话：AI 服务的 gRPC 版本（可选）

> 项目主要用 HTTP/SSE，RPC 是备用。你只需要知道：
> - `.proto` 定义接口和消息。
> - `rpc` 用 `zrpc.MustNewServer` 启动 gRPC。
> - `logic` 里的实现和 HTTP handler 类似，只是入参/出参变成 protobuf 结构。

```proto
// proto/aigc.proto
syntax = "proto3";                       // proto3 语法
package aigc;                            // 包名
option go_package = "tjxt/rpc/aigc";     // Go 包路径

service AigcService {                    // 服务
  rpc ChatText(ChatReq) returns (ChatResp);   // 非流式
  rpc ChatStream(ChatReq) returns (stream ChatResp); // 流式（服务端流）
}

message ChatReq {                        // 请求
  string question = 1;                   // 问题
  int64 user_id = 2;                     // 用户 ID
  string conversation_id = 3;            // 会话 ID
}

message ChatResp {                       // 响应
  string answer = 1;                     // 回答
  string conversation_id = 2;            // 会话 ID
}
```

```go
// app/aigc/rpc/aigc.go（启动）
func main() {
	flag.Parse()
	var c config.Config
	conf.MustLoad(*configFile, &c)        // 读配置

	ctx := svc.NewServiceContext(c)       // 装配
	server := logic.NewAigcServiceServer(ctx) // 业务实现

	svr := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterAigcServiceServer(grpcServer, server) // 注册服务
	})
	defer svr.Stop()

	nacos.RegisterAndDeregister(nc, nacos.RegisterParams{ // 注册到 Nacos
		ServiceName: c.Name, Port: 9094, Group: c.Nacos.Group,
		Metadata: map[string]string{"type": "rpc"},
	})

	svr.Start()                           // 启动
}
```

```go
// app/aigc/rpc/internal/logic/aigcService.go（核心逻辑）
func (l *AigcServiceServer) ChatText(ctx context.Context, in *pb.ChatReq) (*pb.ChatResp, error) {
	conversationId := in.ConversationId
	if conversationId == "" { conversationId = uuid.New().String() }

	history, _ := l.svcCtx.RedisMem.GetMessages(ctx, conversationId) // 历史
	messages := append(history, schema.UserMessage(in.Question))      // 拼消息

	resp, err := l.svcCtx.ChatModel.Generate(ctx, messages) // 调模型
	if err != nil { return nil, status.Error(codes.Internal, "AI对话失败: "+err.Error()) }

	l.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.UserMessage(in.Question))  // 存记忆
	l.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.AssistantMessage(resp.Content, nil))
	l.saveToMongo(ctx, conversationId, in.Question, resp.Content) // 存 Mongo

	return &pb.ChatResp{Answer: resp.Content, ConversationId: conversationId}, nil
}
```

---

## 23. 第 21 步：前端 `tjxt-web/` —— 大白话：用户看到的界面

> 前端阅读顺序：启动入口 → 路由 → 请求封装 → SSE → API 函数 → 状态仓库 → 页面 → 消息组件。

### 23.1 `src/main.ts` —— 前端启动入口

```ts
import { createApp } from 'vue'          // 创建 Vue 应用
import { createPinia } from 'pinia'      // 状态管理
import ElementPlus from 'element-plus'   // UI 组件库
import 'element-plus/dist/index.css'     // UI 样式
import * as ElementPlusIconsVue from '@element-plus/icons-vue' // 图标
import router from './router'            // 路由
import App from './App.vue'              // 根组件
import './styles/global.css'             // 全局样式

const app = createApp(App)               // 创建应用实例

// 注册所有Element Plus图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)          // 全局注册，模板里可直接 <Plus />
}

app.use(createPinia())                   // 启用 Pinia
app.use(router)                          // 启用路由
app.use(ElementPlus)                     // 启用 Element Plus

app.mount('#app')                        // 挂载到 index.html 的 #app
```

### 23.2 `src/router/index.ts` —— 路由表

```ts
import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router' // 路由工具

const routes: RouteRecordRaw[] = [       // 路由数组
  {
    path: '/login',                      // 登录页
    name: 'Login',
    component: () => import('@/views/login/index.vue'), // 懒加载
    meta: { title: '登录' },             // 页面标题
  },
  {
    path: '/',                           // 根路径
    name: 'Layout',
    component: () => import('@/views/Layout.vue'), // 布局（侧边栏/顶栏）
    children: [
      {
        path: '',                        // 默认子路由
        name: 'Chat',
        component: () => import('@/views/chat/index.vue'), // 聊天页
        meta: { title: 'AI助理' },
      },
    ],
  },
]

const router = createRouter({            // 创建路由
  history: createWebHistory(),           // HTML5 history 模式
  routes,
})

// 路由守卫
router.beforeEach((to, _from, next) => {
  document.title = `${to.meta.title || '天机学堂'} - 天机学堂` // 改标题
  next()                                 // 放行
})

export default router                    // 导出
```

### 23.3 `src/utils/request.ts` —— Axios 封装

```ts
import axios, { type AxiosInstance, type AxiosRequestConfig, type AxiosResponse } from 'axios' // HTTP
import { ElMessage } from 'element-plus' // 消息提示

// 后端统一响应结构 R<T>
interface R<T = any> {
  code: number                           // 业务码
  msg: string                            // 消息
  data: T                                // 数据
  requestId: string                      // 追踪 ID
}

// 分页响应结构 PageDTO<T>
interface PageDTO<T = any> {
  total: number                          // 总数
  pages: number                          // 总页数
  list: T[]                              // 列表
}

// 创建axios实例
const service: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:10010', // 网关地址
  timeout: 30000,                        // 30 秒超时
  headers: { 'Content-Type': 'application/json' },
})

// 请求拦截器
service.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token') // 取 token
    if (token) {
      config.headers.Authorization = `Bearer ${token}` // 自动带上
    }
    config.headers.requestId = crypto.randomUUID?.() || Date.now().toString() // 追踪 ID
    return config
  },
  (error) => Promise.reject(error)
)

// 响应拦截器
service.interceptors.response.use(
  (response: AxiosResponse<R>) => {
    const res = response.data
    if (res.code === 200) {              // 业务成功
      return res.data as any             // 直接返回 data，业务层不用每次 .data
    } else {
      ElMessage.error(res.msg || '请求失败') // 业务失败提示
      return Promise.reject(new Error(res.msg || '请求失败'))
    }
  },
  (error) => {
    if (error.response) {                // HTTP 层错误
      const status = error.response.status
      switch (status) {
        case 401:                        // 未登录
          ElMessage.error('未登录或登录已过期')
          localStorage.removeItem('token')
          window.location.href = '/login'
          break
        case 403: ElMessage.error('没有权限访问'); break
        case 404: ElMessage.error('请求的资源不存在'); break
        case 500: ElMessage.error('服务器内部错误'); break
        default: ElMessage.error(error.message || '请求失败')
      }
    } else {
      ElMessage.error('网络连接失败')
    }
    return Promise.reject(error)
  }
)

// 导出请求方法
export default {
  get<T = any>(url: string, params?: any, config?: AxiosRequestConfig): Promise<T> {
    return service.get(url, { params, ...config }) // GET
  },
  post<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> {
    return service.post(url, data, config) // POST
  },
  put<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> {
    return service.put(url, data, config) // PUT
  },
  delete<T = any>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return service.delete(url, config) // DELETE
  },
}

export type { R, PageDTO }               // 导出类型
```

### 23.4 `src/utils/sse.ts` —— SSE 流式请求封装（AI 打字机效果关键）

```ts
// SSE (Server-Sent Events) 流式请求封装
// 支持结构化事件：thinking / tool_call / tool_result / content / session / error

// 思考步骤
export interface ThinkingStep {
  step: string                           // 步骤标识
  content: string                        // 展示文本
}

// 工具调用事件
export interface ToolCallEvent {
  tool: string                           // 工具名
  label: string                          // 展示标签
  api?: string                           // 接口
  params?: Record<string, any>           // 参数
}

// 工具结果事件
export interface ToolResultEvent {
  tool: string                           // 工具名
  label: string                          // 标签
  render: string                         // 前端渲染类型
  count?: number                         // 数量
  result: any                            // 结构化结果
}

interface StreamCallbacks {              // 回调集合
  onSession?: (conversationId: string) => void // 会话 ID
  onThinking?: (step: ThinkingStep) => void    // 思考步骤
  onToolCall?: (event: ToolCallEvent) => void  // 工具调用
  onToolResult?: (event: ToolResultEvent) => void // 工具结果
  onContent?: (chunk: string) => void    // 内容块
  onError?: (message: string) => void    // 错误
  onDone?: () => void                    // 结束
}

// 便捷方法：发送AI对话流式请求
export function chatStream(question: string, conversationId: string | undefined, callbacks: StreamCallbacks): AbortController {
  const controller = new AbortController() // 用于停止生成
  const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:10010'

  const token = localStorage.getItem('token') // 取 token
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) { headers['Authorization'] = `Bearer ${token}` }

  fetch(`${baseUrl}/aigc/chat/stream`, { // 发 POST
    method: 'POST',
    headers,
    body: JSON.stringify({ question, conversationId }),
    signal: controller.signal,           // 绑定取消信号
  })
    .then(async (response) => {
      if (!response.ok) { throw new Error(`HTTP error! status: ${response.status}`) }

      const reader = response.body?.getReader() // 读流
      if (!reader) throw new Error('No reader available')

      const decoder = new TextDecoder()  // 字节转文字
      let buffer = ''                    // 缓冲未完成的一行

      while (true) {
        const { done, value } = await reader.read() // 读一块
        if (done) break

        buffer += decoder.decode(value, { stream: true }) // 追加
        const lines = buffer.split('\n')               // 按行切
        buffer = lines.pop() || ''                     // 最后一行可能不完整，留到下次

        for (const line of lines) {
          if (line.startsWith('data: ')) {             // SSE 数据行
            const dataStr = line.slice(6).trim()       // 去掉 "data: "

            if (dataStr === '[DONE]') {                // 结束
              callbacks.onDone?.()
              return
            }

            try {
              const parsed = JSON.parse(dataStr)       // 解析结构化事件
              handleEvent(parsed, callbacks)
            } catch {
              callbacks.onContent?.(dataStr)           // 非 JSON 当普通内容
            }
          }
        }
      }

      callbacks.onDone?.()
    })
    .catch((error) => {
      if (error.name === 'AbortError') return // 用户主动停止
      callbacks.onError?.(error.message || '网络错误')
    })

  return controller                       // 返回控制器，页面可 abort
}

// 解析结构化事件
function handleEvent(parsed: any, callbacks: StreamCallbacks) {
  if (!parsed.type) {                     // 兼容旧格式
    if (parsed.conversationId) callbacks.onSession?.(parsed.conversationId)
    else if (parsed.content) callbacks.onContent?.(parsed.content)
    else if (parsed.error) callbacks.onError?.(parsed.error)
    return
  }

  switch (parsed.type) {                  // 新格式
    case 'session': callbacks.onSession?.(parsed.data?.conversationId || ''); break
    case 'thinking': callbacks.onThinking?.(parsed.data as ThinkingStep); break
    case 'tool_call': callbacks.onToolCall?.(parsed.data as ToolCallEvent); break
    case 'tool_result': callbacks.onToolResult?.(parsed.data as ToolResultEvent); break
    case 'content': callbacks.onContent?.(typeof parsed.data === 'string' ? parsed.data : ''); break
    case 'error': callbacks.onError?.(parsed.data?.message || '未知错误'); break
  }
}
```

### 23.5 `src/api/aigc.ts` —— AI 接口函数

```ts
import request from '@/utils/request'    // Axios 封装

// 类型定义
export interface ChatRequest { question: string; conversationId?: string }
export interface ChatResponse { answer: string; conversationId: string }
export interface Session { id: string; conversationId: string; userId: number; title: string; createTime: number; updateTime: number }
export interface HotQuestion { id: number; question: string; category: string; sort: number }
export interface ChatHistoryMsg { role: 'user' | 'assistant'; content: string }
export interface CourseCard { id: number; name: string; coverUrl: string; price: number; free: number; score: number; sectionNum: number; mediaDuration: number }
export interface OrderResult { orderId: number; courseName: string; price: number; status: string }

// AI对话（非流式）
export function chatText(data: ChatRequest): Promise<ChatResponse> {
  return request.post('/aigc/chat/text', data) // 走网关 /aigc 前缀
}

// 获取会话列表
export function getSessionList(): Promise<Session[]> {
  return request.get('/aigc/session/list')
}

// 获取会话聊天历史
export function getChatHistory(conversationId: string): Promise<ChatHistoryMsg[]> {
  return request.get(`/aigc/session/${conversationId}/history`)
}

// 删除会话
export function deleteSession(id: string): Promise<void> {
  return request.delete(`/aigc/session/${id}`)
}

// 获取热门问题
export function getHotQuestions(): Promise<HotQuestion[]> {
  return request.get('/aigc/hot-questions')
}

// 创建订单（AI助手购买）
export function createOrder(courseId: number): Promise<OrderResult> {
  return request.post('/aigc/order/create', { courseId })
}
```

### 23.6 `src/stores/chat.ts` —— 聊天状态仓库（Pinia）

```ts
import { defineStore } from 'pinia'      // 定义 store
import { ref, computed } from 'vue'      // 响应式
import type { Session, ChatHistoryMsg } from '@/api/aigc' // 类型
import { getSessionList, deleteSession as deleteSessionApi, getChatHistory } from '@/api/aigc' // API
import type { ThinkingStep, ToolCallEvent, ToolResultEvent } from '@/utils/sse' // 事件类型

// 消息类型
export interface ChatMessage {
  id: string                             // 消息 ID
  role: 'user' | 'assistant'             // 角色
  content: string                        // 内容
  timestamp: number                      // 时间
  loading?: boolean                      // 是否加载中
  thinkingSteps?: ThinkingStep[]         // 思考过程
  toolCalls?: ToolCallEvent[]            // 工具调用
  toolResults?: ToolResultEvent[]        // 工具结果
}

export const useChatStore = defineStore('chat', () => {
  const currentConversationId = ref<string>('') // 当前会话
  const messages = ref<ChatMessage[]>([])       // 消息列表
  const sessions = ref<Session[]>([])           // 会话列表
  const isLoading = ref(false)                  // 是否生成中
  const abortController = ref<AbortController | null>(null) // 停止控制器

  const hasConversation = computed(() => messages.value.length > 0) // 是否有消息

  // 添加用户消息
  function addUserMessage(content: string) {
    messages.value.push({ id: Date.now().toString(), role: 'user', content, timestamp: Date.now() })
  }

  // 添加AI消息（占位）
  function addAssistantPlaceholder(): string {
    const id = (Date.now() + 1).toString()
    messages.value.push({
      id, role: 'assistant', content: '', timestamp: Date.now(),
      loading: true, thinkingSteps: [], toolCalls: [], toolResults: [],
    })
    return id                             // 返回 id，后续按 id 更新
  }

  // 添加思考步骤
  function addThinkingStep(id: string, step: ThinkingStep) {
    const msg = messages.value.find(m => m.id === id)
    if (msg && msg.thinkingSteps) msg.thinkingSteps.push(step)
  }

  // 添加工具调用事件
  function addToolCall(id: string, event: ToolCallEvent) {
    const msg = messages.value.find(m => m.id === id)
    if (msg && msg.toolCalls) msg.toolCalls.push(event)
  }

  // 添加工具结果事件
  function addToolResult(id: string, event: ToolResultEvent) {
    const msg = messages.value.find(m => m.id === id)
    if (msg && msg.toolResults) msg.toolResults.push(event)
  }

  // 更新AI消息内容（流式追加）
  function appendAssistantContent(id: string, chunk: string) {
    const msg = messages.value.find(m => m.id === id)
    if (msg) { msg.content += chunk; msg.loading = false }
  }

  // 完成AI消息
  function finishAssistantMessage(id: string) {
    const msg = messages.value.find(m => m.id === id)
    if (msg) msg.loading = false
    isLoading.value = false
  }

  // 新建对话
  function newConversation() {
    currentConversationId.value = ''
    messages.value = []
    isLoading.value = false
  }

  // 切换会话（加载历史消息）
  async function switchConversation(conversationId: string) {
    currentConversationId.value = conversationId
    messages.value = []
    isLoading.value = true
    try {
      const history: ChatHistoryMsg[] = await getChatHistory(conversationId) // 拉历史
      messages.value = history.map((msg, idx) => ({
        id: `${conversationId}-${idx}`,
        role: msg.role,
        content: msg.content,
        timestamp: Date.now() - (history.length - idx) * 1000,
      }))
    } catch {
      messages.value = []
    } finally {
      isLoading.value = false
    }
  }

  // 加载会话列表
  async function loadSessions() {
    try {
      const data = await getSessionList()
      sessions.value = data || []
    } catch {
      sessions.value = []
    }
  }

  // 删除会话
  async function removeSession(conversationId: string) {
    try {
      await deleteSessionApi(conversationId)
      sessions.value = sessions.value.filter(s => s.conversationId !== conversationId)
      if (currentConversationId.value === conversationId) newConversation()
    } catch { /* 忽略 */ }
  }

  // 停止生成
  function stopGeneration() {
    if (abortController.value) {
      abortController.value.abort()      // 中断 fetch
      abortController.value = null
    }
    isLoading.value = false
  }

  return {                               // 暴露给组件
    currentConversationId, messages, sessions, isLoading, abortController, hasConversation,
    addUserMessage, addAssistantPlaceholder, addThinkingStep, addToolCall, addToolResult,
    appendAssistantContent, finishAssistantMessage, newConversation, switchConversation,
    loadSessions, removeSession, stopGeneration,
  }
})
```

### 23.7 `src/views/chat/index.vue` —— 聊天页面（模板 + 脚本）

```vue
<template>
  <div class="chat-page">
    <!-- 左侧会话列表 -->
    <aside class="session-sidebar">
      <div class="sidebar-header">
        <el-button type="primary" class="new-chat-btn" @click="handleNewChat">
          <el-icon><Plus /></el-icon>    <!-- 图标 -->
          新建对话
        </el-button>
      </div>
      <div class="session-list">
        <div
          v-for="s in chatStore.sessions"   <!-- 遍历会话 -->
          :key="s.conversationId"
          class="session-item"
          :class="{ active: s.conversationId === chatStore.currentConversationId }" <!-- 高亮当前 -->
          @click="handleSwitchSession(s.conversationId)"
        >
          <el-icon class="session-icon"><ChatDotRound /></el-icon>
          <span class="session-title">{{ s.title }}</span> <!-- 标题 -->
          <el-icon class="session-delete" @click.stop="handleDeleteSession(s.conversationId)"><Delete /></el-icon> <!-- 删除 -->
        </div>
        <div v-if="chatStore.sessions.length === 0" class="empty-sessions">暂无历史对话</div>
      </div>
    </aside>

    <!-- 右侧聊天主区域 -->
    <main class="chat-main">
      <div class="chat-body" ref="messageAreaRef"> <!-- 消息区，用于自动滚动 -->
        <div v-if="!chatStore.hasConversation" class="welcome"> <!-- 欢迎页 -->
          <div class="welcome-avatar">🤖</div>
          <h2>Hello，我是天机AI助理</h2>
          <p class="welcome-desc">我是由天机学堂倾力打造的智能助理……</p>
          <div class="hot-questions">
            <div class="hot-header">
              <span>试试这样问我：</span>
              <span class="refresh-btn" @click="refreshQuestions">换一换<el-icon :size="12"><Refresh /></el-icon></span>
            </div>
            <div class="question-grid">
              <div v-for="q in displayQuestions" :key="q.id" class="question-card" @click="handleQuickQuestion(q.question)">
                <div class="question-tag"><span class="tag-icon">?</span><span class="tag-text">{{ q.category }}</span></div>
                <p class="question-text">{{ q.question }}</p>
              </div>
            </div>
          </div>
        </div>

        <div v-else class="message-list"> <!-- 消息列表 -->
          <ChatMessageItem v-for="msg in chatStore.messages" :key="msg.id" :message="msg" />
        </div>
      </div>

      <div class="chat-footer"> <!-- 输入区 -->
        <div class="input-wrapper">
          <el-input
            v-model="inputText" <!-- 双向绑定 -->
            type="textarea"
            :autosize="{ minRows: 1, maxRows: 4 }"
            placeholder="请将您的问题告诉我，Shift+Enter换行"
            class="chat-input"
            @keydown.enter.exact.prevent="handleSend" <!-- 回车发送 -->
          />
          <div class="input-bottom">
            <span class="input-hint">天机AI助理可能会犯错，请核对重要信息</span>
            <el-button type="primary" :disabled="!inputText.trim() || chatStore.isLoading" @click="handleSend" class="send-btn">发送</el-button>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick, watch } from 'vue' // Vue API
import { Plus, Refresh, Delete, ChatDotRound } from '@element-plus/icons-vue' // 图标
import { useChatStore } from '@/stores/chat' // 状态仓库
import { chatStream } from '@/utils/sse'     // SSE
import { getHotQuestions, type HotQuestion } from '@/api/aigc' // 热门问题 API
import ChatMessageItem from '@/components/ChatMessage/index.vue' // 消息组件

const chatStore = useChatStore()         // 使用仓库

const inputText = ref('')                // 输入框内容
const messageAreaRef = ref<HTMLElement>()// 消息区 DOM
const hotQuestions = ref<HotQuestion[]>([]) // 热门问题
const questionOffset = ref(0)            // 换一换偏移量

const defaultQuestions: HotQuestion[] = [ // 兜底热门问题
  { id: 1, question: '能帮我推荐一个合适的课吗？', category: '课程推荐', sort: 1 },
  { id: 2, question: '最近有什么新课吗？', category: '课程推荐', sort: 2 },
  { id: 3, question: '根据我的学习时长、习惯、课程，帮我制定下一个阶段的学习计划。', category: '学习安排', sort: 3 },
  { id: 4, question: '天机AI助理能为我做什么？', category: '功能介绍', sort: 4 },
]

const displayQuestions = computed(() => { // 计算当前展示的 4 个问题
  const qs = hotQuestions.value.length > 0 ? hotQuestions.value : defaultQuestions
  if (qs.length <= 4) return qs
  const start = questionOffset.value % qs.length
  const result = []
  for (let i = 0; i < 4; i++) result.push(qs[(start + i) % qs.length]) // 循环取 4 个
  return result
})

onMounted(async () => {                  // 页面加载
  try {
    const questions = await getHotQuestions() // 拉热门问题
    hotQuestions.value = questions
  } catch {
    hotQuestions.value = defaultQuestions    // 失败用默认
  }
  chatStore.loadSessions()               // 拉会话列表
})

watch(() => chatStore.messages.length, () => { nextTick(() => scrollToBottom()) }) // 消息数变化就滚到底
watch(() => chatStore.messages.map(m => m.content).join(''), () => nextTick(() => scrollToBottom())) // 内容变化也滚

function scrollToBottom() {              // 滚到底
  if (messageAreaRef.value) {
    messageAreaRef.value.scrollTop = messageAreaRef.value.scrollHeight
  }
}

function refreshQuestions() { questionOffset.value += 4 } // 换一换

async function handleSend() {            // 发送消息（核心）
  const question = inputText.value.trim()
  if (!question || chatStore.isLoading) return // 空或生成中不发送

  inputText.value = ''                   // 清空输入
  chatStore.addUserMessage(question)     // 加用户消息
  chatStore.isLoading = true

  const msgId = chatStore.addAssistantPlaceholder() // 加 AI 占位消息，拿到 id

  const controller = chatStream(         // 发起 SSE
    question,
    chatStore.currentConversationId || undefined,
    {
      onSession: (conversationId) => { chatStore.currentConversationId = conversationId }, // 保存会话 ID
      onThinking: (step) => { chatStore.addThinkingStep(msgId, step) },   // 思考步骤
      onToolCall: (event) => { chatStore.addToolCall(msgId, event) },     // 工具调用
      onToolResult: (event) => { chatStore.addToolResult(msgId, event) }, // 工具结果
      onContent: (chunk) => { chatStore.appendAssistantContent(msgId, chunk) }, // 追加文字
      onError: (message) => {
        chatStore.appendAssistantContent(msgId, '抱歉，出了点问题：' + message)
        chatStore.finishAssistantMessage(msgId)
      },
      onDone: () => {
        chatStore.finishAssistantMessage(msgId)
        chatStore.loadSessions()         // 刷新会话列表（标题可能变了）
      },
    }
  )
  chatStore.abortController = controller // 保存控制器，可停止
}

function handleQuickQuestion(question: string) { inputText.value = question; handleSend() } // 点热门问题
function handleNewChat() { chatStore.newConversation() } // 新建
function handleSwitchSession(conversationId: string) { chatStore.switchConversation(conversationId) } // 切换
function handleDeleteSession(conversationId: string) { chatStore.removeSession(conversationId) } // 删除
</script>
```

### 23.8 `src/components/ChatMessage/index.vue` —— 消息气泡

```vue
<template>
  <div class="chat-message" :class="[message.role]"> <!-- 用户/助手不同样式 -->
    <div class="avatar">                 <!-- 头像 -->
      <div v-if="message.role === 'user'" class="avatar-user"><el-icon :size="20"><User /></el-icon></div>
      <div v-else class="avatar-ai">🤖</div>
    </div>

    <div class="message-content">
      <div class="message-role">{{ message.role === 'user' ? '我' : '小天' }}</div> <!-- 角色名 -->

      <ThinkingSteps                     <!-- 思考过程 -->
        v-if="message.role === 'assistant' && message.thinkingSteps && message.thinkingSteps.length > 0"
        :steps="message.thinkingSteps"
        :is-loading="message.loading && !message.content"
      />

      <ToolCallDisplay                   <!-- 工具调用 + 结果 -->
        v-if="message.role === 'assistant' && ((message.toolCalls && message.toolCalls.length > 0) || (message.toolResults && message.toolResults.length > 0))"
        :tool-calls="message.toolCalls || []"
        :tool-results="message.toolResults || []"
      />

      <div class="message-body">
        <div v-if="message.loading && !message.content" class="loading-dots"> <!-- 加载动画 -->
          <span></span><span></span><span></span>
        </div>
        <div v-else class="message-text" v-html="renderContent(message.content)"></div> <!-- 渲染内容 -->
      </div>

      <div v-if="message.role === 'assistant' && message.content && !message.loading" class="message-actions"> <!-- 操作 -->
        <el-button text size="small" @click="handleCopy"><el-icon><DocumentCopy /></el-icon>复制</el-button>
        <el-button text size="small" @click="handleLike"><el-icon><Star /></el-icon></el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { User, DocumentCopy, Star } from '@element-plus/icons-vue' // 图标
import { ElMessage } from 'element-plus' // 提示
import type { ChatMessage } from '@/stores/chat' // 类型
import ThinkingSteps from '@/components/ThinkingSteps/index.vue' // 思考组件
import ToolCallDisplay from '@/components/ToolCallDisplay/index.vue' // 工具组件

const props = defineProps<{ message: ChatMessage }>() // 接收消息

// 简单的Markdown渲染（支持基本格式）
function renderContent(content: string): string {
  if (!content) return ''
  let html = content
    .replace(/```(\w*)\n([\s\S]*?)```/g, '<pre class="code-block"><code>$2</code></pre>') // 代码块
    .replace(/`([^`]+)`/g, '<code class="inline-code">$1</code>') // 行内代码
    .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>') // 粗体
    .replace(/\*(.*?)\*/g, '<em>$1</em>') // 斜体
    .replace(/\n/g, '<br>') // 换行
  return html
}

// 复制内容
function handleCopy() {
  navigator.clipboard.writeText(props.message.content).then(() => {
    ElMessage.success('已复制到剪贴板')
  }).catch(() => ElMessage.error('复制失败'))
}

// 点赞
function handleLike() { ElMessage.success('感谢反馈！') }
</script>
```

---

## 24. 启动与调试顺序（照着做就不会乱）

### 24.1 环境准备

```
1. Go >= 1.22
2. Node >= 18
3. MySQL 8.0+
4. Redis 6.0+
5. MongoDB 5.0+      （AI 聊天记录）
6. Qdrant            （RAG 向量库，可选）
7. Nacos 2.x         （服务注册，可选；不启动网关也能直连服务）
```

### 24.2 初始化数据库

```bash
mysql -u root -p < tjxt-go/scripts/sql/tjxt_all_tables.sql
# 或者用根目录的 tjxt_all_tables.sql
```

### 24.3 配置

```bash
cd tjxt-go
copy .env.example .env
# 然后编辑 .env，至少填：
# DASHSCOPE_API_KEY=sk-xxx
# MYSQL_PASSWORD=你的密码
```

> 注意：`app/aigc/api/etc/aigc.yaml` 里的 `AI.DashScope.ApiKey`、MySQL DSN 也要和你的环境一致。

### 24.4 启动顺序（推荐）

```bash
# 0. 先启动基础设施：MySQL、Redis、MongoDB、Nacos、Qdrant

# 1. 先启动最简单的用户服务，验证数据库
go run ./app/user/api -f app/user/api/etc/user.yaml

# 2. 再启动课程服务
go run ./app/course/api -f app/course/api/etc/course.yaml

# 3. 启动 AI 服务（会连 Mongo/MySQL/Redis/Qdrant/Qwen）
go run ./app/aigc/api -f app/aigc/api/etc/aigc.yaml

# 4. 最后启动网关（它需要 Nacos 里已经有服务）
go run ./app/gateway -f app/gateway/etc/gateway.yaml
```

### 24.5 验证接口

```bash
# 用户登录（直连 8082）
curl -X POST http://localhost:8082/users/login \
  -H "Content-Type: application/json" \
  -d "{\"cellPhone\":\"13800000000\",\"password\":\"123456\"}"

# 课程详情（直连 8083）
curl http://localhost:8083/courses/baseInfo/1

# AI 非流式（直连 8094）
curl -X POST http://localhost:8094/chat/text \
  -H "Content-Type: application/json" \
  -d "{\"question\":\"推荐一门Java课\"}"

# AI 流式（直连 8094）
curl -N -X POST http://localhost:8094/chat/stream \
  -H "Content-Type: application/json" \
  -d "{\"question\":\"推荐一门Java课\"}"

# 走网关（10010）
curl -N -X POST http://localhost:10010/aigc/chat/stream \
  -H "Content-Type: application/json" \
  -d "{\"question\":\"推荐一门Java课\"}"
```

### 24.6 常见问题

| 现象 | 可能原因 | 排查 |
|---|---|---|
| 网关 503 | Nacos 里没有对应服务 | 看服务是否注册成功；网关启动日志 |
| 网关 404 | 前缀没配对 | 检查 `gateway.yaml` 的 `Services` |
| AI 回答“模型初始化失败” | DashScope Key 错/没配 | 看 `aigc.yaml` 的 `AI.DashScope.ApiKey` |
| AI 一直不回复 | Qwen 网络慢/超时 | 看 8094 日志；`Timeout` 是否 120000 |
| RAG 没结果 | 知识库没导入/Qdrant 没启动 | 先跑 `scripts/import_rag`；检查 Qdrant |
| 会话列表为空 | MongoDB 没连上 | 看 `MongoDB.URI` 和 `tj_aigc` 库 |
| 前端 401 | token 过期 | 重新登录；检查网关/服务 JWT 密钥是否一致 |

### 24.7 导入 RAG 知识库（可选）

```bash
cd tjxt-go
go run ./scripts/import_rag -dir ../rag知识库
# 具体参数以 scripts/import_rag/main.go 为准
```

---

## 25. 最后：一张图记住整个项目

```
┌──────────────────────────────────────────────────────────────────────┐
│                              前端 Vue 3                               │
│  main.ts → router → views/chat/index.vue → stores/chat.ts            │
│                           ↓ utils/sse.ts                             │
│                  POST /aigc/chat/stream (SSE)                        │
└───────────────────────────────┬──────────────────────────────────────┘
                                │
┌───────────────────────────────▼──────────────────────────────────────┐
│                         Gateway :10010                               │
│  gateway.go：看前缀 → Nacos 找实例 → ReverseProxy 转发               │
└───────────────────────────────┬──────────────────────────────────────┘
                                │ /aigc → 去掉前缀 → /chat/stream
┌───────────────────────────────▼──────────────────────────────────────┐
│                         aigc-api :8094                               │
│  aigc.go → ChatHandler.ChatStream                                    │
│     │                                                               │
│     ├─ QuickRoute / IsRAGQuery        （意图判断）                    │
│     ├─ RAGPipeline.Query              （资料室：向量检索+精排）        │
│     ├─ ReActExecutor.Execute          （子 Agent：计划+工具）          │
│     │    ├─ SkillManager              （SKILL.md 技能）               │
│     │    ├─ ToolRegistry              （内部工具：课程/订单/用户）      │
│     │    └─ MCPRegistry → MCPClient   （外部工具子进程）               │
│     ├─ buildSystemPrompt              （拼提示词）                    │
│     ├─ ChatModel.Stream (Qwen)        （流式生成）                    │
│     └─ saveChatRecord/updateSession   （MongoDB 持久化）              │
│                                                                      │
│  依赖：RedisMemory（对话记忆） / GORM MySQL（课程） / Qdrant（向量）    │
└──────────────────────────────────────────────────────────────────────┘
```

**如果你只能记住三句话：**
1. **网关只做转发**：`/aigc` → `aigc-api`，并去掉前缀。
2. **AI 服务先查资料再回答**：RAG 查知识库，ReAct 查工具，最后交给 Qwen 生成。
3. **前端只认 SSE 事件**：`session / thinking / tool_call / tool_result / content / [DONE]`，按事件更新 UI。

---

## 26. 术语表（小白速查）

| 术语 | 大白话 |
|---|---|
| Go-Zero | 一个 Go 微服务框架，帮你做 HTTP 服务、配置、日志 |
| gRPC / Protobuf | 服务之间高性能通信；`.proto` 是接口定义 |
| Nacos | 服务注册中心，相当于“通讯录” |
| Gateway | 网关，所有请求的统一入口 |
| GORM | 用 Go 结构体操作 MySQL 的库 |
| MongoDB | 文档数据库，这里存聊天记录和会话 |
| Redis | 内存缓存，这里存对话记忆、RAG 缓存 |
| Qdrant | 向量数据库，存文本向量，做语义检索 |
| Embedding | 把文字变成一串数字（向量） |
| RAG | 先检索资料，再让大模型回答 |
| Rerank | 对检索结果重新精排 |
| Eino | CloudWeGo 的 AI 应用框架，提供 Agent、Tool、Schema |
| ReAct | 让模型“思考 → 行动（调工具）→ 观察 → 再思考” |
| Tool Calling | 模型决定调用哪个函数，并给出参数 |
| MCP | Model Context Protocol，外部工具服务器的标准协议 |
| SSE | Server-Sent Events，服务器单向流式推送，打字机效果 |
| JWT | 登录令牌，放在 `Authorization: Bearer xxx` |
| DSN | 数据库连接串，如 `user:pass@tcp(host:port)/db` |
| Skill | 一份 `SKILL.md` 指令文档，教 AI 怎么处理某类任务 |

---

## 27. 自测清单（能答上来就算入门）

1. 浏览器访问 `/aigc/chat/stream`，请求经过哪几个文件？按顺序说。
2. `gateway.go` 如何知道 `aigc-api` 的 IP 和端口？
3. `ChatStream` 一共发了哪些 SSE 事件？每个事件前端怎么处理？
4. `ReActExecutor` 的计划 JSON 长什么样？为什么要验证工具是否存在？
5. RAG 的完整链路是哪 5 步？缓存命中的 key 怎么生成？
6. `RedisMemory` 存的是什么结构？最多保留多少条？
7. `ServiceContext` 里对象的创建顺序是什么？为什么不能颠倒？
8. 前端 `sse.ts` 为什么要用 `buffer` 保存最后一行？
9. 如果 AI 回答“课程不存在”，你应该先查哪几个文件？
10. 如果新增一个“查询优惠券”的内部工具，你需要改哪几个文件？

> 如果你能独立回答 1~8，说明你已经能在这个项目里定位大部分问题了。剩下的就是多打断点、多看日志。


