# AI Mode capabilities

AI Mode is a global or per-command behavior set for AI agents. It affects request User-Agent values, Help, error output, legacy OpenAPI parameter validation, built-in OSS interaction, plugin environment variables, and telemetry. AI Mode is not authorization for writes and does not bypass safety policy.

## Enable and disable

```sh
# Global enable, disable, and inspect
aliyun configure ai-mode enable
aliyun configure ai-mode disable
aliyun configure ai-mode show

# Per-command override
aliyun ecs describe-instances --cli-ai-mode
aliyun ecs describe-instances --no-cli-ai-mode

# Environment override
export ALIBABA_CLOUD_CLI_AI_MODE=1
export ALIBABA_CLOUD_CLI_AI_MODE=0
```

Resolution order, highest first:

1. `--no-cli-ai-mode`
2. `--cli-ai-mode`
3. `ALIBABA_CLOUD_CLI_AI_MODE` (`1`/`true` enables, `0`/`false` disables)
4. Automatic Agent detection, controlled by `ALIBABA_CLOUD_CLI_AGENT_INTEGRATION`
5. The saved `ai-mode.json`

When both `--no-cli-ai-mode` and `--cli-ai-mode` are present, opt-out wins. An empty or invalid environment value is not an explicit opt-out; automatic Agent detection or the saved configuration still applies.

When a supported Agent environment is detected, in-process OpenAPI commands automatically enable agent-oriented optimizations. `ALIBABA_CLOUD_CLI_AGENT_INTEGRATION` accepts `disabled`, `all`, `ai-mode`, and comma-separated allowlists such as `ai-mode,user-agent`; an unset value enables the default integrations. Setting `disabled` disables automatic Agent-triggered AI Mode. This does not override `aliyun configure ai-mode enable` and does not block an explicit `--cli-ai-mode`.

## Configuration file

The default path is `~/.aliyun/ai-mode.json`. The global `--config-path` flag selects another configuration directory.

```json
{
  "enabled": true,
  "user_agent": "MyAgent/1.0",
  "ossutil": {
    "example_key": "example_value"
  }
}
```

| Field | Meaning |
| --- | --- |
| `enabled` | Whether AI Mode is globally enabled |
| `user_agent` | Custom UA segment appended after `AlibabaCloud-AIMode/enabled` |
| `ossutil` | Extra JSON saved by `configure ai-mode set-ossutil` and passed to ossutil |

## Configuration commands

```text
aliyun configure ai-mode [show|enable|disable|set-user-agent|reset-user-agent|set-ossutil|reset-ossutil]
```

- `show`: print the currently **saved** configuration, effective UA segment, and request UA suffix; it does not reflect per-command flags, environment overrides, or automatic Agent detection.
- `set-user-agent --user-agent <value>`: set the custom UA segment.
- `set-ossutil --ossutil '<json>'`: save arbitrary JSON in `ossutil`.
- `reset-user-agent` / `reset-ossutil`: clear the corresponding field.

## Supported behaviors

| Capability | Behavior |
| --- | --- |
| User-Agent | Appends `AlibabaCloud-AIMode/enabled`, optionally followed by a custom UA segment; the custom segment keeps printable ASCII only and is capped at 256 bytes |
| Agent identity | Appends `Agent/<name>` when a known Agent is detected; this segment is independent of the AI Mode switch |
| Compact Help | Uses a 100-logical-line default budget, hides deprecated APIs, reduces descriptions, and emits compact JSON; `--help-search` and `--help-all` remain available |
| Structured errors | Normalizes errors into a JSON envelope with `schemaVersion: "v1"`, including `message`, `error_code`, `did_you_mean`, and `recovery`; the usual exit status is `2`, `3` with a CLI tip, and `1` for configuration/OSS adaptation errors; successful output is never converted to JSON automatically |
| Legacy validation | Adds metadata constraint and documented-required parameter validation for legacy PascalCase commands |
| Built-in OSS | Structured errors, non-interactive `ConfirmationRequired`, and safety-policy checks; AI Mode is not write authorization, and `oss cat` always keeps raw bytes |
| Plugins and extensions | Injects `ALIBABA_CLOUD_CLI_AI_MODE` and `ALIBABA_CLOUD_CLI_AI_USER_AGENT` into plugins, `cli_ai_mode`, `cli_ai_user_agent`, and `cli_ai_ossutil` into ossutil, and `ALIBABA_CLOUD_CMS_AI_USER_AGENT` into cms2; some extensions also receive the configured `user_agent` when `ALIBABA_CLOUD_USER_AGENT` is unset |
| Telemetry | Records `ai_mode_enabled` and `agent_name`; credentials are never included |
| Terminal color | Disables ANSI color output in AI Mode |

## Behaviors that do not change

- AI Mode does not convert all successful output to JSON.
- AI Mode does not enable or relax safety policy.
- AI Mode is not authorization for writes; OSS writes still require confirmation or the command's existing force option.
- Human-readable output, existing error formats, and exit statuses outside AI Mode are unchanged.
- External plugins keep their own error contracts.

## Related documentation

- [Commands, output, and automation](./usage.md)
- [MCP proxy, OpenTelemetry, and machine-readable interfaces](./integrations.md)
- [Built-in OSS automation](./oss.md)
- [Telemetry data collection](./telemetry.md)