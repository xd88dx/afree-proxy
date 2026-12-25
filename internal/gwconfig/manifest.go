package gwconfig

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/kit"
)

// ============================================================================
// 配置指纹清单（config-manifest.json）
//
// 外部监测口径的收敛点（2026-11-01 用户定）：配置态文件集合随平台增减而变
// （每平台一个 <x>-config.json + workbuddy 子系统），为免外部监测脚本跟着
// 改，程序自己维护一份全部配置文件的 sha256 清单——外部只盯 config-manifest
// .json 这一个文件：它变了 = 某个配置文件真的变了。
//
// 清单来源用 glob 收集而非硬编码列表，新平台落盘 <x>-config.json 自动纳入：
//   - 数据目录顶层 *-config.json（各平台配置态）
//   - workbuddy/config.json（vendor 子系统配置）
//   - workbuddy/auths/*.json（wb 凭据文件，token 刷新会回写）
//   - workbuddy/model_limits.json（模型限流映射策略，配置态）
//   - misakano 三平台子目录 config.json + auths/*.json（引擎配置与凭据快照，
//     意志文件已迁顶层由 glob 收——2026-12-02 L1）
// 状态态文件（*-state.json 等）不进清单——它们随请求高频变化，不属监测对象。
//
// 零噪声保证：与上次 entries 对比无变化时不写盘（连 updatedAt 都保持不变），
// 进程重启时也会先读回现有 manifest 的 entries 作为基线，不会因内存态清空
// 而误写一次；所以对 manifest 本身做 watch/hash 不会收到非配置变化的假信号。
//
// 重建：后台 10s 轮询（配置文件总量通常 < 百 KB，sha256 开销可忽略），无需
// 在各域保存路径上挂钩子——轮询天然覆盖所有写点，漏接不可能发生。
// ============================================================================

// ConfigManifestEntry 单个配置态文件的指纹。File 为相对 DATA_DIR 的路径
// （正斜杠语义由 filepath.Join 产出，Windows 上显示为反斜杠——监测脚本按
// 平台分隔符处理即可）。
type ConfigManifestEntry struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// ConfigManifestFile config-manifest.json 的落盘形态。UpdatedAt 是配置态
// 最后一次变化的时刻（而非清单重建时刻）——entries 无变化时本文件不动。
type ConfigManifestFile struct {
	UpdatedAt string                `json:"updatedAt"`
	Entries   []ConfigManifestEntry `json:"entries"`
}

func ConfigManifestPath() string { return kit.ResolveDataPath("config-manifest.json") }

var (
	ManifestMu       sync.Mutex
	ManifestLastBody string // 上次写盘的 entries 序列化体（判变化；空 = 尚未回填/建过）
)

// CollectConfigManifestEntries 收集全部配置态文件的指纹，按路径排序（稳定
// 输出）。读不了的文件跳过（可能正在写 tmp/rename 窗口内，下轮轮询重试）。
func CollectConfigManifestEntries() []ConfigManifestEntry {
	dir := kit.DataDir()
	var out []ConfigManifestEntry
	add := func(rel, abs string) {
		data, err := os.ReadFile(abs)
		if err != nil {
			return
		}
		sum := sha256.Sum256(data)
		out = append(out, ConfigManifestEntry{
			File:   rel,
			SHA256: hex.EncodeToString(sum[:]),
			Size:   int64(len(data)),
		})
	}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if name := e.Name(); strings.HasSuffix(name, "-config.json") {
				add(name, filepath.Join(dir, name))
			}
		}
	}
	// misakano 面板族三平台（traework/xhxwork/loomy，2026-11-30 换线）：
	// 引擎 config.json（配置态）与 auths/*.json（凭据，换号=配置变更）在平台
	// 子目录，顶层 glob 收不到，须显式登记（与 workbuddy/config.json 同口径）；
	// afree 意志文件已迁顶层（trae/xhx/loomy-config.json 等，2026-12-02 L1 布局统一），
	// 由上方 glob 自动纳管；state.json / usage.jsonl 是运行态不进清单
	// （2026-11-01 命名铁律）。旧 TraeWork（trae2api/）随 2026-11-30 平台下线
	// 移除，目录已不存在。
	for _, sub := range []string{"traework", "xhxwork", "loomy", "codearts"} {
		add(filepath.Join(sub, "config.json"), filepath.Join(dir, sub, "config.json"))
		if accEntries, err := os.ReadDir(filepath.Join(dir, sub, "auths")); err == nil {
			for _, e := range accEntries {
				if e.IsDir() {
					continue
				}
				if name := e.Name(); strings.HasSuffix(name, ".json") {
					add(filepath.Join(sub, "auths", name), filepath.Join(dir, sub, "auths", name))
				}
			}
		}
	}
	add(filepath.Join("workbuddy", "config.json"), filepath.Join(dir, "workbuddy", "config.json"))
	// 模型限流映射策略（model_limits.json）是配置态：运营改预算/降级链即配置
	// 变更，须纳管；不存在时 add 静默跳过。
	add(filepath.Join("workbuddy", "model_limits.json"), filepath.Join(dir, "workbuddy", "model_limits.json"))
	if authEntries, err := os.ReadDir(filepath.Join(dir, "workbuddy", "auths")); err == nil {
		for _, e := range authEntries {
			if e.IsDir() {
				continue
			}
			if name := e.Name(); strings.HasSuffix(name, ".json") {
				add(filepath.Join("workbuddy", "auths", name), filepath.Join(dir, "workbuddy", "auths", name))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// seedManifestBaseline 用现有 config-manifest.json 的 entries 回填
// ManifestLastBody，避免进程重启后把同一份配置误判为变化、重写 updatedAt。
// 文件缺失/损坏时保持空串，由首轮重建正常写盘。
func seedManifestBaseline() {
	ManifestMu.Lock()
	seeded := ManifestLastBody != ""
	ManifestMu.Unlock()
	if seeded {
		return
	}
	raw, err := os.ReadFile(ConfigManifestPath())
	if err != nil {
		return
	}
	var prev ConfigManifestFile
	if err := json.Unmarshal(raw, &prev); err != nil {
		return
	}
	body, err := json.Marshal(prev.Entries)
	if err != nil {
		return
	}
	ManifestMu.Lock()
	if ManifestLastBody == "" {
		ManifestLastBody = string(body)
	}
	ManifestMu.Unlock()
}

// RebuildConfigManifest 重建清单并在配置态有变化时写盘。并发安全。
func RebuildConfigManifest() {
	seedManifestBaseline()
	entries := CollectConfigManifestEntries()
	body, err := json.Marshal(entries)
	if err != nil {
		return
	}
	ManifestMu.Lock()
	if string(body) == ManifestLastBody {
		ManifestMu.Unlock()
		return // 配置态无变化：连 updatedAt 都不更新，对 manifest 的 watch 零噪声
	}
	ManifestLastBody = string(body)
	ManifestMu.Unlock()

	out := ConfigManifestFile{
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		Entries:   entries,
	}
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	kit.AtomicWriteFile(ConfigManifestPath(), raw)
}

// StartConfigManifestWatcher 启动清单重建循环（StartProxy 启动序列调用）。
// 首轮先以现有 manifest 为基线（缺失/变化才写盘），并留一行观测日志。
func StartConfigManifestWatcher() {
	go func() {
		RebuildConfigManifest()
		if _, err := os.Stat(ConfigManifestPath()); err == nil {
			log.Printf("config manifest: ready at %s", ConfigManifestPath())
		}
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			RebuildConfigManifest()
		}
	}()
}
