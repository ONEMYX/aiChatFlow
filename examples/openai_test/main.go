package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ONEMYX/aiChatFlow/adapter"
	"github.com/ONEMYX/aiChatFlow/provider/openai"
	"github.com/ONEMYX/aiChatFlow/stream"
)

func main() {
	// 从环境变量读取 API Key
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ 请设置环境变量 OPENAI_API_KEY\n使用方法: export OPENAI_API_KEY=\"your-api-key\"")
	}

	// 读取自定义 BaseURL（可选）
	baseURL := os.Getenv("OPENAI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1" // 默认 OpenAI 官方地址
	}

	// 初始化 OpenAI Provider
	provider, err := openai.NewProvider(openai.Config{
		APIKey:  apiKey,
		Model:   "gpt-3.5-turbo",
		BaseURL: baseURL,
	})
	if err != nil {
		log.Fatal("创建 OpenAI Provider 失败:", err)
	}

	// 初始化提供商工厂
	factory := adapter.NewProviderFactory()
	factory.Register("openai", provider)

	// 设置路由
	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		handleChatStream(w, r, factory)
	})

	// 测试页面
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, testHTML)
	})

	log.Println("========================================")
	log.Println("OpenAI 流式对话测试服务器启动成功")
	log.Println("========================================")
	log.Println("测试页面: http://localhost:8080")
	log.Println("API 端点: http://localhost:8080/v1/chat/completions")
	log.Println("使用模型:", provider.Name())
	log.Println("Base URL:", baseURL)
	log.Println("========================================")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

