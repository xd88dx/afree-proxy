package cline

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
)

// ============ cline "必须流式" 模型的当场回退重试 ============
//
// 背景：cline 的免费模型列表接口（/ai/cline/recommended-models）每个条目只有
// id/name/description/tags，没有任何"该模型是否必须流式调用"的信号。同步层按
// id 命名约定推断：含 ":" 的 id（如 poolside/laguna-s-2.1:free）是 provider
// 自带的免费变体，普通非流式调用即可；不含 ":" 的（cline-free/*、z-ai/*）强制
// 上游流式（见 models.go syncRecommendedModels / call.go ModelNeedsStream）。
//
// 约定猜错时上游会明确拒绝：HTTP 500 + {"error":"empty response content"}。
// 本次请求立即改用 stream=true 重试（客户端全程无感：网关把上游 SSE 聚合回
// 普通 JSON 返回），并把结论记进程内备忘（call.go streamMemo）：同一模型后续
// 请求首发即流式，不再重复付一次失败往返。备忘不落盘、不进备份，目录同步时清空。

// EmptyStreamErr 响应是否呈"该模型必须流式"的指纹：HTTP 500 且 body 含
// "empty response content"。只认这一条精确特征——它是 cline 对非流式调用这类
// 模型的固定答复；其他 5xx（过载、瞬时故障）绝不触发当场重试。
func EmptyStreamErr(status int, body []byte) bool {
	if status != http.StatusInternalServerError {
		return false
	}
	return bytes.Contains(bytes.ToLower(body), []byte("empty response content"))
}

// APIError cline 上游的非 200 答复。callClineAPI 对非 200 会读尽并关闭响应体
// 后返回 error，调用方拿不到 *http.Response；但"该模型必须流式"的判定只需要状态码
// + 错误体，用类型化错误把它们带出来即可，无需改动"非 200 返回 nil 响应"的既有约定。
type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API %d: %s", e.Status, e.Body)
}

// HTTPStatus 让上游错误的状态码可被 upstreamErrorStatus 统一提取。
func (e *APIError) HTTPStatus() int { return e.Status }

// CallFn 上游调用入口：包级变量便于测试注入假上游，生产经 Host.CallAPI。
var CallFn = func(ctx context.Context, params map[string]any, stream bool, useProxies bool) (*http.Response, *Account, error) {
	return CallAPI(ctx, params, stream, useProxies)
}

// CallAutoStream 包住 callClineAPI 兜住"命名约定猜错"的情况：非流式请求若
// 被上游以 500 empty response content 拒绝，就立即改用流式重试。
// 返回值 streamed 告知调用方"这份响应体是 SSE，必须走聚合路径"——即便客户端
// 原本要的是非流式 JSON。
//
// 只有非流式请求才探测：客户端本来就要流式时无需任何判断。
func CallAutoStream(ctx context.Context, params map[string]any, stream, useProxies bool) (*http.Response, *Account, bool, error) {
	resp, acc, err := CallFn(ctx, params, stream, useProxies)
	// 只看非流式请求的失败：流式请求不会被这条约定拒绝，成功响应（resp != nil）照旧直通。
	if err == nil || stream || resp != nil {
		return resp, acc, false, err
	}
	// callClineAPI 对非 200 返回的是 nil 响应 + APIError；指纹只在其中。
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !EmptyStreamErr(apiErr.Status, []byte(apiErr.Body)) {
		return resp, acc, false, err
	}

	model, _ := params["model"].(string)
	model = NormalizeRequestModel(model)
	StreamMemoLearned(model)
	log.Printf("cline model %s rejected non-stream call (500 empty response): retrying streamed", model)
	// 我们替客户端改成了流式：补 stream_options.include_usage，否则上游 SSE 不吐
	// usage 帧，聚合回 JSON 后记账与日志的 token 列整体缺失。
	if params != nil {
		if _, ok := params["stream_options"]; !ok {
			params["stream_options"] = map[string]any{"include_usage": true}
		}
	}

	resp2, acc2, err2 := CallFn(ctx, params, true, useProxies)
	if err2 != nil {
		// 重试也失败：把第一次的错误照旧上报。
		return nil, acc, false, err
	}
	if acc2 != nil {
		acc = acc2
	}
	return resp2, acc, true, nil
}
