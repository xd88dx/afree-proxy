package exitpool

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/kit"
)

// binding_store.go —— per-账号出口绑定 store 通用容器（2026-12-06 抽象重构
// B1）：workbuddy_proxy.go（模板源）与 misakano 三平台 egress_binding.go 四份
// 逐字级同构的 map+mutex+载存+校验流收敛一处（实测 11 个函数在四个文件中
// 行号完全对齐）。真差异全部参数化：
//   - loadFn/saveFn：意志文件 bindings 段读写（域包持自己的 cfg 锁与结构体；
//     store.mu → cfg 锁的获取顺序与原实现一致，无新死锁面）；
//   - reloadPerOp：misakano 三平台每次操作前从文件重载（文件=事实源，备份
//     导入直写文件靠它生效）；workbuddy 是 load-once latch——真差异保留；
//   - globalFn：平台级出口回退（各平台 UseProxies 开关来源不同）；
//   - recordFn：出口成败观测钩子（app 装配注入，nil = 不观测）。
// RT 解析的 vendor 钩子形状（*Auth vs name string、ProxyFor vs EgressRTHook）
// 是真差异胶水，留在各域包；本容器只管存取、校验与通用解析。

// BindingStore 单个平台的绑定表容器。零值不可用，经 NewBindingStore 构造。
type BindingStore struct {
	mu          sync.Mutex
	bindings    map[string]Binding
	kind        string
	reloadPerOp bool
	loadFn      func() map[string]Binding
	saveFn      func(map[string]Binding)
	globalFn    func() (string, bool)
	recordFn    func(kind, url string, ok bool, err error, hsMs int64)
	// egressWrapKeyed 按出口 Key 构造限流包装（2026-12-12 出口分桶修复）：
	// 非 nil 时优先于 egressWrap——绑定出口真实 URL 已知，须以出口键分桶，
	// 否则全平台单桶假共享。签名 (key, tr)；key 为规范化出口键（RuleKeyOf）。
	egressWrapKeyed func(key string, tr http.RoundTripper) http.RoundTripper
	// egressWrap 出站速率闸注入点（traework 绑定路径专用，2026-12-11 审计）：
	// EgressRT 返回前统一外包聚合限流，与平台级路径共用同一 Limiter 实例——
	// 计量点收敛到唯一出站收口。nil = 不限（其余平台不接，上游无此闸）。
	egressWrap func(tr http.RoundTripper) http.RoundTripper
	// realmFn per-凭据域钩子（traework 双域 cn/intl 经 auth.Realm 查询；nil =
	// 平台级 DeclaredRealm(kind,"")，即 xhx/loomy 的无凭据域形态）。
	realmFn func(id string) string
	// rtFactory 可选绑定出口 Transport 工厂（2026-12-20 审计续修）：traework
	// 注入 vendor wire（保留 h2/头名大小写/头序/utls 指纹）；nil = 原
	// exitpool Chrome h1 缓存 transport。direct=true 表示直连哨兵。
	rtFactory func(proxyURL string, direct bool) http.RoundTripper
}

// SetEgressWrap 注入出站限流包装（仅 traework 绑定 store 调用，app 装配期
// 在拿到 Limiter 后接线；wrap 每次 EgressRT 调用现套，Limiter 热改速率
// 经实例共享即生效，无需重建包装层）。
func (s *BindingStore) SetEgressWrap(wrap func(tr http.RoundTripper) http.RoundTripper) {
	s.mu.Lock()
	s.egressWrap = wrap
	s.mu.Unlock()
}

func (s *BindingStore) egressRTWrap(tr http.RoundTripper) http.RoundTripper {
	return s.egressRTWrapFor("", tr)
}

// egressRTWrapFor 按出口键包限流：key 非空且已注册 Keyed 版则用之，
// 否则沿用通用 wrap（DirectKey 桶，兼容旧注入）。
func (s *BindingStore) egressRTWrapFor(key string, tr http.RoundTripper) http.RoundTripper {
	s.mu.Lock()
	wk := s.egressWrapKeyed
	w := s.egressWrap
	s.mu.Unlock()
	if key != "" && wk != nil {
		return wk(key, tr)
	}
	if w == nil {
		return tr
	}
	return w(tr)
}

