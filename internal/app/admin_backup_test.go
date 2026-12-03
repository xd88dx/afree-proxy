package app

import (
	"afree-proxy/internal/backup"
	"afree-proxy/internal/gateway"
	"afree-proxy/internal/gwconfig"
	"bytes"

	"encoding/json"

	"github.com/misakano7545/workbuddy2api-panel"

	"net/http/httptest"

	"os"

	"path/filepath"

	"strings"

	"testing"

	"time"

	"afree-proxy/internal/cline"

	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
)

// 备份导入的隔离护栏：导入把一切上游身份置为禁用——Cline 账号 poolEnabled

// 显式 false、zen key 路由表逐 key 显式 false（缺项 = 参与路由，清表不算

// 禁用）。备份文件里写死的启用状态不允许穿透：导出方部署的绑定出口在本地

// 未必存在，原样启用等于把流量引向未经验证的身份。combos 平台白名单与

// 面板保存同口径（六平台）。

func TestConfigImportDisablesAllIdentities(t *testing.T) {

	tmp := t.TempDir()

	t.Setenv("DATA_DIR", tmp)

	// poolDataPath() 运行时按 DATA_DIR 求值（t.Setenv 已指向临时目录），

	// 这里只需重置池单例让下一次 loadPool 从临时目录装载。

	savedPool := cline.RawPool()

	cline.SetPool(nil)

	defer func() { cline.SetPool(savedPool) }()

	savedCombos, savedCombosLoaded := gateway.CombosSnapshotForTest()

	defer func() { gateway.SetCombosForTest(savedCombos, savedCombosLoaded) }()

	body := `{

	  "version": 4,

	  "platforms": {

	    "cline": {

	      "accounts": [

	        {"accountID": "acc_t1", "refreshToken": "r", "apiToken": "sk_t", "status": "active", "poolEnabled": true}

	      ]

	    },

	    "zen": {"config": {"keys": ["zk1", "zk2"], "keyRoutingEnabled": {"zk1": true}}}

	  },

	  "combos": [

	    {"id": "cfgtestcombo", "platform": "zen", "target": "zen:some-model"},

	    {"id": "cfgtestbad", "platform": "bogus", "target": "x"}

	  ]

	}`

	req := httptest.NewRequest("POST", "/admin/api/config/import", strings.NewReader(body))

	rr := httptest.NewRecorder()

	handleAdminConfigImport(rr, req)

	if rr.Code != 200 {

		t.Fatalf("import status = %d: %s", rr.Code, rr.Body.String())

	}

	// Cline 账号：文件里的 poolEnabled=true 必须被覆盖为禁用

	p := loadPool()

	if len(p.Accounts) != 1 {

		t.Fatalf("accounts = %d, want 1", len(p.Accounts))

	}

	if p.Accounts[0].PoolEnabled == nil || *p.Accounts[0].PoolEnabled {

		t.Errorf("imported account must be pool-disabled, got %v", p.Accounts[0].PoolEnabled)

	}

	// zen key：两个 key 都必须显式 false（缺项 = 参与，不能靠清表）

	zc := getZenConfig()

	for _, k := range []string{"zk1", "zk2"} {

		if v, ok := zc.KeyRoutingEnabled[k]; !ok || v {

			t.Errorf("zen key %q routing = (%v,%v), want explicit false", k, v, ok)

		}

	}

	// combos：白名单外的条目丢弃，白名单内的保留

	n := len(func() []*gwconfig.Combo { l, _ := gateway.CombosSnapshotForTest(); return l }())

	if n != 1 {

		t.Fatalf("combos kept = %d, want 1 (platform whitelist)", n)

	}

}

// TestConfigImportKeepEnabled 导入弹窗"沿用启用状态"（KeepEnabled）：勾选的

// 平台保留备份内原状态，未勾选的仍走隔离护栏全部禁用。key 口径与前端对齐：

// cline / zen / wb / "other:<slug>"。

