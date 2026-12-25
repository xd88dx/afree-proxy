package panel

import (
	"afree-proxy/internal/cline"
	"afree-proxy/internal/codearts"
	"afree-proxy/internal/freepi"
	"afree-proxy/internal/loomy"
	"afree-proxy/internal/other"
	"afree-proxy/internal/traework"
	"afree-proxy/internal/workbuddy"
	"afree-proxy/internal/xhxwork"
	"afree-proxy/internal/zen"
)

// AdminHTML 管理面板整页（P5 面板拆分）：共享骨架（head/CSS/导航骨架/
// 共享 tab/JS）留本包，平台导航项与 tab 片段由各平台包 embed 提供，
// 按拆分前出现顺序拼装——产物与拆分前 AdminHTML 逐字节一致（切分时
// 机器验证，台账记录）。改平台前端片段去各平台包 panel_tab.html；
// 改共享 UI 去 html_head.go / html_js_*.go 分段文件（2026-12-24 上帝文件拆分，纯搬运）。freepi 接入起骨架收尾（main/layout 闭合 + toast）
// 上移至 layoutCloseToastHTML，平台片段不再携带收尾。JS 语法事故防线：拼装
// 产物 script 块过 node --check（PROJECT.md §8）。
// 平台展示顺序单一口径（2026-12-01 用户定）：Cline → FreePI → OpenCode →
// WorkBuddy → Loomy → XhxWork → TraeWork → Other。
// 侧栏/仪表盘/统计/排除规则/批量封禁/走池开关/别名平台/工具改名下拉全部
// 引用该序；网关分发链与 registry 是逻辑面顺序，绝不随之重排。
var AdminHTML = head1aHTML +
	cline.PanelNavItem +
	freepi.PanelNavItem +
	zen.PanelNavItem +
	workbuddy.PanelNavItem +
	loomy.PanelNavItem +
	xhxwork.PanelNavItem +
	codearts.PanelNavItem +
	traework.PanelNavItem +
	other.PanelNavItem +
	head1bHTML +
	cline.PanelTabHTML +
	freepi.PanelTabHTML +
	zen.PanelTabHTML +
	workbuddy.PanelTabHTML +
	loomy.PanelTabHTML +
	xhxwork.PanelTabHTML +
	codearts.PanelTabHTML +
	traework.PanelTabHTML +
	other.PanelTabHTML +
	poolTabHTML +
	settingsTabHTML +
	logsTabHTML +
	combosTabHTML +
	layoutCloseToastHTML +
	tailHTML +
	i18nJS +
	jsCorePostHTML +
	jsWorkbuddyHTML +
	jsAccountsHTML +
	jsAdminHTML +
	jsProxyHTML +
	jsPlatformsHTML +
	jsInitHTML
