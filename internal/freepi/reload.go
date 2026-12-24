package freepi

// reload.go 绑定段热重载（2026-12-24 主备同步事故修复）：同步脚本把新
// freepi-config.json 原子写到备机后调本入口，进程只重读 KeyBindings 段、
// 不重启、不中断在途请求（读侧持旧配置快照完成）、不清冷却/记账/粘性等
// 运行态、不回写落盘。文件损坏/非法时不覆盖当前有效配置，返回 error。

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ReloadKeyBindings 只读解析 ConfigPath 文件，校验后把 KeyBindings 段
// 发布到内存配置（写时复制：CloneConfig 副本只替换绑定段，mu 内换指针；
// 不走 Set——Set 会落盘并 PruneUsage/rebuildSem，热重载都不需要）。
// 返回发布后的绑定条数。
func ReloadKeyBindings() (int, error) {
	if ConfigPath == "" {
		return 0, fmt.Errorf("freepi: config path not set")
	}
	data, err := os.ReadFile(ConfigPath)
	if err != nil {
		return 0, fmt.Errorf("freepi: reload bindings read: %w", err)
	}
	var disk struct {
		KeyBindings map[string]Binding `json:"keyBindings"`
	}
	if err := json.Unmarshal(data, &disk); err != nil {
		return 0, fmt.Errorf("freepi: reload bindings parse: %w", err)
	}
	bindings := make(map[string]Binding, len(disk.KeyBindings))
	for k, b := range disk.KeyBindings {
		if strings.TrimSpace(k) == "" {
			return 0, fmt.Errorf("freepi: reload bindings: empty key in keyBindings")
		}
		bindings[k] = Binding{Main: strings.TrimSpace(b.Main), Backup: strings.TrimSpace(b.Backup)}
	}
	next := CloneConfig(Get())
	next.KeyBindings = bindings
	mu.Lock()
	cfg = next
	mu.Unlock()
	return len(bindings), nil
}
