package panel

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServeAdminHTMLGzip(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/admin/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	ServeAdminHTML(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if enc := rec.Header().Get("Content-Encoding"); enc != "gzip" {
		t.Fatalf("Content-Encoding=%q", enc)
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != AdminHTML {
		t.Fatalf("gunzipped panel differs from AdminHTML (%d vs %d bytes)", len(raw), len(AdminHTML))
	}
	if rec.Body.Len() >= len(AdminHTML) {
		t.Fatalf("gzip body %d not smaller than raw %d", rec.Body.Len(), len(AdminHTML))
	}
}

func TestServeAdminHTMLNoGzipWhenRefused(t *testing.T) {
	for _, ae := range []string{"", "identity", "gzip;q=0", "br, gzip;q=0.0"} {
		req := httptest.NewRequest(http.MethodGet, "/admin/", nil)
		if ae != "" {
			req.Header.Set("Accept-Encoding", ae)
		}
		rec := httptest.NewRecorder()
		ServeAdminHTML(rec, req)
		if enc := rec.Header().Get("Content-Encoding"); enc != "" {
			t.Fatalf("Accept-Encoding %q: Content-Encoding=%q", ae, enc)
		}
		if !strings.HasPrefix(rec.Body.String(), "<!DOCTYPE html>") {
			t.Fatalf("Accept-Encoding %q: body not raw HTML", ae)
		}
	}
}
