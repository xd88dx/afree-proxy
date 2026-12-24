package app

// 延迟测试面板 handler（2026-11-17 P3b 从 exitpool/probe.go 拆回——panel 域
// 响应封装留装配根；测试/统计原语经 exitpool 导出面）。

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"afree-proxy/internal/exitpool"
)

func handleProxyPoolLatencyTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var req struct {
		Proxy   string   `json:"proxy"`
		Proxies []string `json:"proxies"`
		Target  string   `json:"target,omitempty"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "read body: " + err.Error()})
		return
	}
	// 非法 JSON 必须 400：此前忽略解析错误，req 为零值会被当成
	// “全池批量测试”执行——一次手滑的坏请求触发最贵的操作。
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			writeAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON"})
			return
		}
	}
	// 跟随请求 context：面板关掉页面/请求取消时测试随之停止，
	// 不再用 Background 让批量探测在无人等待时继续跑满。
	if req.Proxy != "" {
		rows, ok := exitpool.RunProxyLatencyOne(r.Context(), req.Proxy)
		if !ok {
			writeAPI(w, http.StatusNotFound, apiResponse{Error: "proxy is not in the current pool"})
			return
		}
		writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: rows})
		return
	}
	rows := runProxyLatencyBatch(r.Context())
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: rows})
}

func handleProxyTestTargetSet(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	var req struct {
		Target string `json:"target"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	norm, err := exitpool.NormalizeTestTarget(req.Target)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	exitpool.SetTestTarget(norm)
	writeAPI(w, http.StatusOK, apiResponse{Success: true})
}

// runProxyLatencyBatch 延迟测试批次（原 probe 域函数薄壳；统计真身在 exitpool）。
func runProxyLatencyBatch(ctx context.Context) []map[string]any {
	return exitpool.RunProxyLatencyBatch(ctx)
}

// init 注册批次完成后的健康统计刷盘钩子。
func init() { exitpool.FlushHealthHook = func() { flushProxyHealth() } }
