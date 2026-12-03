// Package keypool 统一 key 池平台（OpenCode/zen、Other 子平台、FreePI）的
// 账号池管理端点（2026-12-03 P3-1）。
//
// 背景：三平台此前各自实现 list/routing/routing-all/proxy/proxy-clear/delete
// 六组端点，请求体、错误文案、删除清理字段几乎逐字相同；新增 key 池平台要
// 复制一遍，漏清一个字段就是静默残留（本轮审计已修过 zen/other 漏清昵称）。
//
// 本包只统一「请求解析 + 索引边界 + 响应文案 + 删除清理纪律」，各平台把
// 配置读写适配成 Pool/Mutator；业务差异（配置形态、凭据校验、目录获取）
// 留在适配器内。
package keypool

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Binding 主/备出口绑定（字段名与各平台 Binding 一致）。
type Binding struct {
	Main   string `json:"main"`
	Backup string `json:"backup"`
}

// Mutator 在配置副本上执行修改。实现方负责索引边界与落盘。
type Mutator interface {
	SetRouting(index int, enabled bool) error
	SetRoutingAll(enabled bool) int
	// SetBinding 设置/清除单个 key 的出口绑定（main/backup 均为空 = 清除）。
	SetBinding(index int, main, backup string) error
	ClearBindings() int
	// RemoveKey 删除 key，并同步清理 routing/binding/nickname（本包纪律：
	// 删除实现必须一次清干净，调用方不再补刀）。
	RemoveKey(index int) error
	// Keys 当前 key 顺序（reorder 的输入；实现方返回副本，勿暴露内部切片）。
	Keys() []string
	// SetKeyOrder 用新的 key 顺序整体替换（长度必须与 Keys() 一致）。
	SetKeyOrder(keys []string)
}

// Pool 一个平台的 key 池读写面。slug 仅 Other 子平台使用，其余平台忽略。
type Pool interface {
	Mutate(slug string, fn func(Mutator) error) error
}

// Error 带 HTTP 状态的业务错误（适配器用它表达 404/400）。
type Error struct {
	Status int
	Msg    string
}

func (e *Error) Error() string { return e.Msg }

// ErrPlatformNotFound Other 子平台不存在。
func ErrPlatformNotFound(slug string) error {
	return &Error{Status: http.StatusNotFound, Msg: "platform not found: " + slug}
}

// errIndex 索引越界（与三平台既有文案一致）。
func errIndex() error { return &Error{Status: http.StatusBadRequest, Msg: "key index out of range"} }

// IndexError 供适配器复用越界错误。
func IndexError() error { return errIndex() }

type apiResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

