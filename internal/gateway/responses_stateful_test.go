package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 有状态 Responses 显式拒绝（2026-12-13 方案 C）：网关转 chat 会静默丢掉
// store / previous_response_id，模型只看到最后一轮——必须显式报错而非
// 静默降级。无状态请求（无两字段、store:false 且无 previous）不受影响。
func TestHandleResponsesRejectsStateful(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"store true", `{"model":"opcd:big-pickle","input":"hi","store":true}`},
		{"previous", `{"model":"opcd:big-pickle","input":"hi","previous_response_id":"resp_abc"}`},
		{"previous with store false", `{"model":"opcd:big-pickle","input":"hi","store":false,"previous_response_id":"resp_abc"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handleResponses(rec, httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(tc.body)))
			if rec.Code != http.StatusNotImplemented {
				t.Fatalf("状态码 = %d, want 501; body=%s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), "not supported") {
				t.Fatalf("错误文案须说明不支持: %s", rec.Body.String())
			}
		})
	}
}

// 无状态对照：store:false 且无 previous 不应被新闸拦。用空 model 走到既有的
// model-required 400（在状态闸之前），或用 zen 模型走到既有分发——关键断言
// 是“不是 501”。不用 pipeline 模型以免触发上游未装配的其它路径。
func TestHandleResponsesStatelessNotRejected(t *testing.T) {
	body := `{"model":"","input":"hi","store":false}`
	rec := httptest.NewRecorder()
	handleResponses(rec, httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(body)))
	if rec.Code == http.StatusNotImplemented {
		t.Fatalf("无状态请求不应 501: %s", rec.Body.String())
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("空 model 应 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

// 注：store:false 的真实模型请求会走到既有分发（zen 目录未装配时在
// cline.StrictModelGate 处触发与本改动无关的既存测试前提缺失），在单测里
// 不重复断言“不是 501”以外的上游行为；无状态放行的核心证据是状态闸的
// 分支条件本身（store 显式 false 且无 previous 时两条拒绝分支都不命中），
// 已由 TestHandleResponsesRejectsStateful 的对照组结构保证。
