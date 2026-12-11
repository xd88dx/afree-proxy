package app

// keypool_adapters.go —— 三个 key 池平台接入 internal/keypool 的适配器
// （2026-12-03 P3-1）。
//
// 每个适配器只做三件事：取当前配置快照 → 在深拷贝上执行通用 Mutator →
// 原子替换。索引边界、错误文案、删除清理纪律由 keypool 包统一。

import (
	"sync"

	"afree-proxy/internal/exitpool"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/keypool"
	"afree-proxy/internal/other"
)

// keypoolMutateMu 三适配器 Mutate 的进程内互斥（2026-12-11 审计 V5）：
// 快照→克隆→改→整体替换全程不持域锁，并发编辑会丢失更新。域包暂无
// 原子 Mutate 入口（zen 侧仅有 sync 写接口先例），在适配层收口为一把
// 互斥锁覆盖三平台 Mutate 全程；面板写操作低频，粗粒度可接受。
var keypoolMutateMu sync.Mutex

// ---------- OpenCode / zen ----------

type zenKeyPool struct{}

func (zenKeyPool) Mutate(_ string, fn func(keypool.Mutator) error) error {
	keypoolMutateMu.Lock()
	defer keypoolMutateMu.Unlock()
	cfg := getZenConfig()
	next := *cfg
	next.Keys = append([]string(nil), cfg.Keys...)
	next.KeyRoutingEnabled = cloneMap(cfg.KeyRoutingEnabled)
	next.KeyBindings = cloneMap(cfg.KeyBindings)
	next.KeyNicknames = cloneMap(cfg.KeyNicknames)
	if err := fn(&zenKeyMutator{cfg: &next}); err != nil {
		return err
	}
	setZenConfig(&next)
	return nil
}

type zenKeyMutator struct{ cfg *ZenConfigData }

func (m *zenKeyMutator) key(index int) (string, error) {
	if index < 0 || index >= len(m.cfg.Keys) {
		return "", keypool.IndexError()
	}
	return m.cfg.Keys[index], nil
}

func (m *zenKeyMutator) SetRouting(index int, enabled bool) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	if key == "" {
		return &keypool.Error{Status: 400, Msg: "empty key cannot participate in routing"}
	}
	if m.cfg.KeyRoutingEnabled == nil {
		m.cfg.KeyRoutingEnabled = map[string]bool{}
	}
	m.cfg.KeyRoutingEnabled[key] = enabled
	return nil
}

func (m *zenKeyMutator) SetRoutingAll(enabled bool) int {
	if m.cfg.KeyRoutingEnabled == nil {
		m.cfg.KeyRoutingEnabled = map[string]bool{}
	}
	n := 0
	for _, k := range m.cfg.Keys {
		if k == "" {
			continue
		}
		m.cfg.KeyRoutingEnabled[k] = enabled
		n++
	}
	return n
}

func (m *zenKeyMutator) SetBinding(index int, main, backup string) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	if key == "" {
		return &keypool.Error{Status: 400, Msg: "empty key cannot be bound to a proxy"}
	}
	backup = resolveBackupSlot(backup, m.cfg.KeyBindings[key].Backup)
	if err := validateProxyBinding(main, backup); err != nil {
		return &keypool.Error{Status: 400, Msg: err.Error()}
	}
	if m.cfg.KeyBindings == nil {
		m.cfg.KeyBindings = map[string]exitpool.Binding{}
	}
	if main == "" && backup == "" {
		delete(m.cfg.KeyBindings, key)
	} else {
		m.cfg.KeyBindings[key] = exitpool.Binding{Main: main, Backup: backup}
	}
	return nil
}

func (m *zenKeyMutator) ClearBindings() int {
	n := len(m.cfg.KeyBindings)
	m.cfg.KeyBindings = map[string]exitpool.Binding{}
	return n
}

func (m *zenKeyMutator) RemoveKey(index int) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(m.cfg.Keys)-1)
	keys = append(keys, m.cfg.Keys[:index]...)
	keys = append(keys, m.cfg.Keys[index+1:]...)
	m.cfg.Keys = keys
	delete(m.cfg.KeyRoutingEnabled, key)
	delete(m.cfg.KeyBindings, key)
	delete(m.cfg.KeyNicknames, key)
	return nil
}

func (m *zenKeyMutator) Keys() []string {
	return append([]string(nil), m.cfg.Keys...)
}

func (m *zenKeyMutator) SetKeyOrder(keys []string) {
	m.cfg.Keys = append([]string(nil), keys...)
}

// ---------- Other 子平台 ----------

type otherKeyPool struct{}

func (otherKeyPool) Mutate(slug string, fn func(keypool.Mutator) error) error {
	keypoolMutateMu.Lock()
	defer keypoolMutateMu.Unlock()
	cur := otherPlatformAdmin(slug)
	if cur == nil {
		return keypool.ErrPlatformNotFound(slug)
	}
	next := other.ClonePlatform(cur)
	if err := fn(&otherKeyMutator{p: next}); err != nil {
		return err
	}
	otherReplacePlatform(next)
	return nil
}

type otherKeyMutator struct{ p *other.Platform }

func (m *otherKeyMutator) key(index int) (string, error) {
	if index < 0 || index >= len(m.p.Keys) {
		return "", keypool.IndexError()
	}
	return m.p.Keys[index], nil
}

