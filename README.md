# Eino 主子 Agent 最小示例

这是一个基于 `CloudWeGo Eino` 的最小可运行示例：

- 1 个主 Agent：负责理解用户问题并决定是否委派
- 2 个子 Agent：
  - `writer-agent`：负责文案、总结、改写、翻译
  - `coder-agent`：负责代码、脚本、技术解释
- 命令行流式输出
- OpenAI-compatible 模型接入

## 目录结构

```text
.
├── cmd/chat/main.go
├── internal/agents/factory.go
├── internal/config/config.go
├── internal/model/openai.go
├── .env.example
├── go.mod
└── README.md
```

## 环境要求

- Go 1.22+
- 一个 OpenAI-compatible 接口

## 配置

先设置环境变量，或者直接在项目根目录放一个 `.env` 文件。

环境变量方式：

```bash
export OPENAI_API_KEY="your_api_key"
export OPENAI_MODEL="gpt-4o-mini"
export OPENAI_BASE_URL=""
```

如果你用的是兼容 OpenAI 的第三方网关，只需要把 `OPENAI_BASE_URL` 改成对应地址。

`.env` 方式：

```env
OPENAI_API_KEY=your_api_key
OPENAI_MODEL=deepseek-v4-flash
OPENAI_BASE_URL=https://api.deepseek.com
```

## 安装依赖

```bash
go mod tidy
```

## 运行

交互模式：

```bash
go run ./cmd/chat
```

单次提问：

```bash
go run ./cmd/chat -q "帮我写一段介绍 Eino 主子 agent 的说明"
```

退出交互：

```text
/exit
```

## 预期效果

主 Agent 会根据问题选择：

- 直接回答
- 或把任务交给 `writer-agent`
- 或把任务交给 `coder-agent`

比如：

- `帮我把这段话润色一下`
- `写一个 Go 的 HTTP 服务示例`
- `解释一下 Eino DeepAgent 是怎么做子任务委派的`

## 说明

这个项目故意保持最小化，只解决“用 Eino 快速搭一个主子 agent 系统并跑起来”。
如果你后面想把它扩展成：

- Web 接口
- 对话记忆
- 中断恢复
- 工具调用
- Redis / 数据库

我可以继续在这个基础上直接往下加。
