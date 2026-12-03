package panel

import (
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
)

// 新增身份默认不参与路由（三平台统一口径）：cockpit 导入的账号落盘即携带
// pool_enabled=false，池状态透出 PoolEnabled=false；管理员在面板勾选"启用"
// 后才进入选号。登录（login.go）走同一语义。
func TestImportCockpitDefaultsPoolDisabled(t *testing.T) {
	dir := t.TempDir()
	p := New(Config{
		Version:  "test",
		APIKey:   "test-key",
		AuthDir:  dir,
		Pool:     pool.New(""),
		Upstream: fakePanelUpstream(200, `{"code":0,"data":{}}`),
	})

	// 注册宿主通知钩子：必须在 import 请求之前（SetPoolEnabled(false) 在导入内联触发）。
	observed := make(chan string, 8)
	prevObserver := auth.AccountPrefObserver
	auth.AccountPrefObserver = func(uid string) { observed <- uid }
	t.Cleanup(func() { auth.AccountPrefObserver = prevObserver })

	var buf strings.Builder
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", "accounts.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte(`[{"id":"1","uid":"u1","access_token":"at","refresh_token":"rt","email":"a@b.c","domain":"www.workbuddy.cn"}]`)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("POST", "/panel/api/import/cockpit", strings.NewReader(buf.String()))
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer test-key")
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("import: %d %s", rec.Code, rec.Body.String())
	}

	raw, err := os.ReadFile(filepath.Join(dir, "workbuddy-u1.json"))
	if err != nil {
		t.Fatal(err)
	}
	// auth 文件回归纯凭据（2026-11-17 三键外置）：三键绝不落 vendor 文件。
	for _, key := range []string{"pool_enabled", "account_enabled", "nickname_locked"} {
		if strings.Contains(string(raw), key) {
			t.Fatalf("auth file must not carry %s (host-owned pref now): %s", key, raw)
		}
	}
	// 内存默认禁用语义不丢：导入即出池，直到管理员显式启用。
	st, ok := p.cfg.Pool.Status("u1")
	if !ok || st.PoolEnabled {
		t.Fatalf("pool status must report pool_enabled=false, got %+v ok=%v", st, ok)
	}
	// 宿主通知钩子必须触发（SetPoolEnabled(false) 变更路径）。
	select {
	case uid := <-observed:
		if uid != "u1" {
			t.Fatalf("observer notified uid=%q, want u1", uid)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AccountPrefObserver was not notified on import (host would never persist the disabled pref)")
	}
}

// API Key 添加路径（add_apikey）也必须默认禁用：此前只有 login/import 调
// SetPoolEnabled(false)，静态 Key 号会被直接投入选号（2026-12-03 审计补口）。
func TestAddAPIKeyDefaultsPoolDisabled(t *testing.T) {
	pn, p, _ := apiKeyPanel(t, enterpriseUsageOK)
	rec := postAPIKey(t, pn, `{"access_token":"ck_abc123.secretpart"}`)
	if rec.Code != 200 {
		t.Fatalf("add apikey: %d %s", rec.Code, rec.Body.String())
	}
	st, ok := p.Status("apikey-abc123")
	if !ok {
		t.Fatal("added account not in pool")
	}
	if st.PoolEnabled {
		t.Fatalf("add_apikey must default pool_enabled=false, got %+v", st)
	}
}

// 热重载发现的新号（外部脚本/桌面端写入 auth 文件）同样默认不参与路由：
// 与 login/import/apikey 四条新增路径口径一致。暂存复活的号沿用原意志。
func TestReloadNewAccountDefaultsPoolDisabled(t *testing.T) {
	dir := t.TempDir()
	p := New(Config{Version: "test", AuthDir: dir, Pool: pool.New("")})

	// 显式启用意志由宿主持久层（AccountPrefProvider）表达；auth 文件只存凭据。
	prevProvider := auth.AccountPrefProvider
	auth.AccountPrefProvider = func(uid string) (poolEnabled, accountEnabled *bool, nicknameLocked bool) {
		if uid == "keep" {
			on := true
			return &on, nil, false
		}
		return nil, nil, false
	}
	t.Cleanup(func() { auth.AccountPrefProvider = prevProvider })

	if err := os.WriteFile(filepath.Join(dir, "workbuddy-new.json"),
		[]byte(`{"accessToken":"at","refreshToken":"rt","uid":"new","domain":"www.workbuddy.cn"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := p.ReloadAccounts(); err != nil {
		t.Fatal(err)
	}
	st, ok := p.cfg.Pool.Status("new")
	if !ok || st.PoolEnabled {
		t.Fatalf("reload-added account must default to pool_enabled=false, got %+v ok=%v", st, ok)
	}

	// 显式 true（导入沿用启用状态）不被热重载覆盖。
	if err := os.WriteFile(filepath.Join(dir, "workbuddy-keep.json"),
		[]byte(`{"accessToken":"at","refreshToken":"rt","uid":"keep","domain":"www.workbuddy.cn"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := p.ReloadAccounts(); err != nil {
		t.Fatal(err)
	}
	st, ok = p.cfg.Pool.Status("keep")
	if !ok || !st.PoolEnabled {
		t.Fatalf("explicit pool_enabled=true must survive reload, got %+v ok=%v", st, ok)
	}
}