// DirectKeyOf 出口分桶键规范化：直连空串→direct；有备注名用备注名
// （订阅换端口不失配）；无备注名用去凭据的 scheme://host:port
// （防 Key 含代理密码进桶名与日志）。
func DirectKeyOf(proxyURL string) string {
	if strings.TrimSpace(proxyURL) == "" {
		return "direct"
	}
	if k := RuleKeyOf(proxyURL); k != "" && k != proxyURL {
		return k
	}
	if u, err := url.Parse(proxyURL); err == nil && u.Host != "" {
		return u.Scheme + "://" + u.Host
	}
	return proxyURL
}

// SetEgressWrapKeyed 注入按出口分桶的限流包装（traework 装配期调用）。
func (s *BindingStore) SetEgressWrapKeyed(wrap func(key string, tr http.RoundTripper) http.RoundTripper) {
	s.mu.Lock()
	s.egressWrapKeyed = wrap
	s.mu.Unlock()
}

// SetRTFactory 注入绑定出口 Transport 工厂（traework 装配期调用，nil = 原实现）。
func (s *BindingStore) SetRTFactory(f func(proxyURL string, direct bool) http.RoundTripper) {
	s.mu.Lock()
	s.rtFactory = f
	s.mu.Unlock()
}

func (s *BindingStore) bindingRT(proxyURL string, direct bool) http.RoundTripper {
	s.mu.Lock()
	f := s.rtFactory
	s.mu.Unlock()
	if f != nil {
		if tr := f(proxyURL, direct); tr != nil {
			return tr
		}
	}
	if direct {
		return bindingDirectRT{}
	}
	return ClientForProfile(proxyURL, ProfileChrome).Transport
}

// SetRealmFn 注入 per-凭据域钩子（差分改绑的 cn 冻结跳过与 Entries 域标注用）。
func (s *BindingStore) SetRealmFn(f func(id string) string) {
	s.mu.Lock()
	s.realmFn = f
	s.mu.Unlock()
}

// NewBindingStore 构造绑定表容器。loadFn/saveFn 必须非 nil；globalFn 供
// ProxyForURL/EgressRT 的未绑定回退。
func NewBindingStore(kind string, reloadPerOp bool, loadFn func() map[string]Binding, saveFn func(map[string]Binding), globalFn func() (string, bool)) *BindingStore {
	return &BindingStore{
		bindings:    map[string]Binding{},
		kind:        kind,
		reloadPerOp: reloadPerOp,
		loadFn:      loadFn,
		saveFn:      saveFn,
		globalFn:    globalFn,
	}
}

// SetRecordFn 注入出口成败观测钩子（app 装配点；nil = 不观测）。
func (s *BindingStore) SetRecordFn(f func(kind, url string, ok bool, err error, hsMs int64)) {
	s.mu.Lock()
	s.recordFn = f
	s.mu.Unlock()
}

// refreshLocked 备用开关/reloadPerOp 语义下的文件重载（调用方持 s.mu）。
func (s *BindingStore) refreshLocked() {
	if !s.reloadPerOp {
		return
	}
	if m := s.loadFn(); m != nil {
		s.bindings = m
	}
}

// Set 设置/清除单条绑定：main/backup 空串对 = 删除。备槽经 ResolveBackupSlot
// （备用开关关 = 提交值被忽略保留已存值，开 = 提交生效，含空串显式清除）。
// id 应已由调用方 TrimSpace 并做非空校验（各平台错误文案不同，留在包装层）。
func (s *BindingStore) Set(id, main, backup string) error {
	main, backup = strings.TrimSpace(main), strings.TrimSpace(backup)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshLocked()
	backup = ResolveBackupSlot(backup, s.bindings[id].Backup)
	if err := ValidateBinding(main, backup); err != nil {
		return err
	}
	if main == "" && backup == "" {
		delete(s.bindings, id)
	} else {
		s.bindings[id] = Binding{Main: main, Backup: backup}
	}
	s.saveFn(s.bindings)
	return nil
}

// Snapshot 返回绑定表副本（面板行渲染）。
func (s *BindingStore) Snapshot() map[string]Binding {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshLocked()
	out := make(map[string]Binding, len(s.bindings))
	for id, b := range s.bindings {
		out[id] = b
	}
	return out
}

// ClearAll 清空全部绑定，返回清除条数（面板「清空代理」）。
func (s *BindingStore) ClearAll() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshLocked()
	n := len(s.bindings)
	s.bindings = map[string]Binding{}
	s.saveFn(s.bindings)
	return n
}

