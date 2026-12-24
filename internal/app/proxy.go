package app

import (
	"afree-proxy/internal/cline"
	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/gateway"
	"afree-proxy/internal/panel"
	"afree-proxy/internal/reqlog"

	"afree-proxy/internal/kit"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

// version 对外版本标识单一口径：health 与面板状态接口共用，禁止各处写死。
const version = "go-1.1"

var proxyListenAddress = "0.0.0.0:3457"

// proxyLogFile 由 initLogFile 持有，WorkBuddy 面板镜像日志时复用同一文件句柄，
// 避免二次打开造成 Windows 文件锁冲突或重复写入。
var proxyLogFile io.Writer

func StartProxy(host string, port int) error {
	if strings.TrimSpace(host) == "" {
		host = "0.0.0.0"
	}
	// 实际监听端口注入 kit：xhxwork 面板拼浏览器 OAuth 环回回调基址要用
	// （http://127.0.0.1:<port>/auth/callback，2026-12-02）。
	kit.SetProxyPort(port)
	ApplyEnvConfig()
	// 绑定写权限：ONLY_ROUTER=true 的实例只负责会话路由，维护性写操作
	// （延迟重排、出口故障改绑/排除）一律关闭，绑定以主实例同步快照为准
	// （2026-12-05 用户定，与 ONLY_ROUTER 既有语义一致）。
	exitpool.SetBindingsWritable(!kit.OnlyRouter())

	// 公网暴露 fail-closed 检查：非回环监听必须有 API_KEY 与 ADMIN_PASSWORD
	if err := CheckPublicExposure(host); err != nil {
		return err
	}

	initLogFile()

	p := loadPool()
	activeCount := 0
	for _, a := range p.Accounts {
		// 启动预热单线程（flusher/请求路径尚未启动），裸读痕迹表安全；
		// accountStatusLocked 的约定锁 poolMu 在此不适用（refreshAccountToken
		// 内部会拿锁，这里不能先持着）。
		if accountStatusLocked(a) == "active" {
			// 停用（poolEnabled=false）的账号相当于不在池里：不做启动预热，
			// 也不占 activeCount。重新启用后由请求路径的 ensureAccountToken
			// 惰性刷新，不会被“没预热过”卡住。
			if !accountPoolEnabled(a) {
				continue
			}
			// 预热 token：APIToken 账号 token 恒有效（ensureAccountToken 直接返回），
			// OAuth 账号仅在缺失/过期时刷新
			if a.APIToken == "" && (a.AccessToken == "" || time.Now().UnixMilli() >= a.ExpiresAt) {
				if err := refreshAccountToken(a); err != nil {
					log.Printf("  Pre-warm failed for %s: %v", cline.AccountLabel(a), err)
					continue
				}
			}
			activeCount++
		}
	}
	log.Printf("Loaded %d active accounts from pool", activeCount)

	freePort(port)

	startPoolFlusher()
	// 配置指纹清单：外部监测只盯 config-manifest.json 一个文件（glob 收集
	// 全部 *-config.json + wb 配置/凭据，新平台自动纳入）。
	startConfigManifestWatcher()
	// 健康统计在启动期加载（先于任何 mutateProxyConfigFile 写回）：拆出独立
	// proxy-state.json 后两文件互不干扰，这里只是保证统计在任何请求前就位。
	ensureProxyHealthLoaded()
	// 出口绑定必须在首次请求之前就位：否则第一批请求会用轮转出来的
	// 出口发出，恰好是上游记录 IP 的那一刻。
	loadEgressBindings()
	reconcileEgressBindings()
	// 差分故障转移的平台适配器（2026-11-24 用户定）：读各平台绑定表 + 改绑
	// 写回，注册必须先于任何上游请求（触发挂平台级冷却分支）。
	RegisterFailoverAdapters()
	// 排除条目 TTL 复核循环（2026-11-26 用户定，后改每半小时/1 次）：差分排除
	// 的条目按 failoverReviewInterval 探活，连续 1 次恢复可达自动解禁——上游解封
	// 后条目不再永久残留。
	exitpool.StartFailoverReviewLoop()
	// 延迟重排定时 worker（2026-11-26 用户定）：proxyReorderCron 命中时全平台
	// 跑一轮冻结-供给-修复重排（cron 热生效，空 = 不调度）。
	StartProxyReorderWorker()
	initOther()
	initFreepi()
	initMisakanoPanels()
	// 全平台模型目录刷新统一调度（2026-12-03 Phase 2）：必须放在三平台子系统
	// 启动之后——RefreshModels 依赖 Current() 取活子系统，早于 Start 会空转。
	// 启动即刷 + 5 分钟一轮，各平台的重试/退避在 catalog_refreshers.go 声明。
	startPlatformCatalogRefreshers()
	reqlog.LoadRequestLogsFromFile()
	go cleanupCompactStates()
	StartProxySubscriptionWorker() // 代理订阅自动更新（cron 驱动，配置热生效）

	// WorkBuddy 子系统：独立账号池 + 面板 + OpenAI 兼容 handler。装配失败只
	// 禁用该子系统，不影响既有 Cline/OpenCode 链路。
	if wb, err := startWorkBuddy(); err != nil {
		log.Printf("  WorkBuddy subsystem disabled: %v", err)
	} else {
		*workbuddySub = wb
		defer wb.Stop()
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/admin/", http.StatusFound)
	})

	mux.HandleFunc("/v1/health", corsHandler(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":         "ok",
			"version":        version,
			"activeAccounts": liveActiveAccountCount(),
		})
	}))
	mux.HandleFunc("/health", corsHandler(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":         "ok",
			"version":        version,
			"activeAccounts": liveActiveAccountCount(),
		})
	}))

	// Admin API (frontend + REST)
	registerAdminRoutes(mux)
	// misakano 面板族三平台（traework/xhxwork/loomy）源面板挂载（子系统在
	// 上方 initMisakanoPanels 已 Start；失败只打日志，平台闸按 nil 503）。
	MountMisakanoPanels(mux)
	if workbuddySub != nil {
		// WorkBuddy 面板挂在 /admin/workbuddy/：复用管理会话 Cookie（Path=/admin）
		// 统一鉴权；面板自身 api_key 置空，避免出现第二套密钥门。
		mux.Handle("/admin/workbuddy/", panel.AdminCORS(panel.AdminAuthMiddleware(hiddenPanelGate("workbuddy", (*workbuddySub).AdminHandler()))))
		mux.HandleFunc("/admin/api/workbuddy/proxy", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(handleWorkbuddyProxyList))))
		mux.HandleFunc("/admin/api/workbuddy/proxy/set", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(bindingWriteOnly(handleWorkbuddyProxySet)))))
		mux.HandleFunc("/admin/api/workbuddy/proxy/clear", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(bindingWriteOnly(handleWorkbuddyProxyClear)))))
		mux.HandleFunc("/admin/api/workbuddy/enabled", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(handleWorkbuddyPoolSetEnabled))))
		mux.HandleFunc("/admin/api/workbuddy/account-enabled", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(handleWorkbuddyAccountSetEnabled))))
		mux.HandleFunc("/admin/api/workbuddy/reorder", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(handleWorkbuddyPoolReorder))))
		mux.HandleFunc("/admin/api/workbuddy/nickname", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(handleWorkbuddyNickname))))
		// 凭据权重优化（2026-11-15）：按快过期积分日均需耗计算占比写入
		// pool.account_share（见 workbuddy_share.go）。当前占比不设查询端点：
		// overview 的 accounts[].share 已透出（Status.Share 配置自证透出），
		// 权重列直接用行数据。
		mux.HandleFunc("/admin/api/workbuddy/share-optimize", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(handleWorkbuddyShareOptimize))))
		mux.HandleFunc("/admin/api/workbuddy/account-share", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(handleWorkbuddyShareSet))))
		// 凭据权重优化定时任务（2026-11-15 立项，2026-11-17 配置迁 wkbd-config.json）：
		// 开关与 cron 住 afree 侧 wkbd 段。此前 handler 存在但路由从未注册——面板
		// GET 回显 404 被前端静默吞掉（显示为未配置）、POST 保存恒 404，配置从未
		// 成功落盘过（2026-11-19 用户实测「保存失败 HTTP 404」暴露）。
		mux.HandleFunc("/admin/api/workbuddy/wkbd/share-optimize", panel.AdminCORS(panel.AdminAuthMiddleware(adminHiddenGuard(handleWkbdShareOptimize))))
	}
	// modelsHandler：/v1/models 输出（servedModelEntries + 字段归一化）。
	mux.HandleFunc("/v1/models", gateway.APIKeyAuth(gateway.HandleModels))
	mux.HandleFunc("/models", gateway.APIKeyAuth(gateway.HandleModels))

	// 自动拉黑扫描：上游回「账号类型不支持该模型」时把该平台模型加入黑名单，
	// /v1/models 随即不再对外提供（面板「收费模型」区可见/可测试/可解禁）。
	// 鉴权在最外层：模型闸的 body 探测/目录聚合/上游同步不得为未鉴权请求服务
	//（2026-12-07 审计：原顺序让匿名请求可枚举目录状态并放大内存/上游负载）。
	mux.HandleFunc("/v1/chat/completions", gateway.APIKeyAuth(withModelBlacklistScan(gateway.HandleChat)))
	mux.HandleFunc("/chat/completions", gateway.APIKeyAuth(withModelBlacklistScan(gateway.HandleChat)))

	// Anthropic Messages API support
	mux.HandleFunc("/v1/messages", gateway.APIKeyAuth(withModelBlacklistScan(gateway.HandleAnthropic)))
	mux.HandleFunc("/messages", gateway.APIKeyAuth(withModelBlacklistScan(gateway.HandleAnthropic)))

	// OpenAI Responses API
	responsesScan := withModelBlacklistScan(gateway.HandleResponses)
	mux.HandleFunc("/v1/responses", gateway.APIKeyAuth(responsesScan))
	mux.HandleFunc("/responses", gateway.APIKeyAuth(responsesScan))

	addr := fmt.Sprintf("%s:%d", host, port)
	proxyListenAddress = addr
	server := &http.Server{
		Addr: addr,
		// 公网暴露必备：慢速头攻击（slowloris）防护与空闲连接回收。
		// 不设全局 ReadTimeout/WriteTimeout —— SSE 流式响应是长连接，
		// 超时由请求 ctx（客户端断开即取消）和请求体上限控制。
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
		Handler:           reqlog.RecoverMiddleware(reqlog.RequestLogMiddleware(mux, gateway.ClassifyReqRoute)),
	}

	fmt.Println("")
	fmt.Println(strings.Repeat("=", 58))
	fmt.Printf("  AFree Proxy %s - No CLI Required\n", version)
	fmt.Println(strings.Repeat("=", 58))
	fmt.Printf("  http://%s\n", addr)
	fmt.Printf("  http://%s/v1\n", addr)
	// API key 状态要真实反映配置：硬编码的 "any value" 曾让部署者误判
	// 环境变量没生效（fail-closed 已通过 ≠ 未配置）
	switch {
	case APIKeyEnv() != "":
		fmt.Println("  API Key: set via API_KEY env")
	case len(globalClientKeys()) > 0:
		fmt.Println("  API Key: panel-generated keys in use")
	default:
		fmt.Println("  API Key: any value (no key configured — local use only)")
	}
	fmt.Printf("  Accounts: %d total, %d active\n", len(loadPool().Accounts), activeCount)
	fmt.Println(strings.Repeat("=", 58))

	// 优雅停机：docker stop 发 SIGTERM，等待在途请求（含 SSE 流）最多
	// 10s 后退出，而不是直接掐断
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	errCh := make(chan error, 1)
	go func() { errCh <- server.ListenAndServe() }()
	select {
	case err := <-errCh:
		return err
	case <-stop:
		log.Printf("  shutdown signal received, draining connections...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		flushPoolNow()
		log.Printf("  shutdown complete")
		return nil
	}
}

