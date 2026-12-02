package kit

// port.go —— 进程实际监听端口（2026-12-02，xhxwork 浏览器 OAuth 环回回调用）。
//
// main.go 解析 -port/PORT 后由 StartProxy 注入；需要拼「浏览器可回连」地址的
// 子系统（目前只有 xhxwork 的 http://127.0.0.1:<port>/auth/callback）从这里取，
// 避免把默认端口写死到各平台包。

import "sync/atomic"

var proxyPort atomic.Int64

// SetProxyPort 记录实际监听端口（StartProxy 早期调用一次；非法值忽略）。
func SetProxyPort(p int) {
	if p > 0 && p < 65536 {
		proxyPort.Store(int64(p))
	}
}

// ProxyPort 返回实际监听端口；未注入时回落 3457（与 main.go 默认值一致）。
func ProxyPort() int {
	if p := proxyPort.Load(); p > 0 {
		return int(p)
	}
	return 3457
}
