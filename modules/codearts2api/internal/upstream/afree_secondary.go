package upstream

// afree_secondary.go —— 副线 iJetLi/dsh-providers-hub 的 CodeArts 逻辑复刻
// （2026-12-25 主人定：主线停更，副线有的主线都要有）。本文件为 afree 自有
// 文件，re-vendor 时整文件保留（scripts/vendor_codearts.py LIVE_PRESERVE）。

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"
)

// CodeArtsUserAgent 官方 IDE 内核 UA（副线真机取证：华为 WAF 按行首
// deepseek-harness/ 前缀拒发，官方 UA 恒过）。UA 不参与签名，覆盖安全。
const CodeArtsUserAgent = "codearts/1.0.0-1147257973136832"

// 业务码（副线分类：精确码 + 数字边界，TM.00001050 不得命中 TM.000010051）。
const (
	CodeGatewayBusy        = "TM.00000001"  // WAF 拒发/网关繁忙，非凭据问题
	CodeConcurrencyLimit   = "TM.00001041"  // 账号并发上限，可换号/等待
	CodeCreditExhausted    = "TM.00001050"  // 账号积分耗尽，换号
	CodeTenantNotEnabled   = "TM.000010051" // 模型未在本租户开通
	CodeBenefitNotFound    = "InferHub.4004.200"
	CodeModelNotRegistered = "InferHub.002002009.404"
	CodeBenefitQuotaDaily  = "InferHub.4291.200" // benefit 每日额度耗尽
)

// HasBusinessCode 精确业务码匹配（数字边界防前缀串味）。
func HasBusinessCode(msg, code string) bool {
	if msg == "" || code == "" {
		return false
	}
	for start := 0; ; {
		i := strings.Index(msg[start:], code)
		if i < 0 {
			return false
		}
		end := start + i + len(code)
		if end == len(msg) || msg[end] < '0' || msg[end] > '9' {
			return true
		}
		start += i + 1
	}
}

// ErrorKind 副线错误分类（决定刷新/换号/终局处置）。
type ErrorKind int

const (
	ErrKindOther              ErrorKind = iota
	ErrKindGatewayBusy                  // 不刷新、不换号、终局（同 UA 恒拒）
	ErrKindConcurrency                  // 换号或排队等待
	ErrKindCreditExhausted              // 换号，不冷却模型
	ErrKindTenantDenied                 // 换号（另一租户可能开通），不刷新
	ErrKindBenefitMissing               // 领福利后重试 / 去头降级
	ErrKindModelNotRegistered           // 补 benefit 头重试
	ErrKindBenefitQuota                 // benefit 日额度耗尽，换号
	ErrKindProxyResignRefusal           // 本机压缩代理拒发签名请求：不刷新不换号终局
	ErrKindSignatureTransient           // body hash 不对：重签重试一次
)

// ClassifyError 按副线口径分类上游错误报文。
func ClassifyError(msg string) ErrorKind {
	switch {
	case IsProxyResignRefusal(msg):
		return ErrKindProxyResignRefusal
	case IsTransientSignatureFailure(msg):
		return ErrKindSignatureTransient
	case HasBusinessCode(msg, CodeGatewayBusy):
		return ErrKindGatewayBusy
	case HasBusinessCode(msg, CodeConcurrencyLimit):
		return ErrKindConcurrency
	case HasBusinessCode(msg, CodeCreditExhausted):
		return ErrKindCreditExhausted
	case HasBusinessCode(msg, CodeTenantNotEnabled):
		return ErrKindTenantDenied
	case HasBusinessCode(msg, CodeBenefitQuotaDaily):
		return ErrKindBenefitQuota
	case strings.Contains(msg, CodeBenefitNotFound) || strings.Contains(strings.ToLower(msg), "benefit not found"):
		return ErrKindBenefitMissing
	case strings.Contains(msg, "002002009") || strings.Contains(strings.ToLower(msg), "model is not registered"):
		return ErrKindModelNotRegistered
	}
	return ErrKindOther
}

