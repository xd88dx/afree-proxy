package app

// 代理订阅自动更新：ProxySubURL 非空且 ProxySubCron 命中时，定时拉取订阅
// 文本并整池替换 Proxies。文本处理与面板"代理列表"保存路径完全一致
// （parseProxyLine 规范化 + validateProxyList 校验）。
//
// 设计要点：
//   - cron 为 5 字段分钟级（分 时 日 月 周），自实现解析/匹配，不引第三方库；
//     支持 * 、数字、列表 a,b、范围 a-b、步进 */n 与 a-b/n。
//   - worker 每 30s tick，对最近越过的每个整分钟做匹配并用 lastFired 去重
//     —— cron 变更热生效（每次 tick 重读配置），无需重启。
//   - 拉取走直连（订阅多为局域网内 socks.txt；容器内无出网代理环境变量），
//     拉取失败或全部行无效时保留原池不动。
//   - 替换经 setProxyPool 完成（代理池已独立于 zen 配置），复用同一套清理链
//     （proxiesChanged 触发冷却清空、健康统计重置、失效客户端驱逐）。

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/kit"
)

const proxySubFetchTimeout = 30 * time.Second

// cronField 解析单个 cron 字段为允许值集合。rangeLo/rangeHi 为该字段的
// 合法取值区间（分钟 0-59、小时 0-23、日 1-31、月 1-12、周 0-7，7 视作 0）。
func cronField(field string, lo, hi int) (map[int]bool, error) {
	allowed := map[int]bool{}
	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("字段 %q 含空片段", field)
		}
		step := 1
		if i := strings.Index(part, "/"); i >= 0 {
			n, err := strconv.Atoi(part[i+1:])
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("字段 %q 步进无效", field)
			}
			step = n
			part = part[:i]
		}
		start, end := lo, hi
		switch {
		case part == "*":
			// 全域：start/end 已是 lo/hi，由下方循环自然覆盖
		default:
			if i := strings.Index(part, "-"); i >= 0 {
				a, err1 := strconv.Atoi(part[:i])
				b, err2 := strconv.Atoi(part[i+1:])
				if err1 != nil || err2 != nil {
					return nil, fmt.Errorf("字段 %q 范围无效", field)
				}
				start, end = a, b
			} else {
				v, err := strconv.Atoi(part)
				if err != nil {
					return nil, fmt.Errorf("字段 %q 数值无效", field)
				}
				start, end = v, v
			}
		}
		if start < lo || end > hi || start > end {
			return nil, fmt.Errorf("字段 %q 超出取值范围 %d-%d", field, lo, hi)
		}
		for v := start; v <= end; v += step {
			allowed[v] = true
		}
	}
	return allowed, nil
}

// validateCronExpr 校验 5 字段分钟级 cron 表达式。
func validateCronExpr(expr string) error {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return fmt.Errorf("需要 5 个字段（分 时 日 月 周），实际 %d 个", len(fields))
	}
	ranges := [][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 7}}
	for i, f := range fields {
		allowed, err := cronField(f, ranges[i][0], ranges[i][1])
		if err != nil {
			return err
		}
		if len(allowed) == 0 {
			return fmt.Errorf("字段 %q 未匹配任何值", f)
		}
	}
	return nil
}

// cronMatches 报告时刻 t 是否命中表达式。调用方保证表达式已通过 validateCronExpr。
//
// 日（字段 3）与周（字段 5）按标准 cron 语义：两者都受限（非 *）时
// 任一命中即命中（OR），只有一个受限时以受限者为准。此前是五字段全
// AND，用户按标准 cron 写的 "0 4 1 * 1"（每月 1 号和每周一）只会在
// “1 号恰好是周一”时触发，与所有 cron 文档的预期相反。
func cronMatches(expr string, t time.Time) bool {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return false
	}
	ranges := [][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 7}}
	vals := []int{t.Minute(), t.Hour(), t.Day(), int(t.Month()), int(t.Weekday())}
	hit := make([]bool, 5)
	for i, f := range fields {
		allowed, err := cronField(f, ranges[i][0], ranges[i][1])
		if err != nil {
			return false
		}
		v := vals[i]
		if i == 4 && v == 0 && !allowed[0] && allowed[7] {
			v = 7 // 周日：0 与 7 等价（字段写 7 时也命中）
		}
		hit[i] = allowed[v]
	}
	if !hit[0] || !hit[1] || !hit[3] {
		return false
	}
	domRestricted := fields[2] != "*"
	dowRestricted := fields[4] != "*"
	if domRestricted && dowRestricted {
		return hit[2] || hit[4]
	}
	return hit[2] && hit[4]
}

