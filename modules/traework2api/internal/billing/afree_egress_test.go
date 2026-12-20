package billing

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type blockingRT struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *blockingRT) RoundTrip(*http.Request) (*http.Response, error) {
	b.once.Do(func() { close(b.started) })
	<-b.release
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}")), Header: make(http.Header)}, nil
}

type errRT struct{ err error }

func (e errRT) RoundTrip(*http.Request) (*http.Response, error) { return nil, e.err }

// TestHTTPDoSnapshotDoesNotBlockTransportSwap 钉住：httpDo 锁外执行，
// SetTransport 在请求在途时不被阻塞；旧请求仍用旧快照完成。
func TestHTTPDoSnapshotDoesNotBlockTransportSwap(t *testing.T) {
	rt := &blockingRT{started: make(chan struct{}), release: make(chan struct{})}
	c := New(time.Second)
	c.SetTransport(rt)
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/", nil)
	done := make(chan error, 1)
	go func() {
		_, err := c.httpDo(req)
		done <- err
	}()
	<-rt.started
	swapped := make(chan struct{})
	go func() {
		c.SetTransport(errRT{err: errors.New("swapped")})
		close(swapped)
	}()
	select {
	case <-swapped:
	case <-time.After(2 * time.Second):
		t.Fatal("SetTransport blocked behind in-flight httpDo (lock spans network I/O)")
	}
	close(rt.release)
	if err := <-done; err != nil {
		t.Fatalf("in-flight request: %v", err)
	}
}
