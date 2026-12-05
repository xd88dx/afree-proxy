package inprocpipe

// inprocpipe —— 进程内 HTTP 管道（2026-12-05）。
//
// 三个 misakano 面板族平台（traework/xhxwork/loomy）的跨端点调用器此前用
// captureResponse 同步跑引擎 handler、整包缓冲后返回 *http.Response——无论
// 网关要不要流式，引擎都必须先跑完。这里改成 io.Pipe：handler 在独立
// goroutine 里写，RoundTrip 在首个 WriteHeader/Write 时即返回响应，body
// 由调用方边读边转发。
//
// 缓冲与否交给调用方决定：网关 bufferedStreamCaller 会读全再回放（缓冲
// 模式），handleAnthropicStreamWithUsage / chatStreamToResponses 则逐帧
// 消费（真流式模式）。本包不感知模式。

import (
	"fmt"
	"io"
	"net/http"
	"sync"
)

// RoundTrip 把一次进程内 ServeHTTP 变成可流式读取的 *http.Response。
// 返回时状态码与响应头已就绪（引擎首次 WriteHeader/Write 之后），body 为
// 管道读端：引擎边写、调用方边读，天然背压。
func RoundTrip(req *http.Request, h http.Handler) (*http.Response, error) {
	if h == nil {
		return nil, fmt.Errorf("in-process handler unavailable")
	}
	pr, pw := io.Pipe()
	w := &pipeWriter{header: http.Header{}, writer: pw, ready: make(chan struct{})}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				// 同步调用时 panic 由 net/http 兜住；goroutine 里必须自己兜，
				// 否则整个进程崩掉。转成读端错误交给调用方。
				pw.CloseWithError(fmt.Errorf("in-process handler panic: %v", r))
				w.markReady(http.StatusInternalServerError)
			} else {
				pw.Close()
				// 引擎什么都没写（隐式 200 空响应）：唤醒等待方。
				w.markReady(http.StatusOK)
			}
		}()
		h.ServeHTTP(w, req)
	}()

	select {
	case <-w.ready:
		return &http.Response{
			StatusCode: w.status(),
			Status:     fmt.Sprintf("%d %s", w.status(), http.StatusText(w.status())),
			Header:     w.snapshot(),
			Body:       pr,
			Request:    req,
		}, nil
	case <-req.Context().Done():
		_ = pw.CloseWithError(req.Context().Err())
		_ = pr.CloseWithError(req.Context().Err())
		return nil, req.Context().Err()
	}
}

type pipeWriter struct {
	mu        sync.Mutex
	header    http.Header
	code      int
	headerSnp http.Header
	ready     chan struct{}
	writer    *io.PipeWriter
}

func (w *pipeWriter) Header() http.Header {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.header
}

func (w *pipeWriter) WriteHeader(code int) {
	w.markReady(code)
}

func (w *pipeWriter) Write(b []byte) (int, error) {
	w.markReady(http.StatusOK)
	return w.writer.Write(b)
}

// Flush 是空操作：io.Pipe 的 Write 阻塞到读端消费，本身就是逐块交付。
func (w *pipeWriter) Flush() {}

// markReady 首次调用时定格状态码与响应头快照，并唤醒 RoundTrip。
func (w *pipeWriter) markReady(code int) {
	w.mu.Lock()
	if w.headerSnp != nil {
		w.mu.Unlock()
		return
	}
	w.code = code
	w.headerSnp = w.header.Clone()
	close(w.ready)
	w.mu.Unlock()
}

func (w *pipeWriter) status() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.code == 0 {
		return http.StatusOK
	}
	return w.code
}

func (w *pipeWriter) snapshot() http.Header {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.headerSnp == nil {
		return http.Header{}
	}
	return w.headerSnp
}
