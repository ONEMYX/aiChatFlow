# 贡献指南

感谢你考虑为 AI Chat Flow 做贡献！

## 如何贡献

### 报告 Bug

如果你发现了 bug，请：

1. 检查 [Issues](https://github.com/ONEMYX/aiChatFlow/issues) 确认问题是否已被报告
2. 如果没有，创建一个新的 Issue，包含：
   - 清晰的标题和描述
   - 重现步骤
   - 预期行为和实际行为
   - 环境信息（Go 版本、操作系统等）
   - 如果可能，提供最小复现代码

### 提交功能请求

1. 在 Issues 中搜索类似的功能请求
2. 创建新 Issue，描述：
   - 功能的用途和价值
   - 建议的实现方式
   - 可能的替代方案

### 提交代码

1. **Fork 仓库**

2. **创建分支**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **编写代码**
   - 遵循项目的代码风格
   - 添加必要的测试
   - 更新相关文档

4. **提交更改**
   ```bash
   git commit -m "feat: add amazing feature"
   ```

   提交信息格式：
   - `feat:` 新功能
   - `fix:` 修复 bug
   - `docs:` 文档更新
   - `refactor:` 代码重构
   - `test:` 添加测试
   - `chore:` 构建/工具更改

5. **推送到 Fork**
   ```bash
   git push origin feature/your-feature-name
   ```

6. **创建 Pull Request**
   - 清楚描述你的更改
   - 引用相关的 Issues
   - 确保 CI 通过

## 代码规范

### Go 代码风格

- 使用 `gofmt` 格式化代码
- 遵循 [Effective Go](https://go.dev/doc/effective_go) 指南
- 添加必要的注释
- 导出的函数/类型必须有文档注释

### 示例

```go
// Provider 定义了 AI 提供商的统一接口
// 所有 AI 服务提供商都应实现此接口
type Provider interface {
    // ChatStream 发送流式聊天请求
    ChatStream(ctx context.Context, req ChatRequest, callback StreamCallback) error

    // Name 返回提供商名称
    Name() string
}
```

## 开发环境

### 前置要求

- Go 1.21 或更高版本
- Git

### 设置

```bash
# 克隆你的 fork
git clone https://github.com/your-username/aiChatFlow.git
cd aiChatFlow

# 添加上游仓库
git remote add upstream https://github.com/ONEMYX/aiChatFlow.git

# 安装依赖
go mod download

# 运行测试
go test ./...
```

## 测试

在提交 PR 前，确保：

```bash
# 运行所有测试
go test ./...

# 检查代码格式
gofmt -l .

# 运行代码检查（如果有）
golangci-lint run
```

## 行为准则

- 尊重所有贡献者
- 保持友好和建设性的交流
- 接受建设性批评

## 问题？

如有任何问题，欢迎在 Issues 中提出或发送邮件。

---

再次感谢你的贡献！ 🎉
