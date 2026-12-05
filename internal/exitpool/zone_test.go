package exitpool

import "testing"

// TestZoneCompatible 出口分区兼容矩阵（2026-12-05 平台级二分）：平台只有
// 两种——有国内 / 没有国内。没有国内的平台（空值）不区分出口属性、所有
// 出口都能用；有国内平台的国内凭据（cn）可用国内出口，国际凭据（gb）不
// 分配；不限出口对所有人可用。
func TestZoneCompatible(t *testing.T) {
	cases := []struct {
		exit, realm string
		want        bool
	}{
		{ZoneCN, "cn", true},
		{ZoneCN, RealmGB, false},
		{ZoneCN, "", true}, // 平台没有国内：不区分出口属性
		{"", "cn", true},
		{"", RealmGB, true},
		{"", "", true},
		{"global", "cn", true}, // global 已废除，按不限处理
	}
	for _, c := range cases {
		if got := ZoneCompatible(c.exit, c.realm); got != c.want {
			t.Fatalf("ZoneCompatible(%q, %q) = %v, want %v", c.exit, c.realm, got, c.want)
		}
	}
}

// TestDeclaredRealmPlatformSplit 平台级二分（2026-12-05）：未声明返回空（不
// 区分）；声明后有 cn/gb 两侧的平台（wb/traework）国内凭据返回 cn、其余返回
// gb；只有国内一侧的平台（loomy 等）全部凭据返回 cn。
func TestDeclaredRealmPlatformSplit(t *testing.T) {
	PathOverride = t.TempDir() + "/proxy-config.json"
	t.Cleanup(func() { PathOverride = "" })
	ActivatePool(&PoolConfig{Strategy: "round_robin"})
	t.Cleanup(func() { ActivatePool(&PoolConfig{Strategy: "round_robin"}) })

	// 未声明：wb 没有国内，两种账号都不区分出口。
	SetBinding(&BindingConfig{})
	t.Cleanup(func() { SetBinding(&BindingConfig{}) })
	if got := DeclaredRealm("wb", "cn"); got != "" {
		t.Fatalf("undeclared wb cn: got %q, want empty", got)
	}
	if got := DeclaredRealm("wb", "global"); got != "" {
		t.Fatalf("undeclared wb global: got %q, want empty", got)
	}

	// 勾选 WorkBuddy：平台有国内；cn 账号 = cn，global 账号 = gb。
	SetBinding(&BindingConfig{ZoneRealms: []string{"wb"}})
	if got := DeclaredRealm("wb", "cn"); got != "cn" {
		t.Fatalf("split wb cn: got %q, want cn", got)
	}
	if got := DeclaredRealm("wb", "global"); got != RealmGB {
		t.Fatalf("split wb global: got %q, want %q", got, RealmGB)
	}
	if got := DeclaredRealm("wb", ""); got != RealmGB {
		t.Fatalf("split wb empty realm: got %q, want %q", got, RealmGB)
	}

	// TraeWork 同样分两侧；旧 trae:cn 子键也算该平台已声明（存量兼容）。
	SetBinding(&BindingConfig{ZoneRealms: []string{"trae:cn"}})
	if got := DeclaredRealm("traework", "cn"); got != "cn" {
		t.Fatalf("legacy trae:cn -> traework cn: got %q, want cn", got)
	}
	if got := DeclaredRealm("traework", "intl"); got != RealmGB {
		t.Fatalf("legacy trae:cn -> traework intl: got %q, want %q", got, RealmGB)
	}

	// 只有国内一侧的平台（loomy 无 realm）：勾选后全部凭据算国内。
	SetBinding(&BindingConfig{ZoneRealms: []string{"loomy"}})
	if got := DeclaredRealm("loomy", ""); got != "cn" {
		t.Fatalf("declared loomy: got %q, want cn", got)
	}
	if got := DeclaredRealm("loomy", "global"); got != "cn" {
		t.Fatalf("declared loomy with realm: got %q, want cn", got)
	}

	// 未声明的其他平台仍为空。
	if got := DeclaredRealm("key", ""); got != "" {
		t.Fatalf("undeclared key: got %q, want empty", got)
	}
}

// TestNormalizeZoneRealms 旧声明键归一为平台键并去重（2026-12-05 扁平化）。
func TestNormalizeZoneRealms(t *testing.T) {
	got := NormalizeZoneRealms([]string{"wb:cn", "wb:gb", "trae:cn", "traework", "loomy", "loomy", ""})
	want := []string{"wb", "traework", "loomy"}
	if len(got) != len(want) {
		t.Fatalf("NormalizeZoneRealms = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("NormalizeZoneRealms = %v, want %v", got, want)
		}
	}
}
