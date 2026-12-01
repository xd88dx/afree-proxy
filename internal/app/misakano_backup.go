package app

// misakano_backup.go —— misakano 面板族三平台（traework/xhxwork/loomy）的
// 备份导出/导入辅助（2026-11-30 平台基线变更）。
//
// 三层口径与 wb/trae 旧线一致：
//   - config：引擎 config.json 原文（平台自身运行配置）；
//   - xconfig：平台意志文件（tw-config/xhx-config/loomy-config.json，
//     useProxies/routing 段）；
//   - accounts：auths/ 凭据文件名 → 原文。
//
// 导入护栏 KeepEnabled["traework"/"xhxwork"/"loomy"]：不勾选 = 凭据恢复后
// routing 全部显式落 false（新增身份默认禁用铁律的备份侧对偶——与 trae/wb
// 同语义）；勾选 = 意志文件原样回放。

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"afree-proxy/internal/backup"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// misakanoConfigSnapshot 读文件原文（缺失返回 nil，JSON omit）。
func misakanoConfigSnapshot(path string) json.RawMessage {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return json.RawMessage(raw)
}

// misakanoAuthsSnapshot 平台 auths/ 目录的凭据快照。
func misakanoAuthsSnapshot(dataDir, platform string) map[string]json.RawMessage {
	entries, err := os.ReadDir(filepath.Join(dataDir, "auths"))
	if err != nil {
		return nil
	}
	out := map[string]json.RawMessage{}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dataDir, "auths", e.Name()))
		if err != nil {
			continue
		}
		out[e.Name()] = json.RawMessage(raw)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// 平台意志文件路径走域包导出（XConfigPath，单一事实源——此前本文件自拼
// traework-config.json 与域包实际 tw-config.json 漂移，导入永不生效，
// 2026-12-02 审计修复）。
func traeworkXConfigPath() string { return traework.XConfigPath() }
func xhxworkXConfigPath() string  { return xhxwork.XConfigPath() }
func loomyXConfigPath() string    { return loomy.XConfigPath() }

// exportMisakano 三平台配置态快照填进 ConfigBackup（导出段调用）：引擎
// config.json 原文、auths/ 凭据、意志文件（KeepEnabled 不影响导出，导入侧
// 才按勾选决定回放）。
func exportMisakano(cb *backup.ConfigBackup) {
	cb.TraeworkConfig = misakanoConfigSnapshot(filepath.Join(traework.DataDir(), "config.json"))
	cb.TraeworkXConfig = misakanoConfigSnapshot(traeworkXConfigPath())
	cb.TraeworkAccounts = misakanoAuthsSnapshot(traework.DataDir(), "traework")
	cb.XhxworkConfig = misakanoConfigSnapshot(filepath.Join(xhxwork.DataDir(), "config.json"))
	cb.XhxworkXConfig = misakanoConfigSnapshot(xhxworkXConfigPath())
	cb.XhxworkAccounts = misakanoAuthsSnapshot(xhxwork.DataDir(), "xhxwork")
	cb.LoomyConfig = misakanoConfigSnapshot(filepath.Join(loomy.DataDir(), "config.json"))
	cb.LoomyXConfig = misakanoConfigSnapshot(loomyXConfigPath())
	cb.LoomyAccounts = misakanoAuthsSnapshot(loomy.DataDir(), "loomy")
}

// importMisakanoAccounts 三平台账号/配置恢复。返回触达的平台数。
func importMisakanoAccounts(cb *backup.ConfigBackup, imported map[string]int) int {
	touched := 0
	type plat struct {
		cfg      json.RawMessage
		xcfg     json.RawMessage
		accounts map[string]json.RawMessage
		dataDir  string
		xPath    string
		key      string
	}
	plats := []plat{
		{cb.TraeworkConfig, cb.TraeworkXConfig, cb.TraeworkAccounts, traework.DataDir(), traeworkXConfigPath(), "traework"},
		{cb.XhxworkConfig, cb.XhxworkXConfig, cb.XhxworkAccounts, xhxwork.DataDir(), xhxworkXConfigPath(), "xhxwork"},
		{cb.LoomyConfig, cb.LoomyXConfig, cb.LoomyAccounts, loomy.DataDir(), loomyXConfigPath(), "loomy"},
	}
	for _, p := range plats {
		n := 0
		if len(p.cfg) > 0 {
			if err := os.WriteFile(filepath.Join(p.dataDir, "config.json"), p.cfg, 0o600); err == nil {
				n++
			}
		}
		if len(p.accounts) > 0 {
			auths := filepath.Join(p.dataDir, "auths")
			_ = os.MkdirAll(auths, 0o700)
			for name, raw := range p.accounts {
				if err := os.WriteFile(filepath.Join(auths, name), raw, 0o600); err == nil {
					n++
				}
			}
		}
		if len(p.xcfg) > 0 && cb.KeepEnabled[p.key] {
			if err := os.WriteFile(p.xPath, p.xcfg, 0o600); err == nil {
				n++
			}
		}
		if n > 0 {
			touched++
			imported[p.key+"Accounts"] = n
		}
	}
	// 三平台引擎按文件状态自重建（装配惰性），这里只需提示：存量子系统的
	// 内存池不自动吸收新凭据——首次部署导入场景进程重启后生效（wb 同语义）。
	if touched > 0 {
		log.Printf("  config import: misakano accounts restored on-disk (engines pick up on restart)")
	}
	return touched
}
