package kit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// 同路径并发原子写：每写者整文件落盘、最终文件必须是某一写者的完整 payload，
// 且不留临时文件残留。（2026-12-14 审计：本用例原在 internal/app 下以全局
// log 重定向捕获断言——shuffle 下同包其他用例的后台 goroutine 日志会串扰，
// 误报 FAIL。迁至 kit 包内只测原子写本身，不再碰全局日志状态。）
func TestAtomicWriteFileConcurrentWriters(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	const n = 64
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := AtomicWriteFileErr(path, []byte(fmt.Sprintf(`{"w":%d}`, i))); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent atomic write: %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read final file: %v", err)
	}
	s := string(raw)
	if !strings.HasPrefix(s, `{"w":`) || !strings.HasSuffix(s, "}") {
		t.Fatalf("final file must be exactly one writer's payload, got %q", s)
	}

	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, e := range ents {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Fatalf("leftover temp file: %s", e.Name())
		}
	}
}
