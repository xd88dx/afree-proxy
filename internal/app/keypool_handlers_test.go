package app

// keypool_handlers_test.go —— P3-1 迁移后的语义验收（2026-12-03）。
//
// 目标：三个 key 池平台（zen/other/freepi）的路由开关、批量开关、代理绑定、
// 清空绑定、删除五个端点，迁移到 internal/keypool 后必须保持：
//   1. HTTP 状态码与响应文案逐字一致；
//   2. 配置落点一致（routing/binding/nickname 的键与清理纪律）；
//   3. 越界/坏 JSON/未知子平台 的失败分支一致。
//
// 第三方复跑：go test ./internal/app -run TestKeypoolHandlers -count=1 -v

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"afree-proxy/internal/freepi"
	"afree-proxy/internal/other"
)

func postKeypool(t *testing.T, h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return rec
}

func keypoolResp(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("response not JSON: %v body=%s", err, rec.Body.String())
	}
	return m
}

// ---- zen ----

func setupKeypoolZen(t *testing.T) {
	t.Helper()
	setupZenProbeTest(t, func(w http.ResponseWriter, r *http.Request) {})
	cfg := *getZenConfig()
	cfg.Keys = []string{"sk-a", "sk-b"}
	cfg.KeyRoutingEnabled = map[string]bool{"sk-a": true, "sk-b": false}
	cfg.KeyBindings = nil
	cfg.KeyNicknames = map[string]string{"sk-a": "甲"}
	setZenConfig(&cfg)
}

func TestKeypoolHandlersZen(t *testing.T) {
	setupKeypoolZen(t)

	rec := postKeypool(t, handleZenKeySetRouting, `{"index":1,"enabled":true}`)
	if rec.Code != 200 {
		t.Fatalf("routing: %d %s", rec.Code, rec.Body.String())
	}
	if got := keypoolResp(t, rec)["message"]; got != "key #2 routing enabled=true" {
		t.Fatalf("message=%v", got)
	}
	if !getZenConfig().KeyRoutingEnabled["sk-b"] {
		t.Fatal("routing not persisted")
	}

	rec = postKeypool(t, handleZenKeySetRoutingAll, `{"enabled":false}`)
	if got := keypoolResp(t, rec)["message"]; got != "routing enabled=false on 2 key(s)" {
		t.Fatalf("all message=%v", got)
	}
	if getZenConfig().KeyRoutingEnabled["sk-a"] || getZenConfig().KeyRoutingEnabled["sk-b"] {
		t.Fatal("routing-all not persisted")
	}

	rec = postKeypool(t, handleZenKeySetProxy, `{"index":0,"main":"direct","backup":""}`)
	if rec.Code != 200 {
		t.Fatalf("proxy: %d %s", rec.Code, rec.Body.String())
	}
	if getZenConfig().KeyBindings["sk-a"].Main != "direct" {
		t.Fatalf("binding not persisted: %+v", getZenConfig().KeyBindings)
	}

	rec = postKeypool(t, handleZenKeyClearProxies, `{}`)
	if got := keypoolResp(t, rec)["message"]; got != "Cleared bindings on 1 key(s)" {
		t.Fatalf("clear message=%v", got)
	}
	if len(getZenConfig().KeyBindings) != 0 {
		t.Fatal("bindings not cleared")
	}

	rec = postKeypool(t, handleZenKeyDelete, `{"index":0}`)
	if got := keypoolResp(t, rec)["message"]; got != "key #1 deleted" {
		t.Fatalf("delete message=%v", got)
	}
	cfg := getZenConfig()
	if len(cfg.Keys) != 1 || cfg.Keys[0] != "sk-b" {
		t.Fatalf("keys=%v", cfg.Keys)
	}
	if _, ok := cfg.KeyRoutingEnabled["sk-a"]; ok {
		t.Fatal("routing of deleted key not cleaned")
	}
	if _, ok := cfg.KeyNicknames["sk-a"]; ok {
		t.Fatal("nickname of deleted key not cleaned")
	}

	rec = postKeypool(t, handleZenKeyDelete, `{"index":99}`)
	if rec.Code != 400 || keypoolResp(t, rec)["error"] != "key index out of range" {
		t.Fatalf("out-of-range: %d %s", rec.Code, rec.Body.String())
	}
	rec = postKeypool(t, handleZenKeyDelete, `{bad`)
	if rec.Code != 400 || keypoolResp(t, rec)["error"] != "invalid JSON" {
		t.Fatalf("bad json: %d %s", rec.Code, rec.Body.String())
	}
}

// ---- freepi ----

func setupKeypoolFreepi(t *testing.T) {
	t.Helper()
	t.Setenv("DATA_DIR", testDataDir(t))
	prev := freepi.Get()
	prevPath := freepi.ConfigPath
	freepi.ConfigPath = filepath.Join(t.TempDir(), "freepi-config.json")
	t.Cleanup(func() {
		freepi.Set(prev)
		freepi.ConfigPath = prevPath
	})
	c := freepi.DefaultConfig()
	c.Keys = []string{"jwt-a", "jwt-b"}
	c.KeyRoutingEnabled = map[string]bool{"jwt-a": true, "jwt-b": false}
	c.KeyBindings = nil
	c.KeyNicknames = map[string]string{"jwt-a": "甲"}
	freepi.Set(c)
}

