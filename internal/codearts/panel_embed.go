package codearts

import _ "embed"

var (
	//go:embed panel_nav.html
	PanelNavItem string
	//go:embed panel_tab.html
	PanelTabHTML string
)
