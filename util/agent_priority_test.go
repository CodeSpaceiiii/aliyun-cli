package util

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// agentPriorityCase 描述一个多标识冲突用例。
//
// want 必须是独立、显式写明的固定枚举常量，禁止读取 knownAgentEnv 的顺序推导，
// 否则测试期望会与生产实现同源，失去回归锁定优先级的意义。
type agentPriorityCase struct {
	name string
	envs map[string]string
	want string
}

// TestDetectAgentName_PriorityMatrix 锁定多个 Agent 环境变量同时存在时的优先级。
// 每个用例同时断言 DetectAgentName 与 GetAgentUserAgentSegment，并确认段中不泄露环境变量原值。
func TestDetectAgentName_PriorityMatrix(t *testing.T) {
	cases := []agentPriorityCase{
		{
			name: "CLAUDE_CODE wins over GEMINI_CLI",
			envs: map[string]string{
				"CLAUDE_CODE": "synth-claude-code-value",
				"GEMINI_CLI":  "synth-gemini-cli-value",
			},
			want: "claude-code",
		},
		{
			name: "OPENCODE_CLIENT wins over CLINE_ACTIVE",
			envs: map[string]string{
				"OPENCODE_CLIENT": "synth-opencode-client-value",
				"CLINE_ACTIVE":    "synth-cline-active-value",
			},
			want: "opencode",
		},
		{
			name: "CODEX_SANDBOX wins over QWENWORK_BASE_URL",
			envs: map[string]string{
				"CODEX_SANDBOX":     "synth-codex-sandbox-value",
				"QWENWORK_BASE_URL": "synth-qwenwork-base-url-value",
			},
			want: "codex",
		},
		{
			name: "QODER_AGENT wins over QODER_CLI",
			envs: map[string]string{
				"QODER_AGENT": "synth-qoder-agent-value",
				"QODER_CLI":   "synth-qoder-cli-value",
			},
			want: "qoder",
		},
		{
			name: "QODER_CLI wins over QWENPAW_LOG_LEVEL",
			envs: map[string]string{
				"QODER_CLI":         "synth-qoder-cli-value",
				"QWENPAW_LOG_LEVEL": "synth-qwenpaw-log-level-value",
			},
			want: "qoder-cli",
		},
		{
			name: "TRAE_BRAND_NAME wins over HERMES_AGENT",
			envs: map[string]string{
				"TRAE_BRAND_NAME": "synth-trae-brand-name-value",
				"HERMES_AGENT":    "synth-hermes-agent-value",
			},
			want: "trae",
		},
		{
			name: "MAVIS_SESSION_TRANSFER_CLIENT wins over KIMI_AGENT_CLIENT_ID",
			envs: map[string]string{
				"MAVIS_SESSION_TRANSFER_CLIENT": "synth-mavis-session-transfer-client-value",
				"KIMI_AGENT_CLIENT_ID":          "synth-kimi-agent-client-id-value",
			},
			want: "minimax",
		},
		{
			name: "ZCODE_APP_VERSION wins over PI_CODING_AGENT",
			envs: map[string]string{
				"ZCODE_APP_VERSION": "synth-zcode-app-version-value",
				"PI_CODING_AGENT":   "synth-pi-coding-agent-value",
			},
			want: "zcode",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snapshotAndUnsetAgentEnvs(t)
			for env, value := range tc.envs {
				t.Setenv(env, value)
			}

			assert.Equal(t, tc.want, DetectAgentName())

			segment := GetAgentUserAgentSegment()
			assert.Equal(t, "Agent/"+tc.want, segment, "段必须严格为固定的 Agent/<name>")
			for env, value := range tc.envs {
				assert.False(t, strings.Contains(segment, value),
					"User-Agent 段不得泄露 %s 的原值", env)
			}
		})
	}
}

// TestDetectAgentName_PriorityMatrixSafety 锁定兜底与安全契约：
// 未知标识被忽略、专有标识优先于 AGENT、仅 AGENT 非空时名称固定为 1、AGENT 空白时无 Agent。
func TestDetectAgentName_PriorityMatrixSafety(t *testing.T) {
	cases := []agentPriorityCase{
		{
			name: "unknown identifiers are ignored",
			envs: map[string]string{
				"AW_SYNTHETIC_UNKNOWN_AGENT_MARKER": "synth-unknown-agent-value",
				"QODER_WORK_INTEGRATION_PRODUCT":    "synth-legacy-integration-value",
			},
			want: "",
		},
		{
			name: "specific env wins over AGENT proposal",
			envs: map[string]string{
				"CURSOR_AGENT": "synth-cursor-agent-value",
				"AGENT":        "synth-agent-proposal-value",
			},
			want: "cursor",
		},
		{
			name: "only AGENT uses fixed name 1",
			envs: map[string]string{
				"AGENT": "synth-agent-only-value",
			},
			want: "1",
		},
		{
			name: "blank AGENT yields no agent",
			envs: map[string]string{
				"AGENT": "   ",
			},
			want: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snapshotAndUnsetAgentEnvs(t)
			for env, value := range tc.envs {
				t.Setenv(env, value)
			}

			assert.Equal(t, tc.want, DetectAgentName())

			wantSegment := ""
			if tc.want != "" {
				wantSegment = "Agent/" + tc.want
			}
			segment := GetAgentUserAgentSegment()
			assert.Equal(t, wantSegment, segment)
			for env, value := range tc.envs {
				if value == "" {
					continue
				}
				assert.False(t, strings.Contains(segment, value),
					"User-Agent 段不得泄露 %s 的原值", env)
			}
		})
	}
}
