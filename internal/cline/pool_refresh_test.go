package cline

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"afree-proxy/internal/kit"
)

type fakeRT func(*http.Request) (*http.Response, error)

func (f fakeRT) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// 2026-12-13 审计：出口 client 是池内共享缓存对象（无 Timeout），刷新路径又没有
// 会话路径那种请求级看门狗——黑洞出口下刷新永不返回，单飞表项常驻，该账号的
// 请求协程全部卡在 <-c.done。刷新 client 副本必须带总超时。
func TestRefreshTimesOutOnBlackholeExit(t *testing.T) {
	oldTimeout := clineRefreshTimeout
	clineRefreshTimeout = 200 * time.Millisecond
	t.Cleanup(func() { clineRefreshTimeout = oldTimeout })

	// 黑洞出口：连接建立后永不应答，直到客户端放弃（请求 ctx 被取消）。
	blackhole := fakeRT(func(r *http.Request) (*http.Response, error) {
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	shared := &http.Client{Transport: blackhole} // 池内共享出口 client 的形态：无 Timeout

	done := make(chan error, 1)
	go func() {
		_, err := RefreshClineTokenWithClient(boundedRefreshClient(shared), "rt")
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("黑洞出口应返回错误")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("黑洞出口下刷新未在超时内返回：请求协程会永久卡在 <-c.done")
	}
	if shared.Timeout != 0 {
		t.Fatal("不得改动池内共享的缓存 client")
	}
}

// 上游返回轮换后的 refreshToken 时，配置文件必须跟着落盘：只留在内存里的话，
// 重启后 LoadPool 读到的还是旧 token，拿它换新会被拒 → 账号被标 expired。
func TestRefreshPersistsRotatedRefreshToken(t *testing.T) {
	oldPool, oldUsage, oldHost, oldClient := pool, poolUsage, Host.UseProxies, kit.HTTPClient
	oldData, oldUsagePath := DataPathOverride, UsagePathOverride
	t.Cleanup(func() {
		pool, poolUsage = oldPool, oldUsage
		Host.UseProxies, kit.HTTPClient = oldHost, oldClient
		DataPathOverride, UsagePathOverride = oldData, oldUsagePath
		poolLoadFailed = false
	})
	dir := t.TempDir()
	path := filepath.Join(dir, "cline-config.json")
	DataPathOverride, UsagePathOverride = path, filepath.Join(dir, "cline-state.json")
	t.Setenv("DISABLE_DIRECT", "")
	off := false
	Host.UseProxies = func() *bool { return &off } // 未绑定 + 不走池 → 直连 kit.HTTPClient
	kit.HTTPClient = &http.Client{Transport: fakeRT(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{},
			Body: io.NopCloser(strings.NewReader(
				`{"data":{"accessToken":"at-new","refreshToken":"rt-rotated"}}`)),
		}, nil
	})}
	poolUsage = &PoolUsageData{}

	acc := &Account{AccountID: "a1", RefreshToken: "rt-old"}
	pool = &AccountPool{Accounts: []*Account{acc}}
	PoolMu.Lock()
	SavePoolLocked() // 添加账号时的盘上形态
	PoolMu.Unlock()

	if err := doRefreshAccountToken(acc); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "rt-rotated") || strings.Contains(string(raw), "rt-old") {
		t.Fatalf("轮换后的 refreshToken 未落盘，重启后账号会被旧 token 判死：%s", raw)
	}
}

// 2026-12-13 审计：配置文件读不出来（非不存在）时内存是空池，此前下一次任何保存
// 都会把盘上的全部凭据覆盖掉。现在锁住落盘；文件不存在（全新部署）不受影响。
func TestPoolSaveBlockedWhenConfigUnreadable(t *testing.T) {
	oldPool, oldData := pool, DataPathOverride
	t.Cleanup(func() {
		pool, DataPathOverride = oldPool, oldData
		poolLoadFailed = false
	})
	dir := t.TempDir()
	asDir := filepath.Join(dir, "as-dir") // 目录：ReadFile 报错且不是 ENOENT
	if err := os.Mkdir(asDir, 0o755); err != nil {
		t.Fatal(err)
	}

	DataPathOverride = asDir
	pool = nil
	PoolMu.Lock()
	p := loadPoolLocked()
	SavePoolLocked()
	PoolMu.Unlock()
	if !poolLoadFailed {
		t.Fatal("配置读失败后未锁住落盘")
	}
	if len(p.Accounts) != 0 {
		t.Fatalf("应以空池启动，got %d 个账号", len(p.Accounts))
	}
	if st, err := os.Stat(asDir); err != nil || !st.IsDir() {
		t.Fatal("读失败后仍落盘：盘上凭据会被空池覆盖")
	}

	// 数据卷稍后就绪：pool 未被缓存成空池，下一次 LoadPool 重试读取即自愈。
	recovered := filepath.Join(dir, "recovered.json")
	if err := os.WriteFile(recovered, []byte(`{"Accounts":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	DataPathOverride = recovered
	PoolMu.Lock()
	loadPoolLocked()
	SavePoolLocked() // 读取成功后保存必须恢复
	PoolMu.Unlock()
	if poolLoadFailed {
		t.Fatal("读取成功后未解除落盘锁")
	}
	var saved map[string]any
	if raw, err := os.ReadFile(recovered); err != nil || json.Unmarshal(raw, &saved) != nil {
		t.Fatalf("读取成功后应能正常落盘：%v %q", err, raw)
	}

	DataPathOverride = filepath.Join(dir, "fresh.json") // 全新部署：文件不存在
	pool = nil
	PoolMu.Lock()
	loadPoolLocked()
	SavePoolLocked()
	PoolMu.Unlock()
	if poolLoadFailed {
		t.Fatal("文件不存在不应锁住落盘")
	}
	if _, err := os.Stat(DataPathOverride); err != nil {
		t.Fatalf("全新部署应能正常落盘：%v", err)
	}
}
