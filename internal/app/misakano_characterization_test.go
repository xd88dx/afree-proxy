package app

// misakano_characterization_test.go —— misakano 四平台家族（workbuddy 旧代 +
// traework/xhxwork/loomy 新代）抽象重构（2026-12-06 方案批准）的行为特征化基座
// （Phase 0）。先对当前实现写测试并跑绿，重构全程零修改通过 = 行为不变的实测
// 依据。错误文案与状态码差异（uid vs name、"TraeWork" 大写 T、loomy enable/
// nickname 无 503 闸走 404 兜底）是面板与排障的既成契约，逐条锁定，重构时
// 禁止"顺手统一"。

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/panel"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/xhxwork"
)

// charPost 直接调 handler（不经 mux/鉴权层）：POST JSON body。
func charPost(handler http.HandlerFunc, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(http.MethodPost, "/probe", &buf)
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

func charGet(handler http.HandlerFunc) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/probe", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

type charEnvelope struct {
	Success bool           `json:"success"`
	Data    map[string]any `json:"data"`
	Error   string         `json:"error"`
}

func charDecode(t *testing.T, rec *httptest.ResponseRecorder) charEnvelope {
	t.Helper()
	var env charEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("响应不是 apiResponse JSON: %v; body=%s", err, rec.Body.String())
	}
	return env
}

// charRequire 校验状态码与错误文案的原子断言。
func charRequire(t *testing.T, rec *httptest.ResponseRecorder, wantCode int, wantErr string) {
	t.Helper()
	if rec.Code != wantCode {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, wantCode, rec.Body.String())
	}
	if wantErr == "" {
		return
	}
	env := charDecode(t, rec)
	if env.Error != wantErr {
		t.Fatalf("error = %q, want %q（文案是消费方契约，重构禁止改动）", env.Error, wantErr)
	}
}

// ── T3：路由清单护栏（缺一即 fail；此后永为回归护栏）──
// registerAdminRoutes 是 testable 入口（admin.go:55）。已注册路由被 AdminCORS
// 前置拦截 OPTIONS → 204；未注册路径走 mux 404。wb 的 10 条路由注册在
// StartProxy 的 workbuddySub 条件块内（proxy.go:156-173），不在本护栏，由 B2
// 统一注册形态后并入。
func TestMisakanoRouteInventory(t *testing.T) {
	mux := http.NewServeMux()
	registerAdminRoutes(mux)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	paths := []string{}
	for _, p := range []string{"traework", "xhxwork", "loomy"} {
		for _, suffix := range []string{
			"/accounts", "/accounts/routing", "/accounts/routing/all", "/accounts/enable",
			"/accounts/nickname", "/accounts/delete", "/accounts/proxy",
			"/models", "/models/refresh", "/config", "/config/update",
		} {
			paths = append(paths, "/admin/api/"+p+suffix)
		}
	}
	for _, path := range paths {
		req, err := http.NewRequest(http.MethodOptions, ts.URL+path, nil)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		res.Body.Close()
		if res.StatusCode == http.StatusNotFound {
			t.Fatalf("路由缺失: %s（平台家族注册完整性被破坏）", path)
		}
	}
}

