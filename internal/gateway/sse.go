package gateway

import "net/http"

// beginSSE 统一各流式出口的 SSE 响应头与 200 落盘，返回 flusher（客户端不
// 支持 flush 时为 nil，调用方自行判空）。此前 17 处出口各写一遍五行样板，
// 收敛为一处——头部字段增减只改这里。
func beginSSE(w http.ResponseWriter) http.Flusher {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	return flusher
}
