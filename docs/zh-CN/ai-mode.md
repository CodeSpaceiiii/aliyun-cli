# AI Mode 能力总览

AI Mode 是阿里云 CLI 面向 AI Agent 的全局或单命令行为集合，影响请求 User-Agent、Help、错误输出、旧版 OpenAPI 参数校验、内置 OSS 交互、插件环境变量和遥测。AI Mode 不代表写操作授权，也不会绕过安全策略。

## 开启与关闭

```sh
# 全局开启、关闭、查看
aliyun configure ai-mode enable
aliyun configure ai-mode disable
aliyun configure ai-mode show

# 仅本次命令开启或关闭
aliyun ecs describe-instances --cli-ai-mode
aliyun ecs describe-instances --no-cli-ai-mode

# 通过环境变量控制
export ALIBABA_CLOUD_CLI_AI_MODE=1
export ALIBABA_CLOUD_CLI_AI_MODE=0
```

生效优先级从高到低：

1. `--no-cli-ai-mode`
2. `--cli-ai-mode`
3. 环境变量 `ALIBABA_CLOUD_CLI_AI_MODE`（`1`/`true` 开启，`0`/`false` 关闭）
4. 自动 Agent 探测（受 `ALIBABA_CLOUD_CLI_AGENT_INTEGRATION` 控制）
5. 已保存的 `ai-mode.json`

`--no-cli-ai-mode` 与 `--cli-ai-mode` 同时出现时，关闭优先。环境变量为空或非法值时不视为显式关闭，会继续使用 Agent 探测或保存配置。

检测到已知 Agent 环境时，进程内 OpenAPI 命令会自动启用面向 Agent 的优化。`ALIBABA_CLOUD_CLI_AGENT_INTEGRATION` 支持 `disabled`、`all`、`ai-mode` 以及逗号分隔的白名单（如 `ai-mode,user-agent`）；未设置时启用默认集成。设置 `disabled` 可关闭自动探测带来的 AI Mode，但不会覆盖 `aliyun configure ai-mode enable`，也不阻止显式 `--cli-ai-mode`。

## 配置文件

默认路径为 `~/.aliyun/ai-mode.json`，可通过全局 `--config-path` 指向其他配置目录。

```json
{
  "enabled": true,
  "user_agent": "MyAgent/1.0",
  "ossutil": {
    "example_key": "example_value"
  }
}
```

| 字段 | 说明 |
| --- | --- |
| `enabled` | 是否全局开启 AI Mode |
| `user_agent` | 追加在 `AlibabaCloud-AIMode/enabled` 之后的自定义 UA 段 |
| `ossutil` | 通过 `configure ai-mode set-ossutil` 保存、透传给 ossutil 的扩展 JSON |

## 配置命令

```text
aliyun configure ai-mode [show|enable|disable|set-user-agent|reset-user-agent|set-ossutil|reset-ossutil]
```

- `show`：输出当前**已保存**的配置、有效 UA 段和请求 UA 后缀；不反映单命令 Flag、环境变量或 Agent 自动探测带来的动态开启。
- `set-user-agent --user-agent <value>`：设置自定义 UA 段。
- `set-ossutil --ossutil '<json>'`：保存任意 JSON 到 `ossutil`。
- `reset-user-agent` / `reset-ossutil`：清除对应字段。

## 支持的特性

| 能力 | 行为 |
| --- | --- |
| User-Agent | 请求追加 `AlibabaCloud-AIMode/enabled`，可再追加自定义 UA 段；自定义段只保留可打印 ASCII，最长 256 字节 |
| Agent 标识 | 检测到已知 Agent 时追加 `Agent/<name>`，该标识独立于 AI Mode 开关 |
| 紧凑 Help | 默认使用 100 逻辑行预算、隐藏废弃 API、减少描述、输出紧凑 JSON；支持 `--help-search` 与 `--help-all` |
| 结构化错误 | AI Mode 下将错误归一化为 `schemaVersion: "v1"` 的 JSON 信封，包含 `message`、`error_code`、`did_you_mean`、`recovery` 等字段；一般退出码为 `2`，带 CLI 提示为 `3`，配置/OSS 适配错误为 `1`，成功输出不会被自动 JSON 化 |
| 旧版参数校验 | 对旧版 PascalCase 命令增加 metadata 约束校验和文档必填参数校验 |
| 内置 OSS | 结构化错误、`ConfirmationRequired` 非交互确认、安全策略检查；AI Mode 不是写操作授权，`oss cat` 始终保持原始字节输出 |
| 插件与扩展 | 向插件注入 `ALIBABA_CLOUD_CLI_AI_MODE` 和 `ALIBABA_CLOUD_CLI_AI_USER_AGENT`；向 ossutil 注入 `cli_ai_mode`、`cli_ai_user_agent`、`cli_ai_ossutil`；cms2 注入 `ALIBABA_CLOUD_CMS_AI_USER_AGENT`；部分扩展在未设置 `ALIBABA_CLOUD_USER_AGENT` 时注入配置中的 `user_agent` |
| 遥测 | 记录 `ai_mode_enabled` 和 `agent_name`，不包含凭据 |
| 终端颜色 | AI Mode 下关闭 ANSI 颜色输出 |

## 不受影响的行为

- AI Mode 不会自动把成功输出转换为 JSON。
- AI Mode 不会启用或放宽安全策略。
- AI Mode 不代表写操作授权；OSS 写操作仍需确认或使用命令已有的强制选项。
- 非 AI Mode 的人类可读输出、既有错误格式和退出码保持不变。
- 外部插件保留自身的错误契约。

## 相关文档

- [命令、输出与自动化](./usage.md)
- [MCP 代理、OpenTelemetry 与机器可读接口](./integrations.md)
- [内置 OSS 自动化](./oss.md)
- [遥测数据采集](./telemetry.md)