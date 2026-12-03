package traework

import (
	"path/filepath"
	"testing"

	twbridge "traework2api"
)

// 新增身份默认禁用铁律（与 wb 一致）：池 Add 触发 AccountAddedHook 后
// routing 必须落 false；已存在的用户设置（true）不得被重启重放覆盖。
func TestAccountAddedDefaultsRoutingOff(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	twCfg = twConfigData{}
	twCfgLoaded = false

	twbridge.SetAccountAddedHook(accountAdded)
	p := twbridge.PoolNew(filepath.Join(dir, "data", "state.json"))

	p.Add(&twbridge.Auth{UID: "u-new"})
	if RoutingEnabled("u-new") {
		t.Fatal("new account routing must default to false")
	}

	SetRoutingEnabled("u-old", true)
	p.Add(&twbridge.Auth{UID: "u-old"})
	if !RoutingEnabled("u-old") {
		t.Fatal("existing routing=true must survive account re-add")
	}
}
