# CodeSeek

LLM API 协议转换与模型路由代理。对外暴露 OpenAI Responses API，对内支持 Anthropic / Google Gemini / OpenAI Chat 等多种上游协议，让 Codex CLI、Claude Code 等 AI 编程工具无缝切换底层模型。

> 原项目作者：[ZhiYi-R](https://github.com/ZhiYi-R/moon-bridge) · 许可证：GPL-3.0

---

## 快速开始

```bash
# 1. 复制配置并填入 API Key
cp config.example.yml config.yml

# 2. 创建数据目录
mkdir data

# 3. 启动
go run ./cmd/codeseek -config config.yml
```

要求 Go 1.25+。

## 桌面 GUI（Windows）

```powershell
# 构建
.\build.ps1

# 使用：双击 codeseek-gui.exe，config.yml 放在同级目录即可
```

特性：
- 一键启动/停止服务
- 模型切换（DeepSeek V4 Pro / Flash）
- 服务商、模型、路由可视化查看
- API Key 管理（密码框，同步写入配置文件）
- 实时日志
- 浅色/深色主题
- 系统托盘（关闭窗口 → 最小化到托盘，右键退出）
- Codex 配置备份/恢复

## 核心能力

| 功能 | 说明 |
|------|------|
| **协议转换** | OpenAI Responses ↔ Anthropic / Google Gemini / OpenAI Chat |
| **模型路由** | `routes` 别名映射，支持 `provider/model` 直接引用 |
| **插件扩展** | `CorePluginHooks` 接口，请求预处理、响应后处理、流拦截 |
| **Web Search** | auto / enabled / disabled / injected 四种模式，支持 Tavily、Firecrawl |
| **Prompt 缓存** | explicit / automatic / hybrid 三种策略 |
| **视觉路由** | 主模型不支持图片时自动切换到视觉模型 |
| **管理 API** | `/api/v1/` 下提供运行时配置 CRUD（需启用持久化） |
| **用量统计** | 按会话聚合 token 与费用 |
| **请求跟踪** | 完整链路记录，按 session/模型/类别 组织 |

## 三种工作模式

| 模式 | 行为 |
|------|------|
| `Transform`（默认） | 接收 OpenAI Responses → 协议转换 → 转发 → 反向转换 |
| `CaptureAnthropic` | 接收 Anthropic Messages → 透明转发到上游 |
| `CaptureResponse` | 接收 OpenAI Responses → 透明转发到上游 |

## 配置结构

```yaml
mode: Transform
server:
  addr: "127.0.0.1:38440"

models:
  deepseek-v4-pro:     # 模型定义
    ...

providers:
  deepseek:            # 上游服务商
    base_url: "https://api.deepseek.com/anthropic"
    protocol: anthropic
    offers:
      - model: deepseek-v4-pro

routes:
  codeseek:          # 模型别名 → provider
    model: deepseek-v4-pro
    provider: deepseek
```

完整说明见 [docs/CONFIGURATION.md](docs/CONFIGURATION.md)。

## 客户端配置

**Codex CLI：**

```toml
# ~/.codex/config.toml
openai_base_url = "http://127.0.0.1:38440/v1"
```

```bash
codex --model codeseek
```

**Claude Code：**

```bash
claude --model codeseek --api-url http://127.0.0.1:38440 --api-key any-value
```

## HTTP API

| 端点 | 方法 | 说明 |
|------|------|------|
| `/v1/responses` | POST | OpenAI Responses API |
| `/v1/models` | GET | 模型列表 |
| `/api/v1/` | — | 管理 API（需持久化） |
| `/health` | GET | 健康检查 |

## Docker

```bash
docker build -t codeseek .
docker run -p 38440:38440 -v $(pwd)/config.yml:/config/config.yml codeseek
```

## Cloudflare Workers

```bash
wrangler secret put CODESEEK_CONFIG < config.yml
npm run build && npm run deploy
```

## 命令行

| 参数 | 说明 |
|------|------|
| `-config` | 配置文件路径 |
| `-addr` | 覆盖监听地址 |
| `-mode` | 覆盖运行模式 |
| `-print-codex-config <model>` | 生成 Codex config.toml |
| `-dump-config-schema` | 生成 JSON Schema |

## 许可证

[GPL-3.0](LICENSE)
