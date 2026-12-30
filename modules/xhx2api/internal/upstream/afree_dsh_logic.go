package upstream

// afree_dsh_logic.go —— dsh-providers-hub 副线逻辑吸纳（afree 自有文件，
// 2026-12-30；re-vendor 由 vendor_misakano_panels.py 的 LIVE_PRESERVE
// 整文件保留，旧文件接线锚点由 apply_xhx_dsh_logic 重放）。
//
// 背景：主人 2026-12-30 批准把 dsh-providers-hub 从 CodeArts 单家副线
// 扩大为 CodeArts/Trae/Loomy/Raccoon 四家副线。本文件收 Raccoon 三处
// 真机取证逻辑（按语义复刻，不照搬 TypeScript 代码）：
//
//  1. 账号级异常调用限制 200109（dsh 2026-12-24 真机取证）：整号被临时
//     限制、与模型无关。此前 afree 不认这个码，HTTP 形态落 ErrSessionDead
//     或 ErrClient、流内形态落 ErrNone——要么误记登录失效累计禁用，要么
//     不换号终局回错。现独立判 ErrAccountBlocked：换号 + 账号级硬冷却，
//     不写逐模型冷却、不记 session 失效。
//  2. IAM 业务会话确认（dsh issue #147，2026-11-14 扫码迁 IAM 后取证）：
//     IAM 令牌（JWT iss 以 /iam 结尾）不能直接调业务 API，须先
//     POST {auth}/iam/confirm 建立业务会话，否则余额/账单/资料/目录/对话
//     全回 400 code 200901 iam_confirm_required。旧令牌不需要，判据只认
//     iss 后缀；确认按 token 去重、失败不阻断（业务 API 会给更准的错误）。
//  3. 每日 300 积分触发器（dsh 2026-11-15/16 三个真实账号跨日复验）：
//     触发器是办公端 GET {origin}/api/web/office/v3/setting_info，按天
//     幂等，跨日首次调用 available/daily 各 +300 并带 point_grant_popups。
//     此前 afree 认知是「服务端 00:00 自动发、无客户端开关」，签到只领
//     桌面登录奖励再查流水——从没触发过的账号流水里永远没有
//     daily_grant，还被判成「上游未开通每日积分」。现签到 claim 先触发
//     结算，成功与否仍由 scheduler 的流水/余额复核定论。

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"github.com/misakano7545/xiaohuanxiong2api-panel/internal/auth"
)

// accountPolicyBlockSignal 文案是否为账号级「异常调用行为」限制。
//
// 结构化码 200109 是强证据（JSON code 键或报文里的 [200109]）单独即认；
// 文案腿必须「检测到异常调用行为」+「已被（临时）限制使用」两段共现，
// 且否定句（未检测到…/未被限制）不认——普通错误说明里出现该词组时
// 误判成整号封禁的代价是把好号排除选号，比漏判贵。
var (
	accountBlockCodeRe = regexp.MustCompile(`"code"\s*:\s*"?200109([^0-9]|$)`)
	// RE2 无负向先行断言，用尾随非数字字符表达数字边界（2001090 不命中）。
	accountBlockBracketRe = regexp.MustCompile(`\[200109\]`)
)

func accountPolicyBlockSignal(body string) bool {
	if body == "" {
		return false
	}
	if accountBlockCodeRe.MatchString(body) || accountBlockBracketRe.MatchString(body) {
		return true
	}
	for _, neg := range []string{
		"未检测到异常调用行为", "没有检测到异常调用行为", "没有异常调用行为",
		"不存在异常调用行为", "未被临时限制", "未被限制",
	} {
		if strings.Contains(body, neg) {
			return false
		}
	}
	return strings.Contains(body, "检测到异常调用行为") &&
		(strings.Contains(body, "已被临时限制使用") || strings.Contains(body, "已被限制使用") ||
			strings.Contains(body, "被临时限制使用") || strings.Contains(body, "被限制使用"))
}

// isIamToken 令牌是否为 IAM 签发（JWT iss 以 /iam 结尾）。
// 解析不了按非 IAM 处理：旧令牌与导入令牌不该被多打一条确认请求。
func isIamToken(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		// 部分签发方带 padding，补齐再试一次。
		if padded := parts[1] + strings.Repeat("=", (4-len(parts[1])%4)%4); padded != parts[1] {
			payload, err = base64.URLEncoding.DecodeString(padded)
		}
		if err != nil {
			return false
		}
	}
	var claims struct {
		Iss string `json:"iss"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return false
	}
	return strings.HasSuffix(claims.Iss, "/iam")
}

// iamConfirmed 已确认过的 access_token（进程内，按 token 本身去重：
// 续期换票后必须重新确认，拿账号 id 去重会跳过续期后的必要确认）。
var iamConfirmed sync.Map // token string -> struct{}

// ensureIamConfirm 确保 IAM 令牌的业务会话已确认。永不返回错误：
// 确认失败时业务 API 会给出更准的错误，调用方直接继续即可。
func ensureIamConfirm(c *Client, a *auth.Auth) {
	if c == nil || a == nil {
		return
	}
	token := a.JWT()
	if token == "" || !isIamToken(token) {
		return
	}
	if _, ok := iamConfirmed.Load(token); ok {
		return
	}
	resp, err := c.doJSONFor(a, http.MethodPost, c.authBase()+"/iam/confirm",
		map[string]any{}, c.authHeader(a))
	if err != nil {
		return
	}
	if _, err := payloadOf(resp, "IAM 会话确认"); err != nil {
		return
	}
	iamConfirmed.Store(token, struct{}{})
}

// triggerDailyGrant 触发每日积分结算（setting_info，按天幂等），
// 返回本次弹窗里发放的积分合计（今天此前已结算则为 0，不是失败）。
func triggerDailyGrant(c *Client, a *auth.Auth) (int64, error) {
	ensureIamConfirm(c, a)
	resp, err := c.doJSONFor(a, http.MethodGet,
		c.originBase()+"/api/web/office/v3/setting_info", nil, c.authHeader(a))
	if err != nil {
		return 0, err
	}
	data, err := payloadOf(resp, "每日积分结算")
	if err != nil {
		return 0, err
	}
	var points int64
	popups, _ := data["point_grant_popups"].([]any)
	for _, raw := range popups {
		item, _ := raw.(map[string]any)
		if item == nil {
			continue
		}
		if pts := mustInt(item["points"]); pts > 0 {
			points += pts
		}
	}
	return points, nil
}
