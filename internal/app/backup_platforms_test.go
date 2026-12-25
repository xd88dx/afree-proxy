package app

import (
	"encoding/json"
	"sort"
	"testing"

	"afree-proxy/internal/backup"
	"afree-proxy/internal/cline"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/zen"
)

// P4-1 格式泛化（v4）的三条不变量（2026-12-03）：
//  1. EncodePlatforms → DecodePlatforms 无损往返（段不丢字段）；
//  2. 平台数据只出现在 platforms 段，具名字段不序列化（json:"-"）；
//  3. 旧版本号被拒绝——旧文件没有 platforms，放行会静默导入空备份。

// populatedBackup 造一份每个平台都有数据的备份，供往返比对。
func populatedBackup() *backup.ConfigBackup {
	on, off := true, false
	return &backup.ConfigBackup{
		Version:              backup.ConfigBackupVersion,
		Accounts:             []*cline.Account{{AccountID: "acc_p", RefreshToken: "rt", Nickname: "nick"}},
		ClineUseProxies:      &on,
		ClineCatalogFeedOnly: &off,
		Zen:                  &zen.ZenConfigData{Keys: []string{"sk-z"}, KeyRoutingEnabled: map[string]bool{"sk-z": true}},
		ZenUseProxies:        &on,
		Sessions:             map[string]*zen.ZenSessionEntry{"sk-z": {Session: "sess"}},
		Other: &other.Config{Platforms: []other.Platform{{
			Slug: "sub", Prefix: "osub", Keys: []string{"ok"},
			KeyRoutingEnabled: map[string]bool{"ok": true},
		}}},
		Freepi:           &freepi.Config{Keys: []string{"jwt"}, KeyRoutingEnabled: map[string]bool{"jwt": true}},
		FreepiUseProxies: &on,
		WorkBuddy: &backup.WorkbuddyBackup{
			Config:    json.RawMessage(`{"x":1}`),
			AuthFiles: map[string]string{"workbuddy-a.json": "e30="},
			State:     json.RawMessage(`{"accounts":{}}`),
			Usage:     json.RawMessage(`{"buckets":[]}`),
		},
		WorkBuddyProxies:      map[string]workbuddy.WorkbuddyProxyBinding{"u1": {Main: "direct"}},
		WorkBuddyDisplayOrder: []string{"u1", "u2"},
		WorkBuddyUseProxies:   &off,
		TraeworkConfig:        json.RawMessage(`{"a":1}`),
		TraeworkXConfig:       json.RawMessage(`{"routing":{"u":true}}`),
		TraeworkAccounts:      map[string]json.RawMessage{"u.json": json.RawMessage(`{"uid":"u"}`)},
		TraeworkUseProxies:    &on,
		XhxworkConfig:         json.RawMessage(`{"b":2}`),
		XhxworkXConfig:        json.RawMessage(`{}`),
		XhxworkAccounts:       map[string]json.RawMessage{"x.json": json.RawMessage(`{"uid":"x"}`)},
		XhxworkUseProxies:     &off,
		LoomyConfig:           json.RawMessage(`{"c":3}`),
		LoomyXConfig:          json.RawMessage(`{}`),
		LoomyAccounts:         map[string]json.RawMessage{"l.json": json.RawMessage(`{"uid":"l"}`)},
		LoomyUseProxies:       &on,
		CodeartsConfig:        json.RawMessage(`{"d":4}`),
		CodeartsXConfig:       json.RawMessage(`{}`),
		CodeartsAccounts:      map[string]json.RawMessage{"codearts-u.json": json.RawMessage(`{"uid":"u"}`)},
		CodeartsUseProxies:    &on,
		State: &backup.StateBackup{
			Cline:    &cline.PoolUsageData{Accounts: map[string]*cline.AccountUsage{}},
			Zen:      &zen.ZenUsageFile{},
			Other:    json.RawMessage(`{"platforms":{}}`),
			Freepi:   json.RawMessage(`{"keys":{}}`),
			Traework: &backup.MisakanoStateBackup{State: json.RawMessage(`{"accounts":{}}`), Usage: "{}\n"},
			Xhxwork:  &backup.MisakanoStateBackup{State: json.RawMessage(`{"accounts":{}}`)},
			Loomy:    &backup.MisakanoStateBackup{State: json.RawMessage(`{"accounts":{}}`)},
			Codearts: &backup.MisakanoStateBackup{State: json.RawMessage(`{"accounts":{}}`)},
		},
	}
}

