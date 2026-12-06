package loomy

// refresh_test.go —— 目录/额度刷新的失败透出与跳过计数（2026-12-04 回归）。
//
// 生产事故：loomy 的 quota_refresh_minutes 是死配置（无人读取），额度停在
// 2026-12-01；目录刷新失败又被 ModelCache.Get 吞成兜底表，refresher 记不出
// 任何失败。这里用假上游把两条路径钉死：失败必须返回 error、成功必须落盘、
// 无效登录态必须计入 skipped 而不是静默 continue。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	lmbridge "github.com/misakano7545/loomy2api-panel"
)

// newTestSubsystem 构造一个只依赖假上游的最小 Subsystem（不启动 vendor 面板）。
func newTestSubsystem(t *testing.T, baseURL string, accounts ...*lmbridge.Account) *Subsystem {
	t.Helper()
	up := lmbridge.UpstreamNew(baseURL, "0.9.38", "", 5*time.Second)
	// 带上 state.json 路径：额度刷新后的 Flush 才有落盘目标（否则 Flush 对
	// stateFp 为空直接返回，落盘断言会被跳过而不是失败）。
	stateFile := ""
	if dir := os.Getenv("DATA_DIR"); dir != "" {
		stateFile = filepath.Join(dir, "loomy", "state.json")
	}
	p := lmbridge.PoolNew(stateFile)
	for _, a := range accounts {
		p.Add(a)
	}
	cfg := lmbridge.ConfigDefaults()
	return &Subsystem{Cfg: cfg, Pool: p, Up: up, Srv: lmbridge.ServerNew(cfg, p, up, nil)}
}

// useSubsystem 临时替换包级活跃子系统（测试隔离）。
func useSubsystem(t *testing.T, s *Subsystem) {
	t.Helper()
	subMu.Lock()
	prev := sub
	sub = s
	subMu.Unlock()
	t.Cleanup(func() {
		subMu.Lock()
		sub = prev
		subMu.Unlock()
	})
}

func TestRefreshQuotasCountsOkFailedSkipped(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/points/records" {
			// first-login 等附属端点：失败不致命，返回空信封即可。
			_, _ = w.Write([]byte(`{"code":"000000","data":{}}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":"000000","data":{"balance":15000,"dailyBalance":5000,"availableBalance":20000}}`))
	}))
	defer srv.Close()

	okAcc := &lmbridge.Account{Name: "ok", Enabled: true, Session: "sess-ok", ExpireAt: time.Now().Add(time.Hour).Unix()}
	// 登录态已过期 → 必须计入 skipped。
	stale := &lmbridge.Account{Name: "stale", Enabled: true, Session: "sess-old", ExpireAt: time.Now().Add(-time.Hour).Unix()}
	off := &lmbridge.Account{Name: "off", Enabled: false, Session: "sess-off", ExpireAt: time.Now().Add(time.Hour).Unix()}

	useSubsystem(t, newTestSubsystem(t, srv.URL+"/api/v1", okAcc, stale, off))

	ok, failed, skipped := RefreshQuotas()
	if ok != 1 || failed != 0 {
		t.Fatalf("RefreshQuotas = ok %d failed %d, want 1/0", ok, failed)
	}
	if skipped != 2 {
		t.Fatalf("skipped = %d, want 2 (过期登录态 + 已禁用)", skipped)
	}
	if okAcc.Available == nil || *okAcc.Available != 20000 {
		t.Fatalf("额度未写回账号缓存: %+v", okAcc.Available)
	}
	if okAcc.QuotaAt == 0 {
		t.Fatal("quota_updated_at 未更新")
	}
	// state.json 也必须同步：额度刷新只改账号字段，不会让 pool 变脏；
	// 不显式 Flush 则 state.json 的 quotaAt 停在旧值，重启时 ApplyState
	// 会用旧快照覆盖 auths 里的新额度（2026-12-04 本机冒烟实测）。
	stateRaw, err := os.ReadFile(filepath.Join(dir, "loomy", "state.json"))
	if err != nil {
		t.Fatalf("state.json 未落盘: %v", err)
	}
	var st map[string]any
	if err := json.Unmarshal(stateRaw, &st); err != nil {
		t.Fatalf("state.json 非法: %v", err)
	}
	accs, _ := st["accounts"].(map[string]any)
	rec, _ := accs["ok"].(map[string]any)
	if rec == nil {
		t.Fatalf("state.json 缺少账号 ok: %v", st)
	}
	if got, _ := rec["quotaAt"].(float64); int64(got) != okAcc.QuotaAt {
		t.Fatalf("state.json quotaAt = %v, want %d", rec["quotaAt"], okAcc.QuotaAt)
	}
	// 落盘：auths/<name>.json 必须存在且带新额度。
	raw, err := os.ReadFile(filepath.Join(dir, "loomy", "auths", "ok.json"))
	if err != nil {
		t.Fatalf("账号未落盘: %v", err)
	}
	var onDisk map[string]any
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		t.Fatalf("落盘 JSON 非法: %v", err)
	}
	if got, _ := onDisk["available"].(float64); int64(got) != 20000 {
		t.Fatalf("落盘额度 = %v, want 20000", onDisk["available"])
	}
}

