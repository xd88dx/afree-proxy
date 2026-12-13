package other

import (
	"path/filepath"
	"sync"
	"testing"
)

// 2026-12-13 审计：save() 此前只浅拷贝 Platform、释放读锁后才 Marshal，
// SelectedModels 则锁内取 map 引用、解锁后再查——两者都会与写锁下 SetFetched
// 的 delete / 勾选切换并发读写共享 map（Go 的 concurrent map read/write 是不可
// 恢复的 fatal）。-race 下旧形态必然报 DATA RACE。
func TestSetFetchedConcurrentWithSave(t *testing.T) {
	oldCfg, oldPath := cfg, ConfigPath
	t.Cleanup(func() {
		mu.Lock()
		cfg = oldCfg
		mu.Unlock()
		ConfigPath = oldPath
	})
	ConfigPath = filepath.Join(t.TempDir(), "other-config.json")
	mu.Lock()
	cfg = &Config{Platforms: []Platform{{
		Slug:   "race",
		Prefix: "racep",
		Models: ModelState{
			Fetched:  []Model{{ID: "gone"}},
			Selected: map[string]bool{"gone": true}, // 已下线的勾选：SetFetched 会 delete
		},
	}}}
	live := &cfg.Platforms[0]
	mu.Unlock()
	fresh := []Model{{ID: "keep"}}

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 300; i++ {
			mu.Lock()
			live.Models.Selected["gone"] = true // 每轮都制造一次 map 写
			SetFetched(live, fresh)
			mu.Unlock()
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 300; i++ {
			save()
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 300; i++ {
			SelectedModels(live)
		}
	}()
	close(start)
	wg.Wait()
}
