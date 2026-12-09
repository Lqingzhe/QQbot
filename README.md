# QQbot

一个基于 Go 的 QQ 聊天机器人：通过 **OneBot11 协议**接入 NapCat，使用 **大语言模型（LLM）** 进行对话，并具备**长期记忆、上下文压缩、上下文持久化与重建、工具调用**等能力。

> 面向自托管场景，配置与密钥全部放在本地 `config.yaml`，不会提交到仓库。

不过鉴于NapCat由于不可控因素已经停止维护并清除仓库的数据，所以本项目不能保证能够长期正常运行（不是作者不想，而是qq官方可能不再支持旧版协议）

---

## 目录

- [功能特性](#功能特性)
- [整体架构](#整体架构)
- [目录结构](#目录结构)
- [环境要求](#环境要求)
- [快速开始](#快速开始)
- [配置说明](#配置说明)
- [核心流程](#核心流程)
- [数据模型](#数据模型)
- [扩展开发](#扩展开发)
- [已知限制与规划](#已知限制与规划)
- [参考文档](#参考文档)

---

## 功能特性

- **OneBot11 / NapCat 接入**：主动以 WebSocket 客户端连接 NapCat 的正向 WS 服务。
- **事件路由**：按 `post_type / message_type / notice_type / request_type / meta_event_type` 多级分派。
- **会话级串行处理**：每个私聊 / 群聊维护独立的消息队列与消费协程，保证同一会话内顺序执行。
- **LLM 对话**：基于 [`cloudwego/eino`](https://github.com/cloudwego/eino) 的 ADK 构建 Agent，兼容 OpenAI 协议，支持主模型 → 备用模型自动切换。
- **工具调用**：统一工具注册框架，区分「即时工具（不写入历史）」与「返回工具（写入历史）」，内置 `get-time-now`。
- **长期记忆**：
  - 对话达到阈值时，从上下文中「蒸馏」出结构化记忆（JSON）；
  - 使用 embedding 转为向量，写入 PostgreSQL + `pgvector`；
  - 对话前按相似度、类型权重、时间衰减和召回次数综合打分检索。
- **上下文管理**：
  - 训练上下文以 `gob` 序列化后缓存到 Redis（热）与 PostgreSQL（冷）；
  - 达到 token / 消息数上限时自动压缩摘要；
  - 缓存失效时回源数据库，并可基于消息表重建上下文。
- **交互增强**：戳一戳回复、上线开场白、下线结束语、定时心跳。
- **并发安全**：会话级队列 + 读写锁管理路由表与工具表。

---

## 整体架构

```
            ┌──────────────────────────────┐
            │            NapCat            │
            │   (OneBot11 Forward WS)      │
            └──────────────┬───────────────┘
                           │ ws://host:port?access_token=...
                           ▼
┌──────────────────────────────────────────────────────────┐
│                        handler                            │
│  websocket.go  Read/Write  ──►  service.DistributeMessage │
└───────────────────────────┬──────────────────────────────┘
                            ▼
┌──────────────────────────────────────────────────────────┐
│                        service                            │
│  receive.go    事件分发 / API 回执                          │
│  schedule_task.go  定时任务（心跳）                          │
└───────────────────────────┬──────────────────────────────┘
                            ▼
┌──────────────────────────────────────────────────────────┐
│                  handlemessage (Operator)                 │
│  按 key 路由到 Operate；每会话一条消费协程                    │
│  message / notice / request / meta_event                  │
└───────────────────────────┬──────────────────────────────┘
                            ▼
┌──────────────────────────────────────────────────────────┐
│                        agent                              │
│  Chat(): 记忆检索 → LLM → 上下文压缩 → 持久化                 │
│  ├── chatllm   (eino ADK + 主备模型)                       │
│  ├── embedding (向量化)                                    │
│  ├── memory    (蒸馏 / 压缩)                               │
│  └── dao       (Redis / PostgreSQL)                       │
└──────────────────────────────────────────────────────────┘
```

启动顺序（`cmd/main.go`）：

`config → logger → snowflake → DB → plugins → chatLLM → embedding → memory → agent → operator → service → websocket`

---

## 目录结构

```
QQbot/
├── cmd/
│   └── main.go                  # 程序入口与依赖组装
├── internal/
│   ├── agent/
│   │   ├── agent.go             # 对话主流程（记忆/压缩/持久化）
│   │   ├── chatllm/             # LLM Agent 与工具调用
│   │   │   └── agenttool/       # 工具注册框架（即时/返回）
│   │   ├── embedding/           # 文本向量化
│   │   └── memory/              # 记忆蒸馏、压缩、类型权重
│   ├── api/                     # 预留：后台管理 HTTP 接口
│   ├── config/                  # YAML 配置读写
│   ├── dao/                     # DB 访问层（PostgreSQL + Redis）
│   │   ├── message/             # 消息表
│   │   ├── memory/              # 记忆表（pgvector）
│   │   ├── chatcontextcache/    # 上下文热缓存（Redis）
│   │   └── chatcontextdb/       # 上下文冷存储（PostgreSQL）
│   ├── handler/                 # WebSocket 读写
│   ├── middleware/              # 日志 / CORS
│   ├── model/                   # 配置、OneBot11、数据模型
│   ├── plug/                    # 插件注册入口（事件/工具/定时）
│   ├── service/
│   │   ├── receive.go           # 事件分发
│   │   ├── schedule_task.go     # 定时任务
│   │   └── handlemessage/       # 具体事件处理
│   └── tool/                    # 通用工具（包名 myutil）
├── docs/
│   ├── 记忆层模型.md             # 记忆评分/衰减公式说明
│   ├── 插件开发-事件插件.md       # 事件插件开发文档
│   ├── 插件开发-定时任务插件.md   # 定时任务插件开发文档
│   └── 插件开发-Agent工具插件.md  # Agent 工具插件开发文档
├── config.yaml.example
├── go.mod
└── README.md
```

---

## 环境要求

| 依赖 | 说明 |
|------|------|
| Go | 1.27+ |
| PostgreSQL | 需安装 `pgvector` 扩展；数据库名默认 `vec_db` |
| Redis | 默认 DB 0 |
| NapCat | 开启「正向 WebSocket」服务，供本程序连接 |
| LLM / Embedding | 任意 OpenAI 兼容服务（如 DeepSeek、Ollama 等） |

> ⚠️ 记忆表向量维度在模型中固定为 `vector(768)`，请使用输出 **768 维** 的 embedding 模型（例如 `nomic-embed-text`）。

---

## 快速开始

1. 克隆仓库并拉取依赖：

   ```bash
   git clone github.com/Lqingzhe/QQbot.git
   cd QQbot
   go mod download
   ```

2. 准备配置文件：

   ```bash
   cp config.yaml.example config.yaml
   ```

   然后按 [配置说明](#配置说明) 填写 LLM、数据库、NapCat 等参数。

3. 准备数据库（PostgreSQL）：

   ```sql
   CREATE DATABASE vec_db;
   \c vec_db
   CREATE EXTENSION IF NOT EXISTS vector;
   ```

   > 程序启动时会自动 `AutoMigrate` 建表，并尝试 `CREATE EXTENSION IF NOT EXISTS vector`。

4. 构建并运行：

   ```bash
   # 仅构建主程序（推荐，internal/api 为预留代码，暂不参与运行）
   go build -o qqbot.exe ./cmd

   # 或直接运行
   go run ./cmd
   ```

5. 在终端按回车触发退出(按两次，第一次退出websocket，第二次结束进程)；程序退出时会尝试把运行期配置回写到 `config.yaml`。

---

## 配置说明

`config.yaml`（参考 `config.yaml.example`）：

```yaml
# 全局配置
global:
  deviceID: 1

# HTTP 接口（预留后台管理）
api:
  listenerPost: 8080
  loginToken: "token"

# WebSocket 连接 NapCat
handler:
  channelLength: 100
  websocket:
    host: 127.0.0.1
    port: "3001"
    token: "your-access-token"

# 服务配置
service:
  selfQQ: 123456789          # 机器人自身 QQ
  managerQQ: 987654321       # 管理员 QQ（心跳/运维用）
  channelLength: 200
  timeoutSec: 30             # 单次事件处理超时
  replyMessageHub:
    poke:                    # 被戳一戳时的随机回复
      - "别戳我"
      - "干嘛"
      - "？"
    helloMessage: "上线啦"
    byeMessage: "下线啦"
  dbChoseVectorSimilar: 0.75 # 数据库向量检索的相似度/距离阈值（0-1，越高表示筛选越严）

# 数据库
dao:
  pgConfig:
    username: postgres
    password: "pg-password"
    host: 127.0.0.1
    port: "5432"
    messageCreateList: 100  # 批量写入大小（建议100-500）
    memoryLimit: 2048        # 单次记忆检索上限（从数据库拉取的数量，不是最终被筛选出的总数）
  redisConfig:
    host: 127.0.0.1
    port: "6379"
    password: "redis-password"
    cacheTime: 720h          # 上下文缓存过期时间（实际上好像没设缓存时间，先放着吧）

# Agent / LLM
agent:
  chatLLM:
    url: https://api.deepseek.com    # BaseURL，不含 /chat/completions
    apiKey: "sk-xxxx"
    modelName: deepseek-chat
    spareURL: http://localhost:11434/v1
    spareAPIKey: "ollama"
    spareModelName: llama3.2:3b
    maxThinkStep: 20                 # Agent 最大迭代步数
    prompt: |
      你是一个运行在 QQ 上的聊天助手……
    maxTokenLimit: 200000            # 触发压缩的 token 阈值
    maxMessageCount: 200             # 触发压缩的消息条数阈值（包括需记忆的工具调用）
  embedding:
    url: http://localhost:11434/v1   # BaseURL，不含 /embeddings
    apiKey: "ollama"
    modelName: nomic-embed-text
    httpTimeout: 10s
  memory:
    compressPrompt: |
      你是对话压缩器……
    distillPrompt: |
      你是长期记忆提取器，只输出 JSON 数组……
    deadlineChooseScore: 0.6         # 记忆有效分阈值（0-1，根据公式得到的分数的筛选标准，越高越严）
    timeoutScore: 0.3                # 记忆淘汰分阈值（0-1，低于这个值的记忆会被删除）

# 允许响应的会话列表
responserList:
  - qqid: 123456789
    isPrivate: true
  - qqid: 987654321
    isPrivate: false
```

### 关键字段说明

| 字段                               | 说明 |
|------------------------------------|------|
| `handler.websocket.*`              | 连接 NapCat 正向 WS 的地址与 access token |
| `service.selfQQ`                   | 机器人 QQ，用于区分「自己发送」和「用户发送」 |
| `service.timeoutSec`               | 单条事件处理超时；超时会导致该次处理失败 |
| `agent.chatLLM.url`                | OpenAI 兼容 BaseURL，**不要**带 `/chat/completions` |
| `agent.embedding.url`              | OpenAI 兼容 BaseURL，**不要**带 `/embeddings` |
| `agent.memory.deadlineChooseScore` | 记忆被采纳的分数下限 |
| `agent.memory.timeoutScore`        | 记忆被判定过期并清理的分数上限 |
| `responserList`                    | 私聊按 QQ 号、群聊按群号开启；不在此列表的会话会被忽略 |

> `config.yaml` 已被 `.gitignore` 忽略，请勿提交真实密钥。

---

## 核心流程

### 1. 消息处理链路

```
WebSocket 收到文本
  → DistributeMessage 解析 OneBotResp
  → API 回执？ → HandleApiRequest（回填发送消息 ID）
  → 事件 → 按多级 type 组合 key 路由
  → 每会话队列 → consumeMessage（串行）
  → Agent.Chat → 生成回复 → 写消息表 → 通过 WS 发送
```

### 2. 上下文存储

- 热存储：Redis，key 由 `1+QQ`（私聊）/ `2+群号`（群聊）组成，值为 `gob` 序列化的 `[]*schema.Message`。
- 冷存储：PostgreSQL 表 `chat_cache_models`。
- 命中规则：优先 Redis；未命中回源 PostgreSQL；仍无数据则从 `message_datas` 重建。
- 达到 `maxTokenLimit` 或 `maxMessageCount` 时：
  1. 蒸馏长期记忆并写入 `memory_models`；
  2. 调用 LLM 压缩上下文；
  3. 用压缩后的上下文替换当前历史并持久化。

### 3. 长期记忆评分

记忆有效性得分：

```
effective_score =
    0.6 × vector_similarity
  + 0.4 × ( type_base_weight × e^(-λ_type × days_since_access) × (1 + ln(catchTimes + 1)) )
```

| 类型 | TypeBaseWeight | 衰减率 λ | 约半衰期 |
|------|----------------|----------|----------|
| Preference | 1.0 | 0.023 | ~30 天 |
| Fact | 0.85 | 0.1 | ~7 天 |
| Event | 0.75 | 0.17 | ~4 天 |
| Meme | 0.7 | 0.35 | ~2 天 |
| Unknown | 0.5 | 0.35 | ~2 天 |

- 高于 `deadlineChooseScore` 的记忆注入上下文，并累加 `catch_times`；
- 低于 `timeoutScore` 的记忆异步清理。

详细推导见 [记忆层模型.md](docs/记忆层模型.md)。

### 4. 工具调用

- 在 `internal/agent/chatllm/agenttool` 注册：
  - **即时工具（Timeliness）**：仅本次调用可见，不写入聊天历史（如查询当前时间）；
  - **返回工具（Return）**：调用过程与结果会写入历史。
- 内置工具：`get-time-now`。
- 可通过 `internal/plug/agenttoolplug/*` 扩展。

---

## 数据模型

| 表 | 用途 | 关键字段 |
|----|------|----------|
| `memory_models` | 长期记忆 | `session_id`, `is_private`, `content`, `vector(768)`, `type_base_weight`, `catch_times` |
| `message_datas` | 原始消息（用于重建） | `session_id`, `message_id`, `request_id`, `is_private`, `send_user_id`, `content`, `is_need_llm_consumer` |
| `chat_cache_models` | 上下文冷存储 | `session_id`, `is_private`, `data`（gob）, `token_count` |

---

## 扩展开发
在开发之前，建议先了解以下东西：
1. [newlog]([github.com/Lqingzhe/go-common-tool/newlog.README.md](https://github.com/Lqingzhe/go-common-tool/blob/master/log/README.md))的用法
2. [onebot11消息构建流程](./docs/onebot11消息的构建.md)

实际上可以直接去`./internal/plug/.`最根部的init.go文件直接看到官方的例子，文档算是补充和详细说明

- **定时任务插件**：通过 `TaskHub.RegisterScheduleTask(name, task)` 注册；详见 [定时任务插件开发](docs/插件开发-定时任务插件.md)。
- **Agent 工具插件**：对象需实现 `einotool.InvokableTool`，通过 `Tool.RegisterTimelinessTool` / `Tool.RegisterReturnTool` 注册；详见 [Agent 工具插件开发](docs/插件开发-Agent工具插件.md)。

---

## 已知限制与规划

- `internal/api` 为后续后台管理预留，当前 `go build ./...` 会因其编译失败而报错；**请使用 `go build ./cmd` 构建运行**。
- 退出依赖终端回车，容器/守护进程场景建议后续增加信号处理。
- 其余详见[代办](./代办)，为开发者的

---

## 参考文档

- [记忆层模型说明](docs/记忆层模型.md)
- [事件插件开发](docs/插件开发-事件插件.md)
- [定时任务插件开发](docs/插件开发-定时任务插件.md)
- [Agent 工具插件开发](docs/插件开发-Agent工具插件.md)
- [OneBot 11 协议](https://github.com/botuniverse/onebot-11)
- [cloudwego/eino](https://github.com/cloudwego/eino)
- [pgvector](https://github.com/pgvector/pgvector)
