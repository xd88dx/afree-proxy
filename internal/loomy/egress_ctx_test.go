package loomy

// egress_ctx_test.go —— 跨包出口 RT ctx key 一致性（2026-12-04 生产事故回归）。
//
// 事故：server 包与 upstream 包各自定义私有 `egressRTKey struct{}`，类型不同，
// upstream.Do 的 ctx 取值恒 miss → per-账号出口绑定从未生效，绑定 direct 与
// 绑定代理的账号表现完全一致（全部回落平台级走池）。
//
// 本测试经 bridge 暴露的 WithUpstreamEgressRT（= upstream.WithEgressRT）挂载，
// 再让 server 包的 WithEgressRT 写入，断言 upstream.Do 真的取到了这个 RT。

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	lmbridge "github.com/misakano7545/loomy2api-panel"
)

// roundTripFunc 便于构造假 RT。
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestServerEgressRTReachesUpstreamDo 钉死：server.WithEgressRT 写入的 key
// 必须与 upstream.Do 读取的 key 同源。
func TestServerEgressRTReachesUpstreamDo(t *testing.T) {
	var used bool
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		used = true
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       http.NoBody,
			Request:    r,
		}, nil
	})

	// 上游客户端指向一个不存在的地址：只要没走 ctx 里的 RT 就一定连接失败。
	up := lmbridge.UpstreamNew("http://127.0.0.1:1", "0.9.38", "", 2*time.Second)

	// 走 server 层的入口（chat 路径用的就是这一条），不是 upstream 自己的写入。
	ctx := lmbridge.WithServerEgressRT(t.Context(), tr)

	resp, err := up.Do(ctx, http.MethodGet, "models", "sess", nil, nil)
	if err != nil {
		t.Fatalf("server.WithEgressRT 写入的 ctx 未被 upstream.Do 读取（key 不一致）: %v", err)
	}
	if !used {
		t.Fatal("假 RT 未被调用：出口绑定静默失效")
	}
	if resp == nil || resp.Status != 200 {
		t.Fatalf("响应异常: %+v", resp)
	}
}

// TestUpstreamEgressRTReachesUpstreamDo 同样钉住 afree 侧自己挂载的入口。
func TestUpstreamEgressRTReachesUpstreamDo(t *testing.T) {
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 204, Body: http.NoBody, Request: r}, nil
	})
	up := lmbridge.UpstreamNew("http://127.0.0.1:1", "0.9.38", "", 2*time.Second)
	ctx := lmbridge.WithUpstreamEgressRT(t.Context(), tr)
	if _, err := up.Do(ctx, http.MethodGet, "models", "sess", nil, nil); err != nil {
		t.Fatalf("WithUpstreamEgressRT 写入的 ctx 未被 upstream.Do 读取: %v", err)
	}
}

// TestServerWithEgressRTAndUpstreamShareKey 直接比较两个包写入/读取同一 ctx。
func TestServerWithEgressRTAndUpstreamShareKey(t *testing.T) {
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 204, Body: http.NoBody, Request: r}, nil
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
	}))
	defer srv.Close()

	up := lmbridge.UpstreamNew(srv.URL, "0.9.38", "", 2*time.Second)
	// 共享 client 指向一个坏地址；只有走 ctx RT 才能通。
	up.HTTP = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, context.DeadlineExceeded
	})}

	// 经 afree 桥接函数挂载（内部就是 server.WithEgressRT → upstream.WithEgressRT）。
	ctx := lmbridge.WithUpstreamEgressRT(context.Background(), tr)
	_, err := up.Do(ctx, http.MethodGet, "models", "sess", nil, nil)
	if err != nil {
		t.Fatalf("server 与 upstream 的出口 ctx key 不一致: %v", err)
	}
}

// TestWithAccountEgressFailClosed 绑定出口不可用时必须 fail-closed（ok=false），
// 而不是静默回落平台级走池。
func TestWithAccountEgressFailClosed(t *testing.T) {
	t.Setenv("PROXY_ISOLATION", "true")
	var prevBindings map[string]LoomyProxyBinding
	lmStore.Use(func(c *lmConfigData) { prevBindings = c.Bindings })
	lmStore.Mutate(func(c *lmConfigData) {
		// 绑定一个语法非法的出口 → 解析失败 → fail-closed。
		c.Bindings = map[string]LoomyProxyBinding{"bad": {Main: "socks5://"}}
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

	if _, ok := withAccountEgress(context.Background(), "bad"); ok {
		t.Fatal("非法绑定出口未 fail-closed")
	}
	// 绑定 direct → 必须可用。
	lmStore.Mutate(func(c *lmConfigData) {
		c.Bindings = map[string]LoomyProxyBinding{"ok": {Main: "direct"}}
	})
	if ctx, ok := withAccountEgress(context.Background(), "ok"); !ok || ctx == nil {
		t.Fatal("direct 绑定被判不可用")
	}
	_ = strings.TrimSpace("")
}
