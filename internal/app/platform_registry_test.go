package app

import (
	"testing"

	"afree-proxy/internal/blacklist"
	"afree-proxy/internal/gateway"
	"afree-proxy/internal/other"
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
		platform.KindOther,
	}
	for _, k := range want {
		p := platformRegistry.Lookup(k)
		if p == nil {
			t.Errorf("platform %q not registered", k)
			continue
		}
		if _, ok := p.(platform.Catalog); !ok {
			t.Errorf("platform %q does not implement platform.Catalog", k)
		}
		d, ok := p.(*platform.Descriptor)
		if !ok {
			t.Errorf("platform %q is not a Descriptor", k)
			continue
		}
		if d.LabelTxt == "" {
			t.Errorf("platform %q has empty label", k)
		}
		if k != platform.KindOther && len(d.Prefixes) == 0 {
			t.Errorf("platform %q declares no model prefixes", k)
		}
	}
}

// 平台描述符与共享层口径一致性：别名/封禁白名单必须与注册表同源，新增平台
// 只改描述符即可同时生效。
func TestPlatformDescriptorCapabilityCoherence(t *testing.T) {
	if !gateway.ComboPlatformValidForTest("cline") || !gateway.ComboPlatformValidForTest("workbuddy") {
		t.Fatal("cline/workbuddy must be valid combo targets")
	}
	if gateway.ComboPlatformValidForTest("other") {
		t.Fatal("other must not be a combo target")
	}
	for _, k := range []string{platform.KindCline, platform.KindZen, platform.KindWorkBuddy,
		platform.KindFreepi, platform.KindTraework, platform.KindXhxwork, platform.KindLoomy} {
		if !blacklist.PlatformBanKeyValid(k) {
			t.Errorf("platform %q must be a valid ban key", k)
		}
	}
	if blacklist.PlatformBanKeyValid(platform.KindOther) {
		t.Fatal("other parent must not be a valid ban key (use other:<slug>)")
	}
}

// 新增平台的对外前缀必须登记进 Other 的保留前缀表，否则 Other 子平台可抢占
// 同名前缀导致模型归属错乱。
func TestPlatformPrefixesReserved(t *testing.T) {
	for _, p := range platformRegistry.Slice() {
		pp, ok := p.(platform.PrefixProvider)
		if !ok {
			continue
		}
		for _, prefix := range pp.PrefixList() {
			if !other.IsReservedPrefix(prefix) {
				t.Errorf("platform %q prefix %q is not reserved in other.ReservedPrefixes", p.Kind(), prefix)
			}
		}
	}
}
