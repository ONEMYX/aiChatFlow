# OpenAI 测试配置

## 快速开始

### 1. 设置环境变量

```bash
# 必需：设置 OpenAI API Key
export OPENAI_API_KEY="sk-your-api-key-here"

# 可选：设置自定义 BaseURL（用于代理）
export OPENAI_BASE_URL="https://your-proxy-url.com/v1"
```

### 2. 运行测试

```bash
go run main.go
```

### 3. 访问测试页面

打开浏览器访问 http://localhost:8080

点击"开始流式对话"按钮，观察流式输出效果。

## 配置说明

### API Key 配置

**官方 API**：
```bash
export OPENAI_API_KEY="sk-proj-xxxxxxxxxxxx"
```

**使用代理**：
```bash
export OPENAI_API_KEY="your-api-key"
export OPENAI_BASE_URL="https://your-proxy.com/v1"
```

### 固定测试数据

程序会自动发送以下消息：

```go
Messages: []adapter.Message{
    {
        Role: "system",
        Content: "你是一个有帮助的AI助手。请用简洁的中文回答。",
    },
    {
        Role: "user",
        Content: "请用一段话介绍一下如何用go语言实现一个简单的sse服务，大概200字左右。",
    },
}
```

### 自定义测试问题

编辑 `main.go` 第 86-93 行，修改 `testMessages` 数组：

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

## 预期效果

✅ AI 回答会逐字逐句实时显示
✅ 前端显示字符数、耗时、速度等指标
✅ 流完成后正确显示"完成"状态
✅ 体验完全模拟 ChatGPT 的流式输出

## 支持的模型

- `gpt-3.5-turbo` (默认，速度快，成本低)
- `gpt-4`
- `gpt-4-turbo`
- `gpt-4o`

修改 `main.go` 第 32 行切换模型：

```go
provider, err := openai.NewProvider(openai.Config{
    APIKey:  apiKey,
    Model:   "gpt-4", // 修改这里
    BaseURL: baseURL,
})
```

## 故障排查

### 问题：API Key 错误

```
❌ 请设置环境变量 OPENAI_API_KEY
```

**解决**：确保设置了环境变量
```bash
export OPENAI_API_KEY="your-key"
```

### 问题：连接超时

**原因**：可能需要配置代理

**解决**：
```bash
export OPENAI_BASE_URL="https://your-proxy.com/v1"
```

### 问题：流不关闭

**原因**：网络问题或 API 异常

**解决**：程序已设置 60 秒超时，会自动关闭

## 更多信息

查看项目根目录的 [QUICKSTART.md](../../QUICKSTART.md) 获取详细文档。
