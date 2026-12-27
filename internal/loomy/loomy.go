// Package loomy loomy 平台域层（2026-11-30 立项：misakano7545/loomy2api-panel，
// 讯飞 Loomy 多账号网关，wb 同族面板形态但配置/账号协议自研）。
//
// 装配：vendored server+panel 进程内启动（不占额外端口），config 落
// DATA_DIR/loomy/config.json，运行态同目录（auths/ 凭据、state.json 池状态、
// usage.jsonl 台账）。afree 特色接线经门面钩子注入：出口接管（upstream.HTTP
// 整体替换）、反代开关选号过滤、新增身份默认禁用、api_keys 恒空（鉴权归
// afree 网关）。
// 网关分发：对外 loomy: 前缀剥掉后进引擎 /v1/chat/completions（引擎模型名
// 原样透传上游，imodel/ provider 前缀是上游目录自身形态）。
package loomy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/inprocpipe"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/xconfig"

	lmbridge "github.com/misakano7545/loomy2api-panel"
)

// Version vendored 引擎版本（面板 Version 字段展示用）。
const Version = "loomy2api-panel"

// Prefix 对外网关前缀（2026-11-30 用户定）。
const Prefix = "loomy"

// DataDir 子系统目录：DATA_DIR/loomy/。
func DataDir() string { return kit.ResolveDataPath("loomy") }

// ConfigPath 配置落 data/loomy/config.json。
func ConfigPath() string { return filepath.Join(DataDir(), "config.json") }

// authsDir 账号凭据目录（auths/<name>.json）。
func authsDir() string { return filepath.Join(DataDir(), "auths") }

// SetAccountEnabled 账号总开关（vendor 池 Enabled）：关闭后不参与选号，签到等
// 维护任务按 vendor 既有语义跳过；改动即落盘（与源面板 toggle 同口径）。
func SetAccountEnabled(name string, enabled bool) bool {
	s := Current()
	if s == nil {
		return false
	}
	a := s.Pool.Get(name)
	if a == nil {
		return false
	}
	a.Enabled = enabled
	_ = lmbridge.PoolSaveAccount(authsDir(), a)
	return true
}

// SetAccountRemark 账号备注（落 auths/<name>.json 的 remark 键）：纯展示，不
// 参与选号/计费/鉴权。空串 = 清除。
func SetAccountRemark(name, remark string) bool {
	s := Current()
	if s == nil {
		return false
	}
	a := s.Pool.Get(name)
	if a == nil {
		return false
	}
	a.Remark = remark
	_ = lmbridge.PoolSaveAccount(authsDir(), a)
	return true
}

// UpClient vendored upstream.Client 类型别名（app 层 egress rebind 回调签名用）。
type UpClient = lmbridge.UpClient

// Subsystem 进程内子系统（装配根唯一实例）。
type Subsystem struct {
	Mu     sync.Mutex
	Cfg    *lmbridge.LMConfig
	Pool   *lmbridge.Pool
	Up     *lmbridge.UpClient
	Acc    *lmbridge.AccClient // 账号服务客户端(余额/配额维护流量);afree 侧挂动态出口(2026-12-02 L4)
	Srv    *lmbridge.Handler
	Pnl    *lmbridge.Panel
	Ledger *lmbridge.UsageLedger
	// QuotaStop 停掉额度定时刷新协程（Stop 调用；配置导入会重启子系统）。
	QuotaStop func()
}

var (
	subMu sync.Mutex
	sub   *Subsystem
)

// Current 返回当前子系统（未装配返回 nil）。
func Current() *Subsystem {
	subMu.Lock()
	defer subMu.Unlock()
	return sub
}

// StripModel 对外 ID（loomy:x）→ 引擎裸名（x）。非本平台前缀返回原值与 false。
func StripModel(id string) (string, bool) {
	return strings.CutPrefix(id, Prefix+":")
}

// PrefixedModel 引擎裸名 → 对外 ID。
func PrefixedModel(id string) string { return Prefix + ":" + id }

// IsPlatformModel 报告 id 是否本平台对外 ID。
func IsPlatformModel(id string) bool { return strings.HasPrefix(id, Prefix+":") }

