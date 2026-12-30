package upstream

// qrlogin.go 微信扫码登录（IAM 票据形态，2026-12-30 按 dsh 副线取证修复；
// 本文件由 vendor_misakano_panels.py 的 LIVE_PRESERVE 整文件保留——上游
// misakano 版仍是已失效的旧形态，re-vendor 不得覆盖回旧版）。
//
// 旧形态已死（巴黎时间 2026-12-30 实测复核）：
//   - 二维码承载页 {origin}/login/mp 返回 404，微信扫进去只看到错误页；
//   - 旧轮询端点 POST {auth}/login_with_qrcode_code 对任意自造 code 恒回
//     pending，是僵尸端点，扫码结果永远不会推进——面板只会一直转圈。
//
// 新形态（dsh-providers-hub 2026-11-14/15 真机取证，官网登录组件同款）：
//   - POST {origin}/api/iam/v1/auth/mp/qrcode {} 向 IAM 申请票据，服务端
//     生成 qrcode_code（qr-…）与 scan_path，expires_in 300 秒；
//   - 二维码内容 = {origin}{scan_path}?code=<qrcode_code>&appname=…&
//     source=platform（官方拼法；scan_path 当前为 /login/mp 小程序路径，
//     微信扫码走小程序确认，浏览器直开该路径 404 属正常）；
//   - POST {origin}/api/iam/v1/auth/mp/qrcode/login {qrcode_code} 轮询，
//     IAM 信封 code 为字符串 "OK"；401 AUTH_QRCODE_INVALID（非 IAM 签发）
//     与 410 AUTH_QRCODE_EXPIRED（真过期）都是终态，必须重新签发，
//     不能降级成 pending 一直转圈；
//   - success 换回的是 IAM 令牌，调业务 API 前先 iam/confirm
//     （见 afree_dsh_logic.go ensureIamConfirm）。

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/misakano7545/xiaohuanxiong2api-panel/internal/auth"
)

// IAM 扫码端点（挂在主站 origin 下，与业务 auth 前缀是两个域，别混用）。
const (
	IamQrCreatePath = "/api/iam/v1/auth/mp/qrcode"
	IamQrLoginPath  = "/api/iam/v1/auth/mp/qrcode/login"
)

// qrAppName 二维码承载页展示的应用名（与官方客户端一致）。
const qrAppName = "商汤小浣熊官网"

// QrLogin 一次扫码登录会话。
type QrLogin struct {
	client   *Client
	code     string // IAM 签发的 qrcode_code（qr-…）
	scanPath string // IAM 返回的扫码路径（当前 /login/mp）
	mach     string // 入池时补的设备指纹

	mu         sync.Mutex
	lastStatus string // 最近一次轮询到的上游状态（pending/logging/…），供面板显示进度
}

// LastStatus 最近一次轮询到的上游状态（中文文案；未轮询过返回「等待扫码」）。
func (q *QrLogin) LastStatus() string {
	q.mu.Lock()
	defer q.mu.Unlock()
	return QrStatusName(q.lastStatus)
}

// setStatus 记下本轮状态（并发安全：前端可能重叠轮询）。
func (q *QrLogin) setStatus(raw string) {
	q.mu.Lock()
	q.lastStatus = raw
	q.mu.Unlock()
}

// iamEnvelope IAM 信封：code 是字符串（成功 "OK"），与业务信封的数字
// code 是两套，必须分开解析。个别错误形态 code 可能是数字，统一转字符串。
type iamEnvelope struct {
	Code    string
	Message string
	Data    map[string]any
}

