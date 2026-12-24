package freepi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 出站身份头回归（2026-12-11 用本机 free-pi-cli 0.6.35 实抓对齐）：
// 真 CLI 不设 UA（Node fetch 默认 "node"），chat 只带
// authorization + content-type + x-session-id + x-client-version + x-turn-id；
// /ads/next 另带 os/arch/locale/timezone + x-ad-context/x-ad-trigger/x-ad-layout。
func TestSendChatClientIdentityHeaders(t *testing.T) {
	var gotUA, gotVer, gotTurn, gotAdCtx string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotVer = r.Header.Get("x-client-version")
		gotTurn = r.Header.Get("x-turn-id")
		gotAdCtx = r.Header.Get("x-ad-context")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	at := sendChat(context.Background(), srv.Client(), srv.URL, []byte(`{"model":"m"}`), "k", "sess-1", "turn-1", false)
	if at.resp == nil {
		t.Fatalf("expected 200 response, got %+v", at)
	}
	defer at.resp.Body.Close()

	if gotUA != freepiUserAgent {
		t.Fatalf("User-Agent = %q, want %q", gotUA, freepiUserAgent)
	}
	if gotVer != Get().EffectiveClientVersion() {
		t.Fatalf("x-client-version = %q, want %q", gotVer, Get().EffectiveClientVersion())
	}
	if gotTurn != "turn-1" {
		t.Fatalf("x-turn-id = %q, want turn-1", gotTurn)
	}
	// x-ad-context: none（插件 b2c0d169）：relay 在 caller 像广告面时给正文
	// append 推广尾注，CLI 的 opt-out 值即 "none"——chat 每次 attempt 必带。
	if gotAdCtx != "none" {
		t.Fatalf("x-ad-context = %q, want none", gotAdCtx)
	}
}

func TestAdsNextHeadersMatchCLI(t *testing.T) {
	h := adsNextHeaders("tok", "sess-1", "turn-1")
	want := map[string]string{
		"authorization":    "Bearer tok",
		"content-type":     "application/json",
		"user-agent":       "node",
		"x-session-id":     "sess-1",
		"x-turn-id":        "turn-1",
		"x-client-version": Get().EffectiveClientVersion(),
		"x-ad-context":     "none",
		"x-ad-trigger":     "user_message",
		"x-ad-layout":      "2",
	}
	for k, v := range want {
		if got := h[k]; got != v {
			t.Fatalf("%s = %q, want %q", k, got, v)
		}
	}
	for _, k := range []string{"x-client-os", "x-client-arch", "x-client-locale", "x-client-timezone"} {
		if h[k] == "" {
			t.Fatalf("%s must be set", k)
		}
	}
	if len(h) != len(want)+4 {
		t.Fatalf("unexpected extra headers: %v", h)
	}
}

// 其余端点只带 UA（CLI 的 /me、/client-version 只有 authorization）。
func TestPlainRequestOnlyUserAgent(t *testing.T) {
	var gotUA, gotVer string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotVer = r.Header.Get("x-client-version")
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	applyUserAgent(req)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if gotUA != "node" {
		t.Fatalf("User-Agent = %q, want node", gotUA)
	}
	if gotVer != "" {
		t.Fatalf("plain request must not send x-client-version, got %q", gotVer)
	}
}
