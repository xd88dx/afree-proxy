package upstream

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/misakano7545/xiaohuanxiong2api-panel/internal/auth"
)

// dsh 2026-12-24 真机报文：账号级异常调用限制 [200109]。
func TestAccountPolicyBlockSignal(t *testing.T) {
	hit := []string{
		`{"code":200109,"message":"检测到异常调用行为，当前账号已被临时限制使用"}`,
		`raccoon: 检测到异常调用行为，当前账号已被临时限制使用 [200109]`,
		`检测到异常调用行为，当前账号已被临时限制使用`,
	}
	for _, body := range hit {
		if !accountPolicyBlockSignal(body) {
			t.Errorf("应命中账号级封禁: %s", body)
		}
		if got := Classify(403, body); got != ErrAccountBlocked {
			t.Errorf("Classify(403) = %v，期望 ErrAccountBlocked: %s", got, body)
		}
		if got := classifyErrorText(body); got != ErrAccountBlocked {
			t.Errorf("classifyErrorText = %v，期望 ErrAccountBlocked: %s", got, body)
		}
	}
	miss := []string{
		`{"code":2001090,"message":"别的业务码"}`,
		`未检测到异常调用行为`,
		`异常调用行为说明文档`,
		`{"code":0,"message":"ok"}`,
		``,
	}
	for _, body := range miss {
		if accountPolicyBlockSignal(body) {
			t.Errorf("不应命中账号级封禁: %s", body)
		}
	}
}

func fakeJWT(iss string) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"iss":"` + iss + `"}`))
	return header + "." + payload + ".sig"
}

func TestIsIamToken(t *testing.T) {
	if !isIamToken(fakeJWT("https://xiaohuanxiong.com/iam")) {
		t.Error("iss 以 /iam 结尾应判 IAM 令牌")
	}
	if isIamToken(fakeJWT("https://xiaohuanxiong.com/office")) {
		t.Error("旧令牌不应判 IAM")
	}
	if isIamToken("not-a-jwt") || isIamToken("") {
		t.Error("畸形令牌不应判 IAM")
	}
}

// IAM 令牌首次用业务 API 前先 iam/confirm，按 token 去重；旧令牌不打。
func TestEnsureIamConfirm(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/iam/confirm" {
			http.NotFound(w, r)
			return
		}
		calls++
		raw, _ := io.ReadAll(r.Body)
		if strings.TrimSpace(string(raw)) != "{}" {
			t.Errorf("iam/confirm body 应为空对象，得到 %s", raw)
		}
		_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
	}))
	defer srv.Close()
	cl := New()
	cl.SetAgentHosts(srv.URL, srv.URL)
	cl.SetAPIHosts(srv.URL, srv.URL)

	iam := &auth.Auth{Data: auth.Data{AccessToken: fakeJWT("https://x/iam")}}
	ensureIamConfirm(cl, iam)
	ensureIamConfirm(cl, iam)
	if calls != 1 {
		t.Fatalf("同一 IAM token 只应确认一次，实际 %d 次", calls)
	}
	legacy := &auth.Auth{Data: auth.Data{AccessToken: fakeJWT("https://x/office")}}
	ensureIamConfirm(cl, legacy)
	if calls != 1 {
		t.Fatalf("旧令牌不应打 iam/confirm，实际 %d 次", calls)
	}
}

// 每日积分触发器：setting_info 弹窗积分合计；已结算（空弹窗）回 0 不报错。
func TestTriggerDailyGrant(t *testing.T) {
	bodies := []string{
		`{"code":0,"data":{"point_grant_popups":[{"source":"daily","points":300,"expire_at":"2027-01-06T23:59:59+08:00"}]}}`,
		`{"code":0,"data":{"point_grant_popups":[]}}`,
	}
	for i, body := range bodies {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/web/office/v3/setting_info" {
				http.NotFound(w, r)
				return
			}
			_, _ = io.WriteString(w, body)
		}))
		cl := New()
		cl.SetAgentHosts(srv.URL, srv.URL)
		cl.SetAPIHosts(srv.URL, srv.URL)
		a := &auth.Auth{Data: auth.Data{AccessToken: "at"}}
		points, err := triggerDailyGrant(cl, a)
		srv.Close()
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		want := int64(300)
		if i == 1 {
			want = 0
		}
		if points != want {
			t.Errorf("case %d: points = %d，期望 %d", i, points, want)
		}
	}
}
