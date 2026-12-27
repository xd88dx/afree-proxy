package gateway

// images.go —— /v1/images/generations 宿主分发（2026-12-27，参考
// magpie 逻辑集成）：图像生成模型此前只在 loomy 厂商面板内可达，
// 宿主 mux 无此路由、目录也把图像模型过滤掉——列不出来也调不通。
// 现在按模型前缀分发到平台引擎的生图端点，图像模型进 /v1/models
// 并带 endpoint 标注（见 loomy 目录与 normalizeModelEntry）。
// 目前只有 loomy 有生图引擎；其余平台如实 400，不假装支持。

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"afree-proxy/internal/loomy"
	"afree-proxy/internal/reqlog"
)

// HandleImages POST /v1/images/generations。
func HandleImages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method not allowed", "invalid_request_error")
		return
	}
	body, err := reqlog.ReadBodyBounded(r.Body)
	if err != nil {
		if errors.Is(err, reqlog.ErrBodyTooLarge) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, err.Error(), "invalid_request_error")
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error(), "parse_error")
		return
	}
	var params map[string]any
	if err := json.Unmarshal(body, &params); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error(), "parse_error")
		return
	}
	model, _ := params["model"].(string)
	if strings.TrimSpace(model) == "" {
		writeAPIError(w, http.StatusBadRequest, "model is required", "invalid_request_error")
		return
	}
	if loomy.IsPlatformModel(model) {
		sub := loomy.Current()
		if sub == nil {
			rejectPlatformChat(w, "Loomy subsystem unavailable")
			return
		}
		sub.ServeImages(w, r, body)
		return
	}
	writeAPIError(w, http.StatusBadRequest,
		"image generation is only available for loomy: image models (see /v1/models endpoint field)",
		"invalid_request_error")
}