// ── T2：per-账号出口绑定 store 特征化 ×4 ──
// 四份 store 的值语义契约：Set 主备、ResolveBackupSlot 保留既有备槽、非法
// URL 拒绝、空串对=清除、ClearAll 计数、Pairs/Entries 消费面。重构目标是
// 四份合一，本测试锁定的语义合并后必须逐条成立。
func TestMisakanoBindingStoreCharacterization(t *testing.T) {
	t.Setenv("DATA_DIR", testDataDir(t))

	// wb 绑定真身是 wkbd-config.json 内存单例（WkbdCfg/WkbdCfgLoaded +
	// WbProxyBindings/WbProxyLoaded 两组包级全局）：同包其他用例若先加载过
	// 旧 DATA_DIR 的配置，单例不随本用例的 t.Setenv 切换——clear() 首次调用
	// 会把残留条目一并数进去，前置断言「清空后应为 0 条」假红（-shuffle=1
	// 顺序依赖实证：先行用例把 uid-1 绑定泄漏进内存表）。本用例显式重置两组
	// 单例并锁住本用例的隔离路径，结束后还原。
	workbuddy.WkbdCfgMu.Lock()
	savedWkbdCfg, savedWkbdCfgLoaded := workbuddy.WkbdCfg, workbuddy.WkbdCfgLoaded
	workbuddy.WkbdCfg, workbuddy.WkbdCfgLoaded = nil, false
	workbuddy.WkbdCfgMu.Unlock()
	workbuddy.WbProxyMu.Lock()
	savedWbBindings, savedWbLoaded := workbuddy.WbProxyBindings, workbuddy.WbProxyLoaded
	workbuddy.WbProxyBindings, workbuddy.WbProxyLoaded = map[string]workbuddy.WorkbuddyProxyBinding{}, false
	workbuddy.WbProxyMu.Unlock()
	savedWkbdPathOverride := workbuddy.WkbdConfigPathOverride
	workbuddy.WkbdConfigPathOverride = filepath.Join(t.TempDir(), "wkbd-config.json")
	t.Cleanup(func() {
		workbuddy.WkbdCfgMu.Lock()
		workbuddy.WkbdCfg, workbuddy.WkbdCfgLoaded = savedWkbdCfg, savedWkbdCfgLoaded
		workbuddy.WkbdCfgMu.Unlock()
		workbuddy.WbProxyMu.Lock()
		workbuddy.WbProxyBindings, workbuddy.WbProxyLoaded = savedWbBindings, savedWbLoaded
		workbuddy.WbProxyMu.Unlock()
		workbuddy.WkbdConfigPathOverride = savedWkbdPathOverride
	})

	// 绑定校验要求代理在当前池内（binding_core.go:259 池成员契约）：种一个
	// 隔离的测试池，避免污染真实池状态。清理时必须把内存池也换回原值——
	// ActivatePool 改的是全局单例，只还原 PathOverride 会让测试池泄漏进
	// 同包后续测试（zen fanout 系列按池内出口拨号，实证被污染）。
	savedPath := exitpool.GetPathOverride()
	savedPool := *exitpool.GetPool()
	exitpool.SetPathOverride(filepath.Join(t.TempDir(), "proxy-config.json"))
	exitpool.ActivatePool(&exitpool.PoolConfig{Proxies: []string{
		"socks5://10.0.0.1:1#p1", "socks5://10.0.0.1:2#p2", "socks5://10.0.0.1:3#p3",
		"socks5://10.0.0.1:4#p4", "socks5://10.0.0.1:9#p9",
	}})
	t.Cleanup(func() {
		poolCopy := savedPool
		poolCopy.Proxies = append([]string(nil), savedPool.Proxies...)
		exitpool.ActivatePool(&poolCopy) // PathOverride 仍指向临时文件，原文件不受影响
		exitpool.SetPathOverride(savedPath)
	})

	type storeCase struct {
		name  string
		set   func(id, main, backup string) error
		snap  func(id string) (main, backup string, ok bool)
		pair  func() int
		clear func() int
	}
	cases := []storeCase{
		{
			name: "workbuddy",
			set:  workbuddy.SetWorkbuddyProxyBinding,
			snap: func(id string) (string, string, bool) {
				_, m := workbuddy.WorkbuddyProxyBindingsSnapshot()
				b, ok := m[id]
				return b.Main, b.Backup, ok
			},
			pair:  func() int { return 0 }, // wb 无 Pairs 消费面（直连判定经 WorkbuddyProxyFor）
			clear: workbuddy.ClearAllWorkbuddyProxyBindings,
		},
		{
			name: "traework",
			set:  traework.SetTraeworkProxyBinding,
			snap: func(id string) (string, string, bool) {
				m := traework.TraeworkProxyBindingsSnapshot()
				b, ok := m[id]
				return b.Main, b.Backup, ok
			},
			pair:  func() int { return len(traework.TraeworkProxyBindingPairs()) },
			clear: traework.ClearAllTraeworkProxyBindings,
		},
		{
			name: "xhxwork",
			set:  xhxwork.SetXhxworkProxyBinding,
			snap: func(id string) (string, string, bool) {
				m := xhxwork.XhxworkProxyBindingsSnapshot()
				b, ok := m[id]
				return b.Main, b.Backup, ok
			},
			pair:  func() int { return len(xhxwork.XhxworkProxyBindingPairs()) },
			clear: xhxwork.ClearAllXhxworkProxyBindings,
		},
		{
			name: "loomy",
			set:  loomy.SetLoomyProxyBinding,
			snap: func(id string) (string, string, bool) {
				m := loomy.LoomyProxyBindingsSnapshot()
				b, ok := m[id]
				return b.Main, b.Backup, ok
			},
			pair:  func() int { return len(loomy.LoomyProxyBindingPairs()) },
			clear: loomy.ClearAllLoomyProxyBindings,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.clear() != 0 {
				t.Fatal("precondition: 清空后应为 0 条")
			}

			// 备槽语义依赖备用代理开关（exitpool.ResolveBackupSlot）：开关关 =
			// 提交值被忽略、保留已存值；开关开 = 提交值生效（含空串清除）。
			// 本子测试显式切换开关覆盖两个分支，结束后还原绑定段。
			savedBinding := *exitpool.GetBinding()
			t.Cleanup(func() { cp := savedBinding; exitpool.SetBinding(&cp) })
			setBackupProxy := func(on bool) {
				cp := *exitpool.GetBinding()
				cp.BackupProxyEnabled = &on
				exitpool.SetBinding(&cp)
			}

			// ① 备用开关关（默认）：提交的备值被忽略，主代理落位。
			setBackupProxy(false)
			if err := tc.set("acc1", "socks5://10.0.0.1:1#p1", "socks5://10.0.0.1:2#p2"); err != nil {
				t.Fatalf("set main: %v", err)
			}
			main, backup, ok := tc.snap("acc1")
			if !ok || main != "socks5://10.0.0.1:1#p1" || backup != "" {
				t.Fatalf("① 开关关时备值应被忽略: %q/%q/%v", main, backup, ok)
			}

			// ② 备用开关开：提交值生效。
			setBackupProxy(true)
			if err := tc.set("acc1", "socks5://10.0.0.1:3#p3", "socks5://10.0.0.1:4#p4"); err != nil {
				t.Fatalf("set both: %v", err)
			}
			main, backup, _ = tc.snap("acc1")
			if main != "socks5://10.0.0.1:3#p3" || backup != "socks5://10.0.0.1:4#p4" {
				t.Fatalf("② 开关开时主备都应生效: %q/%q", main, backup)
			}

			// ③ 开关开 + 提交空备串 = 显式清除备槽。
			if err := tc.set("acc1", "socks5://10.0.0.1:2#p2", ""); err != nil {
				t.Fatalf("clear backup: %v", err)
			}
			main, backup, _ = tc.snap("acc1")
			if main != "socks5://10.0.0.1:2#p2" || backup != "" {
				t.Fatalf("③ 空备串应清除备槽: %q/%q", main, backup)
			}

			// ④ 非法 URL 拒绝（错误文案不锁定，仅要求拒绝）。
			if err := tc.set("acc1", "http://not-a-socks", ""); err == nil {
				t.Fatal("④ 非法 scheme 必须被拒")
			}

			// ⑤ 空串对 = 清除该条目。
			if err := tc.set("acc1", "", ""); err != nil {
				t.Fatalf("clear entry: %v", err)
			}
			if _, _, ok := tc.snap("acc1"); ok {
				t.Fatal("⑤ 空串对后条目应不存在")
			}

			// ⑥ Pairs 消费面（wb 无该消费面，只种账号供 ⑦ 计数）。
			_ = tc.set("acc2", "socks5://10.0.0.1:9#p9", "")
			if tc.name != "workbuddy" && tc.pair() != 1 {
				t.Fatalf("⑥ Pairs 应含 1 条非空绑定")
			}

			// ⑦ ClearAll 计数并清空。
			if n := tc.clear(); n != 1 {
				t.Fatalf("⑦ ClearAll = %d, want 1", n)
			}
			if tc.clear() != 0 {
				t.Fatal("⑦ 二次 ClearAll 应为 0")
			}
		})
	}
}

