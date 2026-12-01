# 天机学堂 (TianJi XueTang)

> 一个基于 Go 微服务架构的在线教育平台，从 Java 版本迁移重构，并内置 **A2A 多智能体 + MCP 工具协议**的 AI 能力。

## 项目简介

天机学堂是一个功能完整的在线教育平台，采用 Go-Zero 微服务架构重构自 Java 版本。项目包含完整的后端微服务集群和 Vue 3 前端应用，支持课程管理、AI 智能对话、在线学习、考试测评、交易支付等核心功能。

### 核心特性

- **A2A 多智能体** - 每个业务模块是一个独立 Agent（独立端口 / AgentCard / JSON-RPC `message/send`），主 Agent 负责意图识别与远程编排
- **真实 MCP 工具协议** - 模块内置的 gRPC 工具统一包装为 MCP Server，Agent 通过 `tools/list`、`tools/call` 获取并调用
- **注册中心发现** - 独立注册中心（心跳 + TTL），主编排按名字发现 Agent，支持单进程或多进程部署
- **HITL 人在回路** - 敏感工具（下单/短信等）先返回 `interrupt` 让用户确认；缺少参数会追问并跨轮续接
- **RAG 知识库** - Qdrant + Embedding + Rerank，支撑平台规则/售后/活动等问答
- **Skill 扩展** - 支持从磁盘/URL 安装 `.md` 技能与外部 MCP Server
- **微服务 + gRPC** - 15+ 个独立微服务，Protobuf + gRPC 高性能通信
- **SSE 流式对话** - Server-Sent Events 实现实时 AI 对话体验
- **前后端分离** - Vue 3 + Vite 现代化前端工程

---

## 技术栈

### 后端 (tjxt-go)