func parseIamEnvelope(body []byte) iamEnvelope {
	var raw struct {
		Code    json.RawMessage `json:"code"`
		Message string          `json:"message"`
		Data    map[string]any  `json:"data"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return iamEnvelope{}
	}
	code := strings.Trim(strings.TrimSpace(string(raw.Code)), `"`)
	if raw.Data == nil {
		raw.Data = map[string]any{}
	}
	return iamEnvelope{Code: code, Message: raw.Message, Data: raw.Data}
}

// NewQrLogin 向 IAM 申请一张扫码票据。签发失败必须报错（不能退回本地
// 自造 code：旧端点已是僵尸，静默退回只会把明确失败变成一直转圈）。
func NewQrLogin(client *Client, machine string) (*QrLogin, error) {
	if client == nil {
		return nil, errors.New("扫码登录不可用：上游客户端未初始化")
	}
	resp, err := client.doJSON(http.MethodPost, client.originBase()+IamQrCreatePath,
		map[string]any{}, client.clientIDHeaders())
	if err != nil {
		return nil, err
	}
	env := parseIamEnvelope(resp.Body)
	if env.Code != "OK" {
		detail := env.Message
		if detail == "" {
			detail = fmt.Sprintf("HTTP %d", resp.Status)
		}
		return nil, fmt.Errorf("申请扫码二维码失败（%s）：%s", env.Code, detail)
	}
	code := text(env.Data, "qrcode_code")
	if code == "" {
		return nil, errors.New("申请扫码二维码失败（响应里没有 qrcode_code）")
	}
	scanPath := text(env.Data, "scan_path")
	// 拒绝协议相对 URL（//evil.example）：二维码会指向外域。
	if !strings.HasPrefix(scanPath, "/") || strings.HasPrefix(scanPath, "//") {
		scanPath = "/login/mp"
	}
	return &QrLogin{client: client, code: code, scanPath: scanPath, mach: machine}, nil
}

// State 会话标识（面板轮询用它当 id）。
func (q *QrLogin) State() string { return q.code }

// QRCode IAM 票据码（服务端关联用，别直接展示给用户）。
func (q *QrLogin) QRCode() string { return q.code }

// QRContent 二维码里要编的 URL（微信扫码走小程序确认页）。
func (q *QrLogin) QRContent() string {
	return qrContentURL(q.client.originBase(), q.scanPath, q.code)
}

func qrContentURL(origin, scanPath, code string) string {
	if scanPath == "" {
		scanPath = "/login/mp"
	}
	query := url.Values{}
	query.Set("code", code)
	query.Set("appname", qrAppName)
	query.Set("source", "platform")
	return origin + scanPath + "?" + query.Encode()
}

// Poll 查一次扫码状态。
//
// 网络抖动/畸形响应降级为「没完成」：这是 2 秒一次的循环，偶发失败不该
// 中断登录；把未知状态当 success 会拿到空票据卡死，当 canceled 会无故
// 刷新用户正在扫的码。但 401/410 是 IAM 明说的终态（票据无效/过期），
// 必须报 ErrQrCanceled 让面板重新签发——降级 pending 正是旧形态
// 「扫码后一直转圈、零报错」的症状。5xx 不当过期（上游抖一下不该无限重签）。
func (q *QrLogin) Poll(_ context.Context) (*auth.Auth, bool, error) {
	resp, err := q.client.doJSON(http.MethodPost, q.client.originBase()+IamQrLoginPath,
		map[string]string{"qrcode_code": q.code}, q.client.clientIDHeaders())
	if err != nil {
		return nil, false, nil
	}
	env := parseIamEnvelope(resp.Body)
	if resp.Status == http.StatusUnauthorized || resp.Status == http.StatusGone ||
		env.Code == "AUTH_QRCODE_INVALID" || env.Code == "AUTH_QRCODE_EXPIRED" {
		q.setStatus("canceled")
		return nil, false, ErrQrCanceled
	}
	if env.Code != "OK" {
		return nil, false, nil
	}
	raw := text(env.Data, "status")
	q.setStatus(raw)
	switch raw {
	case "canceled":
		return nil, false, ErrQrCanceled
	case "success":
		access := stripBearerToken(text(env.Data, "access_token", "accessToken"))
		refresh := stripBearerToken(text(env.Data, "refresh_token", "refreshToken"))
		if access == "" {
			return nil, false, nil // 缺票的 success：当没完成，继续轮
		}
		creds := &auth.Auth{Data: auth.Data{
			AccessToken:  access,
			RefreshToken: refresh,
			ExpiresAt:    auth.JWTExpiry(access),
			Nickname:     text(env.Data, "office_org_name", "office_identity"),
		}}
		// IAM 令牌先确认业务会话，否则 user_info 等业务端点回 200901。
		ensureIamConfirm(q.client, creds)
		// uid/昵称以 user_info 为准（扫码响应里没有稳定的 office 用户 id）。
		if uid, nick, _, uerr := q.client.GetUserInfo(creds); uerr == nil {
			if uid != "" {
				creds.UID = uid
			}
			if nick != "" {
				creds.Nickname = nick
			}
		}
		if creds.UID == "" {
			return nil, false, errors.New("扫码登录成功但取不到用户标识，请重试")
		}
		if creds.Nickname == "" {
			creds.Nickname = creds.UID
		}
		if q.mach != "" {
			if err := creds.CompleteIdentity(q.mach); err != nil {
				return nil, false, err
			}
		}
		return creds, true, nil
	}
	// pending / logging / 未知状态：都算「还没完成」。
	return nil, false, nil
}

// ErrQrCanceled 用户取消或二维码已失效。
var ErrQrCanceled = errors.New("二维码已失效或已取消，请刷新后重新扫码")

// QrContent 由面板用它渲染二维码（loginQrImage）：
// {origin}/login/mp?code=<票据>&appname=…&source=platform。
func (c *Client) QrContent(code string) string {
	return qrContentURL(c.originBase(), "/login/mp", code)
}

// QrLoginTTL 一个扫码会话的最长寿命（IAM 票据 expires_in 300 秒，与之对齐）。
const QrLoginTTL = 5 * time.Minute

// QrStatusName 把上游状态翻译成面板文案（未知按 pending 处理，与 Poll 同口径）。
func QrStatusName(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "logging":
		return "已扫码，请在手机上确认"
	case "canceled":
		return "已取消或过期"
	case "success":
		return "已授权"
	default:
		return "等待扫码"
	}
}