// IsProxyResignRefusal bili 压缩代理拒发（只认三个独有 marker，不认它引用的
// APIG.0301/SignatureDoesNotMatch，否则真凭据问题会被误判）。
func IsProxyResignRefusal(msg string) bool {
	return strings.Contains(msg, "signed_request_requires_resign") ||
		strings.Contains(msg, "bili_resign_unavailable") ||
		strings.Contains(msg, "bili refused to forward")
}

// IsTransientSignatureFailure 签名正文哈希瞬态不一致（重签可愈）。
func IsTransientSignatureFailure(msg string) bool {
	low := strings.ToLower(msg)
	return strings.Contains(low, "body hash mismatch") ||
		(strings.Contains(low, "apig.0301") && strings.Contains(low, "hash"))
}

// GatewayBusyMessage 网关繁忙文案带 request-id（上游给了才带，不留空尾巴）。
func GatewayBusyMessage(requestID string) string {
	msg := "CodeArts gateway busy (TM.00000001): request rejected before reaching the model; retrying with another account will not help"
	if strings.TrimSpace(requestID) != "" {
		msg += " (request-id: " + strings.TrimSpace(requestID) + ")"
	}
	return msg
}

// ---- 身份：refresh_token JWT 的 user_profile（副线：无在线端点，唯一路径）----

// IdentityFromRefreshToken 从 refresh_token 解账号显示名：
// principal_urn 末段 → account_name；子用户拼 子用户@账号名；root 裸名。
// 解不出返回 ""，绝不编造。
func IdentityFromRefreshToken(refreshToken string) string {
	parts := strings.Split(strings.TrimSpace(refreshToken), ".")
	if len(parts) != 3 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		// 带填充形态
		payload, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return ""
		}
	}
	var claims struct {
		UserProfile string `json:"user_profile"`
	}
	if json.Unmarshal(payload, &claims) != nil || claims.UserProfile == "" {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(claims.UserProfile)
	if err != nil {
		raw, err = base64.StdEncoding.DecodeString(claims.UserProfile)
		if err != nil {
			raw, err = base64.URLEncoding.DecodeString(claims.UserProfile)
			if err != nil {
				return ""
			}
		}
	}
	var prof struct {
		AccountName     string `json:"account_name"`
		PrincipalURN    string `json:"principal_urn"`
		PrincipalIsRoot bool   `json:"principal_is_root_user"`
	}
	if json.Unmarshal(raw, &prof) != nil {
		return ""
	}
	user := ""
	if prof.PrincipalURN != "" {
		if i := strings.LastIndex(prof.PrincipalURN, ":"); i >= 0 {
			user = strings.TrimSpace(prof.PrincipalURN[i+1:])
		}
	}
	acct := strings.TrimSpace(prof.AccountName)
	switch {
	case user == "":
		return acct
	case prof.PrincipalIsRoot || acct == "" || acct == user:
		return user
	default:
		return user + "@" + acct
	}
}

// ---- effort / enable_thinking（副线 IDE 抓包对齐）----

// EffortsFor 按模型声明真实思考档位（副线枚举，大小写敏感的模型差异保留）。
func EffortsFor(model string) []string {
	switch strings.ToLower(strings.TrimSpace(model)) {
	case "glm-5.2", "glm-5.3", "glm-5.3-flash", "glm-5.2-sft-harmony":
		return []string{"off", "on", "low", "medium", "high", "xhigh", "max"}
	case "deepseek-v4.1-flash", "deepseek-v4.1-flash-1017", "deepseek-v4-flash-0731", "deepseek-v4-pro-0813":
		return []string{"off", "on", "high", "max"}
	default:
		return []string{"off", "on"}
	}
}

// ApplyEffort 把 reasoning_effort 翻译成 IDE 字段集：enable_thinking 才是
// 真开关（副线实测双向生效）；off/on 只发开关，档位另发 reasoning_effort。
func ApplyEffort(body map[string]any, model, effort string) {
	e := strings.ToLower(strings.TrimSpace(effort))
	if e == "" {
		body["enable_thinking"] = true
		return
	}
	if e == "off" || e == "none" || e == "disabled" {
		body["enable_thinking"] = false
		delete(body, "reasoning_effort")
		return
	}
	body["enable_thinking"] = true
	if e != "on" {
		body["reasoning_effort"] = e
	} else {
		delete(body, "reasoning_effort")
	}
}

