package zen

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
)

// ============ zen 端点自适应（endpoint auto-learn） ============
//
// 背景：zen 免费层每个模型只服务一个原生端点（/chat/completions 或
// /v1/responses；官方 CLI 按模型分别只发其中之一）。网关事先不知道新模型的
// 端点——公共目录无该信号（29 个免费模型中 23 个无 provider 字段），唯一可靠
// 信号是上游拒绝本身：走错端点时上游报 500/400 + 端点错误特征。
//
// 机制：Upstream=="" 的模型先走 chat/completions（默认路径，零探测开销）；
// 若上游按"走错端点"模式拒绝，本次请求直接改走原生 responses 路径重试，
// 成功后 LearnZenEndpoint 把结论记进内存模型表（Source="learned"），本次
// 进程存续期内后续请求直达。学习结论不落盘、不进配置备份（2026-12 删除
// 跨重启持久化：其结论由上游错误派生，不归配置态所有，落盘只会污染
// 本地↔生产配置同步的指纹）；重启后该模型重新探测一遍，代价可接受。
//
// 已知 responses 模型（muse-spark，Upstream="responses"）不受影响：直达原生
// 路径，无探测、无重试。
//
// 误判防护（v2）：判定只看"上游按 HTTP 拒绝了"——具体状态码 + 响应体特征词，
// 绝不做整条错误文本的子串匹配。曾经的实现匹配任意错误串，而 DNS 失败的错误
// 文本是 "dial tcp: lookup ...: no such host"，命中关键词表里的 "no such" 后
// 会把一次瞬时断网固化成"该模型该走 responses"。纠错口：responses 路径若报
// 反向特征，learn 回 chat。

// ZenHTTPError zen 上游返回的非 2xx 答复（携带状态码）。
// 端点判定必须只依据"上游真的按 HTTP 拒绝了"，而不是错误文本——网络层错误
// （DNS 解析失败、拨号超时）的错误串里天然含 "no such host" 之类的词，靠子串
// 匹配会把一次瞬时断网当成端点信号。类型化错误让判定只看状态码。
type ZenHTTPError struct {
	Status int
	Body   string
	// RateLimited 该错误出自 IsRateLimited 分支（429，或关键词命中的 403/502/
	// 503）。同一状态码可能走完全不同的分支：FreeTier 的"干净" 403 意味着会话
	// 已死、收割机已触发；带限流关键词的 403 则意味着 key 刚被冷却、收割机
	// 根本没跑。消费者（如面板 Test）必须据此区分，不能只看 Status。
	RateLimited bool
}

func (e *ZenHTTPError) Error() string {
	return fmt.Sprintf("zen API %d: %s", e.Status, e.Body)
}

// HTTPStatus 让上游错误的状态码可被 upstreamErrorStatus 统一提取。
func (e *ZenHTTPError) HTTPStatus() int { return e.Status }

// ZenDeprecationFromError 从上游非 2xx 答复里识别弃用信号：
//   - 410 + body 带 "replacement":"<id>"（实测 mimo-v2.5-free 形态）→ 返回继任 ID；
//   - 400 + "model is unavailable" / "modeldeprecated"（实测 qwen3.6-plus-free
//     形态）→ 返回 ""（死亡标记由调用方带上模型 ID 完成）；
//   - 其余 → ""。
//
// 只有这两个 status 会触发判定：其他状态码即使错误体带 "replacement" 字样
// （部分通用错误的 suggestion 类字段）也绝不误判。
func ZenDeprecationFromError(status int, body string) (replacement string) {
	low := strings.ToLower(body)
	switch status {
	case http.StatusGone:
		if repl := ZenExtractReplacement(body); repl != "" {
			return repl
		}
	case http.StatusBadRequest:
		if strings.Contains(low, "model is unavailable") || strings.Contains(low, "modeldeprecated") {
			// 死亡标记由调用方带上模型 ID 完成（这里没有模型上下文）。
			return ""
		}
	}
	return ""
}

