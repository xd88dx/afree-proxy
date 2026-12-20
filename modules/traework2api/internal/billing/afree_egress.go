package billing

import "net/http"

// SetTransport 替换回查客户端的 Transport（afree 装配层注入动态出口）。
// 仅在装配/重载期调用，与 New/SetEgressLimiter 同为初始化阶段写点。
// 替换的是整个 *http.Client 的快照：httpDo 先在锁内取当前指针，锁外执行请求，
// 在途请求不阻塞热替换（旧指针被在途请求继续持有直至完成）。
func (c *Client) SetTransport(tr http.RoundTripper) {
	if c == nil || tr == nil {
		return
	}
	c.httpMu.Lock()
	defer c.httpMu.Unlock()
	old := c.http
	if old == nil {
		c.http = &http.Client{Timeout: c.Timeout(), Transport: tr}
		return
	}
	next := *old
	next.Transport = tr
	c.http = &next
}

// httpDo 在读锁下快照当前 http.Client 后执行请求：锁不跨网络 I/O。
func (c *Client) httpDo(req *http.Request) (*http.Response, error) {
	c.httpMu.RLock()
	hc := c.http
	c.httpMu.RUnlock()
	if hc == nil {
		hc = &http.Client{Timeout: c.Timeout()}
	}
	return hc.Do(req)
}
