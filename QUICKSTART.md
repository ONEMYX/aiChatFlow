# OpenAI 流式输出测试 - 快速开始

## 🎯 测试目标

演示如何使用固定数据测试 OpenAI 的流式返回功能。

## 📋 前置要求

1. Go 1.21 或更高版本
2. OpenAI API Key

## 🚀 快速开始

### 第一步：获取 API Key

访问 [OpenAI Platform](https://platform.openai.com/api-keys) 创建 API Key

### 第二步：设置环境变量

```bash
export OPENAI_API_KEY="sk-your-api-key-here"
```

### 第三步：安装依赖

```bash
cd /Users/mengyaxin/Documents/code/aiChatFlow
go mod download
```

### 第四步：运行测试

```bash
go run examples/openai_test/main.go
```

你会看到：
```
========================================
OpenAI 流式对话测试服务器启动成功
========================================
测试页面: http://localhost:8080
API 端点: http://localhost:8080/v1/chat/completions
使用模型: openai
========================================
```

### 第五步：访问测试页面

1. 打开浏览器访问: `http://localhost:8080`
2. 点击 "🚀 开始流式对话" 按钮
3. 观察实时流式输出效果

## 📊 测试数据说明

程序会自动发送以下固定消息到 OpenAI：

**系统消息：**
```
你是一个有帮助的AI助手。请用简洁的中文回答。
```

**用户消息：**
```
请用一段话介绍一下人工智能的发展历史，大约100字左右。
```

## ✅ 预期效果

- ✨ AI 的回答会逐字逐句实时显示（类似打字机效果）
- 📊 实时显示字符数、耗时、速度等指标
- 🎨 漂亮的 UI 界面，状态清晰
- 🔄 完全模拟 ChatGPT 的流式输出体验

## 🎥 观察要点

1. **流式输出**：注意文本是如何逐步显示的
2. **实时指标**：观察字符数、耗时和速度的实时变化
3. **状态变化**：连接中 → 接收中 → 完成

## 🔧 核心代码

测试的核心逻辑在 `examples/openai_test/main.go:66-88`：

```go
// 固定的测试数据
testMessages := []adapter.Message{
    {
        Role:    "system",
        Content: "你是一个有帮助的AI助手。请用简洁的中文回答。",
    },
    {
        Role:    "user",
        Content: "请用一段话介绍一下人工智能的发展历史，大约100字左右。",
    },
}

// 执行流式处理
handler.Stream(r.Context(), func(ctx context.Context, output chan<- string) error {
    return provider.ChatStream(ctx, adapter.ChatRequest{
        Model:    "gpt-3.5-turbo",
        Messages: testMessages,
        Stream:   true,
    }, output)
})
```

## 🌐 使用代理

如果你在国内，可能需要配置代理。修改 `main.go`：

```go
provider, err := openai.NewProvider(openai.Config{
    APIKey:  apiKey,
    BaseURL: "https://your-proxy-url.com/v1", // 添加这行
    Model:   "gpt-3.5-turbo",
})
```

## 🐛 常见问题

### Q1: 报错 "OPENAI_API_KEY not set"
**A:** 请确保设置了环境变量：
```bash
export OPENAI_API_KEY="your-key"
```

### Q2: 连接超时
**A:** 可能需要配置代理（见上方"使用代理"部分）

### Q3: 想测试其他问题
**A:** 修改 `main.go` 中的 `testMessages` 数组即可

## 📝 自定义测试数据

编辑 `examples/openai_test/main.go`，修改第 66-76 行：

```go
testMessages := []adapter.Message{
    {
        Role:    "system",
        Content: "你自定义的系统提示",
    },
    {
        Role:    "user",
        Content: "你想测试的问题",
    },
}
```

## 🎓 下一步

- 查看 `provider/openai/openai.go` 了解 Provider 实现
- 查看 `stream/sse.go` 了解流式输出核心逻辑
- 参考 `ARCHITECTURE.md` 了解整体架构设计
