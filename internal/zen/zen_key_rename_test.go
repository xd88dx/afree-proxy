package zen

import (
	"sync"
	"testing"
	"time"
)

// 2026-12-13 审计：RenameZenKeyArtifacts 曾持 zenOrgMu 调 SaveZenOrgLocked →
// SaveZenUsage 自己再取 zenOrgMu，面板改 key 必自死锁且 zenOrgMu 永不释放
// （此后每次 429 冷却落盘都跟着挂）。旧形态下本测试挂在 5s 超时上。
func TestRenameZenKeyArtifactsDoesNotDeadlock(t *testing.T) {
	resetZenOrgState(t)
	zenOrgMu.Lock()
	zenOrgData.Orgs[ZenKeyID("k-old")] = "org-1"
	zenOrgData.Failed[ZenKeyID("k-old")] = time.Now().Unix()
	zenOrgMu.Unlock()

	done := make(chan struct{})
	go func() {
		defer close(done)
		RenameZenKeyArtifacts("k-old", "k-new")
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("RenameZenKeyArtifacts 挂死：持 zenOrgMu 调 SaveZenUsage 自死锁")
	}

	// org 缓存与负缓存按 ZenKeyID 迁移（旧实现按明文查表恒不命中），旧键不残留。
	zenOrgMu.Lock()
	defer zenOrgMu.Unlock()
	if got := zenOrgData.Orgs[ZenKeyID("k-new")]; got != "org-1" {
		t.Errorf("org 未迁移到新 key：got %q", got)
	}
	if _, ok := zenOrgData.Orgs[ZenKeyID("k-old")]; ok {
		t.Error("旧 key 的 org 缓存未清除")
	}
	if _, ok := zenOrgData.Failed[ZenKeyID("k-new")]; !ok {
		t.Error("负缓存未迁移到新 key")
	}
	if _, ok := zenOrgData.Failed[ZenKeyID("k-old")]; ok {
		t.Error("旧 key 的负缓存未清除")
	}
}

// 2026-12-13 审计：SaveZenUsage 旧形态是「持 zenStateWriteMu 再取 zenSessMu」，而
// SaveZenSessionsLocked 的调用方持 zenSessMu 再取 zenStateWriteMu——ABBA，429
// 冷却落盘 × 会话绑定/GC 并发可互锁。现为 zenStateWriteMu 最内层、三段快照互不嵌套。
func TestSaveZenUsageAndSessionsNoLockOrderInversion(t *testing.T) {
	resetZenOrgState(t)
	zenSessSaveBlocked = false
	t.Cleanup(func() { zenSessSaveBlocked = false })

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			SaveZenUsage()
		}
	}()
	go func() {
		defer wg.Done()
		defer close(stop)
		for i := 0; i < 300; i++ {
			zenSessMu.Lock()
			SaveZenSessionsLocked()
			zenSessMu.Unlock()
		}
	}()
	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(15 * time.Second):
		t.Fatal("SaveZenUsage × SaveZenSessionsLocked 互锁")
	}
}