// rotatingLogWriter 给日志文件加大小上限：超过 maxBytes 就把当前文件轮转为
// .1（覆盖上一个 .1），再重新打开主文件继续追加。log.SetOutput 只在启动时
// 设置一次，因此轮转必须发生在 Writer 内部，不能靠外部定期检查。
//
// 与 requests.jsonl 的"超限即清空"不同，日志文件用轮转保留上一份历史
// （.1），排查"崩溃前发生了什么"时不至于丢失全部上下文。
type rotatingLogWriter struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	f        *os.File
	size     int64
}

func newRotatingLogWriter(path string, maxBytes int64) (*rotatingLogWriter, error) {
	w := &rotatingLogWriter{path: path, maxBytes: maxBytes}
	if err := w.open(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *rotatingLogWriter) open() error {
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	var size int64
	if st, err := f.Stat(); err == nil {
		size = st.Size()
	}
	w.f, w.size = f, size
	return nil
}

func (w *rotatingLogWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return len(p), nil // 打开失败时静默丢弃文件副本（stderr 仍有日志）
	}
	n, err := w.f.Write(p)
	w.size += int64(n)
	if w.maxBytes > 0 && w.size >= w.maxBytes {
		w.rotateLocked()
	}
	return n, err
}

// rotateLocked 关闭当前文件、轮转为 .1、重开主文件。调用方须持锁。
func (w *rotatingLogWriter) rotateLocked() {
	_ = w.f.Close()
	rotated := w.path + ".1"
	_ = os.Remove(rotated)
	_ = os.Rename(w.path, rotated)
	if err := w.open(); err != nil {
		w.f = nil
	}
}