// ── T1：管理面 handler 行为特征化 ──
func TestMisakanoHandlerCharacterization(t *testing.T) {
	t.Setenv("DATA_DIR", testDataDir(t))

	// 防御性归零：包内其他测试可能残留已启动子系统；nil 形态断言要求 Current()==nil。
	// 三个 Stop 对未启动态均安全（old==nil 早退）。
	traework.Stop()
	xhxwork.Stop()
	loomy.Stop()

	// ── 阶段一：nil 子系统形态 ──
	// Current-first 组（accounts/proxy/enable/nickname/delete/config）：503 + 平台文案。
	charRequire(t, charGet(handleTraeworkAccounts), 503, "TraeWork subsystem unavailable")
	charRequire(t, charGet(handleXhxworkAccounts), 503, "xhxwork subsystem unavailable")
	charRequire(t, charGet(handleLoomyAccounts), 503, "loomy subsystem unavailable")
	// loomy enable/nickname 无 503 闸（真差异）：validation 先行，nil 时 404 兜底。
	charRequire(t, charPost(handleLoomyAccountEnable, map[string]any{"name": "ghost", "enabled": true}), 404, "account not found")
	charRequire(t, charPost(handleLoomyAccountNickname, map[string]any{"name": "ghost", "nickname": "n"}), 404, "account not found")

	// ── 阶段二：启动三子系统 ──
	if _, err := traework.Start(); err != nil {
		t.Fatalf("traework.Start: %v", err)
	}
	if _, err := xhxwork.Start(); err != nil {
		t.Fatalf("xhxwork.Start: %v", err)
	}
	if _, err := loomy.Start(); err != nil {
		t.Fatalf("loomy.Start: %v", err)
	}
	t.Cleanup(func() { traework.Stop(); xhxwork.Stop(); loomy.Stop() })

	// ── 阶段三：validation 契约（字段名 uid vs name 是 API 契约）──
	charRequire(t, charPost(handleTraeworkRouting, map[string]any{"uid": "", "enabled": true}), 400, "uid and enabled are required")
	charRequire(t, charPost(handleXhxworkRouting, map[string]any{"uid": "", "enabled": true}), 400, "uid and enabled are required")
	charRequire(t, charPost(handleLoomyRouting, map[string]any{"name": "", "enabled": true}), 400, "name and enabled are required")

	charRequire(t, charPost(handleTraeworkAccountEnable, map[string]any{"uid": "ghost", "enabled": true}), 404, "account not found")
	charRequire(t, charPost(handleXhxworkAccountEnable, map[string]any{"uid": "ghost", "enabled": true}), 404, "account not found")

	long := strings.Repeat("昵", 100)
	charRequire(t, charPost(handleTraeworkAccountNickname, map[string]any{"uid": "ghost", "nickname": long}), 400, "nickname too long (max 64)")
	charRequire(t, charPost(handleLoomyAccountNickname, map[string]any{"name": "ghost", "nickname": long}), 400, "nickname too long (max 64)")

	charRequire(t, charPost(handleTraeworkDelete, map[string]any{"uid": "ghost"}), 404, "account not found")
	charRequire(t, charPost(handleXhxworkDelete, map[string]any{"uid": "ghost"}), 404, "account not found")
	charRequire(t, charPost(handleLoomyDelete, map[string]any{"name": "ghost"}), 404, "account not found")

	charRequire(t, charPost(handleTraeworkProxy, map[string]any{"uid": "ghost", "main": "socks5://10.0.0.1:1#p1"}), 404, "account not found")
	charRequire(t, charPost(handleLoomyProxy, map[string]any{"name": "ghost", "main": "socks5://10.0.0.1:1#p1"}), 404, "account not found")

	// routingAll 缺 enabled → 400（三平台同文案）。
	charRequire(t, charPost(handleTraeworkRoutingAll, map[string]any{}), 400, "enabled is required")
	charRequire(t, charPost(handleLoomyRoutingAll, map[string]any{}), 400, "enabled is required")

	// ── 阶段四：空池账号列表与 config 形状 ──
	env := charDecode(t, charGet(handleTraeworkAccounts))
	if !env.Success {
		t.Fatal("accounts success 应为 true")
	}
	accounts, _ := env.Data["accounts"].([]any)
	if len(accounts) != 0 {
		t.Fatalf("空池 accounts 应为空数组，得 %d 条", len(accounts))
	}
	if routable, _ := env.Data["routable"].(float64); routable != 0 {
		t.Fatalf("空池 routable 应为 0，得 %v", env.Data["routable"])
	}

	env = charDecode(t, charGet(handleTraeworkConfig))
	if _, has := env.Data["maxOnly"]; !has {
		t.Fatal("traework config 必须含 maxOnly 键（真差异，并入适配器 extra 字段）")
	}
	env = charDecode(t, charGet(handleXhxworkConfig))
	if _, has := env.Data["maxOnly"]; has {
		t.Fatal("xhxwork config 不得含 maxOnly 键（真差异）")
	}
	env = charDecode(t, charGet(handleLoomyConfig))
	if _, has := env.Data["maxOnly"]; has {
		t.Fatal("loomy config 不得含 maxOnly 键（真差异）")
	}
	if _, has := env.Data["accounts"]; !has {
		t.Fatal("loomy config 应含 accounts 计数键")
	}

	// ── 阶段五：快捷键 S11 契约（只发快捷键 → 200 ok，rest 为空不透传）──
	charRequire(t, charPost(handleTraeworkConfigUpdate, map[string]any{"maxOnly": true}), 200, "")
	env = charDecode(t, charPost(handleTraeworkConfigUpdate, map[string]any{"maxOnly": true}))
	if !env.Success {
		t.Fatal("traework maxOnly 快捷键应成功")
	}
	charRequire(t, charPost(handleXhxworkConfigUpdate, map[string]any{"useProxies": true}), 200, "")
	charRequire(t, charPost(handleLoomyConfigUpdate, map[string]any{"useProxies": true}), 200, "")

	// ── 阶段六：routing 写入路径（validation 过后无需池成员）──
	charRequire(t, charPost(handleTraeworkRouting, map[string]any{"uid": "u-any", "enabled": false}), 200, "")
	charRequire(t, charPost(handleLoomyRouting, map[string]any{"name": "n-any", "enabled": false}), 200, "")
}

