# Agent 工具插件开发

Agent 工具插件为 LLM Agent（基于 `cloudwego/eino` 的 ADK）注册可调用工具，让模型在对话过程中通过 function calling 主动调用。
工具分两种模式：**即时工具（Timeliness）** 与 **回写工具（Return）**。

## 一、官方注册接口

### 1. 工具接口

工具需实现 eino 的 `InvokableTool` 接口：

```go
// github.com/cloudwego/eino/components/tool
type InvokableTool interface {
    BaseTool
    InvokableRun(ctx context.Context, argumentsInJSON string, opts ...Option) (string, error)
}

// BaseTool 中的 Info 用于向模型描述工具
// Info(ctx context.Context) (*schema.ToolInfo, error)
```

- `Info`：返回工具名、描述（`schema.ToolInfo`），模型据此决定是否调用。**工具名全局唯一**。
- `InvokableRun`：真正执行，`argumentsInJSON` 是模型传入的 JSON 字符串，返回值即工具结果（作为字符串回给模型）。

### 2. 注册方法



- `RegisterTimelinessTool`：注册**即时工具**，结果**不写入**对话历史。
- `RegisterReturnTool`：注册**回写工具**，工具的调用与结果会**写入**对话历史。
- 工具名重复会返回 `CodeResourceDuplicate` 错误；`GetTool()` 汇总时若发现重名会直接 fatal。

### 3. 两种模式对比

| 模式                | 注册方法                 | `ToolHub[name]` | 是否写入历史 | 适用场景                                   |
|---------------------|--------------------------|-----------------|--------------|--------------------------------------------|
| Timeliness 即时工具 | `RegisterTimelinessTool` | `false`         | 否           | 查询类、瞬时信息（当前时间、天气等）       |
| Return 回写工具     | `RegisterReturnTool`     | `true`          | 是           | 需要留痕、影响后续上下文的操作（写记忆等） |


## 二、用法

### 1. 注册位置

在 `internal/plug/agenttoolplug` 的子包中注册，文件夹与对应的init.go同级：

- `internal/plug/agenttoolplug/timelinelesstool/init.go` —— 即时工具
- `internal/plug/agenttoolplug/returntool/init.go` —— 回写工具

### 2. 编写工具

```go
type weatherTool struct{}

func newWeatherTool() *weatherTool { return &weatherTool{} }

func (*weatherTool) Info(_ context.Context) (*schema.ToolInfo, error) {
    return &schema.ToolInfo{
        Name: "get-weather",
        Desc: "查询指定城市的当前天气。当用户询问天气时调用。",
    }, nil
}

func (w *weatherTool) InvokableRun(ctx context.Context, args string, _ ...einotool.Option) (string, error) {
    // args 是模型传入的 JSON 字符串，例如 {"city":"北京"}
    // ……业务逻辑……
    return "北京 晴 25℃", nil
}
```

### 3. 关键约定

- `Info.Name` 必须唯一（与其它工具不重名），否则 `GetTool()` 会 fatal。
- `Info.Desc` 要写清楚触发条件，模型据此判断是否调用。
- `argumentsInJSON` 为 JSON 字符串；需要结构化参数时自行 `json.Unmarshal`。
- 返回值直接作为工具输出，尽量简洁明确。

## 三、示例

### 示例 A：即时工具（Timeliness）

```go
type timeTool struct{}

func (*timeTool) Info(_ context.Context) (*schema.ToolInfo, error) {
    return &schema.ToolInfo{
        Name: "get-time-now",
        Desc: `获取当前系统时间。当用户询问"现在几点"、"当前时间"等问题时调用。`,
    }, nil
}

func (*timeTool) InvokableRun(_ context.Context, _ string, _ ...einotool.Option) (string, error) {
    return time.Now().String(), nil
}

// 注册（不写入历史）
tool.RegisterTimelinessTool("get-time-now", &timeTool{})
```

### 示例 B：回写工具（Return）

```go
type saveMemoryTool struct {
    dbContext *dao.DBContext
}

func (*saveMemoryTool) Info(_ context.Context) (*schema.ToolInfo, error) {
    return &schema.ToolInfo{
        Name: "set-long-term-memory",
        Desc: "把值得长期记住的信息写入长期记忆。",
    }, nil
}

func (s *saveMemoryTool) InvokableRun(ctx context.Context, args string, _ ...einotool.Option) (string, error) {
    // 解析 args 并落库
    return "ok", nil
}

// 注册（调用与结果会写入历史）
tool.RegisterReturnTool("set-long-term-memory", &saveMemoryTool{dbContext: dbContext})
```

## 四、注意事项

- 工具列表在 `chatllm.NewRunner` 中通过 `tool.GetTool()` **一次性快照**后传给 ADK。因此运行期调用 `AddTool` / `RemoveTool` 不会自动对已构建的 Runner 生效，需要重建 Agent 才能生效。
- 运行期可通过 `Tool.AddTool` / `Tool.RemoveTool` 动态调整已注册集合（`../internal/service/webcontrol/model.go` 的后台控制目前为预留空壳）。
- 错误处理建议沿用项目风格：用 `newerror` 包装、带 `trace_id` 记录日志。
- 内置工具：`get-time-now`（在 `agenttool.NewTool` 的 `registerOfficialTimelinessTool` 中注册）。