func TestConfigImportKeepEnabled(t *testing.T) {

	tmp := t.TempDir()

	t.Setenv("DATA_DIR", tmp)

	// poolDataPath() 运行时按 DATA_DIR 求值，重置池单例即可。

	savedPool := cline.RawPool()

	cline.SetPool(nil)

	defer func() { cline.SetPool(savedPool) }()

	savedCombos, savedCombosLoaded := gateway.CombosSnapshotForTest()

	defer func() { gateway.SetCombosForTest(savedCombos, savedCombosLoaded) }()

	other.Load(filepath.Join(tmp, "other.json"))

	body := `{

	  "version": 4,

	  "keepEnabled": {"cline": true, "other:alpha": true},

	  "platforms": {

	    "cline": {

	      "accounts": [

	        {"accountID": "acc_on", "refreshToken": "r1", "status": "active", "poolEnabled": true},

	        {"accountID": "acc_off", "refreshToken": "r2", "status": "active", "poolEnabled": false}

	      ]

	    },

	    "zen": {"config": {"keys": ["zk1"], "keyRoutingEnabled": {"zk1": true}}},

	    "other": {"config": {"platforms": [

	      {"slug": "alpha", "name": "A", "prefix": "alpha", "baseURL": "http://a/v1", "keys": ["oak"], "keyRoutingEnabled": {"oak": true}},

	      {"slug": "beta", "name": "B", "prefix": "beta", "baseURL": "http://b/v1", "keys": ["obk"], "keyRoutingEnabled": {"obk": true}}

	    ]}}

	  }

	}`

	req := httptest.NewRequest("POST", "/admin/api/config/import", strings.NewReader(body))

	rr := httptest.NewRecorder()

	handleAdminConfigImport(rr, req)

	if rr.Code != 200 {

		t.Fatalf("import status = %d: %s", rr.Code, rr.Body.String())

	}

	// cline：沿用（acc_on 启用、acc_off 禁用，与备份一致）

	p := loadPool()

	states := map[string]bool{}

	for _, a := range p.Accounts {

		if a.PoolEnabled == nil {

			t.Errorf("account %s poolEnabled nil, want explicit after keep-enabled import", a.AccountID)

			continue

		}

		states[a.AccountID] = *a.PoolEnabled

	}

	if !states["acc_on"] || states["acc_off"] {

		t.Errorf("cline states not preserved: %v", states)

	}

	// zen：未勾选 → 隔离护栏仍生效（显式 false）

	zc := getZenConfig()

	if v, ok := zc.KeyRoutingEnabled["zk1"]; !ok || v {

		t.Errorf("zen zk1 = (%v,%v), want explicit false (not kept)", v, ok)

	}

	// other：仅 alpha 沿用（启用），beta 未勾选（禁用）

	cfg := other.Get()

	for _, pl := range cfg.Platforms {

		for _, k := range pl.Keys {

			switch pl.Slug {

			case "alpha":

				if !pl.KeyRoutingEnabled[k] {

					t.Errorf("other/alpha key %q must stay enabled (kept)", k)

				}

			case "beta":

				if pl.KeyRoutingEnabled[k] {

					t.Errorf("other/beta key %q must be disabled (not kept)", k)

				}

			}

		}

	}

}

func TestConfigBackupVersionOK(t *testing.T) {

	// 仅接受当前版本 v4：旧版本文件没有 platforms 段，放行会解析成空备份

	// 并静默什么都不导入，因此必须显式拒绝。

	if !backup.ConfigBackupVersionOK(4) {

		t.Error("version 4 must be accepted")

	}

	for _, v := range []int{0, 1, 2, 3, 5, -1} {

		if backup.ConfigBackupVersionOK(v) {

			t.Errorf("version %d must be rejected", v)

		}

	}

}

func TestComboPlatformValid(t *testing.T) {

	for _, p := range []string{"cline", "zen", "workbuddy", "freepi", "traework", "xhxwork", "loomy"} {

		if !comboPlatformValid(p) {

			t.Errorf("platform %q must be valid", p)

		}

	}

	for _, p := range []string{"", "bogus", "Cline"} {

		if comboPlatformValid(p) {

			t.Errorf("platform %q must be invalid", p)

		}

	}

}

// TestConfigBackupOtherSection 备份必须覆盖 Other 子平台聚合配置：段名 other，

// 导入时 key 一律禁用（与其它 key 池平台同口径）。

