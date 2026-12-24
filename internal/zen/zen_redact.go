package zen

import "strings"

// RedactZenSecrets 把所有配置中的 key 从字符串里抹掉（错误信息/日志
// 回显上游响应体时防 key 泄漏）。
func RedactZenSecrets(s string) string {
	for _, k := range GetZenConfig().Keys {
		if len(k) >= 8 {
			s = strings.ReplaceAll(s, k, "<zen-key>")
		}
	}
	return s
}
