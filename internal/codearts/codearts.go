// Package codearts CodeArts 平台域层（2026-12-25 主人定：主线
// HITZY2002/codearts2api 提供主体框架 vendor 进 modules/codearts2api，
// 副线 iJetLi/dsh-providers-hub 的协议逻辑复刻进 vendor 树）。
// 对外前缀 cdart:，菜单在 TraeWork 上方。
package codearts

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/inprocpipe"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/xconfig"

	cabridge "codearts2api"
)

const Version = "codearts2api"
const Prefix = "cdart"

func DataDir() string    { return kit.ResolveDataPath("codearts") }
func ConfigPath() string { return filepath.Join(DataDir(), "config.json") }
func authsDir() string   { return filepath.Join(DataDir(), "auths") }

type Settings struct {
	DefaultModel           string `json:"default_model,omitempty"`
	MaxRotate              int    `json:"max_rotate,omitempty"`
	QueueRetrySeconds      int    `json:"queue_retry_seconds,omitempty"`
	QueueMaxAttempts       int    `json:"queue_max_attempts,omitempty"`
	BenefitAutoClaim       *bool  `json:"benefit_auto_claim,omitempty"`
	CreditsAutoClaim       *bool  `json:"credits_auto_claim,omitempty"`
	WatchEnabled           *bool  `json:"watch_enabled,omitempty"`
	PollMinutes            int    `json:"poll_minutes,omitempty"`
	RefreshSkewMinutes     int    `json:"refresh_skew_minutes,omitempty"`
	KeepaliveMinutes       int    `json:"keepalive_minutes,omitempty"`
	MaxConcurrent          int    `json:"max_concurrent,omitempty"`
	UpstreamTimeoutSeconds int    `json:"upstream_timeout_seconds,omitempty"`
	LoginClientID          string `json:"login_client_id,omitempty"`
	OAuthCallbackHost      string `json:"oauth_callback_host,omitempty"`
}

func (s Settings) benefitClaim() bool { return s.BenefitAutoClaim == nil || *s.BenefitAutoClaim }
func (s Settings) creditsClaim() bool { return s.CreditsAutoClaim == nil || *s.CreditsAutoClaim }
func (s Settings) watch() bool        { return s.WatchEnabled == nil || *s.WatchEnabled }

type caConfigData struct {
	UseProxies   *bool                   `json:"useProxies,omitempty"`
	Routing      map[string]bool         `json:"routing,omitempty"`
	Bindings     map[string]ProxyBinding `json:"bindings,omitempty"`
	DisplayOrder []string                `json:"displayOrder,omitempty"`
	Nicknames    map[string]string       `json:"nicknames,omitempty"`
	Settings     Settings                `json:"settings,omitempty"`
}

type ProxyBinding = exitpool.Binding

var caStore = xconfig.New[caConfigData](
	func() string { return kit.ResolveDataPath("codearts-config.json") },
	func() string { return filepath.Join(DataDir(), "codearts-config.json") },
	nil)

func XConfigPath() string { return caStore.Path() }
func ReloadXConfig()      { caStore.Reload() }