func TestConfigBackupOtherSection(t *testing.T) {

	t.Run("export writes other", func(t *testing.T) {

		b := backup.ConfigBackup{

			Version: configBackupVersion,

			Other: &other.Config{Platforms: []other.Platform{{

				Slug: "acme", Name: "Acme", Prefix: "acme", Keys: []string{"sk-1"},
			}}},
		}

		segs, err := backup.EncodePlatforms(&b)

		if err != nil {

			t.Fatal(err)

		}

		if len(segs[platform.KindOther]) == 0 {

			t.Errorf("export must contain the %q platform segment", platform.KindOther)

		}

	})

	t.Run("import reads other and disables keys", func(t *testing.T) {

		tmp := t.TempDir()

		t.Setenv("DATA_DIR", tmp)

		// poolDataPath() 运行时按 DATA_DIR 求值（t.Setenv 已指向临时目录），

		// 这里只需重置池单例让下一次 loadPool 从临时目录装载。

		savedPool := cline.RawPool()

		cline.SetPool(nil)

		defer func() { cline.SetPool(savedPool) }()

		savedCombos, savedCombosLoaded := gateway.CombosSnapshotForTest()

		defer func() { gateway.SetCombosForTest(savedCombos, savedCombosLoaded) }()

		other.Load(filepath.Join(tmp, "other.json"))

		body := `{"version":4,"platforms":{"other":{"config":{"platforms":[{"slug":"acme","name":"Acme","prefix":"acme",` +

			`"baseURL":"http://x/v1","keys":["sk-1","sk-2"],` +

			`"keyRoutingEnabled":{"sk-1":true,"sk-2":true}}]}}}}`

		req := httptest.NewRequest("POST", "/admin/api/config/import", strings.NewReader(body))

		rr := httptest.NewRecorder()

		handleAdminConfigImport(rr, req)

		if rr.Code != 200 {

			t.Fatalf("import status = %d: %s", rr.Code, rr.Body.String())

		}

		cfg := other.Get()

		if len(cfg.Platforms) != 1 || cfg.Platforms[0].Slug != "acme" {

			t.Fatalf("other platforms not restored: %+v", cfg.Platforms)

		}

		p := cfg.Platforms[0]

		if len(p.Keys) != 2 {

			t.Fatalf("keys = %v, want 2", p.Keys)

		}

		for _, k := range p.Keys {

			if p.KeyRoutingEnabled[k] {

				t.Errorf("imported key %q must be disabled", k)

			}

		}

	})

}

// TestConfigBackupWorkBuddyProxies 备份必须覆盖 WorkBuddy 出口绑定

// （.workbuddy-proxies.json）：往返后主/备用出口原样还原。

func TestConfigBackupWorkBuddyProxies(t *testing.T) {

	t.Run("export writes workBuddyProxies", func(t *testing.T) {

		b := backup.ConfigBackup{

			Version: configBackupVersion,

			WorkBuddyProxies: map[string]workbuddyProxyBinding{

				"uid-1": {Main: "socks5://127.0.0.1:1080", Backup: "socks5://127.0.0.1:1081"},
			},
		}

		segs, err := backup.EncodePlatforms(&b)

		if err != nil {

			t.Fatal(err)

		}

		if len(segs[platform.KindWorkBuddy]) == 0 {

			t.Errorf("export must contain the %q platform segment", platform.KindWorkBuddy)

		}

	})

	t.Run("import replaces bindings", func(t *testing.T) {

		t.Setenv("DATA_DIR", testDataDir(t))

		// 内存态恢复 + wkbd 路径隔离（2026-11-17 绑定真身迁 wkbd-config.json）：

		// 缺恢复会污染后续 wb 绑定测试（TestWorkbuddyProxyBindingStableAndFailClosed

		// 的 uid-1 残留即本测试泄漏，实证）。

		wbProxyMu.Lock()

		savedLoaded, savedBindings := wbProxyLoaded, wbProxyBindings

		*wbProxyLoaded = false

		*wbProxyBindings = map[string]workbuddyProxyBinding{

			"stale": {Main: "socks5://stale:1"},
		}

		wbProxyMu.Unlock()

		t.Cleanup(func() {

			wbProxyMu.Lock()

			wbProxyLoaded, wbProxyBindings = savedLoaded, savedBindings

			wbProxyMu.Unlock()

		})

		got := importWorkbuddyProxyBindings(map[string]workbuddyProxyBinding{

			"uid-1": {Main: "socks5://127.0.0.1:1080", Backup: "socks5://127.0.0.1:1081"},
		})

		if got != 1 {

			t.Fatalf("imported %d bindings, want 1", got)

		}

		wbProxyMu.Lock()

		defer wbProxyMu.Unlock()

		if _, ok := (*wbProxyBindings)["stale"]; ok {

			t.Error("import must replace bindings wholesale, stale uid survived")

		}

		if b := (*wbProxyBindings)["uid-1"]; b.Main != "socks5://127.0.0.1:1080" || b.Backup != "socks5://127.0.0.1:1081" {

			t.Errorf("binding not restored: %+v", b)

		}

	})

}