func (m *otherKeyMutator) SetRouting(index int, enabled bool) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	if m.p.KeyRoutingEnabled == nil {
		m.p.KeyRoutingEnabled = map[string]bool{}
	}
	m.p.KeyRoutingEnabled[key] = enabled
	return nil
}

func (m *otherKeyMutator) SetRoutingAll(enabled bool) int {
	if m.p.KeyRoutingEnabled == nil {
		m.p.KeyRoutingEnabled = map[string]bool{}
	}
	for _, k := range m.p.Keys {
		m.p.KeyRoutingEnabled[k] = enabled
	}
	return len(m.p.Keys)
}

func (m *otherKeyMutator) SetBinding(index int, main, backup string) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	backup = resolveBackupSlot(backup, m.p.KeyBindings[key].Backup)
	if err := validateProxyBinding(main, backup); err != nil {
		return &keypool.Error{Status: 400, Msg: err.Error()}
	}
	if m.p.KeyBindings == nil {
		m.p.KeyBindings = map[string]other.Binding{}
	}
	if main == "" && backup == "" {
		delete(m.p.KeyBindings, key)
	} else {
		m.p.KeyBindings[key] = other.Binding{Main: main, Backup: backup}
	}
	return nil
}

func (m *otherKeyMutator) ClearBindings() int {
	n := len(m.p.KeyBindings)
	m.p.KeyBindings = map[string]other.Binding{}
	return n
}

func (m *otherKeyMutator) RemoveKey(index int) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	m.p.Keys = append(m.p.Keys[:index], m.p.Keys[index+1:]...)
	delete(m.p.KeyRoutingEnabled, key)
	delete(m.p.KeyBindings, key)
	delete(m.p.KeyNicknames, key)
	return nil
}

func (m *otherKeyMutator) Keys() []string {
	return append([]string(nil), m.p.Keys...)
}

func (m *otherKeyMutator) SetKeyOrder(keys []string) {
	m.p.Keys = append([]string(nil), keys...)
}

// ---------- FreePI ----------

type freepiKeyPool struct{}

func (freepiKeyPool) Mutate(_ string, fn func(keypool.Mutator) error) error {
	keypoolMutateMu.Lock()
	defer keypoolMutateMu.Unlock()
	cur := freepi.Get()
	next := freepi.CloneConfig(cur)
	if err := fn(&freepiKeyMutator{c: next}); err != nil {
		return err
	}
	freepi.Set(next)
	return nil
}

type freepiKeyMutator struct{ c *freepi.Config }

func (m *freepiKeyMutator) key(index int) (string, error) {
	if index < 0 || index >= len(m.c.Keys) {
		return "", keypool.IndexError()
	}
	return m.c.Keys[index], nil
}

func (m *freepiKeyMutator) SetRouting(index int, enabled bool) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	if m.c.KeyRoutingEnabled == nil {
		m.c.KeyRoutingEnabled = map[string]bool{}
	}
	m.c.KeyRoutingEnabled[key] = enabled
	return nil
}

func (m *freepiKeyMutator) SetRoutingAll(enabled bool) int {
	if m.c.KeyRoutingEnabled == nil {
		m.c.KeyRoutingEnabled = map[string]bool{}
	}
	for _, k := range m.c.Keys {
		m.c.KeyRoutingEnabled[k] = enabled
	}
	return len(m.c.Keys)
}

func (m *freepiKeyMutator) SetBinding(index int, main, backup string) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	backup = resolveBackupSlot(backup, m.c.KeyBindings[key].Backup)
	if err := validateProxyBinding(main, backup); err != nil {
		return &keypool.Error{Status: 400, Msg: err.Error()}
	}
	if m.c.KeyBindings == nil {
		m.c.KeyBindings = map[string]freepi.Binding{}
	}
	if main == "" && backup == "" {
		delete(m.c.KeyBindings, key)
	} else {
		m.c.KeyBindings[key] = freepi.Binding{Main: main, Backup: backup}
	}
	return nil
}

func (m *freepiKeyMutator) ClearBindings() int {
	n := len(m.c.KeyBindings)
	m.c.KeyBindings = map[string]freepi.Binding{}
	return n
}

func (m *freepiKeyMutator) RemoveKey(index int) error {
	key, err := m.key(index)
	if err != nil {
		return err
	}
	m.c.Keys = append(m.c.Keys[:index], m.c.Keys[index+1:]...)
	delete(m.c.KeyRoutingEnabled, key)
	delete(m.c.KeyBindings, key)
	delete(m.c.KeyNicknames, key)
	return nil
}

func (m *freepiKeyMutator) Keys() []string {
	return append([]string(nil), m.c.Keys...)
}

func (m *freepiKeyMutator) SetKeyOrder(keys []string) {
	m.c.Keys = append([]string(nil), keys...)
}

// cloneMap 泛型浅拷贝（nil 保持 nil，避免把 nil 写成空表）。
func cloneMap[K comparable, V any](m map[K]V) map[K]V {
	if m == nil {
		return nil
	}
	out := make(map[K]V, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// keyPool 三平台的 Pool 单例（无状态）。
var (
	zenKeyPoolImpl    keypool.Pool = zenKeyPool{}
	otherKeyPoolImpl  keypool.Pool = otherKeyPool{}
	freepiKeyPoolImpl keypool.Pool = freepiKeyPool{}
)
