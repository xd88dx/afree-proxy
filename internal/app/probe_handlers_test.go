package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 单行 Test 必须只测该出口：未知 proxy 直接 404，不能退化成整池批量测试。
func TestProxyLatencyTestSingleUnknownProxy(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/admin/api/proxypool/test",
		strings.NewReader(`{"proxy":"__proxy_not_in_pool__"}`))
	rec := httptest.NewRecorder()
	handleProxyPoolLatencyTest(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d want 404 (single test must not fall back to batch)", rec.Code)
	}
}
