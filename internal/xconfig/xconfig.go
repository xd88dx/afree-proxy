package xconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"afree-proxy/internal/kit"
)

// xconfig —— 平台意志文件机（2026-12-06 抽象重构 B3）：misakano 三平台的
// 顶层 -config.json（useProxies/routing/bindings/平台特有字段）的 latch/旧落点
// 迁移/顶层旧线归档钩子/落盘格式，此前三份逐字级同构各写一遍，收敛一处。
// 平台差异全部经构造参数表达：
//   - pathFn：顶层意志文件路径（kit.ResolveDataPath("<平台>-config.json")）；
//   - legacyFn：旧子目录落点（MigrateDataFile 一次性搬迁；无则不迁）；
//   - preMigrate：迁移前钩子（traework 顶层旧 TraeWork 线残留归档
//     .bak-traeline，现役数据优先——测试锁定 config_migrate_test.go）。
//
// 并发与锁序：Store.mu 只护本机内存态；域包在 Mutate/Use 外先完成的池快照
// 保持原锁序（SetRoutingAll 先池快照再进机——vendor 选号持 p.mu 回调
// RoutingAllowed 抢本锁，反向会构成 ABBA 环，2026-12-02 审计修复）。
// 落盘格式与原实现逐字节一致（MarshalIndent 两空格 + 目录 0o700 + 文件 0o600）。

// Store 单个平台的意志文件机。零值不可用，经 New 构造。
type Store[T any] struct {
	mu       sync.Mutex
	loaded   bool
	cfg      T
	pathFn   func() string
	legacyFn func() string
	preMig   func(newPath string)
}

// New 构造意志文件机。legacyFn 为 nil 时不做旧落点迁移；preMigrate 可 nil。
func New[T any](pathFn, legacyFn func() string, preMigrate func(newPath string)) *Store[T] {
	return &Store[T]{pathFn: pathFn, legacyFn: legacyFn, preMig: preMigrate}
}

// Reload 丢弃内存缓存，下次读取从落盘的意志文件重建。备份导入直接写 xconfig
// 后必须调用：latch 不重置会让内存保留导入前的 routing（表现为 routable=0、
// 目录被隐藏）。
func (s *Store[T]) Reload() {
	s.mu.Lock()
	s.loaded = false
	var zero T
	s.cfg = zero
	s.mu.Unlock()
}

// Use 持锁执行只读回调（先 latch 载入）。map 字段引用不得逃逸出回调——
// 并发 Mutate 会原位改写 map，逃逸引用存在数据竞态。
func (s *Store[T]) Use(fn func(*T)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadLocked()
	fn(&s.cfg)
}

// Mutate 持锁载入后执行 fn 并落盘（写路径）。
func (s *Store[T]) Mutate(fn func(*T)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadLocked()
	fn(&s.cfg)
	s.saveLocked()
}

// Path 意志文件当前路径（备份/清理共用，单一事实源）。
func (s *Store[T]) Path() string { return s.pathFn() }

// loadLocked latch 载入：旧子目录迁移（可选 preMigrate 钩子）后读文件。
// 文件不存在/解析失败 = 全零结构（与原实现同口径，不报错）。
func (s *Store[T]) loadLocked() {
	if s.loaded {
		return
	}
	s.loaded = true
	path := s.pathFn()
	if s.legacyFn != nil {
		if s.preMig != nil {
			s.preMig(path)
		}
		kit.MigrateDataFile(s.legacyFn(), path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	_ = json.Unmarshal(raw, &s.cfg)
}

// saveLocked 落盘（调用方持锁）：与原 save*ConfigLocked 逐字节同格式。
func (s *Store[T]) saveLocked() {
	raw, _ := json.MarshalIndent(&s.cfg, "", "  ")
	_ = os.MkdirAll(filepath.Dir(s.pathFn()), 0o700)
	_ = os.WriteFile(s.pathFn(), raw, 0o600)
}
