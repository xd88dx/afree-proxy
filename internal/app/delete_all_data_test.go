package app

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"afree-proxy/internal/cline"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/other"
	"afree-proxy/internal/platform"
)

// 删全部数据的平台覆盖（2026-12-03 P4-2 守卫）。
//
// 登记表：平台 kind -> 删全部数据响应里的计数字段。新增平台若没接清理，
// 本测试立即失败——「删了没删干净」此前靠人眼核对 admin_data.go 的调用链。
// 顺序语义（先停引擎→删盘→重启）仍由各 clear* 函数内部承担，本表只保证
// 每个平台确实被调用。
var deleteAllDataFields = map[string]string{
	platform.KindCline:     "clineAccounts",
	platform.KindZen:       "opencodeKeys",
	platform.KindOther:     "otherKeys",
	platform.KindFreepi:    "freepiKeys",
	platform.KindWorkBuddy: "workbuddyAccounts",
	platform.KindTraework:  "traeworkAccounts",
	platform.KindXhxwork:   "xhxworkAccounts",
	platform.KindLoomy:     "loomyAccounts",
}

// TestDeleteAllDataCoversEveryPlatform 每个注册平台都必须在删除响应里有
// 计数段；并实际跑一次空态删除，确认响应结构完整。
func TestDeleteAllDataCoversEveryPlatform(t *testing.T) {
	for _, kind := range platformRegistry.Kinds() {
		if kind == platform.KindOther || len(kind) > len(platform.KindOther) && kind[:len(platform.KindOther)+1] == platform.KindOther+":" {
			continue // other 子平台数据归父段 otherKeys
		}
		if _, ok := deleteAllDataFields[kind]; !ok {
			t.Errorf("platform %q is registered but has no delete-all-data entry (silent residue otherwise)", kind)
		}
	}
	for kind, field := range deleteAllDataFields {
		if platformRegistry.Lookup(kind) == nil {
			t.Errorf("deleteAllDataFields has entry %q but the platform is not registered", kind)
		}
		found := false
		for _, v := range deleteAllDataFields {
			if v == field {
				found = true
			}
		}
		if !found {
			t.Errorf("deleteAllDataFields[%q] = %q is unreachable", kind, field)
		}
	}

	// 空态实跑：所有计数字段必须存在（值可为 0）。
	tmp := testDataDir(t)
	t.Setenv("DATA_DIR", tmp)
	savedPool := cline.RawPool()
	cline.SetPool(nil)
	t.Cleanup(func() { cline.SetPool(savedPool) })
	prevOther, prevOtherPath := other.Get(), other.ConfigPath
	t.Cleanup(func() { other.Set(prevOther); other.ConfigPath = prevOtherPath })
	other.ConfigPath = tmp + "/other-config.json"
	prevFreepi, prevFreepiPath := freepi.Get(), freepi.ConfigPath
	t.Cleanup(func() { freepi.Set(prevFreepi); freepi.ConfigPath = prevFreepiPath })
	freepi.ConfigPath = tmp + "/freepi-config.json"

	rr := httptest.NewRecorder()
	handleAdminDeleteAllData(rr, httptest.NewRequest("POST", "/admin/api/data/delete-all", nil))
	if rr.Code != 200 {
		t.Fatalf("delete-all status = %d: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("parse response: %v", err)
	}
	for _, field := range deleteAllDataFields {
		if _, ok := resp.Data[field]; !ok {
			t.Errorf("delete-all response missing field %q", field)
		}
	}
}
