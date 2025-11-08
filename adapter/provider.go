package adapter

import (
	"context"
)

// Message 消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// AIProvider AI 提供商接口
// 所有 AI 服务商都需要实现这个接口
type AIProvider interface {
	// ChatStream 流式对话
	// output channel 用于逐步输出生成的内容
	ChatStream(ctx context.Context, req ChatRequest, output chan<- string) error

	// Name 返回提供商名称
	Name() string
}

// ProviderFactory 提供商工厂
type ProviderFactory struct {
	providers map[string]AIProvider
}

// NewProviderFactory 创建提供商工厂
func NewProviderFactory() *ProviderFactory {
	return &ProviderFactory{
		providers: make(map[string]AIProvider),
	}
}

// Register 注册提供商
func (f *ProviderFactory) Register(name string, provider AIProvider) {
	f.providers[name] = provider
}

// Get 获取提供商
func (f *ProviderFactory) Get(name string) (AIProvider, bool) {
	provider, ok := f.providers[name]
	return provider, ok
}

// --- 以下是伪代码示例，展示如何实现具体的提供商 ---

/*
// OpenAIProvider OpenAI 提供商示例（伪代码）
type OpenAIProvider struct {
	apiKey  string
	baseURL string
}

func (p *OpenAIProvider) Name() string {
	return "openai"
}

func (p *OpenAIProvider) ChatStream(ctx context.Context, req ChatRequest, output chan<- string) error {
	// 伪代码：
	// 1. 创建 HTTP 请求到 OpenAI API
	// 2. 设置 stream=true
	// 3. 读取响应流
	// 4. 解析 SSE 事件
	// 5. 将增量内容发送到 output channel

	// 示例实现：
	// client := openai.NewClient(p.apiKey)
	// stream, err := client.CreateChatCompletionStream(ctx, ...)
	// for {
	//     response, err := stream.Recv()
	//     if err == io.EOF {
	//         return nil
	//     }
	//     output <- response.Choices[0].Delta.Content
	// }

	return nil
}

// DeepSeekProvider DeepSeek 提供商示例（伪代码）
type DeepSeekProvider struct {
	apiKey string
}

func (p *DeepSeekProvider) Name() string {
	return "deepseek"
}

func (p *DeepSeekProvider) ChatStream(ctx context.Context, req ChatRequest, output chan<- string) error {
	// 伪代码：DeepSeek 使用 OpenAI 兼容 API
	// 实现方式类似 OpenAIProvider，只需修改 baseURL
	// baseURL: "https://api.deepseek.com/v1"

	return nil
}
*/
