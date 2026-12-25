package app

// misakano_backup.go —— misakano 面板族三平台（traework/xhxwork/loomy）的
// 备份导出/导入辅助（2026-11-30 平台基线变更）。
//
// 三层口径与 wb/trae 旧线一致：
//   - config：引擎 config.json 原文（平台自身运行配置）；
//   - xconfig：平台意志文件（trae-config/xhx-config/loomy-config.json，
//     useProxies/routing 段）；
//   - accounts：auths/ 凭据文件名 → 原文；
//   - state：引擎 state.json（额度/冷却/签到等账号事实）与 usage.jsonl
//     （token 记账/最近使用；本机统计，仅在“导入统计”勾选时回放）。
//
// 导入护栏 KeepEnabled["traework"/"xhxwork"/"loomy"]：不勾选 = 凭据恢复后
// routing 全部显式落 false（新增身份默认禁用铁律的备份侧对偶——与 trae/wb
// 同语义）；勾选 = 意志文件原样回放。

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"

	"afree-proxy/internal/backup"
	"afree-proxy/internal/codearts"
	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

// resetMisakanoRoutingForImport 按导入 auth 文件名逐个显式落 false 并清
// bindings（保留 useProxies/maxOnly）：KeepEnabled=false 时的默认禁用护栏
// （2026-12-12 审计 P1-8）。此前复用 ResetRoutingForDataDelete 的清表语义——
// 缺项=参与路由，导入账号重启后会直接进选号，护栏形同虚设。引擎在导入前
// 已 Stop，此处只落盘意志文件，随后统一 Start。
func resetMisakanoRoutingForImport(kind string, accounts map[string]json.RawMessage) {
	ids := make([]string, 0, len(accounts))
	for name := range accounts {
		base := filepath.Base(name)
		if base != name || !strings.HasSuffix(base, ".json") {
			continue
		}
		ids = append(ids, strings.TrimSuffix(base, ".json"))
	}
	switch kind {
	case "traework":
		traework.DisableAllRoutingForImport(ids)
	case "xhxwork":
		xhxwork.DisableAllRoutingForImport(ids)
	case "loomy":
		loomy.DisableAllRoutingForImport(ids)
	case "codearts":
		for i, id := range ids {
			ids[i] = strings.TrimPrefix(id, "codearts-")
		}
		codearts.DisableAllRoutingForImport(ids)
	}
}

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
// traework-config.json（旧名）与现行 trae/xhx/loomy-config.json 漂移，导入永不生效，
// 2026-12-02 审计修复）。
func traeworkXConfigPath() string { return traework.XConfigPath() }
func xhxworkXConfigPath() string  { return xhxwork.XConfigPath() }
func loomyXConfigPath() string    { return loomy.XConfigPath() }
func codeartsXConfigPath() string { return codearts.XConfigPath() }

func traeworkStatePath() string { return filepath.Join(traework.DataDir(), "data", "state.json") }
func xhxworkStatePath() string  { return filepath.Join(xhxwork.DataDir(), "data", "state.json") }
func loomyStatePath() string    { return filepath.Join(loomy.DataDir(), "state.json") }
func codeartsStatePath() string { return filepath.Join(codearts.DataDir(), "data", "state.json") }

func traeworkUsagePath() string { return filepath.Join(traework.DataDir(), "usage.jsonl") }
func xhxworkUsagePath() string  { return filepath.Join(xhxwork.DataDir(), "usage.jsonl") }
func loomyUsagePath() string    { return filepath.Join(loomy.DataDir(), "usage.jsonl") }
func codeartsUsagePath() string { return filepath.Join(codearts.DataDir(), "data", "history.jsonl") }

// misakanoStateSnapshot 引擎运行态：state.json（账号事实）+ usage.jsonl（统计）。
func misakanoStateSnapshot(statePath, usagePath string) *backup.MisakanoStateBackup {
	out := &backup.MisakanoStateBackup{}
	if raw, err := os.ReadFile(statePath); err == nil && len(raw) > 0 {
		out.State = json.RawMessage(raw)
	}
	if raw, err := os.ReadFile(usagePath); err == nil && len(raw) > 0 {
		out.Usage = string(raw)
	}
	if out.State == nil && out.Usage == "" {
		return nil
	}
	return out
}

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
	cb.CodeartsConfig = misakanoConfigSnapshot(filepath.Join(codearts.DataDir(), "config.json"))
	cb.CodeartsXConfig = misakanoConfigSnapshot(codeartsXConfigPath())
	cb.CodeartsAccounts = misakanoAuthsSnapshot(codearts.DataDir(), "codearts")
	tw := misakanoStateSnapshot(traeworkStatePath(), traeworkUsagePath())
	xh := misakanoStateSnapshot(xhxworkStatePath(), xhxworkUsagePath())
	lm := misakanoStateSnapshot(loomyStatePath(), loomyUsagePath())
	ca := misakanoStateSnapshot(codeartsStatePath(), codeartsUsagePath())
	if tw != nil || xh != nil || lm != nil || ca != nil {
		if cb.State == nil {
			cb.State = &backup.StateBackup{}
		}
		cb.State.Traework, cb.State.Xhxwork, cb.State.Loomy, cb.State.Codearts = tw, xh, lm, ca
	}
}

