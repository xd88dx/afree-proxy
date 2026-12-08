package traework

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	twbridge "traework2api"
)

// 公网反代会带 X-Forwarded-For；vendor 面板的「空密钥只信本机」会因此 401，
// afree 网关层必须在 /admin/<x>/ 重写时剥掉转发头。空账号应走到 404，不能
// 回到 401（401 会让前端 mkPanelApi 直接 location.reload）。
func TestAdminHandlerStripsForwardedHeaders(t *testing.T) {
	p := twbridge.PoolNew(filepath.Join(t.TempDir(), "state.json"))
	pn := twbridge.PanelNew(twbridge.PanelConfig{Pool: p, APIKey: ""})
	s := &Subsystem{Pnl: pn}

	req := httptest.NewRequest(http.MethodPost, "/admin/traework/api/accounts/nope/balance", nil)
	req.RemoteAddr = "10.0.0.9:1234"
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	rec := httptest.NewRecorder()
	s.AdminHandler()(rec, req)

	if rec.Code == http.StatusUnauthorized {
		t.Fatalf("forwarded headers must be stripped after admin auth; got 401: %s", rec.Body.String())
	}
}
