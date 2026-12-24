package app

// panel_bridge.go —— panel 包（P4）的 app 侧消费面桥接：apiResponse/writeAPI/
// adminCORS/adminAuthMiddleware/HandleAdminHTML 等的别名转发。

import (
	"net/http"

	"afree-proxy/internal/panel"
)

type apiResponse = panel.ApiResponse

func writeAPI(w http.ResponseWriter, status int, resp apiResponse) {
	panel.WriteAPI(w, status, resp)
}

func WriteAPI(w http.ResponseWriter, status int, resp apiResponse) {
	panel.WriteAPI(w, status, resp)
}

func adminCORS(h http.HandlerFunc) http.HandlerFunc { return panel.AdminCORS(h) }

func AdminAuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return panel.AdminAuthMiddleware(next)
}

// ---- 小写别名（供 admin_zen/other/proxy 等引用小写名的文件使用）----

func adminAuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return panel.AdminAuthMiddleware(next)
}