// Pairs 全部非空绑定对（差分改绑消费面）。
func (s *BindingStore) Pairs() []Binding {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshLocked()
	out := make([]Binding, 0, len(s.bindings))
	for _, b := range s.bindings {
		if b.Main != "" || b.Backup != "" {
			out = append(out, b)
		}
	}
	return out
}

// Entries 带凭据标识与平台域（域=DeclaredRealm(kind)，Kind=排除规则 kind）。
// 复用 failover.go 的 BindingEntry（定时重排按 Kind 过滤 other 子平台）。
func (s *BindingStore) Entries() []BindingEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshLocked()
	out := make([]BindingEntry, 0, len(s.bindings))
	for id, b := range s.bindings {
		if b.Main == "" && b.Backup == "" {
			continue
		}
		out = append(out, BindingEntry{Key: id, Main: b.Main, Backup: b.Backup, Realm: s.realmLocked(id), Kind: s.kind})
	}
	return out
}

// realmLocked 凭据域：有 realmFn（traework）按凭据查询推导，否则平台级。
func (s *BindingStore) realmLocked(id string) string {
	if s.realmFn != nil {
		return DeclaredRealm(s.kind, s.realmFn(id))
	}
	return DeclaredRealm(s.kind, "")
}

// isCNLocked 凭据是否声明国内域（RebindMain 的逐条跳过判据；无 realmFn 的
// 平台恒 false——平台级 cn 声明由 RebindMain 的整平台守卫承担）。
func (s *BindingStore) isCNLocked(id string) bool {
	return s.realmFn != nil && DeclaredRealm(s.kind, s.realmFn(id)) == "cn"
}

// skipCNLocked Rebind 的 skipCN 判据，两代真差异并存（实证）：traework 有
// per-凭据域钩子按凭据域跳过 cn；xhx/loomy 无凭据域维度，平台声明 cn 时
// 全部绑定跳过。
func (s *BindingStore) skipCNLocked(id string) bool {
	if s.realmFn != nil {
		return DeclaredRealm(s.kind, s.realmFn(id)) == "cn"
	}
	return DeclaredRealm(s.kind, "") == "cn"
}

// Rebind 差分改绑：把绑定里的 from 换成 to（主/备两槽，SameAlias 判同——
// 订阅换端口凭备注名仍视为同一代理）。
func (s *BindingStore) Rebind(from, to string, skipCN bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshLocked()
	n := 0
	for id, b := range s.bindings {
		if skipCN && s.skipCNLocked(id) {
			continue
		}
		if b.Main != "" && SameAlias(b.Main, from) {
			b.Main = to
			n++
		}
		if b.Backup != "" && SameAlias(b.Backup, from) {
			b.Backup = to
			n++
		}
		s.bindings[id] = b
	}
	if n > 0 {
		s.saveFn(s.bindings)
	}
	return n
}

