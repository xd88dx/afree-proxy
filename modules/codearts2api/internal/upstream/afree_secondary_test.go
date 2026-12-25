package upstream

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestClassifyBusinessCodesBoundary(t *testing.T) {
	if ClassifyError("TM.00001050 credit exhausted") != ErrKindCreditExhausted {
		t.Fatal("credit")
	}
	if ClassifyError("TM.000010051 no permission") != ErrKindTenantDenied {
		t.Fatal("tenant must not hit credit")
	}
	if ClassifyError("TM.00000001 busy") != ErrKindGatewayBusy {
		t.Fatal("busy")
	}
	if ClassifyError("InferHub.4004.200 benefit not found") != ErrKindBenefitMissing {
		t.Fatal("benefit")
	}
	if ClassifyError("bili_resign_unavailable APIG.0301") != ErrKindProxyResignRefusal {
		t.Fatal("resign")
	}
	if IsProxyResignRefusal("APIG.0301 SignatureDoesNotMatch") {
		t.Fatal("must not hit on quoted codes")
	}
}

func TestIdentityFromRefreshToken(t *testing.T) {
	mk := func(prof map[string]any) string {
		raw, _ := json.Marshal(prof)
		claims, _ := json.Marshal(map[string]any{"user_profile": base64.StdEncoding.EncodeToString(raw)})
		return "h." + base64.RawURLEncoding.EncodeToString(claims) + ".s"
	}
	if got := IdentityFromRefreshToken(mk(map[string]any{"account_name": "alice", "principal_urn": "iam::1:user:alice", "principal_is_root_user": true})); got != "alice" {
		t.Fatal(got)
	}
	if got := IdentityFromRefreshToken(mk(map[string]any{"account_name": "corp", "principal_urn": "iam::1:user:bob"})); got != "bob@corp" {
		t.Fatal(got)
	}
	if IdentityFromRefreshToken("not-a-jwt") != "" {
		t.Fatal("must not fabricate")
	}
}

func TestEffortAndBodyDefaults(t *testing.T) {
	body := chatBodyV2("chat1", []ChatMessage{{Role: "user", Content: "hello"}}, "glm-5.3", ChatOptions{ReasoningEffort: "off"})
	if body["enable_thinking"] != false || body["user_prompt"] != "hello" || body["max_tokens"] != DefaultMaxOutput {
		t.Fatalf("%v", body)
	}
	mt := 999999
	body = chatBodyV2("", []ChatMessage{{Role: "user", Content: "x"}}, "glm-5.3", ChatOptions{MaxTokens: &mt})
	if body["max_tokens"] != MaxOutputCap {
		t.Fatal(body["max_tokens"])
	}
	if !AcceptsImage("deepseek-v4.1-flash") || AcceptsImage("glm-5.3") || !IsVisionModel("Qwen3-VL-235B") {
		t.Fatal("image capability")
	}
	if HasVisibleText("\u200b\u2060") || !HasVisibleText(" x ") {
		t.Fatal("visible text")
	}
	if ContextWindowFor("unknown-model") != FallbackContextWindow {
		t.Fatal("fallback window")
	}
	_ = strings.Contains
}
