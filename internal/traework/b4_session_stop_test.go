package traework

import (
	"os"
	"path/filepath"
	"testing"

	twbridge "traework2api"
)

// B4：Stop 必须停掉会话 Router（此前 sess 只存局部变量，Stop 从不关闭，
// 每次 Stop→Start 泄漏一个 gcLoop）。此处经真实 Start/Stop 周期验证：
// Start 后子系统 Sess 非 nil，Stop 后 Current 为 nil 且再次 Start 可正常
// 构造新 Router（无 panic、无重复 Stop）。
func TestTraeworkStopClosesSessionRouter(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	dir := filepath.Join(os.Getenv("DATA_DIR"), "traework")
	if err := os.MkdirAll(filepath.Join(dir, "auths"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub, err := Start()
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if sub == nil || sub.Sess == nil {
		t.Fatalf("Start 后 Sess 应非 nil: %+v", sub)
	}
	Stop()
	if Current() != nil {
		t.Fatal("Stop 后 Current 应为 nil")
	}
	// 再次 Start 应构造新 Router 且可正常 Stop（防重复关闭 panic）。
	sub2, err := Start()
	if err != nil {
		t.Fatalf("二次 Start: %v", err)
	}
	if sub2 == nil || sub2.Sess == nil {
		t.Fatal("二次 Start 后 Sess 应非 nil")
	}
	Stop()
	// 类型锚点：Sess 字段类型即桥接 Router 别名。
	var _ *twbridge.SessionRouter = sub2.Sess
}