// ============ 路由参与表（loomy-config.json 的 routing 段）============

type lmConfigData struct {
	UseProxies *bool           `json:"useProxies,omitempty"`
	Routing    map[string]bool `json:"routing,omitempty"`
	// Bindings per-账号出口绑定(2026-12-02 L2,wb wkbd-config.json bindings 同款)。
	// 键 = 账号名;读写经 egress_binding.go 的绑定层(exitpool.BindingStore)。
	Bindings map[string]LoomyProxyBinding `json:"bindings,omitempty"`
	// DisplayOrder 账号显示顺序（账号名列表，2026-12-12 补齐拖拽排序，与 trae 同构）：
	// 仅影响面板列表展示顺序，不参与选号路由。空 = 跟随引擎 order 原序。
	DisplayOrder []string `json:"displayOrder,omitempty"`
}

// lmStore 平台意志文件机（2026-12-06 抽象重构 B3 收敛，traework/
// xhxwork/loomy 同源）：latch/旧子目录落点迁移/落盘格式单点化。routing/
// useProxies/bindings 的类型化存取是本包包装；map 引用不逃逸出 Use 回调
// （并发 Mutate 原位改写 bindings/routing 表，逃逸引用有数据竞态）。
var lmStore = xconfig.New[lmConfigData](
	func() string { return kit.ResolveDataPath("loomy-config.json") },
	func() string { return filepath.Join(DataDir(), "loomy-config.json") },
	nil)

// XConfigPath 平台意志文件路径（afree 备份/数据清理共用，单一事实源）。
func XConfigPath() string { return lmStore.Path() }

// ResetRoutingForDataDelete 清空 routing/bindings（清空数据端点专用）：保留
// useProxies 等平台行为设置，并同步落盘（避免下一次 SetRouting* 把内存零值
// 写成 useProxies=nil）。
// DisableAllRoutingForImport 导入护栏专用（2026-12-12 审计 P1-8）：把 ids
// 逐个显式落 false 并同步落盘——清表语义下缺项=参与路由（RoutingEnabled
// 缺项兼容），护栏必须写显式假值而非删记录。引擎停机时经意志文件直写，
// 不依赖活池枚举；ids 由导入侧按 auth 文件名派生（见 misakano_backup）。
func DisableAllRoutingForImport(ids []string) {
	lmStore.Mutate(func(c *lmConfigData) {
		if c.Routing == nil {
			c.Routing = map[string]bool{}
		}
		for _, id := range ids {
			if id != "" {
				c.Routing[id] = false
			}
		}
		c.Bindings = nil
	})
}

func ResetRoutingForDataDelete() {
	lmStore.Mutate(func(c *lmConfigData) {
		c.Routing = map[string]bool{}
		c.Bindings = nil
		c.DisplayOrder = nil
	})
}

// DisplayOrder 账号显示顺序副本（2026-12-12 拖拽排序）；nil/空 = 未记录 =
// 跟随引擎 order 原序。
func DisplayOrder() []string {
	var out []string
	lmStore.Use(func(c *lmConfigData) {
		if len(c.DisplayOrder) > 0 {
			out = append([]string(nil), c.DisplayOrder...)
		}
	})
	return out
}

// SetDisplayOrder 整体替换账号显示顺序并落盘（面板拖拽重排唯一写入口）。
// 仅影响面板列表展示顺序，不参与选号路由。空列表 = 清除自定义顺序。
func SetDisplayOrder(ids []string) {
	lmStore.Mutate(func(c *lmConfigData) {
		if len(ids) == 0 {
			c.DisplayOrder = nil
		} else {
			c.DisplayOrder = append([]string(nil), ids...)
		}
	})
}

// ReloadXConfig 丢弃内存缓存，下次读取从落盘的意志文件重建。备份导入直接写
// xconfig 后必须调用：latch 不重置会让内存保留导入前的 routing（表现为
// routable=0、目录被隐藏）。
func ReloadXConfig() { lmStore.Reload() }

// RoutingEnabled 报告账号名是否参与路由（查表缺失 = 启用兼容）。
func RoutingEnabled(id string) bool {
	var out bool
	lmStore.Use(func(c *lmConfigData) {
		if v, ok := c.Routing[id]; ok {
			out = v
		} else {
			out = true
		}
	})
	return out
}

