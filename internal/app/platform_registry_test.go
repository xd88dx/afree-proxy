package app

import (
	"testing"

	"afree-proxy/internal/platform"
)

// 静态平台注册必须完整：platformHasRoutableCredential 对未注册平台返回
// true（fail-open），漏注册会让"无启用凭据 = 整平台退出路由"的闸失效。
func TestStaticPlatformRegistryComplete(t *testing.T) {
	want := []string{
		platform.KindCline,
		platform.KindWorkBuddy,
		platform.KindZen,
		platform.KindFreepi,
		platform.KindTraework,
		platform.KindXhxwork,
		platform.KindLoomy,
	}
	for _, k := range want {
		if platformRegistry.Lookup(k) == nil {
			t.Errorf("platform %q not registered", k)
		}
	}
}
