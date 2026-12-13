package kit

// 原子写文件（2026-11-17 结构重构 P3b 从 app/global_config.go 迁入）：跨包
// 通用落盘原语——各平台/代理域配置与状态文件的 tmp+rename 原子写共用。

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// atomicWriteMu 按路径互斥：固定临时名在两类场景下都会出事——同路径并发写
// 时第二个 rename 会 Access denied（Windows），或者 temp 与 rename 之间另一
// 写者已换名（生产实证 zen-state.json 两次 rename 失败）；即便临时名唯一，
// Windows 上并发 rename 覆盖同一目标也会 Access denied。按路径加互斥锁后两
// 者都消除。
var atomicWriteMu sync.Map // path -> *sync.Mutex

// AtomicWriteFile 原子写:先写临时文件再 rename,崩溃中途写入不会截断原文件。
// 临时文件每调用唯一命名，配合上面的按路径互斥，同路径并发写安全。
// AtomicWriteFileErr 同 AtomicWriteFile 但把错误返回给调用方（2026-12-13
// P2-f）：此前三处错误点只打日志，调用方无法感知失败。而 DirtyFlusher 的
// 脏位先清、FlushHealth 脏位先清都建立在“写完即成功”的假设上——写失败
// 时无从恢复。需要感知失败的调用方走本函数；其余沿用只打日志的口径。
// 写后 Sync 再 Close、rename 后尽力 sync 父目录：进程崩溃不丢、整机断电
// 时已 rename 的新文件也不丢内容（sync 失败仍返回错误供上层决定）。
func AtomicWriteFileErr(path string, data []byte) error {
	m, _ := atomicWriteMu.LoadOrStore(path, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()
	dir, base := filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	f, err := os.CreateTemp(dir, base+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp for %s: %w", path, err)
	}
	tmp := f.Name()
	cleanup := func() { _ = os.Remove(tmp) }
	if _, err = f.Write(data); err != nil {
		_ = f.Close()
		cleanup()
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		cleanup()
		return fmt.Errorf("sync %s: %w", tmp, err)
	}
	if err = f.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close %s: %w", tmp, err)
	}
	if err = os.Rename(tmp, path); err != nil {
		cleanup()
		return fmt.Errorf("rename to %s: %w", path, err)
	}
	// rename 后尽力 sync 父目录（目录项落盘）：Windows 打开目录句柄后 Sync
	// 必 Access denied（打开并不失败、Sync 报错——2026-12-14 实测本机全量
	// 测试日志被刷爆），Windows 上目录项由 OS 同步落盘、数据文件本身已 Sync，
	// 故该步在 Windows 上直接跳过（runtime.GOOS），Linux/Docker 生产仍 sync。
	if runtime.GOOS != "windows" {
		if d, err := os.Open(dir); err == nil {
			if err := d.Sync(); err != nil {
				log.Printf("sync dir %s: %v", dir, err)
			}
			_ = d.Close()
		}
	}
	return nil
}

func AtomicWriteFile(path string, data []byte) {
	if err := AtomicWriteFileErr(path, data); err != nil {
		log.Printf("write %s: %v", path, err)
	}
}
