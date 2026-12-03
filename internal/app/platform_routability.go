package app

import (
	"afree-proxy/internal/gateway"
)

// 平台可路由性门（registry 查询）：gateway 批后网关经 PlatformRoutable 钩子
// 消费本判定（registry 单例在装配根）。

// platformHasRoutableCredential 报告平台当前是否至少有一个可参与请求路由的
// 凭据（各平台适配器见 platform_registry.go）。
//
// 未注册的平台返回 false（fail-closed）：此前返回 true，漏注册/拼错/遗留键
// 会让可路由性闸整体失效（2026-12-03 审计：三平台适配器漏注册即实证）。
// 空平台键（未知前缀，交由下游 400/404 判）仍放行，避免把参数错误误报成
// "平台无可用凭据"。
func platformHasRoutableCredential(platform string) bool {
	if platform == "" {
		return true
	}
	if p := platformRegistry.Lookup(platform); p != nil {
		return p.Routable()
	}
	return false
}

func init() {
	gateway.PlatformRoutable = platformHasRoutableCredential
}