// SetRoutingEnabled 改写单个账号的反代开关并落盘。
func SetRoutingEnabled(id string, enabled bool) {
	lmStore.Mutate(func(c *lmConfigData) {
		if c.Routing == nil {
			c.Routing = map[string]bool{}
		}
		c.Routing[id] = enabled
	})
}

// SetRoutingAll 批量设置并落盘，返回受影响账号数。
// 锁序铁律：先取池快照、再进意志机——vendor 池 Add/SyncToDir/选号路径持池锁
// 回调 AccountAddedHook/RoutingAllowed（抢机锁），反向持机锁再走池遍历（抢池
// 锁）构成 ABBA 环（2026-12-02 审计修复）。
func SetRoutingAll(enabled bool) int {
	s := Current()
	if s == nil {
		return 0
	}
	ids := make([]string, 0)
	for _, a := range s.Pool.All() {
		ids = append(ids, a.Name)
	}
	n := 0
	lmStore.Mutate(func(c *lmConfigData) {
		for _, id := range ids {
			if c.Routing[id] != enabled {
				n++
			}
			c.Routing[id] = enabled
		}
	})
	return n
}

// UseProxies 走池开关（nil = 缺省走池）。
func UseProxies() *bool {
	var out *bool
	lmStore.Use(func(c *lmConfigData) {
		if c.UseProxies != nil {
			copied := *c.UseProxies
			out = &copied
		}
	})
	return out
}

// SetUseProxies 改走池开关并落盘。
func SetUseProxies(v *bool) {
	lmStore.Mutate(func(c *lmConfigData) { c.UseProxies = v })
}

// accountAdded 新增身份钩子：显式落 false（新增身份默认禁用铁律）。
// 仅当 routing 表无既有记录时落 false；重启重放（池从 auths 目录重新 Add）
// 时保留用户既有设置（2026-12-01 修）。
func accountAdded(id string) {
	exists := false
	lmStore.Use(func(c *lmConfigData) {
		if c.Routing == nil {
			c.Routing = map[string]bool{}
		}
		_, exists = c.Routing[id]
	})
	if !exists {
		lmStore.Mutate(func(c *lmConfigData) {
			if c.Routing == nil {
				c.Routing = map[string]bool{}
			}
			c.Routing[id] = false
		})
		log.Printf("[loomy] account added (routing disabled by default): %s", id)
	}
}

// RoutableCount 参与路由的账号数（registry Routable / 请求闸共用）。
// RoutableCount 参与路由的账号数（registry Routable / 请求闸共用）。
func RoutableCount() int {
	s := Current()
	if s == nil || s.Pool == nil {
		return 0
	}
	n := 0
	for _, a := range s.Pool.All() {
		if !a.Enabled {
			continue
		}
		if RoutingEnabled(a.Name) {
			n++
		}
	}
	return n
}

// ============ 出口接管 ============

// ============ 装配 ============

