package billing

import "net/http"

// SetTransport 替换回查客户端的 Transport（afree 装配层注入动态出口）。
// 仅在装配/重载期调用，与 New/SetEgressLimiter 同为初始化阶段写点。
func (c *Client) SetTransport(tr http.RoundTripper) {
	if c == nil || tr == nil {
		return
	}
	c.httpMu.Lock()
	defer c.httpMu.Unlock()
	if c.http == nil {
		c.http = &http.Client{Timeout: c.Timeout()}
	}
	c.http.Transport = tr
}

// httpDo 在读锁下取用当前 http.Client 并完成 Do：装配/热重载替换 Transport
// 与在途请求互斥，避免并发读写 *http.Client.Transport（-race）。
func (c *Client) httpDo(req *http.Request) (*http.Response, error) {
	c.httpMu.RLock()
	hc := c.http
	if hc == nil {
		hc = &http.Client{Timeout: c.Timeout()}
	}
	resp, err := hc.Do(req)
	c.httpMu.RUnlock()
	return resp, err
}
