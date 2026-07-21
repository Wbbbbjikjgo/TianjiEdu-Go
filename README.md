# 天机学堂 (TianJi XueTang)

> 一个基于 Go 微服务架构的在线教育平台，从 Java 版本迁移重构。

## 项目简介

天机学堂是一个功能完整的在线教育平台，采用 Go-Zero 微服务架构重构自 Java 版本。项目包含完整的后端微服务集群和 Vue 3 前端应用，支持课程管理、AI 智能对话、在线学习、考试测评、交易支付等核心功能。

### 核心特性

- **AI 智能助手** - 基于 Eino 框架 + 通义千问大模型，支持 Tool Calling、多轮对话、流式输出
- **微服务架构** - 15+ 个独立微服务，通过 API 网关统一路由
- **gRPC 通信** - 服务间采用 Protobuf + gRPC 高性能通信
- **前后端分离** - Vue 3 + Vite 现代化前端工程
- **SSE 流式对话** - Server-Sent Events 实现实时 AI 对话体验

---

## 技术栈

### 后端 (tjxt-go)

| 组件 | 技术 | 说明 |
|------|------|------|
| 微服务框架 | [Go-Zero](https://github.com/zeromicro/go-zero) v1.7.2 | API + RPC 双引擎 |
| AI 框架 | [Eino](https://github.com/cloudwego/eino) v0.9.2 | CloudWeGo 开源 LLM 框架 |
| 大模型 | 通义千问 (Qwen) | 通过 DashScope API 调用 |
| 数据库 | MySQL + GORM | 业务数据存储 |
| 缓存 | Redis | 会话记忆、热点数据 |
| 文档库 | MongoDB | AI 对话记录持久化 |
| 搜索 | Elasticsearch | 课程全文检索 |
| 消息队列 | RabbitMQ | 异步任务处理 |
| 服务注册 | Nacos | 服务发现与配置中心 |
| 对象存储 | 阿里云 OSS | 图片/视频存储 |
| 认证 | JWT | 用户身份认证 |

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

## 项目结构

```
go-天机学堂/
├── tjxt-go/                    # 后端 Go 微服务集群
│   ├── app/                    # 应用层
│   │   ├── gateway/            # API 网关 (端口 10010)
│   │   ├── user/               # 用户服务
│   │   │   ├── api/            # HTTP API (端口 8082)
│   │   │   └── rpc/            # gRPC 服务
│   │   ├── course/             # 课程服务 (端口 8083)
│   │   ├── aigc/               # AI 智能对话服务
│   │   │   ├── api/            # HTTP API (端口 8094)
│   │   │   ├── rpc/            # gRPC 服务
│   │   │   ├── agent/          # ReAct Agent 实现
│   │   │   ├── memory/         # Redis 对话记忆
│   │   │   ├── tool/           # Tool Calling 工具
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
│   │   ├── core/               # 核心工具 (错误处理、响应封装、JWT)
│   │   ├── middleware/         # 中间件 (认证)
│   │   └── utils/              # 工具函数
│   ├── pkg/                    # 第三方封装
│   │   ├── ai/                 # AI 客户端
│   │   ├── oss/                # 对象存储
│   │   ├── pay/                # 支付
│   │   └── sms/                # 短信
│   ├── proto/                  # Protobuf 定义
│   ├── rpc/                    # gRPC 生成代码
│   ├── scripts/                # 初始化脚本
│   │   ├── init_es/            # ES 索引初始化
│   │   └── init_mongo/         # MongoDB 初始化
│   ├── go.mod                  # Go 模块定义
│   └── Makefile                # 构建命令
│
├── tjxt-web/                   # 前端 Vue 3 应用
│   ├── src/
│   │   ├── views/              # 页面组件
│   │   │   ├── home/           # 首页
│   │   │   ├── chat/           # AI 对话页
│   │   │   └── course/         # 课程中心
│   │   ├── components/         # 公共组件
│   │   │   └── ChatMessage/    # 对话消息气泡
│   │   ├── stores/             # Pinia 状态管理
│   │   ├── utils/              # 工具函数
│   │   │   ├── request.ts      # Axios 封装
│   │   │   └── sse.ts          # SSE 流式请求
│   │   ├── router/             # 路由配置
│   │   └── styles/             # 全局样式
│   ├── vite.config.ts          # Vite 配置
│   └── package.json
│
├── 天机学堂Java转Go方案.md       # 迁移方案文档
└── README.md                   # 本文件
```

---

## 环境要求

### 必需

- **Go** >= 1.22
- **Node.js** >= 18
- **MySQL** 8.0+
- **Redis** 6.0+

### 可选 (按需启动)

- **MongoDB** 5.0+ (AI 对话功能需要)
- **Elasticsearch** 7.x (搜索功能需要)
- **RabbitMQ** 3.x (异步消息需要)
- **Nacos** 2.x (服务发现需要)

---

## 快速启动

### 1. 克隆项目

```bash
git clone <repo-url>
cd go-天机学堂
```

### 2. 初始化数据库

```bash
# 执行建表 SQL
mysql -u root -p < tjxt-go/scripts/sql/tjxt_all_tables.sql
```

### 3. 配置环境变量

编辑 `tjxt-go/.env` 文件，配置你的服务地址：

```env
# MySQL
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=your_password

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379

# MongoDB (AI功能需要)
MONGO_URI=mongodb://localhost:27017

# AI 大模型 (通义千问)
DASHSCOPE_API_KEY=your_api_key
```

### 4. 启动后端服务

#### 方式一：单独启动服务

```bash
cd tjxt-go

# 设置 Go 环境变量（国内网络需要）
export GOSUMDB=off
export GONOSUMCHECK=*
export GOPROXY=https://goproxy.cn,direct

# 下载依赖
go mod tidy

# 启动 API 网关
go run ./app/gateway

# 启动用户服务
go run ./app/user/api

# 启动课程服务
go run ./app/course/api

# 启动 AI 对话服务
go run ./app/aigc/api
```

#### 方式二：使用 Makefile (Linux/Mac)

```bash
cd tjxt-go

# 编译所有服务
make build

# 启动网关
make run-gateway

# 启动各服务
make run-user
make run-course
make run-aigc
# ... 更多服务见 Makefile
```

#### 方式三：Windows PowerShell

```powershell
cd tjxt-go

# 设置环境变量
$env:GOSUMDB="off"
$env:GONOSUMCHECK="*"
$env:GOPROXY="https://goproxy.cn,direct"

# 启动服务
go run ./app/gateway
go run ./app/user/api
go run ./app/course/api
go run ./app/aigc/api
```

### 5. 启动前端

```bash
cd tjxt-web

# 安装依赖
npm install

# 启动开发服务器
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
| AI 对话 | HTTP | 8094 | 智能问答、课程推荐 |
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

### AI 对话 (SSE 流式)

```bash
# 流式对话
curl -N http://localhost:10010/aigc/chat/stream \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "question": "推荐一些 Go 语言入门课程",
    "conversationId": "optional-session-id"
  }'
```

### 课程查询

```bash
# 查询课程列表
curl http://localhost:10010/course/list?page=1&pageSize=10

# 查询课程详情
curl http://localhost:10010/course/123
```

---

## 前端页面

| 路由 | 页面 | 说明 |
|------|------|------|
| `/` | 首页 | 推荐课程、热门分类 |
| `/chat` | AI 对话 | 智能问答、会话管理 |
| `/course` | 课程中心 | 课程列表、筛选 |

---

## 开发指南

### 后端开发

```bash
# 代码编译检查
go build ./...

# 运行测试
go test ./...

# 生成 Protobuf 代码
protoc --go_out=. --go-grpc_out=. proto/user.proto
```

### 前端开发

```bash
# 类型检查
npm run build  # 包含 vue-tsc 检查

# 开发模式
npm run dev

# 生产构建
npm run build
```

---

## 注意事项

1. **Go 环境变量**：国内网络需要设置 `GOSUMDB=off` 和 `GOPROXY=https://goproxy.cn,direct`
2. **API Key**：AI 功能需要配置通义千问 API Key（阿里云百炼平台申请）
3. **数据库**：首次启动需先执行 SQL 建表脚本
4. **端口冲突**：确保各服务端口未被占用

---

## License

MIT
