package xhxwork

import (
	"path/filepath"
	"testing"

	xhbridge "github.com/misakano7545/xiaohuanxiong2api-panel"
)

// 新增身份默认禁用铁律（2026-12-12 审计补缺）：vendor 池 Add/SyncToDir 新号
// 分支此前双缺 AccountAddedHook 调用（脚本从未注入，活树 Pool.Add 仅登记
// byUID），钩子变量存在但无人触发——本测试按 trae routing_default_test 同构
// 锁定：经桥接 Pool.Add 触发钩子后 routing 必须落 false，且既有 true 不得
// 被重放覆盖。
func TestAccountAddedDefaultsRoutingOff(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	ReloadXConfig()

	xhbridge.SetAccountAddedHook(accountAdded)
	p := xhbridge.PoolNew(filepath.Join(dir, "data", "state.json"))

	p.Add(&xhbridge.Auth{Data: xhbridge.AuthData{UID: "u-new"}})
	if RoutingEnabled("u-new") {
		t.Fatal("new account routing must default to false")
	}

	SetRoutingEnabled("u-old", true)
	p.Add(&xhbridge.Auth{Data: xhbridge.AuthData{UID: "u-old"}})
	if !RoutingEnabled("u-old") {
		t.Fatal("existing routing=true must survive account re-add")
	}
}