| 组件 | 技术 | 说明 |
|------|------|------|
| 微服务框架 | [Go-Zero](https://github.com/zeromicro/go-zero) v1.7.2 | API + RPC 双引擎 |
| AI 框架 | [Eino](https://github.com/cloudwego/eino) v0.9.2 | CloudWeGo 开源 LLM 框架 |
| 大模型 | 通义千问 (Qwen) | 通过 DashScope API 调用 |
| 多智能体协议 | A2A (JSON-RPC 2.0) | AgentCard + `message/send` |
| 工具协议 | MCP | `initialize` / `tools/list` / `tools/call` |
| 数据库 | MySQL + GORM | 业务数据存储 |
| 缓存 | Redis | 会话上下文（含 pending）、热点数据 |
| 文档库 | MongoDB | AI 对话记录持久化 |
| 向量库 | Qdrant | RAG 知识库检索 |
| 搜索 | Elasticsearch | 课程全文检索 |
| 消息队列 | RabbitMQ | 异步任务处理 |
| 服务注册 | Nacos | 服务发现与配置中心 |
| 对象存储 | 阿里云 OSS | 图片/视频存储 |
| 认证 | JWT (RS256) | 用户身份认证，`/jwks` 暴露公钥 |

### 前端 (tjxt-web)

| 组件 | 技术 | 说明 |
|------|------|------|
| 框架 | Vue 3.5 | Composition API |
| 构建工具 | Vite 8 | 极速 HMR |
| UI 组件 | Element Plus 2.14 | 企业级 UI 库 |
| 状态管理 | Pinia 4 | Vue 官方推荐 |
| 路由 | Vue Router 4 | SPA 路由 |
| HTTP | Axios | 请求封装 |
| 类型 | TypeScript | 类型安全 |

---

## AI 架构（A2A + MCP）

```
浏览器 (Vue 3)
   │  HTTP / SSE  :10010
   ▼
API 网关
   │
   ├─ user / course / trade / learning / exam / ...（API + gRPC）
   │
   └─ aigc-api :8094
         │
         ├─ orchestrator.MainAgent（主 Agent）
         │     ├─ core.IntentRecognizer  意图识别（规则 + LLM）
         │     ├─ orchestrator.Directory 向注册中心发现 Agent
         │     └─ A2A JSON-RPC message/send（metadata 携带 userId）
         │
         ├─ registry :5000   注册中心（/register、心跳、/.well-known/agents）
         │
         └─ agents :6001+    每个模块一个 Agent
               ├─ AgentCard  /.well-known/agent-card.json
               ├─ Executor   LLM 规划 → MCP 工具调用
               └─ MCP tools/list + tools/call
                     └─ mcp_servers → a2a.BaseAgent → gRPC 各微服务
```

一次对话的流程：

1. 用户提问 → `orchestrator.MainAgent` 识别意图，映射到模块 Agent；
2. 向注册中心解析 Agent 的真实 URL，发标准 A2A `message/send`；
3. 子 Agent 用大模型经 **MCP `tools/list`** 选工具、**`tools/call`** 执行（内部即 gRPC 调用）；
4. 敏感工具返回 `interrupt(confirm)`，缺参返回 `interrupt(supplement)`，主编排负责追问与跨轮续接（状态存 Redis）；
5. 结果作为 A2A Task 返回，主编排持久化到 MongoDB 并流式输出。

> 详细逐文件讲解见 [`tjxt-go/docs/从0到1源码阅读指南.md`](tjxt-go/docs/从0到1源码阅读指南.md) 第 20-21 章。

---

## 项目结构

```
TianjiEdu-Go/
├── tjxt-go/                    # 后端 Go 微服务集群
│   ├── app/                    # 应用层
│   │   ├── gateway/            # API 网关 (端口 10010)
│   │   ├── user/               # 用户服务 (API 8082 / gRPC)
│   │   ├── course/             # 课程服务 (API 8083 / gRPC)
│   │   ├── aigc/               # AI 智能对话服务
│   │   │   ├── api/            # HTTP API (端口 8094)
│   │   │   │   └── cmd/agentd/ # 独立 Agent 进程入口（可选多进程）
│   │   │   ├── rpc/            # gRPC 服务
│   │   │   ├── orchestrator/   # 主 Agent：意图 → 发现 → A2A 调用
│   │   │   ├── agents/         # 每个模块一个 A2A Agent（AgentCard + HTTP）
│   │   │   ├── registry/       # A2A 注册中心（server + 心跳 client）
│   │   │   ├── core/           # 意图 / 槽位 / 会话(Redis) / MCP 客户端
│   │   │   ├── mcp_servers/    # 把模块工具暴露为真实 MCP Server
│   │   │   ├── a2a/            # 工具运行时（BaseAgent / ToolSpec / 13 模块工具集）
│   │   │   ├── skill/          # Skill 管理 + 外部 MCP 客户端
│   │   │   ├── rag/            # RAG 知识库（Embedding / Qdrant / Rerank）
│   │   │   ├── memory/         # Redis 对话记忆（旧链路）
│   │   │   └── model/          # 数据模型
│   │   ├── search/             # 搜索服务 (端口 8085)
│   │   ├── trade/              # 交易服务 (端口 8087)
│   │   ├── learning/           # 学习记录服务 (端口 8088)
│   │   ├── exam/               # 考试服务 (端口 8091)
│   │   ├── pay/                # 支付服务 (端口 8092)
│   │   ├── promotion/          # 营销服务 (端口 8093)
│   │   ├── auth/               # 权限服务 (端口 8095)
│   │   ├── media/              # 媒体服务 (端口 8090)
│   │   ├── message/            # 消息服务 (端口 8086)
│   │   ├── remark/             # 评价服务 (端口 8089)
│   │   └── data/               # 数据服务 (端口 8096)
│   ├── common/                 # 公共组件
│   │   ├── core/               # 错误处理、响应封装、ctxdata
│   │   ├── middleware/         # 认证 / 用户信息注入
│   │   └── rpcmeta/            # gRPC 元数据透传拦截器
│   ├── pkg/                    # 第三方封装（ai / oss / pay / sms / nacos / jwtauth）
│   ├── rpc/                    # Protobuf 定义 + 生成代码（rpc/<module>/<module>.proto）
│   ├── scripts/                # 初始化脚本（SQL / ES / Mongo）
│   ├── docs/                   # 源码阅读指南
│   ├── go.mod                  # Go 模块定义（module tjxt）
│   └── Makefile                # 构建命令
│
├── tjxt-web/                   # 前端 Vue 3 应用
│   ├── src/
│   │   ├── views/
│   │   │   ├── home/           # 首页
│   │   │   ├── chat/           # AI 对话页
│   │   │   ├── agents/         # Agent 中心（注册中心发现 + AgentCard）
│   │   │   └── course/         # 课程中心
│   │   ├── api/a2a.ts          # 注册中心 / AgentCard 接口
│   │   ├── components/         # 公共组件
│   │   ├── stores/             # Pinia 状态管理
│   │   ├── utils/              # request.ts / sse.ts
│   │   └── router/             # 路由配置
│   ├── vite.config.ts
│   └── package.json
│
└── README.md
```

---

## 环境要求

### 必需

- **Go** >= 1.22
- **Node.js** >= 18
- **MySQL** 8.0+
- **Redis** 6.0+

### 可选 (按需启动)

- **MongoDB** 5.0+ (AI 对话记录需要)
- **Qdrant** (RAG 知识库需要)
- **Elasticsearch** 7.x (搜索功能需要)
- **RabbitMQ** 3.x (异步消息需要)
- **Nacos** 2.x (服务发现需要)

---

## 快速启动

### 1. 克隆项目

```bash
git clone <repo-url>
cd TianjiEdu-Go
```

### 2. 初始化数据库

```bash
# 执行建表 SQL
mysql -u root -p < tjxt-go/scripts/sql/tjxt_all_tables.sql
```

### 3. 配置

复制并编辑环境变量，同时按需修改各服务配置：

```bash
cp tjxt-go/.env.example tjxt-go/.env
```

主要配置在 `tjxt-go/app/*/api/etc/*.yaml`：

```yaml
# app/aigc/api/etc/aigc.yaml（节选）
AI:
  DashScope:
    ApiKey: your_api_key      # 通义千问 API Key

A2A:
  Host: 127.0.0.1
  RegistryPort: 5000          # 注册中心
  AgentBasePort: 6001         # 各 Agent 起始端口（6001, 6002, ...）
  Heartbeat: 30
  StartLocalAgents: true      # true=API 进程内启动所有 Agent
```

### 4. 启动后端服务

```bash
cd tjxt-go

# 国内网络建议设置
export GOSUMDB=off
export GOPROXY=https://goproxy.cn,direct

go mod tidy

# 启动网关与业务服务
go run ./app/gateway
go run ./app/user/api
go run ./app/course/api
# ... 其余模块

# 启动 AI 服务（默认会自动拉起注册中心 + 全部 Agent）
go run ./app/aigc/api
```

Windows PowerShell：

```powershell
$env:GOSUMDB="off"
$env:GOPROXY="https://goproxy.cn,direct"
go run ./app/aigc/api
```

#### 可选：把每个 Agent 跑成独立进程

把 `aigc.yaml` 的 `A2A.StartLocalAgents` 设为 `false`，然后为每个模块启动一个 `agentd`：

```bash
go run ./app/aigc/api/cmd/agentd -f app/aigc/api/etc/aigc.yaml -agent course -port 6001
go run ./app/aigc/api/cmd/agentd -f app/aigc/api/etc/aigc.yaml -agent trade  -port 6002
# ... 其余模块同理
```

### 5. 启动前端

```bash
cd tjxt-web
npm install
npm run dev
```

访问 http://localhost:3000 查看前端页面。

---

## 服务端口一览

| 服务 | 类型 | 端口 | 说明 |
|------|------|------|------|
| API 网关 | HTTP | 10010 | 统一入口，路由转发 |
| 用户服务 | HTTP | 8082 | 用户注册/登录/信息管理 |
| 课程服务 | HTTP | 8083 | 课程 CRUD、分类管理 |
| AI 对话 | HTTP | 8094 | 智能问答、A2A 编排 |
| 搜索服务 | HTTP | 8085 | 课程搜索 |
| 消息服务 | HTTP | 8086 | 站内消息 |
| 交易服务 | HTTP | 8087 | 订单、购物车 |
| 学习服务 | HTTP | 8088 | 学习记录、进度 |
| 评价服务 | HTTP | 8089 | 课程评价 |
| 媒体服务 | HTTP | 8090 | 文件上传/管理 |
| 考试服务 | HTTP | 8091 | 考试、题库 |
| 支付服务 | HTTP | 8092 | 支付对接 |
| 营销服务 | HTTP | 8093 | 优惠券、促销 |
| 权限服务 | HTTP | 8095 | 角色、菜单权限 |
| 数据服务 | HTTP | 8096 | 数据统计 |
| A2A 注册中心 | HTTP | 5000 | Agent 注册与发现 |
| A2A Agents | HTTP | 6001+ | 每模块一个（course/trade/user/...） |

> 注册中心与本地 Agents 由 `aigc-api` 默认启动；`A2A.StartLocalAgents: false` 时改由 `agentd` 进程提供。

---

## API 接口示例

### 统一响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": { ... }
}
```

### AI 对话（SSE 流式）

```bash
curl -N http://localhost:10010/aigc/chat/stream \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "question": "推荐一些 Go 语言入门课程",
    "conversationId": "optional-session-id"
  }'
