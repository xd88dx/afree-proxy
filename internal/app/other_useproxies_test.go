package app

import (
	"path/filepath"
	"testing"

	"afree-proxy/internal/other"
)

// 2026-12-13 审计：otherCloneConfig 此前返回空 Config，任何经它落盘的 other.Set
// （增删改子平台 / key）都把「Other 不走池」静默复位成缺省走池。
func TestOtherCloneConfigKeepsUseProxies(t *testing.T) {
	prevOther, prevOtherPath := other.Get(), other.ConfigPath
	t.Cleanup(func() { other.Set(prevOther); other.ConfigPath = prevOtherPath })
	other.ConfigPath = filepath.Join(t.TempDir(), "other-config.json")
	off := false
	other.Set(&other.Config{UseProxies: &off})

	_, next := otherCloneConfig()
	if next.UseProxies == nil || *next.UseProxies {
		t.Fatalf("克隆丢了走池开关：got %v", next.UseProxies)
	}
	other.Set(next)
	if v := other.Get().UseProxies; v == nil || *v {
		t.Fatal("other.Set(克隆产物) 后走池开关被复位为走池")
	}
}