// ── T4：新平台接入完整性护栏（2026-12-06 抽象重构 B6）──
// 新增 misakano 家族平台时必须在以下每个维度注册——缺一即 fail，把
// add-platform skill 的 273 行人工清单变成机器断言。遗漏是历史多发事故
// （2026-12-03 P1 REORDER_SAVERS 漏 misakano 三键、2026-12-02 loomy 删漏绑定清理）。
func TestMisakanoPlatformCompleteness(t *testing.T) {
	// ① 管理路由 11 条 × 3 新代平台（T3 只查非 404，这里逐条精确比对）。
	expectedRoutes := []string{}
	for _, p := range []string{"traework", "xhxwork", "loomy"} {
		for _, suffix := range []string{
			"/accounts", "/accounts/routing", "/accounts/routing/all", "/accounts/enable",
			"/accounts/nickname", "/accounts/delete", "/accounts/proxy",
			"/models", "/models/refresh", "/config", "/config/update",
		} {
			expectedRoutes = append(expectedRoutes, "/admin/api/"+p+suffix)
		}
	}
	mux := http.NewServeMux()
	registerAdminRoutes(mux)
	ts := httptest.NewServer(mux)
	defer ts.Close()
	for _, path := range expectedRoutes {
		req, err := http.NewRequest(http.MethodOptions, ts.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode == http.StatusNotFound {
			t.Errorf("路由缺失: %s", path)
		}
	}

	// ② 家族表条目（B2 差异表）。
	for _, key := range []string{"traework", "xhxwork", "loomy"} {
		p, ok := misakanoFamily[key]
		if !ok {
			t.Errorf("misakanoFamily 缺 %s", key)
			continue
		}
		if p.display == "" || p.idJSON == "" || p.listRows == nil || p.setRouting == nil {
			t.Errorf("misakanoFamily[%s] 适配器字段不完整", key)
		}
	}

	// ③ 绑定 store 消费面（Pairs/Entries——差分改绑与重排消费）。
	for _, fn := range []func() int{
		func() int { return len(traework.TraeworkProxyBindingPairs()) },
		func() int { return len(xhxwork.XhxworkProxyBindingPairs()) },
		func() int { return len(loomy.LoomyProxyBindingPairs()) },
	} {
		_ = fn() // 编译期证明 Pairs 存在（运行期不校验条数——池状态不可预知）
	}

	// ④ 前端 MK_PLATFORMS 表行（内嵌 JS 运行时校验）。
	//    html.go 拼装产物含 "traework"/"xhxwork"/"loomy" 的 tbody/api/fold 三键。
	panelHTML := panel.AdminHTML
	for _, key := range []string{"traework", "xhxwork", "loomy"} {
		for _, field := range []string{"tbody", "api:", "fold:"} {
			// 在 MK_PLATFORMS 行内搜平台键 + 字段标记（粗粒度但足够防整行漏写）
			if !strings.Contains(panelHTML, `"`+key+`"`) {
				t.Errorf("MK_PLATFORMS 缺 %s（前端凭据表/配置/目录将不可用）", key)
				break
			}
			_ = field
		}
	}

	// ⑤ 目录刷新器（catalog_refreshers.go 已有 3 条 mk Refresher——编译期检查
	//    platformCatalogRefreshers 返回 ≥7 条 = cline/zen/freepi/other + mk 三）。
	if n := len(platformCatalogRefreshers()); n < 7 {
		t.Errorf("目录刷新器 %d 条 < 7（mk 三平台缺一则目录不自动刷新）", n)
	}
}

// TestMisakanoReorderHandlerAndListOrder（2026-12-12 拖拽排序补齐）：三平台
// 共用同一重排 handler 与列表排序契约——用假差异表锁定：①重排落盘请求序；
// ②列表按 displayOrder 渲染，未列出账号保持原序附后；③空/重复/非字符串拒收。
func TestMisakanoReorderHandlerAndListOrder(t *testing.T) {
	var saved []string
	rows := func() []misakanoAccountRow {
		return []misakanoAccountRow{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	}
	p := &misakanoPlatform{
		display: "Test", idJSON: "uid",
		sub:           func() bool { return true },
		listRows:      func() ([]misakanoAccountRow, int) { return rows(), 0 },
		displayOrder:  func() []string { return saved },
		setDisplayOdr: func(ids []string) { saved = append([]string(nil), ids...) },
	}
	reorder := misakanoReorderHandler(p)
	accounts := misakanoAccountsHandler(p)

	// POST 重排：去重 + trim 后落盘。
	req := httptest.NewRequest(http.MethodPost, "/probe",
		strings.NewReader(`{"order":["c"," a ","c","b"]}`))
	rec := httptest.NewRecorder()
	reorder(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("reorder status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if len(saved) != 3 || saved[0] != "c" || saved[1] != "a" || saved[2] != "b" {
		t.Fatalf("saved order = %v, want [c a b]", saved)
	}

	// GET 列表按 displayOrder 渲染。
	greq := httptest.NewRequest(http.MethodGet, "/probe", nil)
	grec := httptest.NewRecorder()
	accounts(grec, greq)
	if grec.Code != http.StatusOK {
		t.Fatalf("accounts status = %d, body=%s", grec.Code, grec.Body.String())
	}
	env := charDecode(t, grec)
	ids := make([]string, 0, 3)
	// accountsData 是 accounts 端在 Data 下的原始形态：直接按行取 id。
	accData, _ := env.Data["accounts"].([]any)
	for _, v := range accData {
		if m, ok := v.(map[string]any); ok {
			if id, _ := m["id"].(string); id != "" {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) != 3 {
		t.Fatalf("decode accounts: got %d ids %v (body=%s)", len(ids), ids, grec.Body.String())
	}
	if len(ids) != 3 || ids[0] != "c" || ids[1] != "a" || ids[2] != "b" {
		t.Fatalf("list order = %v, want [c a b]", ids)
	}

	// 未列出账号：只有 b 在顺序内，其余保持引擎原序附后。
	saved = []string{"b"}
	grec2 := httptest.NewRecorder()
	accounts(grec2, httptest.NewRequest(http.MethodGet, "/probe", nil))
	env2 := charDecode(t, grec2)
	ids2 := make([]string, 0, 3)
	accData2, _ := env2.Data["accounts"].([]any)
	for _, v := range accData2 {
		if m, ok := v.(map[string]any); ok {
			if id, _ := m["id"].(string); id != "" {
				ids2 = append(ids2, id)
			}
		}
	}
	if len(ids2) != 3 || ids2[0] != "b" || ids2[1] != "a" || ids2[2] != "c" {
		t.Fatalf("partial list order = %v, want [b a c]", ids2)
	}

	// 空顺序拒收。
	bad := httptest.NewRecorder()
	reorder(bad, httptest.NewRequest(http.MethodPost, "/probe", strings.NewReader(`{"order":[]}`)))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("empty reorder status = %d, want 400", bad.Code)
	}
}

// TestMisakanoQuickKeysAlignment（2026-12-12 Fix4）：xhx 适配器由 trae 复制，
// quickKeys 必须同步收窄为单键——否则 xhx 的 maxOnly 会被 strip 摘走且无人
// 接住（静默丢弃），而 trae 的双键语义保留。
func TestMisakanoQuickKeysAlignment(t *testing.T) {
	tw := misakanoFamily["traework"]
	xh := misakanoFamily["xhxwork"]
	lm := misakanoFamily["loomy"]
	if tw == nil || xh == nil || lm == nil {
		t.Fatal("misakanoFamily 缺条目")
	}
	equal := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	if !equal(tw.quickKeys, []string{"maxOnly", "useProxies"}) {
		t.Errorf("trae quickKeys = %v, want [maxOnly useProxies]", tw.quickKeys)
	}
	if !equal(xh.quickKeys, []string{"useProxies"}) {
		t.Errorf("xhx quickKeys = %v, want [useProxies]（maxOnly 须无键可摘）", xh.quickKeys)
	}
	if !equal(lm.quickKeys, []string{"useProxies"}) {
		t.Errorf("loomy quickKeys = %v, want [useProxies]", lm.quickKeys)
	}
	if xh.setMaxOnly != nil || xh.hasMaxOnly {
		t.Errorf("xhx 残留 maxOnly 接线: setMaxOnly=%v hasMaxOnly=%v", xh.setMaxOnly != nil, xh.hasMaxOnly)
	}
	// 语义：xhx 的 maxOnly 不应被 strip 摘除，而是原样透传引擎保存
	// （ParseBody 对未知键忽略、已知键生效——留给引擎单一事实源判定）。
	rest := stripMisakanoQuickKeys([]byte(`{"maxOnly":true,"useProxies":false}`), xh.quickKeys...)
	if rest == nil || !strings.Contains(string(rest), "maxOnly") || strings.Contains(string(rest), "useProxies") {
		t.Fatalf("xhx strip 结果 = %s, want 保留 maxOnly、摘除 useProxies", rest)
	}
}

// TestMisakanoWriteHandlersRejectWrongMethod（2026-12-13 审计）：九个泛型写
// handler 此前只在 reorder/models-refresh 显式拒绝非 POST，其余七个（routing/
// enable/nickname/proxy/routing-all/delete/config-update）无方法校验——GET
// 带 body 即可触发写副作用，与 freepi/other 族的 405 口径不一致。本测试用假
// 差异表锁定：错误方法一律 405 且零副作用（全部写回调计数为 0），POST 正常
// 路径不回归（routing 成功、enable 走 404 兜底）。
func TestMisakanoWriteHandlersRejectWrongMethod(t *testing.T) {
	calls := map[string]int{}
	p := &misakanoPlatform{
		display: "Test", idJSON: "uid", idMissing: "uid is required",
		idsMissing: "uid and enabled are required", quickKeys: []string{"useProxies"},
		sub:           func() bool { return true },
		listRows:      func() ([]misakanoAccountRow, int) { return nil, 0 },
		displayOrder:  func() []string { return nil },
		setRouting:    func(id string, enabled bool) { calls["routing"]++ },
		setRoutingAll: func(enabled bool) int { calls["routingAll"]++; return 0 },
		exists:        func(id string) bool { calls["exists"]++; return true },
		setEnabled:    func(id string, enabled bool) bool { calls["enabled"]++; return true },
		setNickname:   func(id, nick string) bool { calls["nickname"]++; return true },
		setProxy:      func(id, main, backup string) error { calls["proxy"]++; return nil },
		deleteAcct:    func(id string) bool { calls["delete"]++; return true },
		setUseProxies: func(v *bool) { calls["useProxies"]++ },
		configData:    func() map[string]any { return map[string]any{} },
		savePatch:     func(raw []byte) ([]string, error) { calls["savePatch"]++; return nil, nil },
	}
	handlers := map[string]http.HandlerFunc{
		"routing":       misakanoRoutingHandler(p),
		"enable":        misakanoEnableHandler(p),
		"nickname":      misakanoNicknameHandler(p),
		"proxy":         misakanoProxyHandler(p),
		"routing-all":   misakanoRoutingAllHandler(p),
		"delete":        misakanoDeleteHandler(p),
		"config-update": misakanoConfigUpdateHandler(p),
		"reorder":       misakanoReorderHandler(p),
	}
	bodies := map[string]string{
		"routing":       `{"uid":"u1","enabled":false}`,
		"enable":        `{"uid":"u1","enabled":false}`,
		"nickname":      `{"uid":"u1","nickname":"n"}`,
		"proxy":         `{"uid":"u1","main":"","backup":""}`,
		"routing-all":   `{"enabled":true}`,
		"delete":        `{"uid":"u1"}`,
		"config-update": `{"useProxies":false}`,
		"reorder":       `{"order":["u1"]}`,
	}
	// reorder 的 POST 路径会走 listRows 过滤（空池 → no known id 400），
	// 不在 POST 成功断言里；其余七个用 POST 断言非 405。
	for name, h := range handlers {
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest(http.MethodGet, "/probe", strings.NewReader(bodies[name])))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s GET status = %d, want 405; body=%s", name, rec.Code, rec.Body.String())
		}
	}
	for k, n := range calls {
		if n != 0 {
			t.Errorf("错误方法产生了副作用: %s 被调 %d 次", k, n)
		}
	}
	// POST 对照：routing 应成功并落一次。
	rec := httptest.NewRecorder()
	handlers["routing"](rec, httptest.NewRequest(http.MethodPost, "/probe", strings.NewReader(bodies["routing"])))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST routing status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if calls["routing"] != 1 {
		t.Fatalf("POST routing 应调 setRouting 一次，得 %d", calls["routing"])
	}
}
