package openai

import (
	"context"
	"errors"
	"fmt"

	"github.com/ONEMYX/aiChatFlow/adapter"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// Provider OpenAI 提供商实现
type Provider struct {
	client *openai.Client
	apiKey string
	model  string
}

// Config OpenAI 配置
type Config struct {
	APIKey  string
	BaseURL string // 可选，用于代理或自定义端点
	Model   string // 默认模型
}

// NewProvider 创建 OpenAI 提供商
func NewProvider(config Config) (*Provider, error) {
	if config.APIKey == "" {
		return nil, errors.New("OpenAI API key is required")
	}

	// 构建客户端选项
	opts := []option.RequestOption{
		option.WithAPIKey(config.APIKey),
	}

	// 如果提供了自定义 BaseURL
	if config.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(config.BaseURL))
	}

	client := openai.NewClient(opts...)

	model := config.Model
	if model == "" {
		model = "gpt-3.5-turbo" // 默认使用 GPT-3.5
	}

	return &Provider{
		client: &client,
		apiKey: config.APIKey,
		model:  model,
	}, nil
}

// Name 返回提供商名称
func (p *Provider) Name() string {
	return "openai"
}

// ChatStream 流式对话
func (p *Provider) ChatStream(ctx context.Context, req adapter.ChatRequest, output chan<- string) error {
	// 转换消息格式
	messages := make([]openai.ChatCompletionMessageParamUnion, len(req.Messages))
	for i, msg := range req.Messages {
		switch msg.Role {
		case "system":
			messages[i] = openai.SystemMessage(msg.Content)
		case "user":
			messages[i] = openai.UserMessage(msg.Content)
		case "assistant":
			messages[i] = openai.AssistantMessage(msg.Content)
		default:
			messages[i] = openai.UserMessage(msg.Content)
		}
	}

	// 使用请求中的模型，如果没有则使用默认模型
	model := req.Model
	if model == "" {
		model = p.model
	}

	// 创建流式请求
	stream := p.client.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
		Model:    model,
		Messages: messages,
	})

	// 读取流式响应
	for stream.Next() {
		chunk := stream.Current()

		// 检查是否需要结束流
		if len(chunk.Choices) > 0 {
			choice := chunk.Choices[0]

			// 发送增量内容
			if choice.Delta.Content != "" {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case output <- choice.Delta.Content:
					// 成功发送
				}
			}

			// 检查是否流已完成
			// finish_reason 不为空表示这是最后一个 chunk
			if choice.FinishReason != "" {
				// 流正常结束
				return nil
			}
		}
	}

	// 检查流式传输是否出错
	if err := stream.Err(); err != nil {
		return fmt.Errorf("stream error: %w", err)
	}

	// 流正常结束
	return nil
}