// TestConfigBackupWorkbuddyOrder 备份必须覆盖 WorkBuddy 账号的**展示顺序**：

// 顺序只存在 state.json 的 order 字段（不在 vendor config.json，也不在凭据

// 文件里），2026-10-21 实测"拖拽顺序 + 导出导入"时正是这一段丢失。展示顺序

// 随 state 快照的 order 字段迁移（2026-11-05 起独立 Order 段已删）：这里覆盖

// 三件事——导出快照携带实际展示顺序、JSON 键名 order 在 workbuddy.state 内、

// 导入经 ImportStateBackupJSON 按备份顺序套用。

func TestConfigBackupWorkbuddyOrder(t *testing.T) {

	tmp := t.TempDir()

	authDir := filepath.Join(tmp, "auths")

	if err := os.MkdirAll(authDir, 0o755); err != nil {

		t.Fatal(err)

	}

	p1 := wbbridge.PoolNew(filepath.Join(tmp, "state.json"))

	defer p1.Close()

	for _, uid := range []string{"b", "a", "c"} {

		p1.Add(&wbbridge.Auth{UID: uid})

	}

	if n := p1.SetOrder([]string{"c", "a", "b"}); n != 3 {

		t.Fatalf("SetOrder n = %d, want 3", n)

	}

	p1.Flush()

	savedSub := *workbuddySub

	defer func() { *workbuddySub = savedSub }()

	*workbuddySub = &workbuddySubsystem{

		CfgPath: filepath.Join(tmp, "config.json"),

		Cfg: &wbbridge.WBConfig{AuthDir: authDir},

		Pool: p1,
	}

	exp := backup.ExportWorkbuddyBackup()

	if exp == nil {

		t.Fatal("export returned nil while the subsystem is running")

	}

	if len(exp.State) == 0 {

		t.Fatal("exported backup must carry the state snapshot")

	}

	var sf struct {
		Order []string `json:"order"`
	}

	if err := json.Unmarshal(exp.State, &sf); err != nil {

		t.Fatal(err)

	}

	if got := strings.Join(sf.Order, ","); got != "c,a,b" {

		t.Fatalf("exported state order = %q, want c,a,b", got)

	}

	// 线上键名必须是 platforms.workbuddy.backup.state 内的 order

	segs, err := backup.EncodePlatforms(&backup.ConfigBackup{WorkBuddy: exp})

	if err != nil {

		t.Fatal(err)

	}

	var wbSeg struct {
		Backup struct {
			State json.RawMessage `json:"state"`
		} `json:"backup"`
	}

	if err := json.Unmarshal(segs[platform.KindWorkBuddy], &wbSeg); err != nil {

		t.Fatal(err)

	}

	var st map[string]json.RawMessage

	if err := json.Unmarshal(wbSeg.Backup.State, &st); err != nil {

		t.Fatal(err)
	}

	if _, ok := st["order"]; !ok {

		t.Error(`export must contain the "order" key inside the workbuddy state snapshot`)

	}

	// 目标实例：账号集合相同但顺序被打乱（无自定义顺序 = uid 排序）

	p2 := wbbridge.PoolNew(filepath.Join(tmp, "state2.json"))

	defer p2.Close()

	for _, uid := range []string{"a", "b", "c"} {

		p2.Add(&wbbridge.Auth{UID: uid})

	}

	(*workbuddySub).Pool = p2

	backup.ImportWorkbuddyBackup(exp, true, true)

	uids := make([]string, 0, 3)

	for _, st2 := range p2.List() {

		uids = append(uids, st2.UID)

	}

	if got := strings.Join(uids, ","); got != "c,a,b" {

		t.Fatalf("order after import = %q, want c,a,b", got)

	}

	// 备份没带 state 时不碰本机顺序（缺字段 = 保持不动）

	p3 := wbbridge.PoolNew(filepath.Join(tmp, "state3.json"))

	defer p3.Close()

	for _, uid := range []string{"b", "a", "c"} {

		p3.Add(&wbbridge.Auth{UID: uid})

	}

	p3.SetOrder([]string{"a", "b", "c"})

	(*workbuddySub).Pool = p3

	backup.ImportWorkbuddyBackup(&backup.WorkbuddyBackup{}, true, true)

	uids = uids[:0]

	for _, st3 := range p3.List() {

		uids = append(uids, st3.UID)

	}

	if got := strings.Join(uids, ","); got != "a,b,c" {

		t.Fatalf("local order must stay untouched when backup has no state, got %q", got)

	}

}