func DisableAllRoutingForImport(ids []string) {
	caStore.Mutate(func(c *caConfigData) {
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
	caStore.Mutate(func(c *caConfigData) {
		c.Routing = map[string]bool{}
		c.Bindings = nil
		c.DisplayOrder = nil
		c.Nicknames = nil
	})
}
func DisplayOrder() []string {
	var out []string
	caStore.Use(func(c *caConfigData) { out = append([]string(nil), c.DisplayOrder...) })
	return out
}
func SetDisplayOrder(ids []string) {
	caStore.Mutate(func(c *caConfigData) { c.DisplayOrder = append([]string(nil), ids...) })
}
func RoutingEnabled(id string) bool {
	out := true
	caStore.Use(func(c *caConfigData) {
		if v, ok := c.Routing[id]; ok {
			out = v
		}
	})
	return out
}
func SetRoutingEnabled(id string, enabled bool) {
	caStore.Mutate(func(c *caConfigData) {
		if c.Routing == nil {
			c.Routing = map[string]bool{}
		}
		c.Routing[id] = enabled
	})
}
func SetRoutingAll(enabled bool) int {
	s := Current()
	if s == nil {
		return 0
	}
	var ids []string
	for _, row := range s.Pool.List() {
		if uid, _ := row["uid"].(string); uid != "" {
			ids = append(ids, uid)
		}
	}
	n := 0
	caStore.Mutate(func(c *caConfigData) {
		if c.Routing == nil {
			c.Routing = map[string]bool{}
		}
		for _, id := range ids {
			if c.Routing[id] != enabled {
				n++
			}
			c.Routing[id] = enabled
		}
	})
	return n
}
func UseProxies() *bool {
	var out *bool
	caStore.Use(func(c *caConfigData) {
		if c.UseProxies != nil {
			v := *c.UseProxies
			out = &v
		}
	})
	return out
}
func SetUseProxies(v *bool) { caStore.Mutate(func(c *caConfigData) { c.UseProxies = v }) }
func Nickname(id string) string {
	out := ""
	caStore.Use(func(c *caConfigData) { out = c.Nicknames[id] })
	return out
}
func SetNickname(id, nick string) bool {
	if Current() == nil || Current().Pool.Get(id) == nil {
		return false
	}
	caStore.Mutate(func(c *caConfigData) {
		if c.Nicknames == nil {
			c.Nicknames = map[string]string{}
		}
		if strings.TrimSpace(nick) == "" {
			delete(c.Nicknames, id)
		} else {
			c.Nicknames[id] = nick
		}
	})
	return true
}
func settings() Settings {
	var out Settings
	caStore.Use(func(c *caConfigData) { out = c.Settings })
	return out
}
func accountAdded(id string) {
	exists := false
	caStore.Use(func(c *caConfigData) { _, exists = c.Routing[id] })
	if !exists {
		SetRoutingEnabled(id, false)
		log.Printf("[codearts] account added (routing disabled by default): %s", id)
	}
}
func RoutableCount() int {
	s := Current()
	if s == nil || s.Pool == nil {
		return 0
	}
	n := 0
	for _, row := range s.Pool.List() {
		uid, _ := row["uid"].(string)
		disabled, _ := row["disabled"].(bool)
		if uid != "" && !disabled && RoutingEnabled(uid) {
			n++
		}
	}
	return n
}
func IsPlatformModel(id string) bool      { return strings.HasPrefix(id, Prefix+":") }
func StripModel(id string) (string, bool) { return strings.CutPrefix(id, Prefix+":") }
func PrefixedModel(id string) string      { return Prefix + ":" + id }

// ---- egress binding ----
var bindingStore = exitpool.NewBindingStore(exitpool.KindCodearts, true, loadBindings, saveBindings, GlobalExit)

func loadBindings() map[string]exitpool.Binding {
	out := map[string]exitpool.Binding{}
	caStore.Use(func(c *caConfigData) {
		for k, v := range c.Bindings {
			out[k] = v
		}
	})
	return out
}
func saveBindings(m map[string]exitpool.Binding) {
	caStore.Mutate(func(c *caConfigData) {
		cp := make(map[string]ProxyBinding, len(m))
		for k, v := range m {
			cp[k] = v
		}
		c.Bindings = cp
	})
}
func GlobalExit() (string, bool) {
	if v := UseProxies(); v != nil && !*v {
		if kit.DisableDirect() {
			return "", false
		}
		return "", true
	}
	url, _, ok := exitpool.UpstreamForKind(exitpool.KindCodearts)
	if !ok || (url == "" && kit.DisableDirect()) {
		return "", false
	}
	return url, true
}
func SetRecordProxy(f func(kind, url string, ok bool, err error, hsMs int64)) {
	bindingStore.SetRecordFn(f)
}
func SetProxyBinding(uid, main, backup string) error {
	if strings.TrimSpace(uid) == "" {
		return fmt.Errorf("uid is required")
	}
	return bindingStore.Set(uid, main, backup)
}
func ProxyBindingsSnapshot() map[string]ProxyBinding { return bindingStore.Snapshot() }
func ClearAllProxyBindings() int                     { return bindingStore.ClearAll() }
func Rebind(from, to string, skipCN bool) int        { return bindingStore.Rebind(from, to, skipCN) }
func RebindMain(ruleKind, from, to string) int       { return bindingStore.RebindMain(from, to) }
func ProxyBindingPairs() []ProxyBinding              { return bindingStore.Pairs() }

type ProxyBindingEntry = exitpool.BindingEntry

func ProxyBindingEntries() []ProxyBindingEntry { return bindingStore.Entries() }
func ReloadBindings() (int, error) {
	raw, err := os.ReadFile(XConfigPath())
	if err != nil && !os.IsNotExist(err) {
		return 0, fmt.Errorf("codearts reload bindings: %w", err)
	}
	if err == nil {
		var probe struct {
			Bindings map[string]exitpool.Binding `json:"bindings"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return 0, fmt.Errorf("codearts reload bindings: invalid config: %w", err)
		}
	}
	ReloadXConfig()
	return len(ProxyBindingsSnapshot()), nil
}

// clientFor per-账号出口客户端（绑定 fail-closed：无出口时 transport 恒错，绝不直连）。
func clientFor(uid string) *cabridge.UpClient {
	timeout := time.Duration(settings().UpstreamTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	rt, ok := bindingStore.EgressRT(uid)
	if !ok {
		rt = failClosedRT{}
	} else if rt == nil {
		// 未绑定回落平台级动态出口（走池开关/池空直连/DISABLE_DIRECT
		// fail-closed，与 traework egressRoundTripper 同口径）；此前误把
		// nil 当 fail-closed，池空时登录换票恒报 no egress。
		rt = dynamicRT{}
	}
	return cabridge.NewClientWithTransports(
		&http.Client{Timeout: timeout, Transport: rt},
		&http.Client{Transport: rt}, timeout)
}

type dynamicRT struct{}

func (dynamicRT) RoundTrip(req *http.Request) (*http.Response, error) {
	url, ok := GlobalExit()
	if !ok {
		return nil, fmt.Errorf("codearts: no egress available (proxy isolation fail-closed)")
	}
	return exitpool.ClientForProfile(url, exitpool.ProfileChrome).Transport.RoundTrip(req)
}

type failClosedRT struct{}

func (failClosedRT) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("codearts: no egress available (proxy isolation fail-closed)")
}

// ---- subsystem ----
type Subsystem struct {
	Pool   *cabridge.Pool
	Srv    *cabridge.Handler
	Cancel context.CancelFunc
	Bg     *sync.WaitGroup
}

var (
	subMu sync.Mutex
	sub   *Subsystem
)

func Current() *Subsystem {
	subMu.Lock()
	defer subMu.Unlock()
	return sub
}

func (s *Subsystem) ServeChat(w http.ResponseWriter, r *http.Request, body []byte) {
	var obj map[string]any
	if json.Unmarshal(body, &obj) == nil {
		if m, _ := obj["model"].(string); m != "" {
			if bare, ok := StripModel(m); ok {
				obj["model"] = bare
			}
			if _, has := obj["stream"]; !has {
				obj["stream"] = false
			}
			if b, err := json.Marshal(obj); err == nil {
				body = b
			}
		}
	}
	s.Srv.ServeChat(w, r, body)
}

// ServeOAuthCallback 根路径 /oauth/callback 直达 vendor（浏览器授权后跳
// 127.0.0.1:<afree端口>/oauth/callback，与 xhxwork /auth/callback 同模式）。
func (s *Subsystem) ServeOAuthCallback(w http.ResponseWriter, r *http.Request) {
	r2 := r.Clone(r.Context())
	r2.RemoteAddr = "127.0.0.1:0"
	s.Srv.AdminHandler().ServeHTTP(w, r2)
}

func (s *Subsystem) AdminHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// vendor 面板 APIKey 恒空且只认环回；宿主已做管理会话鉴权。
		r2 := r.Clone(r.Context())
		r2.RemoteAddr = "127.0.0.1:0"
		// /admin/codearts/* → vendor 根路径
		r2.URL.Path = strings.TrimPrefix(r.URL.Path, "/admin/codearts")
		if r2.URL.Path == "" {
			r2.URL.Path = "/"
		}
		s.Srv.AdminHandler().ServeHTTP(w, r2)
	})
}
func RefreshModels() int {
	s := Current()
	if s == nil {
		return 0
	}
	return s.Srv.RefreshModels()
}

func Start() (*Subsystem, error) {
	subMu.Lock()
	defer subMu.Unlock()
	if sub != nil {
		return sub, nil
	}
	dir := DataDir()
	for _, p := range []string{dir, authsDir(), filepath.Join(dir, "data")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			return nil, fmt.Errorf("codearts: mkdir %s: %w", p, err)
		}
	}
	st := settings()
	cabridge.SetRoutingAllowed(RoutingEnabled)
	cabridge.SetAccountAddedHook(accountAdded)
	cabridge.SetClientFactory(clientFor)
	cabridge.SetUnableForce(kit.UnableForce)

	auths, err := cabridge.AuthLoadDir(authsDir())
	if err != nil {
		log.Printf("codearts: load auth dir: %v", err)
	}
	timeout := time.Duration(st.UpstreamTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	loginCfg := cabridge.DefaultLoginCfg()
	if st.LoginClientID != "" {
		loginCfg.ClientID = st.LoginClientID
	}
	poolCfg := cabridge.PoolConfig{
		UpstreamTimeout: timeout,
		MaxConcurrent:   st.MaxConcurrent,
		LoginConfig:     loginCfg,
	}
	if st.RefreshSkewMinutes > 0 {
		poolCfg.RefreshSkew = time.Duration(st.RefreshSkewMinutes) * time.Minute
	}
	p, err := cabridge.PoolNew(auths, poolCfg, filepath.Join(dir, "data", "state.json"))
	if err != nil {
		return nil, fmt.Errorf("codearts: pool: %w", err)
	}
	// 存量账号也走新增钩子口径：无 routing 记录者默认禁用（首次接入）。
	for _, a := range auths {
		accountAdded(a.UserIDSnapshot())
	}
	up := clientFor("")
	up.SetBenefitAutoClaim(st.benefitClaim())
	for _, acct := range p.Accounts() {
		if acct.Client != nil {
			acct.Client.SetBenefitAutoClaim(st.benefitClaim())
		}
	}
	defModel := st.DefaultModel
	if defModel == "" {
		defModel = "glm-5.2"
	}
	srv := cabridge.ServerNew(cabridge.ServerConfig{
		Pool: p, Upstream: up, APIKey: "",
		MaxRotate: st.MaxRotate, DefaultModel: defModel,
		QueueRetryDelay:   time.Duration(maxInt(st.QueueRetrySeconds, 10)) * time.Second,
		QueueMaxAttempts:  st.QueueMaxAttempts,
		ConvStateFile:     filepath.Join(dir, "data", "conv.json"),
		AuthDir:           authsDir(),
		OAuthClient:       clientFor(""),
		LoginConfig:       loginCfg,
		OAuthCallbackHost: st.OAuthCallbackHost,
		// 授权链接回调端口须是 afree 实际监听端口（vendor 缺省 7866 是其
		// 独立部署端口，afree 内嵌时浏览器跳 127.0.0.1:7866 无人接）。
		Listen:       fmt.Sprintf(":%d", kit.ProxyPort()),
		HistoryFile:  filepath.Join(dir, "data", "history.jsonl"),
		HistoryLimit: 500,
	})
	ctx, cancel := context.WithCancel(context.Background())
	bg := &sync.WaitGroup{}
	hidden := exclusive.IsHidden("codearts")
	if kit.OnlyRouter() || hidden {
		log.Printf("[codearts] maintenance scheduler disabled (only-router/hidden)")
	} else {
		sch := cabridge.SchedNew(cabridge.SchedConfig{
			Pool: p, Enabled: st.watch(), CreditsAutoClaim: st.creditsClaim(),
			PollInterval:      time.Duration(maxInt(st.PollMinutes, 30)) * time.Minute,
			RefreshSkew:       poolCfg.RefreshSkew,
			KeepaliveInterval: time.Duration(maxInt(st.KeepaliveMinutes, 15)) * time.Minute,
		})
		bg.Add(1)
		go func() { defer bg.Done(); sch.Run(ctx) }()
		bg.Add(1)
		go func() { defer bg.Done(); srv.StartAvailabilityProber(ctx) }()
	}
	sub = &Subsystem{Pool: p, Srv: srv, Cancel: cancel, Bg: bg}
	return sub, nil
}

func maxInt(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

func Stop() {
	subMu.Lock()
	old := sub
	sub = nil
	subMu.Unlock()
	if old == nil {
		return
	}
	if old.Cancel != nil {
		old.Cancel()
	}
	if old.Bg != nil {
		done := make(chan struct{})
		go func() { old.Bg.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			log.Printf("[codearts] Stop wait timeout (5s)")
		}
	}
}

// ConfigData 面板配置表单数据（settings 平铺 + useProxies）。
func ConfigData() map[string]any {
	st := settings()
	raw, _ := json.Marshal(st)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)
	if v := UseProxies(); v != nil {
		out["useProxies"] = *v
	}
	return out
}

// SaveConfigPatch 保存设置 patch，返回需重启项。
func SaveConfigPatch(raw []byte) ([]string, error) {
	var patch map[string]json.RawMessage
	if err := json.Unmarshal(raw, &patch); err != nil {
		return nil, err
	}
	cur := settings()
	merged, _ := json.Marshal(cur)
	var m map[string]json.RawMessage
	_ = json.Unmarshal(merged, &m)
	if m == nil {
		m = map[string]json.RawMessage{}
	}
	var restart []string
	for k, v := range patch {
		if k == "useProxies" {
			var b *bool
			if err := json.Unmarshal(v, &b); err == nil {
				SetUseProxies(b)
			}
			continue
		}
		m[k] = v
		switch k {
		case "watch_enabled", "poll_minutes", "refresh_skew_minutes", "keepalive_minutes",
			"max_concurrent", "upstream_timeout_seconds", "login_client_id", "oauth_callback_host",
			"max_rotate", "queue_retry_seconds", "queue_max_attempts", "default_model", "credits_auto_claim":
			restart = append(restart, k)
		}
	}
	raw2, _ := json.Marshal(m)
	var next Settings
	if err := json.Unmarshal(raw2, &next); err != nil {
		return nil, err
	}
	if next.MaxRotate < 0 || next.MaxConcurrent < 0 || next.QueueMaxAttempts < 0 {
		return nil, fmt.Errorf("negative values are not allowed")
	}
	caStore.Mutate(func(c *caConfigData) { c.Settings = next })
	// benefit 开关热生效到全部客户端。
	if s := Current(); s != nil {
		for _, acct := range s.Pool.Accounts() {
			if acct.Client != nil {
				acct.Client.SetBenefitAutoClaim(next.benefitClaim())
			}
		}
	}
	return restart, nil
}

// AccountUsage 今日/累计（vendor 池计数为累计；今日以累计近似并标注来源）。
func AccountUsage() map[string]UsageStat {
	s := Current()
	if s == nil {
		return nil
	}
	out := map[string]UsageStat{}
	for _, row := range s.Pool.List() {
		uid, _ := row["uid"].(string)
		total := int64(0)
		for _, k := range []string{"tokens_prompt", "tokens_completion"} {
			if v, ok := row[k].(int64); ok {
				total += v
			}
		}
		out[uid] = UsageStat{Total: total, Today: total}
	}
	return out
}

type UsageStat = kit.UsageRow

var (
	InprocessHTTP = &http.Client{Transport: inprocessRT{}}
	InprocessBase = "http://codearts-inprocess"
)

type inprocessRT struct{}

func (inprocessRT) RoundTrip(req *http.Request) (*http.Response, error) {
	s := Current()
	if s == nil || s.Srv == nil {
		return nil, fmt.Errorf("codearts subsystem unavailable")
	}
	return inprocpipe.RoundTrip(req, s.Srv.AdminHandler())
}

// ModelEntries 裸目录条目（宿主加前缀）。
func ModelEntries() []map[string]any {
	s := Current()
	if s == nil || RoutableCount() == 0 {
		return nil
	}
	return s.Srv.ModelEntries()
}