const (
	// MaxOutputCap 上游接受的 max_tokens 上界（钳制）。
	MaxOutputCap = 65536
	// DefaultMaxOutput 未指定时的默认预算（IDE 恒发 32000）。
	DefaultMaxOutput = 32000
	// FallbackContextWindow 未知模型窗口具名兜底（取目录最小真实窗口，偏小侧）。
	FallbackContextWindow = 524288
)

// ContextWindows 静态窗口表（冷缓存兜底，动态 AgentCenter 值优先）。
var ContextWindows = map[string]int64{
	"glm-5.2": 202752, "glm-5.3": 1048576, "glm-5.3-flash": 1048576,
	"glm-5.2-sft-harmony": 202752, "openpangu-2.0-flash": 524288,
	"openpangu-2.0-pro": 524288, "deepseek-v4.1-flash": 1048576,
	"deepseek-v4.1-flash-1017": 1048576, "kimi-k3": 1048576,
	"qwen3-vl-235b": 131072, "kimi-k2.6-vl": 262144,
}

// ContextWindowFor 表内优先、查不到具名兜底（永不省略）。
func ContextWindowFor(model string) int64 {
	if v, ok := ContextWindows[strings.ToLower(strings.TrimSpace(model))]; ok {
		return v
	}
	return FallbackContextWindow
}

// WindowOnlyModels 只作窗口源、不进目录的模型（无倍率进目录会恒排最后）。
var WindowOnlyModels = map[string]bool{"kimi-k3": true}

// ---- 图片能力（副线 wire 实测）----

var vlModels = map[string]bool{"kimi-k2.6-vl": true, "qwen3-vl-235b": true}
var imageCapableOverrides = map[string]bool{
	"deepseek-v4.1-flash": true, "deepseek-v4.1-flash-1017": true,
}

// IsVisionModel 专职 VL 模型。
func IsVisionModel(model string) bool {
	return vlModels[strings.ToLower(strings.TrimSpace(model))]
}

// AcceptsImage 能否直接收图（VL + 目录过期但 wire 实测能收的主模型）。
func AcceptsImage(model string) bool {
	k := strings.ToLower(strings.TrimSpace(model))
	return vlModels[k] || imageCapableOverrides[k]
}

// VisionModel analyzeImage 两段式用的识图模型。
const VisionModel = "kimi-k2.6-vl"

// HasVisibleText 零宽/格式字符不算内容（按 Unicode 类别判，枚举必漏）。
func HasVisibleText(s string) bool {
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		if unicode.In(r, unicode.Cf, unicode.Cc, unicode.Cs, unicode.Mn, unicode.Me) {
			continue
		}
		switch r {
		case 'ᅟ', 'ᅠ', '⠀', 'ㅤ', 'ﾠ', '￼':
			continue
		}
		return true
	}
	return false
}

// ---- benefit 领取去重 + 自愈学习集（副线门禁）----

type claimFlight struct {
	at      time.Time
	promise chan error
	err     error
}

var (
	claimMu        sync.Mutex
	claimFlights   = map[string]*claimFlight{}
	learnedMu      sync.Mutex
	learnedBenefit = map[string]bool{}
	learnedOrder   []string
)

const claimDedupeWindow = 60 * time.Second
const learnedBenefitMax = 64

// MarkBenefitLearned 补头成功后记住（进程内，上限防撑爆）。
func MarkBenefitLearned(model string) {
	k := strings.ToLower(strings.TrimSpace(model))
	if k == "" {
		return
	}
	learnedMu.Lock()
	defer learnedMu.Unlock()
	if !learnedBenefit[k] {
		learnedBenefit[k] = true
		learnedOrder = append(learnedOrder, k)
		for len(learnedOrder) > learnedBenefitMax {
			delete(learnedBenefit, learnedOrder[0])
			learnedOrder = learnedOrder[1:]
		}
	}
}

// BenefitLearned 本进程内补头成功过。
func BenefitLearned(model string) bool {
	learnedMu.Lock()
	defer learnedMu.Unlock()
	return learnedBenefit[strings.ToLower(strings.TrimSpace(model))]
}

