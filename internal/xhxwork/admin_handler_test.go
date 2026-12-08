package xhxwork

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

// 同 traework：公网 XFF 不能让 vendor 的「空密钥只信本机」把已过 afree 管理
// 会话的请求判成 401。
func TestAdminHandlerStripsForwardedHeaders(t *testing.T) {
	p := xhbridge.PoolNew(filepath.Join(t.TempDir(), "state.json"))
	pn := xhbridge.PanelNew(xhbridge.PanelConfig{Pool: p, APIKey: ""})
	s := &Subsystem{Pnl: pn}

	req := httptest.NewRequest(http.MethodPost, "/admin/xhxwork/api/accounts/nope/balance", nil)
	req.RemoteAddr = "10.0.0.9:1234"
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	rec := httptest.NewRecorder()
	s.AdminHandler()(rec, req)

	if rec.Code == http.StatusUnauthorized {
		t.Fatalf("forwarded headers must be stripped after admin auth; got 401: %s", rec.Body.String())
	}
}