// Start 装配子系统。失败返回 error（装配根打日志，平台闸按 nil 子系统 503）。
func Start() (*Subsystem, error) {
	subMu.Lock()
	defer subMu.Unlock()
	if sub != nil {
		return sub, nil
	}
	dir := DataDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("loomy: mkdir data dir: %w", err)
	}
	authDir := filepath.Join(dir, "auths")
	if err := os.MkdirAll(authDir, 0o700); err != nil {
		return nil, fmt.Errorf("loomy: mkdir auth dir: %w", err)
	}
	stateFile := filepath.Join(dir, "state.json")
	cfgPath := ConfigPath()

	cfg := lmbridge.ConfigDefaults()
	if _, err := os.Stat(cfgPath); err == nil {
		loaded, err := lmbridge.ConfigLoad(cfgPath)
		if err != nil {
			return nil, fmt.Errorf("loomy: load config: %w", err)
		}
		cfg = loaded
	} else {
		// 原子写落初始配置（2026-12-14 审计）：进程在直写中途退出会留半截
		// JSON，重启装载即失败；失败只打日志（内存 cfg 照常走装配，重启重试）。
		if werr := kit.AtomicWriteFileErr(cfgPath, []byte(defaultConfigJSON(cfg))); werr != nil {
			log.Printf("loomy: write default config failed: %v", werr)
		}
	}
	// afree 鉴权分层：引擎 api_keys 恒空（真门禁在 afree 网关）；监听/目录/
	// 状态文件由装配决定。
	cfg.APIKeys = nil
	cfg.AuthDir = authDir
	cfg.StateFile = stateFile
	cfg.Listen = ""
	cfg.LogDir = filepath.Join(dir, "logs")

	// 钩子注入（须在 SyncToDir 之前：新增身份默认禁用）。
	lmbridge.SetAccountAddedHook(accountAdded)
	lmbridge.SetPoolRoutingAllowed(RoutingEnabled)
	lmbridge.SetPanelOnlyRouter(func() bool { return kit.OnlyRouter() || exclusive.IsHidden("loomy") })
	lmbridge.SetPoolUnableForce(kit.UnableForce)

	p := lmbridge.PoolNew(stateFile)

	if accounts, err := lmbridge.PoolLoadAccs(authDir); err == nil && len(accounts) > 0 {
		p.SyncToDir(accounts)
	} else if err != nil {
		log.Printf("loomy: load auth dir: %v", err)
	}
	p.SetOptions(lmbridge.PoolOptions(cfg))

	upTimeout := time.Duration(cfg.TimeoutSecond) * time.Second
	up := lmbridge.UpstreamNew(cfg.Upstream, cfg.LoomyVersion, cfg.Proxy, upTimeout)

	akID, akSecret := cfg.AccessKey()
	accClient := lmbridge.AccountNew(cfg.AccountBase, cfg.AccountAppID, akID, akSecret, cfg.Proxy)
	// 账号服务出站同样受 DISABLE_DIRECT / 平台级走池约束（2026-12-05 全平台统一）。
	accClient.HTTP = &http.Client{Timeout: 30 * time.Second, Transport: loomyAccountRT{}}

	ledger := lmbridge.UsageNew(filepath.Join(dir, "usage.jsonl"), cfg.UsageMaxEntries)
	ledger.Prune(30)

	h := lmbridge.ServerNew(cfg, p, up, ledger)

	pn := lmbridge.PanelNew(cfg, p, accClient, up, ledger, h.Models, Version)

	s := &Subsystem{Cfg: cfg, Pool: p, Up: up, Acc: accClient, Srv: h, Pnl: pn, Ledger: ledger}
	// 启动预热目录：冷缓存下严格模型校验会拿 7 条兜底表判“模型不存在”，
	// 真实模型被 404。拿到 session 就同步拉一次（失败仍回退兜底表）。
	// 备用实例隐藏平台时不预热（零上游调用）。
	hidden := exclusive.IsHidden("loomy")
	if !hidden {
		if a := anyAccount(s); a != nil {
			cctx, ok := withAccountEgress(context.Background(), a.Name)
			if !ok {
				log.Printf("loomy: startup model catalog refresh skipped, no usable egress for %s", a.Name)
			} else {
				ctx, cancel := context.WithTimeout(cctx, 15*time.Second)
				_ = h.Models.Get(ctx, a.Session)
				cancel()
			}
		}
	}
	if kit.OnlyRouter() || hidden {
		if hidden {
			log.Printf("[backup-node] loomy hidden on backup node: maintenance/upstream refresh disabled")
		} else {
			log.Printf("[only-router] ONLY_ROUTER=true: loomy 额度周期刷新已禁用（仅会话路由）")
		}
		s.QuotaStop = func() {}
	} else {
		s.QuotaStop = startQuotaRefresher()
	}
	sub = s
	return s, nil
}

// defaultConfigJSON 缺省配置落盘（第一次启动生成可编辑文件；不写 api_key——
// 鉴权归 afree 网关，引擎侧无需密钥）。
func defaultConfigJSON(c *lmbridge.LMConfig) string {
	raw, _ := json.MarshalIndent(c, "", "  ")
	return string(raw)
}

