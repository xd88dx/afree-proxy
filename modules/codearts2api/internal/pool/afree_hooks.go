package pool

// afree_hooks.go —— afree 宿主注入点（re-vendor 整文件保留）。

import (
	"time"

	"codearts2api/internal/upstream"
)

var (
	// RoutingAllowed 反代开关选号过滤（nil=全参与）。
	RoutingAllowed func(uid string) bool
	// AccountAddedHook 新增身份钩子（默认禁用落盘）。
	AccountAddedHook func(uid string)
	// ClientFactory per-账号出站客户端工厂（出口绑定接管；nil=默认直连构造）。
	ClientFactory func(uid string) *upstream.Client
	// ObserveAccount 请求日志账号观测。
	ObserveAccount func(uid string)
	// UnableForce 全冷却兜底开关。
	UnableForce func() bool
)

func routingOK(uid string) bool { return RoutingAllowed == nil || RoutingAllowed(uid) }

func clientFor(uid string, timeout time.Duration) *upstream.Client {
	if ClientFactory != nil {
		if c := ClientFactory(uid); c != nil {
			return c
		}
	}
	return upstream.New(timeout)
}

// DisplayName 账号显示名：已有 user_name 优先，空时解 refresh_token 身份。
func DisplayName(userName, refreshToken string) string {
	if userName != "" {
		return userName
	}
	return upstream.IdentityFromRefreshToken(refreshToken)
}