```

### A2A 主编排

```bash
# 非流式
curl http://localhost:10010/aigc/a2a/orchestrate \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"question":"帮我查一下课程 123 的详情","conversationId":"demo"}'

# 发现当前在线 Agent
curl http://localhost:10010/aigc/a2a/registry/agents

# 查看某个 Agent 的 AgentCard（skills 即 MCP 工具列表）
curl http://localhost:10010/aigc/a2a/registry/agents/course/card
```

### 课程查询

```bash
curl http://localhost:10010/course/list?page=1&pageSize=10
curl http://localhost:10010/course/123
```

---

## 前端页面

| 路由 | 页面 | 说明 |
|------|------|------|
| `/` | 首页 | 推荐课程、热门分类 |
| `/chat` | AI 对话 | 智能问答、会话管理 |
| `/agents` | Agent 中心 | 注册中心发现、AgentCard 与工具展示 |
| `/course` | 课程中心 | 课程列表、筛选 |

---

## 开发指南

### 后端开发

```bash
# 编译检查
go build ./...

# A2A / MCP 相关测试
go test ./app/aigc/...

# 全量测试
go test ./...
```

### 生成 Protobuf 代码

项目 proto 位于 `rpc/<module>/<module>.proto`，需使用 `paths=source_relative`：

```bash
# 示例：auth
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       --proto_path=. rpc/auth/auth.proto
```

> **注意**：`rpc/auth/auth.proto` 必须保留 `source_relative` 的注册路径（`rpc/auth/auth.proto`），
> 否则会与 `go.etcd.io/etcd/api/v3/authpb` 的同名 `auth.proto` 冲突并在启动时 panic。

### 前端开发

```bash
npm run dev      # 开发模式
npm run build    # 生产构建（含 vue-tsc 类型检查）
```

---

## 注意事项

1. **Go 环境变量**：国内网络需要设置 `GOSUMDB=off` 和 `GOPROXY=https://goproxy.cn,direct`
2. **API Key**：AI 功能需要配置通义千问 API Key（阿里云百炼平台申请）
3. **数据库**：首次启动需先执行 SQL 建表脚本
4. **A2A 端口**：注册中心 `5000`、Agents `6001+`，确保未被占用
5. **多进程部署**：`A2A.StartLocalAgents=false` 后用 `agentd` 按模块启动
6. **auth.proto 冲突**：重新生成代码时务必使用 `paths=source_relative`（见上）
7. **源码导读**：`tjxt-go/docs/从0到1源码阅读指南.md`（AI 部分重点看第 20-21 章）

---

## License

MIT
