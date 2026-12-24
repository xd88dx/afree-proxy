package zen

// zen 上游调用与重试（2026-12-24 上帝文件拆分，纯搬运）。

import (
	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/keypool"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/toolrename"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

func CallZenResponsesAPI(ctx context.Context, params map[string]any, stream bool, opts ...ZenCallOpts) (*http.Response, int, error) {
	var o ZenCallOpts
	if len(opts) > 0 {
		o = opts[0]
	}
	cfg := GetZenConfig()
	model, _ := params["model"].(string)
	zm, ok := ResolveZenModel(model)
	if !ok {
		return nil, 0, fmt.Errorf("model %q is not a known zen model", model)
	}
	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/responses"

	zenStateMu.Lock()
	sem := zenSem
	zenStateMu.Unlock()
	select {
	case sem <- struct{}{}:
	case <-ctx.Done():
		return nil, 0, fmt.Errorf("client aborted: %w", ctx.Err())
	}
	// 信号量改为可管理持有：网络错误退避睡眠（最长 30s×N）期间必须释放槽位，
	// 否则 MaxConcurrency 满时 8 个遇故障请求能把整条链路挂住一分多钟
	//（2026-12-07 审计 #13；响应头看门狗注释已把「占着信号量」列为同类痛点）。
	semHeld := true
	defer func() {
		if semHeld {
			<-sem
		}
	}()

	// 0 是合法的显式值（面板写 0 = 不做睡眠重试）；负数防御归 3；
	// 超限钳到 MaxZenSleepRetries。配置加载侧 NormalizeZenRetries 已收敛，
	// 这里再兜一层防内存值手改失控。Load 时把 0 归 3 是为兼容旧文件缺键，
	// 面板保存后内存中的 0 不经 Load，故能真正生效（2026-12-12）。
	retries := cfg.Retries
	if retries < 0 {
		retries = 3
	}
	if retries > MaxZenSleepRetries {
		retries = MaxZenSleepRetries
	}
	delay := time.Second
	rateLimited := 0
	retryKey := ""          // 非空时重试沿用该 key（保持 key sess_ 一致）
	remapped := false       // 410 弃用迁移至多一次，防别名链循环
	sessionRetried := false // FreeTier 403 换新会话后同 key 重试至多一次
	// 指纹闸自愈（同 CallZenAPI，见该处注释）：barely-used key 的"日额度
	// 耗尽"形态 429 → 同 key 去客户端工具重试一次。
	stripTools := false
	toolRetryDone := false
	// keySwitches 限制"一次客户端请求最多冷却几个 key"（同 chat 路径）。
	// 预算 = min(retries, Max429KeySwitches=3)：面板 retries 小时按 retries，
	// 硬上限 3。
	keySwitches := 0
	maxKeySwitches := retries
	if maxKeySwitches > Max429KeySwitches {
		maxKeySwitches = Max429KeySwitches
	}
	// sleeps 是"等一会儿再用同一个 key"的预算，与 keySwitches 分开计。
	// 早先两者共用 attempt：换 key 的 continue 也会 ++attempt，于是 key 换得
	// 多的请求会把睡眠重试预算吃光——网络抖动 + 限流同时出现时反而一次都不重试，
	// 而"更该重试"的正是这种场景。
	sleeps := 0
	// 2026-10-27: fresh session per API call (ZenCallIdentity). Same
	// session across retries of this call, fresh if the key switches
	// or a 403 forces a refresh. See zen_session.go.
	callIdent := NewZenCallIdentity()
	// regionSwitches 区域门换出口预算 = min(retries, Max429KeySwitches=3)，
	// 再受 key 总数限制——避免「一个全出口区域门的模型把整池 key 轮一遍」。
	regionSwitches := 0
	maxRegionSwitches := retries
	if maxRegionSwitches > Max429KeySwitches {
		maxRegionSwitches = Max429KeySwitches
	}
	if maxRegionSwitches > len(cfg.Keys) {
		maxRegionSwitches = len(cfg.Keys)
	}

	for attempt := 0; attempt < MaxZenAttempts; attempt++ {
		if !kit.ConsumeAttempt(ctx) {
			break
		}
		// 全池停放（日额度耗尽）：与 chat 路径一致，不发上游往返，
		// 直接给出带恢复时刻的错误。
		if attempt == 0 && o.PinKey == "" && PinnedZenKey() == "" {
			if until, ok := ZenAllParkedUntil(); ok {
				log.Printf("  zen responses daily quota exhausted on every key: next probe %v, rejecting without upstream call",
					until.Format(time.RFC3339))
				return nil, 1, &ZenHTTPError{
					Status:      http.StatusTooManyRequests,
					RateLimited: true,
					Body: fmt.Sprintf("free daily quota exhausted on all %d key(s); next automatic probe at %s UTC",
						len(cfg.Keys), until.UTC().Format("2006-01-02 15:04 MST")),
				}
			}
		}
		// 先选 key：attempt==0 或尚无粘性 key 时轮转；重试链内沿用
		// retryKey（会话绑定要求 key 与 sess_ 一致；换 key 由下方
		// 限流/403 分支显式改写 retryKey 后 continue 实现）。
		// ZEN_PIN_KEY=n 时固定用第 n 个 key（排障直测），默认轮转。
		// pinKey（面板 Test）：整条调用链固定该 key，优先级最高——探测的
		// 结论只对被探测的 key 成立，中途换 key 会把别的 key 的成败算到它头上。
		var key string
		if o.PinKey != "" {
			key = o.PinKey
			retryKey = o.PinKey
		} else if pk := PinnedZenKey(); pk != "" {
			key = pk
			retryKey = pk
		} else if retryKey == "" {
			retryKey = PickZenKey()
		}
		key = retryKey
		if key == "" {
			return nil, rateLimited, ZenNoKeyError()
		}
		// 出口由 key 决定：隔离模式下同一 key 永远从绑定 IP 出现（主→备）；
		// 绑定出口全不可用时短冷却该 key 并清空 retryKey 换下一个 —— 绝不
		// 退回其他出口（那会让粘性会话的 IP 漂移）。
		proxyURL, pidx, exitOK := Host.BoundExitFor(key)
		if !exitOK {
			if o.PinKey != "" || PinnedZenKey() != "" {
				return nil, rateLimited, ZenBlockedExitErr(key)
			}
			CooldownZenKey(key, 2*time.Minute)
			retryKey = ""
			log.Printf("  zen responses key#%d bound proxies unavailable, skipping key for 2m", KeyIndex(key))
			continue
		}
		viaProxy := "direct"
		if proxyURL != "" {
			viaProxy = kit.MaskProxyURL(proxyURL)
		}
		// 每次调用新铸会话（2026-10-27，a99d94b）：同一调用的重试沿用同一
		// 会话，新调用/换 key 重新铸；msg_ 请求 ID 仍每次随机。
		// （key 为空已在上方报错返回。）
		sess, user, ua := callIdent.forKey(key)
		body := BuildZenResponsesBody(params, zm.ID, sess)
		// 工具改名（同 CallZenAPI；responses 形态：tools[].name + input 的
		// function_call 项）。
		if m := toolrename.Build(toolrename.KindZen, zenRenameCandidateNames(params)); m != nil {
			toolrename.RewriteResponsesForm(body, m)
		}
		if stripTools {
			// 指纹闸自愈：只留 gate stub（tool_choice 已恒 auto）。
			body["tools"] = ZenMergeResponsesTools(nil)
		}
		// 上游 body 用客户端字节形态序列化（不转义 <>&、固定键序）——见
		// kit.MarshalWireJSON 注释。响应方向（chat 聚合、日志）仍用标准 marshal。
		bodyJSON, err := kit.MarshalWireJSON(body)
		if err != nil {
			return nil, rateLimited, fmt.Errorf("marshal zen responses body: %w", err)
		}
		req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyJSON))
		if err != nil {
			return nil, rateLimited, fmt.Errorf("create zen responses request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", ua)
		// x-opencode-session-id：真实 CLI 两个头都发（request.ts）；对本仓库的
		// 格式门结论无害，补上只为字节级对齐官方流量。
		SetZenGateHeaders(req, sess, user, key)
		log.Printf("  zen upstream: model=%s responses stream=%v via=%s key=#%d attempt=%d session=%s",
			zm.ID, stream, viaProxy, KeyIndex(key), attempt+1, kit.Truncate(sess, 24))
		Host.LogUpstreamInfo(ctx, fmt.Sprintf("key#%d", KeyIndex(key)))

		// hsStart 拨号前打点（与 cline 路径同口径）：Do 返回即隧道建立（首字节未回），
		// 差值=TCP+TLS+CONNECT 握手耗时。此前恒传 0，导致 zen/opencode 出口的
		// 「平均握手延迟」徽标永远无样本（面板显示 -），只有在线率在动。
		hsStart := time.Now()
		// 流式请求的响应头看门狗（与 cline 同款，复用 clineHeaderWatchdogFor）：
		// 黑洞出口（TCP 通、响应头被静默丢弃）会把请求悬到共用 transport 的
		// ResponseHeaderTimeout（5 分钟）甚至更久（2026-11-05 生产实证 632 秒），
		// 期间占着并发信号量且换 key 重试链不触发。只包流式——非流式的响应头
		// 要等整段生成完成，看门狗语义不成立。
		doCtx, stopWatch := ctx, func() bool { return false }
		if stream {
			doCtx, stopWatch = Host.ClineHeaderWatchdogFor(ctx, ZenHeaderTimeout())
		}
		resp, err := exitpool.ClientFor(proxyURL).Do(req.WithContext(doCtx))
		if stopWatch() {
			log.Printf("  zen upstream: response header watchdog fired after %v (exit unresponsive, retrying)", ZenHeaderTimeout())
			err = fmt.Errorf("zen response header watchdog fired after %v", ZenHeaderTimeout())
		}
		if err == nil {
			mainP, backupP, boundP := Host.KeyBindingOf(key)
			Host.LogUpstreamExitType(ctx, exitpool.ProxyExitType(proxyURL, mainP, backupP, boundP))
			exitpool.RecordProxyOutcome(exitpool.KindZen, proxyURL, true, nil, time.Since(hsStart).Milliseconds())
		}
		if err != nil {
			if ctx.Err() != nil {
				return nil, rateLimited, fmt.Errorf("client aborted: %w", err)
			}
			if pidx >= 0 {
				// shouldCooldownExit 纯查询（不写计数），真正的 strike 记账与冷却
				// 在下面的 recordProxyOutcome 单点完成。建连失败与隧道后流错误
				// 都是 60s 窗口 2-strike（2026-10-31）。
				if scope, cool := exitpool.ShouldCooldownExit(exitpool.KindZen, proxyURL, err); cool {
					if scope == "global" {
						exitpool.CooldownUpstreamProxy(pidx, 2*time.Minute)
					} else {
						exitpool.CooldownUpstreamProxyFor(exitpool.KindZen, pidx, exitpool.PlatformCooldownConst)
					}
					log.Printf("  zen proxy failed (%v), cooldown exit %s %s for 2m", err, scope, viaProxy)
				} else {
					log.Printf("  zen upstream-side stream error (%v) on exit %s — not cooling the exit", err, viaProxy)
				}
				exitpool.RecordProxyOutcome(exitpool.KindZen, proxyURL, false, err, 0)
			}
			if sleeps < retries {
				// 睡眠期间释放槽位（同 chat 路径，见 defer 注释）。
				log.Printf("  zen responses network error (%v), retry %d/%d after %v", err, sleeps+1, retries, delay)
				<-sem
				semHeld = false
				if !SleepCtx(ctx, kit.WithRetryJitter(delay)) {
					return nil, rateLimited, fmt.Errorf("client aborted during retry wait")
				}
				select {
				case sem <- struct{}{}:
					semHeld = true
				case <-ctx.Done():
					return nil, rateLimited, fmt.Errorf("client aborted: %w", ctx.Err())
				}
				delay = ZenRetryDelay(delay)
				sleeps++
				continue
			}
			return nil, rateLimited, fmt.Errorf("zen responses request: %w", err)
		}
		// 显式 Accept-Encoding 关闭了 net/http 的自动解压，必须自己解。
		if derr := kit.DecodeResponse(resp); derr != nil {
			resp.Body.Close()
			return nil, rateLimited, fmt.Errorf("zen responses decode: %w", derr)
		}
		if resp.StatusCode == http.StatusOK {
			ZenSessionMarkSuccess(key)
			if stripTools {
				log.Printf("  zen fingerprint gate bypassed: request served without client tools (key#%d) — client tool capability lost for this round", KeyIndex(key))
			}
			if stream {
				resp.Header.Set("X-Afree-Used-Key", key)
				keypool.RecordSuccess("zen", key)
				return resp, rateLimited, nil
			}
			// 非流式：内部聚合为 chat completions 形态后返回
			chat, aerr := ResponsesSSEToChat(resp)
			if aerr != nil {
				return nil, rateLimited, aerr
			}
			chat["model"] = zm.ID
			data, merr := json.Marshal(chat)
			if merr != nil {
				return nil, rateLimited, merr
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header: http.Header{
					"Content-Type":     []string{"application/json"},
					"X-Afree-Used-Key": []string{key},
				},
				Body: io.NopCloser(bytes.NewReader(data)),
			}, rateLimited, nil
		}

		bodyBytes := kit.ReadBody(resp)
		resp.Body.Close()
		// 类型化错误携带状态码：端点学习只认"上游按 HTTP 拒绝了"，
		// 不认错误文本（网络错误串里也有 "no such host" 之类的词）
		apiErr := &ZenHTTPError{Status: resp.StatusCode, Body: kit.Truncate(bodyBytes, 500)}

		if IsRateLimited(resp.StatusCode, bodyBytes) {
			rateLimited++
			// 上游按限流处理（429，或关键词命中的 403/502/503）：标记随错误
			// 返回，消费者据此区分"限流型 403"（key 已冷却、收割机未触发）与
			// "会话死亡型 403"（FreeTier，触发收割机）。
			apiErr.RateLimited = true
			// 原样记录上游的 Retry-After（HTTP 日期还是秒数、值是多少）：
			// 冷却时长完全由它决定，而面板只能看到换算后的截止时刻。没有这行，
			// "这个 key 为什么冷却这么久"只能靠猜（实测 FreeUsageLimitError
			// 的 Retry-After 落在每日窗口复位点，见 README.md Troubleshooting 一节）。
			rawRetry := resp.Header.Get("Retry-After")
			raDur := kit.ParseRetryAfter(rawRetry)
			// 日额度耗尽 != 瞬时节流：前者今天不会再好，逐请求重试只是把
			// IDE 的重试风暴放大成对上游的持续打点（还会让每个失败都记一次
			// rateLimited，统计失真）。判定后改为"停放该 key"，停放期内
			// PickZenKey 直接跳过，到期只放一个探针。
			if ZenDailyExhausted(resp.StatusCode, bodyBytes, raDur) {
				// 指纹闸自愈（同 CallZenAPI 分支）：barely-used key 的伪额度
				// 429 → 同 key 去客户端工具重试一次，仍耗尽才停放。
				if used := zenKeyTokensToday(key); !toolRetryDone && o.PinKey == "" && PinnedZenKey() == "" && used <= zenFingerprintSuspectTokens {
					toolRetryDone = true
					stripTools = true
					log.Printf("  zen responses daily-quota-shaped 429 on barely-used key#%d (%d tok today): suspect fingerprint gate, retrying same key without client tools (dropped: %s)",
						KeyIndex(key), used, kit.Truncate(zenClientToolNames(params), 260))
					continue
				}
				parked := ParkZenKey(key, bodyBytes)
				log.Printf("  zen responses daily quota exhausted (429) key#%d: parked %v (probe #%d), Retry-After=%q",
					KeyIndex(key), parked, ZenParkProbeCount(key), rawRetry)
				// 停放后立即尝试换到别的 key：多 key 池里这一条就把
				// "一个 key 用完"变成"池子继续可用"。
				if o.PinKey == "" && keySwitches < maxKeySwitches {
					if next := PickZenKey(); next != "" && next != key && !ZenKeyCooling(next) {
						log.Printf("  zen responses daily quota exhausted: switching to next zen key (switch %d/%d)",
							keySwitches+1, maxKeySwitches)
						key = next
						retryKey = next
						keySwitches++
						continue
					}
				}
				return nil, rateLimited, apiErr
			}
			applied := CooldownZenKey(key, raDur)
			log.Printf("  zen rate limited (%d) key#%d: Retry-After=%q -> cooldown %v",
				resp.StatusCode, KeyIndex(key), rawRetry, applied)
			// pinKey（面板 Test）：探测结论必须是被探测 key 自己的——立即原样
			// 上报 429（冷却已在上一行生效），不换 key 重试、不吃重试睡眠。
			if o.PinKey != "" {
				return nil, rateLimited, apiErr
			}
			if keySwitches < maxKeySwitches {
				if next := PickZenKey(); next != "" && next != key && !ZenKeyCooling(next) {
					// 必须同步改写 retryKey：循环头 key=retryKey，只改 key 不改
					// retryKey 会让下一次迭代继续用刚冷却的旧 key，无限 429 空转。
					log.Printf("  zen responses rate limited (%d), switching to next zen key (%d configured, switch %d/%d)",
						resp.StatusCode, len(cfg.Keys), keySwitches+1, maxKeySwitches)
					key = next
					retryKey = next
					keySwitches++
					continue
				}
			} else if len(cfg.Keys) > keySwitches+1 {
				log.Printf("  zen responses rate limited (%d): key-switch budget exhausted (%d/%d) with %d key(s) configured, not cooling the rest",
					resp.StatusCode, keySwitches, maxKeySwitches, len(cfg.Keys))
			}
			// 无 key 可换时快速失败，语义与 chat 路径一致（见那里的长注释）：
			// 睡 30s 后必然重撞同一个已冷却的 key，只是把客户端连接挂住。
			// 同 chat 路径：429 不睡眠重试（睡完只会重撞同一个刚冷却的 key）。
			log.Printf("  zen responses rate limited (%d): failing fast (key switching already attempted)",
				resp.StatusCode)
			// 限流不是"zen 挂了"：上游明确回了 HTTP 429，服务正常，只是这个
			// key/身份当前超了窗口。把它计入故障转移会让一次瞬时节流把整个 zen
			// 路由切走（cline 池为空时客户端直接吃 401），而限流本来已由 key
			// 冷却 + 换 key + 重试处理。故此处不推进 failover。
			return nil, rateLimited, apiErr
		}

		// 5xx 不再推进任何全局状态：故障转移已删除，上游 500 直接按重试/
		// 报错路径处理（同 chat 路径注释：pinned 探测结论只属于这次点击）。
		// 区域门（403 RegionError）必须排在通用会话 403 之前：它按出口 IP
		// 判定（换出口即 200），不是会话/账号问题——先短封当前出口、换绑定
		// 另一出口的 key 重试；无路可走才短标死模型（见 zen_region.go）。
		if resp.StatusCode == http.StatusForbidden && IsRegionErrorBody(bodyBytes) {
			if o.PinKey != "" || PinnedZenKey() != "" {
				return nil, rateLimited, apiErr
			}
			if regionSwitches < maxRegionSwitches {
				if next, ok := handleZenRegionGate(zm.ID, key, proxyURL, pidx, false); ok {
					regionSwitches++
					key, retryKey = next, next
					continue
				}
			} else {
				ZenMarkModelRegionDead(zm.ID)
			}
			return nil, rateLimited, apiErr
		}
		// 会话失效（FreeTier 403 且非限流）：403 针对 key/会话，换到别的 key 只会
		// 把同一批坏状态扩散到全池，绕过不了它。正确做法是同一 key 上同步换一次
		// 会话再重试一次（sessionRetried 保证本请求至多一次）；仍 403 则该 key
		// 确实不可用——短暂冷却并快速失败，不再跨 key 扇出。
		if resp.StatusCode == http.StatusForbidden {
			// pinKey（面板 Test）：探测结论只属于这次点击，绝不触碰会话状态、
			// 不冷却、不重试——同 key 立刻原样上报。
			if o.PinKey != "" {
				return nil, rateLimited, apiErr
			}
			// 持续性故障闸门（与 chat 路径同款，见 ZenSessionRefreshedRecently）。
			if ZenSessionRefreshedRecently(key, time.Now()) {
				ZenSessionFailed(key)
				applied := CooldownZenKey(key, zenForbiddenCooldown)
				log.Printf("  zen responses session rejected (403) again within %v of a local refresh [%s] key#%d via=%s: key/exit suspect, cooled %v (no re-mint)",
					zenForbiddenEscalateWindow, ZenSessionDesc(key), KeyIndex(key), viaProxy, applied)
				return nil, rateLimited, apiErr
			}
			if !sessionRetried {
				sessionRetried = true
				log.Printf("  zen responses session rejected (403) [%s] key#%d: minting fresh session for this call, retry same key",
					kit.Truncate(sess, 24), KeyIndex(key))
				callIdent.refresh(key)
				continue
			}
			// 换新后仍 403：该 key 不可用，冷却 5 分钟后快速失败。
			ZenSessionFailed(key)
			applied := CooldownZenKey(key, 5*time.Minute)
			log.Printf("  zen responses session rejected twice (403) key#%d: key cooled %v, failing fast (no cross-key fan-out)",
				KeyIndex(key), applied)
			return nil, rateLimited, apiErr
		}
		// 弃用迁移（410 + replacement / 400 unavailable）：非 pin 探测才迁移——
		// 探测的结论只属于这次点击，不得改写共享状态。
		if resp.StatusCode == http.StatusGone || resp.StatusCode == http.StatusBadRequest {
			if migrated := ZenHandleDeprecatedModel(resp.StatusCode, bodyBytes, zm.ID, params, o.PinKey != "", remapped); migrated {
				remapped = true
				// params["model"] 已改写为继任模型；重建 body 后就地重试。
				body = BuildZenResponsesBody(params, params["model"].(string), sess)
				// 与 chat 路径 410 重建同款（CallZenAPI 尾部）：重放出站改名、
				// 保全指纹 strip——否则重建会把客户端工具真名带回出站，改名在
				// 迁移请求上静默失效、strip 后工具回潮（2026-11-27 审计 S4）。
				if m := toolrename.Build(toolrename.KindZen, zenRenameCandidateNames(params)); m != nil {
					toolrename.RewriteResponsesForm(body, m)
				}
				if stripTools {
					// 指纹自愈的 strip 必须跨 410 重建存活。
					body["tools"] = ZenMergeResponsesTools(nil)
				}
				bodyJSON, err = kit.MarshalWireJSON(body)
				if err != nil {
					return nil, rateLimited, fmt.Errorf("marshal zen responses body: %w", err)
				}
				zm, _ = ResolveZenModel(params["model"].(string))
				if zm == nil {
					// 极窄竞态（继任模型刚被目录修剪）：退回原错误，不裸解引用。
					return nil, rateLimited, apiErr
				}
				continue
			}
		}
		return nil, rateLimited, apiErr
	}
	// 循环上限兜底（MaxZenAttempts）：正常路径全部 return/continue 有界，
	// 走到这里说明计数器出了偏差，宁可失败也不要空转。
	return nil, rateLimited, fmt.Errorf("zen responses: retry budget exhausted")
}

