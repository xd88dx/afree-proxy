package exitpool

import (
	"bufio"
	"context"
	"encoding/base64"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"
)

// 2026-12-13 审计：HTTP 代理的 Proxy-Authorization 曾用 Userinfo.String()
// （percent-encode 形态）拼 Basic 凭据，密码含 @ / ? : 等字符时发出去的就是
// 错的，代理必然回 407；应与 SOCKS5 分支同口径发解码后的原值。
func TestDialHTTPProxySendsDecodedCredentials(t *testing.T) {
	got := make(chan string, 1)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		req, err := http.ReadRequest(bufio.NewReader(c))
		if err != nil {
			return
		}
		got <- req.Header.Get("Proxy-Authorization")
		_, _ = c.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	}()

	// 密码是 p@ss:w/ord：URL 里必须转义书写，发给代理时必须是原值。
	u, err := url.Parse("http://user:p%40ss%3Aw%2Ford@" + ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := dialHTTPProxy(ctx, u, "tcp", "example.com:443")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:p@ss:w/ord"))
	select {
	case auth := <-got:
		if auth != want {
			t.Fatalf("Proxy-Authorization = %q, want %q（应发解码后的原值）", auth, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("代理未收到 CONNECT")
	}
}