// handleChatStream 处理聊天流式请求
func handleChatStream(w http.ResponseWriter, r *http.Request, factory *adapter.ProviderFactory) {
	// 获取 OpenAI Provider
	provider, ok := factory.Get("openai")
	if !ok {
		http.Error(w, "Provider not found", http.StatusInternalServerError)
		return
	}

	// 创建流式处理器
	handler, err := stream.NewStreamHandler(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 固定的测试数据
	testMessages := []adapter.Message{
		{
			Role:    "system",
			Content: "你是一个有帮助的AI助手。请用简洁的中文回答。",
		},
		{
			Role:    "user",
			Content: "请用一段话介绍一下如何用go语言实现一个简单的sse服务，大概200字左右。",
		},
	}

	log.Println("========================================")
	log.Println("开始流式对话...")
	log.Println("用户问题:", testMessages[1].Content)
	log.Println("========================================")

	startTime := time.Now()

	// 创建带超时的 context（60秒超时）
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	// 执行流式处理
	err = handler.Stream(ctx, func(ctx context.Context, output chan<- string) error {
		return provider.ChatStream(ctx, adapter.ChatRequest{
			Model:    "gpt-3.5-turbo",
			Messages: testMessages,
			Stream:   true,
		}, output)
	})

	if err != nil {
		log.Printf("❌ 流式处理错误: %v\n", err)
	} else {
		duration := time.Since(startTime)
		log.Println("========================================")
		log.Printf("✅ 流式对话完成，耗时: %v\n", duration)
		log.Println("========================================")
	}
}

// 测试页面 HTML
const testHTML = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>OpenAI 流式对话测试</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            justify-content: center;
            align-items: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            max-width: 800px;
            width: 100%;
            padding: 40px;
        }
        h1 {
            color: #333;
            margin-bottom: 10px;
            font-size: 28px;
        }
        .subtitle {
            color: #666;
            margin-bottom: 30px;
            font-size: 14px;
        }
        .test-info {
            background: #f0f7ff;
            border-left: 4px solid #4a90e2;
            padding: 15px;
            margin-bottom: 20px;
            border-radius: 4px;
        }
        .test-info h3 {
            color: #4a90e2;
            margin-bottom: 10px;
            font-size: 16px;
        }
        .test-info p {
            color: #555;
            margin: 5px 0;
            font-size: 14px;
        }
        .controls {
            display: flex;
            gap: 10px;
            margin-bottom: 20px;
        }
        button {
            flex: 1;
            padding: 12px 24px;
            font-size: 16px;
            font-weight: 600;
            cursor: pointer;
            border: none;
            border-radius: 8px;
            transition: all 0.3s;
        }
        .btn-primary {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
        }
        .btn-primary:hover {
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(102, 126, 234, 0.4);
        }
        .btn-secondary {
            background: #f5f5f5;
            color: #333;
        }
        .btn-secondary:hover {
            background: #e0e0e0;
        }
        button:disabled {
            opacity: 0.5;
            cursor: not-allowed;
            transform: none !important;
        }
        .status {
            padding: 10px 15px;
            margin-bottom: 15px;
            border-radius: 6px;
            font-size: 14px;
            font-weight: 500;
        }
        .status.ready {
            background: #e8f5e9;
            color: #2e7d32;
        }
        .status.streaming {
            background: #fff3e0;
            color: #e65100;
        }
        .status.complete {
            background: #e3f2fd;
            color: #1565c0;
        }
        .status.error {
            background: #ffebee;
            color: #c62828;
        }
        #output {
            border: 2px solid #e0e0e0;
            padding: 25px;
            min-height: 300px;
            background: #fafafa;
            border-radius: 10px;
            white-space: pre-wrap;
            font-size: 16px;
            line-height: 1.8;
            color: #333;
            font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        }
        #output:empty::before {
            content: "等待开始...";
            color: #999;
            font-style: italic;
        }
        .metrics {
            margin-top: 15px;
            display: flex;
            gap: 20px;
            font-size: 13px;
            color: #666;
        }
        .metric {
            display: flex;
            align-items: center;
            gap: 5px;
        }
        .metric-label {
            font-weight: 600;
        }
        @keyframes pulse {
            0%, 100% { opacity: 1; }
            50% { opacity: 0.5; }
        }
        .streaming-indicator {
            display: inline-block;
            width: 8px;
            height: 8px;
            background: #e65100;
            border-radius: 50%;
            margin-left: 8px;
            animation: pulse 1.5s ease-in-out infinite;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🤖 OpenAI 流式对话测试</h1>
        <p class="subtitle">基于 SSE 的实时流式输出演示</p>

        <div class="test-info">
            <h3>📋 测试配置</h3>
            <p><strong>模型:</strong> gpt-3.5-turbo</p>
            <p><strong>测试问题:</strong> 请用一段话介绍一下人工智能的发展历史，大约100字左右。</p>
            <p><strong>预期效果:</strong> AI 的回答会逐字逐句实时显示</p>
        </div>

        <div class="controls">
            <button class="btn-primary" onclick="startStream()" id="startBtn">🚀 开始流式对话</button>
            <button class="btn-secondary" onclick="clearOutput()">🗑️ 清空</button>
        </div>

        <div class="status ready" id="status">
            <span id="statusText">就绪</span>
            <span id="streamingIndicator"></span>
        </div>

        <div id="output"></div>

        <div class="metrics">
            <div class="metric">
                <span class="metric-label">字符数:</span>
                <span id="charCount">0</span>
            </div>
            <div class="metric">
                <span class="metric-label">耗时:</span>
                <span id="duration">0s</span>
            </div>
            <div class="metric">
                <span class="metric-label">速度:</span>
                <span id="speed">0 字/秒</span>
            </div>
        </div>
    </div>

    <script>
        let startTime;
        let charCount = 0;
        let updateInterval;

        function updateStatus(text, className) {
            const status = document.getElementById('status');
            const statusText = document.getElementById('statusText');
            const indicator = document.getElementById('streamingIndicator');

            status.className = 'status ' + className;
            statusText.textContent = text;

            if (className === 'streaming') {
                indicator.innerHTML = '<span class="streaming-indicator"></span>';
            } else {
                indicator.innerHTML = '';
            }
        }

        function updateMetrics() {
            const elapsed = (Date.now() - startTime) / 1000;
            document.getElementById('duration').textContent = elapsed.toFixed(1) + 's';

            const speed = charCount / elapsed;
            document.getElementById('speed').textContent = speed.toFixed(1) + ' 字/秒';
        }

        function startStream() {
            const output = document.getElementById('output');
            const startBtn = document.getElementById('startBtn');

            output.textContent = '';
            charCount = 0;
            document.getElementById('charCount').textContent = '0';
            document.getElementById('duration').textContent = '0s';
            document.getElementById('speed').textContent = '0 字/秒';

            startBtn.disabled = true;
            updateStatus('连接中...', 'streaming');
            startTime = Date.now();

            const eventSource = new EventSource('/v1/chat/completions');

            updateInterval = setInterval(updateMetrics, 100);

            eventSource.onmessage = function(event) {
                const data = JSON.parse(event.data);

                if (data.done) {
                    updateStatus('✅ 完成', 'complete');
                    eventSource.close();
                    startBtn.disabled = false;
                    clearInterval(updateInterval);
                    updateMetrics();
                } else if (data.error) {
                    updateStatus('❌ 错误: ' + data.error, 'error');
                    eventSource.close();
                    startBtn.disabled = false;
                    clearInterval(updateInterval);
                } else if (data.delta) {
                    output.textContent += data.delta;
                    charCount += data.delta.length;
                    document.getElementById('charCount').textContent = charCount;
                    updateStatus('🔄 接收中...', 'streaming');
                }
            };

            eventSource.onerror = function(err) {
                console.error('EventSource error:', err);
                updateStatus('❌ 连接错误', 'error');
                eventSource.close();
                startBtn.disabled = false;
                clearInterval(updateInterval);
            };
        }

        function clearOutput() {
            document.getElementById('output').textContent = '';
            charCount = 0;
            document.getElementById('charCount').textContent = '0';
            document.getElementById('duration').textContent = '0s';
            document.getElementById('speed').textContent = '0 字/秒';
            updateStatus('就绪', 'ready');
        }
    </script>
</body>
</html>
`