// TestConfigBackupWorkbuddyStateFacts wb 段三层口径（2026-11-03）：

//   - 导出 = 全量：state（accounts+scheduling+order，事实+统计都在内）与

//     usage（实测台账）都必须出现；

//   - 导入勾选统计：事实与统计都还原（credits/冷却回池、台账回填）；

//   - 导入不勾选统计：账号事实仍还原（余额回池），本机统计与台账保留本机现值。

func TestConfigBackupWorkbuddyStateFacts(t *testing.T) {

	tmp := t.TempDir()

	authDir := filepath.Join(tmp, "auths")

	if err := os.MkdirAll(authDir, 0o755); err != nil {

		t.Fatal(err)

	}

	// 导出方：账号 a 余额 500、实测成本观测（收费 0.1/1k），usage 台账有 bucket。

	p1 := wbbridge.PoolNew(filepath.Join(tmp, "state.json"))

	defer p1.Close()

	p1.Add(&wbbridge.Auth{UID: "a"})

	p1.Add(&wbbridge.Auth{UID: "b"})

	p1.SetCredits("a", 500, 0)

	p1.NoteModelCost("a", "paid-model", 0.1, 1000)

	p1.Flush()

	usagePath := filepath.Join(tmp, "usage.json")

	rec1 := wbbridge.UsageNew(usagePath)

	rec1.Start()

	defer rec1.Stop()

	rec1.Add(time.Now(), "cn", "a", "paid-model", wbbridge.UsageDelta{HasTotal: true, TotalTokens: 1234, HasCredit: true, Credit: 0.05}, true)

	rec1.Save()

	savedSub := *workbuddySub

	defer func() { *workbuddySub = savedSub }()

	*workbuddySub = &workbuddySubsystem{

		CfgPath: filepath.Join(tmp, "config.json"),

		Cfg: &wbbridge.WBConfig{AuthDir: authDir},

		Pool: p1,

		Usage: rec1,
	}

	exp := backup.ExportWorkbuddyBackup()

	if exp == nil {

		t.Fatal("export returned nil while the subsystem is running")

	}

	if len(exp.State) == 0 || !strings.Contains(string(exp.State), `"credits":500`) {

		t.Fatalf("export must carry full pool state with credits, got: %s", exp.State)

	}

	if len(exp.Usage) == 0 || !strings.Contains(string(exp.Usage), `"t":1234`) {

		t.Fatalf("export must carry usage ledger, got: %s", exp.Usage)

	}

	// 导入方：同名账号，台账先放一条本机现值（统计层必须能区分还原/保留）。

	p2 := wbbridge.PoolNew(filepath.Join(tmp, "state2.json"))

	defer p2.Close()

	p2.Add(&wbbridge.Auth{UID: "a"})

	p2.Add(&wbbridge.Auth{UID: "b"})

	usagePath2 := filepath.Join(tmp, "usage2.json")

	rec2 := wbbridge.UsageNew(usagePath2)

	rec2.Start()

	defer rec2.Stop()

	(*workbuddySub).Pool = p2

	(*workbuddySub).Usage = rec2

	// 勾选统计：余额、实测成本与台账都随备份还原。

	// （fake 子系统没有 vendor config 文件，cfgApplied=false 属预期——config

	// 段的应用有专门覆盖，这里只验 state/usage 分层。）

	backup.ImportWorkbuddyBackup(exp, true, true)

	if st, ok := p2.Status("a"); !ok || st.Credits != 500 {

		t.Fatalf("credits must be restored on checked import: %+v ok=%v", st, ok)

	}

	if st, ok := p2.Status("a"); !ok || len(st.ModelCosts) == 0 || st.ModelCosts[0].Model != "paid-model" {

		t.Fatalf("model cost facts must be restored on checked import: %+v", st)

	}

	var led struct {
		Buckets []struct {
			TotalTokens int64 `json:"t"`
		} `json:"buckets"`
	}

	if err := json.Unmarshal(rec2.SnapshotRaw(), &led); err != nil {

		t.Fatal(err)

	}

	if len(led.Buckets) == 0 || led.Buckets[0].TotalTokens != 1234 {

		t.Fatalf("usage ledger must be restored on checked import: %s", rec2.SnapshotRaw())

	}

	// 不勾选统计：事实（余额）仍还原，台账保留本机现值。

	p3 := wbbridge.PoolNew(filepath.Join(tmp, "state3.json"))

	defer p3.Close()

	p3.Add(&wbbridge.Auth{UID: "a"})

	p3.Add(&wbbridge.Auth{UID: "b"})

	p3.SetCredits("a", 1, 0)

	usagePath3 := filepath.Join(tmp, "usage3.json")

	rec3 := wbbridge.UsageNew(usagePath3)

	rec3.Start()

	defer rec3.Stop()

	rec3.Add(time.Now(), "cn", "a", "local-model", wbbridge.UsageDelta{HasTotal: true, TotalTokens: 9}, true)

	rec3.Save()

	(*workbuddySub).Pool = p3

	(*workbuddySub).Usage = rec3

	backup.ImportWorkbuddyBackup(exp, true, false)

	if st, ok := p3.Status("a"); !ok || st.Credits != 500 {

		t.Fatalf("account facts (credits) must be imported even without the statistics switch: %+v ok=%v", st, ok)

	}

	var led3 struct {
		Buckets []struct {
			TotalTokens int64 `json:"t"`
		} `json:"buckets"`
	}

	if err := json.Unmarshal(rec3.SnapshotRaw(), &led3); err != nil {

		t.Fatal(err)

	}

	if len(led3.Buckets) != 1 || led3.Buckets[0].TotalTokens != 9 {

		t.Fatalf("unchecking import statistics must keep local usage ledger: %s", rec3.SnapshotRaw())

	}

}

