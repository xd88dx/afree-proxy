package other

// reload.go 绑定段热重载（2026-12-24 主备同步事故修复）：同步脚本把新
// .other-config.json 原子写到备机后调本入口，进程只重读各子平台
// KeyBindings 段、不重启、不中断在途请求、不清冷却/记账等运行态、
// 不回写落盘。文件损坏/非法时不覆盖当前有效配置，返回 error。

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ReloadKeyBindings 只读解析 ConfigPath 文件，按 Slug 把各子平台
// KeyBindings 更新到内存配置副本后整体发布（写时复制 CloneConfig +
// mu 内换指针；不走 Set——Set 会落盘并 PrunePlatformUsage/rebuildSem，
// 热重载都不需要）。文件没有的子平台不动，内存没有的不新增。
// 返回更新的子平台数。
func ReloadKeyBindings() (int, error) {
	if ConfigPath == "" {
		return 0, fmt.Errorf("other: config path not set")
	}
	data, err := os.ReadFile(ConfigPath)
	if err != nil {
		return 0, fmt.Errorf("other: reload bindings read: %w", err)
	}
	var disk struct {
		Platforms []struct {
			Slug        string             `json:"slug"`
			KeyBindings map[string]Binding `json:"keyBindings"`
		} `json:"platforms"`
	}
	if err := json.Unmarshal(data, &disk); err != nil {
		return 0, fmt.Errorf("other: reload bindings parse: %w", err)
	}
	bySlug := make(map[string]map[string]Binding, len(disk.Platforms))
	for _, p := range disk.Platforms {
		if strings.TrimSpace(p.Slug) == "" {
			return 0, fmt.Errorf("other: reload bindings: platform with empty slug")
		}
		bindings := make(map[string]Binding, len(p.KeyBindings))
		for k, b := range p.KeyBindings {
			if strings.TrimSpace(k) == "" {
				return 0, fmt.Errorf("other: reload bindings: empty key in platform %q keyBindings", p.Slug)
			}
			bindings[k] = Binding{Main: strings.TrimSpace(b.Main), Backup: strings.TrimSpace(b.Backup)}
		}
		bySlug[p.Slug] = bindings
	}
	next := CloneConfig(Get())
	updated := 0
	for i := range next.Platforms {
		if bindings, ok := bySlug[next.Platforms[i].Slug]; ok {
			next.Platforms[i].KeyBindings = bindings
			updated++
		}
	}
	mu.Lock()
	cfg = next
	mu.Unlock()
	return updated, nil
}
