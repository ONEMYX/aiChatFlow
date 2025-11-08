package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// SSEWriter SSE（Server-Sent Events）流式写入器
// 这是实现流式推送的核心模块，类似 ChatGPT/DeepSeek 的实现方式
type SSEWriter struct {
	w       http.ResponseWriter
	flusher http.Flusher
	ctx     context.Context
}

// NewSSEWriter 创建 SSE 写入器
func NewSSEWriter(w http.ResponseWriter, r *http.Request) (*SSEWriter, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("streaming not supported")
	}

	// 设置 SSE 必需的响应头
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // 禁用 nginx 缓冲

	return &SSEWriter{
		w:       w,
		flusher: flusher,
		ctx:     r.Context(),
	}, nil
}

// WriteEvent 写入一个 SSE 事件
// 格式: data: {json}\n\n
func (s *SSEWriter) WriteEvent(event string, data interface{}) error {
	select {
	case <-s.ctx.Done():
		return s.ctx.Err()
	default:
	}

	// 将数据序列化为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// 写入事件名（可选）
	if event != "" {
		if _, err := fmt.Fprintf(s.w, "event: %s\n", event); err != nil {
			return err
		}
	}

	// 写入数据
	if _, err := fmt.Fprintf(s.w, "data: %s\n\n", jsonData); err != nil {
		return err
	}

	// 立即刷新缓冲区，确保数据发送到客户端
	s.flusher.Flush()

	return nil
}

// WriteData 写入纯数据（默认事件类型）
func (s *SSEWriter) WriteData(data interface{}) error {
	return s.WriteEvent("", data)
}

// WriteString 写入字符串数据
func (s *SSEWriter) WriteString(str string) error {
	select {
	case <-s.ctx.Done():
		return s.ctx.Err()
	default:
	}

	if _, err := fmt.Fprintf(s.w, "data: %s\n\n", str); err != nil {
		return err
	}

	s.flusher.Flush()
	return nil
}

// WriteDone 发送完成信号
func (s *SSEWriter) WriteDone() error {
	return s.WriteEvent("done", map[string]bool{"done": true})
}

// WriteError 发送错误信息
func (s *SSEWriter) WriteError(err error) error {
	return s.WriteEvent("error", map[string]string{"error": err.Error()})
}

// StreamResponse 流式响应的数据结构
type StreamResponse struct {
	ID        string    `json:"id,omitempty"`
	Content   string    `json:"content,omitempty"`
	Delta     string    `json:"delta,omitempty"` // 增量内容
	Done      bool      `json:"done"`
	Error     string    `json:"error,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// StreamHandler 流式处理器
// 这是一个通用的流式处理框架，可以适配不同的 AI 提供商
type StreamHandler struct {
	writer *SSEWriter
}

// NewStreamHandler 创建流式处理器
func NewStreamHandler(w http.ResponseWriter, r *http.Request) (*StreamHandler, error) {
	writer, err := NewSSEWriter(w, r)
	if err != nil {
		return nil, err
	}

	return &StreamHandler{
		writer: writer,
	}, nil
}

// SendChunk 发送一个数据块（增量内容）
func (h *StreamHandler) SendChunk(id, content string) error {
	return h.writer.WriteData(StreamResponse{
		ID:        id,
		Delta:     content,
		Done:      false,
		Timestamp: time.Now(),
	})
}

// SendComplete 发送完成信号
func (h *StreamHandler) SendComplete(id string) error {
	return h.writer.WriteData(StreamResponse{
		ID:        id,
		Done:      true,
		Timestamp: time.Now(),
	})
}

// SendError 发送错误信息
func (h *StreamHandler) SendError(err error) error {
	return h.writer.WriteData(StreamResponse{
		Error:     err.Error(),
		Done:      true,
		Timestamp: time.Now(),
	})
}

// Stream 执行流式处理
// generator 是一个生成器函数，通过 channel 逐步产生内容
func (h *StreamHandler) Stream(ctx context.Context, generator func(ctx context.Context, output chan<- string) error) error {
	output := make(chan string, 10)
	errChan := make(chan error, 1)

	// 启动生成器
	go func() {
		err := generator(ctx, output)
		fmt.Printf("[StreamHandler] Generator 完成，错误: %v\n", err)
		errChan <- err
		close(output)
		fmt.Println("[StreamHandler] Output channel 已关闭")
	}()

	// 流式发送数据
	id := fmt.Sprintf("stream-%d", time.Now().Unix())
	fmt.Printf("[StreamHandler] 开始流式发送，ID: %s\n", id)

	var generatorErr error

	for {
		select {
		case <-ctx.Done():
			fmt.Println("[StreamHandler] Context 已取消")
			return ctx.Err()

		case content, ok := <-output:
			if !ok {
				// channel 已关闭，检查是否有错误
				fmt.Println("[StreamHandler] Output channel 关闭，检查错误状态...")
				if generatorErr != nil {
					fmt.Printf("[StreamHandler] 发送错误信号: %v\n", generatorErr)
					return h.SendError(generatorErr)
				}
				fmt.Println("[StreamHandler] 发送完成信号")
				return h.SendComplete(id)
			}

			// 发送增量内容
			if err := h.SendChunk(id, content); err != nil {
				return err
			}

		case err := <-errChan:
			fmt.Printf("[StreamHandler] 从 errChan 收到: %v\n", err)
			generatorErr = err
			// 不要在这里返回，等待 output channel 关闭
			fmt.Println("[StreamHandler] Generator 已完成，等待 output channel 关闭...")
		}
	}
}