func TestKeypoolHandlersFreepi(t *testing.T) {
	setupKeypoolFreepi(t)

	rec := postKeypool(t, handleFreepiKeySetRouting, `{"index":1,"enabled":true}`)
	if rec.Code != 200 || keypoolResp(t, rec)["message"] != "key #2 routing enabled=true" {
		t.Fatalf("routing: %d %s", rec.Code, rec.Body.String())
	}
	if !freepi.Get().KeyRoutingEnabled["jwt-b"] {
		t.Fatal("routing not persisted")
	}

	rec = postKeypool(t, handleFreepiKeySetProxy, `{"index":0,"main":"direct","backup":""}`)
	if rec.Code != 200 || keypoolResp(t, rec)["message"] != "Key proxy binding saved" {
		t.Fatalf("proxy: %d %s", rec.Code, rec.Body.String())
	}
	if freepi.Get().KeyBindings["jwt-a"].Main != "direct" {
		t.Fatalf("binding not persisted: %+v", freepi.Get().KeyBindings)
	}

	rec = postKeypool(t, handleFreepiKeyClearProxies, `{}`)
	data, _ := keypoolResp(t, rec)["data"].(map[string]any)
	if data == nil || data["cleared"] != float64(1) {
		t.Fatalf("clear data=%v", keypoolResp(t, rec))
	}

	rec = postKeypool(t, handleFreepiKeyDelete, `{"index":0}`)
	if keypoolResp(t, rec)["message"] != "key #1 deleted" {
		t.Fatalf("delete: %s", rec.Body.String())
	}
	c := freepi.Get()
	if len(c.Keys) != 1 || c.Keys[0] != "jwt-b" {
		t.Fatalf("keys=%v", c.Keys)
	}
	if _, ok := c.KeyNicknames["jwt-a"]; ok {
		t.Fatal("nickname not cleaned")
	}
	if _, ok := c.KeyRoutingEnabled["jwt-a"]; ok {
		t.Fatal("routing not cleaned")
	}
}

// ---- other ----

func setupKeypoolOther(t *testing.T) {
	t.Helper()
	t.Setenv("DATA_DIR", testDataDir(t))
	prev := other.Get()
	prevPath := other.ConfigPath
	other.ConfigPath = filepath.Join(t.TempDir(), "other-config.json")
	t.Cleanup(func() {
		other.Set(prev)
		other.ConfigPath = prevPath
	})
	other.Set(&other.Config{Platforms: []other.Platform{{
		Slug:              "sub",
		Name:              "Sub",
		Prefix:            "osub",
		Keys:              []string{"ka", "kb"},
		KeyRoutingEnabled: map[string]bool{"ka": true, "kb": false},
		KeyBindings:       nil,
		KeyNicknames:      map[string]string{"ka": "甲"},
	}}})
}

func TestKeypoolHandlersOther(t *testing.T) {
	setupKeypoolOther(t)

	rec := postKeypool(t, handleOtherKeySetRouting, `{"slug":"sub","index":1,"enabled":true}`)
	if rec.Code != 200 || keypoolResp(t, rec)["message"] != "key #2 routing enabled=true" {
		t.Fatalf("routing: %d %s", rec.Code, rec.Body.String())
	}
	if !other.PlatformBySlug("sub").KeyRoutingEnabled["kb"] {
		t.Fatal("routing not persisted")
	}

	rec = postKeypool(t, handleOtherKeySetProxy, `{"slug":"sub","index":0,"main":"direct","backup":""}`)
	if rec.Code != 200 || keypoolResp(t, rec)["message"] != "Key proxy binding saved" {
		t.Fatalf("proxy: %d %s", rec.Code, rec.Body.String())
	}
	if other.PlatformBySlug("sub").KeyBindings["ka"].Main != "direct" {
		t.Fatalf("binding not persisted: %+v", other.PlatformBySlug("sub").KeyBindings)
	}

	rec = postKeypool(t, handleOtherKeyClearProxies, `{"slug":"sub"}`)
	data, _ := keypoolResp(t, rec)["data"].(map[string]any)
	if data == nil || data["cleared"] != float64(1) {
		t.Fatalf("clear data=%v", keypoolResp(t, rec))
	}

	rec = postKeypool(t, handleOtherKeyDelete, `{"slug":"sub","index":0}`)
	if keypoolResp(t, rec)["message"] != "key #1 deleted" {
		t.Fatalf("delete: %s", rec.Body.String())
	}
	p := other.PlatformBySlug("sub")
	if len(p.Keys) != 1 || p.Keys[0] != "kb" {
		t.Fatalf("keys=%v", p.Keys)
	}
	if _, ok := p.KeyNicknames["ka"]; ok {
		t.Fatal("nickname not cleaned")
	}

	rec = postKeypool(t, handleOtherKeySetRouting, `{"slug":"nope","index":0,"enabled":true}`)
	if rec.Code != 404 || keypoolResp(t, rec)["error"] != "platform not found: nope" {
		t.Fatalf("unknown slug: %d %s", rec.Code, rec.Body.String())
	}
}