// SaveConfigPatch 管理API（/admin/api/loomy/config/update）保存引擎配置
// 补丁：走 vendor Config.Save（merge 补丁 → validate → 落盘 → 热生效 →
// 返回真正变更的 restartKeys 键），afree 侧补充池参数热改。upstream 重建
// 已删（2026-12-06 审计 M4）：见函数尾注释。
func SaveConfigPatch(raw []byte) ([]string, error) {
	subMu.Lock()
	defer subMu.Unlock()
	if sub == nil {
		return nil, fmt.Errorf("loomy: subsystem not started")
	}
	var patch map[string]any
	if err := json.Unmarshal(raw, &patch); err != nil {
		return nil, err
	}
	restart, err := lmbridge.ConfigSaveRestart(sub.Cfg, patch)
	if err != nil {
		return nil, err
	}
	// 池参数热改保留（纯内存选项，无共享指针竞态）。upstream/proxy 属
	// restartKeys——此处**不再重建 Up**（2026-12-06 审计 M4）：Srv/Pnl/
	// Models 在 Start 时已捕获旧指针，热换 sub.Up 只对 quota 刷新直调面
	// 生效，「重启前新客户端也生效」不成立；且 sub.Up 写在 subMu 内而
	// quota 刷新协程读 s.Up 不持锁，是 data race。与 wb/traework 口径
	// 一致：重启生效（面板 restartKeys 提示已有）。
	sub.Pool.SetOptions(lmbridge.PoolOptions(sub.Cfg))
	return restart, nil
}

// AdminHandler 把源面板挂到 /admin/loomy/ 下（wb 同款路径重写：面板路由
// 固定 /panel/ 前缀）。
func (s *Subsystem) AdminHandler() http.HandlerFunc {
	if s == nil || s.Pnl == nil {
		return func(rw http.ResponseWriter, r *http.Request) {
			http.NotFound(rw, r)
		}
	}
	h := s.Pnl.ServeHTTP
	return func(rw http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/admin/loomy")
		if rest == "" {
			rest = "/"
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/panel" + rest
		r2.URL.RawPath = ""
		// 挂载点在 afree /admin 会话门禁之后，vendor 面板自身的
		// 「空密钥 = 仅本机」闸在此冗余；容器网络下真实 RemoteAddr 是
		// Docker 网桥地址（非环回），统一补环回地址让该闸按本机语义放行。
		r2.RemoteAddr = "127.0.0.1:0"
		// 公网反代会带 X-Forwarded-For；vendor 的「空密钥只信本机」会因此
		// 判成非本机并 401。afree 的 /admin 会话门禁已在外层完成，这里剥掉
		// 转发头后再交给 vendor，避免 Test 等源面板 API 在公网失效。
		r2.Header.Del("X-Forwarded-For")
		r2.Header.Del("X-Real-Ip")
		r2.Header.Del("Forwarded")
		h(rw, r2)
	}
}

// ServeChat 进程内转发：body 已读，loomy: 前缀剥掉后进引擎 /v1/chat/completions。
// 引擎自身做选号/冷却/粘性/错误分类，模型名原样透传上游。
func (s *Subsystem) ServeChat(rw http.ResponseWriter, r *http.Request, body []byte) {
	if s == nil || s.Srv == nil {
		writeErr(rw, http.StatusServiceUnavailable, "loomy subsystem unavailable")
		return
	}
	var obj map[string]any
	_ = json.Unmarshal(body, &obj)
	model, _ := obj["model"].(string)
	bare, ok := StripModel(model)
	if !ok {
		writeErr(rw, http.StatusBadRequest, "model must carry the loomy: prefix")
		return
	}
	obj["model"] = bare
	if _, has := obj["stream"]; !has {
		obj["stream"] = false
	}
	body, err := json.Marshal(obj)
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, "marshal: "+err.Error())
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost,
		inprocessBase+"/v1/chat/completions", io.NopCloser(strings.NewReader(string(body))))
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, "request: "+err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	// 直连引擎 mux（2026-12-05）：引擎边写边 Flush，SSE 逐帧真流式下发。
	// 此前经 inprocessHTTP + captureResponse 整包缓冲，客户端首字节要等完整
	// 生成结束。聊天主路径没有断流重试/坏调用闸依赖这块缓冲；跨端点路径仍走
	// inprocessHTTP（外层 bufferedStreamCaller 负责缓冲重试）。
	s.Srv.Routes().ServeHTTP(rw, req)
}