// RebindMain 只改主槽（定时重排专用，2026-11-26）：backup 原样。主槽命中
// from 才替换（MainSlotMatch 含直连哨兵分支）。平台声明国内域时全部账号
// 不参与（cn 冻结与 Rebind 同口径）。
func (s *BindingStore) RebindMain(from, to string) int {
	if DeclaredRealm(s.kind, "") == "cn" {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshLocked()
	n := 0
	for id, b := range s.bindings {
		if s.isCNLocked(id) {
			continue
		}
		if MainSlotMatch(b.Main, b.Backup, from, to) {
			b.Main = to
			n++
			s.bindings[id] = b
		}
	}
	if n > 0 {
		s.saveFn(s.bindings)
	}
	return n
}

// GlobalExit 平台级出口回退（未绑定/隔离关路径）。
func (s *BindingStore) GlobalExit() (string, bool) { return s.globalFn() }

// proxyForURL 按身份解析出口 URL：隔离关/未绑定/空绑定 → 平台级回退；
// 隔离开启且有绑定 → 主优先备兜底（双不可用 fail-closed）。direct 标记由
// 本次同锁快照的 b.Main 直接判定（2026-12-14 P1-1）：此前 EgressRT 二次读
// 绑定以 b.Main!="" 冒充哨兵判据，与本次 PickBoundProxyFor 之间存在配置
// 热改竞态窗口（绑定中途改成代理/直连会走错分支）。boundDirect=true 仅当
// 本次快照确实命中绑定直连哨兵（Main 为 direct、且未被 DISABLE_DIRECT
// 拦下——拦截时 ok=false 已 fail-closed，不会进直连分支）。
func (s *BindingStore) proxyForURL(id string) (url string, ok bool, boundDirect bool) {
	id = strings.TrimSpace(id)
	if id == "" || !IsolationEnabled() {
		url, ok = s.globalFn()
		return url, ok, false
	}
	s.mu.Lock()
	s.refreshLocked()
	b, bound := s.bindings[id]
	s.mu.Unlock()
	if !bound || (b.Main == "" && b.Backup == "") {
		url, ok = s.globalFn()
		return url, ok, false
	}
	url, _, usable := PickBoundProxyFor(s.kind, b.Main, b.Backup)
	return url, usable, IsDirect(b.Main) && usable
}

// ProxyForURL 按身份解析出口 URL：隔离关/未绑定/空绑定 → 平台级回退；
// 隔离开启且有绑定 → 主优先备兜底（双不可用 fail-closed）。
func (s *BindingStore) ProxyForURL(id string) (string, bool) {
	url, ok, _ := s.proxyForURL(id)
	return url, ok
}

// EgressRT 绑定出口的 RT 解析：绑定 URL → Chrome 指纹缓存 transport + 成功
// 失败观测；未绑定/隔离关 → (nil, true) 回落平台级动态出口；绑定 direct 哨兵
// → 真直连 RT（DISABLE_DIRECT 时不放行）；双不可用 → (nil, false) fail-closed。
func (s *BindingStore) EgressRT(id string) (http.RoundTripper, bool) {
	// P1-1：boundDirect 与 url 同一次快照判定，不再二次重读绑定。
	url, ok, boundDirect := s.proxyForURL(id)
	if !ok {
		return nil, false
	}
	if url == "" {
		// 直连两种来源：未绑定（平台级直连）回落共享动态出口（tr=nil）；
		// 绑定 direct 哨兵（boundDirect，与 url 同快照）用真直连 RT。
		// DISABLE_DIRECT=true 时哨兵在 PickBoundProxyFor 已 fail-closed
		// （ok=false），不会进到这里。
		if !boundDirect {
			return nil, true
		}
		return s.egressRTWrapFor(DirectKeyOf(url), s.bindingRT("", true)), true
	}
	tr := s.bindingRT(url, false)
	s.mu.Lock()
	record := s.recordFn
	s.mu.Unlock()
	if record == nil {
		return s.egressRTWrapFor(DirectKeyOf(url), tr), true
	}
	return s.egressRTWrapFor(DirectKeyOf(url), bindingObservedRT{store: s, url: url, tr: tr, record: record}), true
}

// bindingObservedRT 绑定出口的成败观测（与平台级 egressRoundTripper 同口径：
// 写出口健康表）。直连 RT 不观测（与平台级直连口径一致）。
type bindingObservedRT struct {
	store  *BindingStore
	url    string
	tr     http.RoundTripper
	record func(kind, url string, ok bool, err error, hsMs int64)
}

func (o bindingObservedRT) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := o.tr.RoundTrip(req)
	if record := o.record; record != nil && o.url != "" {
		// P2-a：裸 transport 错误补 Method+URL 前缀形态（与 net/http
		// Client.Do 的 `Post "...": ...` 同形态），否则
		// IsUpstreamSideStreamFailure/failedTargetOf 恒假，隧道后流错误
		// 会被误判为出口故障走全局冷却。只改观测副本，不改返回真错误。
		recordErr := err
		if err != nil && req != nil && req.URL != nil {
			recordErr = fmt.Errorf("%s %q: %w", TitleMethod(req.Method), req.URL.String(), err)
		}
		record(o.store.kind, o.url, err == nil, recordErr, time.Since(start).Milliseconds())
	}
	// 绑定路径响应解压（2026-12-06 审计 M3）：vendor 显式声明 Accept-Encoding
	//（指纹），Go 关闭自动解压；kit.DecodeResponse 未知编码 fail-open，失败
	// 原样放行。
	if resp != nil {
		_ = kit.DecodeResponse(resp)
	}
	return resp, err
}

// bindingDirectRT 绑定 direct 哨兵的真直连（默认 Transport，不走池不走动态出口）。
type bindingDirectRT struct{}

func (bindingDirectRT) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(req)
	// 与 bindingObservedRT 同口径：vendor 显式发 Accept-Encoding（含 br/zstd），
	// 不在这里解码会让压缩响应原样进入 JSON/SSE 解析。
	if resp != nil {
		_ = kit.DecodeResponse(resp)
	}
	return resp, err
}
