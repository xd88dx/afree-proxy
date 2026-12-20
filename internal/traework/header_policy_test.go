package traework

import (
	"testing"
	"time"

	twbridge "traework2api"
)

func TestApplyUpstreamWiresHeaderPolicy(t *testing.T) {
	up := twbridge.UpstreamNew()
	cfg := twbridge.ConfigDefault()
	cfg.Upstream.HeaderTimeoutSeconds = 111
	cfg.Upstream.ModelHeaderTimeoutSeconds = map[string]int{"deepseek-v4": 222, "cn:glm-5.2": 333}
	applyUpstream(up, cfg)
	if got := up.HeaderTimeoutFor("deepseek-v4"); got != 222*time.Second {
		t.Fatalf("deepseek-v4 timeout = %v, want 222s", got)
	}
	if got := up.HeaderTimeoutFor("glm-5.2"); got != 333*time.Second {
		t.Fatalf("glm-5.2 timeout = %v, want 333s", got)
	}
	if got := up.HeaderTimeoutFor("unknown-model"); got != 111*time.Second {
		t.Fatalf("default timeout = %v, want 111s", got)
	}
}
