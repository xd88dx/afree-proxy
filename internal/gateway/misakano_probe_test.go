package gateway

import (
	"testing"

	"afree-proxy/internal/loomy"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// misakano 探测链回归（2026-12-02 审计缺陷 A 修复）：跨端点探测 caller 把
// params 直发进程内引擎管道，不经 ServeChat——对外前缀必须在闭包里翻译成
// 引擎形态。caller 闭包与 ServeChat 主路径共用域包翻译函数，本测试锁定该
// 契约（前置的子系统装配闸使 caller 闭包无法在单测内直达，翻译函数即契约
// 载体）。
func TestMisakanoProbeModelTranslationContract(t *testing.T) {
	cases := []struct {
		name string
		ext  string
		want string
	}{
		{"traework-cn", "twcn:glm-5.2", "cn:glm-5.2"},
		{"traework-intl", "twgb:glm-5.2", "intl:glm-5.2"},
		{"xhxwork", "stxhx:glm-5.2", "cn:glm-5.2"},
		{"loomy", "loomy:spark-x", "spark-x"},
		{"loomy-imodel", "loomy:imodel/spark-x", "imodel/spark-x"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			var ok bool
			switch {
			case traework.IsPlatformModel(tc.ext):
				got, ok = traework.ToEngineModel(tc.ext)
			case xhxwork.IsPlatformModel(tc.ext):
				got, ok = xhxwork.ToEngineModel(tc.ext)
			case loomy.IsPlatformModel(tc.ext):
				got, ok = loomy.StripModel(tc.ext)
			default:
				t.Fatalf("no platform caller matches %q", tc.ext)
			}
			if !ok {
				t.Fatalf("translation failed for %q", tc.ext)
			}
			if got != tc.want {
				t.Fatalf("translate %q = %q, want %q", tc.ext, got, tc.want)
			}
		})
	}
}

func TestMisakanoProbeCallersRejectForeignPrefix(t *testing.T) {
	for _, fn := range []func(string) (platformChatCall, bool){traeworkCaller, xhxworkCaller, loomyCaller} {
		if pc, ok := fn("cline:deepseek-v4.1-flash"); ok || pc != nil {
			t.Fatalf("foreign prefix must not match platform caller")
		}
	}
}