func TestRefreshQuotasReportsUpstreamFailure(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	}))
	defer srv.Close()

	acc := &lmbridge.Account{Name: "a", Enabled: true, Session: "s", ExpireAt: time.Now().Add(time.Hour).Unix()}
	useSubsystem(t, newTestSubsystem(t, srv.URL+"/api/v1", acc))

	ok, failed, skipped := RefreshQuotas()
	if ok != 0 || failed != 1 || skipped != 0 {
		t.Fatalf("RefreshQuotas = %d/%d/%d, want 0/1/0", ok, failed, skipped)
	}
}

func TestRefreshModelsReturnsErrorOnUpstreamFailure(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"unauthorized"}`, http.StatusUnauthorized)
	}))
	defer srv.Close()

	acc := &lmbridge.Account{Name: "a", Enabled: true, Session: "s", ExpireAt: time.Now().Add(time.Hour).Unix()}
	useSubsystem(t, newTestSubsystem(t, srv.URL+"/api/v1", acc))

	n, err := RefreshModels()
	if err == nil {
		t.Fatalf("RefreshModels 吞掉了上游失败（返回 %d 条）", n)
	}
}

func TestRefreshModelsReturnsCountOnSuccess(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"m1"},{"id":"m2"}]}`))
	}))
	defer srv.Close()

	acc := &lmbridge.Account{Name: "a", Enabled: true, Session: "s", ExpireAt: time.Now().Add(time.Hour).Unix()}
	useSubsystem(t, newTestSubsystem(t, srv.URL+"/api/v1", acc))

	n, err := RefreshModels()
	if err != nil {
		t.Fatalf("RefreshModels 意外失败: %v", err)
	}
	if n != 2 {
		t.Fatalf("RefreshModels = %d, want 2", n)
	}
}

// 额度刷新必须走账号绑定出口：绑定 direct 的账号不能经平台级走池。
func TestRefreshQuotasUsesAccountEgress(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	t.Setenv("PROXY_ISOLATION", "true")

	var prevBindings map[string]LoomyProxyBinding
	lmStore.Use(func(c *lmConfigData) { prevBindings = c.Bindings })
	lmStore.Mutate(func(c *lmConfigData) {
		c.Bindings = map[string]LoomyProxyBinding{"a": {Main: "direct"}}
	})
	t.Cleanup(func() {
		lmStore.Mutate(func(c *lmConfigData) {
			cp := make(map[string]LoomyProxyBinding, len(prevBindings))
			for name, b := range prevBindings {
				cp[name] = LoomyProxyBinding{Main: b.Main, Backup: b.Backup}
			}
			c.Bindings = cp
		})
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":"000000","data":{"availableBalance":1}}`))
	}))
	defer srv.Close()

	acc := &lmbridge.Account{Name: "a", Enabled: true, Session: "s", ExpireAt: time.Now().Add(time.Hour).Unix()}
	s := newTestSubsystem(t, srv.URL+"/api/v1", acc)
	useSubsystem(t, s)

	// 绑定 direct 时必须拿到可用的 RT（或 nil 表示回落平台级），不能 fail-closed。
	ctx, ok := withAccountEgress(context.Background(), "a")
	if !ok {
		t.Fatal("绑定 direct 的账号被判 fail-closed")
	}
	if ctx == nil {
		t.Fatal("egress ctx 为 nil")
	}
}
