# AI Chat Flow

一个高扩展性的 AI 聊天流式推送框架，支持类似 ChatGPT、DeepSeek 的渐进式内容输出。

## 🎯 核心特性

- **流式推送核心模块**：基于 SSE (Server-Sent Events) 实现实时流式输出
- **高扩展性设计**：通过适配器模式支持多种 AI 提供商
- **生产级实现**：参考 OpenAI、DeepSeek 等主流 AI 服务的实现方案
- **即插即用**：简单的接口设计，方便接入新的 AI 服务

## 📁 项目结构

```
aiChatFlow/
├── stream/              # 核心流式输出模块
│   └── sse.go          # SSE 流式推送实现
├── adapter/             # AI 提供商适配器
│   └── provider.go     # 提供商接口定义
├── provider/            # 具体提供商实现
│   └── openai/         # OpenAI 提供商
│       └── openai.go
├── examples/            # 使用示例
│   ├── simple/         # 模拟示例
│   │   └── main.go
│   └── openai_test/    # OpenAI 真实测试
│       ├── main.go
│       └── README.md
└── go.mod
```

## 🔧 核心模块说明

### 1. SSE 流式输出模块 (`stream/sse.go`)

这是整个框架的核心，实现了服务端推送的关键逻辑：

**核心组件：**

- `SSEWriter`：SSE 协议写入器，处理底层的流式数据传输
  - 设置正确的 HTTP 响应头
  - 实时刷新缓冲区确保数据立即发送
  - 支持上下文取消

- `StreamHandler`：高级流式处理器
  - 提供简洁的 API 用于发送数据块
  - 支持错误处理和完成信号
  - 通过 channel 实现异步数据生成

**关键方法：**

```go
// 创建 SSE 写入器
writer, err := stream.NewSSEWriter(w, r)

// 写入数据事件
writer.WriteData(data)

// 发送增量内容
handler.SendChunk(id, content)

// 发送完成信号
handler.SendComplete(id)
```

### 2. 适配器接口 (`adapter/provider.go`)

定义了统一的 AI 提供商接口，使得框架可以轻松接入不同的 AI 服务：

```go
type AIProvider interface {
    ChatStream(ctx context.Context, req ChatRequest, output chan<- string) error
    Name() string
}
```

**设计理念：**

- 所有 AI 提供商实现相同接口
- 通过 channel 传递流式内容
- 使用工厂模式管理多个提供商

## 🚀 快速开始

### 方式一：运行模拟示例（不需要 API Key）

```bash
# 初始化模块
go mod download

# 运行模拟示例服务器
go run examples/simple/main.go

# 访问测试页面
# 浏览器打开: http://localhost:8080
```

### 方式二：运行 OpenAI 真实测试（需要 API Key）

```bash
# 设置环境变量
export OPENAI_API_KEY="sk-your-api-key-here"

# 运行 OpenAI 测试
go run examples/openai_test/main.go

# 访问测试页面
# 浏览器打开: http://localhost:8080
# 点击"开始流式对话"按钮体验真实的 AI 流式输出
```

**固定测试数据：**
- 系统提示：你是一个有帮助的AI助手
- 用户问题：请用一段话介绍一下人工智能的发展历史，大约100字左右
- 预期效果：AI 回答会逐字逐句实时显示，类似 ChatGPT 的体验

### 基本使用

```go
// 1. 创建流式处理器
handler, err := stream.NewStreamHandler(w, r)

// 2. 执行流式处理
handler.Stream(r.Context(), func(ctx context.Context, output chan<- string) error {
    // 3. 调用 AI 提供商接口
    return aiProvider.ChatStream(ctx, request, output)
})
```

### 使用 OpenAI Provider

```go
import (
    "github.com/yourusername/aiChatFlow/provider/openai"
    "github.com/yourusername/aiChatFlow/adapter"
)

// 创建 OpenAI Provider
provider, err := openai.NewProvider(openai.Config{
    APIKey: "sk-your-api-key",
    Model:  "gpt-3.5-turbo",
})

// 流式对话
handler.Stream(ctx, func(ctx context.Context, output chan<- string) error {
    return provider.ChatStream(ctx, adapter.ChatRequest{
        Model: "gpt-3.5-turbo",
        Messages: []adapter.Message{
            {Role: "user", Content: "你好"},
        },
        Stream: true,
    }, output)
})
```

## 🏗️ 架构设计

### 数据流向

```
Client (浏览器)
    ↓ HTTP Request
Server (Go)
    ↓ 创建 SSE 连接
StreamHandler
    ↓ 生成内容
AI Provider (OpenAI/DeepSeek)
    ↓ Stream Response
    ↓ channel 传输
StreamHandler
    ↓ SSE 推送
    ↓ 实时刷新
Client (逐步显示)
```

### 技术要点

1. **SSE vs WebSocket**
   - SSE 单向通信，适合服务器推送场景
   - 实现简单，浏览器原生支持 EventSource
   - HTTP/1.1 兼容性好

2. **缓冲区刷新**
   ```go
   fmt.Fprintf(w, "data: %s\n\n", content)
   flusher.Flush()  // 关键：立即发送数据
   ```

3. **上下文控制**
   - 支持客户端断开检测
   - 超时控制
   - 优雅取消

4. **Channel 通信**
   - 解耦数据生成和数据发送
   - 支持异步处理
   - 天然的背压机制

## 🔌 接入新的 AI 提供商

实现 `AIProvider` 接口即可：

```go
type MyAIProvider struct {
    apiKey string
}

func (p *MyAIProvider) Name() string {
    return "myai"
}

func (p *MyAIProvider) ChatStream(ctx context.Context, req ChatRequest, output chan<- string) error {
    // 1. 调用第三方 API
    // 2. 读取流式响应
    // 3. 解析增量内容
    // 4. 发送到 output channel

    for {
        chunk := readFromAPI()
        select {
        case <-ctx.Done():
            return ctx.Err()
        case output <- chunk:
        }
    }
}

// 注册到工厂
factory.Register("myai", &MyAIProvider{apiKey: "xxx"})
```

## 📚 参考实现

本项目参考了以下主流方案的实现：

- **OpenAI API**：使用 SSE 进行流式响应
- **DeepSeek API**：兼容 OpenAI 的流式协议
- **go-openai**：官方推荐的 Go SDK

## 🛠️ 生产环境建议

1. **添加中间件**
   - 认证/鉴权
   - 限流控制
   - 日志记录
   - 错误恢复

2. **优化性能**
   - 连接池管理
   - 请求去重
   - 缓存机制

3. **监控指标**
   - 流式连接数
   - 响应延迟
   - 错误率

## 📄 License

MIT