// CallZenAPI 调用 zen 上游,带限流防御: 并发信号量 + 指数退避重试 + 代理冷却 + 故障计数
// 返回 (响应, 命中限流次数, 错误)。
// ctx 来自客户端请求: 客户端取消（IDE abort）时立即终止上游调用,不重试、
// 不计数、不冷却任何 key/代理 —— 客户端行为不会污染限流状态。
func CallZenAPI(ctx context.Context, params map[string]any, stream bool, opts ...ZenCallOpts) (*http.Response, int, error) {
	var o ZenCallOpts
	if len(opts) > 0 {
		o = opts[0]
	}
	cfg := GetZenConfig()
	body := BuildZenBody(params, stream)
	// 工具改名（2026-11-21，免费层身份指纹闸名称面对策）：在 BuildZenBody
	// 之后应用。gate 工具名不在映射内原样
	// 保留（过闸必需）；历史 tool_calls 一并改写（指纹面在历史里同样成立）。
	// 平台勾选/开关在 toolrename.Build 内判定（gwconfig 全局配置）。
	if m := toolrename.Build(toolrename.KindZen, zenRenameCandidateNames(params)); m != nil {
		toolrename.RewriteChatForm(body, m)
	}

	// 上游 body 用客户端字节形态序列化（不转义 <>&、固定键序）——见
	// kit.MarshalWireJSON 注释。响应方向（chat 聚合、日志）仍用标准 marshal。
	bodyJSON, err := kit.MarshalWireJSON(body)
	if err != nil {
		return nil, 0, fmt.Errorf("marshal zen body: %w", err)
	}

	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/chat/completions"

	// 先取信号量再等待：不能在持有 zenStateMu 时阻塞在 channel 上，
	// 否则并发打满时（in-flight 调用要拿 zenStateMu 记成功/失败才能释放槽位）
	// 会形成确定性死锁。ctx 取消（客户端 abort）时不再占用槽位。
	zenStateMu.Lock()
	sem := zenSem
	zenStateMu.Unlock()
	select {
	case sem <- struct{}{}:
	case <-ctx.Done():
		return nil, 0, fmt.Errorf("client aborted: %w", ctx.Err())
	}
	// 信号量改为可管理持有：网络错误退避睡眠（最长 30s×N）期间必须释放槽位，
	// 否则 MaxConcurrency 满时 8 个遇故障请求能把整条链路挂住一分多钟
	//（2026-12-07 审计 #13；响应头看门狗注释已把「占着信号量」列为同类痛点）。
	semHeld := true
	defer func() {
		if semHeld {
			<-sem
		}
	}()

	// 同 CallZenResponsesAPI：0 = 面板显式零重试，负数归 3，超限钳制。
	retries := cfg.Retries
	if retries < 0 {
		retries = 3
	}
	if retries > MaxZenSleepRetries {
		retries = MaxZenSleepRetries
	}
	delay := time.Second
	rateLimited := 0
	remapped := false       // 410 弃用迁移至多一次，防别名链循环
	sessionRetried := false // FreeTier 403 换新会话后同 key 重试至多一次
	// keySwitches 限制"一次客户端请求最多冷却几个 key"。
	//
	// 2026-10-30 实测事故：一个 291 条消息的大请求 429 后，下面的换 key 分支
	// 用 `continue` 绕过了重试判断，循环头又没有上界——结果 4 秒内把池里 5 个
	// key 全部冷却到 24h（maxCooldown）。一次请求的规模问题因此被放大成
	// "整池被封"的假象。
	//
	// 语义区分：睡眠重试（sleeps < retries）是"等一等再用同一个 key"，成本低；
	// 换 key 会永久冷却一个 key，成本高且不可逆。故单独计数、单独设上限，
	// 不占用重试预算。2026-12-07 用户定：预算 = min(retries, Max429KeySwitches=3)，
	// 即一次请求最多触碰 1 + 3 = 4 个 key，最多冷却 4 个。
	keySwitches := 0
	maxKeySwitches := retries
	if maxKeySwitches > Max429KeySwitches {
		maxKeySwitches = Max429KeySwitches
	}
	// sleeps 与 keySwitches 分开计（见 CallZenResponsesAPI 同注）。
	sleeps := 0
	// 2026-10-27: fresh session per API call (ZenCallIdentity). Same
	// session across retries of this call, fresh if the key switches
	// or a 403 forces a refresh. See zen_session.go.
	callIdent := NewZenCallIdentity()
	// regionSwitches 区域门换出口预算（同 responses 路径）=
	// min(retries, Max429KeySwitches=3)，再受 key 总数限制，
	// 防止全出口区域门的模型把整池 key 轮一遍。
	regionSwitches := 0
	maxRegionSwitches := retries
	if maxRegionSwitches > Max429KeySwitches {
		maxRegionSwitches = Max429KeySwitches
	}
	if maxRegionSwitches > len(cfg.Keys) {
		maxRegionSwitches = len(cfg.Keys)
	}
	// retryKey pins the key for the duration of this call. Previously
	// this was an emergent property of the sticky session: PickZenKey
	// prefers keys with a live session, so a 403 retry naturally stayed
	// on the same key. With fresh sessions there is no live session to
	// prefer, so without this pin a 403 retry would round-robin to the
	// next key and fan a single session failure out across the pool.
	// Rate-limit switching (below) is the only branch that rewrites it,
	// mirroring CallZenResponsesAPI.
	retryKey := ""
	// 指纹闸自愈（2026-11-21，见 daily-exhausted 分支与 zen_toolshape.go
	// 机制注释）：当天几乎没用的 key 吃到"日额度耗尽"形态 429，大概率是
	// 免费层身份指纹闸命中（按请求内容判定，换 key 无用——实测一次请求
	// 沿 failover 链烧 4 把 key）。stripTools=true 时出站 body 去掉客户端
	// 工具重试一次（至多一次，toolRetryDone 防重入）；成功即自愈（本轮
	// 无工具能力），仍耗尽则按真额度停放走原链路。
	stripTools := false
	toolRetryDone := false

	for attempt := 0; attempt < MaxZenAttempts; attempt++ {
		if !kit.ConsumeAttempt(ctx) {
			break
		}
		// 全池停放（日额度耗尽）：连一个上游往返都不发，直接给出带恢复
		// 时刻的明确错误。这是停放的真正收益——IDE 的重试风暴不会再
		// 逐个变成上游请求，用户看到的是"X 点恢复"而不是一串 429。
		// 面板 Test（pinKey）不受此限：管理员要能主动探一次。
		if attempt == 0 && o.PinKey == "" && PinnedZenKey() == "" {
			if until, ok := ZenAllParkedUntil(); ok {
				log.Printf("  zen daily quota exhausted on every key: next probe %v, rejecting without upstream call",
					until.Format(time.RFC3339))
				return nil, 1, &ZenHTTPError{
					Status:      http.StatusTooManyRequests,
					RateLimited: true,
					Body: fmt.Sprintf("free daily quota exhausted on all %d key(s); next automatic probe at %s UTC",
						len(cfg.Keys), until.UTC().Format("2006-01-02 15:04 MST")),
				}
			}
		}
		// 先选 key 再解析出口：隔离模式要求出口由 key 的绑定决定（同一 key
		// 永远从同一 IP 出现）；未绑定 key 在 egress 钉定生效时用自动分配的
		// 固定出口，否则走池轮转（未配置代理时直连）。
		// 客户端身份：每次 API 调用全新会话（2026-10-27，见 zen_session.go），
		// 同一调用的重试沿用同一会话，msg_ 请求 ID 每次随机。
		// ZEN_PIN_KEY=n 时固定用第 n 个 key（单 key 直测/排障），默认轮转。
		// pinKey（面板 Test）优先且不碰轮转指针：一次探测不该挪动 round-robin
		// 的游标，否则每点一次 Test 都会让下一次正常请求换 key。
		var key string
		if o.PinKey != "" {
			key = o.PinKey
			retryKey = o.PinKey
		} else if pk := PinnedZenKey(); pk != "" {
			key = pk
			retryKey = pk
		} else if retryKey == "" {
			retryKey = PickZenKey()
		}
		key = retryKey
		if key == "" {
			// 空池 / 全隔离挡住 / egress 钉定容量不足（代理比 key 少）——
			// ZenNoKeyError 按当前生效模式选对应文案（含 egress 容量口径）。
			return nil, rateLimited, ZenNoKeyError()
		}
		proxyURL, pidx, exitOK := Host.BoundExitFor(key)
		if !exitOK {
			// ZEN_PIN_KEY/pinKey 固定死的 key 没有可换的余地，直接报错；
			// 正常轮转把该 key 短冷却（PickZenKey 下一轮跳过它）后换 key。
			if o.PinKey != "" || PinnedZenKey() != "" {
				return nil, rateLimited, ZenBlockedExitErr(key)
			}
			CooldownZenKey(key, 2*time.Minute)
			// 清空 retryKey 换下一个 key（与 CallZenResponsesAPI 同款）。留着的话
			// 下一轮 retryKey 非空会跳过 PickZenKey 原样复用本 key，而其绑定出口
			// 在冷却期内恒不可用——2026-11-06 生产实证：出口 10 分钟冷却期内单
			// key 无睡眠无限自旋，刷出 30 万+ 行日志并打满一核。
			retryKey = ""
			log.Printf("  zen key#%d bound proxies unavailable, skipping key for 2m", KeyIndex(key))
			continue
		}
		viaProxy := "direct"
		if proxyURL != "" {
			viaProxy = kit.MaskProxyURL(proxyURL)
		}
		req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(bodyJSON))
		if err != nil {
			return nil, rateLimited, fmt.Errorf("create zen request: %w", err)
		}
		// Fresh session per API call (2026-10-27, see ZenCallIdentity).
		sess, user, ua := callIdent.forKey(key)
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", ua)
		// x-opencode-session-id：真实 CLI 两个头都发（request.ts），见 responses 路径。
		SetZenGateHeaders(req, sess, user, key)

		log.Printf("  zen upstream: model=%s stream=%v msgs=%d via=%s key=#%d attempt=%d session=%s",
			body["model"], stream, Host.GetMsgCount(params), viaProxy, KeyIndex(key), attempt+1, kit.Truncate(sess, 24))
		Host.LogUpstreamInfo(ctx, fmt.Sprintf("key#%d", KeyIndex(key)))

		// hsStart 拨号前打点（与 cline 路径同口径）：Do 返回即隧道建立（首字节未回），
		// 差值=TCP+TLS+CONNECT 握手耗时。此前恒传 0，导致 zen/opencode 出口的
		// 「平均握手延迟」徽标永远无样本（面板显示 -），只有在线率在动。
		hsStart := time.Now()
		// 流式请求的响应头看门狗（与 cline 同款，复用 clineHeaderWatchdogFor）：
		// 黑洞出口（TCP 通、响应头被静默丢弃）会把请求悬到共用 transport 的
		// ResponseHeaderTimeout（5 分钟）甚至更久（2026-11-05 生产实证 632 秒），
		// 期间占着并发信号量且换 key 重试链不触发。只包流式——非流式的响应头
		// 要等整段生成完成，看门狗语义不成立。
		doCtx, stopWatch := ctx, func() bool { return false }
		if stream {
			doCtx, stopWatch = Host.ClineHeaderWatchdogFor(ctx, ZenHeaderTimeout())
		}
		resp, err := exitpool.ClientFor(proxyURL).Do(req.WithContext(doCtx))
		if stopWatch() {
			log.Printf("  zen upstream: response header watchdog fired after %v (exit unresponsive, retrying)", ZenHeaderTimeout())
			err = fmt.Errorf("zen response header watchdog fired after %v", ZenHeaderTimeout())
		}
		if err == nil {
			mainP, backupP, boundP := Host.KeyBindingOf(key)
			Host.LogUpstreamExitType(ctx, exitpool.ProxyExitType(proxyURL, mainP, backupP, boundP))
			exitpool.RecordProxyOutcome(exitpool.KindZen, proxyURL, true, nil, time.Since(hsStart).Milliseconds())
		}
		if err != nil {
			// 客户端取消: 立即返回,不重试不冷却不计故障
			if ctx.Err() != nil {
				return nil, rateLimited, fmt.Errorf("client aborted: %w", err)
			}
			// 隧道层失败才冷却出口: 拨号/握手/连接被重置。冷却从 5m 缩到 2m ——
			// 上游过载时 CF 重置连接的表现与死代理相同,5~10 分钟的冷却会让
			// 几次慢模型测试就毒化整个池;2 分钟仍能跳过真死代理,又快速自愈。
			if pidx >= 0 {
				// shouldCooldownExit 纯查询（不写计数），真正的 strike 记账与冷却
				// 在下面的 recordProxyOutcome 单点完成。建连失败与隧道后流错误
				// 都是 60s 窗口 2-strike（2026-10-31）。
				if scope, cool := exitpool.ShouldCooldownExit(exitpool.KindZen, proxyURL, err); cool {
					if scope == "global" {
						exitpool.CooldownUpstreamProxy(pidx, 2*time.Minute)
					} else {
						exitpool.CooldownUpstreamProxyFor(exitpool.KindZen, pidx, exitpool.PlatformCooldownConst)
					}
					log.Printf("  zen proxy failed (%v), cooldown exit %s %s for 2m", err, scope, viaProxy)
				} else {
					log.Printf("  zen upstream-side stream error (%v) on exit %s — not cooling the exit", err, viaProxy)
				}
				exitpool.RecordProxyOutcome(exitpool.KindZen, proxyURL, false, err, 0)
			}
			// 网络错误:退避重试(不计入故障转移,瞬时可恢复);ctx 取消时中断等待
			if sleeps < retries {
				log.Printf("  zen network error (%v), retry %d/%d after %v", err, sleeps+1, retries, delay)
				<-sem
				semHeld = false
				if !SleepCtx(ctx, kit.WithRetryJitter(delay)) {
					return nil, rateLimited, fmt.Errorf("client aborted during retry wait")
				}
				select {
				case sem <- struct{}{}:
					semHeld = true
				case <-ctx.Done():
					return nil, rateLimited, fmt.Errorf("client aborted: %w", ctx.Err())
				}
				delay = ZenRetryDelay(delay)
				sleeps++
				continue
			}
			return nil, rateLimited, fmt.Errorf("zen request: %w", err)
		}
		// 显式 Accept-Encoding 关闭了 net/http 的自动解压，必须自己解。
		if derr := kit.DecodeResponse(resp); derr != nil {
			resp.Body.Close()
			return nil, rateLimited, fmt.Errorf("zen decode: %w", derr)
		}
		if resp.StatusCode == http.StatusOK {
			ZenSessionMarkSuccess(key)
			resp.Header.Set("X-Afree-Used-Key", key)
			if stripTools {
				log.Printf("  zen fingerprint gate bypassed: request served without client tools (key#%d) — client tool capability lost for this round", KeyIndex(key))
			}
			keypool.RecordSuccess("zen", key)
			return resp, rateLimited, nil
		}

		bodyBytes := kit.ReadBody(resp)
		resp.Body.Close()
		// 类型化错误携带状态码（同 CallZenResponsesAPI）：端点学习只看状态码
		apiErr := &ZenHTTPError{Status: resp.StatusCode, Body: kit.Truncate(bodyBytes, 500)}

		if IsRateLimited(resp.StatusCode, bodyBytes) {
			rateLimited++
			// 上游按限流处理（标记随错误返回，同 responses 路径）。
			apiErr.RateLimited = true
			// 不冷却出口代理: 代理成功送达了 HTTP 响应,它没有故障。限流是 zen
			// 对 key/身份/IP 组合的判定,把出口毒化 10 分钟只会让上游繁忙期
			// (慢模型 503/429)把整个池打瘫;下一次尝试的轮转自然换到下一出口,
			// key 冷却 + 轮转已足够分摊负载。
			// 冷却当前 key；若还有其他未冷却 key 则立即切换重试（不睡眠）。
			// Retry-After 原样入日志（同 responses 路径）。
			rawRetry := resp.Header.Get("Retry-After")
			raDur := kit.ParseRetryAfter(rawRetry)
			// 日额度耗尽 != 瞬时节流：前者今天不会再好，逐请求重试只是把
			// IDE 的重试风暴放大成对上游的持续打点（还会让每个失败都记一次
			// rateLimited，统计失真）。判定后改为"停放该 key"，停放期内
			// PickZenKey 直接跳过，到期只放一个探针。
			if ZenDailyExhausted(resp.StatusCode, bodyBytes, raDur) {
				// 指纹闸自愈：当天几乎没用过的 key 吃到"日额度耗尽"形态的
				// 429，大概率是免费层身份指纹闸按请求内容命中（换 key 无用）。
				// 同 key 去客户端工具重试一次（至多一次）；仍耗尽才按真额度
				// 停放。pinKey（面板 Test）保持原始语义不参与自愈。
				if used := zenKeyTokensToday(key); !toolRetryDone && o.PinKey == "" && PinnedZenKey() == "" && used <= zenFingerprintSuspectTokens {
					toolRetryDone = true
					stripTools = true
					body["tools"] = ZenGateTools()
					// auto-only 模型（crouton 等）拒收 none——与"客户端无工具"
					// 分支同款降级（见 BuildZenBody），否则自愈重试必 400、400
					// 又会进弃用迁移分支把更难诊断的错误返回客户端（2026-11-27
					// 审计 S2）。
					bm, _ := body["model"].(string)
					if ZenToolChoiceAutoOnly(bm) {
						body["tool_choice"] = "auto"
					} else {
						body["tool_choice"] = "none" // 与"客户端无工具"既有语义一致
					}
					bodyJSON, err = kit.MarshalWireJSON(body)
					if err != nil {
						return nil, rateLimited, fmt.Errorf("marshal zen body: %w", err)
					}
					log.Printf("  zen daily-quota-shaped 429 on barely-used key#%d (%d tok today): suspect fingerprint gate, retrying same key without client tools (dropped: %s)",
						KeyIndex(key), used, kit.Truncate(zenClientToolNames(params), 260))
					continue
				}
				parked := ParkZenKey(key, bodyBytes)
				log.Printf("  zen daily quota exhausted (429) key#%d: parked %v (probe #%d), Retry-After=%q",
					KeyIndex(key), parked, ZenParkProbeCount(key), rawRetry)
				// 停放后立即尝试换到别的 key：多 key 池里这一条就把
				// "一个 key 用完"变成"池子继续可用"。
				if o.PinKey == "" && keySwitches < maxKeySwitches {
					if next := PickZenKey(); next != "" && next != key && !ZenKeyCooling(next) {
						log.Printf("  zen daily quota exhausted: switching to next zen key (switch %d/%d)",
							keySwitches+1, maxKeySwitches)
						key = next
						retryKey = next
						keySwitches++
						continue
					}
				}
				return nil, rateLimited, apiErr
			}
			applied := CooldownZenKey(key, raDur)
			log.Printf("  zen rate limited (%d) key#%d: Retry-After=%q -> cooldown %v",
				resp.StatusCode, KeyIndex(key), rawRetry, applied)
			// pinKey（面板 Test）：立即原样上报 429（冷却已生效），不换 key。
			if o.PinKey != "" {
				return nil, rateLimited, apiErr
			}
			if keySwitches < maxKeySwitches {
				if next := PickZenKey(); next != "" && next != key && !ZenKeyCooling(next) {
					log.Printf("  zen rate limited (%d), switching to next zen key (%d configured, switch %d/%d)",
						resp.StatusCode, len(cfg.Keys), keySwitches+1, maxKeySwitches)
					key = next
					retryKey = next
					keySwitches++
					continue
				}
			} else if len(cfg.Keys) > keySwitches+1 {
				// 还有没用过的 key，但本次请求的换 key 预算已用完。必须明确
				// 记一行：否则表现为"明明还有 key 却直接 429 返回"，排查时
				// 会误以为是 key 池配置问题。
				log.Printf("  zen rate limited (%d): key-switch budget exhausted (%d/%d) with %d key(s) configured, not cooling the rest",
					resp.StatusCode, keySwitches, maxKeySwitches, len(cfg.Keys))
			}
			// 睡眠重试只在"等一等就可能变好"时有价值。这个 key 刚被冷却
			// ZenRateLimitCooldown（20 分钟），而这里的等待上限只有 30s ——
			// 睡醒后重试必然还是撞同一个已冷却的 key。实测单 key 池下，
			// 一次请求要挂 101 秒（4 次 upstream × 30s 睡眠）才把 429 交还，
			// IDE 侧看起来像"网关卡死"，而真实结论在第一秒就已确定。
			// 故：还有别的 key 可轮转 → 上面的换 key 分支已 continue；
			// 没有 → 立即返回 429，把退避权交还给客户端。
			// 429 一律不睡眠重试，交由客户端退避。
			//
			// 睡眠重试在 429 上没有正收益：能推进的只有"换 key"（上面已做），
			// 而睡完打回的是同一个刚被 CooldownZenKey 冻结的 key。历史实测
			// 一次请求因此挂 101 秒（4 次往返 × 30s 睡眠），IDE 侧表现为网关
			// 卡死，而结论在第一秒就已确定。这里直接返回 429。
			log.Printf("  zen rate limited (%d): failing fast (key switching already attempted)",
				resp.StatusCode)
			// 限流不是"zen 挂了"：上游明确回了 HTTP 429，服务正常，只是这个
			// key/身份当前超了窗口。把它计入故障转移会让一次瞬时节流把整个 zen
			// 路由切走（cline 池为空时客户端直接吃 401），而限流本来已由 key
			// 冷却 + 换 key + 重试处理。故此处不推进 failover。
			return nil, rateLimited, apiErr
		}

		// 非 2xx 直接按重试/报错路径处理（故障转移已删除，无全局状态可污染；
		// pinned 探测结论只属于这次点击）。
		// 区域门（403 RegionError）必须排在通用会话 403 之前：它按出口 IP
		// 判定（换出口即 200），不是会话/账号问题——先短封当前出口、换绑定
		// 另一出口的 key 重试；无路可走才短标死模型（见 zen_region.go）。
		if resp.StatusCode == http.StatusForbidden && IsRegionErrorBody(bodyBytes) {
			if o.PinKey != "" || PinnedZenKey() != "" {
				return nil, rateLimited, apiErr
			}
			modelID, _ := body["model"].(string)
			if regionSwitches < maxRegionSwitches {
				if next, ok := handleZenRegionGate(modelID, key, proxyURL, pidx, false); ok {
					regionSwitches++
					key, retryKey = next, next
					continue
				}
			} else {
				ZenMarkModelRegionDead(modelID)
			}
			return nil, rateLimited, apiErr
		}
		// 会话失效（FreeTier 403 且非限流）：403 针对 key/会话，换到别的 key 只会
		// 把坏状态扩散到全池。同一 key 上同步换一次会话再重试一次（sessionRetried
		// 保证至多一次）；仍 403 则冷却该 key 并快速失败，不再跨 key 扇出。
		if resp.StatusCode == http.StatusForbidden {
			// 记录会话年龄：合法格式会话 403 是"会话寿命/额度窗口到期或
			// 门禁收紧"的证据；换新频率升高即是 tripwire。
			// pinKey（面板 Test）：探测结论只属于这次点击，不触碰会话状态。
			if o.PinKey != "" {
				log.Printf("  zen chat session rejected (403) [%s], key#%d (probe: no state change)", kit.Truncate(sess, 24), KeyIndex(key))
				return nil, rateLimited, apiErr
			}
			// 持续性故障闸门：窗口内刚因 403 被动换过会话、又收到干净 403 ——
			// 实测这类 403 跟着出口走（同 key 同会话只换出口即 200），换新救
			// 不回来。冷却该 key（退出轮转）而不是再铸一个会话白跑一次上游。
			if ZenSessionRefreshedRecently(key, time.Now()) {
				ZenSessionFailed(key)
				applied := CooldownZenKey(key, zenForbiddenCooldown)
				log.Printf("  zen chat session rejected (403) again within %v of a local refresh [%s] key#%d via=%s: key/exit suspect, cooled %v (no re-mint)",
					zenForbiddenEscalateWindow, ZenSessionDesc(key), KeyIndex(key), viaProxy, applied)
				return nil, rateLimited, apiErr
			}
			if !sessionRetried {
				sessionRetried = true
				log.Printf("  zen chat session rejected (403) [%s] key#%d: minting fresh session for this call, retry same key",
					kit.Truncate(sess, 24), KeyIndex(key))
				callIdent.refresh(key)
				continue
			}
			ZenSessionFailed(key)
			applied := CooldownZenKey(key, 5*time.Minute)
			log.Printf("  zen chat session rejected twice (403) key#%d: key cooled %v, failing fast (no cross-key fan-out)",
				KeyIndex(key), applied)
			return nil, rateLimited, apiErr
		}
		// 弃用迁移（410 + replacement / 400 unavailable）：非 pin 探测才迁移；
		// 迁移成功则重建 body 就地重试（至多一次）。
		if resp.StatusCode == http.StatusGone || resp.StatusCode == http.StatusBadRequest {
			if migrated := ZenHandleDeprecatedModel(resp.StatusCode, bodyBytes, body["model"].(string), params, o.PinKey != "", remapped); migrated {
				remapped = true
				body = BuildZenBody(params, stream)
				if m := toolrename.Build(toolrename.KindZen, zenRenameCandidateNames(params)); m != nil {
					toolrename.RewriteChatForm(body, m)
				}
				if stripTools {
					// 指纹自愈的 strip 必须跨 410 重建存活，否则重建会把
					// 客户端工具带回来（重建走的是完整 BuildZenBody）。
					// auto-only 模型（crouton-alpha-free）收 none 必 400，
					// 与 daily-429 strip 分支同口径降级（2026-12-06 审计 G2）。
					body["tools"] = ZenGateTools()
					if reqModel, _ := params["model"].(string); ZenToolChoiceAutoOnly(reqModel) {
						body["tool_choice"] = "auto"
					} else {
						body["tool_choice"] = "none"
					}
				}
				bodyJSON, err = kit.MarshalWireJSON(body)
				if err != nil {
					return nil, rateLimited, fmt.Errorf("marshal zen body: %w", err)
				}
				continue
			}
		}
		return nil, rateLimited, apiErr
	}
	// 循环上限兜底（MaxZenAttempts），同 CallZenResponsesAPI。
	return nil, rateLimited, fmt.Errorf("zen: retry budget exhausted")
}

// SleepCtx ctx 感知的睡眠；返回 false 表示等待期间被取消。
func SleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// KeyIndex key 在池中的序号（日志用）
func KeyIndex(key string) int {
	for i, k := range GetZenConfig().Keys {
		if k == key {
			return i + 1
		}
	}
	return 0
}

// ZenRetryDelay 指数退避的下一步延迟，封顶 30s。
//
// 必须封顶：Retries 来自面板配置（.zen-config.json 亦可手改），裸翻倍到约 63 次
// 就会让 int64 纳秒溢出为负数，而 time.NewTimer(负值) 立即触发 —— 重试退化成
// 无退避热循环，把并发槽位全部耗在空转上。封顶同时也限住了网络错误重试的等待
// 时长（该路径不做 Retry-After 修正，直接用 delay）。
func ZenRetryDelay(d time.Duration) time.Duration {
	d *= 2
	if d > 30*time.Second {
		return 30 * time.Second
	}
	return d
}
