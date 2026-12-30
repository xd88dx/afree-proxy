package upstream

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// IAM 扫码登录状态机（2026-12-30）：先向 IAM 申请票据，再轮询；
// pending/logging 不算完成，success 才换票，canceled 与 401/410 是终态。
// 上游偶发「success 但不给 access_token」必须当没完成——否则空票据卡死。
func TestQrLoginPollStates(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		body     string
		wantDone bool
		wantErr  bool
		wantUID  string
	}{
		{"pending", 200, `{"code":"OK","data":{"status":"pending"}}`, false, false, ""},
		{"logging", 200, `{"code":"OK","data":{"status":"logging","expired_at":"2026-10-21T07:00:00+08:00"}}`, false, false, ""},
		{"canceled", 200, `{"code":"OK","data":{"status":"canceled"}}`, false, true, ""},
		{"票据无效401", 401, `{"code":"AUTH_QRCODE_INVALID","message":"invalid"}`, false, true, ""},
		{"票据过期410", 410, `{"code":"AUTH_QRCODE_EXPIRED","message":"expired"}`, false, true, ""},
		{"success 但没票", 200, `{"code":"OK","data":{"status":"success"}}`, false, false, ""},
		{"success", 200, `{"code":"OK","data":{"status":"success","access_token":"at-1","refresh_token":"rt-1"}}`, true, false, "u-9"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case IamQrCreatePath:
					_, _ = io.WriteString(w, `{"code":"OK","data":{"qrcode_code":"qr-test-1","scan_path":"/login/mp","expires_in":300,"poll_interval":2}}`)
				case IamQrLoginPath:
					raw, _ := io.ReadAll(r.Body)
					if !strings.Contains(string(raw), `"qrcode_code":"qr-test-1"`) {
						t.Errorf("轮询没带 IAM 票据码: %s", raw)
					}
					w.WriteHeader(c.status)
					_, _ = io.WriteString(w, c.body)
				case UserInfoPath:
					_, _ = io.WriteString(w, `{"code":0,"data":{"id":"u-9","name":"扫码号"}}`)
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()

			cl := New()
			cl.SetAgentHosts(srv.URL, srv.URL)
			cl.SetAPIHosts(srv.URL, srv.URL)
			q, err := NewQrLogin(cl, "machine-1")
			if err != nil {
				t.Fatal(err)
			}
			if q.QRCode() != "qr-test-1" {
				t.Fatalf("票据码应为 IAM 签发值，得到 %q", q.QRCode())
			}
			if !strings.Contains(q.QRContent(), "/login/mp?") ||
				!strings.Contains(q.QRContent(), "code=qr-test-1") ||
				!strings.Contains(q.QRContent(), "source=platform") {
				t.Fatalf("二维码内容不对: %s", q.QRContent())
			}
			creds, done, err := q.Poll(nil)
			if c.wantErr {
				if err == nil {
					t.Fatalf("期望错误，得到 done=%v creds=%v", done, creds)
				}
				return
			}
			if err != nil {
				t.Fatalf("不该报错: %v", err)
			}
			if done != c.wantDone {
				t.Fatalf("done = %v，期望 %v", done, c.wantDone)
			}
			if c.wantDone {
				if creds == nil || creds.UID != c.wantUID || creds.JWT() != "at-1" {
					t.Fatalf("凭据不对: %+v", creds)
				}
				if creds.Nickname != "扫码号" {
					t.Errorf("昵称应以 user_info 为准，得到 %q", creds.Nickname)
				}
			}
		})
	}
}

// 票据签发失败必须报错，不能退回本地自造 code 一直转圈。
func TestQrLoginCreateFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = io.WriteString(w, `{"code":"INTERNAL","message":"boom"}`)
	}))
	defer srv.Close()
	cl := New()
	cl.SetAPIHosts(srv.URL, srv.URL)
	if _, err := NewQrLogin(cl, ""); err == nil {
		t.Fatal("签发失败应报错")
	}
}

// 轮询异常（5xx/畸形响应）降级成「没完成」，不能中断登录流程，
// 也不能误判成过期（上游抖一下不该无限重签）。
func TestQrLoginPollFailuresArePending(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == IamQrCreatePath {
			_, _ = io.WriteString(w, `{"code":"OK","data":{"qrcode_code":"qr-x","scan_path":"/login/mp"}}`)
			return
		}
		w.WriteHeader(500)
		_, _ = io.WriteString(w, `{"code":"INTERNAL","message":"boom"}`)
	}))
	defer srv.Close()
	cl := New()
	cl.SetAgentHosts(srv.URL, srv.URL)
	cl.SetAPIHosts(srv.URL, srv.URL)
	q, err := NewQrLogin(cl, "")
	if err != nil {
		t.Fatal(err)
	}
	creds, done, err := q.Poll(nil)
	if err != nil || done || creds != nil {
		t.Fatalf("上游 500 时应安静地报没完成，得到 done=%v err=%v", done, err)
	}
}