// ZenExtractReplacement 从 410 响应体提取继任模型 ID（宽松提取，不依赖完整
// 反序列化成功）。Go 的 encoding/json 字段匹配大小写不敏感，故 "Replacement"
// 与 "replacement" 都命中；这里额外覆盖 error.details / error.data /
// metadata 三种嵌套（上游不同错误封装层），并对非 JSON body 做一次保守的
// 文本回退。仅在调用方已确认为 410 时使用，误判面很窄。
func ZenExtractReplacement(body string) string {
	type replHolder struct {
		Replacement string `json:"replacement"`
	}
	var probe struct {
		Replacement string `json:"replacement"`
		Error       struct {
			Replacement string     `json:"replacement"`
			Details     replHolder `json:"details"`
			Data        replHolder `json:"data"`
		} `json:"error"`
		Metadata replHolder `json:"metadata"`
	}
	if json.Unmarshal([]byte(body), &probe) == nil {
		for _, cand := range []string{
			probe.Replacement,
			probe.Error.Replacement,
			probe.Error.Details.Replacement,
			probe.Error.Data.Replacement,
			probe.Metadata.Replacement,
		} {
			if cand != "" {
				return cand
			}
		}
	}
	// 非 JSON / 半截 JSON 回退：抓 "replacement" 后紧跟的字符串值。
	if m := ReReplacement.FindStringSubmatch(body); m != nil {
		return m[1]
	}
	return ""
}

// ReReplacement 宽松匹配 "replacement"（任意大小写引号形式）后的字符串字面量。
var ReReplacement = regexp.MustCompile(`(?i)["']?replacement["']?\s*[:=]\s*["']([A-Za-z0-9._/-]+)["']`)

// IsWrongEndpoint 上游错误是否呈"走错端点"特征。
// 判定严格基于状态码：
//   - 500：实测 spark 在 chat 端点上就是裸 500（body 是通用 Internal server error），
//     这是唯一能识别该模型端点的信号，保留。
//   - 400/404/405/422：再看 body 是否带路由特征词。
//   - 其余（含 502/503/504 瞬时网关、429/403 限流会话、以及所有非 ZenHTTPError
//     的网络层错误）：一律不学习。
func IsWrongEndpoint(err error) bool {
	var he *ZenHTTPError
	if !errors.As(err, &he) {
		return false // 网络层/序列化/取消等错误：与端点无关
	}
	if he.Status == http.StatusInternalServerError {
		return true
	}
	switch he.Status {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusUnprocessableEntity:
	default:
		return false
	}
	msg := strings.ToLower(he.Body)
	// 限流/配额/会话类 4xx 走正常重试/换 key，不做端点学习
	for _, kw := range []string{
		"freetier", "free tier", "rate limit", "ratelimit", "too many",
		"overloaded", "busy", "quota", "credit", "payment", "billing",
		"limit reached", "resourceexhausted", "session",
	} {
		if strings.Contains(msg, kw) {
			return false
		}
	}
	// 走错端点特征词（只看 4xx 的响应体，不再看任意错误文本）
	for _, kw := range []string{
		"not found", "no such", "unknown model", "unsupported",
		"invalid endpoint", "wrong endpoint", "use /v1/responses",
		"use /chat/completions", "endpoint",
	} {
		if strings.Contains(msg, kw) {
			return true
		}
	}
	return false
}

// IsWrongEndpointResponses 反向特征：responses 路径上报"该用 chat"。
// 同样只看带状态码的上游答复，避免网络错误误翻转。
func IsWrongEndpointResponses(err error) bool {
	var he *ZenHTTPError
	if !errors.As(err, &he) {
		return false
	}
	if he.Status != http.StatusBadRequest && he.Status != http.StatusNotFound && he.Status != http.StatusInternalServerError {
		return false
	}
	msg := strings.ToLower(he.Body)
	for _, kw := range []string{
		"use /chat/completions", "use /v1/chat", "invalid_endpoint",
	} {
		if strings.Contains(msg, kw) {
			return true
		}
	}
	return false
}

// LearnZenEndpoint 把实测端点结论记进内存模型表（"responses" 或 ""）。
// 与 ApplyZenCatalog 同样用副本替换：池内条目一旦发布就不再改写。
// 结论只活进程内（不落盘、不进备份）；Source="learned" 是进程内契约：
// ApplyZenCatalog 据此不重播种、IsZenFreeModel 据此认无后缀模型为免费。
func LearnZenEndpoint(modelID, upstream string) {
	zenModelsMu.Lock()
	defer zenModelsMu.Unlock()
	m, ok := zenModels[modelID]
	if ok && m != nil && m.Upstream != upstream {
		next := *m
		next.Upstream = upstream
		next.Source = "learned"
		zenModels[modelID] = &next
		log.Printf("zen endpoint learned: model=%s upstream=%q", modelID, upstream)
	}
}
