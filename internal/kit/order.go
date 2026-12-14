package kit

import "fmt"

// 账号显示顺序（2026-12-13）：面板按 displayOrder 意志稳定排序，日志的
// 「账号 #N」必须同口径——此前日志用引擎 Pool.List() 的 uid 升序，面板用
// 意志序，拖拽后两套序号错位（面板 #2 与日志 #2 是不同账号）。

// RankIDs 按意志顺序排列 id：order 内的 id 按给定序在前，未列出的保持
// ids 原相对序附后。order 中的未知/重复 id 忽略（池已删或前端旧快照）。
// 返回新切片，不改入参。
func RankIDs(order, ids []string) []string {
	out := make([]string, 0, len(ids))
	if len(order) == 0 {
		return append(out, ids...)
	}
	rank := make(map[string]int, len(order))
	for i, id := range order {
		if _, dup := rank[id]; !dup {
			rank[id] = i
		}
	}
	listed := make([]string, 0, len(order))
	rest := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, ok := rank[id]; ok {
			listed = append(listed, id)
		} else {
			rest = append(rest, id)
		}
	}
	// listed 按 rank 升序：id 数很小（账号级），插入排序足够且无额外分配。
	for i := 1; i < len(listed); i++ {
		for j := i; j > 0 && rank[listed[j]] < rank[listed[j-1]]; j-- {
			listed[j], listed[j-1] = listed[j-1], listed[j]
		}
	}
	out = append(out, listed...)
	return append(out, rest...)
}

// AccountLabel 给定展示顺序与账号 id 列表，返回单个 id 的 1 基序号文案
// （"account #N"，面板 # 列同值）；id 不在列表（或列表为空）返回
// "account #0"。三平台请求日志共用本函数，避免三份逐字副本漂移。
func AccountLabel(order, ids []string, id string) string {
	for i, v := range RankIDs(order, ids) {
		if v == id {
			return fmt.Sprintf("account #%d", i+1)
		}
	}
	return "account #0"
}
