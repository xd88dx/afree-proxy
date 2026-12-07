package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func quotaSyncTestRequest(method, body, token string) *http.Request {
	req := httptest.NewRequest(method, "/admin/api/sync/quota", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set(quotaSyncTokenHeader, token)
	}
	return req
}

func TestQuotaSyncRequiresToken(t *testing.T) {
	t.Setenv("QUOTA_SYNC_TOKEN", "")
	rec := httptest.NewRecorder()
	handleQuotaSync(rec, quotaSyncTestRequest(http.MethodGet, "", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d want 404", rec.Code)
	}
}

func TestQuotaSyncRejectsBadToken(t *testing.T) {
	t.Setenv("QUOTA_SYNC_TOKEN", "secret")
	rec := httptest.NewRecorder()
	handleQuotaSync(rec, quotaSyncTestRequest(http.MethodGet, "", "wrong"))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d want 401", rec.Code)
	}
}

func TestQuotaSyncExportOK(t *testing.T) {
	t.Setenv("QUOTA_SYNC_TOKEN", "secret")
	t.Setenv("BACKUP_NODE", "false")
	rec := httptest.NewRecorder()
	handleQuotaSync(rec, quotaSyncTestRequest(http.MethodGet, "", "secret"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !out.Success {
		t.Fatalf("bad response: %s", rec.Body.String())
	}
}

func TestQuotaSyncImportRequiresOnlyRouter(t *testing.T) {
	t.Setenv("QUOTA_SYNC_TOKEN", "secret")
	t.Setenv("ONLY_ROUTER", "false")
	rec := httptest.NewRecorder()
	handleQuotaSync(rec, quotaSyncTestRequest(http.MethodPost, `{"snapshots":[]}`, "secret"))
	if rec.Code != http.StatusConflict {
		t.Fatalf("status=%d want 409", rec.Code)
	}
}

func TestQuotaSyncImportUnsupportedPlatform(t *testing.T) {
	t.Setenv("QUOTA_SYNC_TOKEN", "secret")
	t.Setenv("ONLY_ROUTER", "true")
	t.Setenv("BACKUP_NODE", "false")
	body := `{"snapshots":[{"platform":"cline","identity":"x"}]}`
	rec := httptest.NewRecorder()
	handleQuotaSync(rec, quotaSyncTestRequest(http.MethodPost, body, "secret"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"unsupported":["cline"]`) {
		t.Fatalf("body=%s", rec.Body.String())
	}
}
