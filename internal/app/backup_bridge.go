package app

// backup_bridge.go —— backup 包（P4）的 app 侧小写消费面别名：备份域导出/
// 导入与版本判据。handler（backup_handlers.go）经这些别名消费。

import (
	"afree-proxy/internal/backup"
	"afree-proxy/internal/gwconfig"
)

const configBackupVersion = backup.ConfigBackupVersion

func importWorkbuddyProxyBindings(in map[string]workbuddyProxyBinding) int {
	return backup.ImportWorkbuddyProxyBindings(in)
}

func importModelBlacklist(in map[string]*gwconfig.ModelBlacklistEntry) {
	backup.ImportModelBlacklist(in)
}
