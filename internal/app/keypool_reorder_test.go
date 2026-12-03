package app

import (
	"testing"

	"afree-proxy/internal/freepi"
	"afree-proxy/internal/other"
)

// 三平台 reorder 现在共用 keypool.HandleReorder：确认排列语义（重复索引跳过、
// 未列出的按原序补尾、越界 400）在三处一致，落盘各回各家。
func TestKeypoolReorderThreePlatforms(t *testing.T) {
	t.Run("zen", func(t *testing.T) {
		setupKeypoolZen(t)
		rec := postKeypool(t, handleZenKeysReorder, `{"order":[1,0]}`)
		if rec.Code != 200 {
			t.Fatalf("status=%d %s", rec.Code, rec.Body.String())
		}
		got := getZenConfig().Keys
		want := []string{"sk-b", "sk-a"}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("zen keys=%v want %v", got, want)
			}
		}
		rec = postKeypool(t, handleZenKeysReorder, `{"order":[9]}`)
		if rec.Code != 400 {
			t.Fatalf("out-of-range status=%d", rec.Code)
		}
	})

	t.Run("other", func(t *testing.T) {
		setupKeypoolOther(t)
		rec := postKeypool(t, handleOtherKeysReorder, `{"slug":"sub","order":[1,0]}`)
		if rec.Code != 200 {
			t.Fatalf("status=%d %s", rec.Code, rec.Body.String())
		}
		got := other.PlatformBySlug("sub").Keys
		if len(got) != 2 || got[0] != "kb" || got[1] != "ka" {
			t.Fatalf("other keys=%v", got)
		}
	})

	t.Run("freepi", func(t *testing.T) {
		setupKeypoolFreepi(t)
		rec := postKeypool(t, handleFreepiKeysReorder, `{"order":[1,0]}`)
		if rec.Code != 200 {
			t.Fatalf("status=%d %s", rec.Code, rec.Body.String())
		}
		got := freepi.Get().Keys
		if len(got) != 2 || got[0] != "jwt-b" || got[1] != "jwt-a" {
			t.Fatalf("freepi keys=%v", got)
		}
	})
}