// logFileMaxBytes 日志文件轮转阈值：LOG_FILE_MAX_MB 同样适用于 afree-proxy.log
// （默认 10MB）。轮转保留一份 .1 历史。
func logFileMaxBytes() int64 {
	return LogFileMaxBytes()
}

// initLogFile 将日志同时输出到控制台与 afree-proxy.log（追加模式），
// 控制台窗口滚动内容有限，文件可完整保留所有日志。
// 文件侧带大小上限（见 rotatingLogWriter）：长跑实例不会撑爆磁盘。
func initLogFile() {
	path := kit.ResolveDataPath("afree-proxy.log")
	rw, err := newRotatingLogWriter(path, logFileMaxBytes())
	if err != nil {
		log.Printf("  open log file failed: %v", err)
		return
	}
	proxyLogFile = rw
	log.SetOutput(io.MultiWriter(os.Stderr, rw))
	log.Printf("========== proxy started, log file: %s ==========", path)
}

// 健康检查永远显示旧值）。
func liveActiveAccountCount() int {
	_, active := poolStatusSnapshot()
	return active
}

// 429/5xx 以 *clineAPIError 返回，交由 callClineAPI 决定是否换账号。

// usageFromChatPayload 从已读入内存的上游响应体提取 usage（chat SSE 流或普通
// JSON 双形态，与 collectStreamResponse 同判据但不做内容聚合——调用方只要
// usage，如 Test 探测的记账口）。无 usage 返回 nil。
// reqIDSeq 配合纳秒时间戳生成短请求 id，贯穿一次请求的全部日志（归因用）。
// freePort 开发便利：Windows 上强杀占用端口的进程。仅当显式设置
// KILL_PORT_ON_START=true 时启用 —— 默认关闭（生产环境无差别强杀未知进程
// 是危险的，可能干掉合法持有端口的服务）。
func freePort(port int) {
	if v, ok := kit.EnvBool("KILL_PORT_ON_START"); !ok || !v {
		return
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return // port is free
	}
	conn.Close()

	// Try to kill the process using the port
	cmd := kit.ExecCommand("powershell", "-Command",
		fmt.Sprintf(`$p=Get-NetTCPConnection -LocalPort %d -ErrorAction SilentlyContinue; if($p){$p.OwningProcess | Sort-Object -Unique | ForEach-Object {Stop-Process -Id $_ -Force -ErrorAction SilentlyContinue}}`, port))
	_ = cmd.Run()
	// 杀进程后确认端口确实释放，避免旧进程尚未退出时立刻竞争监听。
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			return
		}
		conn.Close()
		time.Sleep(100 * time.Millisecond)
	}
}

// cline429CooldownDuration 429 冷却时长分流：优先上游明确时长（Try again in /
// Retry-After），都解析不出时按是否带配额耗尽信号取 18h / 20min。请求路径与
// 面板 Test 共用——绝不能落到 markAccountCooldown 的 18h 兜底，那只有明确的
// 配额信号才配得上，误判会把健康账号雪藏一整天。
