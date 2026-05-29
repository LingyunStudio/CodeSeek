# CodeSeek

让 Codex CLI 使用 DeepSeek 模型。基于 Moon Bridge 的协议转换代理，带原生 Windows 桌面 GUI。

> 原项目：[ZhiYi-R/moon-bridge](https://github.com/ZhiYi-R/moon-bridge) · 许可证：GPL-3.0

---

## 快速开始

### Windows 用户（推荐）

1. 下载 `CodeSeek-Setup-1.0.0.exe`，双击安装
2. 启动 CodeSeek → 填入 DeepSeek API Key → 保存
3. 点 "启动服务" → 自动配置 Codex
4. 打开 Codex CLI，模型列表里就能看到 DeepSeek 了

### 开发者 / CLI

```bash
cp config.example.yml config.yml
# 编辑 config.yml，填入 API Key
mkdir data
go run ./cmd/codeseek -config config.yml
```

要求 Go 1.25+。

## 桌面 GUI 特性

- 一键启动 / 停止服务，自动备份和恢复 Codex 配置
- 模型切换（DeepSeek V4 Pro / Flash）
- Provider、Model、Route 可视化查看
- API Key 管理（密码框，自动同步到配置文件）
- 实时运行日志
- 浅色 / 深色主题切换
- 系统托盘：关闭窗口最小化到托盘，右键退出
- Codex 配置异常恢复（崩溃场景）

### 构建 GUI

```powershell
.\build.ps1          # 构建 codeseek-gui.exe
.\package.ps1        # 打包安装程序（需 Inno Setup）
```

## 工作原理

```
Codex CLI (OpenAI Responses API)
    │
    ▼
CodeSeek (127.0.0.1:38440)   ← 桌面 GUI 管理
    │ 协议转换 + 模型路由
    ▼
DeepSeek API (Anthropic Messages 兼容)
```

GUI 启动服务时自动：
1. 备份 Codex 原始配置 → `~/.codex/config.toml.codeseek.bak`
2. 注入 `openai_base_url` + `model_catalog_json` 到 Codex 配置
3. 写入 `models_catalog.json`（含 DeepSeek V4 Pro / Flash）
4. 停止服务时自动恢复原始配置

## 配置示例

```yaml
mode: Transform
server:
  addr: "127.0.0.1:38440"

models:
  deepseek-v4-pro:
    context_window: 1000000
    max_output_tokens: 384000
    extensions:
      deepseek_v4:
        enabled: true

providers:
  deepseek:
    base_url: "https://api.deepseek.com/anthropic"
    api_key: "你的 API Key"
    protocol: anthropic
    offers:
      - model: deepseek-v4-pro

routes:
  codeseek:
    model: deepseek-v4-pro
    provider: deepseek
```

完整说明见 [docs/CONFIGURATION.md](docs/CONFIGURATION.md)。

## CLI 参数

| 参数 | 说明 |
|------|------|
| `-config` | 配置文件路径 |
| `-addr` | 覆盖监听地址 |
| `-mode` | 覆盖运行模式 |
| `-print-codex-config <model>` | 生成 Codex config.toml |

## Docker

```bash
docker build -t codeseek .
docker run -p 38440:38440 -v $(pwd)/config.yml:/config/config.yml codeseek
```

## 许可证

[GPL-3.0](LICENSE)