// ServeImages 进程内转发：body 已读，loomy: 前缀剥掉后进引擎
// /v1/images/generations（2026-12-27 宿主生图端点，参考 magpie 逻辑：
// 图像模型列进目录并可经宿主端点调用，不再只在厂商面板内可达）。
// 引擎自身做选号/冷却/用量记账。
func (s *Subsystem) ServeImages(rw http.ResponseWriter, r *http.Request, body []byte) {
	if s == nil || s.Srv == nil {
		writeErr(rw, http.StatusServiceUnavailable, "loomy subsystem unavailable")
		return
	}
	var obj map[string]any
	_ = json.Unmarshal(body, &obj)
	model, _ := obj["model"].(string)
	bare, ok := StripModel(model)
	if !ok {
		writeErr(rw, http.StatusBadRequest, "model must carry the loomy: prefix")
		return
	}
	obj["model"] = bare
	body, err := json.Marshal(obj)
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, "marshal: "+err.Error())
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost,
		inprocessBase+"/v1/images/generations", io.NopCloser(strings.NewReader(string(body))))
	if err != nil {
		writeErr(rw, http.StatusInternalServerError, "request: "+err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	s.Srv.Routes().ServeHTTP(rw, req)
}

// inprocess 管道 client：请求直接进引擎 Routes mux（无网络环回）。
// InprocessHTTP / InprocessBase 网关跨端点路径复用的进程内管道。
var (
	InprocessHTTP = inprocessHTTP
	InprocessBase = inprocessBase
)

var (
	inprocessHTTP = &http.Client{
		Transport: inprocessRoundTripper{},
		Timeout:   0,
	}
	inprocessBase = "http://loomy-inprocess"
)

type inprocessRoundTripper struct{}

func (inprocessRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	s := Current()
	if s == nil || s.Srv == nil {
		return nil, fmt.Errorf("loomy subsystem unavailable")
	}
	return inprocpipe.RoundTrip(req, s.Srv.Routes())
}

func writeErr(rw http.ResponseWriter, code int, msg string) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	_ = json.NewEncoder(rw).Encode(map[string]any{
		"error": map[string]string{"message": msg, "type": "api_error"},
	})
}

// ============ 模型目录（afree /v1/models loomy 段）============

// anyAccount 取任一可用账号（只读目录/额度查询用；nil = 无可用账号）。
func anyAccount(s *Subsystem) *lmbridge.Account {
	if s == nil || s.Pool == nil {
		return nil
	}
	for _, a := range s.Pool.All() {
		if a.Enabled && a.SessionValid() && RoutingEnabled(a.Name) {
			return a
		}
	}
	return nil
}

// ReloadAccounts 重新扫描 auths 并对齐活池（配置导入后立即生效，无需重启）。
// Stop 停掉池落盘与 usage 台账（配置导入需要先停旧池再写盘，避免旧池把
// 导入的 state/usage 覆盖回去）。
func Stop() {
	subMu.Lock()
	old := sub
	sub = nil
	subMu.Unlock()
	if old == nil {
		return
	}
	if old.QuotaStop != nil {
		old.QuotaStop()
	}
	if old.Pool != nil {
		old.Pool.Close()
	}
	if old.Ledger != nil {
		old.Ledger.Close()
	}
}

// withAccountEgress 把账号绑定出口挂进 ctx（fail-closed 时返回 false）。
// 与 chat 路径同源：LoomyEgressRT 解析绑定 → WithUpstreamEgressRT 挂载；
// tr=nil（未绑定/隔离关）不挂，vendor 回落平台级走池。afree 自己的只读
// 调用（目录/额度刷新）此前不带出口，绑定 direct 的账号也被迫走池。
func withAccountEgress(ctx context.Context, name string) (context.Context, bool) {
	tr, ok := LoomyEgressRT(name)
	if !ok {
		return ctx, false
	}
	if tr != nil {
		ctx = lmbridge.WithUpstreamEgressRT(ctx, tr)
	}
	return ctx, true
}