// refreshProxySubscription 拉取订阅并整池替换 Proxies，返回替换条数。
// 拉取失败、逐行全部无效或校验不通过时返回错误且不动现池。
func refreshProxySubscription() (int, error) {
	cfg := getProxyPool()
	url := strings.TrimSpace(cfg.SubURL)
	if url == "" {
		return 0, fmt.Errorf("未配置订阅链接")
	}
	client := &http.Client{Timeout: proxySubFetchTimeout}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return 0, err
	}
	// 与面板"代理列表"保存路径一致：逐行 parseProxyLine 规范化 + validateProxyList。
	// 单行不可解析（注释行、不支持的 scheme、缺端口）只跳过并计数——订阅里混进
	// 一行脏数据不该让整池永不更新（2026-11-09 审计修复，与文件头口径对齐）。
	// 2026-11-26 用户定备注名主键：无备注名的行、备注名重复的行都是非法格式，
	// 同样只跳过并计数。
	canonical := make([]string, 0, 16)
	skipped := 0
	seenAlias := map[string]bool{}
	for _, line := range strings.Split(string(body), "\n") {
		parsed, _, err := parseProxyLine(line)
		if err != nil {
			skipped++
			continue
		}
		if parsed == "" {
			continue
		}
		alias := proxyAliasOf(parsed)
		if alias == "" {
			skipped++ // 无备注名 = 非法格式，不导入
			continue
		}
		if seenAlias[alias] {
			skipped++ // 备注名重复 = 非法格式，保留首个
			continue
		}
		seenAlias[alias] = true
		canonical = append(canonical, parsed)
	}
	if len(canonical) == 0 {
		return 0, fmt.Errorf("订阅内容为空或无有效代理行")
	}
	if skipped > 0 {
		log.Printf("proxy subscription: skipped %d invalid line(s) (unparsable/no-alias/dup-alias)", skipped)
	}
	// 按备注名合并，池序对齐订阅源当前顺序（2026-11-30 用户定，替代
	// 2026-11-26 的"旧池序保留 + 新别名追加尾部"）：merged 直接取订阅序
	// canonical——已存在别名 → 用订阅当前 URL（端口跟订阅走，规则/统计按
	// 备注名保留，绑定行经 RebindAllEverywhere 跟随改写）；新别名 → 落在
	// 订阅位置；订阅中消失的别名 = 代理被删除 → 自然剔除（其规则随池清理
	// 链剪除）。内容与顺序完全一致时仍走下方 skip 不落盘。
	old := getProxyPool()
	oldByAlias := make(map[string]string, len(old.Proxies))
	for _, p := range old.Proxies {
		a := proxyAliasOf(p)
		if _, dup := oldByAlias[a]; dup {
			continue // 存量重复防御：同别名只记首个（2026-11-26 用户定不允许重复）
		}
		oldByAlias[a] = p
	}
	merged := canonical
	changed := map[string]string{} // 旧URL -> 新URL（同备注名换端口）
	for _, p := range canonical {
		if op, inOld := oldByAlias[proxyAliasOf(p)]; inOld && op != p {
			changed[op] = p
		}
	}
	if err := validateProxyList(merged); err != nil {
		return 0, err
	}
	// 合并结果与现池一致 → 跳过替换（不落盘、不触发 proxiesChanged 清理链）
	if len(merged) == len(old.Proxies) {
		same := true
		for i := range merged {
			if merged[i] != old.Proxies[i] {
				same = false
				break
			}
		}
		if same && len(changed) == 0 {
			return 0, nil
		}
	}
	next := *old
	next.Proxies = merged
	setProxyPool(&next)
	// 绑定行跟随订阅端口更新（不做域过滤——国内凭据的绑定也要跟到新 URL）。
	for fromURL, toURL := range changed {
		exitpool.RebindAllEverywhere(fromURL, toURL)
	}
	return len(merged), nil
}

