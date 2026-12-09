package kit

// ptr.go —— 跨实例额度快照（quotasync）共用的指针/缺省值原语。
//
// 快照字段用指针表达「未知」（nil = 对端没有该值，导入端保留本地现值）。
// 这套「取指针 / 空值回落」此前在 app/quota_sync_workbuddy.go、xhxwork/
// quota_sync.go、traework/quota_sync.go 各复制一份（2026-12-09 审计），
// 收敛到 kit 一处；loomy 的 any 取值版本（Public map）留在域包内，不混用。

// Int64Ptr 返回 v 的指针（快照导出用）。
func Int64Ptr(v int64) *int64 { return &v }

// Int64PtrNonZero 返回 v 的指针，0 视为未知返回 nil。
func Int64PtrNonZero(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}

// Float64Ptr 返回 v 的指针。
func Float64Ptr(v float64) *float64 { return &v }

// Int64Or 指针非 nil 取指针值，否则回落 fallback。
func Int64Or(in *int64, fallback int64) int64 {
	if in != nil {
		return *in
	}
	return fallback
}

// Float64Or 指针非 nil 取指针值，否则回落 fallback。
func Float64Or(in *float64, fallback float64) float64 {
	if in != nil {
		return *in
	}
	return fallback
}

// StrOr 非空串取原值，否则回落 fallback。
func StrOr(in, fallback string) string {
	if in != "" {
		return in
	}
	return fallback
}
