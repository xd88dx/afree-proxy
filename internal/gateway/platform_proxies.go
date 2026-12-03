package gateway

// 各平台「未绑定凭据是否走共享代理池」开关的统一读写入口。
//
// 2026-12-03 Phase 2：不再逐平台 switch——各平台在装配根注册 Descriptor 并
// 实现 platform.UseProxiesSwitch；本文件只查 platform.Default。新增平台无需
// 改这里（此前 8 平台 × 读写两处 = 16 个分支，漏一处即开关静默失效）。

import "afree-proxy/internal/platform"

func platformUseProxies(kind string) *bool {
	if s, ok := platform.Default.Lookup(kind).(platform.UseProxiesSwitch); ok {
		return s.UseProxies()
	}
	return nil
}

func setPlatformUseProxies(kind string, v *bool) {
	if s, ok := platform.Default.Lookup(kind).(platform.UseProxiesSwitch); ok {
		s.SetUseProxies(v)
	}
}

// PlatformUseProxies / SetPlatformUseProxies 导出面（装配根别名消费）。
func PlatformUseProxies(kind string) *bool    { return platformUseProxies(kind) }
func SetPlatformUseProxies(k string, v *bool) { setPlatformUseProxies(k, v) }
