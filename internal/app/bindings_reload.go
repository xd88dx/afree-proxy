package app

// bindings_reload.go 绑定段热重载入口（2026-12-24 主备同步事故根治）。
//
// 场景：iStore 主实例 failover 改绑写进各平台配置文件，同步脚本把文件
// 原子写（临时文件+rename）到备机后调本接口，备机只重读各平台绑定段、
// 不重启进程、不中断在途请求、不清冷却/记账等运行态。结构性配置变更
// （key/账号增删等）不在本接口范围，仍走同步脚本的重启路径。
//
// 全平台覆盖：cline/zen/other/freepi/workbuddy/traework/xhxwork/loomy。
// 单平台文件损坏只报该平台错误、其旧绑定继续生效，不连累其他平台；
// 响应逐平台给条数/错误，同步脚本据此确认生效。

import (
	"log"
	"net/http"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/codearts"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/panel"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/xhxwork"
	"afree-proxy/internal/zen"
)

// POST /admin/api/bindings/reload
func handleBindingsReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		panel.WriteAPI(w, http.StatusMethodNotAllowed, panel.ApiResponse{Error: "method not allowed"})
		return
	}
	type result struct {
		Count int    `json:"count"`
		Error string `json:"error,omitempty"`
	}
	platforms := []struct {
		name string
		fn   func() (int, error)
	}{
		{"cline", cline.ReloadAccountBindings},
		{"zen", zen.ReloadKeyBindings},
		{"other", other.ReloadKeyBindings},
		{"freepi", freepi.ReloadKeyBindings},
		{"workbuddy", workbuddy.ReloadProxyBindings},
		{"traework", traework.ReloadBindings},
		{"xhxwork", xhxwork.ReloadBindings},
		{"loomy", loomy.ReloadBindings},
		{"codearts", codearts.ReloadBindings},
	}
	out := map[string]result{}
	failed := 0
	for _, p := range platforms {
		n, err := p.fn()
		res := result{Count: n}
		if err != nil {
			res.Error = err.Error()
			failed++
			log.Printf("bindings reload %s: %v (old bindings kept)", p.name, err)
		}
		out[p.name] = res
	}
	log.Printf("bindings reload done: %d/%d platforms ok", len(platforms)-failed, len(platforms))
	panel.WriteAPI(w, http.StatusOK, panel.ApiResponse{
		Success: failed == 0,
		Message: "bindings reloaded",
		Data:    map[string]any{"platforms": out},
	})
}
