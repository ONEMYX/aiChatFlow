// stream/sse.go 核心实现解析

/*
流式推送的核心原理
==================

1. SSE (Server-Sent Events) 协议
   - 基于 HTTP 的单向推送协议
   - Content-Type: text/event-stream
   - 数据格式: "data: {content}\n\n"

2. 关键技术点

   a) 响应头设置
      Content-Type: text/event-stream    # SSE 协议标识
      Cache-Control: no-cache            # 禁用缓存
      Connection: keep-alive             # 保持连接
      X-Accel-Buffering: no             # 禁用 nginx 缓冲

   b) 即时刷新
      每次写入后调用 Flusher.Flush()
      这是实现"渐进式"输出的关键
      不刷新的话数据会被缓冲，失去流式效果

   c) 上下文控制
      监听 ctx.Done() 处理客户端断开
      避免资源泄露

3. 实现流程

   Client                Server                    AI Provider
     |                     |                             |
     |--- HTTP Request --->|                             |
     |                     |--- 创建 SSE 连接 -------->  |
     |                     |                             |
     |                     |--- 请求 AI 生成 ----------->|
     |                     |                             |
     |                     |<--- chunk 1 ----------------|
     |<-- data: chunk1 ----|                             |
     |                     |                             |
     |                     |<--- chunk 2 ----------------|
     |<-- data: chunk2 ----|                             |
     |                     |                             |
     |                     |<--- EOF --------------------|
     |<-- data: done ------|                             |
     |                     |                             |

4. 与 WebSocket 的对比

   SSE:
   + 实现简单，浏览器原生支持 EventSource
   + 自动重连
   + HTTP/1.1 兼容性好
   - 单向通信（服务器 -> 客户端）

   WebSocket:
   + 双向通信
   + 二进制数据支持
   - 需要额外协议升级
   - 实现复杂

   对于 AI 对话这种场景，SSE 完全够用

5. 生产环境注意事项

   a) 超时控制
      设置合理的 context timeout
      避免长时间占用连接

   b) 错误处理
      网络断开、AI 服务异常等
      优雅降级

   c) 并发控制
      限制同时进行的流式连接数
      防止资源耗尽

   d) 反向代理配置
      Nginx: proxy_buffering off;
      确保不被中间层缓冲

6. channel 使用模式

   generator(output chan<- string)
      |
      ├─> 异步生成内容
      ├─> 发送到 channel
      └─> 关闭 channel 表示结束

   handler
      ├─> 监听 channel
      ├─> 写入 SSE 响应
      └─> 刷新缓冲区

   这种模式解耦了"数据生成"和"数据发送"
   符合 Go 的并发哲学："通过通信来共享内存"

7. 实际应用示例

   OpenAI 的流式响应格式:
   data: {"choices":[{"delta":{"content":"你"}}]}

   data: {"choices":[{"delta":{"content":"好"}}]}

   data: {"choices":[{"delta":{"content":"！"}}]}

   data: [DONE]

   我们的实现可以轻松适配这种格式
*/

package stream

// 核心数据结构见 sse.go