// TestConfigBackupStateRoundTrip state 段三层口径（2026-11-03）：导出 = 全量

// 快照（账号事实 + 本机统计都在内）；导入勾选统计（默认）= 事实与统计都随备份

// 还原；取消勾选 = 账号事实仍还原、本机统计保留本机现值（不再清零）。覆盖

// app 层 struct（cline）形态。

func TestConfigBackupStateRoundTrip(t *testing.T) {

	tmp := t.TempDir()

	t.Setenv("DATA_DIR", tmp)

	// poolDataPath()/poolUsagePath() 运行时按 DATA_DIR 求值，重置池单例即可。

	savedPool := cline.RawPool()

	cline.SetPool(nil)

	t.Cleanup(func() { cline.SetPool(savedPool) })

	// 造导出方运行态：cline 账号冷却中（事实）+ 3 次调用/300 tokens（统计）。

	loadPool()

	poolMu.Lock()

	cline.SetPool(&AccountPool{Accounts: []*Account{{AccountID: "acc_s1", RefreshToken: "r"}}})

	cline.SetUsageForTest(&cline.PoolUsageData{Accounts: map[string]*cline.AccountUsage{

		"acc_s1": {

			Status: "cooldown", CooldownUntil: time.Now().Add(time.Hour).Round(time.Second),

			LastReason: "429", UsageCount: 3, TokensTotal: 300,
		},
	}})

	poolMu.Unlock()

	// ---- 导出：state 段必须携带事实与统计（全量） ----

	expReq := httptest.NewRequest("GET", "/admin/api/config/export", nil)

	expRR := httptest.NewRecorder()

	handleAdminConfigExport(expRR, expReq)

	if expRR.Code != 200 {

		t.Fatalf("export status = %d", expRR.Code)

	}

	var backup struct {
		Platforms map[string]struct {
			State struct {
				Accounts map[string]struct {
					Status string `json:"status"`

					CooldownUntil time.Time `json:"cooldownUntil"`

					LastReason string `json:"lastReason"`

					UsageCount int64 `json:"usageCount"`

					TokensTotal int64 `json:"tokensTotal"`
				} `json:"accounts"`
			} `json:"state"`
		} `json:"platforms"`
	}

	if err := json.Unmarshal(expRR.Body.Bytes(), &backup); err != nil {

		t.Fatalf("parse export: %v", err)

	}

	cl := backup.Platforms["cline"].State.Accounts["acc_s1"]

	if cl.Status != "cooldown" || cl.LastReason != "429" || cl.UsageCount != 3 || cl.TokensTotal != 300 || cl.CooldownUntil.IsZero() {

		t.Fatalf("cline state missing in export (facts+stats): %+v", cl)

	}

	// ---- 导入（importState 缺省 = 还原全部）：事实与统计都回填 ----

	poolMu.Lock()

	cline.SetUsageForTest(&cline.PoolUsageData{})

	poolMu.Unlock()

	importBody := expRR.Body.String()

	importReq := httptest.NewRequest("POST", "/admin/api/config/import", strings.NewReader(importBody))

	importRR := httptest.NewRecorder()

	handleAdminConfigImport(importRR, importReq)

	if importRR.Code != 200 {

		t.Fatalf("import status = %d: %s", importRR.Code, importRR.Body.String())

	}

	poolMu.Lock()

	got := usagePeekLocked(&Account{AccountID: "acc_s1"})

	poolMu.Unlock()

	if got == nil || got.Status != "cooldown" || got.LastReason != "429" ||

		got.UsageCount != 3 || got.TokensTotal != 300 || got.CooldownUntil.IsZero() {

		t.Fatalf("cline facts+stats not restored on checked import: %+v", got)

	}

	// ---- 导入（importState=false）：账号事实仍还原，本机统计保留本机现值 ----

	// 先造一组与备份不同的本机现值：cline 统计 7 次/700 tokens。

	poolMu.Lock()

	cline.SetUsageForTest(&cline.PoolUsageData{Accounts: map[string]*cline.AccountUsage{

		"acc_s1": {Status: "active", UsageCount: 7, TokensTotal: 700},
	}})

	poolMu.Unlock()

	var payload map[string]any

	if err := json.Unmarshal([]byte(importBody), &payload); err != nil {

		t.Fatal(err)

	}

	payload["importState"] = false

	patch, _ := json.Marshal(payload)

	importReq2 := httptest.NewRequest("POST", "/admin/api/config/import", bytes.NewReader(patch))

	importRR2 := httptest.NewRecorder()

	handleAdminConfigImport(importRR2, importReq2)

	if importRR2.Code != 200 {

		t.Fatalf("import2 status = %d: %s", importRR2.Code, importRR2.Body.String())

	}

	// 事实：备份的冷却状态/原因必须覆盖本机（无论勾选与否都导入）。

	poolMu.Lock()

	got2 := usagePeekLocked(&Account{AccountID: "acc_s1"})

	poolMu.Unlock()

	if got2 == nil || got2.Status != "cooldown" || got2.LastReason != "429" || got2.CooldownUntil.IsZero() {

		t.Fatalf("cline facts must be imported even without the statistics switch: %+v", got2)

	}

	// 统计：保留本机现值（2026-11-03 起不再清零、也不被备份覆盖）。

	if got2.UsageCount != 7 || got2.TokensTotal != 700 {

		t.Fatalf("unchecking import statistics must keep local stats, got %+v", got2)

	}

}
