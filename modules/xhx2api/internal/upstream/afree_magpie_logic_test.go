package upstream

import "testing"

// magpie 取证原文（2026-12-27 集成）：100041 内容拒绝、200113 短时限流。
func TestClassifyPolicyRefusal(t *testing.T) {
	body := `{"error":{"code":100041,"message":"Inappropriate input/output rejected for security reasons","param":null,"type":"invalid_request_error"},"raccoon_request_id":"x"}`
	if got := Classify(400, body); got != ErrPolicyRefusal {
		t.Fatalf("Classify 100041 = %v, want ErrPolicyRefusal", got)
	}
	if got := classifyErrorText(body); got != ErrPolicyRefusal {
		t.Fatalf("classifyErrorText 100041 = %v, want ErrPolicyRefusal", got)
	}
	// 双命中才算：只有 code 或只有措辞不判拒绝。
	if got := Classify(400, `{"error":{"code":100041,"message":"other"}}`); got == ErrPolicyRefusal {
		t.Fatal("code alone must not be policy refusal")
	}
	if got := Classify(400, `{"error":{"code":4001,"message":"Inappropriate input/output"}}`); got == ErrPolicyRefusal {
		t.Fatal("words alone must not be policy refusal")
	}
}

func TestClassifySoftRateStreamForms(t *testing.T) {
	for _, raw := range []string{
		`{"code":200113,"message":"商汤小浣熊: 短时间内使用量较高，请稍后再试 [200113] (HTTP 429)","type":"rate_limit_error"}`,
		`{"code":200113,"message":"短时间内使用量较高，请稍后再试"}`,
		`{"error":{"code":"user_model_rate_limited","message":"slow down"}}`,
	} {
		if got := classifyErrorText(raw); got != ErrSoftRate {
			t.Errorf("classifyErrorText(%s) = %v, want ErrSoftRate", raw, got)
		}
	}
}