// RefreshModels 强制重拉上游模型目录（后台定时刷新/面板刷新共用），返回条目数与错误。
//
// 错误必须透出：此前调用 ModelCache.Get（只回兜底表、错误仅写日志），
// 上游 401/超时时目录刷新器看不到任何失败（2026-12-04 生产排查实测）。
func RefreshModels() (int, error) {
	s := Current()
	if s == nil || s.Srv == nil {
		return 0, nil
	}
	a := anyAccount(s)
	if a == nil {
		return 0, nil
	}
	ctx, ok := withAccountEgress(context.Background(), a.Name)
	if !ok {
		return 0, fmt.Errorf("loomy: no usable egress for %s (fail-closed)", a.Name)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	list, err := s.Srv.Models.RefreshNow(ctx, a.Session)
	if err != nil {
		return 0, err
	}
	return len(list), nil
}

// ModelEntries 引擎模型缓存 → afree 目录条目（loomy: 前缀化）。
// 无可用账号凭据时返回 nil（"列出来的必须调得通"）。
func ModelEntries() []map[string]any {
	s := Current()
	if s == nil || s.Srv == nil || RoutableCount() == 0 {
		return nil
	}
	a := anyAccount(s)
	if a == nil {
		return nil
	}
	ctx, ok := withAccountEgress(context.Background(), a.Name)
	if !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	models := s.Srv.Models.Cached()
	if len(models) == 0 {
		// 缓存冷：同步拉一次。必须带有效 session——空 session 会被上游拒绝，
		// 引擎随即回退到 7 条无免费标签的 FallbackModels，面板/网关目录
		// 就会长期缺免费标签，直到人工点“刷新模型”。
		models = s.Srv.Models.Get(ctx, a.Session)
	}
	out := make([]map[string]any, 0, len(models))
	for _, m := range models {
		if s.Pool != nil && s.Pool.ModelDead(m.ID) {
			continue
		}
		// 图像生成模型（上游 type=image）进目录并标注 endpoint
		// （2026-12-27，参考 magpie 逻辑）：宿主已暴露
		// /v1/images/generations 并按 loomy: 前缀分发到引擎生图端点，
		// 列出来调得通；chat 请求打到图像模型仍由引擎如实 400 并提示
		// 改调生图端点。此前宿主无生图路由时这类模型被整段过滤。
		// 倍率筛选（2026-12-01 afree 集成，与 vendored listModels 同判定）：
		// 高于阈值的模型同样不出 afree /v1/models 目录；无 "(xN)" 标注 =
		// 倍率 0 = 免费语义，恒放行。Cfg 与引擎共享指针，面板热改即时生效。
		// 2026-12-02 用户定：Loomy 无倍率概念，总开关默认关；字段与过滤链路
		// 保留，上游将来提供真实倍率时置 model_rate_filter_enabled=true 即恢复。
		if s.Cfg.ModelRateFilterEnabled && m.Multiplier > s.Cfg.ModelRateFilter+1e-9 {
			continue
		}
		// 面板模型区要展示倍率/上下文/思考档（与 WorkBuddy 目录同信息密度）。
		// multiplier=0 是项目既有语义（上游未标注 → 免费）；/v1/models 仍由
		// normalizeModelEntry 收口，不会把这些富字段暴露给对外目录。
		e := map[string]any{
			"id":         PrefixedModel(m.ID),
			"object":     "model",
			"created":    time.Now().UnixMilli(),
			"status":     "active",
			"multiplier": m.Multiplier,
		}
		// 倍率 > 0 的模型不能对外标 free（与面板渲染判定一致）。
		if m.IsFree || m.Multiplier <= 0 {
			e["cost"] = "free"
		}
		if m.ContextLength > 0 {
			e["context_length"] = m.ContextLength
		}
		if m.MaxOutput > 0 {
			e["max_output_tokens"] = m.MaxOutput
		}
		if m.DefaultReasoning != "" {
			e["default_effort"] = m.DefaultReasoning
		}
		if len(m.ReasoningTiers) > 0 {
			e["reasoning_efforts"] = m.ReasoningTiers
		}
		if m.IsFree {
			e["free"] = true
		}
		if m.IsImage() {
			e["endpoint"] = "/v1/images/generations"
		}
		out = append(out, e)
	}
	return out
}
