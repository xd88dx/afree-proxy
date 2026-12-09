package freepi

import "testing"

const slowTierLine = "Slow tier until 2026-12-15: no free Particle models, 30 requests an hour, replies start after 30s, $0.10 a day. Appeal: /feedback appeal: <why>"

// TestDecodeMeSlowTier /me 降级惩罚字段解析（2026-12-09 生产实测形态：
// slow_tier.until + line，notice 为同文副本，allowance 被压到 1/3）。
func TestDecodeMeSlowTier(t *testing.T) {
	body := []byte(`{"handle":"facaisvs","remaining_credits_today":1333,` +
		`"allowance_credits":1333,"refill_at":"2026-12-10T00:00:00.000Z","lane":"standard",` +
		`"notice":"` + slowTierLine + `","slow_tier":{"until":"2026-12-15T17:53:55.187Z","line":"` + slowTierLine + `"}}`)
	info, err := decodeMe(body)
	if err != nil {
		t.Fatalf("decodeMe: %v", err)
	}
	if info.Allowance != 1333 || info.Handle != "facaisvs" || info.Lane != "standard" {
		t.Fatalf("basic fields: %+v", info)
	}
	if info.Slow == nil || info.Slow.Until != "2026-12-15T17:53:55.187Z" || info.Slow.Notice != slowTierLine {
		t.Fatalf("slow tier not parsed: %+v", info.Slow)
	}
}

// TestDecodeMeNoSlowTier 无 slow_tier = Slow 为 nil（解除判据）；line 缺失
// 时回落 notice 原文。
func TestDecodeMeNoSlowTier(t *testing.T) {
	info, err := decodeMe([]byte(`{"handle":"x","remaining_credits_today":4000,"allowance_credits":4000}`))
	if err != nil || info.Slow != nil {
		t.Fatalf("missing slow_tier must yield nil Slow: %+v err=%v", info.Slow, err)
	}
	info2, err := decodeMe([]byte(`{"notice":"n1","slow_tier":{"until":"2026-12-15T17:53:55Z"}}`))
	if err != nil || info2.Slow == nil || info2.Slow.Notice != "n1" {
		t.Fatalf("notice fallback: %+v err=%v", info2, err)
	}
}

// TestSlowPenaltyActsAsCooldown 降级惩罚与普通冷却同口径：不参与选号、粘性
// 判定可见；Uncool（Test 成功后）不清除、本地直到期也不解除——解除只认
// /me 不再返回 slow_tier（2026-12-09 用户定）。
func TestSlowPenaltyActsAsCooldown(t *testing.T) {
	savedCfg, savedUsage := cfg, usage
	t.Cleanup(func() { cfg, usage = savedCfg, savedUsage })
	cfg = &Config{Keys: []string{"a", "b"}}
	usage = &usageData{Credits: map[string]CreditStats{
		"a": {Remaining: 4000, Allowance: 4000, Slow: &SlowTier{Until: "2026-12-15T17:53:55Z", Notice: "n"}},
		"b": {Remaining: 1, Allowance: 4000},
	}}
	for i := 0; i < 50; i++ {
		if got := PickKey("round_robin", nil); got != "b" {
			t.Fatalf("penalized key must be skipped in pick, got %q", got)
		}
	}
	if !SlowPenaltyActive("a") {
		t.Fatal("SlowPenaltyActive must report the penalty")
	}
	if until, cooling := CooldownUntil("a"); !cooling || until.IsZero() {
		t.Fatalf("CooldownUntil must expose penalty: until=%v cooling=%v", until, cooling)
	}
	Uncool("a")
	if !SlowPenaltyActive("a") {
		t.Fatal("Uncool must not clear an upstream slow tier")
	}
	SetCredits("a", CreditStats{Remaining: 4000, Allowance: 4000, Slow: &SlowTier{Until: "2000-01-01T00:00:00Z"}})
	if _, cooling := CooldownUntil("a"); !cooling {
		t.Fatal("penalty must stay active after local until passes (upstream-confirmed clear only)")
	}
	SetCredits("a", CreditStats{Remaining: 4000, Allowance: 4000})
	if SlowPenaltyActive("a") {
		t.Fatal("slow tier must clear once /me stops reporting it")
	}
	if _, cooling := CooldownUntil("a"); cooling {
		t.Fatal("cooldown must clear with the penalty")
	}
}

// TestKeyStatusSlowPenalty 面板状态：惩罚折算冷却并带徽章字段。
func TestKeyStatusSlowPenalty(t *testing.T) {
	savedCfg, savedUsage := cfg, usage
	t.Cleanup(func() { cfg, usage = savedCfg, savedUsage })
	const key = "test-key-0123456789abcdef" // 长度 >12，避开 maskKey 的前缀截取
	cfg = &Config{Keys: []string{key}}
	usage = &usageData{Credits: map[string]CreditStats{
		key: {Remaining: 1333, Allowance: 1333, Slow: &SlowTier{Until: "2026-12-15T17:53:55Z", Notice: "n1"}},
	}}
	st := KeyStatus()
	if len(st) != 1 {
		t.Fatalf("KeyStatus rows = %d, want 1", len(st))
	}
	row := st[0]
	if row["slowPenalty"] != true || row["slowUntil"] != "2026-12-15T17:53:55Z" || row["slowNotice"] != "n1" {
		t.Fatalf("badge fields missing: %+v", row)
	}
	if row["cooling"] != true {
		t.Fatalf("penalty must render as cooling: %+v", row)
	}
	if _, ok := row["cooldownUntil"]; !ok {
		t.Fatalf("cooldownUntil missing: %+v", row)
	}
}