// TestPlatformsRoundTrip 编码后再解码，具名字段必须逐字段还原。
func TestPlatformsRoundTrip(t *testing.T) {
	src := populatedBackup()

	segs, err := backup.EncodePlatforms(src)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if len(segs) != len(backup.PlatformKinds()) {
		t.Errorf("platforms keys = %d, want %d (%v)", len(segs), len(backup.PlatformKinds()), rawKeys(segs))
	}

	dst := &backup.ConfigBackup{Version: backup.ConfigBackupVersion, Platforms: segs}
	if err := backup.DecodePlatforms(dst); err != nil {
		t.Fatalf("decode: %v", err)
	}

	checkSeg := func(name string, a, b any) {
		t.Helper()
		ja, err := json.Marshal(a)
		if err != nil {
			t.Fatalf("%s marshal a: %v", name, err)
		}
		jb, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("%s marshal b: %v", name, err)
		}
		if string(ja) != string(jb) {
			t.Errorf("%s not restored:\n before=%s\n after =%s", name, ja, jb)
		}
	}
	checkSeg("accounts", src.Accounts, dst.Accounts)
	checkSeg("clineUseProxies", src.ClineUseProxies, dst.ClineUseProxies)
	checkSeg("clineCatalogFeedOnly", src.ClineCatalogFeedOnly, dst.ClineCatalogFeedOnly)
	checkSeg("zen", src.Zen, dst.Zen)
	checkSeg("zenUseProxies", src.ZenUseProxies, dst.ZenUseProxies)
	checkSeg("sessions", src.Sessions, dst.Sessions)
	checkSeg("other", src.Other, dst.Other)
	checkSeg("freepi", src.Freepi, dst.Freepi)
	checkSeg("freepiUseProxies", src.FreepiUseProxies, dst.FreepiUseProxies)
	checkSeg("workbuddy", src.WorkBuddy, dst.WorkBuddy)
	checkSeg("workbuddyProxies", src.WorkBuddyProxies, dst.WorkBuddyProxies)
	checkSeg("workbuddyDisplayOrder", src.WorkBuddyDisplayOrder, dst.WorkBuddyDisplayOrder)
	checkSeg("workbuddyUseProxies", src.WorkBuddyUseProxies, dst.WorkBuddyUseProxies)
	checkSeg("traeworkConfig", src.TraeworkConfig, dst.TraeworkConfig)
	checkSeg("traeworkXConfig", src.TraeworkXConfig, dst.TraeworkXConfig)
	checkSeg("traeworkAccounts", src.TraeworkAccounts, dst.TraeworkAccounts)
	checkSeg("traeworkUseProxies", src.TraeworkUseProxies, dst.TraeworkUseProxies)
	checkSeg("xhxworkConfig", src.XhxworkConfig, dst.XhxworkConfig)
	checkSeg("xhxworkXConfig", src.XhxworkXConfig, dst.XhxworkXConfig)
	checkSeg("xhxworkAccounts", src.XhxworkAccounts, dst.XhxworkAccounts)
	checkSeg("xhxworkUseProxies", src.XhxworkUseProxies, dst.XhxworkUseProxies)
	checkSeg("loomyConfig", src.LoomyConfig, dst.LoomyConfig)
	checkSeg("loomyXConfig", src.LoomyXConfig, dst.LoomyXConfig)
	checkSeg("loomyAccounts", src.LoomyAccounts, dst.LoomyAccounts)
	checkSeg("loomyUseProxies", src.LoomyUseProxies, dst.LoomyUseProxies)
	checkSeg("state.cline", src.State.Cline, dst.State.Cline)
	checkSeg("state.zen", src.State.Zen, dst.State.Zen)
	checkSeg("state.other", src.State.Other, dst.State.Other)
	checkSeg("state.freepi", src.State.Freepi, dst.State.Freepi)
	checkSeg("state.traework", src.State.Traework, dst.State.Traework)
	checkSeg("state.xhxwork", src.State.Xhxwork, dst.State.Xhxwork)
	checkSeg("state.loomy", src.State.Loomy, dst.State.Loomy)
}