var (
	proxySubMu        sync.Mutex
	proxySubLastFired = map[string]int{} // "url\x00cron" -> 已触发的分钟时间戳（Unix 分钟）
)

// proxySubManualBusy 手动/定时共用的互斥标志（2026-12-06 审计 S13：此前
// cron 分支不查 busy，手动与定时并发各自 fetch→setProxyPool→RebindAllEverywhere，
// changed 表可能基于已被对方替换的旧池计算——现统一为同一互斥体，busy 方
// 直接跳过本轮）。
var (
	proxySubManualMu   sync.Mutex
	proxySubManualBusy bool
)

// acquireProxySubSlot 尝试占用订阅刷新执行槽；busy 时返回 false。
func acquireProxySubSlot() bool {
	proxySubManualMu.Lock()
	defer proxySubManualMu.Unlock()
	if proxySubManualBusy {
		return false
	}
	proxySubManualBusy = true
	return true
}

func releaseProxySubSlot() {
	proxySubManualMu.Lock()
	proxySubManualBusy = false
	proxySubManualMu.Unlock()
}

// triggerProxySubscription 面板"立即更新"按钮：不等 cron 立即执行一次订阅
// 刷新。返回 (n, skipped, err)：n>0 = 整池替换为 n 条；skipped = 订阅内容与
// 现池一致（现池未动）；err = 失败（拉取失败/未配置订阅链接，现池未动）。
func triggerProxySubscription() (int, bool, error) {
	if !acquireProxySubSlot() {
		return 0, false, fmt.Errorf("上一次订阅更新仍在进行中")
	}
	defer releaseProxySubSlot()
	n, err := refreshProxySubscription()
	if err != nil {
		log.Printf("WARN: [proxy-sub] 手动更新失败: %v（保留原池兜底）", err)
		return 0, false, err
	}
	if n == 0 {
		log.Printf("INFO: [proxy-sub] 手动更新：订阅内容与现池一致，跳过替换")
		return 0, true, nil
	}
	log.Printf("INFO: [proxy-sub] 手动更新完成：池内代理 %d 条", n)
	return n, false, nil
}

// handleProxySubUpdate POST /admin/api/proxypool/subscription/update
// 立即执行一次订阅更新任务（与 cron 定时同一条刷新链路）。
func handleProxySubUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	n, skipped, err := triggerProxySubscription()
	if err != nil {
		writeAPI(w, http.StatusOK, apiResponse{Error: err.Error()})
		return
	}
	// 英文源文（面板渲染处经 T() 词条中文化；含数字的整句由前端按
	// "Proxy pool updated: <n> entries" 形状拆分翻译）。
	msg := fmt.Sprintf("Proxy pool updated: %d entries", n)
	if skipped {
		msg = "subscription identical to current pool, skipped"
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Message: msg, Data: map[string]any{"updated": n, "skipped": skipped}})
}

