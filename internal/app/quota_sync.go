package app

// quota_sync.go —— 跨实例额度快照同步（2026-12-07 用户定）。
//
// GET  /admin/api/sync/quota：主实例导出 FreePI / Loomy / WorkBuddy /
// TraeWork / XhxWork 的额度快照；
// POST /admin/api/sync/quota：ONLY_ROUTER 副本导入并写回本地池状态。
//
// 边界：只同步额度快照，不同步凭据/token/绑定/冷却/启用状态；导入零上游
// 请求。鉴权用独立 QUOTA_SYNC_TOKEN，不复用 ADMIN_PASSWORD 会话。

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"afree-proxy/internal/exclusive"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/kit"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/quotasync"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/xhxwork"
)

const quotaSyncTokenHeader = "X-Quota-Sync-Token"

type quotaSyncRequest struct {
	Source     string               `json:"source"`
	ObservedAt int64                `json:"observedAt,omitempty"`
	Snapshots  []quotasync.Snapshot `json:"snapshots"`
}

type quotaSyncSummary struct {
	Applied     int      `json:"applied"`
	Skipped     int      `json:"skipped"`
	Failed      int      `json:"failed"`
	Stale       int      `json:"stale"`
	Unsupported []string `json:"unsupported,omitempty"`
}

var quotaSyncSeen = struct {
	sync.Mutex
	at map[string]int64
}{at: map[string]int64{}}

func quotaSyncAuthorized(r *http.Request, token string) bool {
	got := strings.TrimSpace(r.Header.Get(quotaSyncTokenHeader))
	if got == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
}

func handleQuotaSync(w http.ResponseWriter, r *http.Request) {
	token := kit.EnvStr("QUOTA_SYNC_TOKEN")
	if token == "" {
		WriteAPI(w, http.StatusNotFound, apiResponse{Error: "not found"})
		return
	}
	if !quotaSyncAuthorized(r, token) {
		WriteAPI(w, http.StatusUnauthorized, apiResponse{Error: "invalid quota sync token"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{
			"source":     "afree",
			"exportedAt": time.Now().Unix(),
			"snapshots":  quotaSyncExport(),
		}})
	case http.MethodPost:
		handleQuotaSyncImport(w, r)
	default:
		WriteAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
	}
}

func quotaSyncExport() []quotasync.Snapshot {
	out := make([]quotasync.Snapshot, 0, 32)
	if !exclusive.IsHidden(quotasync.PlatformFreePI) {
		out = append(out, freepi.QuotaSyncSnapshots()...)
	}
	if !exclusive.IsHidden(quotasync.PlatformLoomy) {
		out = append(out, loomy.QuotaSyncSnapshots()...)
	}
	if !exclusive.IsHidden(quotasync.PlatformWorkBuddy) {
		out = append(out, workbuddyQuotaSnapshots()...)
	}
	if !exclusive.IsHidden(quotasync.PlatformTraeWork) {
		out = append(out, traework.QuotaSyncSnapshots()...)
	}
	if !exclusive.IsHidden(quotasync.PlatformXhxWork) {
		out = append(out, xhxwork.QuotaSyncSnapshots()...)
	}
	return out
}

func handleQuotaSyncImport(w http.ResponseWriter, r *http.Request) {
	if !kit.OnlyRouter() {
		WriteAPI(w, http.StatusConflict, apiResponse{Error: "quota sync import is only accepted on ONLY_ROUTER=true instances"})
		return
	}
	var req quotaSyncRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		WriteAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	groups := map[string][]quotasync.Snapshot{}
	updatedAt := map[string]int64{}
	summary := quotaSyncSummary{}
	for _, it := range req.Snapshots {
		platform := strings.TrimSpace(it.Platform)
		if platform == "" || it.Identity == "" {
			summary.Skipped++
			continue
		}
		if exclusive.IsHidden(platform) {
			summary.Skipped++
			continue
		}
		switch platform {
		case quotasync.PlatformFreePI, quotasync.PlatformLoomy,
			quotasync.PlatformWorkBuddy, quotasync.PlatformTraeWork, quotasync.PlatformXhxWork:
		default:
			summary.Unsupported = append(summary.Unsupported, platform)
			continue
		}
		key := platform + "\x00" + it.Identity
		if it.UpdatedAt > 0 {
			quotaSyncSeen.Lock()
			prev, ok := quotaSyncSeen.at[key]
			quotaSyncSeen.Unlock()
			if ok && it.UpdatedAt <= prev {
				summary.Stale++
				continue
			}
		}
		groups[platform] = append(groups[platform], it)
		if it.UpdatedAt > updatedAt[key] {
			updatedAt[key] = it.UpdatedAt
		}
	}

	applied, skipped, ids := freepi.ApplyQuotaSnapshots(groups[quotasync.PlatformFreePI])
	summary.Applied += applied
	summary.Skipped += skipped
	markQuotaSyncSeen(quotasync.PlatformFreePI, ids, updatedAt)

	applied, skipped, failed, ids := loomy.ApplyQuotaSnapshots(groups[quotasync.PlatformLoomy])
	summary.Applied += applied
	summary.Skipped += skipped
	summary.Failed += failed
	markQuotaSyncSeen(quotasync.PlatformLoomy, ids, updatedAt)

	applied, skipped, ids = applyWorkbuddyQuotaSnapshots(groups[quotasync.PlatformWorkBuddy])
	summary.Applied += applied
	summary.Skipped += skipped
	markQuotaSyncSeen(quotasync.PlatformWorkBuddy, ids, updatedAt)

	applied, skipped, ids = traework.ApplyQuotaSnapshots(groups[quotasync.PlatformTraeWork])
	summary.Applied += applied
	summary.Skipped += skipped
	markQuotaSyncSeen(quotasync.PlatformTraeWork, ids, updatedAt)

	applied, skipped, ids = xhxwork.ApplyQuotaSnapshots(groups[quotasync.PlatformXhxWork])
	summary.Applied += applied
	summary.Skipped += skipped
	markQuotaSyncSeen(quotasync.PlatformXhxWork, ids, updatedAt)

	log.Printf("[quota-sync] source=%q applied=%d skipped=%d failed=%d stale=%d",
		req.Source, summary.Applied, summary.Skipped, summary.Failed, summary.Stale)
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: summary})
}

func markQuotaSyncSeen(platform string, ids []string, updatedAt map[string]int64) {
	if len(ids) == 0 {
		return
	}
	quotaSyncSeen.Lock()
	defer quotaSyncSeen.Unlock()
	for _, id := range ids {
		key := platform + "\x00" + id
		if at := updatedAt[key]; at > quotaSyncSeen.at[key] {
			quotaSyncSeen.at[key] = at
		}
	}
}