// TestBackupJSONOnlyPlatforms 备份文件的平台数据只允许出现在 platforms 段：
// 具名字段标了 json:"-"，一旦有人改回可序列化，本测试立即发现（否则会
// 出现两份同义数据，且新平台容易只写一处）。
func TestBackupJSONOnlyPlatforms(t *testing.T) {
	src := populatedBackup()
	segs, err := backup.EncodePlatforms(src)
	if err != nil {
		t.Fatal(err)
	}
	src.Platforms = segs
	raw, err := json.Marshal(src)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{
		"accounts", "clineUseProxies", "clineCatalogFeedOnly", "zen", "zenUseProxies",
		"sessions", "endpoints", "workbuddy", "workBuddyProxies", "workbuddyAccountPrefs",
		"workbuddyDisplayOrder", "workbuddyShareOptimize", "workbuddyUseProxies",
		"other", "freepi", "freepiUseProxies",
		"traeworkConfig", "traeworkXConfig", "traeworkAccounts", "traeworkUseProxies",
		"xhxworkConfig", "xhxworkXConfig", "xhxworkAccounts", "xhxworkUseProxies",
		"loomyConfig", "loomyXConfig", "loomyAccounts", "loomyUseProxies",
	} {
		if _, ok := m[banned]; ok {
			t.Errorf("legacy top-level key %q must not be serialized (platform data lives in platforms)", banned)
		}
	}
	if _, ok := m["platforms"]; !ok {
		t.Error("platforms key missing from export")
	}
	// state 段只保留非平台字段。
	var state map[string]json.RawMessage
	if err := json.Unmarshal(m["state"], &state); err != nil {
		t.Fatalf("parse state: %v", err)
	}
	for _, banned := range []string{"cline", "zen", "other", "freepi", "traework", "xhxwork", "loomy"} {
		if _, ok := state[banned]; ok {
			t.Errorf("state.%s must not be serialized (moved into platforms)", banned)
		}
	}
}

// TestPlatformsDecodeIsSoleSource 解码只认 platforms：文件里的具名字段
// （旧格式残留）不会被读取——v4 不兼容旧文件，由版本闸拒绝。
func TestPlatformsDecodeIsSoleSource(t *testing.T) {
	seg, err := json.Marshal(struct {
		Config *freepi.Config `json:"config,omitempty"`
	}{Config: &freepi.Config{Keys: []string{"new-key"}}})
	if err != nil {
		t.Fatal(err)
	}
	raw := map[string]any{
		"version":   backup.ConfigBackupVersion,
		"freepi":    map[string]any{"keys": []string{"old-key"}},
		"platforms": map[string]json.RawMessage{platform.KindFreepi: seg},
	}
	b, _ := json.Marshal(raw)
	var cb backup.ConfigBackup
	if err := json.Unmarshal(b, &cb); err != nil {
		t.Fatal(err)
	}
	if cb.Freepi != nil {
		t.Fatalf("legacy freepi key must not be decoded: %+v", cb.Freepi)
	}
	if err := backup.DecodePlatforms(&cb); err != nil {
		t.Fatal(err)
	}
	if cb.Freepi == nil || len(cb.Freepi.Keys) != 1 || cb.Freepi.Keys[0] != "new-key" {
		t.Fatalf("platforms must be the sole source: %+v", cb.Freepi)
	}
}

func rawKeys(m map[string]json.RawMessage) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
