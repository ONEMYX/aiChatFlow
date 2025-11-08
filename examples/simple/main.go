package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/yourusername/aiChatFlow/adapter"
	"github.com/yourusername/aiChatFlow/stream"
)

// MockAIProvider 模拟的 AI 提供商，用于演示流式输出
type MockAIProvider struct{}

func (m *MockAIProvider) Name() string {
	return "mock"
}

func (m *MockAIProvider) ChatStream(ctx context.Context, req adapter.ChatRequest, output chan<- string) error {
	// 模拟 AI 逐字输出响应
	response := "你好！我是 AI 助手。这是一个流式输出的示例，内容会逐步推送给客户端，就像 ChatGPT 和 DeepSeek 那样。"

	// 按字符逐步输出
	for _, char := range response {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			output <- string(char)
			// 模拟网络延迟
			time.Sleep(50 * time.Millisecond)
		}
	}

	return nil
}

func main() {
	// 初始化提供商工厂
	factory := adapter.NewProviderFactory()
	factory.Register("mock", &MockAIProvider{})

	// 可以注册更多提供商
	// factory.Register("openai", NewOpenAIProvider(apiKey))
	// factory.Register("deepseek", NewDeepSeekProvider(apiKey))

	// 设置路由
	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		handleChatStream(w, r, factory)
	})

	// 简单的测试页面
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, testHTML)
	})

	log.Println("Server starting on :8080")
	log.Println("Test page: http://localhost:8080")
	log.Println("API endpoint: http://localhost:8080/v1/chat/completions")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

// handleChatStream 处理聊天流式请求
func handleChatStream(w http.ResponseWriter, r *http.Request, factory *adapter.ProviderFactory) {
	// 伪代码：解析请求
	// var req adapter.ChatRequest
	// json.NewDecoder(r.Body).Decode(&req)

	// 使用模拟提供商
	provider, _ := factory.Get("mock")

	// 创建流式处理器
	handler, err := stream.NewStreamHandler(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 执行流式处理
	err = handler.Stream(r.Context(), func(ctx context.Context, output chan<- string) error {
		// 调用 AI 提供商的流式接口
		return provider.ChatStream(ctx, adapter.ChatRequest{
			Model: "mock-model",
			Messages: []adapter.Message{
				{Role: "user", Content: "你好"},
			},
			Stream: true,
		}, output)
	})

	if err != nil {
		log.Printf("Stream error: %v", err)
	}
}

// 测试页面 HTML
const testHTML = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>AI Chat Flow Test</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
        }
        #output {
            border: 1px solid #ccc;
            padding: 20px;
            min-height: 200px;
            background: #f5f5f5;
            white-space: pre-wrap;
            font-size: 16px;
            line-height: 1.6;
        }
        button {
            padding: 10px 20px;
            font-size: 16px;
            cursor: pointer;
            background: #007bff;
            color: white;
            border: none;
            border-radius: 4px;
        }
        button:hover {
            background: #0056b3;
        }
        .status {
            margin: 10px 0;
            color: #666;
        }
    </style>
</head>
<body>
    <h1>AI Chat Flow 流式输出测试</h1>
    <button onclick="startStream()">开始流式对话</button>
    <button onclick="clearOutput()">清空</button>
    <div class="status" id="status">就绪</div>
    <div id="output"></div>

    <script>
        function startStream() {
            const output = document.getElementById('output');
            const status = document.getElementById('status');
            output.textContent = '';
            status.textContent = '连接中...';

            const eventSource = new EventSource('/v1/chat/completions');

            eventSource.onmessage = function(event) {
                const data = JSON.parse(event.data);

                if (data.done) {
                    status.textContent = '完成';
                    eventSource.close();
                } else if (data.error) {
                    status.textContent = '错误: ' + data.error;
                    eventSource.close();
                } else if (data.delta) {
                    output.textContent += data.delta;
                    status.textContent = '接收中...';
                }
            };

            eventSource.onerror = function(err) {
                status.textContent = '连接错误';
                eventSource.close();
            };
        }

        function clearOutput() {
            document.getElementById('output').textContent = '';
            document.getElementById('status').textContent = '就绪';
        }
    </script>
</body>
</html>
`