// importMisakanoAccounts 三平台账号/配置恢复。返回触达的平台数。
func importMisakanoAccounts(cb *backup.ConfigBackup, imported map[string]int, includeStats bool) int {
	touched := 0
	type plat struct {
		cfg       json.RawMessage
		xcfg      json.RawMessage
		accounts  map[string]json.RawMessage
		state     *backup.MisakanoStateBackup
		dataDir   string
		xPath     string
		statePath string
		usagePath string
		key       string
		// reload 丢弃引擎内存里的意志缓存（导入直接写盘，不重置 latch 会让
		// 内存保留导入前的 routing → routable=0、目录被隐藏）。
		reload func()
	}
	plats := []plat{
		{cb.TraeworkConfig, cb.TraeworkXConfig, cb.TraeworkAccounts, nil, traework.DataDir(), traeworkXConfigPath(), traeworkStatePath(), traeworkUsagePath(), "traework", traework.ReloadXConfig},
		{cb.XhxworkConfig, cb.XhxworkXConfig, cb.XhxworkAccounts, nil, xhxwork.DataDir(), xhxworkXConfigPath(), xhxworkStatePath(), xhxworkUsagePath(), "xhxwork", xhxwork.ReloadXConfig},
		{cb.LoomyConfig, cb.LoomyXConfig, cb.LoomyAccounts, nil, loomy.DataDir(), loomyXConfigPath(), loomyStatePath(), loomyUsagePath(), "loomy", loomy.ReloadXConfig},
		{cb.CodeartsConfig, cb.CodeartsXConfig, cb.CodeartsAccounts, nil, codearts.DataDir(), codeartsXConfigPath(), codeartsStatePath(), codeartsUsagePath(), "codearts", codearts.ReloadXConfig},
	}
	if cb.State != nil {
		plats[0].state = cb.State.Traework
		plats[1].state = cb.State.Xhxwork
		plats[2].state = cb.State.Loomy
		plats[3].state = cb.State.Codearts
	}
	// 独享过滤（P1-2）：隐藏平台整台不导入、不停启（见 import_steps.go
	// runImportSteps 注释）。misakano 三平台共用一步，按台在此剔除。
	visiblePlats := plats[:0]
	for _, p := range plats {
		if exclusive.IsHidden(p.key) {
			imported[p.key+"Skipped"] = 1
			log.Printf("  config import: misakano platform %s skipped (exclusive-hidden)", p.key)
			continue
		}
		visiblePlats = append(visiblePlats, p)
	}
	plats = visiblePlats
	if len(plats) == 0 {
		return 0
	}
	// 先停旧引擎再写盘：旧池的 flusher/usage 落盘会把导入的 state/usage
	// 覆盖回去。写完统一重启，新池按导入文件重建（含额度/冷却/用量）。
	// 只停可见台（过滤后 plats）：隐藏台引擎不碰（P1-2）；重启闭包同理。
	for _, p := range plats {
		switch p.key {
		case "traework":
			traework.Stop()
		case "xhxwork":
			xhxwork.Stop()
		case "loomy":
			loomy.Stop()
		case "codearts":
			codearts.Stop()
		}
	}
	defer func() {
		for _, p := range plats {
			switch p.key {
			case "traework":
				if _, err := traework.Start(); err != nil {
					log.Printf("  config import: traework restart failed: %v", err)
				}
			case "xhxwork":
				if _, err := xhxwork.Start(); err != nil {
					log.Printf("  config import: xhxwork restart failed: %v", err)
				}
			case "loomy":
				if _, err := loomy.Start(); err != nil {
					log.Printf("  config import: loomy restart failed: %v", err)
				}
			case "codearts":
				if _, err := codearts.Start(); err != nil {
					log.Printf("  config import: codearts restart failed: %v", err)
				}
			}
		}
		// 新子系统的出站客户端是裸 client，必须重挂动态出口与观测钩子。
		applyPlatformEgress()
	}()
	for _, p := range plats {
		n := 0
		if len(p.cfg) > 0 {
			if err := kit.AtomicWriteFileErr(filepath.Join(p.dataDir, "config.json"), p.cfg); err == nil {
				n++
			}
		}
		if len(p.accounts) > 0 {
			auths := filepath.Join(p.dataDir, "auths")
			_ = os.MkdirAll(auths, 0o700)
			// P2-e 原子切换（与 wb 同口径）：先在 auths.import-staging 写
			// 全量新凭据并校验 JSON，再删旧目录中不在新集合内的文件、
			// 移入新文件——此前先删后直写，崩溃窗口内 auths 为空丢号。
			stagingDir := auths + ".import-staging"
			_ = os.RemoveAll(stagingDir)
			stagingOK := true
			newNames := map[string]bool{}
			if err := os.MkdirAll(stagingDir, 0o700); err != nil {
				log.Printf("  config import: %s auth staging mkdir failed: %v", p.key, err)
				stagingOK = false
			}
			if stagingOK {
				for name, raw := range p.accounts {
					// 文件名护栏（2026-12-06 审计 M5，wb 同款判据 backup.go:429）：
					// 备份 JSON 的 key 未净化，Base 归一拒绝 ../ 穿越，只落 .json。
					base := filepath.Base(name)
					if base != name || !strings.HasSuffix(base, ".json") {
						log.Printf("  config import: %s auth %q invalid name (abort, old credentials untouched)", p.key, name)
						stagingOK = false
						break
					}
					if !json.Valid(raw) {
						log.Printf("  config import: %s auth %s not valid JSON (abort, old credentials untouched)", p.key, base)
						stagingOK = false
						break
					}
					if err := kit.AtomicWriteFileErr(filepath.Join(stagingDir, base), raw); err != nil {
						log.Printf("  config import: %s auth %s staging write failed: %v", p.key, base, err)
						stagingOK = false
						break
					}
					newNames[base] = true
				}
			}
			if stagingOK {
				if entries, err := os.ReadDir(auths); err == nil {
					for _, e := range entries {
						if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || newNames[e.Name()] {
							continue
						}
						_ = os.Remove(filepath.Join(auths, e.Name()))
					}
				}
				for base := range newNames {
					if err := os.Rename(filepath.Join(stagingDir, base), filepath.Join(auths, base)); err != nil {
						raw, rerr := os.ReadFile(filepath.Join(stagingDir, base))
						if rerr != nil {
							log.Printf("  config import: %s auth %s move failed: %v (read staging: %v)", p.key, base, err, rerr)
							continue
						}
						if werr := kit.AtomicWriteFileErr(filepath.Join(auths, base), raw); werr != nil {
							log.Printf("  config import: %s auth %s write failed: %v", p.key, base, werr)
							continue
						}
					}
					n++
				}
			} else {
				log.Printf("  config import: %s auth staging failed, old credentials untouched", p.key)
			}
			_ = os.RemoveAll(stagingDir)
		}
		if cb.KeepEnabled[p.key] {
			if len(p.xcfg) > 0 {
				if err := kit.AtomicWriteFileErr(p.xPath, p.xcfg); err == nil {
					n++
				}
			}
		} else if len(p.accounts) > 0 || len(p.xcfg) > 0 {
			// 不沿用启用状态：按导入文件名逐个显式落 false 并清 bindings
			//（本机原有的 true 记录不得留用；清表会因缺项兼容而放行路由），
			// 但保留 useProxies/maxOnly 等平台行为设置。
			resetMisakanoRoutingForImport(p.key, p.accounts)
		}
		if p.reload != nil {
			p.reload()
		}
		if p.state != nil {
			if len(p.state.State) > 0 {
				_ = os.MkdirAll(filepath.Dir(p.statePath), 0o700)
				if err := kit.AtomicWriteFileErr(p.statePath, p.state.State); err == nil {
					n++
				}
			}
			if includeStats && p.state.Usage != "" {
				if err := kit.AtomicWriteFileErr(p.usagePath, []byte(p.state.Usage)); err == nil {
					n++
				}
			}
		}
		if n > 0 {
			touched++
			imported[p.key+"Accounts"] = n
		}
	}
	if touched > 0 {
		log.Printf("  config import: misakano engines restarted on imported config/auths/state/usage")
	}
	return touched
}