func writeAPI(w http.ResponseWriter, status int, resp apiResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

// req 三平台请求体并集；slug 仅 Other 使用。
type req struct {
	Slug    string `json:"slug"`
	Index   int    `json:"index"`
	Enabled bool   `json:"enabled"`
	Main    string `json:"main"`
	Backup  string `json:"backup"`
}

func decode(r *http.Request, limit int64) (req, error) {
	var q req
	body, err := io.ReadAll(io.LimitReader(r.Body, limit))
	if err != nil {
		return q, errors.New("invalid JSON")
	}
	// 与各平台既有实现一致：ReadAll + Unmarshal（尾部多余内容也判非法）。
	if err := json.Unmarshal(body, &q); err != nil {
		return q, errors.New("invalid JSON")
	}
	return q, nil
}

func writeErr(w http.ResponseWriter, err error) {
	var e *Error
	if errors.As(err, &e) {
		writeAPI(w, e.Status, apiResponse{Error: e.Msg})
		return
	}
	writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
}

// HandleSetRouting POST keys/routing {index, enabled}
func HandleSetRouting(w http.ResponseWriter, r *http.Request, pool Pool) {
	if r.Method != http.MethodPost {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	q, err := decode(r, 512)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	if err := pool.Mutate(q.Slug, func(m Mutator) error {
		return m.SetRouting(q.Index, q.Enabled)
	}); err != nil {
		writeErr(w, err)
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true,
		Message: fmt.Sprintf("key #%d routing enabled=%v", q.Index+1, q.Enabled)})
}

// HandleSetRoutingAll POST keys/routing/all {enabled}
func HandleSetRoutingAll(w http.ResponseWriter, r *http.Request, pool Pool) {
	if r.Method != http.MethodPost {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	q, err := decode(r, 512)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	n := 0
	if err := pool.Mutate(q.Slug, func(m Mutator) error {
		n = m.SetRoutingAll(q.Enabled)
		return nil
	}); err != nil {
		writeErr(w, err)
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true,
		Message: fmt.Sprintf("routing enabled=%v on %d key(s)", q.Enabled, n)})
}

// HandleSetProxy POST keys/proxy {index, main, backup}
func HandleSetProxy(w http.ResponseWriter, r *http.Request, pool Pool) {
	if r.Method != http.MethodPost {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	q, err := decode(r, 4096)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	main := strings.TrimSpace(q.Main)
	backup := strings.TrimSpace(q.Backup)
	if err := pool.Mutate(q.Slug, func(m Mutator) error {
		return m.SetBinding(q.Index, main, backup)
	}); err != nil {
		writeErr(w, err)
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Message: "Key proxy binding saved"})
}

// ClearResponse 清除绑定的成功响应形态（平台既有差异，不可擅自统一）。
type ClearResponse int

const (
	ClearData    ClearResponse = iota // Data{cleared:n}（other/freepi）
	ClearMessage                      // Message "Cleared bindings on N key(s)"（zen）
)

// HandleClearProxies POST keys/proxy/clear
func HandleClearProxies(w http.ResponseWriter, r *http.Request, pool Pool, mode ClearResponse) {
	if r.Method != http.MethodPost {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	q, err := decode(r, 512)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	n := 0
	if err := pool.Mutate(q.Slug, func(m Mutator) error {
		n = m.ClearBindings()
		return nil
	}); err != nil {
		writeErr(w, err)
		return
	}
	if mode == ClearMessage {
		writeAPI(w, http.StatusOK, apiResponse{Success: true,
			Message: fmt.Sprintf("Cleared bindings on %d key(s)", n)})
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Data: map[string]any{"cleared": n}})
}

// HandleDelete POST keys/delete {index}
func HandleDelete(w http.ResponseWriter, r *http.Request, pool Pool) {
	if r.Method != http.MethodPost {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	q, err := decode(r, 512)
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	if err := pool.Mutate(q.Slug, func(m Mutator) error {
		return m.RemoveKey(q.Index)
	}); err != nil {
		writeErr(w, err)
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true,
		Message: fmt.Sprintf("key #%d deleted", q.Index+1)})
}

// HandleReorder POST keys/reorder {order:[oldIndex,...]}
//
// 三平台的排列逻辑逐字相同（越界报 key index out of range: N、重复索引跳过、
// 未列出的按原序补尾），此前各写一份。落盘差异由适配器的 SetKeyOrder 承担。
func HandleReorder(w http.ResponseWriter, r *http.Request, pool Pool) {
	if r.Method != http.MethodPost {
		writeAPI(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
		return
	}
	var q struct {
		Slug  string `json:"slug"`
		Order []int  `json:"order"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: err.Error()})
		return
	}
	defer r.Body.Close()
	if err := json.Unmarshal(body, &q); err != nil {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "invalid JSON: " + err.Error()})
		return
	}
	if len(q.Order) == 0 {
		writeAPI(w, http.StatusBadRequest, apiResponse{Error: "order is required"})
		return
	}
	if err := pool.Mutate(q.Slug, func(m Mutator) error {
		cur := m.Keys()
		n := len(cur)
		next := make([]string, 0, n)
		seen := make(map[int]bool, n)
		for _, idx := range q.Order {
			if idx < 0 || idx >= n {
				return &Error{Status: http.StatusBadRequest, Msg: fmt.Sprintf("key index out of range: %d", idx)}
			}
			if seen[idx] {
				continue
			}
			seen[idx] = true
			next = append(next, cur[idx])
		}
		if len(next) != n {
			for i, k := range cur {
				if !seen[i] {
					next = append(next, k)
				}
			}
		}
		m.SetKeyOrder(next)
		return nil
	}); err != nil {
		writeErr(w, err)
		return
	}
	writeAPI(w, http.StatusOK, apiResponse{Success: true, Message: "Order saved",
		Data: map[string]any{"updated": len(q.Order)}})
}
