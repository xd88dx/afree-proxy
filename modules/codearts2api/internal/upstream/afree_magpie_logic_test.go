package upstream

import "testing"

// magpie 取证原文两形态 + 误判防线（2026-12-27 集成）。
func TestIsContextOverflowError(t *testing.T) {
	hit := []error{
		&ApiError{Status: 400, Message: "Bad request,Prompt length exceeds: the prompt length 1614992 must less than the maximum input length 1044480 (InferHub.ModelArts.81001.400)"},
		&UpstreamError{Code: "InferHub.ModelArts.81001.400", Msg: "input token limit is 1048576"},
	}
	for _, err := range hit {
		if !IsContextOverflowError(err) {
			t.Errorf("expected overflow hit: %v", err)
		}
	}
	miss := []error{
		&ApiError{Status: 400, Message: "The request param is invalid (InferHub.001001005.400)"},
		&ApiError{Status: 429, Message: "TPM limit reached (InferHub.ModelArts.81111.429)"},
	}
	for _, err := range miss {
		if IsContextOverflowError(err) {
			t.Errorf("unexpected overflow hit: %v", err)
		}
	}
}

func TestIsCannedRefusal(t *testing.T) {
	if !IsCannedRefusal(CannedRefusalLine, "content_filter") {
		t.Error("whole line + content_filter must be refusal")
	}
	if !IsCannedRefusal("  "+CannedRefusalLine+"\n", "stop") {
		t.Error("whole line with whitespace must be refusal")
	}
	if IsCannedRefusal(CannedRefusalLine+"不过我可以帮你写代码。", "stop") {
		t.Error("line plus more content is the model's own words")
	}
	if IsCannedRefusal("好的，这是你要的答案。", "stop") {
		t.Error("normal answer must not be refusal")
	}
	if !CannedPrefixPossible("作为一个人工智能") || CannedPrefixPossible("好的") {
		t.Error("prefix possible判定错误")
	}
}

// magpie 2026-12-30 取证：DevEco 会话开太快的 rate exceeded 必须判 429
// 软限流（内嵌 SSE 形态此前落 502 按上游故障罚号）；裸 exceeded 的额度
// 文案不许误判。
func TestClassifySSEErrorRateExceeded(t *testing.T) {
	hit := classifySSEError("UserSessionLimitExceeded",
		"New session request rate exceeded. Please retry later")
	if hit.Status != 429 {
		t.Errorf("rate exceeded status=%d want 429", hit.Status)
	}
	if isRateExceededMessage("benefit quota exceeded for today") {
		t.Error("bare exceeded must not be rate")
	}
}
