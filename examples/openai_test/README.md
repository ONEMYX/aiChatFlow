# OpenAI 测试配置示例

## 环境变量配置

### 方式一：命令行设置
```bash
export OPENAI_API_KEY="sk-your-api-key-here"
go run examples/openai_test/main.go
```

### 方式二：使用 .env 文件（推荐）
创建 `.env` 文件：
```bash
OPENAI_API_KEY=sk-your-api-key-here
```

## 测试步骤

1. **设置 API Key**
   ```bash
   export OPENAI_API_KEY="your-api-key"
   ```

2. **安装依赖**
   ```bash
   go mod download
   ```

3. **运行测试**
   ```bash
   go run examples/openai_test/main.go
   ```

4. **访问测试页面**
   - 打开浏览器: http://localhost:8080
   - 点击"开始流式对话"按钮
   - 观察实时流式输出效果

## 固定测试数据

测试会发送以下消息：
- **System**: "你是一个有帮助的AI助手。请用简洁的中文回答。"
- **User**: "请用一段话介绍一下人工智能的发展历史，大约100字左右。"

## 预期效果

- ✅ AI 回答会逐字逐句实时显示
- ✅ 可以看到字符数、耗时、速度等指标
- ✅ 体验类似 ChatGPT 的流式输出效果

## 使用国内代理

如果需要使用代理访问 OpenAI：

```go
provider, err := openai.NewProvider(openai.Config{
    APIKey: apiKey,
    BaseURL: "https://your-proxy-url.com/v1", // 自定义代理地址
    Model: "gpt-3.5-turbo",
})
```

## 支持的模型

- `gpt-3.5-turbo` (默认，速度快，成本低)
- `gpt-4`
- `gpt-4-turbo-preview`

修改 `main.go` 中的模型名称即可切换。