// StartProxySubscriptionWorker 启动订阅自动更新 worker（进程级单实例）。
func StartProxySubscriptionWorker() {
	// ONLY_ROUTER=true：代理池订阅也是维护性写操作（整池替换会改 proxy-config.json，
	// 与主实例漂移）。只读副本跳过——池内容以主实例同步快照为准。
	if kit.OnlyRouter() {
		log.Printf("INFO: [proxy-sub] ONLY_ROUTER=true: subscription worker disabled (read-only binding replica)")
		return
	}
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for now := range ticker.C {
			cfg := getProxyPool()
			url := strings.TrimSpace(cfg.SubURL)
			expr := strings.TrimSpace(cfg.SubCron)
			if url == "" || expr == "" {
				continue
			}
			if validateCronExpr(expr) != nil {
				continue // 面板已校验；手改配置文件的坏表达式静默跳过
			}
			key := url + "\x00" + expr
			nowMin := int(now.Unix() / 60)
			proxySubMu.Lock()
			last, seen := proxySubLastFired[key]
			if !seen {
				proxySubLastFired[key] = nowMin
			}
			proxySubMu.Unlock()
			if !seen {
				continue // 新表达式首见：从当前分钟起算，不回溯补跑
			}
			// 追赶窗口封顶（2026-11-27 审计 S9，见 cronCatchupMaxMinutes）。
			if nowMin-last > cronCatchupMaxMinutes {
				last = nowMin - cronCatchupMaxMinutes
			}
			// 检查 (last, nowMin] 区间内是否有命中的整分钟（30s tick 防漏防重）
			fired := false
			for m := last + 1; m <= nowMin; m++ {
				if cronMatches(expr, time.Unix(int64(m)*60, 0).Local()) {
					fired = true
					break
				}
			}
			if !fired || last == nowMin {
				continue
			}
			proxySubMu.Lock()
			proxySubLastFired[key] = nowMin
			proxySubMu.Unlock()
			if !acquireProxySubSlot() {
				log.Printf("INFO: [proxy-sub] 手动更新进行中，本轮定时刷新跳过 url=%s", maskProxyURL(url))
				continue
			}
			n, err := func() (int, error) {
				defer releaseProxySubSlot()
				return refreshProxySubscription()
			}()
			if err != nil {
				log.Printf("WARN: [proxy-sub] 订阅更新失败 url=%s: %v（保留原池兜底）", maskProxyURL(url), err)
				continue
			}
			if n == 0 {
				log.Printf("INFO: [proxy-sub] 订阅内容与现池一致，跳过替换 url=%s", maskProxyURL(url))
				continue
			}
			log.Printf("INFO: [proxy-sub] 订阅更新完成 url=%s 池内代理 %d 条", maskProxyURL(url), n)
		}
	}()
}

// StartProxyReorderWorker 延迟重排定时 worker（2026-11-26 用户定）：cron 命中
// 时对全部平台规则 kind 跑一轮冻结-供给-修复重排。结构与订阅 worker 同款
// （30s tick + 分钟区间命中防漏防重）。
// cronCatchupMaxMinutes 分钟级 cron 追赶窗口上限（2026-11-27 审计 S9）：
// lastFired 初值 0 时，永不命中的 cron（如 0 0 31 2 *）会让首轮从 Unix 纪元
// 扫到当前（约 2900 万次 cronMatches）。封顶 1 天：停机不足一天仍补跑一次，
// 更长停机不补——订阅同步/定时重排对补跑时效不敏感，病态表达式首轮开销有界。
const cronCatchupMaxMinutes = 1440

var proxyReorderLastFired = map[string]int{}
var proxyReorderMu sync.Mutex

func StartProxyReorderWorker() {
	// ONLY_ROUTER=true：本实例只负责会话路由，不跑维护性的延迟重排——
	// 否则每次重启的补跑都会把绑定改成本机延迟最优值，与主实例产生漂移
	// （2026-12-05 用户定：绑定写权限并入 ONLY_ROUTER 语义）。
	if kit.OnlyRouter() {
		log.Printf("INFO: [proxy-reorder] ONLY_ROUTER=true: reorder worker disabled (read-only binding replica)")
		return
	}
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for now := range ticker.C {
			expr := strings.TrimSpace(getProxyPool().ReorderCron)
			if expr == "" || validateCronExpr(expr) != nil {
				continue // 未配置 / 手改配置文件的坏表达式静默跳过
			}
			nowMin := int(now.Unix() / 60)
			proxyReorderMu.Lock()
			last, seen := proxyReorderLastFired[expr]
			if !seen {
				proxyReorderLastFired[expr] = nowMin
			}
			proxyReorderMu.Unlock()
			if !seen {
				continue // 新表达式首见：从当前分钟起算，不回溯补跑
			}
			// 追赶窗口封顶（2026-11-27 审计 S9，见 cronCatchupMaxMinutes）。
			if nowMin-last > cronCatchupMaxMinutes {
				last = nowMin - cronCatchupMaxMinutes
			}
			fired := false
			for m := last + 1; m <= nowMin; m++ {
				if cronMatches(expr, time.Unix(int64(m)*60, 0).Local()) {
					fired = true
					break
				}
			}
			if !fired || last == nowMin {
				continue
			}
			proxyReorderMu.Lock()
			proxyReorderLastFired[expr] = nowMin
			proxyReorderMu.Unlock()
			n := exitpool.RunReorderAll()
			log.Printf("INFO: [proxy-reorder] 定时重排完成 cron=%s 改动绑定 %d 处", expr, n)
		}
	}()
}