// ClaimBenefitShared 同凭据 60s 内只领一次（失败也复用，防写请求放大）。
func (c *Client) ClaimBenefitShared(ctx context.Context, cred SignCredential) error {
	key := cred.AccessKeyID
	claimMu.Lock()
	if f, ok := claimFlights[key]; ok && time.Since(f.at) < claimDedupeWindow {
		ch := f.promise
		claimMu.Unlock()
		select {
		case <-ch:
			claimMu.Lock()
			err := claimFlights[key].err
			claimMu.Unlock()
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	f := &claimFlight{at: time.Now(), promise: make(chan error)}
	claimFlights[key] = f
	if len(claimFlights) > 128 {
		for k := range claimFlights {
			if k != key {
				delete(claimFlights, k)
				break
			}
		}
	}
	claimMu.Unlock()
	err := c.ClaimBenefit(cred)
	claimMu.Lock()
	f.err = err
	close(f.promise)
	claimMu.Unlock()
	return err
}

// SetTransports 宿主出口接管：替换短请求/流式客户端（nil 保持原样）。
func (c *Client) SetTransports(short, stream *http.Client) {
	if short != nil {
		c.http = short
	}
	if stream != nil {
		c.streamHTTP = stream
	}
}

// analyzeImage 两段式：文本模型带图时先用 VL 模型识图，把图换成文字描述。
// 返回改写后的 body；无图/能收图/识图失败时原样返回（失败不掩盖原请求）。
func (c *Client) analyzeImages(ctx context.Context, body map[string]any, model string, cred SignCredential) map[string]any {
	if AcceptsImage(model) {
		return body
	}
	msgs, _ := body["messages"].([]map[string]any)
	var imgURL string
	for i := len(msgs) - 1; i >= 0 && imgURL == ""; i-- {
		if msgs[i]["role"] != "user" {
			continue
		}
		parts, _ := msgs[i]["content"].([]any)
		for _, p := range parts {
			pm, _ := p.(map[string]any)
			if pm["type"] == "image_url" {
				if iu, ok := pm["image_url"].(map[string]any); ok {
					imgURL, _ = iu["url"].(string)
				} else if s, ok := pm["image_url"].(string); ok {
					imgURL = s
				}
			}
		}
	}
	if imgURL == "" {
		return body
	}
	vlBody := map[string]any{
		"model": VisionModel, "stream": true,
		"stream_options":  map[string]any{"include_usage": true},
		"enable_thinking": false, "max_tokens": 1024, "temperature": 0,
		"messages": []map[string]any{{"role": "user", "content": []any{
			map[string]any{"type": "text", "text": "Describe this image in detail: OCR text, objects, layout, colors."},
			map[string]any{"type": "image_url", "image_url": map[string]any{"url": imgURL}},
		}}},
	}
	rc, err := c.sendChatV2(ctx, vlBody, "", cred, cred.SecurityToken, "", "", false)
	if err != nil {
		return body
	}
	comp, err := AggregateRaw(rc)
	rc.Close()
	if err != nil || comp == nil || strings.TrimSpace(comp.Content) == "" {
		return body
	}
	desc := "[image analysis by " + VisionModel + "] " + strings.TrimSpace(comp.Content)
	out := make(map[string]any, len(body))
	for k, v := range body {
		out[k] = v
	}
	newMsgs := make([]map[string]any, len(msgs))
	for i, m := range msgs {
		nm := make(map[string]any, len(m))
		for k, v := range m {
			nm[k] = v
		}
		if parts, ok := m["content"].([]any); ok {
			np := make([]any, 0, len(parts))
			for _, p := range parts {
				pm, _ := p.(map[string]any)
				if pm["type"] == "image_url" || pm["type"] == "input_image" || pm["type"] == "image" {
					np = append(np, map[string]any{"type": "text", "text": desc})
				} else {
					np = append(np, p)
				}
			}
			nm["content"] = np
		}
		newMsgs[i] = nm
	}
	out["messages"] = newMsgs
	// analyzeImage 工具对文本模型已由两段式代行，摘掉防模型再调。
	if tools, ok := out["tools"].([]map[string]any); ok {
		kept := tools[:0]
		for _, t := range tools {
			fn, _ := t["function"].(map[string]any)
			if fn != nil && fn["name"] == "analyzeImage" {
				continue
			}
			kept = append(kept, t)
		}
		if len(kept) == 0 {
			delete(out, "tools")
			delete(out, "tool_choice")
		} else {
			out["tools"] = kept
		}
	}
	return out
}

var errBenefitClaimGate = errors.New("benefit claim gated: model not confirmed benefit")

// benefitSelfHeal 副线自愈：benefit 缺失→确认过的才领一次再重试；
// 未注册→补头重试并学习。由 sendModelChatV2 调用。
func (c *Client) benefitSelfHeal(ctx context.Context, body map[string]any, model, traceID string, cred SignCredential, chatID, sessionID string, benefit bool, firstErr error) (io.ReadCloser, error, bool) {
	kind := ClassifyError(firstErr.Error())
	switch {
	case kind == ErrKindBenefitMissing && benefit:
		// 只有远端确认/学习过的模型才允许领（防打错模型名误发写请求）。
		if !BenefitLearned(model) && !isBenefitKnownAnyAccount(model) {
			// 去头降级：积分制账号无福利包时常规通道可能可用。
			rc, err := c.sendChatV2(ctx, body, traceID, cred, cred.SecurityToken, chatID, sessionID, false)
			return rc, err, true
		}
		if err := c.ClaimBenefitShared(ctx, cred); err != nil {
			rc, err := c.sendChatV2(ctx, body, traceID, cred, cred.SecurityToken, chatID, sessionID, false)
			return rc, err, true
		}
		rc, err := c.sendChatV2(ctx, body, traceID, cred, cred.SecurityToken, chatID, sessionID, true)
		return rc, err, true
	case kind == ErrKindModelNotRegistered && !benefit:
		rc, err := c.sendChatV2(ctx, body, traceID, cred, cred.SecurityToken, chatID, sessionID, true)
		if err == nil {
			MarkBenefitLearned(model)
		}
		return rc, err, true
	}
	return nil, nil, false
}

func isBenefitKnownAnyAccount(model string) bool { return BenefitModelKnown(model) }

// BenefitModelKnown 任一账号目录确认该模型为福利（种子不算确认）。
func BenefitModelKnown(model string) bool {
	key := strings.ToLower(strings.TrimSpace(model))
	catalog.RLock()
	defer catalog.RUnlock()
	for _, ac := range catalog.accounts {
		if ac.benefit[key] {
			return true
		}
	}
	return false
}

// BenefitModelIDs 三态：nil=未确认（无任一账号目录），非 nil=确认集合。
// 展示层只能 ===true 才挂「需福利包」角标，未确认不得误标整页。
func BenefitModelIDs() []string {
	catalog.RLock()
	defer catalog.RUnlock()
	if len(catalog.accounts) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := []string{}
	for _, ac := range catalog.accounts {
		for _, mi := range ac.infos {
			if mi.Benefit && !seen[strings.ToLower(mi.ID)] {
				seen[strings.ToLower(mi.ID)] = true
				out = append(out, mi.ID)
			}
		}
	}
	return out
}

// LastUserPrompt 最后一条真用户发言纯文本（工具结果不算，取不到返回 ""）。
func LastUserPrompt(msgs []ChatMessage) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role != "user" {
			continue
		}
		switch c := msgs[i].Content.(type) {
		case string:
			if strings.TrimSpace(c) != "" {
				return c
			}
		case []any:
			var sb strings.Builder
			hasImage := false
			for _, part := range c {
				pm, _ := part.(map[string]any)
				if pm["type"] == "text" {
					if t, _ := pm["text"].(string); t != "" {
						sb.WriteString(t)
					}
				}
				if pm["type"] == "image_url" {
					hasImage = true
				}
			}
			if sb.Len() > 0 {
				return sb.String()
			}
			if hasImage {
				continue
			}
		}
	}
	return ""
}

var _ = fmt.Sprintf
