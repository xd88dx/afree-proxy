package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

type stubTransport struct {
	closed *atomic.Int32
}

func (s *stubTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: http.NoBody, Header: make(http.Header)}, nil
}

func (s *stubTransport) CloseIdleConnections() { s.closed.Add(1) }

func TestTraeWirePoolLRUEvicts(t *testing.T) {
	closed := &atomic.Int32{}
	p := newTraeWirePool(time.Second)
	p.newTR = func(func(context.Context, string, string) (net.Conn, error), time.Duration, time.Duration) http.RoundTripper {
		return &stubTransport{closed: closed}
	}
	for i := 0; i < traeWirePoolMax+5; i++ {
		p.get(fmt.Sprintf("http://127.0.0.1:%d", 10000+i))
	}
	if got := p.len(); got != traeWirePoolMax {
		t.Fatalf("pool size = %d, want %d", got, traeWirePoolMax)
	}
	if closed.Load() < 5 {
		t.Fatalf("evicted closes = %d, want >=5", closed.Load())
	}
	// touch MRU：继续插入新键应淘汰最久未用而非刚用的。
	p.get("http://127.0.0.1:10005")
	for i := 0; i < 5; i++ {
		p.get(fmt.Sprintf("http://127.0.0.1:%d", 20000+i))
	}
	if !p.has("http://127.0.0.1:10005") {
		t.Fatal("recently used entry was evicted")
	}
	p.CloseIdleConnections()
	if closed.Load() <= 0 {
		t.Fatal("CloseIdleConnections did not forward to transports")
	}
}
