package panel

import (
	"afree-proxy/internal/cline"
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
// 改共享 UI 仍在本文件。freepi 接入起骨架收尾（main/layout 闭合 + toast）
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
	traework.PanelNavItem +
	other.PanelNavItem +
	head1bHTML +
	cline.PanelTabHTML +
	freepi.PanelTabHTML +
	zen.PanelTabHTML +
	workbuddy.PanelTabHTML +
	loomy.PanelTabHTML +
	xhxwork.PanelTabHTML +
	traework.PanelTabHTML +
	other.PanelTabHTML +
	poolTabHTML +
	settingsTabHTML +
	logsTabHTML +
	combosTabHTML +
	layoutCloseToastHTML +
	tailHTML

const head1aHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>AFree Proxy Admin</title>
<style>
:root{
  --bg:#0d0f12;--bg2:#131519;--bg3:#1a1d23;--panel:rgba(255,255,255,.028);
  --border:rgba(255,255,255,.08);--border-strong:rgba(255,255,255,.16);
  --text:#d6dae2;--text2:#8b919d;--text3:#5d626c;
  --accent:#8ab4f8;--accent2:#7ee2a8;--amber:#d9b04a;--danger:#e0705f;--pink:#f2a0b8;
  --accent-grad:linear-gradient(135deg,#8ab4f8,#a8c7fa);
  --glow:0 0 0 1px rgba(138,180,248,.2);
  --status-active-bg:rgba(126,226,168,.1);--status-cooldown-bg:rgba(217,176,74,.1);
  --status-expired-bg:rgba(224,112,95,.1);
  --btn-primary-bg:#2b4a77;--btn-primary-hover:#34578c;
  --btn-success-bg:#27513c;--btn-success-hover:#2f6249;
  --radius:10px;--radius-sm:7px;
}
[data-theme="light"]{
  --bg:#f6f7f8;--bg2:#ffffff;--bg3:#eef0f2;--panel:#ffffff;
  --border:rgba(15,18,22,.1);--border-strong:rgba(15,18,22,.22);
  --text:#1c1f24;--text2:#5c636e;--text3:#9aa0aa;
  --accent:#33629c;--accent2:#2b7a4b;--amber:#96700f;--danger:#b3442f;--pink:#b95c78;
  --accent-grad:linear-gradient(135deg,#33629c,#4a7ab5);
  --glow:0 0 0 1px rgba(51,98,156,.18);
  --status-active-bg:rgba(43,122,75,.1);--status-cooldown-bg:rgba(150,112,15,.1);
  --status-expired-bg:rgba(179,68,47,.08);
  --btn-primary-bg:#33629c;--btn-primary-hover:#2a5284;
  --btn-success-bg:#2b7a4b;--btn-success-hover:#246a40;
}
*{margin:0;padding:0;box-sizing:border-box}
/* color-scheme 让原生控件（select 弹出层/滚动条/复选框）跟随主题：
   深色主题下 select 弹层才会用深底浅字，否则浏览器默认浅底配白色文字几乎不可读 */
:root,[data-theme="dark"]{color-scheme:dark}
[data-theme="light"]{color-scheme:light}
select option{background:var(--bg2);color:var(--text)}
html{-webkit-text-size-adjust:100%}
body{font-family:'Inter','Segoe UI','PingFang SC','Microsoft YaHei',system-ui,sans-serif;background:var(--bg);color:var(--text);font-size:14px;line-height:1.55;min-height:100vh}
.mono,code{font-family:'JetBrains Mono','Cascadia Code','Fira Code',Consolas,monospace;font-size:12px}

/* ===== Layout ===== */
.layout{display:flex;min-height:100vh}
.sidebar{width:236px;background:var(--panel);backdrop-filter:blur(14px);border-right:1px solid var(--border);padding:18px 10px;flex-shrink:0;display:flex;flex-direction:column;position:sticky;top:0;height:100vh;overflow-y:auto}
.sidebar h1{font-size:15px;font-weight:700;padding:2px 10px 16px;border-bottom:1px solid var(--border);margin-bottom:10px;display:flex;align-items:center;gap:8px;letter-spacing:.02em}
.sidebar h1 .logo{width:28px;height:28px;border-radius:7px;background:var(--btn-primary-bg);display:inline-flex;align-items:center;justify-content:center;color:#fff;box-shadow:var(--glow)}
.sidebar h1 .logo svg{width:15px;height:15px}
.sidebar h1 .brand-name{color:var(--text)}
.sidebar h1 .theme-toggle{margin-left:auto;padding:4px 8px}
.sidebar h1 span{color:var(--accent)}
.nav-item{display:flex;align-items:center;gap:10px;padding:8px 12px;border-radius:8px;cursor:pointer;color:var(--text2);transition:.15s;font-size:13.5px;margin-bottom:1px;position:relative}
.nav-item .nav-ico{width:18px;height:18px;display:inline-flex;align-items:center;justify-content:center;flex-shrink:0}
.nav-item .nav-ico svg{width:16px;height:16px;stroke:currentColor;fill:none;stroke-width:1.7;stroke-linecap:round;stroke-linejoin:round}
.nav-item:hover{color:var(--text);background:rgba(255,255,255,.05)}
.nav-item.active{color:var(--text);background:rgba(255,255,255,.07);font-weight:600}
.nav-item.active::before{content:'';position:absolute;left:-10px;top:22%;bottom:22%;width:2px;border-radius:2px;background:var(--accent)}
.nav-item.active .nav-ico svg{stroke:var(--accent)}
.nav-group{font-size:10.5px;font-weight:600;letter-spacing:.12em;text-transform:uppercase;color:var(--text3);padding:14px 12px 5px;user-select:none}
.sidebar-footer{margin-top:auto;padding:12px 8px 4px;font-size:11.5px;color:var(--text3);border-top:1px solid var(--border)}
.sidebar-footer a{color:var(--accent);text-decoration:none}
.main{flex:1;padding:26px 34px 60px;min-width:0;max-width:1500px;margin:0 auto;width:100%}
h2{font-size:21px;margin-bottom:18px;font-weight:700;letter-spacing:.01em}

/* ===== Dashboard platform cards ===== */
/* 仪表盘卡片：每行最多 4 个（平台已增到 7 个，auto-fit 会在宽屏摊成一行） */
.dash-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:14px}
.dash-card{background:var(--panel);border:1px solid var(--border);border-radius:var(--radius);padding:16px 18px;cursor:pointer;transition:border-color .2s,transform .2s}
.dash-card:hover{border-color:var(--accent);transform:translateY(-1px)}
.dash-name{font-size:13px;font-weight:600;color:var(--text2)}
.dash-stats{font-size:14px;color:var(--text);margin-top:8px;font-variant-numeric:tabular-nums}
/* 代理池全局策略：每行最多 4 张卡片（7 个上游，超出折行） */
.pp-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px 16px}
.pp-card{background:rgba(255,255,255,.025);border:1px solid var(--border);border-radius:var(--radius);padding:12px 14px;display:flex;flex-direction:column;gap:7px;min-width:0}
.pp-card label{font-size:12px;font-weight:600;color:var(--text2)}
.pp-card select{width:100%}
.pp-card .hint{font-size:11.5px;margin:0;line-height:1.45}
.stat-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:14px}
.stat-card{background:rgba(255,255,255,.025);border:1px solid var(--border);border-radius:var(--radius);padding:13px 16px}
.stat-name{font-size:12px;font-weight:600;color:var(--text2)}
.stat-line{font-size:13px;color:var(--text);margin-top:6px;font-variant-numeric:tabular-nums}
@keyframes rise{from{opacity:0;transform:translateY(10px)}to{opacity:1;transform:none}}

/* ===== Sections ===== */
.section{background:var(--panel);border:1px solid var(--border);border-radius:var(--radius);margin-bottom:22px;overflow:hidden;animation:rise .4s ease both}
.section-title{padding:13px 18px;border-bottom:1px solid var(--border);font-weight:600;font-size:14px;display:flex;align-items:center;gap:8px}
.section-title .sec-ico{width:17px;height:17px;display:inline-flex;align-items:center;justify-content:center;flex-shrink:0}
.section-title .sec-ico svg{width:15px;height:15px;stroke:var(--text2);fill:none;stroke-width:1.7;stroke-linecap:round;stroke-linejoin:round}
.section-body{padding:18px}

/* ===== Tables ===== */
.table-wrap{overflow-x:auto}

table{width:100%;border-collapse:collapse}
th,td{text-align:left;padding:10px 14px;border-bottom:1px solid var(--border);font-size:13px;white-space:nowrap}
/* 凭据表统一对齐（2026-12-02 用户定）：除账号列外，表头与数据全部居中。
   账号列用 :has(#tbody) 提高优先级，压过上面按 tbody 的通用 th 居中规则。 */
table.cred-grid th,table.cred-grid td{text-align:center}
table.cred-grid th:nth-child(2),table.cred-grid td:nth-child(2),
table:has(#accountTableBody) th:nth-child(2),
table:has(#ocKeysBody) th:nth-child(2),
table:has(#wbAccountsBody) th:nth-child(2),
table:has(#otherKeysBody) th:nth-child(2),
table:has(#freepiKeysBody) th:nth-child(2){text-align:left}
th{color:var(--text3);font-weight:600;font-size:11.5px;text-transform:uppercase;letter-spacing:.06em}
tbody tr{transition:.12s}
tbody tr:hover{background:rgba(255,255,255,.035)}
tbody tr:last-child td{border-bottom:none}

/* ===== 账号列昵称（cline 账号表 + WorkBuddy 账号表共用）===== */
.nick-cell{min-width:0;max-width:260px}
.nick-wrap{display:flex;align-items:center;gap:6px;min-width:0}
.nick-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.nick-sub{font-size:10px;color:var(--text3);margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.nick-pen{flex:none;display:inline-flex;cursor:pointer;color:var(--text3);opacity:0;transition:.12s;border:none;background:none;padding:2px;line-height:0}
tr:hover .nick-pen{opacity:.85}
.nick-pen:hover{opacity:1;color:var(--text1)}
.nick-input{width:150px;font-size:12.5px;padding:3px 8px;border:1px solid var(--border);border-radius:6px;background:var(--bg,#14161a);color:var(--text1)}
.nick-ok,.nick-no{flex:none;cursor:pointer;border:none;background:none;color:var(--text3);font-size:13px;line-height:1;padding:2px}
.nick-ok:hover{color:var(--success,#4ade80)}
.nick-no:hover{color:var(--danger,#f87171)}

/* ===== Proxy exclusion rules（平台/子平台级黑名单 + 上限，卡片网格）===== */
.pr-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
@media(max-width:1180px){.pr-grid{grid-template-columns:1fr}}
.pr-card{position:relative;border:1px solid var(--border);border-radius:var(--radius-sm);background:var(--panel);padding:9px 11px 10px;transition:.12s}
.pr-card:hover{border-color:var(--border-strong)}
.pr-card-sub{border-left:2px solid var(--border-strong)}
.pr-card-head{display:flex;align-items:center;gap:10px;justify-content:space-between;flex-wrap:wrap}
.pr-name{font-size:13px;font-weight:600;color:var(--text);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;min-width:60px}
.pr-ctl{display:inline-flex;align-items:center;gap:14px;flex-shrink:0}
.pr-capbox{display:inline-flex;align-items:center;gap:5px}
.pr-cap{width:46px;padding:3px 6px;border:1px solid var(--border);border-radius:6px;background:var(--bg2);color:var(--text);font:inherit;font-size:12.5px;text-align:center}
.pr-cap:focus{outline:none;border-color:var(--accent);box-shadow:var(--glow)}
.pr-unit{font-size:11px;color:var(--text3);white-space:nowrap}
.pr-switch{display:inline-flex;align-items:center;gap:6px;cursor:pointer;font-size:11.5px;color:var(--text2);white-space:nowrap;margin:0}
.pr-switch input{appearance:none;-webkit-appearance:none;width:30px;height:17px;border-radius:9px;background:var(--bg3);border:1px solid var(--border-strong);position:relative;cursor:pointer;transition:.15s;margin:0;flex-shrink:0}
.pr-switch input:checked{background:var(--btn-primary-bg);border-color:var(--btn-primary-bg)}
.pr-switch input::after{content:'';position:absolute;top:2px;left:2px;width:11px;height:11px;border-radius:50%;background:var(--text2);transition:.15s}
.pr-switch input:checked::after{left:15px;background:#fff}
.pr-tagbox{display:flex;flex-wrap:wrap;gap:5px;align-items:center;margin-top:8px;padding:5px 6px;border:1px solid var(--border);border-radius:6px;background:var(--bg2);min-height:33px;cursor:text;transition:.12s}
.pr-tagbox:hover{border-color:var(--border-strong)}
.pr-tagbox:focus-within{border-color:var(--accent);box-shadow:var(--glow)}
.pr-chip{display:inline-flex;align-items:center;gap:2px;padding:1px 2px 1px 9px;border-radius:999px;border:1px solid var(--border-strong);background:var(--bg3);font-size:11.5px;color:var(--text2);max-width:100%}
.pr-chip button{border:0;background:transparent;color:var(--text3);cursor:pointer;font-size:13px;line-height:1;padding:1px 4px;border-radius:50%}
.pr-chip button:hover{color:var(--danger);background:var(--panel)}
#platformBanChips .pr-chip{background:rgba(224,112,95,.14);border-color:rgba(224,112,95,.45);color:var(--danger)}
/* pr-chip-allex 批量追加框里「已在所有平台排除」的回显 chip：红色警示底
   （与网关设置封禁平台 chip 同款）+ 虚线边置灰与待追加选择区分开，
   × = 从所有平台批量取消（暂存，点保存才落盘） */
.pr-chip-sel,.pr-chip-allex{background:rgba(224,112,95,.14);border-color:rgba(224,112,95,.45);color:var(--danger)}
.pr-tagin{flex:1;min-width:100px;border:0;background:transparent;color:var(--text);font:inherit;font-size:12.5px;outline:none;padding:2px}
/* 只读点选框内的输入框不吃全局 input:focus 蓝圈（与 pr-tagbox:focus-within 辉光叠加成双圈） */
.pr-tagin:focus{box-shadow:none;border:0;outline:none}
.pr-anchor{position:relative}
.pr-menu{position:absolute;z-index:40;left:0;right:0;top:100%;margin-top:5px;max-height:220px;overflow-y:auto;border:1px solid var(--border-strong);border-radius:8px;background:var(--bg2);box-shadow:0 12px 28px rgba(0,0,0,.3)}
.pr-anchor.drop-up .pr-menu{top:auto;bottom:100%;margin-top:0;margin-bottom:5px}
.pr-opt{display:flex;justify-content:space-between;align-items:center;gap:10px;padding:6px 10px;font-size:12.5px;color:var(--text);cursor:pointer}
.pr-opt:hover{background:var(--bg3)}
.pr-opt-host{color:var(--text3);font-size:11px;flex-shrink:0}
.pr-opt-empty{padding:8px 10px;color:var(--text3);font-size:12px}
.pr-group{margin-top:10px;border:1px dashed var(--border-strong);border-radius:var(--radius-sm);padding:8px 10px 10px}
.pr-group-head{display:flex;align-items:center;gap:8px;cursor:pointer;user-select:none}
.pr-chev{width:13px;height:13px;stroke:var(--text2);fill:none;stroke-width:2;stroke-linecap:round;stroke-linejoin:round;transition:.15s;flex-shrink:0}
.pr-group.open .pr-chev{transform:rotate(90deg)}
.pr-group-name{font-size:13px;font-weight:600;color:var(--text)}
.pr-group-meta{font-size:11.5px;color:var(--text3)}
.pr-group-body{margin-top:9px;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
@media(max-width:1180px){.pr-group-body{grid-template-columns:1fr}}
.pr-none{font-size:12px;color:var(--text3)}
/* pb-menu 点选式多选下拉（封禁平台/批量追加排除共用）。打开时由 JS 挂到
   body 用 fixed 定位（pbMenuToggle）——.section 有 overflow:hidden + rise 动画
   层叠上下文，菜单留在 section 内会被裁剪/盖住（跨 section 下拉的两次踩坑）。
   背景必须不透明（--bg2），透明会把下方内容透出来（--card 在主题里不存在）。*/
.pb-menu{position:fixed;z-index:900;max-height:300px;overflow-y:auto;border:1px solid var(--border-strong);border-radius:8px;background:var(--bg2);box-shadow:0 12px 28px rgba(0,0,0,.3)}
.pb-row{display:flex;gap:9px;align-items:center;padding:7px 11px;font-size:12.5px;color:var(--text);cursor:pointer}
.pb-row:hover{background:var(--bg3)}
.pb-row input{width:auto;flex-shrink:0}
.pb-row-sub{padding-left:26px;color:var(--text2)}
.pb-foot{display:flex;gap:8px;padding:8px 10px;border-top:1px solid var(--border);position:sticky;bottom:0;background:var(--bg2)}
/* pb-box 点选开启器（只点击不开菜单，不做文本输入）：不要 :focus-within 辉光，
   hover 提示即可——辉光+蓝圈是「输入异常」观感的来源 */
.pb-box{cursor:pointer}
.pb-box:focus-within{border-color:var(--border-strong);box-shadow:none}
.pb-box .pr-tagin{cursor:pointer}
/* ===== Status badges ===== */
.status{display:inline-flex;align-items:center;gap:6px;padding:3px 10px;border-radius:999px;font-size:12px;font-weight:600}
.status.active{background:var(--status-active-bg);color:var(--accent2)}
.status.cooldown{background:var(--status-cooldown-bg);color:var(--amber)}
.status.expired{background:var(--status-expired-bg);color:var(--danger)}
.status.pending{background:var(--bg2);color:var(--text2)}
.status-dot.pending{background:var(--text3)}
.status-dot{width:7px;height:7px;border-radius:50%;display:inline-block}
.status-dot.active{background:var(--accent2)}
.status-dot.cooldown{background:var(--amber)}
.status-dot.expired{background:var(--danger)}
/* 凭据表格全列居中（2026-10-29 用户定）：9 平台账号/key 表的表头与内容。
   :has() 从 tbody 反选所在表的 thead；nick-wrap / wb-account 是 flex 容器，
   text-align 管不到，单独补 justify-content。 */
table:has(#accountTableBody) th, th,table:has(#ocKeysBody) th,table:has(#wbAccountsBody) th,table:has(#otherKeysBody) th,table:has(#wbShareBody) th,table:has(#freepiKeysBody) th,#accountTableBody td,#accountTableBody td,#ocKeysBody td,#wbAccountsBody td,#otherKeysBody td,#wbShareBody td,#freepiKeysBody td{text-align:center}
/* 账号/Key 列（各表第 2 列）：表头居中，内容左对齐（2026-10-29 用户定） */
#accountTableBody td:nth-child(2),#accountTableBody td:nth-child(2),#ocKeysBody td:nth-child(2),#wbAccountsBody td:nth-child(2):nth-child(2),#otherKeysBody td:nth-child(2),#freepiKeysBody td:nth-child(2){text-align:left}
/* 编辑账号弹窗（2026-11-20）：三平台共用；昵称上间距收紧 + key 眼睛/复制图标 */
.cred-edit-dlg .wb-dialog-body{padding:12px 18px 18px}
.cred-row{position:relative}
.cred-row input{width:100%;padding-right:72px}
.cred-row .cred-btn{position:absolute;top:50%;transform:translateY(-50%);width:26px;height:26px;padding:0;border:none;background:var(--bg3);border-radius:50%;display:inline-flex;align-items:center;justify-content:center;cursor:pointer;transition:.15s}
.cred-row .cred-btn svg{width:13px;height:13px;stroke:var(--text2);fill:none;stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
.cred-row .cred-btn:hover svg{stroke:var(--text)}
.cred-row .cred-btn.eye{right:32px}
.cred-row .cred-btn.copy{right:4px}
/* 权重优化弹窗：账号列左对齐（2026-11-20 用户定，与其余表名称列同风格） */
#wbShareBody td:nth-child(1){text-align:left}

/* ===== Buttons ===== */
.btn{display:inline-flex;align-items:center;justify-content:center;gap:6px;padding:7px 15px;border:1px solid var(--border);border-radius:var(--radius-sm);background:rgba(255,255,255,.04);color:var(--text);cursor:pointer;font-size:13px;transition:.15s;text-decoration:none;font-family:inherit;white-space:nowrap}
.btn:hover{background:rgba(255,255,255,.09);border-color:var(--border-strong)}
.btn:active{transform:none}
.btn svg{width:14px;height:14px;stroke:currentColor;fill:none;stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round;flex-shrink:0}
.btn-primary{background:var(--btn-primary-bg);border-color:transparent;color:#fff;font-weight:600}
.btn-primary:hover{background:var(--btn-primary-hover)}
.btn-success{background:var(--btn-success-bg);border-color:transparent;color:#fff;font-weight:600}
.btn-success:hover{background:var(--btn-success-hover)}
.btn-danger{border-color:rgba(224,112,95,.4);color:var(--danger);background:transparent}
.btn-danger:hover{background:rgba(224,112,95,.1);border-color:var(--danger)}
.btn-sm{padding:3px 10px;font-size:12px;border-radius:6px}
.btn-static:hover,.btn-static:focus{background:rgba(255,255,255,.04);border-color:var(--border)}
.btn-static.btn-primary:hover,.btn-static.btn-primary:focus{background:var(--btn-primary-bg);border-color:transparent}
.btn-static.btn-warn:hover,.btn-static.btn-warn:focus{background:var(--amber);border-color:var(--amber)}
.btn-sm svg{width:13px;height:13px}

/* ===== Forms ===== */
input,textarea,select{width:100%;padding:9px 13px;background:rgba(0,0,0,.25);border:1px solid var(--border);border-radius:var(--radius-sm);color:var(--text);font-size:13px;font-family:inherit;transition:.15s}
[data-theme="light"] input,[data-theme="light"] textarea,[data-theme="light"] select{background:#fff}
input::placeholder,textarea::placeholder{color:var(--text3)}
input:focus,textarea:focus,select:focus{outline:none;border-color:var(--accent);box-shadow:0 0 0 3px rgba(138,180,248,.12)}
textarea{resize:vertical;min-height:84px;font-family:'JetBrains Mono','Cascadia Code',Consolas,monospace;font-size:12px}
select{cursor:pointer;appearance:none;background-image:linear-gradient(45deg,transparent 50%,var(--text2) 50%),linear-gradient(135deg,var(--text2) 50%,transparent 50%);background-position:calc(100% - 18px) 55%,calc(100% - 13px) 55%;background-size:5px 5px;background-repeat:no-repeat;padding-right:32px}
.form-row{display:flex;gap:14px;align-items:flex-end;margin-bottom:14px;flex-wrap:wrap}
/* textarea 默认 inline 布局的基线空隙会让它在 flex-end 行里比旁边的
   select 高出几像素 —— 改 block 贴齐字段底边 */
.field textarea{display:block}
.form-row .field{flex:1;min-width:180px}
.form-row .field label{display:block;font-size:12px;color:var(--text2);margin-bottom:6px;font-weight:500}
.form-actions{display:flex;gap:10px;margin-top:10px;flex-wrap:wrap}
/* 出口绑定联想下拉（combobox） */
.eg-input{width:170px;font-size:12px;padding:5px 8px;border-radius:7px;border:1px solid var(--border-strong);background:var(--bg3);color:var(--text);cursor:pointer}
.eg-wrap{position:relative;display:inline-block;vertical-align:middle}
.eg-wrap.has-badge .eg-input{padding-right:52px}
.eg-wrap .eg-input:focus ~ .eg-badge{display:none}
.eg-badge{position:absolute;right:6px;top:50%;transform:translateY(-50%);font-size:10px;line-height:1;color:var(--bg);background:var(--bg2);border:1px solid transparent;border-radius:6px;padding:2px 5px;pointer-events:none;font-variant-numeric:tabular-nums;white-space:nowrap;font-weight:600;width:34px;text-align:center;box-sizing:border-box}
/* 宽度基准 = 两位数色签的自然宽度（34px）：个位数居中补白，三位数（.w3，
   如"100%"）收紧左右内边距塞进同一宽度，各档宽度恒定不随位数抖动 */
.eg-badge.w3,.eg-rate.w3{padding-left:2px;padding-right:2px}
/* 握手延迟徽标（.hs）恒定 right:46px（在线率槽位左侧）——只有延迟没有
   在线率时在线率位置空着，延迟徽标不右移。 */
.eg-badge.hs{right:46px}
.eg-wrap.has-hs .eg-input{padding-right:96px}
/* 在线率五档底色：≥80 绿 / ≥60 蓝 / ≥40 粉 / ≥20 黄 / 以下红。深色主题用
   粉彩底配深字、浅色主题用深底配浅字——文字取 var(--bg) 双主题皆可读 */
.eg-badge.t-green,.eg-rate.t-green,.pp-rate.t-green{background:var(--accent2)}
.eg-badge.t-blue,.eg-rate.t-blue,.pp-rate.t-blue{background:var(--accent)}
.eg-badge.t-pink,.eg-rate.t-pink,.pp-rate.t-pink{background:var(--pink)}
.eg-badge.t-yellow,.eg-rate.t-yellow,.pp-rate.t-yellow{background:var(--amber)}
.eg-badge.t-red,.eg-rate.t-red,.pp-rate.t-red{background:var(--danger)}
/* 代理健康表「优先国内」列滑块（2026-11-26 用户定）：关 = 全球、开 = 国内，
   开关绿色系一眼区分保留出口 */
.pp-zone-sw input:checked{background:rgba(34,197,94,.85);border-color:rgba(34,197,94,.85)}
.pp-zone-sw input:checked::after{background:#fff}
.pp-health-cell-c{text-align:center}
/* 代理健康表在线率：与下拉框同源的档位色，但不 floated/定宽，直接居中内联 */
.pp-rate{display:inline-block;font-size:11px;font-weight:600;line-height:1;color:var(--bg);border-radius:6px;padding:2px 6px;box-sizing:border-box;font-variant-numeric:tabular-nums;min-width:34px;text-align:center}
.pp-rate.w3{padding-left:2px;padding-right:2px}
.eg-input:focus{outline:none;border-color:var(--accent)}
.eg-menu{position:absolute;z-index:1200;background:var(--bg2);border:1px solid var(--border-strong);border-radius:8px;box-shadow:0 8px 24px rgba(0,0,0,.35);max-height:260px;overflow-y:auto;min-width:220px}
.eg-item{position:relative;padding:6px 10px;font-size:12px;cursor:pointer;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.eg-item:hover{background:rgba(138,180,248,.15)}
.eg-item.active{background:rgba(138,180,248,.22)}
/* 菜单项右侧双标签改绝对定位固定槽位：在线率恒定最右（right:6px），握手
   延迟（.hs-tag）恒定 right:46px——只有延迟时在线率位置空着，延迟不右移。
   原 float:right 布局下单徽标会贴到最右，槽位不固定。含标签的项由
   .has-rates 预留右侧空间，避免文字 ellipsis 压到标签下面。 */
.eg-rate{position:absolute;right:6px;top:50%;transform:translateY(-50%);color:var(--bg);font-variant-numeric:tabular-nums;font-size:11px;font-weight:600;line-height:1;border-radius:6px;padding:2px 6px;width:34px;text-align:center;box-sizing:border-box;white-space:nowrap}
.eg-rate.hs-tag{right:46px}
.eg-item.has-rates{padding-right:96px}
.eg-item.eg-hint{cursor:default;color:var(--text3)}
.eg-item.eg-hint:hover{background:none}
.flex{display:flex;align-items:center;gap:8px}
.text-right{text-align:right}
.inline-flex{display:inline-flex;align-items:center;gap:6px}
.justify-between{display:flex;justify-content:space-between;align-items:center;gap:10px;flex-wrap:wrap}
.hint{font-size:12px;color:var(--text2);margin-top:8px;line-height:1.6}
.hint strong{color:var(--text)}

/* ===== Dashboard: endpoints ===== */
.endpoint-list{display:flex;flex-direction:column;gap:8px}
.endpoint{display:flex;align-items:center;gap:12px;padding:9px 13px;background:rgba(255,255,255,.025);border:1px solid var(--border);border-radius:8px;flex-wrap:wrap}
.endpoint code{background:rgba(138,180,248,.08);border:1px solid rgba(138,180,248,.2);color:var(--accent);padding:3px 10px;border-radius:6px;font-size:11.5px;white-space:nowrap}
.endpoint span{font-size:12px;color:var(--text2);flex:1;min-width:160px}
.danger-zone{border-color:rgba(224,112,95,.28)}
.danger-zone .section-title{color:var(--danger)}
.auto-pill{font-size:11px;color:var(--text2);background:rgba(255,255,255,.05);border:1px solid var(--border);border-radius:999px;padding:2px 10px;white-space:nowrap}
.auto-pill.paused{color:var(--text3);border-color:var(--border)}

/* ===== Toast ===== */
/* 通知条：顶部居中悬浮，不顶格贴边，与页头留出呼吸空隙 */
.toast{position:fixed;top:18px;left:50%;padding:12px 22px;border-radius:12px;color:#fff;z-index:9999;opacity:0;transform:translate(-50%,-14px) scale(.97);transition:.3s cubic-bezier(.2,.9,.3,1.2);font-size:13px;max-width:520px;backdrop-filter:blur(12px);border:1px solid rgba(255,255,255,.14);box-shadow:0 12px 40px rgba(2,6,23,.5);white-space:pre-line;text-align:center;user-select:text}
.toast.show{opacity:1;transform:translate(-50%,0)}
.toast.success{background:#2b5a44}.toast.error{background:#7a3a30}
.toast.info{background:#31465e}
.toast.warning{background:#6e5619}
/* 拖拽排序：拖拽中的行半透明 + 顶部细高亮，落点感知 */
tr.row-dragging{opacity:.45;box-shadow:inset 0 2px 0 var(--accent)}
tr[draggable="true"]{cursor:grab}
tr[draggable="true"]:active{cursor:grabbing}

/* ===== Misc ===== */
.loading{display:inline-block;width:14px;height:14px;border:2px solid var(--text3);border-top-color:var(--accent);border-radius:50%;animation:spin .7s linear infinite;vertical-align:-2px}
@keyframes spin{to{transform:rotate(360deg)}}
.empty{padding:30px;text-align:center;color:var(--text2)}
.empty-state{padding:44px 20px;text-align:center;color:var(--text2)}
.empty-state .icon{font-size:40px;margin-bottom:10px;display:block;opacity:.8}
/* ===== Multi-select (Other models) ===== */
.multi-select{position:relative;max-width:100%}
.multi-select .ms-toggle{width:100%;text-align:left;background:var(--bg2,#131519);border:1px solid var(--border);border-radius:6px;color:var(--text);padding:8px 10px;cursor:pointer;font-size:13px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.multi-select.drop-up .ms-panel{top:auto;bottom:calc(100% + 4px)}
/* ---- 子平台管理弹窗：可拖动排序的行 ---- */
.mg-row{display:flex;align-items:center;gap:10px;padding:8px 10px;margin-bottom:6px;
  background:var(--bg2,#131519);border:1px solid var(--border);border-radius:8px;cursor:grab}
.mg-row.dragging{opacity:.45;cursor:grabbing}
.mg-row.dragover{border-color:var(--accent);box-shadow:0 0 0 1px var(--accent) inset}
.mg-handle{flex:0 0 auto;color:var(--muted-fg,#8b93a1);cursor:grab;font-size:13px;letter-spacing:-2px;user-select:none;padding:0 2px}
.mg-name{flex:0 0 auto;font-weight:600;max-width:180px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.mg-prefix{flex:0 0 auto;font-family:'JetBrains Mono',Consolas,monospace;font-size:12px;color:var(--accent)}
.mg-meta{flex:1 1 auto;min-width:0;font-size:11px;color:var(--muted-fg,#8b93a1);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.mg-row .btn{flex:0 0 auto}
.mg-empty{padding:14px;text-align:center;color:var(--muted-fg,#8b93a1);font-size:12px}
.multi-select .ms-panel{position:absolute;z-index:60;top:calc(100% + 4px);left:0;right:0;background:var(--bg2,#131519);border:1px solid var(--border-strong);;border-radius:8px;box-shadow:0 8px 24px rgba(0,0,0,.25);overflow:hidden}
.multi-select .ms-search{padding:8px 10px;border-bottom:1px solid var(--border)}
.multi-select .ms-search input{width:100%;background:transparent;border:none;outline:none;color:var(--text);font-size:13px}
.multi-select .ms-list{max-height:260px;overflow-y:auto;padding:6px 0}
.multi-select .ms-item{display:flex;gap:8px;align-items:center;padding:6px 12px;cursor:pointer;font-size:13px;white-space:nowrap}
.multi-select .ms-item:hover{background:var(--bg2)}
.multi-select .ms-item>input[type=checkbox]{width:auto;flex:0 0 auto;margin:0;padding:0;accent-color:var(--accent)}
.multi-select .ms-item span{flex:1 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis}
.multi-select .ms-del{flex:0 0 auto;margin-left:auto;background:none;border:none;color:var(--text3);font-size:15px;line-height:1;cursor:pointer;padding:2px 6px;border-radius:4px}
.multi-select .ms-del:hover{color:var(--danger);background:var(--danger-dim,rgba(224,112,95,.12))}
.multi-select .ms-empty{padding:10px 12px;color:var(--text2);font-size:12px}
dialog .field label{display:block;font-size:12px;color:var(--text2);margin-bottom:5px}
.key-display{background:rgba(0,0,0,.3);padding:9px 13px;border-radius:var(--radius-sm);border:1px solid var(--border);font-family:'JetBrains Mono','Cascadia Code',Consolas,monospace;font-size:12px;word-break:break-all;cursor:pointer;transition:.15s}
.key-display:hover{border-color:var(--accent)}
.model-tag{display:inline-block;padding:2px 9px;border-radius:6px;font-size:11px;background:rgba(255,255,255,.06);color:var(--text2);margin:2px;letter-spacing:.02em}
.model-tag.free{border:1px solid rgba(126,226,168,.35);color:var(--accent2);background:rgba(126,226,168,.07)}
.model-tag.context-1m{border:1px solid rgba(138,180,248,.45);color:var(--accent);background:rgba(138,180,248,.12)}
.theme-toggle{display:inline-flex;align-items:center;gap:5px;padding:4px 9px;border:1px solid var(--border);border-radius:7px;background:rgba(255,255,255,.04);color:var(--text2);cursor:pointer;font-size:12px;transition:.15s;font-family:inherit}
.theme-toggle:hover{color:var(--text);background:rgba(255,255,255,.09)}
[data-theme="dark"] .theme-toggle .light-label{display:none}
body:not([data-theme="dark"]) .theme-toggle .dark-label{display:none}
.probe-pill{font-size:11px;color:var(--text3)}

/* ===== WorkBuddy integrated console ===== */
.wb-toolbar{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.wb-switch{display:inline-flex;align-items:center;gap:8px;min-height:34px;font-size:13px;color:var(--text);cursor:pointer}
.wb-switch input{width:auto;padding:0;accent-color:var(--accent)}
/* 导入弹窗沿用启用状态的滑动开关（iOS 样式，选中紫色；与截图参考一致） */
.imp-keep-row{display:flex;align-items:center;justify-content:space-between;gap:10px;font-size:13px;color:var(--text);cursor:pointer;min-height:26px}
.imp-tgl{position:relative;display:inline-block;width:40px;height:22px;flex-shrink:0}
.imp-tgl input{position:absolute;opacity:0;width:0;height:0}
.imp-tgl i{position:absolute;inset:0;border-radius:999px;background:var(--border-strong);transition:background .15s}
.imp-tgl i::before{content:'';position:absolute;left:3px;top:3px;width:16px;height:16px;border-radius:50%;background:#fff;box-shadow:0 1px 2px rgba(0,0,0,.25);transition:transform .15s}
.imp-tgl input:checked+i{background:#5b5bd6}
.imp-tgl input:checked+i::before{transform:translateX(18px)}
.wb-config-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:22px 28px}
.wb-config-group{min-width:0}
.wb-config-group h3{font-size:13px;font-weight:650;color:var(--text);margin-bottom:12px;padding-bottom:8px;border-bottom:1px solid var(--border)}
.wb-field{display:grid;grid-template-columns:minmax(112px,.8fr) minmax(120px,1.2fr);gap:12px;align-items:center;margin:9px 0}
.wb-field label{font-size:12px;color:var(--text2)}
.wb-field input,.wb-field select{min-width:0}
.wb-account{display:flex;align-items:center;gap:7px;min-width:0;max-width:150px}
.wb-account-main{min-width:0;flex:1}
.wb-account-name{font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.wb-account-id{font-size:11px;color:var(--text3);font-family:'JetBrains Mono',Consolas,monospace;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.wb-usage{font-family:'JetBrains Mono',Consolas,monospace;font-size:11.5px;color:var(--text2)}
.wb-action-group{display:flex;gap:6px;justify-content:flex-end;flex-wrap:wrap}
dialog{position:fixed;inset:0;margin:auto;width:min(720px,calc(100vw - 32px));max-height:calc(100vh - 48px);overflow:auto;padding:0;border:1px solid var(--border-strong);border-radius:8px;background:var(--bg2);color:var(--text);box-shadow:0 24px 70px rgba(0,0,0,.48)}
dialog.wb-wide{width:min(1080px,calc(100vw - 32px))}
dialog::backdrop{background:rgba(0,0,0,.62);backdrop-filter:blur(3px)}
.toast[popover]{position:fixed;inset:18px auto auto 50%;margin:0;border:1px solid rgba(255,255,255,.14);color:#fff;pointer-events:auto;user-select:text;cursor:text}
/* toast 文本可鼠标滑选复制（2026-11-02 用户定）：popover 原先 pointer-events:none
   导致选不中文字。代价是展示期间 toast 会挡住其下方点击——弹窗短命（3.5s），
   可接受；点击 toast 本体不关闭，等它自然消失。 */
.wb-dialog-head{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:14px 18px;border-bottom:1px solid var(--border);font-weight:650}
.wb-dialog-body{padding:18px}
.wb-dialog-actions{display:flex;gap:8px;flex-wrap:wrap;margin-top:16px}
.wb-link-row{display:flex;gap:8px;margin-top:10px}
.wb-link-row input{min-width:0}
/* misakano 添加账号弹窗 tab 切换（2026-12-01 统一三平台弹窗）*/
.mk-tabs{display:flex;gap:6px;margin-bottom:12px}
.mk-tab{padding:5px 12px;border:1px solid var(--border);border-radius:var(--radius-sm);background:transparent;color:var(--text2);cursor:pointer;font-size:12.5px}
.mk-tab.on{border-color:var(--accent);color:var(--accent);background:rgba(138,180,248,.08)}
.wb-task-actions{display:flex;gap:8px;flex-wrap:wrap;justify-content:flex-end}
.wb-pk-card{border:1px solid var(--border);border-radius:8px;padding:14px;background:rgba(255,255,255,.025);margin-bottom:16px}
.wb-pk-head{display:flex;align-items:baseline;justify-content:space-between;gap:12px;flex-wrap:wrap}
.wb-pk-name{font-weight:650;font-size:15px}
.wb-pk-big{font-size:26px;font-weight:700;font-variant-numeric:tabular-nums;margin-top:10px}
.wb-pk-sub{font-size:12px;color:var(--text2);margin-top:2px}
.wb-pk-mix{display:flex;height:8px;overflow:hidden;border-radius:999px;background:var(--bg3);margin-top:12px}
.wb-pk-mix i{display:block;min-width:2px}
.wb-pk-legend{display:flex;gap:8px 14px;flex-wrap:wrap;margin-top:10px;font-size:12px;color:var(--text2)}
.wb-pk-legend span{display:inline-flex;align-items:center;gap:6px}
.wb-pk-legend i{width:8px;height:8px;border-radius:2px;flex:none}
.wb-todo-group{border:1px solid var(--border);border-radius:8px;padding:12px;margin:10px 0;background:rgba(255,255,255,.02)}
.wb-todo-title{display:flex;align-items:center;gap:8px;font-weight:650;cursor:pointer;list-style:none}
.wb-todo-title::-webkit-details-marker{display:none}
.wb-todo-title::before{content:'▶';font-size:10px;color:var(--text3);transition:transform .15s}
.wb-todo-group[open] .wb-todo-title::before{transform:rotate(90deg)}
.wb-todo-title .auto-pill{margin-left:auto}
.wb-todo-row{display:flex;align-items:flex-start;gap:10px;padding:7px 0;border-top:1px solid var(--border)}
.wb-todo-row:first-of-type{border-top:0}
.wb-todo-row .nm{flex:1;min-width:0}
.wb-todo-row .id{font-size:11px;color:var(--text3);font-family:'JetBrains Mono',Consolas,monospace}

/* ===== Responsive ===== */
@media (max-width:980px){
  .layout{flex-direction:column}
  .sidebar{width:100%;height:auto;position:sticky;top:0;flex-direction:row;align-items:center;padding:10px 12px;overflow-x:auto;gap:4px;z-index:50}
  .sidebar h1{display:flex;align-items:center;border-bottom:none;margin:0;padding:0 6px 0 0;gap:6px;font-size:13px;white-space:nowrap}
  .sidebar h1 .brand-name{display:none}
  .sidebar .nav-item{padding:7px 11px;white-space:nowrap}
  .sidebar .nav-item.active::before{display:none}
  .nav-group{display:none}
  .sidebar .theme-toggle{margin-left:4px}
  .sidebar-footer{display:none}
  .main{padding:20px 16px 48px}
  .dash-grid,.stat-grid,.pp-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
}
@media (max-width:560px){
  h2{font-size:18px}
  .dash-grid,.stat-grid,.pp-grid{grid-template-columns:1fr}
  .section-title{padding:11px 14px}
  .section-body{padding:14px}
  .form-row .field{min-width:100%}
  .wb-config-grid{grid-template-columns:1fr}
  .wb-field{grid-template-columns:1fr;gap:5px}
  .wb-toolbar{width:100%;justify-content:flex-start}
}
/* 账号表暂存编辑：有未保存修改的行高亮，对应平台的"保存"按钮加描边提醒 */
.tr-dirty > td{background:rgba(234,179,8,.09)}
.dirty-hint{box-shadow:0 0 0 2px var(--accent)}
.btn-warn{background:var(--amber);border-color:var(--amber);color:#1a1a1a;font-weight:600}
.only-router-notice{background:rgba(240,160,32,.12);border:1px solid var(--amber);border-radius:8px;padding:8px 12px;margin:0 0 14px;font-size:13px;color:var(--text1)}
/* 凭据列表折叠（六平台统一）：details 原生开合；JS 仅做 localStorage 状态记忆 */
.cred-fold summary{cursor:pointer;padding:4px 8px;font-size:12px;font-weight:600;color:var(--text3);user-select:none;list-style:none;display:flex;align-items:center;gap:6px}
.cred-fold summary::-webkit-details-marker{display:none}
.cred-fold summary::before{content:'▸';transition:transform .15s;display:inline-block}
.cred-fold[open] summary::before{transform:rotate(90deg)}
.cred-fold summary:hover{color:var(--text1)}
.btn-warn:hover{filter:brightness(1.1);background:var(--amber);border-color:var(--amber)}
</style>
</head>
<body>
<div class="layout">
<div class="sidebar">
<h1><span class="logo"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 3 14h7l-1 8 10-12h-7l1-8z"/></svg></span><span class="brand-name">AFree Proxy</span><button class="theme-toggle" id="langBtn" onclick="toggleLang()" title="Switch language / 切换语言" style="margin-left:6px"></button><button class="theme-toggle" onclick="toggleTheme()" title="Toggle theme"><span class="icon" id="themeIcon"></span><span class="light-label">Light</span><span class="dark-label">Dark</span></button></h1>
<div class="nav-item active" data-tab="dashboard"><span class="nav-ico"><svg viewBox="0 0 24 24"><rect x="3" y="3" width="7" height="9" rx="1.5"/><rect x="14" y="3" width="7" height="5" rx="1.5"/><rect x="14" y="12" width="7" height="9" rx="1.5"/><rect x="3" y="16" width="7" height="5" rx="1.5"/></svg></span> Dashboard</div>
<div class="nav-group">Account pool</div>
`

const head1bHTML = `<div class="nav-group">Services</div>
<div class="nav-item" data-tab="proxypool"><span class="nav-ico"><svg viewBox="0 0 24 24"><circle cx="12" cy="5" r="2.5"/><circle cx="5" cy="19" r="2.5"/><circle cx="19" cy="19" r="2.5"/><path d="M12 7.5v4m0 0-5.5 5m5.5-5 5.5 5"/></svg></span> Proxy pool</div>
<div class="nav-item" data-tab="settings"><span class="nav-ico"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.7 1.7 0 0 0-1.87-.34 1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09a1.7 1.7 0 0 0-1-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.7 1.7 0 0 0 .34-1.87 1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09a1.7 1.7 0 0 0 1.55-1 1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.7 1.7 0 0 0 1.87.34h0a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.55h0a1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.7 1.7 0 0 0-.34 1.87v0a1.7 1.7 0 0 0 1.55 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.55 1z"/></svg></span> Gateway settings</div>
<div class="nav-item" data-tab="combos"><span class="nav-ico"><svg viewBox="0 0 24 24"><path d="M8 3v5a4 4 0 0 1-4 4 4 4 0 0 1 4 4v5M16 3v5a4 4 0 0 0 4 4 4 4 0 0 0-4 4v5"/></svg></span> Custom aliases</div>
<div class="nav-item" data-tab="logs"><span class="nav-ico"><svg viewBox="0 0 24 24"><path d="M8 6h13M8 12h13M8 18h13"/><path d="M3 6h.01M3 12h.01M3 18h.01"/></svg></span> Request logs</div>
<div class="sidebar-footer">
  <div data-i18n="footer_admin_panel">Admin panel: /admin/</div>
  <div><span data-i18n="footer_api_address">API address:</span> <span id="footerApiAddr">http://127.0.0.1:3457</span></div>
</div>
</div>

<div class="main">

<div id="tab-dashboard" class="tab-panel">
<h2>Dashboard</h2>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/></svg></span> Platform overview</div>
  <div class="section-body">
    <div class="dash-grid">
      <div class="dash-card" onclick="switchTab('accounts')">
        <div class="dash-name">Cline</div>
        <div class="dash-stats" id="dashCline">-</div>
      </div>
      <div class="dash-card" onclick="switchTab('freepi')">
        <div class="dash-name">FreePI</div>
        <div class="dash-stats" id="dashFreepi">-</div>
      </div>
      <div class="dash-card" onclick="switchTab('opencode')">
        <div class="dash-name">OpenCode</div>
        <div class="dash-stats" id="dashOc">-</div>
      </div>
      <div class="dash-card" onclick="switchTab('workbuddy')">
        <div class="dash-name">WorkBuddy</div>
        <div class="dash-stats" id="dashWb">-</div>
      </div>
      <div class="dash-card" onclick="switchTab('loomy')">
        <div class="dash-name">Loomy</div>
        <div class="dash-stats" id="dashLoomy">-</div>
      </div>
      <div class="dash-card" onclick="switchTab('xhxwork')">
        <div class="dash-name">XhxWork</div>
        <div class="dash-stats" id="dashXhxwork">-</div>
      </div>
      <div class="dash-card" onclick="switchTab('traework')">
        <div class="dash-name">TraeWork</div>
        <div class="dash-stats" id="dashTraework">-</div>
      </div>
      <div class="dash-card" onclick="switchTab('other')">
        <div class="dash-name">Other</div>
        <div class="dash-stats" id="dashOther">-</div>
      </div>
    </div>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M4 20v-8m5 8V8m5 12v-5m5 5V4"/><path d="M3 21h18"/></svg></span> Request statistics</div>
  <div class="section-body">
    <div class="stat-grid">
      <div class="stat-card"><div class="stat-name">Cline</div><div class="stat-line" id="reqCline">-</div></div>
      <div class="stat-card"><div class="stat-name">FreePI</div><div class="stat-line" id="reqFreepi">-</div></div>
      <div class="stat-card"><div class="stat-name">OpenCode</div><div class="stat-line" id="reqZen">-</div></div>
      <div class="stat-card"><div class="stat-name">WorkBuddy</div><div class="stat-line" id="reqWb">-</div></div>
      <div class="stat-card"><div class="stat-name">Loomy</div><div class="stat-line" id="reqLoomy">-</div></div>
      <div class="stat-card"><div class="stat-name">XhxWork</div><div class="stat-line" id="reqXhxwork">-</div></div>
      <div class="stat-card"><div class="stat-name">TraeWork</div><div class="stat-line" id="reqTraework">-</div></div>
      <div class="stat-card"><div class="stat-name">Other</div><div class="stat-line" id="reqOther">-</div></div>
    </div>
    <div class="hint" style="margin:10px 0 0" id="reqStatsHint">Counted since process start.</div>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M9 12h6M12 9v6"/><circle cx="12" cy="12" r="9"/></svg></span> Endpoints</div>
  <div class="section-body">
    <div class="endpoint-list">
      <div class="endpoint"><code>POST /v1/chat/completions</code><span>OpenAI Chat format — works with most tools out of the box</span></div>
      <div class="endpoint"><code>POST /v1/messages</code><span>Anthropic Messages format — for Claude Code / Cline and similar clients</span></div>
      <div class="endpoint"><code>POST /v1/responses</code><span>OpenAI Responses format — for Cursor and similar clients</span></div>
      <div class="endpoint"><code>GET /v1/models</code><span>Model list</span></div>
    </div>
  </div>
</div>
</div>

`

const poolTabHTML = `<div id="tab-proxypool" class="tab-panel" style="display:none">
<h2>Proxy pool</h2>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><circle cx="12" cy="5" r="2.5"/><circle cx="5" cy="19" r="2.5"/><circle cx="19" cy="19" r="2.5"/><path d="M12 7.5v4m0 0-5.5 5m5.5-5 5.5 5"/></svg></span> Egress proxies</div>
  <div class="section-body">
    <div class="hint" style="margin-bottom:10px" data-i18n="proxy_list_hint">One proxy per line: http://user:pass@host:port or socks5://host:port#alias. All upstreams share this list; unhealthy proxies are skipped automatically.</div>
    <div class="hint" style="margin-bottom:10px" data-i18n="alias_is_a_proxies_identity">The alias (#name) is a proxy's identity — re-binding survives alias-preserving URL changes.</div>
    <div class="hint" style="margin-bottom:10px">When a subscription URL is set, this list is managed by the subscription and read-only; it serves as the fallback pool while a fetch fails.</div>
    <div class="form-row">
      <div class="field" style="flex:3"><label>Proxy list</label>
        <textarea id="ppProxies" rows="4" placeholder="one per line: socks://b64(user:pass)@host:port#alias, socks5://user:pass@host:port#alias or http://host:port"></textarea>
      </div>
      <div class="field" style="flex:1"><label>Proxy selection strategy</label>
        <select id="ppStrategy"><option value="round_robin">Round-robin (round_robin)</option><option value="random">Random (random)</option><option value="fill">Fill (fill)</option></select>
      </div>
    </div>
    <div class="form-row">
      <div class="field" style="flex:3"><label>Subscription URL</label>
        <input id="ppSubURL" oninput="syncProxyListEditable()" placeholder="http://10.10.10.5:12321/proxy/socks.txt — the pool is then managed by this subscription; leave empty to edit the list manually">
      </div>
      <div class="field" style="flex:1"><label>Update frequency (cron)</label>
        <div style="display:flex;gap:8px;align-items:center">
          <input id="ppSubCron" placeholder="*/30 * * * * (min hour day month weekday)" style="flex:1;min-width:0">
          <button class="btn" id="ppSubUpdateBtn" onclick="triggerProxySubUpdate()" style="white-space:nowrap" data-i18n="update_now">Update now</button>
        </div>
      </div>
    </div>
    <div id="ppSubUpdateResult" style="margin:-6px 0 10px;font-size:12px;min-height:14px"></div>
    <div class="hint" style="margin-bottom:10px" data-i18n="subscription_merges_by_alias">Subscription refresh merges by remark name: existing aliases get URL updates, new aliases are appended, aliases missing from the subscription are removed. Fetch failures keep the current pool.</div>
    <div class="form-actions"><button class="btn btn-primary" onclick="saveProxyPool()" data-i18n="save_proxy_pool">Save config</button><button class="btn btn-success" id="ppTestAllBtn" onclick="testAllCredentialPlatforms()" title="Run the batch test once on every platform's credential list (Cline / FreePI / OpenCode / TraeWork / xhxwork / loomy / Other / WorkBuddy), one platform at a time" data-i18n="test_all_credentials">Test all credentials</button></div>
  </div>
</div>
<div class="section" style="overflow:visible">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M4 5h16M4 12h10M4 19h7"/></svg></span> Proxy exclusion rules</div>
  <div class="section-body">
    <div style="margin-bottom:12px">
      <div style="font-size:12px;color:var(--text2);margin-bottom:6px" data-i18n="zone_realms_hint">CN platform declaration: pick which platforms count as CN-domain — their credentials become eligible for zone:cn exits. WorkBuddy has CN/Intl sub-options matching credential realms; unpicked platforms never use reserved exits.</div>
      <div style="display:flex;gap:10px;align-items:flex-start;margin-bottom:10px">
        <div style="flex:1;position:relative">
          <div class="pr-tagbox pb-box" id="zoneRealmBox" style="margin-top:0;min-height:34px" onclick="toggleZoneRealmMenu(event)">
            <span id="zoneRealmChips" style="display:contents"></span>
            <input class="pr-tagin" readonly placeholder="点击选择国内平台…" data-i18n-placeholder="pick_cn_platforms">
          </div>
          <div id="zoneRealmMenu" class="pb-menu" style="display:none"></div>
        </div>
        <div style="display:flex;gap:8px;margin-top:2px">
          <button class="btn btn-sm btn-warn btn-static" onclick="resetZoneRealms()" data-i18n="discard">Discard</button>
        </div>
      </div>
    </div>
    <div class="hint" style="margin-bottom:14px" data-i18n="Blacklist, binding cap and manual cooldown apply only to batch operations — one-click bind and reorder-by-latency. WorkBuddy CN-domain accounts are excluded, and the proxies they hold are never reassigned within their platform. Manual bindings and runtime routing are unrestricted.">Blacklist, binding cap and manual cooldown apply only to batch operations — one-click bind and reorder-by-latency. WorkBuddy CN-domain accounts are excluded, and the proxies they hold are never reassigned within their platform. Manual bindings and runtime routing are unrestricted.</div>
    <div style="margin-top:12px;border-top:1px solid var(--border);padding-top:12px;margin-bottom:12px">
      <div style="display:flex;gap:10px;align-items:flex-start">
        <div style="flex:1;position:relative">
          <div class="pr-tagbox" id="ppBulkBox" style="margin-top:0;min-height:38px" onclick="ppBulkBoxClick(event)">
            <span id="ppBulkChips" style="display:contents"></span>
            <input class="pr-tagin" id="ppBulkIn" placeholder="Search and add a proxy…" data-i18n-placeholder="search_and_add_a_proxy" onfocus="ppBulkFocus()" oninput="ppBulkInput(this.value)" onkeydown="ppBulkKey(event)">
          </div>
          <div id="ppBulkMenu" class="pb-menu" style="display:none"></div>
        </div>
        <div style="display:flex;gap:8px;margin-top:6px">
          <button class="btn btn-sm btn-warn btn-static" id="ppBulkResetBtn" style="white-space:nowrap" onclick="ppBulkReset()" title="Discard staged exclusions and reload the last saved state" data-i18n="discard">Discard</button>
        </div>
      </div>
    </div>
    <div id="ppRulesBody"><div class="pr-none" style="padding:10px 12px">Loading...</div></div>
    <div class="form-actions" style="margin-top:12px">
      <label class="pr-switch" style="display:inline-flex;align-items:center;gap:6px;cursor:pointer" title="Differential auto-exclusion (off by default): when a platform-scoped cooldown fires, the exit is probed against the latency target; if the exit is reachable while other exits still reach the failing upstream host, the exit is added to that platform's exclusion rules and every credential bound to it is rebound to a replacement chosen from the pool tail-first with same-region preference." data-i18n-title="auto_exclude_hint">
        <input type="checkbox" id="ppAutoFailover">
        <span data-i18n="auto_exclude">Auto exclude</span>
      </label>
      <button class="btn btn-primary" onclick="saveProxyRules()" data-i18n="save_proxy_exclusion_rules">Save config</button>
      <span style="flex:1"></span>
      <span class="pr-capbox" title="Proxies at or below this latency (seconds) keep their current binding and are skipped by reordering; slower ones are refilled from the pool. Saved on change.">
        <span class="pr-unit" data-i18n="keep_latency">Keep latency ≤</span>
        <input class="pr-cap" id="ppReorderKeepSec" type="number" min="0" max="600" step="0.1" value="8.0" style="width:56px" onchange="saveReorderKeepSec(this.value)">
        <span class="pr-unit">s</span>
      </span>
      <span class="pr-capbox">
        <span class="pr-unit" data-i18n="reorder_cron">Auto reorder</span>
        <input class="mono" id="ppReorderCron" type="text" placeholder="0 4 * * *" style="width:110px" spellcheck="false" onchange="saveReorderCron(this.value)">
      </span>
      <button class="btn btn-success" onclick="openReorderDlg()" data-i18n="reorder_credential_proxies_by_latency">Reorder credential proxies by latency</button>
    </div>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg></span> Global policy</div>
  <div class="section-body">
    <div class="pp-grid">
      <div class="pp-card">
        <label>Cline</label>
        <select id="ppCline"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">Cline accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card">
        <label>FreePI</label>
        <select id="ppFreepi"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">FreePI keys without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card">
        <label>OpenCode</label>
        <select id="ppZen"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">OpenCode keys without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card">
        <label>WorkBuddy</label>
        <select id="ppWb"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">WorkBuddy accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card">
        <label>Loomy</label>
        <select id="ppLoomy"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">Loomy accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card">
        <label>XhxWork</label>
        <select id="ppXhxwork"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">XhxWork accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card">
        <label>TraeWork</label>
        <select id="ppTraework"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">TraeWork accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card">
        <label>Other</label>
        <select id="ppOther"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">Other sub-platform keys without proxy bindings follow this switch.</div>
      </div>
    </div>
    <div class="form-actions"><button class="btn btn-primary" onclick="saveGlobalPolicy()" data-i18n="save">Save</button></div>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><rect x="3" y="11" width="18" height="10" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg></span> Proxy isolation (identity ↔ exit binding)</div>
  <div class="section-body">
    <div class="form-row">
      <div class="field"><label>Isolation mode</label>
        <div style="display:flex;gap:6px;align-items:center">
          <select id="ppIsolation" style="flex:1">
            <option value="true">Enabled (default) — bound identities only ever use their bound exits</option>
            <option value="false">Disabled — ignore bindings; exits rotate per the strategy above (direct when pool off)</option>
          </select>
          <label style="display:flex;gap:6px;align-items:center;white-space:nowrap;margin:0">
            <input type="checkbox" id="ppBackupEnabled" style="width:auto;padding:0;accent-color:var(--accent)">
            Enable backup proxies
          </label>
        </div>
      </div>
    </div>
    <div class="hint" data-i18n="proxy_isolation_hint">Proxy isolation: each credential only egresses via its bound exits; when none is available it is skipped — never another exit or direct. Forced on when PROXY_ISOLATION=true.</div>
    <div class="hint" id="ppIsolationHint" style="margin-top:4px"></div>
    <div class="hint" id="ppBackupHint" style="margin-top:4px">Backup proxy — off by default: every identity uses its main proxy only; a cooling or removed main proxy is skipped for that round. On: the backup proxy serves as the fallback for the main one.</div>
    <div class="form-actions"><button class="btn btn-primary" onclick="saveIsolationOptions()" data-i18n="save">Save</button></div>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M3 17l5-6 4 3 4-7 5 4"/><path d="M3 21h18"/></svg></span> Proxy health<span style="flex:1"></span><input id="ppTestTarget" class="mono" style="width:230px;padding:3px 8px;font-size:11px;margin-right:6px" spellcheck="false" onchange="saveProxyTestTarget(this)" placeholder="https://www.gstatic.com/generate_204"><button class="btn btn-sm" id="ppTestBtn" onclick="runProxyLatencyTest(this)" title="Send up to 3 HTTPS probes per exit to the target in the input box (default www.gstatic.com/generate_204) through the same dial stack as real traffic; shows the min latency of successful samples and feeds the online-rate and handshake stats. Never touches routing or cooldowns." data-i18n="test_latency">Test latency</button><button class="btn btn-sm" onclick="clearProxyHealthStore()" title="Wipe this browser's stored online-rate rows (manual edits and proxies no longer in the pool); the table falls back to current backend data." data-i18n="clear_data">Clear data</button></div>
  <div class="section-body">
    <div class="table-wrap">
    <table>
      <thead><tr>
        <th data-i18n="Proxy">Proxy</th>
        <th style="text-align:center" title="Upstream attempts that egressed via this proxy, keyed by remark name — kept across alias-preserving pool edits (subscription port changes included), pruned only when the proxy is removed" data-i18n-title="upstream_attempts_keyed_by_remark_name_kept_acros" data-i18n="Attempts">Attempts</th>
        <th style="text-align:center" title="Transport-layer success rate since the pool was last edited (upstream 4xx/5xx still counts as the proxy being online)" data-i18n="Online rate">Online rate</th>
        <th style="text-align:center" title="Success rate over the last 50 attempts; red below 80% (min 10 samples)." data-i18n="Recent online rate">Recent online rate</th>
        <th style="text-align:center;cursor:pointer;user-select:none" onclick="ppHsSortToggle()" title="Average tunnel-setup time over successful attempts (TCP+TLS+CONNECT handshake only — excludes upstream first byte and task duration). Lower is better. Click to sort.">Avg handshake<span id="ppHsSortMark"></span></th>
        <th style="text-align:center;cursor:pointer;user-select:none" onclick="ppTestSortToggle()" title="Latest manual latency test: min / median over up to 3 HTTPS probes to the configured target through the same dial stack as real traffic; the samples also feed the rate and handshake stats. Routing and cooldowns are untouched. Click to sort." data-i18n="test_latency">Test latency<span id="ppTestSortMark"></span></th>
        <th style="text-align:center" data-i18n="Last OK">Last OK</th>
        <th style="text-align:center" data-i18n="pp_zone_col">国内优先</th>
        <th style="text-align:center" data-i18n="cooldown_1">Cooldown</th>
        <th style="text-align:center" title="Manual unban while a cooldown is active (global or platform-scoped): clears the cooldown and the failure counters so the exit rejoins the rotation immediately." data-i18n="Actions">Actions</th>
      </tr></thead>
      <tbody id="ppHealthBody"><tr><td colspan="10" class="empty">Loading...</td></tr></tbody>
    </table>
    </div>
    <div class="hint" style="margin-top:8px">Rates are sampled passively from real traffic and manual latency tests — no background probing. "No data" = unused since the last pool edit; editing the proxy list resets counters.</div>
    <div class="hint" style="margin-top:4px" data-i18n="rows_follow_the_backend_pool">Rows follow the backend pool; values persist in this browser to survive pool edits (add-only — a returning proxy picks up its stored numbers). Console override: proxyRateSet('香港-01', 0.42).</div>
  </div>
</div>
</div>
<dialog id="impReorderDialog" style="width:min(430px,calc(100vw - 32px))">
  <div class="wb-dialog-head">
    <span>Reorder by latency</span>
    <button class="btn btn-sm" onclick="closeReorderDlg()" data-i18n="close">Close</button>
  </div>
  <div class="wb-dialog-body">
    <div class="hint" style="margin-bottom:6px" data-i18n="re-bind proxies of the selected platforms: healthy (fast, allowed) bindings stay put; slow/unrecorded/excluded/over-cap/manual-disabled ones are re-filled from the remaining pool (better-only for healthy rows), then auto-save.">re-bind proxies of the selected platforms: healthy (fast, allowed) bindings stay put; slow/unrecorded/excluded/over-cap/manual-disabled ones are re-filled from the remaining pool (better-only for healthy rows), then auto-save.</div>
    <div class="hint" id="impReorderKeepHint" style="margin-bottom:10px"></div>
    <div style="display:flex;gap:8px;margin-bottom:12px">
      <button class="btn btn-sm" onclick="impKeepSetAll('impReorderRows',false)" data-i18n="select_all">Select all</button>
      <button class="btn btn-sm" onclick="impKeepSetAll('impReorderRows',true)" data-i18n="invert">Invert</button>
    </div>
    <div id="impReorderRows" style="margin-bottom:14px"></div>
    <div style="display:flex;gap:8px;justify-content:flex-end">
      <button class="btn" onclick="closeReorderDlg()" data-i18n="cancel">Cancel</button>
      <button class="btn btn-primary" onclick="confirmReorder()" data-i18n="confirm">Confirm</button>
    </div>
  </div>
</dialog>

`

const settingsTabHTML = `<div id="tab-settings" class="tab-panel" style="display:none">
<h2>Gateway settings</h2>

<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M21 2l-2 2m-7.6 7.6a5.5 5.5 0 1 1-7.78 7.78 5.5 5.5 0 0 1 7.78-7.78zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"/></svg></span> API keys</div>
  <div class="section-body">
    <p class="hint">Generated keys authenticate client access to the proxy API; they only take effect when the API_KEY environment variable is not set.</p>
    <div class="form-actions" style="margin-bottom:14px">
      <button class="btn btn-success" onclick="generateKey()" data-i18n="generate_new_key">Generate new key</button>
    </div>
    <div id="keysList"></div>
    <div id="keyGenResult" style="margin-top:8px"></div>
  </div>
</div>

<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M4 7h11a4 4 0 0 1 0 8H6"/><path d="M8 11l-4 4 4 4"/><path d="M20 17H9"/></svg></span> <span data-i18n="account_rotation_strategy">Account rotation strategy</span></div>
  <div class="section-body">
    <div class="form-row">
      <div class="field"><label data-i18n="which_credential_each_request_uses">Which credential each request uses</label>
        <select id="ppAccountStrategy">
          <option value="round_robin" data-i18n="round_robin_default_rotate_through_every_routable_credential_in_order">Round robin (default) — rotate through every routable credential in order</option>
          <option value="fill" data-i18n="fill_always_the_first_routable_credential_no_rotation">Fill — always the first routable credential, no rotation</option>
          <option value="random" data-i18n="random_pick_a_routable_credential_at_random">Random — pick a routable credential at random</option>
        </select>
      </div>
    </div>
    <div class="hint" data-i18n="strategy_scope_hint">Per-platform account selection strategy; WorkBuddy follows its own engine scheduling. POOL_STRATEGY env var takes precedence when set.</div>
    <div class="hint" id="ppAccountStrategyHint" style="margin-top:4px"></div>
    <div class="form-actions"><button class="btn btn-primary" onclick="saveAccountStrategy()" data-i18n="save">Save</button></div>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M4 7h16M4 12h16M4 17h10"/></svg></span> <span data-i18n="tool_rename">Tool rename</span></div>
  <div class="section-body">
    <div class="hint" style="margin-top:0" data-i18n="tool_rename_hint">出站请求把客户端工具名改写为「前缀+哈希」，响应自动还原真名。</div>
    <div class="form-row" style="margin-top:10px">
      <div class="field" style="flex:1;position:relative">
        <label data-i18n="tool_rename_platforms">Platforms</label>
        <div class="pr-tagbox tr-box" id="trPlatBox" onclick="toggleToolRenameMenu(event)">
          <span id="trPlatChips" style="display:contents"></span>
          <input class="pr-tagin" readonly placeholder="Click to pick platforms…" data-i18n-placeholder="tool_rename_pick_placeholder">
        </div>
        <div id="trPlatMenu" class="pb-menu" style="display:none"></div>
      </div>
      <div class="field" style="flex:1"><label data-i18n="tool_rename_prefix">Rename prefix</label>
        <input id="trPrefix" placeholder="mygw">
      </div>
    </div>
    <div class="form-actions"><button class="btn btn-primary" onclick="saveToolRename()" data-i18n="save">Save</button></div>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M5.6 5.6l12.8 12.8"/></svg></span> Banned platforms <span id="platformBanCount" class="probe-pill" style="font-weight:normal"></span></div>
  <div class="section-body">
    <div class="hint" style="margin-top:0">Banned platforms stop participating in session routing — models leave /v1/models and requests fail immediately; maintenance tasks (check-in etc.) are unaffected. Other sub-platforms can be banned individually. Changes are staged — click Save to save.</div>
    <div style="display:flex;gap:10px;align-items:flex-start;margin-top:10px">
      <div style="flex:1;position:relative">
        <div class="pr-tagbox pb-box" id="platformBanBox" style="margin-top:0;min-height:38px" onclick="togglePlatformBanMenu(event)">
          <span id="platformBanChips" style="display:contents"></span>
          <input class="pr-tagin" readonly placeholder="Click to pick platforms to ban…">
        </div>
        <div id="platformBanMenu" class="pb-menu" style="display:none"></div>
      </div>
      <div style="display:flex;gap:8px;margin-top:6px">
        <button class="btn btn-sm btn-warn btn-static" id="platformBanResetBtn" style="white-space:nowrap" onclick="resetPlatformBans()" title="Discard staged selections and reload the saved ban state" data-i18n="discard">Discard</button>
        <button class="btn btn-sm btn-primary btn-static" id="platformBanApplyBtn" style="white-space:nowrap" onclick="applyPlatformBans()" data-i18n="save">Save</button>
      </div>
    </div>
  </div>
</div>

<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg></span> Banned models <span id="blacklistCount" class="probe-pill" style="font-weight:normal"></span></div>
  <div class="section-body">
    <div class="hint">Banned automatically (upstream refuses them for this account type, e.g. code 11158) or manually — hidden from /v1/models. Test sends a real request with the first enabled credential; Unblock only removes the entry, the same upstream error bans it again.</div>
    <div class="form-actions">
      <button class="btn btn-sm btn-success" id="batchUnblockBtn" style="white-space:nowrap" data-i18n="unblock_selected">Unblock selected</button>
      <span style="flex:1"></span>
      <select id="batchBanPlatform" style="width:auto;flex:0 0 auto;min-width:130px;padding:6px 10px;border:1px solid var(--border);border-radius:8px;background:var(--bg);color:var(--text)"></select>
      <input id="batchBanKeyword" placeholder="Keyword (case-insensitive)" style="width:200px;flex:0 0 auto;padding:6px 10px;border:1px solid var(--border);border-radius:8px;background:var(--bg);color:var(--text)">
      <button class="btn btn-sm btn-danger" id="batchBanBtn" style="white-space:nowrap" data-i18n="ban_matched">Ban matched</button>
    </div>
    <div class="table-wrap">
      <table>
        <thead><tr><th style="width:36px;text-align:center"><input type="checkbox" id="blCheckAll" style="width:auto;padding:0;vertical-align:middle"></th><th style="width:140px" data-i18n="Platform">Platform</th><th data-i18n="Model">Model</th><th style="width:190px" data-i18n="Ban reason">Ban reason</th><th style="width:180px" data-i18n="Blocked at">Blocked at</th><th style="width:200px;text-align:center" data-i18n="Actions">Actions</th></tr></thead>
        <tbody id="blacklistBody"><tr><td colspan="6" class="empty">Loading...</td></tr></tbody>
      </table>
    </div>
  </div>
</div>

<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M12 3v12m0 0 4-4m-4 4-4-4"/><path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/></svg></span> Config export / import</div>
  <div class="section-body">
    <div class="hint">Export contains credentials — keep the file safe. Import overwrites existing config.</div>
    <div class="form-actions">
      <button class="btn btn-success" onclick="exportConfig()" data-i18n="export_config">Export config</button>
      <button class="btn btn-primary" onclick="document.getElementById('importFile').click()" data-i18n="import_config">Import config</button>
      <input type="file" id="importFile" accept=".json,application/json" style="display:none" onchange="onImportFileChange(event)">
    </div>
  </div>
</div>

<div class="section danger-zone">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M3 6h18M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2m3 0v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/></svg></span> Danger zone</div>
  <div class="section-body">
    <div class="hint" style="margin-top:0">Deletes ALL persisted data (accounts, keys, proxies, config). Cannot be undone.</div>
    <div class="form-actions">
      <button class="btn btn-danger" onclick="deleteAllData()" data-i18n="delete_all_data">Delete all data</button>
    </div>
  </div>
</div>
</div>

`

const logsTabHTML = `<div id="tab-logs" class="tab-panel" style="display:none">
<div class="flex justify-between" style="margin-bottom:16px">
  <h2 data-i18n="request_logs_title">Request logs — last 500 entries, persisted to data/requests.jsonl</h2>
  <div style="display:flex;gap:8px;align-items:center">
    <label style="display:flex;gap:6px;align-items:center;white-space:nowrap;margin:0">
      <input type="checkbox" id="settingAdminLog" onchange="saveAdminLogToggle()" style="width:auto;padding:0;accent-color:var(--accent)">
      Record admin logs
    </label>
    <span class="auto-pill" id="logsAutoPill">Auto-refreshing</span>
    <button class="btn btn-sm" onclick="toggleLogsAuto()" id="logsAutoBtn" data-i18n="pause">Pause</button>
    <button class="btn btn-sm" onclick="loadLogs()" data-i18n="refresh">Refresh</button>
  </div>
</div>
<div class="section">
  <div class="section-body" style="padding:6px">
    <div class="table-wrap">
    <table>
      <thead>
        <tr><th data-i18n="Time">Time</th><th data-i18n="Source">Source</th><th data-i18n="Method">Method</th><th data-i18n="Path">Path</th><th data-i18n="Model">Model</th><th data-i18n="Route">Route</th><th data-i18n="Upstream">Upstream</th><th data-i18n="Proxy">Proxy</th><th data-i18n="Status">Status</th><th data-i18n="TTFB">TTFB</th><th data-i18n="Duration">Duration</th></tr>
      </thead>
      <tbody id="logsTableBody">
        <tr><td colspan="11" class="empty">Loading...</td></tr>
      </tbody>
    </table>
    </div>
  </div>
</div>
</div>

`

const combosTabHTML = `<div id="tab-combos" class="tab-panel" style="display:none">
<h2>Custom aliases</h2>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg></span> Create custom alias</div>
  <div class="section-body">
    <div class="hint" style="margin-bottom:10px">Clients use the alias ID as the model name; the proxy rewrites it to the target. Alias must not collide with real model IDs, and the target must stay on the same platform.</div>
    <div class="form-row">
      <div class="field"><label>Alias ID</label><input type="text" id="comboId" placeholder="cline-glm-5.3"></div>
      <div class="field"><label>Platform</label>
        <select id="comboPlatform" onchange="fillComboModels()"><option value="cline">Cline</option><option value="freepi">FreePI</option><option value="zen">OpenCode</option><option value="workbuddy">WorkBuddy</option><option value="loomy">Loomy</option><option value="xhxwork">XhxWork</option><option value="traework">TraeWork</option></select>
      </div>
      <div class="field" style="flex:2"><label>Target model</label><select id="comboTarget"></select></div>
      <div class="field" style="flex:0 0 auto;display:flex;align-items:flex-end"><label style="display:flex;gap:6px;align-items:center;white-space:nowrap;margin:0;padding-bottom: 8px;"><input type="checkbox" id="comboUseProxies"> Use proxy pool</label></div>
    </div>
    <button class="btn btn-primary" onclick="createCombo()" data-i18n="create_custom_alias">Create custom alias</button>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M8 6h13M8 12h13M8 18h13"/><path d="M3 6h.01M3 12h.01M3 18h.01"/></svg></span> Existing custom aliases</div>
  <div class="section-body" id="combosList">Loading...</div>
</div>
</div>
<dialog id="impKeepDialog" style="width:min(430px,calc(100vw - 32px))">
  <div class="wb-dialog-head">
    <span>Import config</span>
    <button class="btn btn-sm" onclick="closeImpKeep()" data-i18n="close">Close</button>
  </div>
  <div class="wb-dialog-body">
    <div class="hint" style="margin-bottom:10px" data-i18n="import_will_replace_all">Import will replace ALL persisted config with the file contents. Confirm whether to keep each platform's credential enabled states.</div>
    <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px">
      <button class="btn btn-sm" onclick="impKeepSetAll('impKeepRows',false)" data-i18n="select_all">Select all</button>
      <button class="btn btn-sm" onclick="impKeepSetAll('impKeepRows',true)" data-i18n="invert">Invert</button>
      <!-- 统计层勾选框（默认勾选，2026-11-03 三层口径）：勾选 = 本机统计随备份还原；
           取消勾选 = 保留本机统计现值（不再清零）。配置态与账号事实无论勾选与否都会导入 -->
      <label id="impStateRow" style="margin-left:auto;display:none;gap:6px;align-items:center;cursor:pointer;white-space:nowrap">
        <input type="checkbox" id="impStateToggle" checked> <span>Import statistics</span>
      </label>
    </div>
    <div id="impKeepRows" style="display:flex;flex-direction:column;gap:10px;margin-bottom:14px"></div>
    <div style="display:flex;gap:8px;justify-content:flex-end">
      <button class="btn" onclick="closeImpKeep()" data-i18n="cancel">Cancel</button>
      <button class="btn btn-primary" onclick="confirmImpKeep()" data-i18n="confirm_import">Confirm import</button>
    </div>
  </div>
</dialog>

`

// layoutCloseToastHTML 共享骨架收尾：关闭 .main/.layout 后接全页 toast。
// 原先这两个收尾 div 与 toast 由 other 片段携带（拆分前 other 是最后一个
// 平台）——freepi 接入后平台片段必须整体落在 .main 内，收尾上移到共享
// 骨架；平台片段只含「tab div + dialog 兄弟」，dialog 不得进 tab div
// （display:none 祖先内 showModal 会抛）。
const layoutCloseToastHTML = `

</div>
</div>

<div id="toast" class="toast" popover="manual"></div>
`

const tailHTML = `<script>
const API = '/admin/api';

// ========== Theme toggle ==========
function getTheme() {
  return localStorage.getItem('theme') || 'dark';
}
function applyTheme(t) {
  if (t === 'dark') {
    document.documentElement.setAttribute('data-theme', 'dark');
    const ic = document.getElementById('themeIcon');
    if (ic) ic.innerHTML = '<svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>';
  } else {
    document.documentElement.setAttribute('data-theme', 'light');
    const ic = document.getElementById('themeIcon');
    if (ic) ic.innerHTML = '<svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4M2 12h2m16 0h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>';
  }
}
function toggleTheme() {
  const cur = getTheme();
  const next = cur === 'dark' ? 'light' : 'dark';
  localStorage.setItem('theme', next);
  applyTheme(next);
}
applyTheme(getTheme());

const _ = id => document.getElementById(id);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
// 全站时刻统一 24 小时制（2026-10-30 用户定）：toLocaleString/en-US 默认出
// 12 小时制（"4:29:53 PM"），每次调用都要显式 hour12:false，否则同一页面里
// 会出现 AM/PM 与 24 小时制混排。所有时刻渲染一律走这两个常量，不要另起
// toLocaleString 调用。
const TZ = 'en-US';
const TIME_OPT = { hour12: false };
const fmtNum = n => (n || 0).toLocaleString('en-US');
// fmtWhen 把服务器发来的 RFC3339 时刻渲染成浏览器的本地时间（同一时刻在不同
// 时区看到各自的钟点）。容器时区是 UTC，直接显示服务器格式化的读数会和本地
// 时间差一个时差；解析失败则原样返回，至少不丢信息。
// 零值时间（Go 的 time.Time{} = 0001-01-01T00:00:00Z）视为"没有这个时刻"：
// 它是 truthy，会被 new Date 解析成年份 1 并渲染成 "1/1/1, 12:00:00 AM"。
const fmtWhen = s => {
  if (!s || String(s).startsWith('0001-')) return '';
  const d = new Date(s);
  return isNaN(d.getTime()) ? s : d.toLocaleString(TZ, TIME_OPT);
};
// fmtShort 紧凑时刻（MM-DD HH:mm）：表格窄列（冷却中/轮换周期/恢复提示）用，
// 避免完整 toLocaleString 长串撑宽挤压相邻列；完整读数放 title 悬浮。
const fmtShort = s => {
  if (!s || String(s).startsWith('0001-')) return '';
  const d = new Date(s);
  if (isNaN(d.getTime())) return String(s);
  const p = n => String(n).padStart(2, '0');
  return (d.getMonth() + 1) + '-' + p(d.getDate()) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes());
};
// fmtLastUsed 凭据表「最近使用」列的紧凑时刻：去年份（完整串
// 10/27/2026, 18:29:53 → 10/27 18:29:53），避免年份撑宽窄列；
// 解析失败/零值行为与 fmtWhen 一致（2026-10-27 用户定）。
const fmtLastUsed = s => {
  if (!s || String(s).startsWith('0001-')) return '';
  const d = new Date(s);
  if (isNaN(d.getTime())) return String(s);
  const p = n => String(n).padStart(2, '0');
  // 24 小时制（2026-10-27 用户定）：10/27 18:29:53
  return (d.getMonth() + 1) + '/' + d.getDate() + ' ' + p(d.getHours()) + ':' + p(d.getMinutes()) + ':' + p(d.getSeconds());
};
const fmtTokens = n => {
  n = n || 0;
  if (n >= 1000000) return (n / 1000000).toFixed(2).replace(/\.?0+$/, '') + 'M';
  if (n >= 1000) return (n / 1000).toFixed(1).replace(/\.0$/, '') + 'K';
  return String(n);
};
// keyTokensCell/keyLastUsedCell：key 池 token 记账两列（与 cline 页同格式）。
// tokensToday/tokensTotal 缺失 = 老数据，未记账显示 -。
const keyTokensCell = k => {
  if (k.tokensToday == null && k.tokensTotal == null) return '<td style="text-align:center;color:var(--text3)">-</td>';
  return '<td title="' + T('today') + ' ' + fmtNum(k.tokensToday) + ' / ' + T('total_1_1') + ' ' + fmtNum(k.tokensTotal) + ' ' + T('tokens_exact_when_upstream_returns_usage_otherwi') + '">' + fmtTokens(k.tokensToday) + ' / ' + fmtTokens(k.tokensTotal) + '</td>';
};
const keyLastUsedCell = k => '<td class="mono" style="font-size:11px">' + (k.lastUsed ? esc(fmtLastUsed(k.lastUsed)) : '-') + '</td>';

// ===== 账号/凭据表共享单元格（2026-12-03 前端表格归一化）=====
// 六张平台表（cline/zen/other/freepi/wb/misakano）的绑定列、路由开关、冷却
// 徽章结构此前各写一遍，改一处（例如备用代理锁定规则）要同步六处。这里只
// 保留“单元格长相”，各平台自己的快照副作用/复选框属性仍由调用方处理。
//
// credBindCell 返回 { html, main, backup }：backup 是锁定后的生效值，调用方
// 直接写进自己的 snapshot（与保存 diff 同口径）。
function credBindCell(plat, id, main, backup, mainTitle, backupTitle) {
  const backupLocked = !backupProxyOn || main === '' || main === EGRESS_DIRECT;
  const backupVal = backupLocked ? main : backup;
  const staleMark = (proxyStale(main) || proxyStale(backup))
    ? ' <span title="' + esc(T('bound_proxy_is_no_longer_in_the_proxy_pool_skipp')) + '" style="color:var(--danger)">⚠</span>'
    : '';
  const html = '<td style="white-space:nowrap">' +
    egComboHTML(plat, id, 'main', main, mainTitle || T('main_exit_used_whenever_available')) + ' ' +
    (backupProxyOn ? egComboHTML(plat, id, 'backup', backupVal, backupTitle || T('backup_exit_used_when_main_is_cooling_removed'), backupLocked) : '') +
    staleMark + '</td>';
  return { html: html, main: main, backup: backupVal };
}

// credRoutingCell 路由开关格；attr 是各平台沿用的事件委托属性（data-zr 等）。
function credRoutingCell(attr, value, checked, disabled) {
  return '<td style="text-align:center">' +
    '<input type="checkbox" ' + attr + '="' + esc(value) + '"' + (checked ? ' checked' : '') +
    (disabled ? ' disabled' : '') + ' title="' + esc(T('participates_in_request_routing')) + '"></td>';
}

// credCooldownCell 冷却/活跃两态徽章（含恢复时间小字）。停放/禁用等平台
// 特有状态仍由各平台先判，再回落到本函数。
function credCooldownCell(cooling, until, activeTitle) {
  if (cooling) {
    return '<span class="status cooldown"><span class="status-dot cooldown"></span>' + T('cooldown_1') + '</span>' +
      (until ? '<div style="font-size:10px;color:var(--text3);margin-top:2px;white-space:nowrap" title="' + esc(fmtWhen(until)) + '">' + T('recovers') + esc(fmtShort(until)) + '</div>' : '');
  }
  return '<span class="status active"' + (activeTitle ? ' title="' + esc(activeTitle) + '"' : '') + '><span class="status-dot active"></span>' + T('active_1') + '</span>';
}

// renderAccountTable 六张账号/凭据表的统一行装配（2026-12-03 P3-2）。
// 平台只声明列数组与行属性；空表 colspan 由列数派生——此前每张表把
// colspan 硬编码（8/9/10/11），增删列时必须同步改三处（表头、单元格、
// colspan），漏改即错位。列定义：{ cell: (row, i, ctx) => '<td>…</td>' }。
// opts.ctx(row,i) 在渲染该行前求值一次（快照写入、绑定单元格等），供
// 后续列读取，避免同一行重复计算。
function renderAccountTable(tb, columns, rows, opts) {
  opts = opts || {};
  if (!tb) return;
  // 表头由列定义同源派生（R3）：heads 与 columns 一一对应，写入 thead。
  // 此前 5 张表的表头写在各自 panel_tab.html 的静态 <thead> 里，增删列时
  // 要和单元格两处同步，漏改即错位（2026-12-02 已发生过一次）。
  if (opts.heads) {
    const table = tb.closest('table');
    const head = table && table.querySelector('thead');
    if (head) head.innerHTML = '<tr>' + opts.heads.join('') + '</tr>';
    if (opts.heads.length !== columns.length) {
      // 不静默：列数与表头数不一致说明有人只改了一处。
      console.error('account table head/column mismatch: ' + opts.heads.length + ' vs ' + columns.length);
    }
  }
  if (!rows || !rows.length) {
    tb.innerHTML = '<tr><td colspan="' + columns.length + '" class="empty">' + (opts.empty || T('no_keys_configured')) + '</td></tr>';
    return;
  }
  tb.innerHTML = rows.map((r, i) => {
    const ctx = opts.ctx ? opts.ctx(r, i) : null;
    return '<tr' + (opts.rowAttrs ? ' ' + opts.rowAttrs(r, i) : '') + '>' +
      columns.map(c => c.cell(r, i, ctx)).join('') + '</tr>';
  }).join('');
}
// ========== i18n（English / 简体中文） ==========
// 机制：I18N 按 key→{en,zh} 对照（将来加德语只需在 LANGS 追加 'de' 并在
// 各词条加 de 列，lookup 逻辑不动）。静态文案用 data-i18n="key" 标记；
// 动态拼接串在渲染处用 T('key')；其余静态/动态纯文本节点由
// MutationObserver 按英文源文即时翻译（过渡兜底）；confirm() 只能显式 T()。
// 切换语言 = 保存 localStorage 偏好 + location.reload()（避免维护反向映射，
// 也保证重载后静态文本从首次渲染起就是目标语言）。
const LANGS = ['en', 'zh']; // 加语言：在此追加语言码，并给 I18N 每个 key 加同名语言列
let LANG = LANGS.includes(localStorage.getItem('lang')) ? localStorage.getItem('lang') : 'en';
function lookup(key) { // 按当前语言查词条；缺 key/缺语言列回退 en，没有则回退 key 本身
  const e = I18N[key];
  if (!e) return key;
  return e[LANG] || e.en || key;
}
const I18N = {
  // WorkBuddy native admin console
  'Original panel': { en: 'Original panel', zh: '原版入口' },
  'Task center': { en: 'Task center', zh: '任务中心' },
  'Refresh all': { en: 'Refresh all', zh: '全部刷新' },
  'Refresh all account balances': { en: 'Refresh all account balances', zh: '刷新全部账号的余额' },
  'Refresh all account balances and pool status': { en: 'Refresh all account balances and pool status', zh: '刷新全部账号余额与池状态' },
  'Opens the source panel, where batch check-in is run for every account whose account switch is on (the upstream scheduled job also applies)': { en: 'Opens the source panel, where batch check-in is run for every account whose account switch is on (the upstream scheduled job also applies)', zh: '打开源面板，在源面板对账号总闸开启的账号执行批量签到（上游定时任务同样生效）' },
  'Opens the source panel, where the 8 newbie tasks (10000 points total) can be claimed on every enabled account': { en: 'Opens the source panel, where the 8 newbie tasks (10000 points total) can be claimed on every enabled account', zh: '打开源面板，在源面板为每个启用账号领取 8 个新手任务（共 10000 积分）' },
  'Counted locally by this proxy': { en: 'Counted locally by this proxy', zh: '由本代理本地统计' },
  'Check in all': { en: 'Check in all', zh: '全部签到' },
  'Pet patrol': { en: 'Pet patrol', zh: '宠物巡检' },
  'Activity all': { en: 'Activity all', zh: '连登活跃' },
  'Refresh login': { en: 'Refresh login', zh: '刷新登录' },
  'Refresh': { en: 'Refresh', zh: '刷新' },
  'Account': { en: 'Account', zh: '账号' },
  'points': { en: 'Points', zh: '积分' },
  'Import JSON': { en: 'Import JSON', zh: '导入 JSON' },
  'failed_to_load_workbuddy_accounts': { en: 'Failed to load WorkBuddy accounts: ', zh: '加载 WorkBuddy 账号失败：' },
  'Credits': { en: 'Credits', zh: '额度' },
  'disabled_1': { en: 'Disabled', zh: '已停用' },
  'deleted_1': { en: 'Deleted', zh: '已删除' },
  'accounts': { en: 'accounts', zh: '账号' },
  'Get authorization link': { en: 'Get authorization link', zh: '获取授权链接' },
  'Choose a realm and request an authorization link.': { en: 'Choose a realm and request an authorization link.', zh: '选择区域并请求授权链接。' },
  'copy_failed': { en: 'Copy failed', zh: '复制失败' },
  'error_copied': { en: 'Error message copied', zh: '错误信息已复制' },
  // 拖拽排序
  'save_or_discard_staged_edits_before_reordering': { en: 'Save or discard staged edits before reordering', zh: '有未保存的暂存修改，请先保存或放弃后再拖拽排序' },
  'order_saved': { en: 'Order saved', zh: '顺序已保存' },
  'reorder_failed': { en: 'Reorder failed: ', zh: '排序失败：' },
  'loaded': { en: 'loaded', zh: '已加载' },
  'load_failed': { en: 'load failed', zh: '加载失败' },
  'workbuddy_config_load_failed': { en: 'WorkBuddy config load failed: ', zh: 'WorkBuddy 配置加载失败：' },
  'workbuddy_config_saved': { en: 'WorkBuddy config saved', zh: 'WorkBuddy 配置已保存' },
  'workbuddy_config_saved_1': { en: 'WorkBuddy config saved (', zh: 'WorkBuddy 配置已保存 (' },
  'restart_items': { en: ' restart items)', zh: ' 个重启项)' },
  'workbuddy_config_save_failed': { en: 'WorkBuddy config save failed: ', zh: 'WorkBuddy 配置保存失败：' },
  'WorkBuddy': { en: 'WorkBuddy', zh: 'WorkBuddy' },
  'Add WorkBuddy account': { en: 'Add WorkBuddy account', zh: '添加 WorkBuddy 账号' },
  'Close': { en: 'Close', zh: '关闭' },
  'Realm': { en: 'Realm', zh: '区域' },
  'authorization URL': { en: 'authorization URL', zh: '授权 URL' },
  'Copy': { en: 'Copy', zh: '复制' },
  // 侧边导航 / 分组
  'Account pool': { en: 'Account pool', zh: '账号池' },
  'Services': { en: 'Services', zh: '服务' },
  'Dashboard': { en: 'Dashboard', zh: '仪表盘' },
  'Gateway settings': { en: 'Gateway settings', zh: '网关设置' },
  'Request logs': { en: 'Request logs', zh: '请求日志' },
  'Proxy pool': { en: 'Proxy pool', zh: '代理池' },
  'Custom aliases': { en: 'Custom aliases', zh: '自定义别名' },
  'Light': { en: 'Light', zh: '亮色' },
  'Dark': { en: 'Dark', zh: '暗色' },
  'Toggle theme': { en: 'Toggle theme', zh: '切换主题' },
  // 仪表盘
  'Platform overview': { en: 'Platform overview', zh: '平台概览' },
  'Request statistics': { en: 'Request statistics', zh: '请求统计' },
  'counted_since': { en: 'Counted since ', zh: '统计自 ' },
  'requests': { en: 'requests', zh: '请求' },
  'errors': { en: 'errors', zh: '错误' },
  'avg': { en: 'Avg ', zh: '平均 ' },
  'cooldown_1': { en: 'Cooldown', zh: '冷却中' },
  'Add account': { en: 'Add account', zh: '添加账号' },
  'Endpoints': { en: 'Endpoints', zh: '接口' },
  'OpenAI Chat format — works with most tools out of the box': { en: 'OpenAI Chat format — works with most tools out of the box', zh: 'OpenAI Chat 格式 —— 大多数工具开箱即用' },
  'Anthropic Messages format — for Claude Code / Cline and similar clients': { en: 'Anthropic Messages format — for Claude Code / Cline and similar clients', zh: 'Anthropic Messages 格式 —— 供 Claude Code / Cline 等客户端使用' },
  'OpenAI Responses format — for Cursor and similar clients': { en: 'OpenAI Responses format — for Cursor and similar clients', zh: 'OpenAI Responses 格式 —— 供 Cursor 等客户端使用' },
  'Model list': { en: 'Model list', zh: '模型列表' },
  // 账号页
  'Add': { en: 'Add', zh: '添加帐号' },
  'Test all': { en: 'Test all', zh: '批量测试' },
  'Disable all': { en: 'Disable all', zh: '一键禁用' },
  'Bind proxies in order': { en: 'Bind proxies in order', zh: '一键代理' },
  'Bind main proxy by row order: 1st credential to Direct, then the proxy pool in order, skipping manually disabled proxies (staged - click Save to apply; enable/disable and backup untouched)': { en: 'Bind main proxy by row order: 1st credential to Direct, then the proxy pool in order, skipping manually disabled proxies (staged - click Save to apply; enable/disable and backup untouched)', zh: '按行序依次绑定主代理：第1个凭据绑直连，之后依次对应代理池（跳过手动禁用的代理；仅暂存，点保存才生效；不影响启用状态与备用代理）' },
  'no_credentials_to_bind': { en: 'No credentials to bind', zh: '当前页没有可绑定的凭据' },
  'proxy_pool_is_empty': { en: 'Proxy pool is empty', zh: '代理池为空，无法按序绑定' },
  'already_bound_in_this_order': { en: 'Already bound in this order', zh: '当前已是该顺序，无需改动' },
  'proxy_binding_s_click_save_to_apply': { en: ' proxy binding(s) — click Save to apply', zh: ' 条代理绑定，点保存生效' },
  '; ': { en: '; ', zh: '；' },
  'row_s_left_unchanged_no_proxy_left': { en: ' row(s) left unchanged (no proxy left)', zh: ' 行凭据无对应代理，保持原样' },
  'manually_disabled_proxy_s_skipped': { en: ' manually disabled proxy(s) skipped', zh: ' 个手动禁用的代理已跳过' },
  'Reorder by latency': { en: 'Reorder by latency', zh: '凭据延迟重排' },
  // 代理排除规则（代理池页：平台级代理黑名单 + 每代理绑定上限；原「自动分配规则」）
  'Proxy exclusion rules': { en: 'Proxy exclusion rules', zh: '代理排除规则' },
  'Save proxy exclusion rules': { en: 'Save proxy exclusion rules', zh: '保存代理排除规则' },
  'saved_proxy_exclusion_rules': { en: 'Saved proxy exclusion rules', zh: '代理排除规则已保存' },
  'proxy_exclusion_rules': { en: 'Proxy exclusion rules: ', zh: '代理排除规则：' },
  'auto_exclude': { en: 'Auto exclude', zh: '自动排除' },
  'pick_cn_platforms': { en: 'Click to pick CN platforms…', zh: '点击选择国内平台…' },
  'prefer_cn_hint': { en: 'On = CN exit (green, reserved for CN-domain credentials); off = unrestricted', zh: '开 = 国内出口（绿色，保留给国内域凭据）；关 = 全球不限' },
  'zone_realms_hint': { en: 'Declared CN credentials exclusively use CN exits and opt out of automation; Intl = never assigned CN exits; undeclared platforms treat CN exits as ordinary.', zh: '勾选平台的凭据算国内域：独占国内出口、不参与自动化（手动绑定）；「国际」= 不分配国内出口；未勾选平台把国内出口当普通出口。' },
  'auto_exclude_hint': { en: 'Differential auto-exclusion (off by default): when a platform-scoped cooldown fires, the exit is probed against the latency target; if the exit is reachable while other exits still reach the failing upstream host, the exit is added to that platform\'s exclusion rules and every credential bound to it is rebound to a replacement chosen from the pool tail-first with same-region preference.', zh: '差分自动排除（默认关）：平台级冷却触发时实时探测故障出口（对测速目标）；若该出口通、而其他出口仍能访问出错的上游域名，则把该出口加入该平台的排除规则，并把绑定它的全部凭据改绑到替补（按池序从后往前、同地区优先）。' },
  'Discard staged exclusions and reload the last saved state': { en: 'Discard staged exclusions and reload the last saved state', zh: '放弃暂存的排除修改，恢复为上次保存的状态' },
  'Click to pick platforms to ban…': { en: 'Click to pick platforms to ban…', zh: '点击选择要封禁的平台…' },
  'Platform': { en: 'Platform', zh: '平台' },
  'exclude_direct': { en: 'Exclude Direct', zh: '排除直连' },
  'No pool proxies left to exclude': { en: 'No pool proxies left to exclude', zh: '没有可添加的池内代理（都已排除或池为空）' },
  'remove': { en: 'Remove', zh: '移除' },
  'max_reuse_per_proxy': { en: 'Max reuse per proxy', zh: '代理最多复用' },
  'times': { en: 'times', zh: '次' },
  'search_and_add_a_proxy': { en: 'Search and add a proxy…', zh: '搜索并添加代理…' },
  'No match': { en: 'No match', zh: '无匹配代理' },
  'sub_platform_s_each_configured_separately': { en: ' sub-platform(s) · each configured separately', zh: ' 个子平台 · 各自独立配置' },
  'no_sub_platform_yet': { en: 'No sub-platform yet', zh: '暂无子平台' },
  'Reorder credential proxies by latency': { en: 'Reorder credential proxies by latency', zh: '凭据代理延迟重排' },
  // 延迟重排阈值（保持不变的代理延迟上限）
  'keep_latency': { en: 'Keep latency ≤', zh: '延迟阈值' },
  'reorder_cron': { en: 'Auto reorder', zh: '定时重排' },
  's': { en: 's', zh: '秒' },
  'Proxies at or below this latency (seconds) keep their current binding and are skipped by reordering; slower ones are refilled from the pool. Saved on change.': { en: 'Proxies at or below this latency (seconds) keep their current binding and are skipped by reordering; slower ones are refilled from the pool. Saved on change.', zh: '延迟不高于该值（秒）的代理保持现绑定、不参与重排；更慢的才从池里回填。改动即时落盘。' },
  'latency_keep_threshold_saved': { en: 'Latency keep threshold saved', zh: '延迟保持阈值已保存' },
  'slower_bindings_are_refilled': { en: ' — slower bindings are refilled', zh: ' —— 慢于该值的绑定才会被回填' },
  'keep_threshold_must_be_between_0_and_600_seconds': { en: 'Keep threshold must be between 0 and 600 seconds', zh: '保持阈值需为 0~600 秒之间的数值' },
  'Proxy isolation: each credential only egresses via its bound exits; when none is available it is skipped — never another exit or direct. Forced on when': { en: 'Proxy isolation: each credential only egresses via its bound exits; when none is available it is skipped — never another exit or direct. Forced on when', zh: '代理隔离：每个凭据只从绑定的出口出站，都不可用则跳过——绝不改走其他出口或直连。设有' },
  '=true.': { en: '=true.', zh: '=true 时强制开启。' },
  'Backup proxy — off by default: every identity uses its main proxy only; a cooling or removed main proxy is skipped for that round. On: the backup proxy serves as the fallback for the main one.': { en: 'Backup proxy — off by default: every identity uses its main proxy only; a cooling or removed main proxy is skipped for that round. On: the backup proxy serves as the fallback for the main one.', zh: '备用代理：默认关闭——每个身份只走主代理，主代理冷却或被移除时直接跳过。开启后：备用代理作为主代理的兜底。' },
  'Blacklist, binding cap and manual cooldown apply only to batch operations — one-click bind and reorder-by-latency. WorkBuddy CN-domain accounts are excluded, and the proxies they hold are never reassigned within their platform. Manual bindings and runtime routing are unrestricted.': { en: 'Blacklist, binding cap and manual cooldown apply only to batch operations — one-click bind and reorder-by-latency. WorkBuddy CN-domain accounts are excluded, and the proxies they hold are never reassigned within their platform. Manual bindings and runtime routing are unrestricted.', zh: '拉黑、绑定上限与手动冷却只约束「一键代理」「凭据延迟重排」两个批量操作；WorkBuddy 国内域账号不参与，其占用的代理不会被同平台账号再分配。手动绑定与运行期路由不受限。' },
  'excluded': { en: ' · excluded', zh: ' · 已排除' },
  'row_s_left_unchanged_every_allowed_proxy_is_excl': { en: ' row(s) left unchanged — every allowed proxy is excluded or at cap', zh: ' 行无法改绑：可用代理都已拉黑或达到上限' },
  'latency_reorder_finished_with_errors_loads_faile': { en: 'Latency reorder finished with errors — loads failed: ', zh: '延迟重排完成但有错误——加载失败：' },
  'saves_failed': { en: '; saves failed: ', zh: '；保存失败：' },
  'cn_domain_account_row_s_untouched': { en: ' CN-domain account row(s) untouched', zh: ' 个国内域账号行保持原绑定' },
  'reordered': { en: 'Reordered ', zh: '已按延迟重排 ' },
  'proxy_binding_s_by_latency_and_saved': { en: ' proxy binding(s) by latency and saved', zh: ' 条代理绑定并已保存' },
  'no_changes_to_save': { en: 'No changes to save', zh: '没有需要保存的修改' },
  'save_failed_for': { en: 'Save failed for ', zh: '保存失败 ' },
  'account_s': { en: ' account(s)', zh: ' 个账号' },
  'account_change_s': { en: ' account change(s)', zh: ' 处修改' },
  'no_accounts_to_test': { en: 'No accounts to test', zh: '没有可测试的账号' },
  'batch_test_done': { en: 'Batch test done: ', zh: '批量测试完成：' },
  'tested': { en: ' tested, ', zh: ' 个已测，' },
  'ok': { en: ' ok', zh: ' 可用' },
  'cooling_1': { en: ' cooling', zh: ' 冷却' },
  'error_1': { en: ' error', zh: ' 异常' },
  'participates_in_request_routing': { en: 'Participates in request routing', zh: '参与请求路由' },
  'auto': { en: 'auto', zh: '自动' },
  'The alias (#name) is a proxy\'s identity — re-binding survives alias-preserving URL changes.': { en: 'The alias (#name) is a proxy\'s identity — re-binding survives alias-preserving URL changes.', zh: '别名（#name）是代理的身份标识——URL 变化但别名不变时，绑定关系保持有效。' },
  'Rows follow the backend pool; values persist in this browser to survive pool edits (add-only — a returning proxy picks up its stored numbers). Console override: proxyRateSet(\'香港-01\', 0.42).': { en: 'Rows follow the backend pool; values persist in this browser to survive pool edits (add-only — a returning proxy picks up its stored numbers). Console override: proxyRateSet(\'香港-01\', 0.42).', zh: '行列表跟随代理池后端；数值在本浏览器留存以扛住池编辑清零（只加不删，代理回归后自动恢复留存值）。控制台改数：proxyRateSet(\'香港-01\', 0.42)。' },
  'Import will replace ALL persisted config with the file contents. Confirm whether to keep each platform\'s credential enabled states.': { en: 'Import will replace ALL persisted config with the file contents. Confirm whether to keep each platform\'s credential enabled states.', zh: '导入将替换所有持久化配置，请确认是否保留各平台凭据启用状态。' },
  're-bind proxies of the selected platforms: healthy (fast, allowed) bindings stay put; slow/unrecorded/excluded/over-cap/manual-disabled ones are re-filled from the remaining pool (better-only for healthy rows), then auto-save.': { en: 're-bind proxies of the selected platforms: healthy (fast, allowed) bindings stay put; slow/unrecorded/excluded/over-cap/manual-disabled ones are re-filled from the remaining pool (better-only for healthy rows), then auto-save.', zh: '重新绑定所选平台的代理：健康的绑定保持不动，慢的/没测过的/被排除的/超配额的/手动禁用的用剩余代理池填补（健康行只换更好的），然后自动保存。' },
  'International (codebuddy.ai)': { en: 'International (codebuddy.ai)', zh: '国际版（codebuddy.ai）' },
  'WorkBuddy (workbuddy.ai)': { en: 'WorkBuddy (workbuddy.ai)', zh: 'WorkBuddy 桌面版（workbuddy.ai）' },
  'Discard': { en: 'Discard', zh: '复位' },
  'Discard staged changes and reload the last saved state': { en: 'Discard staged changes and reload the last saved state', zh: '撤销暂存的修改，恢复为上次保存的状态' },
  'Add credentials': { en: 'Add credentials', zh: '添加凭据' },
  'Confirm': { en: 'Confirm', zh: '确认' },
  'keys': { en: 'keys', zh: '个 key' },
  'API keys (one per line) *': { en: 'API keys (one per line) *', zh: 'API key（每行一个）*' },
  'One OpenCode API key per line (oc_sk_...).': { en: 'One OpenCode API key per line (oc_sk_...).', zh: '每行一个 OpenCode API key（oc_sk_...）。' },
  'enter_at_least_one_key': { en: 'Enter at least one key', zh: '请至少输入一个 key' },
  'no_new_keys_all_already_in_the_pool': { en: 'No new keys (all already in the pool)', zh: '没有新 key（均已在池中）' },
  'added_1': { en: 'Added ', zh: '已添加 ' },
  'key_s': { en: ' key(s)', zh: ' 个 key' },
  'no_keys_to_test': { en: 'No keys to test', zh: '没有可测试的 key' },
  'deleted': { en: ' (deleted)', zh: '（已删除）' },
  'running': { en: 'Running', zh: '执行中' },
  'finished': { en: 'Finished', zh: '执行结束' },
  'CN (China)': { en: 'CN (China)', zh: 'CN (国内版)' },
  'Points breakdown': { en: 'Points breakdown', zh: '积分构成' },
  'pick_a_concurrency_then_click_scan_tasks': { en: 'Pick a concurrency, then click "Scan tasks"', zh: '选择并发数后点击“扫描任务”' },
  'Concurrency': { en: 'Concurrency', zh: '并发' },
  'Scan tasks': { en: 'Scan tasks', zh: '扫描任务' },
  'Run all': { en: 'Run all', zh: '全部执行' },
  'main_egress_requests_go_through_this_egress_when': { en: 'Main egress: requests go through this egress whenever available', zh: '主出口：可用时固定从该出口发出' },
  'backup_egress_fallback_while_the_main_egress_is_': { en: 'Backup egress: fallback while the main egress is cooling down or unavailable', zh: '备用出口：主出口冷却或不可用时兜底' },
  'failed_to_save': { en: 'Failed to save ', zh: '保存失败 ' },
  'account_edits': { en: ' account edits', zh: ' 个账号的修改' },
  'clear_proxy_bindings_on_all_accounts_and_disable': { en: 'Clear proxy bindings on ALL accounts and disable them? Takes effect when you click Save.', zh: '清空全部账号的代理绑定并置为禁用？点击"保存"后生效。' },
  'delete_this_workbuddy_account_and_its_credential': { en: 'Delete this WorkBuddy account and its credentials?', zh: '删除该 WorkBuddy 账号及其凭证？' },
  'unnamed': { en: '(unnamed)', zh: '(未命名)' },
  'querying_points_breakdown_from_upstream': { en: 'Querying points breakdown from upstream...', zh: '正在向上游查询积分构成...' },
  'no_points_data_found_for_this_account': { en: 'No points data found for this account', zh: '未找到该账号的积分数据' },
  'live_from_upstream': { en: 'Live from upstream · ', zh: '实时查询上游 · ' },
  'points_packages': { en: ' points packages', zh: ' 个积分包' },
  'failed_to_read': { en: 'Failed to read: ', zh: '读取失败：' },
  'query_failed': { en: 'Query failed: ', zh: '查询失败：' },
  'first_issued': { en: 'first issued ', zh: '首发 ' },
  'total_1': { en: 'Total ', zh: '共 ' },
  'package_s': { en: ' package(s)', zh: ' 个包' },
  'remaining_points_used': { en: 'Remaining points · used ', zh: '剩余积分 · 已用 ' },
  'package_source': { en: 'Package / source', zh: '包名 / 来源' },
  'face_value': { en: 'Face value', zh: '面额' },
  'remaining_1': { en: 'Remaining', zh: '剩余' },
  'used': { en: 'Used', zh: '已用' },
  'granted': { en: 'Granted', zh: '发放' },
  'expires': { en: 'Expires', zh: '到期' },
  'no_points_packages': { en: 'No points packages', zh: '没有积分包' },
  'no_pending_tasks_for_all_accounts': { en: 'No pending tasks for all accounts', zh: '全部账号没有待办任务' },
  'energy': { en: 'Energy', zh: '能量' },
  'task': { en: 'Task: ', zh: '任务：' },
  'description': { en: 'Description: ', zh: '说明：' },
  'progress': { en: 'Progress: ', zh: '进度：' },
  'reward': { en: 'Reward: ', zh: '奖励：' },
  'result': { en: 'Result: ', zh: '结果：' },
  'pending': { en: 'Pending', zh: '待执行' },
  'scan_failed': { en: 'Scan failed: ', zh: '扫描失败：' },
  'item_s': { en: ' item(s)', zh: ' 项' },
  'scanning_with_concurrency': { en: 'Scanning with concurrency ', zh: '正在按并发 ' },
  'scanning_tasks': { en: ' scanning tasks...', zh: ' 扫描任务...' },
  'scanning': { en: 'Scanning...', zh: '扫描中...' },
  'scan_complete': { en: 'Scan complete: ', zh: '扫描完成：' },
  'pending_item_s': { en: ' pending item(s)', zh: ' 项待办' },
  'claimed': { en: 'Claimed', zh: '已领取' },
  'in_progress': { en: 'In progress', zh: '进行中' },
  'done': { en: 'Done', zh: '完成' },
  'skipped': { en: 'Skipped', zh: '跳过' },
  'failed_3': { en: 'Failed', zh: '失败' },
  'sep.colon': { en: ': ', zh: '：' },
  'failed_to_read_queue': { en: 'Failed to read queue: ', zh: '读取队列失败：' },
  'run_all_listed_tasks_with_concurrency': { en: 'Run all listed tasks with concurrency ', zh: '按并发 ' },
  'tasks_run_serially_within_each_account_auto_clai': { en: ' (tasks run serially within each account, auto-claim enabled). Confirm?', zh: ' 执行列表中的全部任务（账号内串行，自动领取任务）。确认继续？' },
  'no_pending_tasks': { en: 'No pending tasks', zh: '没有待办任务' },
  'queue_started': { en: 'Queue started: ', zh: '队列已启动：' },
  'item_s_concurrency': { en: ' item(s) (concurrency ', zh: ' 项（并发 ' },
  'queue_started_running': { en: 'Queue started, running...', zh: '队列已启动，正在执行...' },
  'failed_to_run': { en: 'Failed to run: ', zh: '执行失败：' },
  'saving': { en: 'Saving...', zh: '保存中...' },
  'free': { en: 'free', zh: '免费' },
  // 上游促销标签的英文原文（WB 国际域）按中文展示；未知标签原样透传。
  'Free now': { en: 'Free now', zh: '限时免费' },
  'default_tier': { en: 'Default tier', zh: '默认档' },
  'No WorkBuddy models under the current filter': { en: 'No WorkBuddy models under the current filter', zh: '当前筛选下没有 WorkBuddy 模型' },
  'CN model rate filter': { en: 'CN model rate filter', zh: '国内模型倍率筛选' },
  'Intl model rate filter': { en: 'Intl model rate filter', zh: '国际模型倍率筛选' },
  'Global model rate filter': { en: 'Global model rate filter', zh: '国际模型倍率筛选' },
  '0 — free only': { en: '0 — free only', zh: '0 — 仅免费' },
  'WorkBuddy configuration': { en: 'WorkBuddy configuration', zh: 'WorkBuddy 配置' },
  'Managed by the admin session': { en: 'Managed by the admin session', zh: '面板由当前管理员会话管理' },
  'Scheduled jobs': { en: 'Scheduled jobs', zh: '定时任务' },
  'Automatic check-in': { en: 'Automatic check-in', zh: '自动签到' },
  'Check-in hours': { en: 'Check-in hours', zh: '签到时点（小时，逗号分隔）' },
  'Automatic patrol': { en: 'Automatic patrol', zh: '自动巡检' },
  'Patrol hours': { en: 'Patrol hours', zh: '旅行时点（小时，逗号分隔）' },
  'Automatic activity': { en: 'Automatic activity', zh: '自动连登' },
  'Activity hours': { en: 'Activity hours', zh: '上报时点（小时，逗号分隔）' },
  'Automatic keepalive': { en: 'Automatic keepalive', zh: '自动保活' },
  'Keepalive hours': { en: 'Keepalive hours', zh: '保活时点（小时，逗号分隔）' },
  'Background balance refresh': { en: 'Background balance refresh', zh: '后台刷新余额' },
  'Refresh interval (min)': { en: 'Refresh interval (min)', zh: '刷新间隔（分钟）' },
  'Growth tasks': { en: 'Growth tasks', zh: '成长任务自动执行' },
  'Growth hours': { en: 'Growth hours', zh: '执行时点（小时，逗号分隔）' },
  'Pool and cooldown': { en: 'Pool and cooldown', zh: '账号池与流量治理' },
  'Max in-flight / account': { en: 'Max in-flight / account', zh: '单账号最大在途' },
  'Global in-flight limit': { en: 'Global in-flight limit', zh: '国际版在途上限' },
  'Breaker threshold': { en: 'Breaker threshold', zh: '连续失败熔断阈值' },
  'Soft rate cooldown': { en: 'Soft rate cooldown', zh: '软限流冷却基数' },
  'Soft cooldown max': { en: 'Soft cooldown max', zh: '软冷却退避上限' },
  'Breaker cooldown': { en: 'Breaker cooldown', zh: '熔断基础时长' },
  'Breaker cooldown max': { en: 'Breaker cooldown max', zh: '熔断退避上限' },
  'Degrade threshold': { en: 'Degrade threshold', zh: '连败降权阈值' },
  'Degrade cooldown': { en: 'Degrade cooldown', zh: '连败降权时长' },
  'Degrade cooldown max': { en: 'Degrade cooldown max', zh: '连败降权上限' },
  'Idle weight / hour': { en: 'Idle weight / hour', zh: '闲置补偿 / 小时' },
  'Idle weight max': { en: 'Idle weight max', zh: '闲置补偿上限' },
  'Cost explore window': { en: 'Cost explore window', zh: '成本探索窗口' },
  'Sticky TTL': { en: 'Sticky TTL', zh: '会话粘性 TTL' },
  'Session and upstream': { en: 'Session and upstream', zh: '上游与高级' },
  'Short request timeout': { en: 'Short request timeout', zh: '短请求超时' },
  'First-byte timeout': { en: 'First-byte timeout', zh: '聊天首字节超时' },
  'Stream idle timeout': { en: 'Stream idle timeout', zh: '流空闲超时' },
  'User-Agent': { en: 'User-Agent', zh: '出站 User-Agent' },
  'Leave empty = CLI / 2.171.0 CodeBuddy / 2.171.0': { en: 'Leave empty = CLI / 2.171.0 CodeBuddy / 2.171.0', zh: '留空 = CLI/2.171.0 CodeBuddy/2.171.0' },
  'System prompt mode': { en: 'System prompt mode', zh: '系统提示词模式' },
  'custom — gateway-owned prompt (avoids fingerprint false positives)': { en: 'custom — gateway-owned prompt (avoids fingerprint false positives)', zh: 'custom — 网关自有提示词（避免指纹误报）' },
  'append — insert gateway prompt after client system (both apply)': { en: 'append — insert gateway prompt after client system (both apply)', zh: 'append — 客户端 system 后插网关提示词（并用）' },
  'passthrough — pass client system through unchanged': { en: 'passthrough — pass client system through unchanged', zh: 'passthrough — 透传客户端原始 system' },
  'Prompt file': { en: 'Prompt file', zh: '提示词文件路径' },
  'Leave empty = built-in default prompt': { en: 'Leave empty = built-in default prompt', zh: '留空 = 内置默认提示词' },
  'Sanitize outbound fingerprints': { en: 'Sanitize outbound fingerprints', zh: '出站请求指纹脱敏' },
  'Sticky session routing': { en: 'Sticky session routing', zh: '会话粘性路由' },
  'Thinking tier policy': { en: 'Thinking tier policy', zh: '思考档位策略' },
  'Default thinking tier': { en: 'Default thinking tier', zh: '默认思考档位' },
  'max — highest the model supports': { en: 'max — highest the model supports', zh: 'max — 模型支持的最高档' },
  'Client tier wins': { en: 'Client tier wins', zh: '客户端档位优先' },
  'Gateway override scope': { en: 'Gateway override scope', zh: '网关覆盖作用域' },
  'level — tiers only, client off kept': { en: 'level — tiers only, client off kept', zh: 'level — 只改档位，保留客户端关闭思考' },
  'all — also override client off': { en: 'all — also override client off', zh: 'all — 连客户端关闭也改写为开启' },
  'Tier policy fills in a thinking tier when the client omits one; override scope only matters when client tiers do not win.': { en: 'Tier policy fills in a thinking tier when the client omits one; override scope only matters when client tiers do not win.', zh: '策略在客户端未传档位时补上思考档位；覆盖作用域仅在客户端档位不优先时才起作用。' },
  'Discard changes': { en: 'Discard changes', zh: '放弃修改' },
  'save_configuration': { en: 'Save configuration', zh: '保存配置' },
  'was': { en: ' (was: ', zh: '（原状态：' },
  'reset_failed': { en: 'Reset failed: ', zh: '恢复失败：' },
  'key': { en: 'Key #', zh: 'key #' },
  'sep.lparen': { en: ' (', zh: '（' },
  'sep.rparen_emdash': { en: ') — ', zh: '）— ' },
  'seed': { en: ' (seed)', zh: '（种子）' },
  'Email (optional)': { en: 'Email (optional)', zh: '邮箱（可选）' },
  'cancel': { en: 'Cancel', zh: '取消' },
  'edit_nickname': { en: 'Edit nickname', zh: '修改昵称' },
  'nickname': { en: 'Nickname', zh: '昵称' },
  // 账号列点击编辑（2026-11-19）：三平台统一「账号」列 + 昵称/凭据编辑弹窗
  'edit_account': { en: 'Edit account', zh: '编辑账号' },
  'api_key': { en: 'API key', zh: 'API key' },
  'show_key': { en: 'Show / hide key', zh: '显示 / 隐藏 key' },
  'copy_key': { en: 'Copy key', zh: '复制 key' },
  'credential_list': { en: 'Credential list', zh: '凭据列表' },
  'clear_selection': { en: 'Clear selection', zh: '清空选中' },
  'add_account_keys_hint': { en: 'One per line: key-----nickname (nickname optional; sk-xxx-----test = key sk-xxx, nickname test)', zh: '每行一个：key-----昵称（昵称可省；例 sk-xxx-----test = key 为 sk-xxx、昵称为 test）' },
  'stale_model_hint': { en: 'Not in the current upstream catalog (selection kept) — untick to remove.', zh: '上游目录已无此模型（勾选保留）——取消勾选即移除。' },
  'cline_add_type_hint': { en: 'Type is auto-detected: sk_... = static API key, anything else = OAuth refreshToken.', zh: '类型自动识别：sk_... = 静态 API key，其余 = OAuth refreshToken。' },
  'edit_key_hint': { en: 'Leave empty to keep the current key.', zh: '留空 = 保持当前 key 不变。' },
  'nickname_saved': { en: 'Nickname saved', zh: '昵称已保存' },
  'failed_to_save_nickname': { en: 'Failed to save nickname: ', zh: '昵称保存失败：' },
  'nickname_cannot_be_empty': { en: 'Nickname cannot be empty', zh: '昵称不能为空' },
  'The type is detected automatically — sk_... is pooled as a static API key, anything else as an OAuth refresh token.': { en: 'The type is detected automatically — sk_... is pooled as a static API key, anything else as an OAuth refresh token.', zh: '类型自动识别：sk_... 按静态 API key 入池，其余按 OAuth refreshToken 处理。' },
  ', ': { en: ', ', zh: '，' },
  'clear_proxy_bindings_on_all_keys_and_disable_rou': { en: 'Clear proxy bindings on ALL keys and disable routing? Click Save to apply.', zh: '清空全部 key 的代理绑定并禁用路由？点击「保存」后生效。' },
  'Stage only — click Save to apply. Clears bindings and disables every row.': { en: 'Stage only — click Save to apply. Clears bindings and disables every row.', zh: '仅暂存——点「保存」后生效。清空所有行的代理绑定并禁用。' },
  'Run the Test probe on every row.': { en: 'Run the Test probe on every row.', zh: '对本页所有行执行一次测试探测。' },
  'Today/Total tokens': { en: 'Today/Total tokens', zh: '今日/累计 token' },
  'Last used': { en: 'Last used', zh: '最近使用' },
  'Created': { en: 'Created', zh: '创建时间' },
  'Proxy binding': { en: 'Proxy binding', zh: '代理绑定' },
  'Actions': { en: 'Actions', zh: '操作' },
  // WorkBuddy 账号表双开关列（账号/反代，afree）
  'account_switch': { en: 'Account switch', zh: '账号开关' },
  'gateway_switch': { en: 'Gateway switch', zh: '反代开关' },
  'Account master switch. Off = the account does not exist: check-in, patrol, activity, keepalive, night chats, growth and balance refresh all skip it, and it never routes.': { en: 'Account master switch. Off = the account does not exist: check-in, patrol, activity, keepalive, night chats, growth and balance refresh all skip it, and it never routes.', zh: '账号总开关。关闭 = 该账号不存在：签到、旅行、活跃、保活、夜猫子、成长任务与余额刷新全部跳过，也不再参与路由。' },
  'gateway_reverse_proxy_switch_unchecked_model_ses': { en: 'Gateway (reverse proxy) switch: unchecked = model sessions never route to this account; check-in and all other maintenance tasks are unaffected. Can only be ticked while the account switch is on.', zh: '反代开关：不勾选 = 模型会话不路由到该账号；签到等其余维护任务不受影响。只有账号开关开启时才能勾选。' },
  'account_master_switch_wb': { en: 'Account master switch: off = the account does not exist — check-in, tasks and balance refresh all stop, and it never routes', zh: '账号总开关：关闭 = 该账号不存在——签到、任务与余额刷新全部停止，也不再路由' },
  'gateway_switch_line': { en: 'Gateway switch: unchecked = model sessions never route to this account; check-in and all other maintenance tasks are unaffected', zh: '反代开关：不勾选 = 模型会话不路由到该账号；签到等其余维护任务不受影响' },
  // 封禁平台（网关设置页，封禁模型区上方；整平台退出会话路由）
  'Banned platforms': { en: 'Banned platforms', zh: '封禁平台' },
  'Banned platforms stop participating in session routing — models leave /v1/models and requests fail immediately; maintenance tasks (check-in etc.) are unaffected. Other sub-platforms can be banned individually. Changes are staged — click Save to save.': { en: 'Banned platforms stop participating in session routing — models leave /v1/models and requests fail immediately; maintenance tasks (check-in etc.) are unaffected. Other sub-platforms can be banned individually. Changes are staged — click Save to save.', zh: '封禁后整平台退出会话路由——模型从 /v1/models 移除、调用立即失败；签到等维护任务不受影响。Other 的子平台可单独封禁。改动先暂存，点「保存」后统一落盘。' },
  'Banned automatically (upstream refuses them for this account type, e.g. code 11158) or manually — hidden from /v1/models. Test sends a real request with the first enabled credential; Unblock only removes the entry, the same upstream error bans it again.': { en: 'Banned automatically (upstream refuses them for this account type, e.g. code 11158) or manually — hidden from /v1/models. Test sends a real request with the first enabled credential; Unblock only removes the entry, the same upstream error bans it again.', zh: '自动封禁（上游按账号类型拒绝，如 code 11158）或手动封禁；已从 /v1/models 移除。Test 用该平台第一个启用的凭据发真实请求验证；「解禁」只移出名单，同样的上游错误会再次封禁。' },
  // 封禁平台暂存 + 确认按钮（勾选/去选只改暂存，「确认」差集统一下发落盘）
  'staged_click_save_to_save': { en: 'Staged — click Save to save', zh: '已暂存，点「保存」后落盘' },
  'no_changes_to_apply': { en: 'No changes to apply', zh: '没有需要应用的改动' },
  'platform_bans_saved': { en: 'Platform bans saved', zh: '封禁平台已保存' },
  'Loading...': { en: 'Loading...', zh: '加载中...' },
  'Counted locally by this proxy — not the official free quota': { en: 'Counted locally by this proxy — not the official free quota', zh: '本代理本地统计 —— 非官方免费额度' },
  'Main exit first, backup as fallback; both down = row skipped (isolation).': { en: 'Main exit first, backup as fallback; both down = row skipped (isolation).', zh: '主出口优先，备用兜底；都不可用即跳过该行（隔离模式）。' },
  'main_exit_used_whenever_available': { en: 'Main exit — used whenever available', zh: '主出口 —— 可用即优先' },
  'backup_exit_used_when_main_is_cooling_removed': { en: 'Backup exit — used when main is cooling/removed', zh: '备用出口 —— 主冷却/被删时使用' },
  'bound_proxy_is_no_longer_in_the_proxy_pool_skipp': { en: 'Bound proxy is no longer in the proxy pool — skipped until fixed', zh: '绑定的代理已不在代理池中——修复前跳过该行。' },
  // 添加账号弹窗（accAddDialog，Cline 页"添加账号"按钮）
  'Token or API key *': { en: 'Token or API key *', zh: 'Token 或 API key *' },
  // 代理池页
  'Egress proxies': { en: 'Egress proxies', zh: '出口代理' },
  'One proxy per line:': { en: 'One proxy per line:', zh: '每行一个代理：' },
  '. All upstreams share this list; unhealthy proxies are skipped automatically.': { en: '. All upstreams share this list; unhealthy proxies are skipped automatically.', zh: '。所有上游共用此列表；不健康的代理会被自动跳过。' },
  'When a subscription URL is set, this list is managed by the subscription and read-only; it serves as the fallback pool while a fetch fails.': { en: 'When a subscription URL is set, this list is managed by the subscription and read-only; it serves as the fallback pool while a fetch fails.', zh: '设置订阅链接后，此列表由订阅管理、只读不可编辑；拉取失败时作为兜底池使用。' },
  'or': { en: 'or', zh: '或' },
  'one per line: socks://b64(user:pass)@host:port#alias, socks5://user:pass@host:port#alias or http://host:port': { en: 'one per line: socks://b64(user:pass)@host:port#alias, socks5://user:pass@host:port#alias or http://host:port', zh: '每行一条：socks://b64(账号:密码)@host:port#别名、socks5://账号:密码@host:port#别名 或 http://host:port（#别名自动识别）' },
  'Proxy list': { en: 'Proxy list', zh: '代理列表' },
  'Proxy selection strategy': { en: 'Proxy selection strategy', zh: '代理选择策略' },
  'Round-robin (round_robin)': { en: 'Round-robin (round_robin)', zh: '轮询（round_robin）' },
  'Random (random)': { en: 'Random (random)', zh: '随机（random）' },
  'Fill (fill)': { en: 'Fill (fill)', zh: '填满优先（fill）' },
  'Save proxy pool': { en: 'Save config', zh: '保存配置' },
  'Test all credentials': { en: 'Test all credentials', zh: '全量测试' },
  'all_platform_test_finished': { en: 'All-platform test finished', zh: '全平台测试完成' },
  'skipped_no_routable_credentials': { en: ' — skipped (no routable credentials): ', zh: '，跳过（无可路由凭据）：' },
  'skipped_gateway_banned': { en: ' — skipped (gateway banned): ', zh: '，跳过（已被网关封禁）：' },
  'platform_is_banned_in_gateway_settings_test_skip': { en: 'Platform is banned in gateway settings — test skipped', zh: '平台已在网关设置中封禁——测试跳过' },
  'skipped_unroutable': { en: ' skipped (unroutable)', zh: ' 跳过（无法路由）' },
  'no_routable_credentials': { en: 'No routable credentials', zh: '无可路由凭据' },
  'all_platform_test_finished_with_errors': { en: 'All-platform test finished with errors: ', zh: '全平台测试完成，失败项：' },
  'Global policy': { en: 'Global policy', zh: '全局策略' },
  'Cline': { en: 'Cline', zh: 'Cline' },
  'Use proxy pool': { en: 'Use proxy pool', zh: '走代理池' },
  'Proxy': { en: 'Proxy', zh: '代理' },
  'Attempts': { en: 'Attempts', zh: '尝试数' },
  'Last OK': { en: 'Last OK', zh: '最近成功' },
  'pp_zone_col': { en: 'Prefer CN', zh: '国内优先' },
  'upstream_attempts_keyed_by_remark_name_kept_acros': { en: 'Upstream attempts that egressed via this proxy, keyed by remark name — kept across alias-preserving pool edits (subscription port changes included), pruned only when the proxy is removed', zh: '经此代理出网的上游尝试次数（按备注名记账——保留备注名的池编辑不清零，含订阅换端口；仅删除代理时剪除）' },
  'Average tunnel-setup time over successful attempts (TCP+TLS+CONNECT handshake only — excludes upstream first byte and task duration). Lower is better. Click to sort.': { en: 'Average tunnel-setup time over successful attempts (TCP+TLS+CONNECT handshake only — excludes upstream first byte and task duration). Lower is better. Click to sort.', zh: '成功尝试的平均隧道建立耗时（仅 TCP+TLS+CONNECT 握手——不含上游首字节与任务耗时）。越低越好。点击排序。' },
  'time_to_first_byte_from_request_start_to_the_fir': { en: 'Time to first byte: from request start to the first response byte (streaming = first upstream token; - = no response body, e.g. 413)', zh: '首字节耗时：请求开始到首个响应字节（流式=上游首 token 到达；-=无响应体如 413）' },
  'Avg tunnel-setup time of successful attempts (TCP+TLS+CONNECT), excluding upstream response; samples: ': { en: 'Avg tunnel-setup time of successful attempts (TCP+TLS+CONNECT), excluding upstream response; samples: ', zh: '成功尝试的平均隧道建立耗时（TCP+TLS+CONNECT），不含上游响应；样本数 ' },
  'Add API keys': { en: 'Add account', zh: '添加账号' },
  'all_its_keys_will_be_removed_this_cannot_be_undo': { en: 'All its keys will be removed. This cannot be undone.', zh: '该子平台的所有密钥都将被移除，此操作不可撤销。' },
  'Transport-layer success rate since the pool was last edited (upstream 4xx/5xx still counts as the proxy being online)': { en: 'Transport-layer success rate since the pool was last edited (upstream 4xx/5xx still counts as the proxy being online)', zh: '上次编辑代理池以来的传输层成功率（上游 4xx/5xx 不算代理失败）' },
  'Success rate over the last 50 attempts; red below 80% (min 10 samples).': { en: 'Success rate over the last 50 attempts; red below 80% (min 10 samples).', zh: '最近 50 次尝试的成功率；样本≥10 且低于 80% 时标红。' },
  'Clear data': { en: 'Clear data', zh: '清空数据' },
  'Wipe this browser\'s stored online-rate rows (manual edits and proxies no longer in the pool); the table falls back to current backend data.': { en: 'Wipe this browser\'s stored online-rate rows (manual edits and proxies no longer in the pool); the table falls back to current backend data.', zh: '清掉本浏览器留存的在线率行（手动改动与已不在池内的代理），表格回退到后端当前数据。' },
  'clear_the_browser_stored_online_rate_data_backen': { en: 'Clear the browser-stored online-rate data? Backend stats are untouched.', zh: '清空浏览器留存的在线率数据？后端统计不受影响。' },
  'cleared_local_online_rate_data': { en: 'Cleared local online-rate data', zh: '已清空本地在线率数据' },
  'Restore defaults': { en: 'Restore defaults', zh: '恢复默认' },
  'Restore the default Cline CLI headers': { en: 'Restore the default Cline CLI headers', zh: '恢复默认的 Cline CLI 请求头' },
  'headers_restored_to_defaults': { en: 'Headers restored to defaults', zh: '请求头已恢复默认' },
  'OpenCode keys without proxy bindings follow this switch.': { en: 'OpenCode keys without proxy bindings follow this switch.', zh: 'OpenCode 未绑定代理的 key 遵循此开关。' },
  'Clear bindings': { en: 'Clear bindings', zh: '清空代理' },
  'Enable all': { en: 'Enable all', zh: '一键启用' },
  // 批量启停（一键启用/一键禁用）的结果提示（2026-10-30 用户定：不提示等于失灵）
  'staged': { en: 'Staged ', zh: '已暂存 ' },
  'row_s_click_save_to_apply': { en: ' row(s) — click Save to apply', zh: ' 行——点「保存」后生效' },
  'all': { en: 'All ', zh: '全部 ' },
  'row_s_are_already_in_this_state_nothing_to_stage': { en: ' row(s) are already in this state — nothing to stage', zh: ' 行已经是该状态，无需暂存' },
  'no_rows_to_change': { en: 'No rows to change', zh: '没有可改动的行' },
  'sep.dot': { en: ' · ', zh: ' · ' },
  'row_s_skipped_locked': { en: ' row(s) skipped (locked)', zh: ' 行被互锁跳过' },
  'account_switch_staged_on_for': { en: 'Account switch staged on for ', zh: '已顺带暂存开启账号开关 ' },
  'row_s_so_the_gateway_switch_can_apply_click_save': { en: ' row(s) so the gateway switch can apply — click Save', zh: ' 行的账号开关，反代开关才生效——点「保存」提交' },
  'Direct connection': { en: 'Direct connection', zh: '直连' },
  'save': { en: 'Save', zh: '保存' },
  'Cline accounts without proxy bindings follow this switch.': { en: 'Cline accounts without proxy bindings follow this switch.', zh: 'Cline 未绑定代理的账号遵循此开关。' },
  'delete': { en: 'Delete', zh: '删除' },
  'test': { en: 'Test', zh: '测试' },
  'Reset': { en: 'Reset', zh: '重置' },
  'Open': { en: 'Open', zh: '打开' },
  'Admin panel:': { en: 'Admin panel:', zh: '管理面板：' },
  'API address:': { en: 'API address:', zh: 'API 地址：' },
  'Config export / import': { en: 'Config export / import', zh: '配置导入导出' },
  'Export config': { en: 'Export config', zh: '导出配置' },
  'Import config': { en: 'Import config', zh: '导入配置' },
  'Export contains credentials — keep the file safe. Import overwrites existing config.': { en: 'Export contains credentials — keep the file safe. Import overwrites existing config.', zh: '导出文件包含凭据——请妥善保管。导入会覆盖现有配置。' },
  'config_exported': { en: 'Config exported', zh: '配置已导出' },
  'config_imported': { en: 'Config imported', zh: '配置已导入' },
  'unsupported_backup_version': { en: 'Unsupported backup version', zh: '不支持的备份版本' },
  'invalid_backup_file': { en: 'Invalid backup file: ', zh: '备份文件无效：' },
  'import_replaces_sections_present_in_the_file_acc': { en: 'Import replaces sections present in the file (accounts / keys / proxies / combos ...). All imported identities start DISABLED. Continue?', zh: '导入将用文件内容替换当前对应的配置段（所有凭据、代理池、别名等，文件中存在的段都会替换）。导入的所有凭据一律禁用，需在面板逐个启用。继续？' },
  'Select all': { en: 'Select all', zh: '全选' },
  'Invert': { en: 'Invert', zh: '反选' },
  'Import statistics': { en: 'Import statistics', zh: '导入统计数据' },
  'no_platform_selected': { en: 'No platform selected', zh: '未选择任何平台' },
  'Confirm import': { en: 'Confirm import', zh: '确认导入' },
  'global': { en: 'Global', zh: '全局' },
  'no_matching_proxies': { en: 'No matching proxies', zh: '没有匹配的代理' },
  'Proxy isolation (identity ↔ exit binding)': { en: 'Proxy isolation (identity ↔ exit binding)', zh: '代理隔离（身份 ↔ 出口绑定）' },
  'Isolation mode': { en: 'Isolation mode', zh: '隔离模式' },
  'Enabled (default) — bound identities only ever use their bound exits': { en: 'Enabled (default) — bound identities only ever use their bound exits', zh: '启用（默认）—— 绑定的身份只从绑定出口出网' },
  'Disabled — ignore bindings; exits rotate per the strategy above (direct when pool off)': { en: 'Disabled — ignore bindings; exits rotate per the strategy above (direct when pool off)', zh: '关闭 —— 忽略绑定；出口按上方轮转策略轮换（未启用代理池时直连）' },
  'Enable backup proxies': { en: 'Enable backup proxies', zh: '启用备用代理' },
  // 网关设置页
  'API keys': { en: 'API keys', zh: 'API key' },
  'Generated keys authenticate client access to the proxy API; they only take effect when the API_KEY environment variable is not set.': { en: 'Generated keys authenticate client access to the proxy API; they only take effect when the API_KEY environment variable is not set.', zh: '生成的 key 用于客户端调用代理 API 鉴权，该 key 仅在未设置 API_KEY 环境变量时生效。' },
  'Generate new key': { en: 'Generate new key', zh: '生成新 key' },
  'Refresh models': { en: 'Refresh models', zh: '刷新模型' },
  'Automatically synced from the official model source upstream (every 5 minutes)': { en: 'Automatically synced from the official model source upstream (every 5 minutes)', zh: '自动同步上游的官方模型源（每 5 分钟）' },
  'Record admin logs': { en: 'Record admin logs', zh: '记录管理日志' },
  'Request headers (mimicking the Cline CLI)': { en: 'Request headers (mimicking the Cline CLI)', zh: '请求头（模拟 Cline CLI）' },
  'Header': { en: 'Header', zh: '请求头' },
  'Value': { en: 'Value', zh: '值' },
  'Add header': { en: 'Add header', zh: '添加请求头' },
  'Save headers': { en: 'Save headers', zh: '保存请求头' },
  'Attached to every Cline API request to mimic the official client.': { en: 'Attached to every Cline API request to mimic the official client.', zh: '随每个转发到 Cline API 的请求附上，用于模拟官方客户端。' },
  'Danger zone': { en: 'Danger zone', zh: '危险区' },
  'Delete all data': { en: 'Delete all data', zh: '删除全部数据' },
  'Deletes ALL persisted data (accounts, keys, proxies, config). Cannot be undone.': { en: 'Deletes ALL persisted data (accounts, keys, proxies, config). Cannot be undone.', zh: '删除所有持久化数据（所有凭据、代理、配置）。不可恢复。' },
  'delete_all_persisted_data_this_will_clear_cline_': { en: 'Delete ALL persisted data? This will clear Cline accounts and client keys, OpenCode keys, WorkBuddy accounts, the proxy pool, default model, request headers, scheduling strategy, custom aliases, tool rename config, sticky sessions, account prefs and display orders, usage ledgers, and request logs. This cannot be undone!', zh: '确定删除全部持久化数据？将清空所有平台的凭据、代理池、默认模型、请求头、调度策略、自定义别名、工具改名配置、粘性会话、账号意志与显示顺序、用量台账和请求日志，且不可撤销！' },
  'no_charge': { en: 'no charge', zh: '免费' },
  // 请求日志页
  'last 500 entries, persisted to data/requests.jsonl': { en: 'last 500 entries, persisted to data/requests.jsonl', zh: '最近 500 条，持久化到 data/requests.jsonl' },
  'Auto-refreshing': { en: 'Auto-refreshing', zh: '自动刷新中' },
  'Pause': { en: 'Pause', zh: '暂停' },
  'Time': { en: 'Time', zh: '时间' },
  'Source': { en: 'Source', zh: '来源' },
  'Method': { en: 'Method', zh: '方法' },
  'Path': { en: 'Path', zh: '路径' },
  'Model': { en: 'Model', zh: '模型' },
  'Route': { en: 'Route', zh: '路由' },
  'Upstream': { en: 'Upstream', zh: '凭据' },
  'Main': { en: 'Main', zh: '主' },
  'Backup': { en: 'Backup', zh: '备' },
  'Direct': { en: 'Direct', zh: '直连' },
  'direct': { en: 'Direct', zh: '直连' },
  'Status': { en: 'Status', zh: '状态' },
  'Duration': { en: 'Duration', zh: '耗时' },
  'cline': { en: 'cline', zh: 'cline' },
  'admin': { en: 'admin', zh: '管理' },
  'meta': { en: 'meta', zh: '元数据' },
  'other': { en: 'other', zh: '其他' },
  // Combos 页
  'Create custom alias': { en: 'Create custom alias', zh: '创建自定义别名' },
  'Clients use the alias ID as the model name; the proxy rewrites it to the target. Alias must not collide with real model IDs, and the target must stay on the same platform.': { en: 'Clients use the alias ID as the model name; the proxy rewrites it to the target. Alias must not collide with real model IDs, and the target must stay on the same platform.', zh: '客户端以别名 ID 作为模型名，代理将其改写为目标模型。别名不得与真实模型 ID 冲突，且目标必须属于同一平台。' },
  'Alias ID': { en: 'Alias ID', zh: '别名 ID' },
  'Existing custom aliases': { en: 'Existing custom aliases', zh: '现有自定义别名' },
  'Target model': { en: 'Target model', zh: '目标模型' },
  // opencode 页
  'OpenCode': { en: 'OpenCode', zh: 'OpenCode' },
  'On': { en: 'On', zh: '开' },
  'Off': { en: 'Off', zh: '关' },
  'Probe model (used by the Test buttons):': { en: 'Probe model (used by the Test buttons):', zh: '探测模型（Test 按钮使用）：' },
  'Key': { en: 'Key', zh: 'Key' },
  // zen / opencode org id（上游 85a17bf/a10986c：每 key 解析 x-opencode-org-id）
  'org': { en: 'Org', zh: '组织' },
  'org_col_title': { en: "x-opencode-org-id resolved per key from console/api/orgs; '- (fallback)' means the configured fallback is used because discovery returned nothing", zh: '按 key 从 console/api/orgs 解析的 x-opencode-org-id；"-(fallback)" 表示自动发现失败、使用了配置的兜底值' },
  'org_not_resolved': { en: 'not resolved yet — the header is omitted for this key (resolved on first request)', zh: '尚未解析——该 key 此次请求省略该头（首次请求时解析）' },
  'org_discovered_title': { en: 'discovered from console/api/orgs', zh: '从 console/api/orgs 自动发现' },
  'org_fallback_title': { en: 'discovery returned nothing for this key; using the configured fallback', zh: '该 key 自动发现失败，使用配置的兜底值' },
  'org_fallback_suffix': { en: ' (fallback)', zh: '（兜底）' },
  'org_id_single_key_only': { en: 'Org ID (single key only):', zh: 'Org ID（仅单 key 生效）：' },
  'org_id_usually_empty': { en: 'usually empty', zh: '通常留空' },
  'org_id_single_key_title': { en: "x-opencode-org-id. Upstream validates this against the key's workspace: a wrong value returns 403 \"Workspace access denied\", so sending nothing is always safe and is what the official client does for API keys. This field is only used when the pool has exactly ONE key and that key's org cannot be discovered; with two or more keys it is ignored entirely, because one value cannot match every key. Leave it empty unless you have a single key and know its exact org id.", zh: 'x-opencode-org-id。上游会校验该值与 key 的工作区是否匹配：值错误会返回 403「Workspace access denied」，因此不发永远安全，官方客户端对 API key 也是不发。该字段仅当池里恰好 1 把 key 且其 org 无法被自动发现时才会使用；≥2 把 key 时完全忽略（一个值不可能匹配所有 key 的工作区）。除非你是单 key 且确切知道它的 org id，否则留空。' },
  'zen_probe_auto': { en: 'auto — big-pickle first, then live models', zh: '自动——先 big-pickle，再用 live 目录' },
  'TTFB': { en: 'TTFB', zh: '首包耗时' },
  'Rate-limit defense': { en: 'Rate-limit defense', zh: '限流防御' },
  // 提示气泡（title 属性）此前未进翻译表，中文界面下显示英文
  'Switch language / 切换语言': { en: 'Switch language / 切换语言', zh: '切换语言' },
  'cooling_2': { en: 'cooling', zh: '冷却中' },
  'unban': { en: 'Unban', zh: '解禁' },
  'cool': { en: 'Cool', zh: '冷却' },
  'cooldown_cleared_1': { en: 'Cooldown cleared', zh: '已解除冷却' },
  'cooldown_set_manual': { en: 'Cooldown set (manual)', zh: '已手动冷却' },
  'unban_failed': { en: 'Unban failed: ', zh: '解禁失败：' },
  'cooldown_failed': { en: 'Cooldown failed: ', zh: '冷却失败：' },
  'clear_global_and_platform_cooldowns_plus_failure': { en: 'Clear global and platform cooldowns plus failure counters for this exit; use it when a one-off network hiccup wrongly cooled the only usable exit', zh: '清除该出口的全局/平台级冷却与失败计数；适用于单次网络抖动误冷却唯一可用出口的情况' },
  'take_this_exit_out_of_rotation_only_unban_clears': { en: 'Take this exit out of rotation — only Unban clears it', zh: '把该出口摘出轮转，只能"解禁"解除该状态' },
  'manual': { en: 'Manual', zh: '手动' },
  'Base URL': { en: 'Base URL', zh: 'Base URL' },
  'Max concurrency': { en: 'Max concurrency', zh: '最大并发' },
  'Rate-limit retries': { en: 'Rate-limit retries', zh: '限流重试次数' },
  'Save rate-limit config': { en: 'Save rate-limit config', zh: '保存限流配置' },
  'Context compaction (OpenCode official mechanism)': { en: 'Context compaction (OpenCode official mechanism)', zh: '上下文压缩（OpenCode 官方机制）' },
  'Auto-compaction': { en: 'Auto-compaction', zh: '自动压缩' },
  'Reserved buffer': { en: 'Reserved buffer', zh: '预留缓冲' },
  'Tail tokens kept': { en: 'Tail tokens kept', zh: '尾部保留 token' },
  'Summary model': { en: 'Summary model', zh: '摘要模型' },
  'empty = same as request model': { en: 'empty = same as request model', zh: '留空 = 与请求模型相同' },
  'Summary cap': { en: 'Summary cap', zh: '摘要上限' },
  'Save compaction config': { en: 'Save compaction config', zh: '保存压缩配置' },
  'sessions_are_minted_per_call_no_sticky_snapshot': { en: 'sessions are minted per call; no sticky snapshot', zh: '会话每次调用现铸；无粘性快照' },
  '.': { en: '.', zh: '。' },
  'context': { en: 'Context', zh: '上下文' },
  'maximum_context_length': { en: 'Maximum context length', zh: '最大上下文长度' },
  // 模型目录元数据标签（上游 2026-11-08 能力移植）
  'max_output_tokens': { en: 'Max output tokens', zh: '最大输出 tokens' },
  'reasoning': { en: 'reasoning', zh: '推理' },
  'supports_tools': { en: 'tools', zh: '工具' },
  'structured_output': { en: 'structured output', zh: '结构化输出' },
  'catalog_metadata_source': { en: 'metadata joined from upstream catalog', zh: '元数据补自上游模型目录' },
  'cline_catalog_feed_only': { en: 'Plugin FREE only', zh: '筛选插件免费' },
  'cline_catalog_feed_only_title': { en: 'The FREE group in the plugin UI is the official recommendation slot (feed free group); when on, only those models are listed.', zh: '插件 UI 的 FREE 组是官方推荐位（feed free 组）；开启后目录仅显示该组模型' },
  'filter_max_models': { en: 'Filter Max models', zh: '筛选Max模型' },
  'filter_max_models_title': { en: 'Only show models whose id ends with max (suffix match; minimax-m3 is not matched).', zh: '仅显示 id 以 max 结尾的模型（后缀匹配；minimax-m3 这类包含 max 的不会命中）' },
  'today': { en: 'Today', zh: '今日' },
  'total_1_1': { en: 'total', zh: '累计' },
  'tokens_exact_when_upstream_returns_usage_otherwi': { en: 'tokens (exact when upstream returns usage, otherwise estimated)', zh: 'tokens（上游返回 usage 时精确，否则为估算）' },
  // 模型状态标签
  'error': { en: 'error', zh: '错误' },
  // 通用 toast / 确认 / 片段
  'saved_1': { en: 'Saved ', zh: '已保存 ' },
  'WorkBuddy accounts without proxy bindings follow this switch.': { en: 'WorkBuddy accounts without proxy bindings follow this switch.', zh: 'WorkBuddy 未绑定代理的账号遵循此开关。' },
  'Other sub-platform keys without proxy bindings follow this switch.': { en: 'Other sub-platform keys without proxy bindings follow this switch.', zh: 'Other 子平台未绑定代理的 key 遵循此开关。' },
  'Pool': { en: 'Pool', zh: '启用' },
  'Routing participation. New rows start disabled — tick Pool to enable.': { en: 'Routing participation. New rows start disabled — tick Pool to enable.', zh: '路由参与开关：新增行默认禁用，勾选 Pool 后参与轮转。' },
  'Routing participation: unchecked keys never enter request rotation. Newly added keys start disabled — tick Pool to enable. Sessions are minted per upstream call.': { en: 'Routing participation: unchecked keys never enter request rotation. Newly added keys start disabled — tick Pool to enable. Sessions are minted per upstream call.', zh: '路由参与开关：不勾选的 key 不进入请求轮转。新增 key 默认禁用，勾选 Pool 后启用。会话每次上游调用现铸。' },
  'save_failed': { en: 'Save failed: ', zh: '保存失败：' },
  'test_failed': { en: 'Test failed: ', zh: '测试失败：' },
  'cooling_1_1': { en: ' — cooling', zh: ' —— 冷却中' },
  'check_failed': { en: 'Check failed: ', zh: '检查失败：' },
  'delete_failed': { en: 'Delete failed: ', zh: '删除失败：' },
  'refresh_failed': { en: 'Refresh failed: ', zh: '刷新失败：' },
  'started': { en: ' started', zh: ' 已开始' },
  'failed_1': { en: ' failed: ', zh: ' 失败：' },
  'completed': { en: ' completed', zh: ' 已完成' },
  'requesting': { en: 'Requesting...', zh: '请求中...' },
  'admin_session_expired': { en: 'Admin session expired', zh: '管理员会话已过期' },
  'export_failed': { en: 'Export failed: ', zh: '导出失败：' },
  'generation_failed': { en: 'Generation failed: ', zh: '生成失败：' },
  'add_failed': { en: 'Add failed: ', zh: '添加失败：' },
  'import_failed': { en: 'Import failed: ', zh: '导入失败：' },
  'create_failed': { en: 'Create failed: ', zh: '创建失败：' },
  'failed_to_load_accounts': { en: 'Failed to load accounts: ', zh: '账号加载失败：' },
  'failed_to_load_1': { en: 'Failed to load: ', zh: '加载失败：' },
  'all_persisted_data_deleted': { en: 'All persisted data deleted', zh: '已删除全部持久化数据' },
  'account_added': { en: 'Account added: ', zh: '账号已添加：' },
  'account': { en: 'Account ', zh: '账号 ' },
  'Available': { en: 'Available', zh: '可用' },
  'error_1_1': { en: 'Error', zh: '错误' },
  'sep.estimated_recovery': { en: '\nEstimated recovery: ', zh: '\n预计恢复：' },
  'sep.reason': { en: '\nReason: ', zh: '\n原因：' },
  'sep.http': { en: '\nHTTP: ', zh: '\nHTTP：' },
  'estimated_recovery': { en: ' (estimated recovery ', zh: '（预计恢复 ' },
  'remaining': { en: ' (remaining ', zh: '（剩余 ' },
  'sep.rparen': { en: ')', zh: '）' },
  'ok_2': { en: 'OK', zh: '成功' },
  'cooldown_cleared': { en: ' — cooldown cleared', zh: ' —— 冷却已清除' },
  'via': { en: ' via ', zh: '，模型 ' },
  'combo_created': { en: 'Combo created: ', zh: '自定义别名已创建：' },
  'delete_combo': { en: 'Delete combo ', zh: '删除自定义别名 ' },
  'clients_using_this_alias_will_no_longer_be_able_': { en: '? Clients using this alias will no longer be able to call it.', zh: '？使用该别名的客户端将无法继续调用。' },
  'delete_this_account': { en: 'Delete this account?', zh: '确定删除该账号？' },
  'delete_this_key_1': { en: 'Delete this key?', zh: '确定删除该 key？' },
  'oauth_failed': { en: 'OAuth failed: ', zh: 'OAuth 登录失败：' },
  'recovers': { en: 'Recovers ', zh: '恢复于 ' },
  'Model catalog': { en: 'Model catalog', zh: '模型目录' },
  'Upstream limits: 30 requests/min per key, 8 concurrent per key, 20 requests/min per account.': { en: 'Upstream limits: 30 requests/min per key, 8 concurrent per key, 20 requests/min per account.', zh: '上游限制：单个密钥 30 次/分钟、8 并发，单个账号 20 次/分钟。' },
  'Upstream limits: 60 requests/min per account, 100 requests/min per IP.': { en: 'Upstream limits: 60 requests/min per account, 100 requests/min per IP.', zh: '上游限制：每账号 60 次/分钟，每 IP 100 次/分钟。' },
  '). New keys start with routing disabled — tick Pool to enable.': { en: '). New keys start with routing disabled — tick Pool to enable.', zh: '）。新 key 默认不参与路由——勾选"启用"后生效。' },
  'dashboard': { en: 'dashboard', zh: '控制台' },
  // ---- 统一「刷新模型目录」提示（2026-10-31，见 refreshCatalog）----
  'syncing': { en: 'Syncing…', zh: '同步中…' },
  'catalog_synced': { en: 'Catalog synced: ', zh: '目录已同步：' },
  'models': { en: ' models', zh: ' 个模型' },
  'added_2': { en: 'added ', zh: '新增 ' },
  'new': { en: ' new', zh: ' 个' },
  'no_enabled_credential_enable_one_first_then_refr': { en: 'No enabled credential — enable one first, then refresh', zh: '没有启用的凭据 —— 请先启用凭据再刷新' },
  'upstream_returned_no_models_check_credentials_eg': { en: 'Upstream returned no models — check credentials, egress and upstream status', zh: '上游未返回任何模型 —— 请检查凭据、出口与上游状态' },
  'catalog_sync_started_in_the_background_reload_th': { en: 'Catalog sync started in the background — reload this page in a few seconds', zh: '目录同步已在后台启动 —— 稍后刷新本页查看结果' },
  'a_catalog_sync_is_already_running': { en: 'A catalog sync is already running', zh: '目录同步正在进行中' },
  'upstream_unavailable': { en: 'upstream unavailable', zh: '上游不可用' },
  'No models yet — click Refresh models': { en: 'No models yet — click Refresh models', zh: '暂无模型——点"刷新模型"' },
  'failed_to_load': { en: 'Failed to load', zh: '加载失败' },
  'invalid_proxy_format': { en: 'Invalid proxy format: ', zh: '代理格式无效：' },
  'No models': { en: 'No models', zh: '没有模型' },
  'official_feed': { en: '· official feed: ', zh: '· 官方源同步于 ' },
  'check_complete': { en: 'Check complete', zh: '检查完成' },
  'cooldown': { en: 'cooldown', zh: '冷却中' },
  'active_1_1': { en: 'active', zh: '可用' },
  'expired': { en: 'expired', zh: '已失效' },
  // Other 页（多子平台）
  'Other': { en: 'Other', zh: 'Other' },
  'Sub-platform': { en: 'Sub-platform', zh: '子平台' },
  'New sub-platform': { en: 'New sub-platform', zh: '新建子平台' },
  'Manage sub-platforms': { en: 'Manage sub-platforms', zh: '管理子平台' },
  'Reorder or delete sub-platforms': { en: 'Reorder or delete sub-platforms', zh: '排序或删除子平台' },
  'Manage': { en: 'Manage', zh: '管理' },
  'Drag a row to change the order; the order decides how sub-platforms appear in the selector.': { en: 'Drag a row to change the order; the order decides how sub-platforms appear in the selector.', zh: '拖动行可调整顺序；该顺序决定子平台在下拉框中的显示顺序。' },
  'Save order': { en: 'Save order', zh: '保存顺序' },
  'drag_to_reorder': { en: 'Drag to reorder', zh: '拖动以排序' },
  'delete_this_key': { en: 'Delete this key', zh: '删除此密钥' },
  'Name': { en: 'Name', zh: '名称' },
  'Name *': { en: 'Name *', zh: '名称 *' },
  'Models': { en: 'Models', zh: '模型' },
  'Model prefix (required)': { en: 'Model prefix (required)', zh: '模型前缀（必填）' },
  'Model prefix (required, unique) *': { en: 'Model prefix (required, unique) *', zh: '模型前缀（必填，唯一）*' },
  'name_and_prefix_are_required': { en: 'Name and prefix are required', zh: '名称和前缀为必填项' },
  'no_sub_platform_yet_click_new_sub_platform_to_ad_1': { en: 'No sub-platform yet. Click "New sub-platform" to add one.', zh: '暂无子平台。点击"新建子平台"添加一个。' },
  // misakano 面板族三平台（traework/xhxwork/loomy，2026-11-30 接入）
  'original_panel': { en: 'Original panel', zh: '原版入口' },
  'gateway_switch_is_off': { en: 'Gateway switch is off', zh: '网关开关未开启' },
  'enter_a_valid_phone_number': { en: 'Enter a valid phone number', zh: '请输入手机号' },
  'code_sent_check_your_phone': { en: 'Code sent — check your phone', zh: '验证码已发送——请查收短信' },
  'confirm_login': { en: 'Confirm login', zh: '确认登录' },
  'send_code': { en: 'Send code', zh: '发送验证码' },
  'phone_number': { en: 'Phone number', zh: '手机号' },
  'add_loomy_account': { en: 'Add Loomy account', zh: '添加 Loomy 账号' },
  'claim_newbie_tasks': { en: 'Newbie tasks', zh: '新手任务' },
  'traework_configuration': { en: 'TraeWork configuration', zh: 'TraeWork 配置' },
  'xhxwork_configuration': { en: 'XhxWork configuration', zh: 'XhxWork 配置' },
  'loomy_configuration': { en: 'Loomy configuration', zh: 'Loomy 配置' },
  'TraeWork accounts without proxy bindings follow this switch.': { en: 'TraeWork accounts without proxy bindings follow this switch.', zh: 'TraeWork 未绑定代理的账号遵循此开关。' },
  'XhxWork accounts without proxy bindings follow this switch.': { en: 'XhxWork accounts without proxy bindings follow this switch.', zh: 'XhxWork 未绑定代理的账号遵循此开关。' },
  'Loomy accounts without proxy bindings follow this switch.': { en: 'Loomy accounts without proxy bindings follow this switch.', zh: 'Loomy 未绑定代理的账号遵循此开关。' },
  'XhxWork': { en: 'XhxWork', zh: 'XhxWork' },
  'Loomy': { en: 'Loomy', zh: 'Loomy' },
  'model_catalog': { en: 'Model catalog', zh: '模型目录' },
  'Model rate filter': { en: 'Model rate filter', zh: '模型倍率筛选' },
  // ---- misakano 面板族配置区文案（2026-12-01 补齐：平台片段静态文本在
  // i18n_audit 盲区，须逐条人工核对）----
  'Picking and pool': { en: 'Picking and pool', zh: '选号与池' },
  'Pick strategy': { en: 'Pick strategy', zh: '选号策略' },
  'Weighted shortlist size': { en: 'Weighted shortlist size', zh: '加权候选短名单大小' },
  'Points floor': { en: 'Points floor', zh: '积分保底' },
  'Prefer daily bonus quota': { en: 'Prefer daily bonus quota', zh: '优先今日赠送额度' },
  'Strict model check (404 unknown)': { en: 'Strict model check (404 unknown)', zh: '严格模型校验（未知模型 404）' },
  'Dead-model TTL (days)': { en: 'Dead-model TTL (days)', zh: '失效模型保留天数' },
  'Cooldown and breaker': { en: 'Cooldown and breaker', zh: '冷却与熔断' },
  'Fallback cooldown (s)': { en: 'Fallback cooldown (s)', zh: '兜底冷却（秒）' },
  'Soft rate base (s)': { en: 'Soft rate base (s)', zh: '软限流基数（秒）' },
  'Soft rate cap (s)': { en: 'Soft rate cap (s)', zh: '软限流封顶（秒）' },
  '404 cooldown (s)': { en: '404 cooldown (s)', zh: '404 冷却（秒）' },
  'Breaker base (s)': { en: 'Breaker base (s)', zh: '熔断基数（秒）' },
  'Breaker cap (s)': { en: 'Breaker cap (s)', zh: '熔断封顶（秒）' },
  'Sticky TTL (s)': { en: 'Sticky TTL (s)', zh: '粘性 TTL（秒）' },
  'Quota refresh interval (min)': { en: 'Quota refresh interval (min)', zh: '额度刷新间隔（分钟）' },
  'Upstream identity': { en: 'Upstream identity', zh: '出站身份' },
  'Short RPC timeout (s)': { en: 'Short RPC timeout (s)', zh: '短请求超时（秒）' },
  'Keepalive min tokens': { en: 'Keepalive min tokens', zh: '保活最小 token 数' },
  'Account-rotate retries': { en: 'Account-rotate retries', zh: '换号重试次数' },
  'Send the code, type it in, then confirm.': { en: 'Send the code, type it in, then confirm.', zh: '先发验证码，填入后点确认。' },
  'loomy-version header': { en: 'loomy-version header', zh: 'loomy-version 头' },
  'Auto-fill imodel/ prefix': { en: 'Auto-fill imodel/ prefix', zh: '自动补全 imodel/ 前缀' },
  // ---- misakano 添加账号统一弹窗（2026-12-01：两 tab；微信扫码/密码登录按用户定不暴露）----
  'add_traework_account': { en: 'Add TraeWork account', zh: '添加 TraeWork 账号' },
  'add_xhxwork_account': { en: 'Add XhxWork account', zh: '添加 XhxWork 账号' },
  'browser_login_tab': { en: 'Browser callback', zh: '浏览器回跳' },
  'auth_page_login_tab': { en: 'Authorization page', zh: '授权页登录' },
  'refresh_token_tab': { en: 'refreshToken', zh: 'refreshToken' },
  'sms_login_tab': { en: 'SMS code login', zh: '验证码登录' },
  'SMS code': { en: 'SMS code', zh: '短信验证码' },
  'import_json_tab': { en: 'Import JSON', zh: '导入 JSON' },
  'realm': { en: 'Realm', zh: '地区' },
  'realm_cn': { en: 'CN (China)', zh: '国内版' },
  'realm_intl': { en: 'International', zh: '国际版' },
  'account_name': { en: 'Account name', zh: '账号名' },
  'callback_url': { en: 'Callback URL', zh: '回调链接' },
  'finish_login': { en: 'Exchange and add', zh: '换票并加入' },
  'add_with_refresh_token': { en: 'Add with refreshToken', zh: '用 refreshToken 加入' },
  'need_callback_url': { en: 'Paste the callback URL first', zh: '先粘贴回调链接' },
  'need_refresh_token': { en: 'Enter a refreshToken first', zh: '先填一条 refreshToken' },
  'tw_add_browser_hint': { en: 'Get an authorization link and finish login in the browser. The browser lands on an unreachable 127.0.0.1 callback page — paste the full address-bar URL below, then click "Exchange and add".', zh: '获取授权链接并在浏览器完成登录；登录后浏览器会停在打不开的 127.0.0.1 回调页——把地址栏整段贴回下面，点「换票并加入」。' },
  'xhx_add_browser_hint': { en: 'Open the authorization link and finish login; the account joins automatically (polled every 3s). If the panel is not on the same machine as the browser, paste the final address-bar URL below instead.', zh: '打开授权链接完成登录，账号自动入池（每 3 秒轮询）。若面板与浏览器不在同一台机器，登录完成后把地址栏整条链接粘到下面提交。' },
  'xhx_add_manual_tip': { en: 'Non-local access: the official page will callback to 127.0.0.1:{port}. After login, paste that address-bar URL below.', zh: '非本机访问：官方授权页只会回调 127.0.0.1:{port}。登录完成后把地址栏整条链接粘到下面提交。' },
  'refresh_token_direct_hint': { en: 'Exchange a refreshToken (xhx also accepts a pt- PAT) directly for credentials.', zh: '直接把 refreshToken（xhx 亦支持 pt- 开头的 PAT）换成凭证落盘。' },
  'lm_sms_hint': { en: 'Pick an account name, send the code, type it in, then confirm.', zh: '先填账号名，发验证码，填入后点确认。' },
  'lm_need_account_name': { en: 'New account requires an account name', zh: '新账号必须填账号名' },
  'lm_import_hint': { en: 'Paste one account JSON object or an array of them (same shape as auth files: name/loginid/password/session/proxy/login).', zh: '粘贴单个账号 JSON 对象或其数组（与 auth 文件同构：name/loginid/password/session/proxy/login）。' },
  'lm_import_done': { en: 'Import: {ok} ok, {fail} failed', zh: '导入完成：成功 {ok} 个，失败 {fail} 个' },
  'lm_need_json': { en: 'Paste account JSON first', zh: '先粘贴账号 JSON' },
  'lm_bad_json': { en: 'Invalid JSON: ', zh: 'JSON 解析失败：' },
  // FreePI（freepi.ai 免费日额度 key 池，2026-11-20 接入）
  'freepi_add_hint': { en: 'One per line: JWT-----nickname (nickname optional). Mint a token via the free-pi CLI GitHub device sign-in, or by hand: POST https://api.freepi.ai/auth/github/device, open verification_uri_complete, then POST /auth/token with the session_id. The JWT is valid 90 days.', zh: '每行一条：JWT-----昵称（昵称可省）。用 free-pi CLI 的 GitHub 设备授权铸造，或手动：POST https://api.freepi.ai/auth/github/device，打开 verification_uri_complete 完成授权，再带 session_id POST /auth/token。JWT 有效期 90 天。' },
  'freepi_device_start': { en: 'Sign in with GitHub (device code)', zh: 'GitHub 设备码登录' },
  'freepi_device_waiting': { en: 'Waiting for authorization…', zh: '等待授权…' },
  'freepi_device_retrying': { en: 'Transient error, retrying: ', zh: '瞬时错误，继续轮询：' },
  'freepi_device_stopped': { en: 'Polling stopped: ', zh: '已停止轮询：' },
  'freepi_device_failed': { en: 'Authorization failed: ', zh: '授权失败：' },
  'freepi_device_start_failed': { en: 'Device sign-in failed: ', zh: '设备码登录失败：' },
  'freepi_device_hint': { en: 'The code is pre-filled on the GitHub page — press Continue → Authorize, then wait here. The account is added automatically once authorized.', zh: 'GitHub 页面已预填设备码——点 Continue → Authorize，回本窗口等待；授权完成后账号自动入池。' },
  'freepi_account': { en: 'freepi account', zh: 'freepi 账号' },
  'activation_link': { en: 'Activation link', zh: '激活链接' },
  'device_code': { en: 'Device code', zh: '设备码' },
  'freepi_weight_hint': { en: 'Scheduling weight = remaining credits (unknown = 1). Higher balance serves more traffic — credits level out.', zh: '调度权重 = 剩余额度（未知按 1）：余额越多承接越多，额度自动趋平' },
  'freepi_config': { en: 'FreePI configuration', zh: 'FreePI 配置' },
  'freepi_routing_whitelist_on': { en: 'Only ticked models are served to clients.', zh: '仅勾选的模型对外提供路由。' },
  'freepi_routing_whitelist_off': { en: 'No models ticked — the whole catalog is served.', zh: '未勾选任何模型——目录全部对外路由。' },
  'freepi_routing_toggle_title': { en: 'Tick to route this model; unticked models are not served while any tick exists.', zh: '勾选后该模型对外路由；存在勾选时未勾选的模型不对外。' },
  'freepi_weight_enable': { en: 'Enable weight optimization', zh: '启用权重优化' },
  'freepi_weight_interval': { en: 'Weight optimization interval (minutes)', zh: '权重优化间隔（分钟）' },
  'freepi_weight_interval_invalid': { en: 'Interval must be a non-negative integer (minutes)', zh: '间隔必须是非负整数（分钟）' },
  'freepi_sticky_enable': { en: 'Session sticky routing', zh: '会话粘性路由' },
  'freepi_client_version': { en: 'Client version (x-client-version)', zh: '客户端版本（x-client-version）' },
  'freepi_client_version_hint': { en: 'Overrides the x-client-version header sent upstream. Empty = built-in default.', zh: '覆盖发往上游的 x-client-version 头。留空 = 使用内置默认值。' },
  'freepi_client_version_invalid': { en: 'Client version must look like x.y.z (e.g. 0.6.28), or empty to reset', zh: '客户端版本须形如 x.y.z（如 0.6.28），留空恢复默认' },
  'freepi_sticky_hint': { en: 'Keeps each (conversation, model) thread on one key. New threads avoid keys with active sessions. If the pinned key cools down for a long time the thread migrates; a late rejection rolls it back and locks it. Short cooldowns fail fast.', zh: '同一（会话, 模型）线程固定使用一把凭据；新线程避让活跃凭据。粘住的凭据长期冷却时自动迁移，迁移后被拒则回滚并上锁；短冷却快速失败。' },
  'active_sessions_hint': { en: 'Threads bound to this key with activity in the last 10 minutes.', zh: '最近 10 分钟内绑定到该凭据的活跃线程数。' },
  'clear_session_bindings': { en: 'Clear session bindings', zh: '清空会话绑定' },
  'Active sessions': { en: 'Active sessions', zh: '会话绑定' },
  'account_switch_off_the_account_does_not_exist_c': { en: 'Account master switch. Off = the account does not exist: check-in and all other maintenance tasks skip it, and it never routes.', zh: '账号总闸。关闭 = 该账号视同不存在:签到与全部维护任务一并跳过,且永不参与路由。' },
  'clear_session_bindings_confirm': { en: 'Clear every thread binding, migration chain and lock? Active threads are re-assigned on their next request.', zh: '清空全部线程绑定、迁移链与锁？活跃线程将在下一次请求时重新分配。' },
  'session_bindings_cleared': { en: 'Session bindings cleared', zh: '会话绑定已清空' },
  'freepi_weight_hint': { en: 'When on, keys are picked weighted-randomly by remaining credits; when off, the global rotation strategy applies, and the background credit refresh stops too.', zh: '开启后按各凭据剩余额度加权随机选号；关闭则使用全局轮转策略，关闭时后台刷新一并停止。' },
  'Remaining / daily allowance from the /me snapshot (free). Refills at UTC midnight.': { en: 'Remaining / daily allowance from the /me snapshot (free). Refills at UTC midnight.', zh: '来自 /me 快照的剩余/每日额度（免费）。UTC 零点补充。' },
  'Scheduling weight = remaining credits (unknown = 1). Higher balance serves more traffic — credits level out.': { en: 'Scheduling weight = remaining credits (unknown = 1). Higher balance serves more traffic — credits level out.', zh: '调度权重 = 剩余额度（未知按 1）。余额越高分到流量越多——额度趋于拉平。' },
  'Threads bound to this key with activity in the last 10 minutes.': { en: 'Threads bound to this key with activity in the last 10 minutes.', zh: '最近 10 分钟内有活动、绑定到此 key 的线程数。' },
  'Run the Test probe on every row (queries /me — free, does not spend credits).': { en: 'Run the Test probe on every row (queries /me — free, does not spend credits).', zh: '对每一行执行测试探测（查询 /me——免费，不消耗额度）。' },
  "Refresh every account's daily credit balance from /me (free).": { en: "Refresh every account's daily credit balance from /me (free).", zh: '从 /me 刷新全部账号的每日额度余额（免费）。' },
  'Clear every thread binding, migration chain and lock. Threads are re-assigned on their next request.': { en: 'Clear every thread binding, migration chain and lock. Threads are re-assigned on their next request.', zh: '清空全部线程绑定、迁移链与锁。线程下次请求时重新分配。' },
  'freepi_jwt_shape': { en: 'That does not look like a JWT (expected 3 dot-separated segments).', zh: '看起来不是合法 JWT（应为三段、以点分隔）。' },
  'refresh_credits': { en: 'Refresh credits', zh: '刷新额度' },
  'credits_refreshed': { en: 'Credits refreshed: ', zh: '已刷新额度：' },
  'daily_credits_refill_at': { en: 'Daily credits, refills at (UTC): ', zh: '每日额度，UTC 补充时刻：' },
  'daily_credits': { en: 'Daily credits', zh: '每日额度' },
  'no_models_refresh_to_sync': { en: 'No models yet — click "Refresh models" to sync from upstream', zh: '暂无模型 —— 点击"刷新模型"从上游同步' },
  'mk_models_need_routing': { en: 'No models yet — turn on the gateway switch for at least one account, then click "Refresh models"', zh: '暂无模型 —— 请先打开至少一个账号的反代开关，再点击"刷新模型"' },
  // FreePI 产品名恒等词条（§8b 允许不译，但静态叶子审计要求命中词典）
  'FreePI': { en: 'FreePI', zh: 'FreePI' },
  'FreePI keys without proxy bindings follow this switch.': { en: 'FreePI keys without proxy bindings follow this switch.', zh: 'FreePI 未绑定出口的凭据遵循此开关。' },
  'select_a_sub_platform_to_view_details': { en: 'Select a sub-platform to view details', zh: '请选择子平台以查看详情' },
  'no_sub_platform_yet_click_new_sub_platform_to_ad': { en: 'No sub-platform yet — click "New sub-platform" to add one', zh: '还没有子平台 —— 点击"新建子平台"添加' },
  'select_a_sub_platform_on_the_left': { en: 'Select a sub-platform on the left.', zh: '在左侧选择一个子平台。' },
  ' sub-platform(s). Models are exposed as <prefix>:<model-id>': { en: ' sub-platform(s). Models are exposed as <prefix>:<model-id>', zh: ' 个子平台。模型以 <prefix>:<model-id> 形式对外暴露' },
  'add_a_credential_then_refresh_models_or_add_one_': { en: 'Add a credential, then refresh models or add one manually', zh: '请添加凭据后刷新模型或手动添加模型' },
  'add_a_credential_first': { en: 'Add a credential first', zh: '请先添加凭据' },
  'no_available_models': { en: 'No available models', zh: '暂无可用模型' },
  'no_available_credentials': { en: 'No available credentials', zh: '暂无可用凭据' },
  'real_request': { en: 'Real request', zh: '真实请求' },
  'Re-sync the model catalog from the upstream (needs a credential)': { en: 'Re-sync the model catalog from the upstream (needs a credential)', zh: '从上游重新同步模型目录（需要凭据）' },
  'Send a real chat request using the first enabled credential': { en: 'Send a real chat request using the first enabled credential', zh: '使用第一个已启用凭据发送真实会话请求' },
  'sending': { en: 'Sending…', zh: '发送中…' },
  'request_succeeded': { en: 'Request succeeded', zh: '请求成功' },
  'request_failed': { en: 'Request failed', zh: '请求失败' },
  'test_message_please_reply_with_hello_only': { en: 'Test message, please reply with hello only', zh: '测试消息，请只回复你好' },
  'Add model': { en: 'Add model', zh: '添加模型' },
  'remove_this_manually_added_model': { en: 'Remove this manually added model', zh: '删除这个手动添加的模型' },
  'manual_model_removed': { en: 'Manual model removed', zh: '已删除手动添加的模型' },
  'remove_failed': { en: 'Remove failed: ', zh: '删除失败：' },
  'add model id manually': { en: 'add model id manually', zh: '手动输入模型 id' },
  'enter_a_model_id': { en: 'Enter a model id', zh: '请输入模型 id' },
  'no_models_yet_add_manually_or_add_a_key_and_clic': { en: 'No models yet — add manually or add a key and click Refresh models', zh: '暂无模型 —— 可手动添加，或添加密钥后点击"刷新模型"' },
  'enabled': { en: ' enabled', zh: ' 已启用' },
  'none_enabled': { en: 'none enabled', zh: '未启用' },
  'models_updated': { en: 'Models updated', zh: '模型已更新' },
  'Create': { en: 'Create', zh: '创建' },
  'sub_platform_created': { en: 'Sub-platform created', zh: '子平台已创建' },
  'added': { en: 'Added', zh: '已添加' },
  'test_passed': { en: 'Test passed', zh: '测试通过' },
  'strategy_env_locked_hint': { en: 'POOL_STRATEGY is set and takes precedence over this panel — unset the env var to control the rotation strategy here.', zh: 'POOL_STRATEGY 已设置并优先于面板——要在此处控制轮转策略请先取消该环境变量。' },
  'tool_rename': { en: 'Tool rename', zh: '工具改名' },
  'tool_rename_prefix': { en: 'Rename prefix', zh: '改写前缀' },
  'tool_rename_platforms': { en: 'Platforms', zh: '生效平台' },
  'tool_rename_pick_placeholder': { en: 'Click to pick platforms…', zh: '点击选择生效平台…' },
  'tool_rename_hint': { en: 'Outbound requests rename client tools to prefix+hash; responses restore original names automatically.', zh: '出站请求把客户端工具名改写为「前缀+哈希」，响应自动还原真名。' },
  'isolation_env_locked_hint': { en: 'PROXY_ISOLATION=true is set — isolation is forced on. Unset the env var (or set it to false) to control isolation from the panel.', zh: 'PROXY_ISOLATION=true 已设置——隔离被强制开启。取消该环境变量(或设为 false)才能在面板控制隔离。' },
  'account_rotation_strategy': { en: 'Account rotation strategy', zh: '账号轮转策略' },
  'which_credential_each_request_uses': { en: 'Which credential each request uses', zh: '每次请求用哪个凭据' },
  'round_robin_default_rotate_through_every_routable_credential_in_order': { en: 'Round robin (default) — rotate through every routable credential in order', zh: '轮询(默认)——按顺序轮流使用每个可路由凭据' },
  'fill_always_the_first_routable_credential_no_rotation': { en: 'Fill — always the first routable credential, no rotation', zh: '填充——固定用第一个可路由凭据,不轮转' },
  'random_pick_a_routable_credential_at_random': { en: 'Random — pick a routable credential at random', zh: '随机——随机挑一个可路由凭据' },
  'strategy_scope_hint': { en: 'Per-platform account selection strategy; WorkBuddy follows its own engine scheduling. POOL_STRATEGY env var takes precedence when set.', zh: '各平台的账号选择策略，其中 WorkBuddy 遵循其引擎的调度。设置了 POOL_STRATEGY 环境变量时以它为准。' },
  'footer_api_address': { en: 'API address:', zh: 'API 地址:' },
  'footer_admin_panel': { en: 'Admin panel: /admin/', zh: '管理面板:/admin/' },
  'proxy_list_hint': { en: 'One proxy per line: http://user:pass@host:port or socks5://host:port#alias. All upstreams share this list; unhealthy proxies are skipped automatically.', zh: '每行一条代理:http://user:pass@host:port 或 socks5://host:port#alias。所有上游共用这份列表,不健康的出口会被自动跳过。' },
  'proxy_isolation_hint': { en: 'Proxy isolation: each credential only egresses via its bound exits; when none is available it is skipped — never another exit or direct. Forced on when PROXY_ISOLATION=true.', zh: '代理隔离:每个凭据只从自己绑定的出口出网;都不可用时该凭据本轮跳过——绝不改走别的出口、也不直连。PROXY_ISOLATION=true 时强制开启。' },
  'request_logs_title': { en: 'Request logs — last 500 entries, persisted to data/requests.jsonl', zh: '请求日志——最近 500 条,落盘到 data/requests.jsonl' },
  'workbuddy_configuration': { en: 'WorkBuddy configuration', zh: 'WorkBuddy 配置' },
  'managed_by_the_admin_session': { en: 'Managed by the admin session', zh: '由管理会话托管' },
  'saved': { en: 'Saved', zh: '已保存' },
  'no_keys_configured': { en: 'No keys configured', zh: '未配置密钥' },
  'Create an entry for an upstream provider: shared Base URL, its API keys, and the model prefix its models are exposed under.': { en: 'Create an entry for an upstream provider: shared Base URL, its API keys, and the model prefix its models are exposed under.', zh: '为上游厂商创建条目：共享的 Base URL、其 API 密钥，以及模型对外暴露的前缀。' },
  'One API key per line for this sub-platform. New keys start with routing disabled — tick Pool to enable.': { en: 'One API key per line for this sub-platform. New keys start with routing disabled — tick Pool to enable.', zh: '每行一个 API 密钥。新密钥默认不参与路由 —— 勾选 Pool 启用。' },
  'No accounts yet': { en: 'No accounts yet', zh: '暂无账号信息,请添加' },
  'Ready': { en: 'Ready', zh: '就绪' },
  'Cooling': { en: 'Cooling', zh: '冷却中' },
  'Unknown': { en: 'Unknown', zh: '未知' },
  'balances_refreshed': { en: 'Balances refreshed', zh: '余额已刷新' },
  'Requesting authorization link...': { en: 'Requesting authorization link...', zh: '正在请求授权链接...' },
  'Open the link and complete the browser login.': { en: 'Open the link and complete the browser login.', zh: '打开链接并完成浏览器登录。' },
  'Authorization session created.': { en: 'Authorization session created.', zh: '授权会话已创建。' },
  'WorkBuddy account added': { en: 'WorkBuddy account added', zh: 'WorkBuddy 账号已添加' },
  'Authorization link copied': { en: 'Authorization link copied', zh: '授权链接已复制' },
  'Test whether the account works (success clears cooldown/expired state)': { en: 'Test whether the account works (success clears cooldown/expired state)', zh: '测试账号是否可用（成功会解除冷却/过期状态）' },
  'active_1': { en: 'Active', zh: '活跃' },
  'Expired': { en: 'Expired', zh: '已失效' },
  'No proxies configured': { en: 'No proxies configured', zh: '未配置代理' },
  'OpenCode config saved': { en: 'OpenCode config saved', zh: 'OpenCode 配置已保存' },
  'Follows the main slot': { en: 'Follows the main slot', zh: '跟随主出口' },
  'PROXY_ISOLATION=true is set — isolation is forced on. Unset the env var (or set it to false) to control isolation from the panel.': { en: 'PROXY_ISOLATION=true is set — isolation is forced on. Unset the env var (or set it to false) to control isolation from the panel.', zh: '已设置 PROXY_ISOLATION=true —— 隔离被强制开启。删除该环境变量（或设为 false）才能在面板控制隔离。' },
  'Backup proxies are disabled — follows the main slot': { en: 'Backup proxies are disabled — follows the main slot', zh: '备用代理已关闭 —— 跟随主代理' },
  'Admin access logging enabled': { en: 'Admin access logging enabled', zh: '已开启管理页访问日志' },
  'Admin access logging disabled': { en: 'Admin access logging disabled', zh: '已关闭管理页访问日志' },
  'Paused': { en: 'Paused', zh: '已暂停' },
  'Resume': { en: 'Resume', zh: '继续' },
  'No requests logged': { en: 'No requests logged', zh: '暂无请求记录' },
  'No combos yet — create one with the form above.': { en: 'No combos yet — create one with the form above.', zh: '还没有自定义别名 —— 用上方表单创建一个。' },
  'Failed to load model list': { en: 'Failed to load model list', zh: '模型列表加载失败' },
  'socks5 pool': { en: 'socks5 pool', zh: 'socks5 池' },
  'pending_activation': { en: 'Pending activation', zh: '待启用' },
  'Subscription URL': { en: 'Subscription URL', zh: '订阅链接（优先）' },
  'managed_by_the_subscription_url_clear_it_to_edit': { en: 'Managed by the subscription URL — clear it to edit manually', zh: '由订阅链接管理——清空后才能手动编辑' },
  'http://10.10.10.5:12321/proxy/socks.txt — the pool is then managed by this subscription; leave empty to edit the list manually': { en: 'http://10.10.10.5:12321/proxy/socks.txt — the pool is then managed by this subscription; leave empty to edit the list manually', zh: 'http://10.10.10.5:12321/proxy/socks.txt —— 填写后代理池由订阅管理；留空则手动编辑列表' },
  'Update frequency (cron)': { en: 'Update frequency (cron)', zh: '更新频率' },
  'Update now': { en: 'Update now', zh: '立即更新' },
  'updating': { en: 'Updating...', zh: '更新中...' },
  'update_done': { en: 'Update done', zh: '更新完成' },
  'subscription_merges_by_alias': { en: 'Subscription refresh merges by remark name: existing aliases get URL updates, new aliases are appended, aliases missing from the subscription are removed. Fetch failures keep the current pool.', zh: '订阅刷新按备注名合并：已有备注名更新 URL（端口跟订阅走，绑定/规则/统计不失配），新备注名追加，订阅中消失的备注名移除。拉取失败保留现池不变。' },
  '*/30 * * * * (min hour day month weekday)': { en: '*/30 * * * * (min hour day month weekday)', zh: '*/30 * * * *（分 时 日 月 周）' },
  'Click to copy': { en: 'Click to copy', zh: '点击复制' },
  'remove_this_key_from_the_pool': { en: 'Remove this key from the pool', zh: '将该密钥移出池' },
  'next_in_rotation': { en: 'next in rotation', zh: '轮换顺序中的下一个' },
  'Proxy pool saved': { en: 'Proxy pool saved', zh: '代理池已保存' },
  'Global policy saved': { en: 'Global policy saved', zh: '全局策略已保存' },
  'Proxy isolation settings saved': { en: 'Proxy isolation settings saved', zh: '代理隔离设置已保存' },
  'Account deleted': { en: 'Account deleted', zh: '账号已删除' },
  'Key deleted': { en: 'Key deleted', zh: 'key 已删除' },
  'Key generated': { en: 'Key generated', zh: 'key 已生成' },
  'New key generated (click to copy)': { en: 'New key generated (click to copy)', zh: '新 key 已生成（点击复制）' },
  'Copied to clipboard': { en: 'Copied to clipboard', zh: '已复制到剪贴板' },
  'Rows with a value but no key were ignored': { en: 'Rows with a value but no key were ignored', zh: '有值但没有键名的行已被忽略' },
  'Headers saved': { en: 'Headers saved', zh: '请求头已保存' },
  'Enter a token or API key': { en: 'Enter a token or API key', zh: '请输入 token 或 API key' },
  'Enter an alias ID': { en: 'Enter an alias ID', zh: '请输入别名 ID' },
  'Select a target model': { en: 'Select a target model', zh: '请选择目标模型' },
  'Combo deleted': { en: 'Combo deleted', zh: '自定义别名已删除' },
  'testing': { en: 'Testing', zh: '测试中' },
  'Checking': { en: 'Checking', zh: '检查中' },
  'No opencode keys configured': { en: 'No opencode keys configured', zh: '没有配置任何 opencode key' },
  'Probe the rate limit; if still limited, stays cooling with a recovery time': { en: 'Probe the rate limit; if still limited, stays cooling with a recovery time', zh: '探测限流状态；若仍在限流则保持冷却并显示恢复时间' },
  // 静态 hint 段落与状态标签补漏（TreeWalker 按文本节点整段匹配）
  'Counted since process start.': { en: 'Counted since process start.', zh: '统计自进程启动起。' },
  'No API keys yet': { en: 'No API keys yet', zh: '还没有 API key' },
  '— no sub-platform yet —': { en: '— no sub-platform yet —', zh: '— 还没有子平台 —' },
  'Search models…': { en: 'Search models…', zh: '搜索模型…' },
  // 封禁模型区（模型黑名单）
  'Banned models': { en: 'Banned models', zh: '封禁模型' },
  'Ban reason': { en: 'Ban reason', zh: '封禁原因' },
  'ban': { en: 'Ban', zh: '封禁' },
  'Blocked at': { en: 'Blocked at', zh: '封禁时间' },
  'unblock': { en: 'Unblock', zh: '解禁' },
  'no_blocked_models': { en: 'No blocked models', zh: '暂无被封禁的模型' },
  'testing_1': { en: 'Testing...', zh: '测试中…' },
  'reachable_you_can_unblock_it': { en: 'reachable — you can unblock it', zh: '请求成功——可以解禁' },
  'unblock_this_model_it_becomes_available_in_v1_mo': { en: 'Unblock this model? It becomes available in /v1/models again; the same upstream error will ban it again.', zh: '解禁该模型？它会重新出现在 /v1/models；若上游仍报同样的错误，程序会再次封禁。' },
  'ban_this_model_it_is_removed_from_v1_models_imme': { en: 'Ban this model? It is removed from /v1/models immediately; you can unblock it in the Banned models table.', zh: '封禁该模型？它会立即从 /v1/models 移除；之后可在封禁模型表中解禁。' },
  'banned': { en: 'Banned: ', zh: '已封禁：' },
  'select_platform': { en: 'Select platform', zh: '选择平台' },
  'select_platform_first': { en: 'Select platform first', zh: '请先选择平台' },
  'Ban matched': { en: 'Ban matched', zh: '批量封禁' },
  'quota_parked': { en: 'Quota parked', zh: '额度停放' },
  'Unblock selected': { en: 'Unblock selected', zh: '批量解禁' },
  'nothing_selected': { en: 'Nothing selected', zh: '未勾选任何模型' },
  'unblock_the_selected_models_they_are_re_banned_a': { en: 'Unblock the selected models? They are re-banned automatically on the same upstream error.', zh: '解禁勾选中的模型？同样的上游错误会再次自动封禁。' },
  'Keyword (case-insensitive)': { en: 'Keyword (case-insensitive)', zh: '关键字（大小写不敏感）' },
  'keyword_is_required': { en: 'Keyword is required', zh: '请输入关键字' },
  'ban_all_models_of_this_platform_containing_the_k': { en: 'Ban all models of this platform containing the keyword (case-insensitive)?', zh: '封禁该平台所有包含关键字的模型（大小写不敏感）？' },
  'unblocked': { en: 'Unblocked: ', zh: '已解禁：' },
  'no_matching_ban_entry_it_may_have_been_unblocked': { en: 'No matching ban entry — it may have been unblocked already.', zh: '未找到对应的封禁条目——可能已经解禁过了。' },
  'Gateway': { en: 'Gateway', zh: '网关' },
  'Stream idle timeout (s)': { en: 'Stream idle timeout (s)', zh: '流中空闲超时（秒）' },
  'Model cooldown': { en: 'Model cooldown', zh: '模型冷却' },
  'Reject unknown models': { en: 'Reject unknown models', zh: '拒绝未知模型' },
  'Session sticky': { en: 'Session sticky', zh: '会话粘性路由' },
  'International realms': { en: 'International realms', zh: '国际版域' },
  'Save config': { en: 'Save config', zh: '保存配置' },
  'Daily check-in for every account whose account switch is on (upstream schedule applies too)': { en: 'Daily check-in for every account whose account switch is on (upstream schedule applies too)', zh: '对账号总闸开启的账号执行每日签到（上游定时任务同样生效）' },
  'Models appear here once an account is enabled — the catalog follows the engine realms': { en: 'Models appear here once an account is enabled — the catalog follows the engine realms', zh: '启用账号后此处才会显示——目录跟随引擎域' },
  'Models appear here once an account is enabled — the catalog syncs from upstream': { en: 'Models appear here once an account is enabled — the catalog syncs from upstream', zh: '启用账号后此处才会显示——目录从上游同步' },
  'Models appear here once a credential is enabled — the catalog syncs from upstream': { en: 'Models appear here once a credential is enabled — the catalog syncs from upstream', zh: '启用凭据后此处才会显示——目录从上游同步' },
  'No models yet — click Refresh models': { en: 'No models yet — click Refresh models', zh: '暂无模型——点刷新模型' },
  'Add accounts': { en: 'Add accounts', zh: '添加账号' },
  'Credentials (one per line)': { en: 'Credentials (one per line)', zh: '凭据（每行一条）' },
  'One token----refreshToken line per account (both required — the engine refreshes with a freshly minted device key; token-only credentials cannot pass import validation). Portable snapshot JSON / ZIP import lives in the original panel (Original panel, top right). New accounts start with routing off.': { en: 'One token----refreshToken line per account (both required — the engine refreshes with a freshly minted device key; token-only credentials cannot pass import validation). Portable snapshot JSON / ZIP import lives in the original panel (Original panel, top right). New accounts start with routing off.', zh: '每行一条 token----refreshToken（两者都必须——引擎用现场铸造的设备密钥续期；仅 token 的凭据无法通过导入校验）。便携快照 JSON / ZIP 导入在右上角"原版入口"里。新账号默认不参与路由。' },
  'account_1': { en: 'Account #', zh: '账号 #' },
  'sep.emdash': { en: ' — ', zh: ' — ' },
  'credits': { en: ' — credits: ', zh: ' — 额度：' },
  'enter_at_least_one_credential_line': { en: 'Enter at least one credential line', zh: '请至少输入一行凭据' },
  'failed_2': { en: ', failed ', zh: '，失败 ' },
  'Remove this account from the pool': { en: 'Remove this account from the pool', zh: '把该账号移出账号池' },
  'routable': { en: 'routable', zh: '可路由' },
  'Disabled': { en: 'Disabled', zh: '已禁用' },
  'disabled_1_1': { en: 'disabled', zh: '已禁用' },
  'engine_unavailable_see_server_log': { en: 'engine unavailable — see server log', zh: '引擎未运行——见服务端日志' },
  'breaker': { en: 'Breaker', zh: '熔断' },
  'degraded': { en: 'Degraded', zh: '降权' },
  'Web authorization': { en: 'Web authorization', zh: '网页授权' },
  'Manual paste': { en: 'Manual paste', zh: '手动填写' },
  'Discard staged selections and reload the saved ban state': { en: 'Discard staged selections and reload the saved ban state', zh: '放弃暂存的勾选，恢复为已保存的封禁状态' },
  'staged_selections_reset': { en: 'Staged selections reset', zh: '已复位暂存的勾选' },
  'Refresh balances': { en: 'Refresh balances', zh: '刷新余额' },
  'Auto check-in': { en: 'Auto check-in', zh: '自动签到' },
  'token_expired': { en: 'Token expired', zh: 'token 已过期' },
  'checked_in': { en: 'Checked in', zh: '签到成功' },
  'check_in_failed': { en: 'Check-in failed', zh: '签到失败' },
  'check_in_done': { en: 'Check-in done: ', zh: '签到完成：' },
  ' already': { en: ' already', zh: ' 个已签过' },
  'failed': { en: ' failed', zh: ' 个失败' },
  'account_ready': { en: 'Account ready: ', zh: '账号就绪：' },
  'account_already_in_the_pool': { en: 'Account already in the pool: ', zh: '账号已在池中：' },
  'authorization_failed': { en: 'Authorization failed: ', zh: '授权失败：' },
  'Remaining credits from the latest snapshot (auto-refreshed in the background; Test refreshes on demand)': { en: 'Remaining credits from the latest snapshot (auto-refreshed in the background; Test refreshes on demand)', zh: '最新快照的剩余额度（后台自动刷新；Test 按钮即时刷新）' },
  'account_master_switch_off_the_account_does_not_e': { en: 'Account master switch. Off = the account does not exist: check-in, balance refresh and Test all skip it, and it never routes.', zh: '账号总开关。关闭 = 账号视为不存在：签到、余额刷新与 Test 全部跳过，也绝不参与路由。' },
  // 2026-10-29 汉化遗留修复：代理健康表头（原模板写死中文）、后端固定消息、
  // zen egress 徽标、combos 空态等（详见当次审查台账）。标识词/技术值不译：
  'Proxy health': { en: 'Proxy health', zh: '代理健康' },
  'platform_cooldown': { en: 'Platform cooldown', zh: '平台冷却' },
  'Online rate': { en: 'Online rate', zh: '在线率' },
  'Recent online rate': { en: 'Recent online rate', zh: '最近在线率' },
  'Avg handshake': { en: 'Avg handshake', zh: '平均握手延迟' },
  // 2026-11-03 代理测试按钮（proxy_probe 方案一：中性目标 3 采样取最小值，
  // 样本计入在线率/握手统计但不触发冷却）。「Test」复用既有词条，
  // 勿在此重复添加；测试中态复用既有「Testing」词条 + .loading 转圈样式。
  'Test latency': { en: 'Test latency', zh: '代理测试' },
  'latency_test_finished': { en: 'Latency test finished', zh: '代理测试完成' },
  'proxy_test_failed': { en: 'Proxy test failed: ', zh: '代理测试失败：' },
  'Send up to 3 HTTPS probes per exit to the target in the input box (default www.gstatic.com/generate_204) through the same dial stack as real traffic; shows the min latency of successful samples and feeds the online-rate and handshake stats. Never touches routing or cooldowns.': { en: 'Send up to 3 HTTPS probes per exit to the target in the input box (default www.gstatic.com/generate_204) through the same dial stack as real traffic; shows the min latency of successful samples and feeds the online-rate and handshake stats. Never touches routing or cooldowns.', zh: '每条出口对测速目标发最多 3 次 HTTPS 探测，根据结果更新在线率与测试列数据，路由与冷却不受影响。' },
  'Latest manual latency test: min / median over up to 3 HTTPS probes to the configured target through the same dial stack as real traffic; the samples also feed the rate and handshake stats. Routing and cooldowns are untouched. Click to sort.': { en: 'Latest manual latency test: min / median over up to 3 HTTPS probes to the configured target through the same dial stack as real traffic; the samples also feed the rate and handshake stats. Routing and cooldowns are untouched. Click to sort.', zh: '最近一次手动延迟测试：对配置的测速目标最多 3 次 HTTPS 探测的最小/中位延迟，与真实请求同一拨号栈；样本同时计入在线率与握手统计。路由与冷却不受影响。点击排序。' },
  // 2026-11-03 测速目标输入框（回车/失焦即存，留空回默认）
  'test_target_saved': { en: 'Test target saved', zh: '测速地址已保存' },
  'test_target_failed': { en: 'Test target failed: ', zh: '测速地址保存失败：' },
  // 2026-11-03 行内单出口测试按钮（「Test」复用既有词条勿重复添加）
  'test_just_this_exit_3_probes_to_the_configured_t': { en: 'Test just this exit: 3 probes to the configured target; updates the Test column and the online-rate stats of this row. Display only — routing and cooldowns are untouched.', zh: '使用当前出口对测速目标发最多 3 次 HTTPS 探测，根据结果更新在线率与测试列数据，路由与冷却不受影响。' },
  'Rates are sampled passively from real traffic and manual latency tests — no background probing. "No data" = unused since the last pool edit; editing the proxy list resets counters.': { en: 'Rates are sampled passively from real traffic and manual latency tests — no background probing. "No data" = unused since the last pool edit; editing the proxy list resets counters.', zh: '在线率被动采样自真实流量与手动延迟测试——无后台探测。“无数据”=自上次编辑代理池后未使用；编辑代理列表会清零计数。' },
  'Credentials saved to server': { en: 'Credentials saved to server', zh: '凭据已写入服务器' },
  'Account already exists': { en: 'Account already exists', zh: '账号已存在' },
  'account_2': { en: 'account #', zh: '账号#' },
  'proxy_pool_updated': { en: 'Proxy pool updated: ', zh: '代理池已更新：' },
  'entries': { en: ' entries', zh: ' 条' },
  'subscription identical to current pool, skipped': { en: 'subscription identical to current pool, skipped', zh: '订阅内容与现池一致，跳过替换' },
  'workbuddy_account_imported': { en: 'WorkBuddy account imported', zh: 'WorkBuddy 账号已导入' },
  'no_models_on_this_platform': { en: 'No models on this platform', zh: '该平台暂无模型' },
  'empty_reply': { en: '(empty reply)', zh: '（空回复）' },
  'auto-banned: account tier lacks access to this model': { en: 'auto-banned: account tier lacks access to this model', zh: '账号权限不足，自动封禁' },
  'auto-banned: model removed from official free feed': { en: 'auto-banned: model removed from official free feed', zh: '官方免费目录已下线，自动封禁' },
  'banned manually by admin': { en: 'banned manually by admin', zh: '管理员手动封禁' },
  'auto-banned: model name not available on this gateway (4023)': { en: 'auto-banned: model name not available on this gateway (4023)', zh: '模型名不可用，自动封禁' },
  'session_routing_mode_maintenance_tasks_are_disab': { en: 'Session-routing mode: maintenance tasks are disabled by the ONLY_ROUTER environment variable — auto check-in, balance refresh, task center and similar controls have no effect.', zh: '仅会话路由模式：维护任务已被环境变量 ONLY_ROUTER 停用——自动签到、余额刷新、任务中心等控件不会生效。' },
  'reset': { en: 'Reset', zh: '重置' },
  "Run the batch test once on every platform's credential list (Cline / FreePI / OpenCode / TraeWork / xhxwork / loomy / Other / WorkBuddy), one platform at a time": { en: "Run the batch test once on every platform's credential list (Cline / FreePI / OpenCode / TraeWork / xhxwork / loomy / Other / WorkBuddy), one platform at a time", zh: '逐平台批量测一次每个平台的凭据列表' },
  "Refresh every enabled account's credit snapshot (feeds the Credits column)": { en: "Refresh every enabled account's credit snapshot (feeds the Credits column)", zh: '刷新每个已启用账号的额度快照（给额度列）' },
  'weight_optimize': { en: 'Weight optimize', zh: '权重优化' },
  'Weight optimize cron': { en: 'Weight optimize cron', zh: '权重优化 cron' },
  'weight_col': { en: 'Weight', zh: '权重' },
  'weight_nearest': { en: 'Nearest expiry', zh: '最近到期' },
  'weight_need_total': { en: 'Expiring in 7 days', zh: '7 天内到期' },
  'weight_daily_need': { en: 'Daily need', zh: '日均需耗' },
  'weight_suggested': { en: 'Suggested share', zh: '建议占比' },
  'apply_share': { en: 'Apply shares', zh: '应用占比' },
  'clear_share': { en: 'Clear shares', zh: '清除占比' },
  'reserve_tag': { en: 'Reserve', zh: '保底' },
  "Compute suggested account shares from expiring-credit daily need and write them into pool.account_share": { en: "Compute suggested account shares from expiring-credit daily need and write them into pool.account_share", zh: '按快过期积分的日均需耗计算建议占比并写入 pool.account_share' },
  "Current share of account traffic from pool.account_share, normalized within the share table (written by Weight optimize; '-' = not in the table, falls back to weighted random)": { en: "Current share of account traffic from pool.account_share, normalized within the share table (written by Weight optimize; '-' = not in the table, falls back to weighted random)", zh: '该账号当前从 pool.account_share 分得的流量占比（占比表内归一化；由「权重优化」写入；「-」= 不在表内，走普通加权随机）' },
  'reserve_tag_title': { en: 'Reserve account: no expiring batches, shares assigned from the 20% reserve by balance', zh: '保底号：无快过期批次，从 20% 保底份额按余额比例分得' },
  'share_no_pressure': { en: 'No expiring-credit pressure — nothing to optimize', zh: '当前无快过期积分压力，无需优化' },
  'share_applied': { en: 'Shares applied and hot-reloaded', zh: '占比已应用并热生效' },
  'share_cleared': { en: 'Shares cleared — back to weighted random', zh: '占比已清除，回落加权随机路由' },
  'share_optimize_failed': { en: 'Share optimize failed: ', zh: '权重优化失败：' },
  'share_apply_failed': { en: 'Share write failed: ', zh: '占比写入失败：' },
  'no expiring credits pressure — nothing to optimize': { en: 'No expiring-credit pressure — nothing to optimize', zh: '无快过期积分压力，无需优化' },
  'account_priority configured — shares only apply within the current priority tier': { en: 'account_priority configured — shares only apply within the current priority tier', zh: '已配置 account_priority：占比仅对当前优先层内的号生效' },
  'no eligible accounts': { en: 'No eligible accounts', zh: '无参与优化的账号' },
  'Manual unban while a cooldown is active (global or platform-scoped): clears the cooldown and the failure counters so the exit rejoins the rotation immediately.': { en: 'Manual unban while a cooldown is active (global or platform-scoped): clears the cooldown and the failure counters so the exit rejoins the rotation immediately.', zh: '冷却期间手动解封（全局或平台）：清除冷却与失败计数，该出口立即回到轮转。' },
  'Counted locally by this proxy from upstream usage events': { en: 'Counted locally by this proxy from upstream usage events', zh: '本代理里本地统计，与官方免费额度无关' },
  'Delete': { en: 'Delete', zh: '删除' },
  'expired_1': { en: 'Expired', zh: '已失效' },
  'authenticated': { en: 'Authenticated', zh: '已认证' },
  'ready': { en: 'Ready', zh: '就绪' },
  'suspended': { en: 'Suspended', zh: '已挂起' },
  'unknown': { en: 'Unknown', zh: '未知' },
  'add': { en: 'Add', zh: '添加' },
  'add_account': { en: 'Add account', zh: '添加账号' },
  'add_accounts': { en: 'Add accounts', zh: '添加账号' },
  'add_credentials': { en: 'Add credentials', zh: '添加凭据' },
  'add_header': { en: 'Add header', zh: '添加请求头' },
  'add_model': { en: 'Add model', zh: '添加模型' },
  'append': { en: 'Append', zh: '追加' },
  'ban_matched': { en: 'Ban matched', zh: '批量封禁' },
  'check_in_all': { en: 'Check in all', zh: '全部签到' },
  'clear_bindings': { en: 'Clear bindings', zh: '清空代理' },
  'clear_data': { en: 'Clear data', zh: '清空数据' },
  'close': { en: 'Close', zh: '关闭' },
  'confirm': { en: 'Confirm', zh: '确认' },
  'confirm_import': { en: 'Confirm import', zh: '确认导入' },
  'create': { en: 'Create', zh: '创建' },
  'create_custom_alias': { en: 'Create custom alias', zh: '创建自定义别名' },
  'delete_all_data': { en: 'Delete all data', zh: '删除全部数据' },
  'disable_all': { en: 'Disable all', zh: '全部停用' },
  'discard': { en: 'Discard', zh: '复位' },
  'discard_changes': { en: 'Discard changes', zh: '放弃修改' },
  'enable_all': { en: 'Enable all', zh: '全部启用' },
  'export_config': { en: 'Export config', zh: '导出配置' },
  'generate_new_key': { en: 'Generate new key', zh: '生成新密钥' },
  'get_authorization_link': { en: 'Get authorization link', zh: '获取授权链接' },
  'import_config': { en: 'Import config', zh: '导入配置' },
  'import_json': { en: 'Import JSON', zh: '导入 JSON' },
  'invert': { en: 'Invert', zh: '反选' },
  'manage': { en: 'Manage', zh: '管理' },
  'new_sub_platform': { en: 'New sub-platform', zh: '新建子平台' },
  'open': { en: 'Open', zh: '打开' },
  'pause': { en: 'Pause', zh: '暂停' },
  'pet_patrol': { en: 'Pet patrol', zh: '宠物巡检' },
  'refresh': { en: 'Refresh', zh: '刷新' },
  'refresh_all': { en: 'Refresh all', zh: '全部刷新' },
  'refresh_balances': { en: 'Refresh balances', zh: '刷新余额' },
  'refresh_login': { en: 'Refresh login', zh: '刷新登录' },
  'refresh_models': { en: 'Refresh models', zh: '刷新模型' },
  'reorder_credential_proxies_by_latency': { en: 'Reorder credential proxies by latency', zh: '按延迟重排凭据代理' },
  'restore_defaults': { en: 'Restore defaults', zh: '恢复默认' },
  'run_all': { en: 'Run all', zh: '全部运行' },
  'save_compaction_config': { en: 'Save compaction config', zh: '保存压缩配置' },
  'save_config': { en: 'Save config', zh: '保存配置' },
  'save_headers': { en: 'Save headers', zh: '保存请求头' },
  'save_order': { en: 'Save order', zh: '保存顺序' },
  'save_proxy_exclusion_rules': { en: 'Save config', zh: '保存配置' },
  'save_proxy_pool': { en: 'Save config', zh: '保存配置' },
  'save_rate_limit_config': { en: 'Save rate-limit config', zh: '保存限速配置' },
  'scan_tasks': { en: 'Scan tasks', zh: '扫描任务' },
  'select_all': { en: 'Select all', zh: '全选' },
  'task_center': { en: 'Task center', zh: '任务中心' },
  'test_all': { en: 'Test all', zh: '全部测试' },
  'test_all_credentials': { en: 'Test all credentials', zh: '全量测试' },
  'test_latency': { en: 'Test latency', zh: '测试延迟' },
  'unblock_selected': { en: 'Unblock selected', zh: '批量解禁' },
  'update_now': { en: 'Update now', zh: '立即更新' },
  'copy': { en: 'Copy', zh: '复制' },
  'activity_all': { en: 'Activity all', zh: '连登活跃' },
  'alias_is_a_proxies_identity': { en: "The alias (#name) is a proxy's identity — re-binding survives alias-preserving URL changes.", zh: '别名（#name）是代理的身份——URL 变更但别名保留时，绑定关系仍有效。' },
  'rows_follow_the_backend_pool': { en: 'Rows follow the backend pool; values persist in this browser to survive pool edits (add-only — a returning proxy picks up its stored numbers). Console override: proxyRateSet(\'香港-01\', 0.42).', zh: '行与后端代理池同步；数值存于本浏览器以便在池编辑后恢复（只增不减——已返回的代理会沿用存过的数字）。控制台覆盖：proxyRateSet(\'香港-01\', 0.42)。' },
  'import_will_replace_all': { en: 'Import will replace ALL persisted config with the file contents. Confirm whether to keep each platform\'s credential enabled states.', zh: '导入将用文件内容替换全部持久化配置。请确认是否保留各平台凭据的启用状态。' },
};
function T(key) { return lookup(key); }
// loadRuntimeFlags 启动时拉一次运行时开关快照；ONLY_ROUTER=true 时面板顶部
// 常驻提示条，说明维护类控件被 env 强制停用——不让"开关显示开着但任务不跑"
// 的撒谎控件存在（2026-10-29）。拉取失败视为未开启（提示条只是展示增强）。
async function loadRuntimeFlags() {
  try {
    const d = await api('GET', '/runtime-flags');
    if (d.data && d.data.onlyRouter) showOnlyRouterNotice();
  } catch (e) { /* ignore */ }
}
function showOnlyRouterNotice() {
  if (document.getElementById('onlyRouterNotice')) return;
  const bar = document.createElement('div');
  bar.id = 'onlyRouterNotice';
  bar.className = 'only-router-notice';
  bar.textContent = T('session_routing_mode_maintenance_tasks_are_disab');
  const main = document.querySelector('.main');
  if (main) main.prepend(bar);
}
// fmtUpstream 请求日志 Upstream 列渲染：后端 "account #N"（英文源文，数字可变
// 无法整句词条）按前缀词条中文化；其余值（代理 URL、'-'）原样。
function fmtUpstream(u) {
  if (!u) return '';
  const m = /^account #(\d+)$/.exec(u);
  return m ? T('account_2') + m[1] : u;
}
// fmtSubUpdMsg 订阅更新结果渲染：固定消息走 T() 词条；"Proxy pool updated: N
// entries" 数字可变，按形状拆成 前缀词条 + 数字 + 后缀词条。
function fmtSubUpdMsg(msg) {
  const m = /^Proxy pool updated: (\d+) entries$/.exec(msg || '');
  if (m) return esc(T('proxy_pool_updated') + m[1] + T('entries'));
  return esc(msg ? T(msg) : T('update_done'));
}
function toggleLang() {
  localStorage.setItem('lang', LANG === 'zh' ? 'en' : 'zh');
  location.reload();
}
// 文本节点翻译：保留首尾空白（HTML 缩进），整段替换（按英文源文查，兜底过渡）
function i18nTextNode(n) {
  const raw = n.nodeValue;
  const s = raw.trim();
  if (!s) return;
  if (!I18N[s]) return;
  const t = lookup(s);
  if (!t) return;
  const lead = raw.slice(0, raw.length - raw.trimStart().length);
  const trail = raw.slice(raw.trimEnd().length);
  n.nodeValue = lead + t + trail;
}
function i18nAttrs(el) {
  if (!el.getAttribute) return;
  ['title', 'placeholder'].forEach(a => {
    const v = el.getAttribute(a);
    if (!v) return;
    // 标题与 tooltip 分离的表头：title 走 data-i18n-title / placeholder 走 data-i18n-placeholder 专属 key
    const keyAttr = a === 'title' ? 'data-i18n-title' : (a === 'placeholder' ? 'data-i18n-placeholder' : null);
    const titleKey = keyAttr ? el.getAttribute(keyAttr) : null;
    const t = titleKey ? (lookup(titleKey) !== titleKey ? lookup(titleKey) : (I18N[v.trim()] ? lookup(v.trim()) : null))
                  : (I18N[v.trim()] ? lookup(v.trim()) : null);
    if (t && t !== v) el.setAttribute(a, t);
  });
}
function i18nSubtree(root) {
  if (LANG !== 'zh') return;
  // data-i18n 显式标记元素：按属性键整段替换（不受 code/inline 子节点打断文本节点拆分影响）。
  // i18nTextNode 的 TreeWalker 对这类带 code 标签的段落会逐个子节点匹配而全失败，
  // 导致整段英文残留——显式标记走属性键是唯一可靠路径。
  if (root.querySelectorAll) {
    root.querySelectorAll('[data-i18n]').forEach(el => {
      const k = el.getAttribute('data-i18n');
      const t = k && lookup(k.trim());
      if (t && el.textContent.trim() !== t) el.textContent = t;
    });
  }
  const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  while (w.nextNode()) i18nTextNode(w.currentNode);
  if (root.querySelectorAll) {
    root.querySelectorAll('[title],[placeholder]').forEach(i18nAttrs);
  }
  if (root.nodeType === 1) i18nAttrs(root);
}
// 观察动态插入（表格行/toast/状态标签等）：纯英文文本节点即时翻译。
// 翻译写入自身触发的新 mutation 会查中文键必 miss，自动收敛不会死循环。
const i18nMO = new MutationObserver(muts => {
  if (LANG !== 'zh') return;
  for (const m of muts) {
    if (m.type === 'attributes') { i18nAttrs(m.target); continue; }
    for (const n of m.addedNodes) {
      if (n.nodeType === 3) i18nTextNode(n);
      else if (n.nodeType === 1) i18nSubtree(n);
    }
  }
});
i18nMO.observe(document.body, { childList: true, subtree: true, attributes: true, attributeFilter: ['title', 'placeholder'] });
i18nSubtree(document.body);
if (LANG === 'zh') document.documentElement.lang = 'zh-CN';
(function initLangBtn() {
  const b = _('langBtn');
  if (b) b.textContent = LANG === 'zh' ? 'EN' : '中';
})();

if (window.location.host) {
  _('footerApiAddr').textContent = 'http://' + window.location.host;
}

function toast(msg, t, duration) {
  const el = _('toast');
  el.textContent = msg;
  el.style.whiteSpace = 'pre-line';
  el.className = 'toast ' + (t || 'info') + ' show';
  clearTimeout(el._hideTimer);
  try {
    if (el.matches(':popover-open')) el.hidePopover();
    el.showPopover();
  } catch (e) { /* older browsers fall back to z-index stacking */ }
  clearTimeout(el._timer);
  el._timer = setTimeout(() => {
    el.classList.remove('show');
    el._hideTimer = setTimeout(() => {
      try { if (el.matches(':popover-open')) el.hidePopover(); } catch (e) { /* ignore */ }
    }, 260);
  }, duration || 3500);
}
function showWorkbuddyDialog(dialog) {
  if (dialog && !dialog.open) dialog.showModal();
  // 重新打开通知可把它重新推到 top layer 顶部，避免先弹通知、后开弹窗时被遮住。
  const el = _('toast');
  try {
    if (el && el.matches(':popover-open')) {
      el.hidePopover();
      el.showPopover();
    }
  } catch (e) { /* ignore */ }
}

// ========== Navigation ==========
function ensureWorkbuddyConsole() {
  loadWorkbuddyAccounts();
  loadWorkbuddyConfig();
}
document.querySelectorAll('.nav-item').forEach(el => {
  el.addEventListener('click', () => {
    if (el.classList.contains('active')) return;
    switchTab(el.dataset.tab);
  });
});
// restoreTab 刷新/重开后恢复上次浏览的页：switchTab 把当前页写进 location.hash，
// 这里只在 hash 命中真实存在的 tab 时才恢复（tab-* 元素存在性即白名单）。
// 注意只能声明不能立即调用：switchTab 会触达各平台的 const（如 WB_API_PREFIX），
// 在脚本中段执行会撞 TDZ（"Cannot access before initialization"），调用点在末尾 Init 区。
function restoreTab() {
  const h = (location.hash || '').replace(/^#/, '');
  if (h && _('tab-' + h)) switchTab(h);
}

function switchTab(name) {
  document.querySelectorAll('.nav-item').forEach(e => {
    e.classList.toggle('active', e.dataset.tab === name);
  });
  document.querySelectorAll('.tab-panel').forEach(e => e.style.display = 'none');
  _('tab-' + name).style.display = 'block';
  if (name === 'dashboard') { loadStats(); loadAccounts(); }
  if (name === 'accounts') { loadAccounts(); loadModels(); }
  if (name === 'traework' || name === 'xhxwork' || name === 'loomy') misakanoSwitchTab(name);
  if (name === 'settings') { loadKeys(); loadConfig(); loadPlatformBans(); loadAccountStrategy(); loadToolRename(); }
  if (name === 'logs') loadLogs();
  if (name === 'proxypool') loadProxyPool();
  if (name === 'opencode') { loadOcConfig(); loadOcModels(); loadModels(); }
  if (name === 'workbuddy') { ensureWorkbuddyConsole(); loadModels(); }
  if (name === 'other') loadOtherConfig();
  if (name === 'freepi') loadFreepiConfig();
  if (name === 'combos') { loadCombos(); fillComboModels(); }
  // 把当前页写进 hash：刷新/重开浏览器后 restoreTab 恢复到离开时的页
  try { history.replaceState(null, '', '#' + name); } catch (e) { /* ignore */ }
}

// ========== Integrated WorkBuddy console ==========
const WB_API_PREFIX = '/admin/workbuddy/api';
let wbAccounts = [];
let wbProxyCache = { bindings: {} };
let wbOAuthTimer = null;

async function wbCall(action, params, body) {
  const query = new URLSearchParams();
  Object.entries(params || {}).forEach(([k, v]) => {
    if (v !== undefined && v !== null && v !== '') query.set(k, String(v));
  });
  const init = { method: body ? 'POST' : 'GET', headers: { 'Accept': 'application/json' } };
  if (body) {
    init.headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(body);
  }
  const qs = query.toString();
  const encodedAction = action.split('/').map(encodeURIComponent).join('/');
  const res = await fetch(WB_API_PREFIX + '/' + encodedAction + (qs ? '?' + qs : ''), init);
  if (res.status === 401) {
    location.reload();
    throw new Error(T('admin_session_expired'));
  }
  let data = {};
  try { data = await res.json(); } catch (e) { /* preserve HTTP error below */ }
  if (!res.ok) throw new Error(data.error || data.message || ('HTTP ' + res.status));
  if (data.ok === false || data.success === false) throw new Error(data.error || data.message || ('HTTP ' + res.status));
  if (data.error && !data.config && !data.accounts) throw new Error(data.error);
  return data.data !== undefined ? data.data : data;
}

function wbDig(obj, path) {
  return String(path || '').split('.').reduce((v, k) => (v == null ? undefined : v[k]), obj);
}
function wbPut(obj, path, value) {
  const keys = String(path || '').split('.').filter(Boolean);
  if (!keys.length) return;
  let cur = obj;
  keys.slice(0, -1).forEach(k => {
    if (!cur[k] || typeof cur[k] !== 'object') cur[k] = {};
    cur = cur[k];
  });
  cur[keys[keys.length - 1]] = value;
}
function wbRowId(account) {
  const value = account && (account.uid ?? account.account_id ?? account.id);
  return value === undefined || value === null ? '' : String(value);
}
function wbStatusInfo(account) {
  const status = String(account.status || (account.disabled ? 'disabled' : (account.cooling ? 'cooling' : 'active'))).toLowerCase();
  if (status === 'ready' || status === 'authenticated' || status === 'active' || status === 'enabled') {
    return { cls: 'active', label: T(status === 'authenticated' ? 'authenticated' : (status === 'active' ? 'active_1' : 'ready')) };
  }
  if (status === 'cooling' || status === 'cooldown' || status === 'suspended') {
    return { cls: 'cooldown', label: T(status === 'suspended' ? 'suspended' : 'cooldown_1') };
  }
  if (status === 'disabled' || status === 'deleted' || status === 'error' || status === 'failed') {
    return { cls: 'expired', label: T(status === 'deleted' ? 'deleted_1' : (status === 'disabled' ? 'disabled_1' : 'error_1_1')) };
  }
  return { cls: 'expired', label: status === 'unknown' ? T('unknown') : status };
}
function wbFmtTokens(value) {
  const n = Number(value || 0);
  if (n >= 1000000) return (n / 1000000).toFixed(2).replace(/\.?0+$/, '') + 'M';
  if (n >= 1000) return (n / 1000).toFixed(1).replace(/\.0$/, '') + 'K';
  return String(n);
}
function wbBindingCell(account) {
  const id = wbRowId(account);
  const binding = (wbProxyCache.bindings || {})[id] || {};
  const main = String(binding.main ?? binding.main_proxy_id ?? '');
  const backup = String(binding.backup ?? binding.backup_proxy_id ?? '');
  const b = credBindCell('wb', id, main, backup,
    T('main_egress_requests_go_through_this_egress_when'),
    T('backup_egress_fallback_while_the_main_egress_is_'));
  // 快照记渲染后的生效值（备用槽锁定时 = 主槽），保存 diff 与之同口径。
  // 若拿原始绑定值对比，锁定显示本身就会被误判成用户修改——备用代理开关
  // 关闭时每行都中（保存提示 N 个账号全改过，实际只改了一项）。
  if (wbSnapshot[id]) { wbSnapshot[id].main = b.main; wbSnapshot[id].backup = b.backup; }
  return b.html;
}
function wbActionButton(action, id, label, extra) {
  return '<button type="button" class="btn btn-sm ' + (extra || '') + '" data-wb-action="' + esc(action) + '" data-wb-id="' + esc(id) + '" onclick="workbuddyActionFrom(this)">' + esc(label) + '</button>';
}
function renderWorkbuddyAccounts() {
  const tbody = _('wbAccountsBody');
  if (!tbody) return;
  wbSnapshot = {};
  const columns = [
    { cell: (account, i) => '<td class="mono" style="font-size:11px;color:var(--text3)">#' + (i + 1) + '</td>' },
    { cell: account => {
        const id = wbRowId(account);
        const realm = String(account.realm || 'cn');
        const shortId = id.length > 10 ? id.slice(0, 10) + '…' : id;
        const wbNick = account.nickname || '';
        const wbDisplayName = account.name || account.email || wbNick || ('Account ' + id);
        return '<td><div class="wb-account"><div class="wb-account-main">' +
          '<div class="nick-wrap">' +
            '<span class="wb-account-name nick-name" title="' + esc(wbDisplayName) + '">' + esc(wbDisplayName) + '</span>' +
            nickPen(id, wbDisplayName, T('edit_nickname')) +
          '</div>' +
          '<div class="wb-account-id" title="' + esc(realm + ' · ' + id) + '">' + esc(realm) + ' · ' + esc(shortId) + '</div>' +
        '</div></div></td>';
      } },
    { cell: account => {
        const status = wbStatusInfo(account);
        const realm = String(account.realm || 'cn');
        const reason = account.disabled_reason || account.reason || '';
        const statusHtml = '<span class="status ' + status.cls + '"' + (reason ? ' title="' + esc(status.label + ' · ' + reason) + '"' : '') + '><span class="status-dot ' + status.cls + '"></span>' + esc(status.label) + '</span>' +
          (status.cls === 'cooldown' && account.until && !String(account.until).startsWith('0001-')
            ? '<div style="font-size:10px;color:var(--text3);margin-top:2px;white-space:nowrap" title="' + esc(fmtWhen(account.until)) + '">' + T('recovers') + esc(fmtShort(account.until)) + '</div>'
            : '');
        const wbToday = new Date().toLocaleDateString('sv');
        const wbAttemptDay = account.last_checkin_attempt_day || '';
        const wbCheckinOk = account.checkin_done === true;
        let checkinV = '';
        if (realm !== 'global' && (wbCheckinOk || wbAttemptDay === wbToday)) {
          const ok = wbCheckinOk;
          const txt = ok ? T('checked_in') : T('check_in_failed');
          const cls = ok ? 'status active' : 'status cooldown';
          checkinV = '<div class="' + cls + '" style="writing-mode:vertical-rl;text-orientation:upright;letter-spacing:2px;font-size:10px;padding:5px 2px;border-radius:8px;align-self:stretch;display:flex;align-items:center;justify-content:center" title="' + esc(account.last_checkin_error || txt) + '">' + esc(txt) + '</div>';
        }
        return '<td><div style="display:flex;gap:6px;align-items:center;justify-content:center">' +
          '<div style="display:flex;flex-direction:column;gap:2px;min-width:0;align-items:center">' + statusHtml + '</div>' + checkinV +
        '</div></td>';
      } },
    { cell: account => {
        const credits = account.credits ?? account.remaining_credits ?? '—';
        const creditsTotal = account.credits_total ?? account.total_credits;
        return '<td>' + esc(credits) + (creditsTotal ? '<span style="color:var(--text3)"> / ' + esc(creditsTotal) + '</span>' : '') + '</td>';
      } },
    { cell: account => '<td style="text-align:center">' + wbShareCell(wbSharePct(account)) + '</td>' },
    { cell: account => {
        const usage = account.token_usage || {};
        const tokensToday = usage.today_tokens ?? 0;
        const tokensTotal = usage.total_tokens ?? 0;
        return '<td title="' + T('today') + ' ' + fmtNum(tokensToday) + ' / ' + T('total_1_1') + ' ' + fmtNum(tokensTotal) + ' ' + T('tokens_exact_when_upstream_returns_usage_otherwi') + '">' + fmtTokens(tokensToday) + ' / ' + fmtTokens(tokensTotal) + '</td>';
      } },
    { cell: account => {
        const usage = account.token_usage || {};
        const lastUsed = usage.last_used_at || account.last_success;
        return '<td class="mono" style="font-size:11px">' + (lastUsed ? esc(fmtLastUsed(lastUsed)) : '-') + '</td>';
      } },
    { cell: (account, i, c) => c.bind },
    { cell: account => {
        const id = wbRowId(account);
        return '<td style="white-space:nowrap;text-align:center"><div class="wb-action-group">' +
          wbActionButton('test', id, T('test')) +
          wbActionButton('details', id, T('points')) +
          wbActionButton('delete', id, T('delete'), 'btn-danger') +
        '</div></td>';
      } },
    { cell: (account, i, c) => '<td style="text-align:center"><input type="checkbox" data-wb-pool="' + esc(c.id) + '"' +
        (c.accEnabled && c.poolOn ? ' checked' : '') + (!c.accEnabled ? ' disabled' : '') +
        ' title="' + esc(T('gateway_switch_line')) + '" aria-label="' + esc(T('gateway_switch')) + '"></td>' },
    { cell: (account, i, c) => '<td style="text-align:center"><input type="checkbox" data-wb-account="' + esc(c.id) + '"' +
        (c.accEnabled ? ' checked' : '') + ' title="' + esc(T('account_master_switch_wb')) + '" aria-label="' + esc(T('account_switch')) + '"></td>' },
  ];
  renderAccountTable(tbody, columns, wbAccounts, {
    empty: 'No accounts yet',
    heads: [
      '<th style="width:44px">#</th>',
      '<th data-i18n="Account">' + T('Account') + '</th>',
      '<th data-i18n="Status">' + T('Status') + '</th>',
      '<th data-i18n="Credits">' + T('Credits') + '</th>',
      '<th style="text-align:center" title="Current share of account traffic from pool.account_share, normalized within the share table (written by Weight optimize; \'-\' = not in the table, falls back to weighted random)" data-i18n="weight_col">' + T('weight_col') + '</th>',
      '<th title="' + esc(T('Counted locally by this proxy — not the official free quota')) + '" data-i18n="Today/Total tokens">' + T('Today/Total tokens') + '</th>',
      '<th data-i18n="Last used">' + T('Last used') + '</th>',
      '<th title="' + esc(T('Main exit first, backup as fallback; both down = row skipped (isolation).')) + '" data-i18n="Proxy binding">' + T('Proxy binding') + '</th>',
      '<th style="text-align:center" data-i18n="Actions">' + T('Actions') + '</th>',
      '<th style="text-align:center" data-i18n="gateway_switch" title="' + esc(T('gateway_switch_line')) + '">' + T('gateway_switch') + '</th>',
      '<th style="text-align:center" data-i18n="account_switch" title="' + esc(T('account_master_switch_wb')) + '">' + T('account_switch') + '</th>',
    ],
    rowAttrs: account => {
      const id = wbRowId(account);
      const realm = String(account.realm || 'cn');
      return 'draggable="true" data-wb-id="' + esc(id) + '" data-drag-id="' + esc(id) + '" data-realm="' + esc(declaredRowRealm('wb', realm)) + '"';
    },
    ctx: account => {
      const id = wbRowId(account);
      const accEnabled = account.account_enabled !== false;
      const poolOn = account.pool_enabled !== false;
      wbSnapshot[id] = { account: accEnabled, enabled: poolOn };
      return { id: id, accEnabled: accEnabled, poolOn: poolOn, bind: wbBindingCell(account) };
    },
  });
  tbody.onchange = e => {
    // 账号开关切换：联动反代开关的可用态——关闭账号时反代勾选框禁用并显示
    // 未勾选；重新开启时恢复其持久化值（存储未动，重开即恢复路由意愿）。
    const acc = e.target.closest('input[data-wb-account]');
    if (acc) {
      const row = acc.closest('tr');
      const poolCb = row.querySelector('input[data-wb-pool]');
      if (poolCb) {
        poolCb.disabled = !acc.checked;
        if (!acc.checked) poolCb.checked = false;
        else {
          const snap = wbSnapshot[poolCb.dataset.wbPool];
          poolCb.checked = snap ? snap.enabled !== false : true;
        }
      }
      markRowDirty(row, 'wb');
      return;
    }
    const c = e.target.closest('input[data-wb-pool]');
    if (c) markRowDirty(c.closest('tr'), 'wb');
  };
  // 账号列铅笔改名：手改后加本地锁（上游同步跳过，不被手动全量刷新覆盖）；
  // 清空 = 解锁并从上游拉当前昵称恢复，所以 allowEmpty。
  tbody.onclick = e => {
    const pen = e.target.closest('.nick-pen');
    if (pen) startNickEdit(pen, { save: saveWbNickname, reload: loadWorkbuddyAccounts, allowEmpty: true });
  };
}
async function loadWorkbuddyProxyState() {
  try {
    const state = await workbuddyProxyAdminCall('GET', 'proxy');
    wbProxyCache = { bindings: state.bindings || {} };
  } catch (e) { /* account list still renders without the optional proxy list */ }
  return wbProxyCache;
}
function updateWorkbuddySummary() {
  const summary = _('wbSummary');
  if (!summary) return;
  const active = wbAccounts.filter(a => wbStatusInfo(a).cls === 'active').length;
  const cooling = wbAccounts.filter(a => wbStatusInfo(a).cls === 'cooldown').length;
  summary.textContent = wbAccounts.length + ' ' + T('accounts') + ' · ' + active + ' ' + T('active_1_1') + ' · ' + cooling + ' ' + T('cooling_2');
}
async function loadWorkbuddyAccounts() {
  const tbody = _('wbAccountsBody');
  if (tbody) tbody.innerHTML = '<tr><td colspan="11" class="empty">Loading...</td></tr>';
  try {
    await loadProxyListCache();
    const [overview] = await Promise.all([wbCall('overview'), loadWorkbuddyProxyState()]);
    wbAccounts = overview.accounts || [];
    renderWorkbuddyAccounts();
    updateWorkbuddySummary();
  } catch (e) {
    // WorkBuddy 子系统启动失败被禁用时 overview 路由不存在（404）：
    // 与"暂无账号"同态展示，不把装配失败透传成硬错误。
    if (String(e && e.message || '').indexOf('404') >= 0) {
      wbAccounts = [];
      renderWorkbuddyAccounts();
    } else if (tbody) {
      tbody.innerHTML = '<tr><td colspan="11" class="empty">' + esc(T('failed_to_load_workbuddy_accounts') + e.message) + '</td></tr>';
    }
    updateWorkbuddySummary();
  }
}
function workbuddyBindingId(value) {
  return String(value ?? '').trim();
}
async function workbuddyProxyAdminCall(method, path, body) {
  const response = await api(method, '/workbuddy/' + path, body);
  return response.data !== undefined ? response.data : response;
}
// wbSnapshot 记录各账号渲染时的生效状态（启用 + 代理绑定显示值，绑定原始
// 数据在 wbProxyCache 里），"保存"按钮据此 diff 出真正需要提交的账号。
let wbSnapshot = {};
async function saveWorkbuddyEdits() {
  const rows = [...document.querySelectorAll('#wbAccountsBody tr')].filter(r => r.querySelector('.eg-input'));
  let changed = 0, failed = 0;
  for (const row of rows) {
    const mainInput = row.querySelector('.eg-input[data-eg="wb"][data-slot="main"]');
    if (!mainInput) continue;
    const uid = mainInput.dataset.egid;
    const main = mainInput.dataset.value || '';
    const cb = row.querySelector('input[data-wb-pool]');
    const accCb = row.querySelector('input[data-wb-account]');
    // 快照在渲染时记录（wbBindingCell 写入 main/backup 生效值），diff 与显示同口径。
    const snap = wbSnapshot[uid] || {};
    const snapMain = String(snap.main ?? '');
    const snapBackup = String(snap.backup ?? '');
    // 备下拉未渲染（备用代理开关关闭）时沿用快照值：不产生假 diff，提交的
    // 备值也会被后端 resolveBackupSlot 的保留语义兜住。
    const backup = row.querySelector('.eg-input[data-eg="wb"][data-slot="backup"]')?.dataset.value ?? snapBackup;
    const snapAccount = snap.account !== undefined ? snap.account : true;
    const snapEnabled = snap.enabled !== undefined ? snap.enabled : true;
    // 目标态：账号开关以勾选框为准；反代开关只在账号开关最终开启时才可能变化
    //（账号关闭时勾选框禁用，持久值保持原样不提交——重开账号自动恢复）。
    const nextAccount = accCb ? accCb.checked : true;
    const nextPool = (nextAccount && cb) ? cb.checked : snapEnabled;
    try {
      if (main !== snapMain || backup !== snapBackup) {
        await workbuddyProxyAdminCall('POST', 'proxy/set', { uid: uid, main: main, backup: backup });
      }
      if (nextAccount !== snapAccount) {
        await api('POST', '/workbuddy/account-enabled', { uid: uid, enabled: nextAccount });
      }
      if (nextPool !== snapEnabled) {
        await api('POST', '/workbuddy/enabled', { uid: uid, enabled: nextPool });
      }
      if (main !== snapMain || backup !== snapBackup || nextAccount !== snapAccount || nextPool !== snapEnabled) changed++;
      row.classList.remove('tr-dirty');
    } catch (e) { failed++; }
  }
  clearDirtyMarks('wbAccountsBody', 'wbSaveBtn');
  if (failed) toast(T('failed_to_save') + failed + T('account_s'), 'error');
  else if (!changed) toast(T('no_changes_to_save'), 'info');
  else toast(T('saved'), 'success');
  await loadWorkbuddyAccounts();
}
// stageAllDualSwitches 双开关批量暂存（WorkBuddy 与三平台共用一套语义，
// 2026-12-02 用户定，杜绝各页单独实现导致的行为漂移）：
//   停用 = 只关反代开关；账号开关原样（原本关闭的行跳过，绝不反勾）。
//   启用 = 账号开关全部打开；反代恢复各自保存值（原开启的保持开启）。
// cfg = { rows(), account(row), gateway(row), idOf(row,acc,gw), snap(id), mark(row) }，
// snap(id) 统一返回 { account, gateway }。
function stageAllDualSwitches(cfg, enabled) {
  let staged = 0, same = 0, locked = 0, opened = 0;
  for (const row of cfg.rows()) {
    const acc = cfg.account(row);
    const gw = cfg.gateway(row);
    if (!acc || !gw) continue;
    const snap = cfg.snap(cfg.idOf(row, acc, gw)) || {};
    if (!enabled) {
      // 账号已关闭 = 行本来就是停用态：跳过，绝不改账号开关（修复「停用反而勾上」）
      if (!acc.checked) { locked++; continue; }
      if (!gw.checked) { same++; continue; }
      gw.checked = false;
      cfg.mark(row); staged++;
      continue;
    }
    // 启用：账号开关先打开（解除互锁），反代恢复保存值；原本开启的直接开反代
    let changed = false;
    if (!acc.checked) {
      acc.checked = true;
      gw.disabled = false;
      gw.checked = snap.gateway !== false;
      opened++; changed = true;
    } else if (!gw.checked) {
      gw.checked = true; changed = true;
    }
    if (changed) { cfg.mark(row); staged++; } else same++;
  }
  if (enabled && opened) {
    // 顺带开的账号开关也算暂存改动，提示里说明清楚，避免用户以为只动了反代
    toast(T('account_switch_staged_on_for') + opened + T('row_s_so_the_gateway_switch_can_apply_click_save'), 'success');
  }
  stageBatchResult(staged, same, locked);
}
function stageAllWbPool(enabled) {
  stageAllDualSwitches({
    rows: () => [...document.querySelectorAll('#wbAccountsBody tr')].filter(r => r.querySelector('input[data-wb-pool]')),
    account: r => r.querySelector('input[data-wb-account]'),
    gateway: r => r.querySelector('input[data-wb-pool]'),
    idOf: (r, a, g) => g.dataset.wbPool,
    snap: id => { const s = wbSnapshot[id] || {}; return { account: s.account, gateway: s.enabled }; },
    mark: r => markRowDirty(r, 'wb'),
  }, enabled);
}
function stageClearWorkbuddyProxyBindings() {
  if (!confirm(T('clear_proxy_bindings_on_all_accounts_and_disable'))) return;
  document.querySelectorAll('#wbAccountsBody tr').forEach(row => {
    const main = row.querySelector('.eg-input[data-eg="wb"][data-slot="main"]');
    if (!main) return;
    let dirty = stageRowBindingClear(row, 'wb');
    const cb = row.querySelector('input[data-wb-pool]');
    if (cb && cb.checked) { cb.checked = false; dirty = true; }
    if (dirty) markRowDirty(row, 'wb');
  });
}
// 复位：丢弃账号表的全部暂存修改，按上次保存的状态重绘
function resetWorkbuddyEdits() {
  clearDirtyMarks('wbAccountsBody', 'wbSaveBtn');
  loadWorkbuddyAccounts();
}
// WB 批量动作的展示名（zh 下走 T() 翻译，键复用按钮文案词条）
const WB_BATCH_LABEL = { checkin_all: 'Check in all', travel_all: 'Pet patrol', activity_all: 'Activity all', keepalive_all: 'Refresh login', balance_all: 'Refresh balances' };
async function runWorkbuddyBatch(action) {
  const bodies = {
    checkin_all: {},
    travel_all: { accept_and_complete: true, force_complete: true, chain_cycles: 1 },
    activity_all: {},
    keepalive_all: {},
    balance_all: {}
  };
  const label = T(WB_BATCH_LABEL[action] || action);
  try {
    const result = await wbCall(action, {}, bodies[action] || {});
    toast(result.message || (label + T('started')), 'success');
    await loadWorkbuddyAccounts();
  } catch (e) { toast(label + T('failed_1') + e.message, 'error'); }
}
async function workbuddyActionFrom(button) {
  const action = button.dataset.wbAction;
  const id = workbuddyBindingId(button.dataset.wbId);
  if (action === 'details') { openWorkbuddyDetails(id, button.dataset.wbId); return; }
  if (action === 'delete' && !confirm(T('delete_this_workbuddy_account_and_its_credential'))) return;
  const accountPath = 'accounts/' + encodeURIComponent(id);
  const actions = {
    delete: accountPath + '/remove'
  };
  if (action === 'test') { await workbuddyTestAccount(button, id); return; }
  if (!actions[action]) return;
  button.disabled = true;
  try {
    const result = await wbCall(actions[action], {}, {});
    toast(result.message || (T(action) + T('completed')), 'success');
    await Promise.all([loadWorkbuddyAccounts(), loadWorkbuddyConfig()]);
  } catch (e) { toast(T(action) + T('failed_1') + e.message, 'error'); }
  finally { button.disabled = false; }
}
/* ---- WB 单号可用性探测（与 key 平台 Test 同构：spinner + 结果 toast） ---- */
// wbBatchTestIds 供批量测试与单账号测试共用：逐个账号真实探测，汇总 toast。
async function batchTestWorkbuddyAccounts() {
  const btn = _('wbTestAllBtn');
  // 网关设置里封禁的平台不对外提供服务——批量测试跑在最外层，只测
  // 当前网关对外提供的服务（2026-11-02 用户定）：封禁平台整平台跳过。
  await fetchPlatformBans();
  if (platformBans.has('workbuddy')) {
    toast(T('platform_is_banned_in_gateway_settings_test_skip'), 'info');
    return { tested: 0, skipped: 0, banned: true };
  }
  // 2026-11-02 用户定：只测能路由的凭据。WorkBuddy 是账号总闸 + 反代开关
  // 双开关，**只看反代开关**（enabled/poolOn）——反代关 = 请求到不了该凭据 =
  // 跳过；账号总闸只管签到等维护任务，不参与测试判定。
  const all = wbAccounts.map(wbRowId).filter(Boolean);
  const ids = all.filter(id => wbSnapshot[id] && wbSnapshot[id].enabled !== false);
  const skipped = all.length - ids.length;
  if (!ids.length) {
    if (all.length) toast(T('no_routable_credentials'), 'info');
    else toast(T('no_accounts_to_test'), 'info');
    return { tested: 0, skipped };
  }
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  let ok = 0, cool = 0, err = 0;
  try {
    for (let i = 0; i < ids.length; i++) {
      if (btn) btn.innerHTML = '<span class="loading"></span>' + (i + 1) + '/' + ids.length;
      try {
        const d = await wbCall('accounts/' + encodeURIComponent(ids[i]) + '/test', {}, {});
        if (d.status === 'active') ok++;
        else if (d.status === 'cooldown') cool++;
        else err++;
      } catch (e) { err++; }
    }
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
  toast(T('batch_test_done') + ids.length + T('tested') + ok + T('ok') +
    (cool ? T(', ') + cool + T('cooling_1') : '') + (err ? T(', ') + err + T('error_1') : '') +
    (skipped ? T(', ') + skipped + T('skipped_unroutable') : ''),
    err ? 'warning' : 'success', 6000);
  loadWorkbuddyAccounts();
  return { tested: ids.length, skipped };
}

async function workbuddyTestAccount(button, id) { const original = button ? button.innerHTML : '';
  if (button) { button.disabled = true; button.innerHTML = '<span class="loading"></span>' + T('testing'); }
  try {
    const d = await wbCall('accounts/' + encodeURIComponent(id) + '/test', {}, {});
    const ok = d.status === 'active';
    let msg = ok ? T('test_passed') : T('test_failed') + (d.error || d.status || '');
    if (d.latencyMs != null) msg += ' (' + d.latencyMs + 'ms)';
    if (ok && d.cooldownCleared) msg += T('cooldown_cleared');
    else if (d.status === 'cooldown') msg += T('cooling_1_1');
    toast(msg, ok ? 'success' : 'error', 6000);
  } catch (e) {
    toast(T('test_failed') + e.message, 'error');
  } finally {
    if (button) { button.disabled = false; button.innerHTML = original; }
    loadWorkbuddyAccounts();
  }
}
async function refreshWorkbuddyAccounts() {
  try {
    const result = await wbCall('balance_all', {}, {});
    toast(result.message || T('balances_refreshed'), 'success');
    await loadWorkbuddyAccounts();
  } catch (e) { toast(T('refresh_failed') + e.message, 'error'); }
}

const WB_PK_COLORS = ['#4f8cff', '#25b08b', '#e8a33d', '#c96bd6', '#e2607a',
                      '#5aa9e6', '#8fbf3f', '#b58b5a', '#7d8fa8', '#d4785c'];
function wbPackageSources(packs) {
  const out = new Map();
  (packs || []).forEach(p => {
    const key = String(p.package_code || '') + '|' + String(p.name || T('unnamed'));
    const item = out.get(key) || {
      key: key, name: p.name || T('unnamed'), count: 0, remain: 0, size: 0, used: 0,
      minCreated: '', minEnd: ''
    };
    item.count += 1;
    item.remain += Number(p.remain || 0);
    item.size += Number(p.size || 0);
    item.used += Number(p.used || 0);
    const created = String(p.created_at || '').slice(0, 10);
    if (created && (!item.minCreated || created < item.minCreated)) item.minCreated = created;
    const end = String(p.end_time || '').slice(0, 10);
    if (end && (!item.minEnd || end < item.minEnd)) item.minEnd = end;
    out.set(key, item);
  });
  return Array.from(out.values()).sort((a, b) => b.size - a.size);
}
function wbPackageLabel(name) {
  return String(name || '').replace(/^CodeBuddy/, '');
}
let wbDetailsAccountId = null;
function openWorkbuddyDetails(id, label) {
  wbDetailsAccountId = workbuddyBindingId(id);
  _('wbDetailsWho').textContent = label || id;
  _('wbDetailsStatus').textContent = T('querying_points_breakdown_from_upstream');
  _('wbDetailsBody').innerHTML = '';
  showWorkbuddyDialog(_('wbDetailsDialog'));
  loadWorkbuddyDetails();
}
function closeWorkbuddyDetails() {
  wbDetailsAccountId = null;
  const dialog = _('wbDetailsDialog');
  if (dialog && dialog.open) dialog.close();
}
async function loadWorkbuddyDetails() {
  if (wbDetailsAccountId == null) return;
  try {
    const data = await wbCall('packages');
    const account = (data.accounts || []).find(a => String(a.uid) === String(wbDetailsAccountId));
    if (!account) throw new Error(T('no_points_data_found_for_this_account'));
    renderWorkbuddyDetails(account);
    _('wbDetailsStatus').textContent = T('live_from_upstream') + (account.packages || []).length + T('points_packages');
  } catch (e) {
    _('wbDetailsStatus').textContent = T('failed_to_read') + e.message;
    _('wbDetailsBody').innerHTML = '';
  }
}
function renderWorkbuddyDetails(a) {
  const body = _('wbDetailsBody');
  if (a.error) {
    body.innerHTML = '<div class="empty">' + T('query_failed') + esc(a.error) + '</div>';
    return;
  }
  const packs = a.packages || [];
  const sources = wbPackageSources(packs);
  const total = Math.max(1, Number(a.size || 0));
  const colorOf = key => WB_PK_COLORS[Math.max(0, sources.findIndex(s => s.key === key)) % WB_PK_COLORS.length];
  const mix = sources.map(s =>
    '<i style="width:' + (s.size / total * 100).toFixed(2) + '%;background:' + colorOf(s.key) + '" title="' +
    esc(wbPackageLabel(s.name)) + ' ' + esc(wbFmtTokens(s.size)) + '"></i>').join('');
  const legend = sources.map(s =>
    '<span><i style="background:' + colorOf(s.key) + '"></i>' + esc(wbPackageLabel(s.name)) +
    ' x' + s.count + ' · ' + esc(wbFmtTokens(s.size)) +
    (s.minCreated ? ' · ' + T('first_issued') + esc(s.minCreated.slice(5)) : '') + '</span>').join('');
  const rows = packs.map(p => {
    const key = String(p.package_code || '') + '|' + String(p.name || T('unnamed'));
    const sub = String(p.sub_product_code || '').replace(/^sp_tcaca_codebuddyide_?/, '') ||
      String(p.package_code || '').replace(/^TCACA_/, '');
    return '<tr><td><span style="display:inline-block;width:8px;height:8px;border-radius:2px;background:' +
      colorOf(key) + '"></span></td>' +
      '<td>' + esc(p.name || T('unnamed')) + (sub ? '<div class="hint" style="font-size:11px">' + esc(sub) + '</div>' : '') + '</td>' +
      '<td class="text-right">' + esc(wbFmtTokens(p.size)) + '</td>' +
      '<td class="text-right">' + esc(wbFmtTokens(p.remain)) + '</td>' +
      '<td class="text-right">' + esc(wbFmtTokens(p.used)) + '</td>' +
      '<td class="text-right">' + esc(String(p.created_at || '').slice(0, 16).replace('T', ' ') || '—') + '</td>' +
      '<td class="text-right">' + esc(String(p.end_time || '').slice(0, 10) || '—') + '</td></tr>';
  }).join('');
  body.innerHTML =
    '<div class="wb-pk-card"><div class="wb-pk-head"><div><div class="wb-pk-name">' +
      esc(a.nickname || a.uid) + '</div><div class="wb-pk-sub">' + esc(a.realm || '') + ' · ' + esc(a.uid) + '</div></div>' +
      '<div class="wb-pk-sub">' + T('total_1') + esc(wbFmtTokens(a.size)) + ' · ' + packs.length + T('package_s') + '</div></div>' +
      '<div class="wb-pk-big">' + esc(wbFmtTokens(a.remain)) + '</div>' +
      '<div class="wb-pk-sub">' + T('remaining_points_used') + esc(wbFmtTokens(Math.max(0, Number(a.size || 0) - Number(a.remain || 0)))) + '</div>' +
      '<div class="wb-pk-mix">' + mix + '</div><div class="wb-pk-legend">' + legend + '</div></div>' +
    '<div class="table-wrap"><table><thead><tr><th></th><th>' + T('package_source') + '</th><th class="text-right">' + T('face_value') + '</th>' +
      '<th class="text-right">' + T('remaining_1') + '</th><th class="text-right">' + T('used') + '</th><th class="text-right">' + T('granted') + '</th>' +
      '<th class="text-right">' + T('expires') + '</th></tr></thead><tbody>' +
      (rows || '<tr><td colspan="7" class="empty">' + T('no_points_packages') + '</td></tr>') + '</tbody></table></div>';
}

let wbTodoTimer = null;
let wbTodoSeq = 0;
function wbTodoConcurrency() {
  const value = Number(_('wbTodoConcurrency') && _('wbTodoConcurrency').value);
  return Math.min(3, Math.max(1, Number.isFinite(value) ? value : 1));
}
function openWorkbuddyTodoScan() {
  wbTodoSeq = 0;
  _('wbTodoStatus').textContent = T('pick_a_concurrency_then_click_scan_tasks');
  _('wbTodoBody').innerHTML = '';
  showWorkbuddyDialog(_('wbTodoDialog'));
}
function closeWorkbuddyTodoScan() {
  if (wbTodoTimer) { clearTimeout(wbTodoTimer); wbTodoTimer = null; }
  wbTodoSeq = 0;
  const dialog = _('wbTodoDialog');
  if (dialog && dialog.open) dialog.close();
}
function renderWorkbuddyTodoAccounts(data) {
  const accounts = data.accounts || [];
  const groups = accounts.filter(a => (a.growth || []).length || a.growth_error);
  if (!groups.length) {
    _('wbTodoBody').innerHTML = '<div class="empty">' + T('no_pending_tasks_for_all_accounts') + '</div>';
    return;
  }
  _('wbTodoBody').innerHTML = groups.map(a => {
    const rows = (a.growth || []).map(t => {
      const progress = t.target ? (t.current || 0) + ' / ' + t.target : '—';
      const title = t.title || t.task_code || '';
      const desc = [t.task_desc, t.description].filter(Boolean).join('\n');
      const reward = [
        Number(t.credit || 0) > 0 ? T('points') + ' ' + t.credit : '',
        Number(t.energy || 0) > 0 ? T('energy') + ' ' + t.energy : ''
      ].filter(Boolean).join(' · ');
      const tip = [
        T('task') + title,
        T('description') + (desc || '—'),
        T('progress') + progress,
        T('reward') + (reward || '—')
      ].join('\n');
      return '<div class="wb-todo-row" title="' + esc(tip) + '"><div class="nm"><div>' + esc(title) +
        '</div><div class="id">' + esc(t.task_code || '') + '</div></div><span class="model-tag">' + T('pending') + '</span>' +
        '<span class="wb-usage">' + esc(progress) + '</span></div>';
    }).join('');
    const err = a.growth_error ? '<div class="hint" style="color:var(--danger)">' + T('scan_failed') + '' + esc(a.growth_error) + '</div>' : '';
    return '<details class="wb-todo-group"><summary class="wb-todo-title">' + esc(a.nickname || a.uid) +
      ' <span class="auto-pill">' + esc(a.uid || '') + ' · ' + T('item_s') + '</span></summary>' + rows + err + '</details>';
  }).join('');
}
async function scanWorkbuddyTodos() {
  const concurrency = wbTodoConcurrency();
  const button = _('wbTodoRunAll');
  const scanButton = _('wbTodoScan');
  if (button) button.disabled = true;
  if (scanButton) scanButton.disabled = true;
  _('wbTodoStatus').textContent = T('scanning_with_concurrency') + concurrency + T('scanning_tasks');
  _('wbTodoBody').innerHTML = '<div class="empty">' + T('scanning') + '</div>';
  try {
    const data = await wbCall('tasks/scan_all', {}, { concurrency: concurrency });
    renderWorkbuddyTodoAccounts(data);
    _('wbTodoStatus').textContent = T('scan_complete') + (data.pending_count || 0) + T('pending_item_s');
  } catch (e) {
    _('wbTodoStatus').textContent = T('scan_failed') + e.message;
    _('wbTodoBody').innerHTML = '';
  } finally {
    if (button) button.disabled = false;
    if (scanButton) scanButton.disabled = false;
  }
}
function renderWorkbuddyQueue(data) {
  const items = data.items || [];
  if (!items.length) return;
  const groups = new Map();
  items.forEach(it => {
    const key = String(it.uid || '');
    if (!groups.has(key)) groups.set(key, { uid: key, nickname: it.nickname || key, items: [] });
    groups.get(key).items.push(it);
  });
  const labels = { pending: T('claimed'), running: T('in_progress'), done: T('done'), skipped: T('skipped'), error: T('failed_3') };
  _('wbTodoBody').innerHTML = Array.from(groups.values()).map(g =>
    '<details class="wb-todo-group"><summary class="wb-todo-title">' + esc(g.nickname) +
      ' <span class="auto-pill">' + esc(g.uid) + ' · ' + T('item_s') + '</span></summary>' +
      g.items.map(it => {
        const title = it.title || it.code || '';
        const tip = [
          T('task') + title,
          T('description') + (it.desc || '—'),
          it.progress ? T('progress') + it.progress : '',
          it.message ? T('result') + it.message : ''
        ].filter(Boolean).join('\n');
        const sub = [it.code, it.progress, it.message].filter(Boolean).join(' · ');
        return '<div class="wb-todo-row" title="' + esc(tip) + '"><div class="nm"><div>' + esc(title) +
          '</div><div class="id">' + esc(sub) + '</div></div><span class="model-tag">' +
          esc(labels[it.status] || it.status || '') + '</span></div>';
      }).join('') + '</details>').join('');
}
async function pollWorkbuddyQueue() {
  const seq = wbTodoSeq;
  if (!seq) return;
  try {
    const data = await wbCall('tasks/queue');
    if (seq !== wbTodoSeq) return;
    renderWorkbuddyQueue(data);
    const done = (data.items || []).filter(it => ['done', 'skipped', 'error'].includes(it.status)).length;
    _('wbTodoStatus').textContent = (data.running ? T('running') : T('finished')) + T('sep.colon') + done + ' / ' + (data.total || 0);
    if (data.running) {
      wbTodoTimer = setTimeout(pollWorkbuddyQueue, 1500);
    } else {
      wbTodoTimer = null;
      await loadWorkbuddyAccounts();
    }
  } catch (e) {
    _('wbTodoStatus').textContent = T('failed_to_read_queue') + e.message;
  }
}
async function runWorkbuddyAllTodos() {
  const concurrency = wbTodoConcurrency();
  if (!confirm(T('run_all_listed_tasks_with_concurrency') + concurrency + T('tasks_run_serially_within_each_account_auto_clai'))) return;
  const button = _('wbTodoRunAll');
  const scanButton = _('wbTodoScan');
  if (button) button.disabled = true;
  if (scanButton) scanButton.disabled = true;
  try {
    const result = await wbCall('tasks/run_queue', {}, { concurrency: concurrency, growth: true });
    if (!result.started) {
      toast(result.message || T('no_pending_tasks'), 'info');
      return;
    }
    wbTodoSeq = result.seq || 0;
    toast(T('queue_started') + result.total + T('item_s_concurrency') + concurrency + T('sep.rparen'), 'success');
    _('wbTodoStatus').textContent = T('queue_started_running');
    wbTodoTimer = setTimeout(pollWorkbuddyQueue, 800);
  } catch (e) {
    toast(T('failed_to_run') + e.message, 'error');
  } finally {
    if (button) button.disabled = false;
    if (scanButton) scanButton.disabled = false;
  }
}

function openWorkbuddyAdd() {
  const dialog = _('wbAddDialog');
  showWorkbuddyDialog(dialog);
  _('wbAddStatus').textContent = 'Choose a realm and request an authorization link.';
  _('wbOAuthUrl').value = '';
  _('wbStartLogin').disabled = false;
}
function closeWorkbuddyAdd() {
  if (wbOAuthTimer) { clearTimeout(wbOAuthTimer); wbOAuthTimer = null; }
  const dialog = _('wbAddDialog');
  if (dialog && dialog.open) dialog.close();
}
async function startWorkbuddyOAuth() {
  const button = _('wbStartLogin');
  button.disabled = true;
  button.textContent = T('requesting');
  _('wbAddStatus').textContent = 'Requesting authorization link...';
  try {
    const payload = await wbCall('login/start', {}, { site: _('wbRealm').value });
    const url = payload.url || '';
    _('wbOAuthUrl').value = url;
    _('wbAddStatus').textContent = url ? 'Open the link and complete the browser login.' : 'Authorization session created.';
    if (url) wbOAuthTimer = setTimeout(() => pollWorkbuddyOAuth(payload.state), 1200);
  } catch (e) {
    _('wbAddStatus').textContent = T('oauth_failed') + e.message;
  } finally {
    button.disabled = false;
    button.textContent = 'Get authorization link';
  }
}
async function pollWorkbuddyOAuth(oauthId) {
  if (!oauthId) return;
  try {
    const payload = await wbCall('login/poll', { state: oauthId });
    if (payload.done) {
      _('wbAddStatus').textContent = T('account_added') + (payload.nickname || payload.uid || '');
      toast('WorkBuddy account added', 'success');
      await loadWorkbuddyAccounts();
      return;
    }
    if (payload.status === 'failed' || payload.error) throw new Error(payload.error || payload.status || 'failed');
    wbOAuthTimer = setTimeout(() => pollWorkbuddyOAuth(oauthId), 1500);
  } catch (e) { _('wbAddStatus').textContent = T('oauth_failed') + e.message; }
}
function copyWorkbuddyOAuthUrl() {
  const value = _('wbOAuthUrl').value;
  if (!value) return;
  copyText(value, T('Authorization link copied'), _('wbOAuthUrl'));
}
function openWorkbuddyOAuthUrl() {
  const value = _('wbOAuthUrl').value;
  if (value) window.open(value, '_blank', 'noopener');
}
async function importWorkbuddyAccounts(input) {
  const file = input.files && input.files[0];
  if (!file) return;
  try {
    const form = new FormData();
    form.append('file', file, file.name);
    const response = await fetch(WB_API_PREFIX + '/import/cockpit', { method: 'POST', body: form });
    const result = await response.json().catch(() => ({}));
    if (!response.ok || result.ok === false) throw new Error(result.error || response.statusText || 'upload failed');
    toast(T('workbuddy_account_imported'), 'success');
    await loadWorkbuddyAccounts();
  } catch (e) { toast(T('import_failed') + e.message, 'error'); }
  input.value = '';
}

// ========== 凭据权重优化（2026-11-15）==========
// 占比纯按快过期积分日均需耗（后端 share-optimize 计算），写入 pool.account_share。
// 权重列数据来自 overview 行内 account.share（表内归一化，未配置显示 -）。

// wbSharePct 行内权重百分比：account.share ÷ 参与路由的 share 和 ×100。
// 分母只累计「会接单」的号（两把开关开、未禁用、未暂停）——关闭号占着 share
// 配置值但不参与选号，把它算进分母会低估活跃号的百分比。
// 无 share 或分母为 0 → null（单元格显示 -）。
function wbSharePct(account) {
  const v = Number(account && account.share) || 0;
  if (v <= 0) return null;
  const eligible = a => a && !a.disabled && !a.paused && a.pool_enabled !== false &&
    (a.account_enabled === undefined || a.account_enabled !== false);
  let sum = 0;
  for (const a of (wbAccounts || [])) if (eligible(a)) sum += Number(a && a.share) || 0;
  if (sum <= 0) return null;
  return Math.round(v / sum * 1000) / 10;
}
function wbShareCell(pct) {
  return pct === null
    ? '<span style="color:var(--text3)">-</span>'
    : '<span class="mono" style="font-size:11px">' + pct + '%</span>';
}

// wbShareSuggestions 最近一次优化建议缓存（Apply 时提交 {uid: suggested}）。
let wbShareSuggestions = null;

async function openWorkbuddyShareOptimizer() {
  const dlg = _('wbShareDialog');
  const body = _('wbShareBody');
  const warn = _('wbShareWarn');
  const applyBtn = _('wbShareApplyBtn');
  try {
    const d = await api('GET', '/workbuddy/share-optimize');
    const data = d.data || d;
    wbShareSuggestions = data.suggestions || [];
    const rows = wbShareSuggestions;
    if (!rows.length) {
      body.innerHTML = '<tr><td colspan="5" class="empty">' + esc(T('share_no_pressure')) + '</td></tr>';
      applyBtn.disabled = true;
      wbShareSuggestions = null;
    } else {
      body.innerHTML = rows.map(r =>
        '<tr><td class="mono" style="font-size:11px">' + esc(r.nickname || r.uid) +
        (r.reserved ? ' <span class="auto-pill" title="' + esc(T('reserve_tag_title')) + '">' + esc(T('reserve_tag')) + '</span>' : '') +
        '</td><td class="mono" style="font-size:11px;text-align:center">' + esc(r.nearest || '-') +
        '</td><td class="mono" style="font-size:11px;text-align:center">' + (r.need_total ? esc(Math.round(r.need_total)) : '-') +
        '</td><td class="mono" style="font-size:11px;text-align:center">' + (r.daily_need ? esc(Math.round(r.daily_need * 10) / 10) : '-') +
        '</td><td class="mono" style="font-size:11px;text-align:center">' + esc(r.suggested) + '%</td></tr>'
      ).join('');
      applyBtn.disabled = false;
    }
    const warns = data.warnings || [];
    if (warn.length) {
      warn.textContent = warns.map(w => T(w)).join(' ');
      warn.style.display = '';
    } else warn.style.display = 'none';
    dlg.showModal();
  } catch (e) {
    toast(T('share_optimize_failed') + e.message, 'error');
  }
}
function closeWorkbuddyShare() { const d = _('wbShareDialog'); if (d && d.open) d.close(); }

async function applyWorkbuddyShare() {
  if (!wbShareSuggestions || !wbShareSuggestions.length) return;
  const shares = {};
  for (const r of wbShareSuggestions) shares[r.uid] = r.suggested;
  const btn = _('wbShareApplyBtn');
  btn.disabled = true;
  try {
    await api('POST', '/workbuddy/account-share', { shares: shares });
    toast(T('share_applied'), 'success');
    closeWorkbuddyShare();
    loadWorkbuddyAccounts();
  } catch (e) {
    toast(T('share_apply_failed') + e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

async function clearWorkbuddyShare() {
  try {
    await api('POST', '/workbuddy/account-share', { clear: true });
    toast(T('share_cleared'), 'success');
    closeWorkbuddyShare();
    loadWorkbuddyAccounts();
  } catch (e) {
    toast(T('share_apply_failed') + e.message, 'error');
  }
}

async function loadWorkbuddyConfig() {
  const form = _('wbConfigForm');
  if (!form) return;
  try {
    const result = await wbCall('config');
    const config = result.config || result;
    form.querySelectorAll('[data-wb-path]').forEach(el => {
      const value = wbDig(config, el.dataset.wbPath);
      if (el.type === 'checkbox') el.checked = !!value;
      else if (value === undefined || value === null) el.value = '';
      else if (Array.isArray(value)) el.value = value.join(', ');
      else el.value = String(value);
    });
    // 权重优化开关/cron 住 wkbd-config.json（2026-11-17 迁出 vendor config）：
    // 从 afree 侧端点装载，不与 vendor 配置同单。
    try {
      const wkbd = await api('GET', '/workbuddy/wkbd/share-optimize');
      // api() 返回 apiResponse 信封，shareOptimize 住 data 内（2026-11-19 修复：
      // 此前双重取错层级——信封少解一层 data，路径又带 shareOptimize 前缀在
      // so 本体上再挖一层，两次都 undefined，保存成功但回显恒空）。
      const so = (wkbd.data && wkbd.data.shareOptimize) || {};
      form.querySelectorAll('[data-wkbd-path]').forEach(el => {
        const value = wbDig(so, el.dataset.wkbdPath.replace(/^shareOptimize\./, ''));
        if (el.type === 'checkbox') el.checked = !!value;
        else el.value = (value === undefined || value === null) ? '' : String(value);
      });
    } catch (_) { /* 端点缺失按未配置处理 */ }
    // 倍率筛选同样来自同一份配置：网关设置页的下拉与 WB 配置页共用一份真值
    // （saveWorkbuddyConfig 之后这里把新阈值同步进内存）。
    syncWorkbuddyRateFilter(config);
    _('wbConfigNote').textContent = T('loaded');
  } catch (e) {
    _('wbConfigNote').textContent = T('load_failed');
    toast(T('workbuddy_config_load_failed') + e.message, 'error');
  }
}
// syncWorkbuddyRateFilter 从服务端配置同步分域倍率筛选阈值（2026-11-07 拆分：
// pool.model_rate_filter_cn 管 wbcn、pool.model_rate_filter_global 管 wbgb）；
// config 省略时自行拉取。非法/缺失值回落默认 0.2（与 wbconfig.Default()、
// 服务端兜底同一数值）。
async function syncWorkbuddyRateFilter(config) {
  let cfg = config;
  if (!cfg) {
    try {
      const result = await wbCall('config');
      cfg = result.config || result;
    } catch (e) { return; }
  }
  const cn = Number(wbDig(cfg, 'pool.model_rate_filter_cn'));
  const gb = Number(wbDig(cfg, 'pool.model_rate_filter_global'));
  workbuddyRateFilterCN = WB_RATE_OPTIONS.includes(cn) ? cn : 0.2;
  workbuddyRateFilterGlobal = WB_RATE_OPTIONS.includes(gb) ? gb : 0.2;
}
function collectWorkbuddyConfig() {
  const out = {};
  _('wbConfigForm').querySelectorAll('[data-wb-path]').forEach(el => {
    const path = el.dataset.wbPath;
    const type = el.dataset.wbType || 'string';
    if (el.type === 'checkbox') { wbPut(out, path, el.checked); return; }
    const raw = (el.value || '').trim();
    if (!raw && !el.dataset.wbSendEmpty) return;
    if (type === 'ints') {
      const values = raw.split(/[\s,，]+/).map(Number).filter(Number.isFinite);
      if (values.length) wbPut(out, path, values);
      return;
    }
    if (type === 'number') {
      if (raw === '') return;
      const value = Number(raw);
      if (Number.isFinite(value)) wbPut(out, path, value);
      return;
    }
    wbPut(out, path, raw);
  });
  return out;
}
async function saveWorkbuddyConfig() {
  const button = _('wbSaveConfig');
  button.disabled = true;
  button.textContent = T('saving');
  try {
    // 权重优化开关/cron 先落 wkbd-config.json（2026-11-17 迁出 vendor config），
    // 再提交流 vendor 配置——两个字段已从 data-wb-path 改挂 data-wkbd-path。
    const wkbdPatch = {};
    _('wbConfigForm').querySelectorAll('[data-wkbd-path]').forEach(el => {
      const path = el.dataset.wkbdPath;
      if (el.type === 'checkbox') { wbPut(wkbdPatch, path, el.checked); return; }
      const raw = (el.value || '').trim();
      if (path === 'shareOptimize.enabled') { wbPut(wkbdPatch, path, el.checked); return; }
      if (raw) wbPut(wkbdPatch, path, raw);
    });
    if (Object.keys(wkbdPatch).length) {
      await api('POST', '/workbuddy/wkbd/share-optimize', wkbdPatch);
    }
    const result = await wbCall('config', {}, collectWorkbuddyConfig());
    const restart = Array.isArray(result.restart_required) ? result.restart_required.length : 0;
    toast(restart ? T('saved') + ' (' + restart + T('restart_items') : T('saved'), 'success');
    await loadWorkbuddyConfig();
    // 倍率阈值等影响目录的配置随保存热刷新（目录区不再内嵌独立筛选下拉）
    loadModels();
  } catch (e) { toast(T('workbuddy_config_save_failed') + e.message, 'error'); }
  finally { button.disabled = false; button.textContent = T('save_configuration'); }
}

(_('wbStartLogin') || {}).onclick = startWorkbuddyOAuth;
(_('wbConfigForm') || {}).addEventListener('submit', ev => { ev.preventDefault(); saveWorkbuddyConfig(); });

// ========== API helper ==========
async function api(method, path, body) {
  const opts = { method, headers: {} };
  if (body) { opts.headers['Content-Type'] = 'application/json'; opts.body = JSON.stringify(body); }
  const res = await fetch(API + path, opts);
  if (res.status === 401 && path !== '/login') { location.reload(); return new Promise(() => {}); }
  // 非 JSON 响应（404/405/500 的 text/plain）不能把 SyntaxError 当错误信息抛给用户
  // ——toast 里会出现 "Unexpected token '<'"，排查方向被带偏。
  let data = null;
  try { data = await res.json(); } catch (_) { data = null; }
  if (!res.ok) throw new Error((data && (data.error || data.message)) || ('HTTP ' + res.status));
  if (data && !data.success && data.error) throw new Error(data.error);
  return data;
}

// ========== Dashboard ==========
// setDash 平台概览卡片：统一"N 账号 · N 可用 · N 冷却中"行文（OpenCode 单位为 key）
function setDash(id, unit, total, active, cooling) {
  const el = _(id);
  if (!el) return;
  el.textContent = total + ' ' + T(unit) + ' · ' + active + ' ' + T('active_1_1') + ' · ' + cooling + ' ' + T('cooling_2');
}
// setReq 请求统计块：统一"N 请求 · N 错误 · 平均 N ms"
function setReq(id, s) {
  const el = _(id);
  if (!el) return;
  s = s || {};
  el.textContent = (s.requests || 0) + ' ' + T('requests') + ' · ' + (s.errors || 0) + ' ' + T('errors') + ' · ' + T('avg') + Math.round(s.avg_ms || 0) + 'ms';
}
// loadStats 仪表盘三平台概览：Cline 走 /stats（含 expired 但概览行不展示），
// OpenCode 取 /opencode/config 的 keyStates（可用=路由启用），WorkBuddy 取
// 子系统 overview 的池计数（可用=healthy）。子系统被禁用时该卡片保持 "-"。
async function loadStats() {
  try {
    const d = await api('GET', '/stats');
    const s = d.data;
    setDash('dashCline', 'accounts', s.total, s.active, s.cooldown);
  } catch (e) { /* ignore */ }
  try {
    const d = await api('GET', '/opencode/config');
    const ks = (d.data && d.data.keyStates) || [];
    setDash('dashOc', 'keys', ks.length, ks.filter(k => k.routingEnabled !== false).length, ks.filter(k => k.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    const ov = await wbCall('overview');
    setDash('dashWb', 'accounts', ov.total, ov.healthy, ov.cooling);
  } catch (e) { /* ignore */ }
  try {
    const d = await api('GET', '/other/config');
    const ps = (d.data && d.data.platforms) || [];
    let n = 0, routed = 0, cooling = 0;
    ps.forEach(p => {
      const ks = p.keyStates || [];
      n += ks.length;
      routed += ks.filter(k => k.routingEnabled !== false).length;
      cooling += ks.filter(k => k.cooling).length;
    });
    setDash('dashOther', 'keys', n, routed, cooling);
  } catch (e) { /* ignore */ }
  try {
    const d = await api('GET', '/freepi/config');
    const ks = (d.data && d.data.keyStates) || [];
    setDash('dashFreepi', 'keys', ks.length, ks.filter(k => k.routingEnabled !== false).length, ks.filter(k => k.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    const twd = await api('GET', '/traework/accounts');
    const twa = (twd.data && twd.data.accounts) || [];
    setDash('dashTraework', 'accounts', twa.length, (twd.data && twd.data.routable) || 0, twa.filter(a => a.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    const xhd = await api('GET', '/xhxwork/accounts');
    const xha = (xhd.data && xhd.data.accounts) || [];
    setDash('dashXhxwork', 'accounts', xha.length, (xhd.data && xhd.data.routable) || 0, xha.filter(a => a.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    const lmd = await api('GET', '/loomy/accounts');
    const lma = (lmd.data && lmd.data.accounts) || [];
    setDash('dashLoomy', 'accounts', lma.length, (lmd.data && lmd.data.routable) || 0, lma.filter(a => a.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    const d = await api('GET', '/request-stats');
    const rs = (d.data && d.data.routes) || {};
    setReq('reqCline', rs.cline);
    setReq('reqZen', rs.zen);
    setReq('reqTraework', rs.traework);
    setReq('reqXhxwork', rs.xhxwork);
    setReq('reqLoomy', rs.loomy);
    setReq('reqWb', rs.workbuddy);
    setReq('reqOther', rs.other);
    setReq('reqFreepi', rs.freepi);
    const hint = _('reqStatsHint');
    if (hint && d.data && d.data.since) hint.textContent = T('counted_since') + new Date(d.data.since).toLocaleString(TZ, TIME_OPT);
  } catch (e) { /* ignore */ }
}

// ========== Accounts ==========
// ========== 账号列表拖拽排序（Account pool 三菜单共用） ==========
// enableRowDragReorder 给账号表的 tbody 装上 HTML5 原生行拖拽：
// - dragover 实时把拖拽行插到目标位置（即时生效的视觉反馈，无需重建 DOM）；
// - 松手后按 tr[data-drag-id] 收集新顺序提交 submit(ids)，成功 toast 后 reload()
//   （reload 从后端重拉，保证 index/轮转游标等派生状态与磁盘一致），失败 reload 回滚；
// - 行内有未保存的暂存修改（.tr-dirty）时禁止起拖：OpenCode key 表的暂存协议
//   按 index 定位，重排会让未提交的 index 指向错误的 key。
// 拖拽从单元格空白/文本处起拖；input/select/button/label/a 上不起拖，避免
// 干扰下拉、勾选与按钮点击。空态行（无 data-drag-id）不参与。
function enableRowDragReorder(tbodyId, submit, reload) {
  const tb = _(tbodyId);
  if (!tb) return;
  tb.addEventListener('dragstart', e => {
    const tr = e.target.closest('tr[data-drag-id]');
    if (!tr || e.target.closest('input,select,textarea,button,a,label')) { e.preventDefault(); return; }
    if (tb.querySelector('tr.tr-dirty')) {
      e.preventDefault();
      toast(T('save_or_discard_staged_edits_before_reordering'), 'warning');
      return;
    }
    e.dataTransfer.effectAllowed = 'move';
    e.dataTransfer.setData('text/plain', tr.dataset.dragId);
    tr.classList.add('row-dragging');
  });
  tb.addEventListener('dragover', e => {
    const dragging = tb.querySelector('tr.row-dragging');
    if (!dragging) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = 'move';
    const over = e.target.closest('tr[data-drag-id]');
    if (!over || over === dragging) return;
    const rect = over.getBoundingClientRect();
    const before = (e.clientY - rect.top) < rect.height / 2;
    tb.insertBefore(dragging, before ? over : over.nextSibling);
  });
  tb.addEventListener('drop', e => e.preventDefault());
  tb.addEventListener('dragend', async () => {
    const dragging = tb.querySelector('tr.row-dragging');
    if (!dragging) return;
    dragging.classList.remove('row-dragging');
    const ids = [...tb.querySelectorAll('tr[data-drag-id]')].map(tr => tr.dataset.dragId);
    try {
      await submit(ids);
      toast(T('saved'), 'success');
    } catch (err) {
      toast(T('reorder_failed') + err.message, 'error');
    }
    if (reload) reload(); // 成功=对齐派生状态；失败=回滚
  });
}

// ========== 账号列昵称（cline 账号表 + WorkBuddy 账号表共用）==========
// 昵称仅是显示名：面板账号列与日志标签用，不改任何路由/选号行为。
// 铅笔行内改名：点击铅笔 → 名称变输入框，Enter/✓ 保存，Esc/✕ 取消；
// 保存成功后由 opts.reload() 重拉列表对齐。
const NICK_PEN_SVG = '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/></svg>';
// nickPen 生成铅笔按钮；current 是可编辑值（data-nick-current），id 走 data-nick-id。
const nickPen = (id, current, title) =>
  '<button type="button" class="nick-pen" data-nick-id="' + esc(id) + '" data-nick-current="' + esc(current) + '" title="' + esc(title) + '" aria-label="' + esc(title) + '">' + NICK_PEN_SVG + '</button>';

// startNickEdit 在铅笔所在的 .nick-wrap 内展开行内编辑。opts:
//   save(id, value) -> Promise  保存 API（失败抛错）
//   reload()                    成功后重拉列表
//   allowEmpty                  空值语义：cline true = 清除昵称恢复显示邮箱；
//                               wb false = 上游昵称兜底下不允许清空
function startNickEdit(pen, opts) {
  const wrap = pen.closest('.nick-wrap');
  if (!wrap || wrap.querySelector('.nick-input')) return;
  const id = pen.dataset.nickId;
  const current = pen.dataset.nickCurrent || '';
  const nameEl = wrap.querySelector('.nick-name');
  nameEl.style.display = 'none';
  pen.style.display = 'none';
  const input = document.createElement('input');
  input.className = 'nick-input';
  input.maxLength = 64;
  input.value = current;
  input.placeholder = T('nickname');
  const okBtn = document.createElement('button');
  okBtn.type = 'button'; okBtn.className = 'nick-ok'; okBtn.textContent = '✓'; okBtn.title = T('save');
  const noBtn = document.createElement('button');
  noBtn.type = 'button'; noBtn.className = 'nick-no'; noBtn.textContent = '✕'; noBtn.title = T('cancel');
  wrap.append(input, okBtn, noBtn);
  input.focus();
  if (current) input.select();
  const cleanup = () => {
    input.remove(); okBtn.remove(); noBtn.remove();
    nameEl.style.display = ''; pen.style.display = '';
  };
  let busy = false;
  const doSave = async () => {
    if (busy) return;
    const v = input.value.trim();
    if (!v && !opts.allowEmpty) { toast(T('nickname_cannot_be_empty'), 'warning'); input.focus(); return; }
    if (v === current) { cleanup(); return; } // 未变 = 视为取消，不打 API
    busy = true;
    try {
      await opts.save(id, v);
      toast(T('saved'), 'success');
      cleanup();
      busy = false;
      opts.reload();
    } catch (err) {
      busy = false;
      toast(T('failed_to_save_nickname') + err.message, 'error');
    }
  };
  const doCancel = () => { if (!busy) cleanup(); };
  okBtn.onclick = doSave;
  noBtn.onclick = doCancel;
  input.onkeydown = e => {
    if (e.key === 'Enter') doSave();
    else if (e.key === 'Escape') doCancel();
  };
}
const saveClineNickname = (accountId, nickname) => api('POST', '/accounts/nickname', { accountId, nickname });

// ========== 账号编辑弹窗（2026-11-19 账号列改造）==========
// 点击账号列打开：昵称 + 凭据（api 型可编辑明文，oauth 型只读）。
let accRowsCache = [];
let accEditSnapshot = null;
function openAccEditDialog(accountId) {
  const a = (accRowsCache || []).find(x => x.accountId === accountId);
  if (!a) return;
  accEditSnapshot = { id: accountId, nick: a.nickname || '', credType: a.credType || 'oauth', credMask: a.credMask || '' };
  accEditCred = { revealed: false, plain: '' };
  _('accEditNickname').value = a.nickname || '';
  // 两类凭据均可编辑（2026-11-20 与 opencode 同逻辑）：api 改 APIToken、
  // oauth 改 RefreshToken，留空 = 保持不变。
  const tok = _('accEditToken');
  tok.disabled = false;
  tok.value = '';
  tok.placeholder = a.credMask || (a.credType === 'api' ? 'sk_...' : 'workos-... refreshToken');
  _('accEditDialog').showModal();
}
function closeAccEditDialog() { const d = _('accEditDialog'); if (d && d.open) d.close(); }
let accEditCred = { revealed: false, plain: '' };
async function accEditFetchPlain() {
  if (!accEditCred.plain) {
    const d = await api('GET', '/accounts/credential' + '?accountId=' + encodeURIComponent(accEditSnapshot.id));
    accEditCred.plain = (d.data && d.data.credential) || '';
  }
  return accEditCred.plain;
}
async function accEditToggleReveal() {
  const snap = accEditSnapshot; if (!snap) return;
  const tok = _('accEditToken');
  if (accEditCred.revealed) { accEditCred.revealed = false; tok.value = ''; tok.placeholder = snap.credMask || 'sk_...'; return; }
  try { tok.value = await accEditFetchPlain(); accEditCred.revealed = true; }
  catch (e) { toast(T('load_failed') + e.message, 'error'); }
}
async function accEditCopyKey() {
  try { copyText(await accEditFetchPlain()); }
  catch (e) { toast(T('load_failed') + e.message, 'error'); }
}
async function accEditFromDialog() {
  const snap = accEditSnapshot;
  if (!snap) return;
  const btn = _('accEditSubmit');
  btn.disabled = true;
  try {
    const nick = _('accEditNickname').value.trim();
    if (nick !== snap.nick) await api('POST', '/accounts/nickname', { accountId: snap.id, nickname: nick });
    const tok = _('accEditToken').value.trim();
    // 掩码回显不回传：输入框留空 = 不改凭据。oauth 型走 RefreshToken（后端 admin.go oauth 分支），
    // api 型走 APIToken；两者统一用 credential 字段，与后端 /accounts/credential 契约对齐。
    if (tok && tok !== snap.credMask) {
      await api('POST', '/accounts/credential', { accountId: snap.id, credential: tok });
    }
    toast(T('saved'), 'success');
    closeAccEditDialog();
    loadAccounts();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}
const saveWbNickname = (uid, nickname) => api('POST', '/workbuddy/nickname', { uid, nickname });

async function loadAccounts() {
  try {
    await loadProxyListCache();
    const d = await api('GET', '/accounts');
    const list = d.data.accounts;
    const tbody = _('accountTableBody');
    // 标题下统计：账号 · 可用 · 冷却中（与 WorkBuddy 页摘要同款）
    const summary = _('accSummary');
    if (summary) {
      const active = (list || []).filter(a => a.status === 'active').length;
      const cooling = (list || []).filter(a => a.status === 'cooldown').length;
      summary.textContent = (list || []).length + ' ' + T('accounts') + ' · ' + active + ' ' + T('active_1_1') + ' · ' + cooling + ' ' + T('cooling_2');
    }
    const sn = { active: T('active_1'), cooldown: T('cooldown_1'), expired: T('expired_1') };
    accSnapshot = {};
    accRowsCache = list || [];
    const columns = [
      { cell: (a, i) => '<td class="mono" style="font-size:11px;color:var(--text3)">#' + (i + 1) + '</td>' },
      { cell: a => {
          const nick = a.nickname || '';
          const displayName = nick || a.credMask || '(credential)';
          const credSub = a.credMask || '';
          return '<td style="cursor:pointer" title="' + esc(T('edit_account')) + '" data-acc-edit="' + esc(a.accountId) + '"><div class="nick-cell"><div class="nick-wrap">' +
            '<span class="nick-name" title="' + esc(displayName) + '">' + esc(displayName) + '</span>' +
            nickPen(a.accountId, displayName, T('edit_nickname')) +
            '</div>' +
            (credSub ? '<div class="nick-sub mono" title="' + esc(credSub) + '">' + esc(credSub) + '</div>' : '') +
            '</div></td>';
        } },
      { cell: a => {
          let statusExtra = '';
          if (a.status === 'cooldown') {
            const until = a.cooldownUntil ? fmtShort(a.cooldownUntil) : '';
            statusExtra = until ? '<div style="font-size:10px;color:var(--text3);margin-top:2px;white-space:nowrap" title="' + esc(fmtWhen(a.cooldownUntil)) + '">' + T('recovers') + esc(until) + '</div>' : '';
          }
          const st = esc(a.status);
          return '<td style="text-align:center"><span class="status ' + st + '"><span class="status-dot ' + st + '"></span>' + (sn[a.status] || st) + '</span>' + statusExtra + '</td>';
        } },
      { cell: a => '<td title="' + T('today') + ' ' + fmtNum(a.tokensToday) + ' / ' + T('total_1_1') + ' ' + fmtNum(a.tokensTotal) + ' ' + T('tokens_exact_when_upstream_returns_usage_otherwi') + '">' + fmtTokens(a.tokensToday) + ' / ' + fmtTokens(a.tokensTotal) + '</td>' },
      { cell: a => '<td class="mono" style="font-size:11px">' + (a.lastUsed ? esc(fmtLastUsed(a.lastUsed)) : '-') + '</td>' },
      { cell: (a, i, c) => c.bind },
      { cell: a => '<td style="white-space:nowrap;text-align:center">' +
          '<button class="btn btn-sm" data-act="test" data-acc="' + esc(a.accountId) + '" title="Test whether the account works (success clears cooldown/expired state)">' + T('test') + '</button> ' +
          '<button class="btn btn-sm" data-act="reset" data-acc="' + esc(a.accountId) + '" title="Probe the rate limit; if still limited, stays cooling with a recovery time">' + T('reset') + '</button> ' +
          '<button class="btn btn-sm btn-danger" data-act="delete" data-acc="' + esc(a.accountId) + '" title="Delete">' + T('delete') + '</button>' +
          '</td>' },
      { cell: (a, i, c) => '<td style="text-align:center">' +
          '<input type="checkbox" data-pool-enabled="' + esc(a.accountId) + '"' +
          (c.poolEnabled ? ' checked' : '') +
          ' title="' + esc(T('participates_in_request_routing')) + '" aria-label="' + esc(T('participates_in_request_routing')) + '">' +
          '</td>' },
    ];
    renderAccountTable(tbody, columns, list, {
      empty: 'No accounts yet',
      heads: [
        '<th style="width:44px">#</th>',
        '<th data-i18n="Account">' + T('Account') + '</th>',
        '<th data-i18n="Status">' + T('Status') + '</th>',
        '<th title="' + esc(T('Counted locally by this proxy — not the official free quota')) + '" data-i18n="Today/Total tokens">' + T('Today/Total tokens') + '</th>',
        '<th data-i18n="Last used">' + T('Last used') + '</th>',
        '<th title="' + esc(T('Main exit first, backup as fallback; both down = row skipped (isolation).')) + '" data-i18n="Proxy binding">' + T('Proxy binding') + '</th>',
        '<th style="text-align:center" data-i18n="Actions">' + T('Actions') + '</th>',
        '<th style="text-align:center" title="' + esc(T('Routing participation. New rows start disabled — tick Pool to enable.')) + '" data-i18n="Pool">' + T('Pool') + '</th>',
      ],
      rowAttrs: a => 'draggable="true" data-drag-id="' + esc(a.accountId) + '" data-realm="' + declaredRowRealm('acc') + '"',
      ctx: a => {
        const pMain = a.proxyMain || '';
        const pBackup = a.proxyBackup || '';
        const b = credBindCell('acc', a.accountId, pMain, pBackup);
        const poolEnabled = a.poolEnabled !== false;
        accSnapshot[a.accountId] = { main: pMain, backup: b.backup, enabled: poolEnabled };
        return { bind: b.html, poolEnabled: poolEnabled };
      },
    });
    tbody.onchange = e => {
      const input = e.target.closest('input[data-pool-enabled]');
      if (!input) return;
      // 暂存模型：勾选改动不直接落盘，行高亮，由"保存"按钮统一提交
      markRowDirty(input.closest('tr'), 'acc');
    };
    tbody.onclick = e => {
      const pen = e.target.closest('.nick-pen');
      if (pen) { startNickEdit(pen, { save: saveClineNickname, reload: loadAccounts, allowEmpty: true }); return; }
      const ec = e.target.closest('[data-acc-edit]');
      if (ec) { openAccEditDialog(ec.dataset.accEdit); return; }
      const b = e.target.closest('button[data-act]');
      if (!b) return;
      const id = b.dataset.acc;
      if (b.dataset.act === 'test') testAccount(id, b);
      else if (b.dataset.act === 'reset') resetAccount(id, b);
      else if (b.dataset.act === 'delete') deleteAccount(id);
    };
  } catch (e) { toast(T('failed_to_load_accounts') + e.message, 'error'); }
}

// ========== Proxy binding (account isolation) ==========
// 代理池列表缓存：账号表与 zen key 表的绑定下拉共用。value 是完整代理 URL
//（保存需要，#别名随行持久化），展示名优先用别名，无别名时打码凭据段。
let proxyListCache = [];
// 备注名（#fragment）是代理的身份标识：绑定与池行的备注名相同即视为同一
// 代理——端口/凭据变化不触发 stale 警示（2026-10-18 用户定）。无备注的行
// 仍按精确 URI 匹配，避免任意无备注 URI 互通。
const proxyAliasOf = v => {
  if (!v) return '';
  const i = v.lastIndexOf('#');
  return i >= 0 ? v.slice(i + 1).trim() : '';
};
const proxyStale = v => {
  if (!v || v === EGRESS_DIRECT) return false;
  const a = proxyAliasOf(v);
  if (!a) return !proxyListCache.includes(v);
  return !proxyListCache.some(p => proxyAliasOf(p) === a);
};
// backupProxyOn 备用代理开关（代理池页，持久化在 proxy-config.json 里，默认关闭）。
// 关闭时备用槽整体失效：下拉只读并强制跟随主槽，保存后该身份只剩主出口。
// 默认 false 与后端一致 —— 首次渲染就是关闭态，避免开关未拉到就先解锁。
let backupProxyOn = false;
async function loadProxyListCache() {
  try {
    const d = await api('GET', '/opencode/config');
    proxyListCache = (d.data.proxies || []).slice();
    ppZones = d.data.proxyZones || {};
    zoneRealms = d.data.zoneRealms || [];
    zoneRealmsStaged = new Set(zoneRealms);
    backupProxyOn = d.data.backupProxyEnabled === true;
    proxyExclusions = d.data.proxyExclusions || {};
    proxyExclusionsAll = d.data.proxyExclusionsAll || [];
    ppBulkSel.clear();
    proxyExclusionsAll.forEach(p => ppBulkSel.add(ppAliasOf(p) || p));
    proxyBindCaps = d.data.proxyBindCaps || {};
    reorderKeepSecCfg = Number(d.data.reorderKeepSec) > 0 ? Number(d.data.reorderKeepSec) : 8;
    const af = _('ppAutoFailover'); if (af) af.checked = d.data.proxyAutoFailover === true;
    syncReorderKeepSecInput();
    syncProxyHealthCache((d.data.runtime || {}).proxyHealth);
  } catch (e) { /* keep previous cache */ }
}
const maskProxyLabel = p => String(p || '').replace(/\/\/[^@/]*@/, '//***@');
// ppZones 出口分区缓存（2026-11-26 用户定）：出口 URL → 'cn'/'global'（空 =
// 不限）。语义与后端 zone.go 同矩阵——无分区出口对所有凭据可用；cn 保留出口
// 仅 cn 域凭据（wb 的 cn 行）；global 保留出口仅国际域凭据（intl/global
// 行）；无域平台（cline 等，行无 data-realm）不用保留出口。手动绑定不受限。
let ppZones = {};
// zoneRealms 平台域声明集（2026-11-26 用户定）：面板下拉勾选"哪些平台可作为
// cn 平台"。键形态与后端 DeclaredRealm 同矩阵（'cline'/'zen'/'freepi'/
// 'other:<slug>' 整平台；'wb:cn'/'wb:gb' 按凭据区域）。
let zoneRealms = [];
// declaredRowRealm 凭据行的有效域（与后端 DeclaredRealm 同矩阵）：行渲染时
// 写入 data-realm，供 zone 兼容过滤与 CN 占用保护统一消费。
// kind = 排除规则口径（acc/key/wb/traework/freepi/loomy/xhxwork/other:<slug>）；
// rowRealm = 凭据自身区域（wb/traework=账号 realm，其余空）。
function declaredRowRealm(kind, rowRealm) {
  const has = k => zoneRealms.indexOf(k) >= 0;
  const sub = { wb: ['wb:cn', 'wb:gb'], traework: ['traework:cn', 'traework:gb'] }[kind];
  if (sub) {
    // 旧 TraeWork 引擎键（trae:cn/trae:gb）存量声明兼容：同平台别名。
    const cnKey = kind === 'traework' && has('trae:cn') ? 'trae:cn' : sub[0];
    const gbKey = kind === 'traework' && has('trae:gb') ? 'trae:gb' : sub[1];
    if (rowRealm === 'cn') return has(cnKey) ? 'cn' : '';
    if (rowRealm === 'global' || rowRealm === 'intl') return has(gbKey) ? 'global' : '';
    return '';
  }
  return has(kind) ? 'cn' : '';
}
// ppAliasOf 代理行备注名（#fragment 后段）：备注名是规则/统计/区域的主键
//（2026-11-26 用户定），ppZones 与排除表均按别名键。
const ppAliasOf = u => { const i = String(u || '').lastIndexOf('#'); return i >= 0 ? String(u).slice(i + 1).trim() : ''; };
// exitZoneCompatible 凭据域与出口区域兼容判定（与后端 zone.go 同矩阵，
// 2026-11-26 用户定语义修正）：不限出口对所有凭据可用；国内出口对声明国际
// 的凭据不分配，声明国内与无域凭据（未声明平台）可用。
function exitZoneCompatible(url, realm) {
  const z = ppZones[ppAliasOf(url)] || '';
  if (!z) return true;
  if (realm === 'intl' || realm === 'global') return false;
  return true;
}
// ppZoneCell 健康表「区域」列单元格：不限/国内 下拉，onchange 即存（合并
// 服务端最新表——快照覆盖统一修，2026-11-26 用户定）。
// ppZoneCell 健康表「优先国内」列单元格（2026-11-26 用户定改滑块）：关 =
// 全球（不限）、开 = 国内；开关联动保存，绿色 = 国内一眼区分。
function ppZoneCell(maskedProxy) {
  const alias = ppAliasOf(maskedProxy);
  const on = ppZones[alias] === 'cn';
  return '<label class="pr-switch pp-zone-sw" style="display:inline-flex;justify-content:center" title="' + esc(T('prefer_cn_hint')) + '">' +
    '<input type="checkbox" data-zone-alias="' + esc(alias) + '" onchange="saveProxyZoneRow(this)"' + (on ? ' checked' : '') + '>' +
    '<span style="display:none"></span>' +
    '</label>';
}
async function saveProxyZoneRow(el) {
  const alias = el.dataset.zoneAlias;
  const v = el.checked ? 'cn' : '';
  try {
    // 合并保存：以服务端最新区域表为基，只改本行——其他端改动不被覆盖。
    const d = await api('GET', '/opencode/config');
    const next = {};
    const srv = d.data.proxyZones || {};
    for (const k in srv) if (srv[k] === 'cn') next[k] = 'cn';
    if (v) next[alias] = 'cn'; else delete next[alias];
    ppZones = next;
    await api('POST', '/opencode/config/update', { proxyZones: next });
    toast(T('saved'), 'success');
  } catch (e) { toast(T('save_failed') + e.message, 'error'); loadProxyPool(); }
}
// 每代理"最近在线率"缓存：与代理池页健康表同源（/opencode/config 的
// runtime.proxyHealth）。快照里的 proxy 是打码 URL，与 proxyListCache 的
// 完整 URL 对不上，两侧都剥掉凭据段后再以剩余部分作 key 对齐。
//
// 浏览器本地留存层（用户拍板 2026-10-11）：localStorage 持久化一份合并快照。
// **展示行始终与后端池一致**（健康表只列当前池内代理，暂离代理不显示）；
// **数值只加不删**——后端新增的代理加入快照；后端编辑清零/代理暂离归来时
// 后端读数为空，显示留存值兜底；后端有真实数据时正常跟随后端；本地手动
// 改过的行（m 标记，见 proxyRateSet）不被后端覆盖。纯展示层：不回传后端，
// 不影响路由与真实统计。
let proxyHealthByProxy = {};
let proxyHealthBackendRows = [];
const PROXY_HEALTH_STORE_KEY = 'afreeProxyHealthStore';
const proxyHealthKey = p => String(p || '').replace(/\/\/[^@/]*@/, '//');
function loadProxyHealthStore() {
  try { return JSON.parse(localStorage.getItem(PROXY_HEALTH_STORE_KEY) || '{}') || {}; }
  catch (e) { return {}; }
}
function saveProxyHealthStore() {
  try { localStorage.setItem(PROXY_HEALTH_STORE_KEY, JSON.stringify(proxyHealthByProxy)); } catch (e) { /* 隐私模式存不下就算了 */ }
}
function syncProxyHealthCache(rows) {
  proxyHealthBackendRows = (rows || []).filter(r => r && r.proxy);
  proxyHealthByProxy = loadProxyHealthStore();
  // 页面在测试中途被刷新会留下残留的 testing 标记：加载时一律清掉。
  Object.keys(proxyHealthByProxy).forEach(k => { delete proxyHealthByProxy[k].testing; });
  proxyHealthBackendRows.forEach(r => {
    const k = proxyHealthKey(r.proxy);
    const old = proxyHealthByProxy[k];
    if (old && old.m) return;                 // 手改行不被后端覆盖
    if (old && !(r.attempts > 0)) {
      // 后端无样本（编辑清零/暂离归来）→ 统计数值保留留存值兜底；但冷却状态
      // （cooling/coolingUntil/platformCooling）与延迟测试读数（test）是路由
      // 真相/最新事实，必须始终跟随后端快照——否则零样本代理（如从未有流量
      // 的出口）点了「冷却」后表格永远不翻转，看起来像按钮失灵（2026-11-03
      // 修复，EUserv 实证：后端日志五次 manual set 全成功，前端无一显示）。
      const merged = Object.assign({}, old);
      merged.cooling = !!r.cooling;
      merged.coolingUntil = r.coolingUntil || '';
      merged.platformCooling = r.platformCooling;
      merged.test = r.test;
      proxyHealthByProxy[k] = merged;
      return;
    }
    proxyHealthByProxy[k] = Object.assign({}, r);
  });
  saveProxyHealthStore();
}
// 清空按钮（代理池页健康表右上）：抹掉本浏览器留存的快照（含手动改动与
// 已下线代理的行），再用最近一次后端快照重新合并——表格回到后端当前状态。
// 后端统计本身不受任何影响。
function clearProxyHealthStore() {
  if (!confirm(T('clear_the_browser_stored_online_rate_data_backen'))) return;
  try { localStorage.removeItem(PROXY_HEALTH_STORE_KEY); } catch (e) { /* ignore */ }
  syncProxyHealthCache(proxyHealthBackendRows);
  renderProxyHealth(Object.values(proxyHealthByProxy));
  document.querySelectorAll('.eg-input').forEach(el => egSyncBadge(el));
  toast(T('cleared_local_online_rate_data'), 'success');
}
// proxyRateSet 控制台改数入口：proxyRateSet('香港-01', 0.42) 把该行最近在线率
// 改为 42% 并留存（m 标记 → 不再被后端覆盖）。match 按完整键 / 别名 / URL
// 片段匹配；无匹配且 match 非 URL 形态时新建一条仅本地展示的行（下拉不会
// 出现——下拉只列代理池里的 URL，但健康表会显示）。返回是否命中。
function proxyRateSet(match, rate) {
  const m = String(match || '').trim();
  if (!m || !(rate >= 0 && rate <= 1)) { console.warn('usage: proxyRateSet(aliasOrUrl, rate 0~1)'); return false; }
  const keys = Object.keys(proxyHealthByProxy);
  const k = keys.find(k => k === m) || keys.find(k => egLabel(k) === m) || keys.find(k => k.indexOf(m) >= 0)
    || (m.indexOf('://') < 0 ? 'mock://local#' + m : m);
  const row = Object.assign({}, proxyHealthByProxy[k] || { proxy: proxyHealthKey(k), attempts: 0, successes: 0 });
  const total = 40;
  row.recentTotal = total;
  row.recentOK = Math.round(rate * total);
  row.recentRate = rate;
  if (!row.attempts) { row.attempts = 150; row.successes = Math.round(150 * rate); }
  row.lastOk = new Date().toISOString();
  row.m = 1;
  proxyHealthByProxy[k] = row;
  saveProxyHealthStore();
  renderProxyHealth(Object.values(proxyHealthByProxy));
  document.querySelectorAll('.eg-input').forEach(el => egSyncBadge(el));
  return true;
}
// 下拉行右侧展示的最近在线率：无样本返回 null（不标注）。底色按每 20%
// 一档共五档（见 proxyRateTier），替代旧"低率标红"的单档口径。
// eg 表单的 data-eg 值 → 出口冷却的平台 kind（acc/key 是历史字段名，其余同名）。
// ===== 平台单一事实表（2026-12-03 前端归一化）=====
// 此前 6 张表各自硬编码平台清单/标签/表格 id（EG_KIND_TO_PK / BIND_TBODY /
// REORDER_KINDS / REORDER_PLATFORMS / BLACKLIST_PLATFORM_LABEL /
// PLATFORM_BAN_BASE），新增平台要逐张补、漏一张就少一个页签或一行菜单。
// 现在只维护本表，其余全部派生。字段：
//   key    面板内部键（历史命名：acc=cline、key=zen、wb=workbuddy）
//   kind   后端平台键（备份/接口）
//   keep   KeepEnabled 备份键（与后端 "wb" 等保持一致）
//   ban    整平台封禁键（workbuddy 与面板键不同名）
//   tbody  该平台账号/凭据表 id
const PLATFORM_SPECS = [
  { key: 'acc',      kind: 'cline',     label: 'Cline',     keep: 'cline',     ban: 'cline',     tbody: '#accountTableBody' },
  { key: 'freepi',   kind: 'freepi',    label: 'FreePI',    keep: 'freepi',    ban: 'freepi',    tbody: '#freepiKeysBody' },
  { key: 'key',      kind: 'zen',       label: 'OpenCode',  keep: 'zen',       ban: 'zen',       tbody: '#ocKeysBody' },
  { key: 'wb',       kind: 'wb',        label: 'WorkBuddy', keep: 'wb',        ban: 'workbuddy', tbody: '#wbAccountsBody' },
  { key: 'loomy',    kind: 'loomy',     label: 'Loomy',     keep: 'loomy',     ban: 'loomy',     tbody: '#loomyAccountsBody' },
  { key: 'xhxwork',  kind: 'xhxwork',   label: 'XhxWork',   keep: 'xhxwork',   ban: 'xhxwork',   tbody: '#xhxworkAccountsBody' },
  { key: 'traework', kind: 'traework',  label: 'TraeWork',  keep: 'traework',  ban: 'traework',  tbody: '#traeworkAccountsBody' },
  { key: 'other',    kind: 'other',     label: 'Other',     keep: 'other',     ban: null,        tbody: '#otherKeysBody' }
];
const PLATFORM_BY_KEY = Object.fromEntries(PLATFORM_SPECS.map(s => [s.key, s]));
const EG_KIND_TO_PK = Object.fromEntries(PLATFORM_SPECS.map(s => [s.key, s.kind]));
// proxyRecentRate 出口的最近在线率徽章。kind = 调用方所在平台（eg 的 data-eg
// 值，可空）：平台级冷却**只影响对应平台**的徽章——wb 被冷却时，wb 页显示 ∞，
// cline 页照常显示真实在线率（cline 用它是正常的）；无平台上下文（代理池
// 健康表）时任一平台冷却即显示 ∞，悬停看明细（2026-10-30 用户定）。
function proxyRecentRate(p, kind) {
  const r = proxyHealthByProxy[proxyHealthKey(p)];
  const pk = EG_KIND_TO_PK[kind] || kind || '';
  const pc = (r && r.platformCooling) || [];
  const mine = pk ? pc.filter(c => c.kind === pk) : pc;
  if (mine.length) {
    return { text: '∞', tier: 'yellow', platformCooling: mine };
  }
  if (!r || r.recentRate === null || r.recentRate === undefined) return null;
  return { text: Math.round(r.recentRate * 100) + '%', tier: proxyRateTier(r.recentRate) };
}
// hsTierOf 握手延迟五档（2026-10-18 用户定）：0~2s 绿 / 2~4s 蓝 / 4~6s 粉 /
// 6~10s 黄 / ≥10s 红（红档无上限，覆盖 10~15s 及以上）。凭据表代理徽标
//（egBadgeHTML→proxyRecentHs）与代理池健康表握手/测试两列共用同一分档。
function hsTierOf(ms) {
  return ms < 2000 ? 'green' : ms < 4000 ? 'blue' : ms < 6000 ? 'pink' : ms < 10000 ? 'yellow' : 'red';
}
// hsBadgeText 延迟徽章的人类可读文本：1865ms→1.8s、653ms→0.6s（截断不四舍
// 五入，与在线率标签同款定宽徽标）。
function hsBadgeText(ms) {
  return ms < 100 ? '<0.1s' : (Math.floor(ms / 100) / 10) + 's';
}
// proxyRecentHs 代理下拉/徽标用的平均握手延迟：数据与在线率同源
//（proxyHealthByProxy ← runtime.proxyHealth 的 avgHsMs），无样本或 0 返回
// null（不标注）。分档与文本取公共函数（hsTierOf/hsBadgeText）。
function proxyRecentHs(p) {
  const r = proxyHealthByProxy[proxyHealthKey(p)];
  const ms = Math.round(Number(r && r.avgHsMs) || 0);
  if (ms <= 0) return null;
  return { text: hsBadgeText(ms), tier: hsTierOf(ms) };
}
// 在线率五档：≥80% 绿、≥60% 蓝、≥40% 粉、≥20% 黄、以下红；底色取主题色
//（双主题各一套）。代理下拉框（eg-badge/eg-rate）与代理池页健康表
//（pp-rate）共用同一口径与同一组颜色类。仅影响展示，不改路由行为。
function proxyRateTier(rate) {
  if (rate >= 0.8) return 'green';
  if (rate >= 0.6) return 'blue';
  if (rate >= 0.4) return 'pink';
  if (rate >= 0.2) return 'yellow';
  return 'red';
}

// ========== 账号表暂存编辑（三平台共用） ==========
// 代理绑定与"启用"勾选的改动只落在 DOM（行高亮 + 保存按钮描边），点击各
// 平台的"保存"按钮才逐行 diff 快照后提交后端，再刷新表格。清空代理/一键
// 启用/一键禁用同样只是暂存，保存后才生效。
const EDIT_SAVE_BTN = { acc: 'accSaveBtn', key: 'ocKeysSaveBtn', wb: 'wbSaveBtn', other: 'otherKeysSaveBtn', freepi: 'freepiKeysSaveBtn' };
function markRowDirty(row, kind) {
  if (row) row.classList.add('tr-dirty');
  const btn = _(EDIT_SAVE_BTN[kind] || 'accSaveBtn');
  if (btn) btn.classList.add('dirty-hint');
}
function clearDirtyMarks(tbodyId, btnId) {
  document.querySelectorAll('#' + tbodyId + ' tr.tr-dirty').forEach(tr => tr.classList.remove('tr-dirty'));
  const btn = _(btnId);
  if (btn) btn.classList.remove('dirty-hint');
}
// stageBatchResult 批量启停（一键启用/一键禁用）的统一结果提示。
// 这类按钮只做暂存：与已保存状态一致的行不产生待保存项，被互锁/禁用跳过的行
// 也不动。没有提示时用户点完看不到任何变化，等于"按钮失灵"（2026-10-30 用户定），
// 所以无论有没有改动都要回一句：改了几行、几行本来就是这个状态、几行被锁跳过。
function stageBatchResult(staged, same, locked) {
  let msg;
  if (staged) msg = T('staged') + staged + T('row_s_click_save_to_apply');
  else if (same) msg = T('all') + same + T('row_s_are_already_in_this_state_nothing_to_stage');
  else msg = T('no_rows_to_change');
  if (locked) msg += T('sep.dot') + locked + T('row_s_skipped_locked');
  toast(msg, staged ? 'success' : 'info');
}
// 清空单行代理绑定（暂存）：主=全局时备自动跟随锁定
function stageRowBindingClear(row, kind) {
  const main = row.querySelector('.eg-input[data-eg="' + kind + '"][data-slot="main"]');
  if (!main) return false;
  if (!main.dataset.value) return false;
  main.dataset.value = '';
  main.value = egDisplayLabel('');
  egSyncBadge(main);
  egApplyMainLinkage(row, '');
  return true;
}

// 各凭据页的表格容器（键 -> tbody 选择器），一键代理按页取行。
const BIND_TBODY = Object.fromEntries(PLATFORM_SPECS.map(s => [s.key, s.tbody])); // 派生自 PLATFORM_SPECS

// 一键代理：按行序把主代理依次绑定为 [直连, 代理池第1项, 代理池第2项, ...]。
// 仅暂存——与 Enable/Disable all、Clear bindings 同一口径，必须点 Save 才落盘。
// 不碰启用/禁用状态，也不主动写备用代理（备用槽只随既有的 egApplyMainLinkage 联动规则
// 跟随主槽；需要自定义备用代理请在开启备用代理后手动改）。
// 凭据多于代理时，多余的行保持原绑定不动。
function stageProxiesByOrder(kind) {
  const tbody = BIND_TBODY[kind];
  if (!tbody) return;
  let rows = [...document.querySelectorAll(tbody + ' tr')]
    .filter(r => r.querySelector('.eg-input[data-eg="' + kind + '"][data-slot="main"]'));
  if (!rows.length) { toast(T('no_credentials_to_bind'), 'info'); return; }
  if (!proxyListCache.length) { toast(T('proxy_pool_is_empty'), 'info'); return; }
  // CN 域凭据行不参与一键代理（2026-11-26 用户定：国内凭据不参与自动化）：
  // 绑定原样保留（手动绑定）。占用保护（cnOccupied）只对有国内凭据的平台
  // 生效（2026-11-26 用户定收窄）——未声明平台把国内出口当普通出口，不受
  // 占用保护约束。
  const skippedCN = rows.filter(r => r.dataset.realm === 'cn').length;
  if (skippedCN) rows = cnRowFilter(rows);
  const cnOccupied = platformHasCN(kind) ? cnDomainOccupiedProxies() : new Set();
  // 自动分配规则：对该平台拉黑的代理不参与按序绑定（手动绑定不受限）。
  // Other 的规则按子平台存（other:<slug>），这里用当前选中的子平台取候选。
  // 手动禁用（健康表「冷却」，无到期）的代理同样不参与——后续凭据前移递补。
  const ruleKind = kind === 'other' && currentOtherSlug ? 'other:' + currentOtherSlug : kind;
  const skippedManual = proxyListCache.filter(p => proxyManuallyCooled(p)).length;
  const pool = proxyListCache.filter(p => !proxyExcludedFor(p, ruleKind) && !proxyManuallyCooled(p) && !cnOccupied.has(p));
  const seq = proxyExcludedFor(EGRESS_DIRECT, ruleKind) ? pool : [EGRESS_DIRECT].concat(pool);
  let n = 0, left = 0, cursor = 0;
  rows.forEach((row, i) => {
    // 出口分区过滤（2026-11-26 用户定）：每行按凭据域取 seq 中下一个兼容出口
    // ——保留出口（zone cn/global）不分给不兼容域的行。
    const realm = row.dataset.realm || '';
    while (cursor < seq.length && !exitZoneCompatible(seq[cursor], realm)) cursor++;
    if (cursor >= seq.length) { left++; return; }
    const main = row.querySelector('.eg-input[data-eg="' + kind + '"][data-slot="main"]');
    const v = seq[cursor];
    cursor++;
    if (main.dataset.value === v) return;
    main.dataset.value = v;
    main.value = egDisplayLabel(v, kind);
    egSyncBadge(main);
    egApplyMainLinkage(row, v);
    markRowDirty(row, kind);
    n++;
  });
  if (!n) { toast(T('already_bound_in_this_order'), 'info'); return; }
  toast(T('staged') + n + T('proxy_binding_s_click_save_to_apply') +
        (left ? T('; ') + left + T('row_s_left_unchanged_no_proxy_left') : '') +
        (skippedManual ? T('; ') + skippedManual + T('manually_disabled_proxy_s_skipped') : '') +
        (skippedCN ? T('; ') + skippedCN + T('cn_domain_account_row_s_untouched') : ''), 'success');
}

// ========== 凭据延迟重排（跨平台，弹窗选平台） ==========
// 点按钮先开确认弹窗（与导入配置同款式：文案 + 平台开关 + 全选/反选），确认后
// 把选中平台的凭据表中主槽绑定了真实代理的行（全局 ''/直连 direct 不参与），按
// 实测平均握手延迟重新分配代理：≤阈值 快代理延迟升序在前 → 无记录代理（按池
// 序）→ >阈值 慢代理（延迟升序）。阈值（秒）在按钮左侧输入框改，落盘持久化。
// 重复绑定保留（同一代理出现几次进队列几次），
// 按各表行序从上到下依次回填。重选后逐平台自动调用既有保存函数落盘。
// 注意：懒加载 —— 各平台表格仅在访问过对应页后渲染，重排前先逐类加载；
// 自动保存会连带保存所选平台各表所有未落盘的暂存改动。
const REORDER_KINDS = PLATFORM_SPECS.map(s => s.key); // 逐平台处理序（派生，平台间互不依赖）
// 弹窗平台行展示序 = REORDER_PLATFORMS（下方，菜单单一口径序），与本数组无关。
// 平台展示顺序单一口径：Cline → FreePI → OpenCode → WorkBuddy → Loomy →
// XhxWork → TraeWork → Other（2026-12-01 用户定）。排除规则卡片与批量追加
// 排除共用。2026-12-03：改为从 PLATFORM_SPECS 派生（顺序即该表顺序）。
const REORDER_PLATFORMS = PLATFORM_SPECS.map(s => ({ key: s.key, label: s.label }));
const REORDER_LOADERS = { acc: loadAccounts, key: loadOcConfig, wb: ensureWorkbuddyConsole,
                          other: loadOtherConfig, freepi: loadFreepiConfig,
                          traework: () => loadMisakanoAccounts('traework'), xhxwork: () => loadMisakanoAccounts('xhxwork'), loomy: () => loadMisakanoAccounts('loomy') };
const REORDER_SAVERS = { acc: saveAccountEdits, key: saveKeyEdits, wb: saveWorkbuddyEdits,
                         other: saveOtherKeyEdits, freepi: saveFreepiKeyEdits };
// 打开重排确认弹窗：平台行固定 6 项（与菜单同序），默认全部勾选
function openReorderDlg() {
  // 健康快照只在代理池页加载时刷新：重排可能从别的页触发，先拉最新状态，
  // 手动禁用判定才不是旧缓存（一键代理按钮同款处理）。
  refreshProxyHealthCache().then(() => {
  // 弹窗里回显本次生效的阈值：重排按它判定"健康/慢"，不回显用户无法确认
  // 改的值是否真被用上（阈值输入框在按钮左边，弹窗会盖住它）。
  const hint = _('impReorderKeepHint');
  if (hint) hint.textContent = T('keep_latency') + ' ' + (reorderKeepMs() / 1000).toFixed(1) + T('s') +
    T('slower_bindings_are_refilled');
  const grid = _('impReorderRows');
  grid.style.display = 'grid';
  grid.style.gridTemplateColumns = 'repeat(2, minmax(0,1fr))';
  grid.style.gridTemplateRows = 'repeat(' + Math.ceil(REORDER_PLATFORMS.length / 2) + ', auto)';
  grid.style.gridAutoFlow = 'column';
  grid.style.gap = '10px 18px';
  grid.innerHTML = REORDER_PLATFORMS.map(r =>
    '<label class="imp-keep-row"><span>' + esc(r.label) + '</span><span class="imp-tgl"><input type="checkbox" data-keep="' + r.key + '" checked><i></i></span></label>'
  ).join('');
  _('impReorderDialog').showModal();
  });
}
function closeReorderDlg() { _('impReorderDialog').close(); }
function confirmReorder() {
  const kinds = [..._('impReorderRows').querySelectorAll('input[type=checkbox][data-keep]')]
    .filter(cb => cb.checked).map(cb => cb.getAttribute('data-keep'));
  _('impReorderDialog').close();
  if (!kinds.length) { toast(T('no_platform_selected'), 'info'); return; }
  reorderByLatency(kinds);
}
// 延迟数值（毫秒）：无记录返回 0。
// ===== 延迟重排阈值（保持不变的代理延迟上限，秒 → 毫秒）=====
// 平均握手延迟 ≤ 阈值的代理视为健康：保持现绑定、不参与重排。阈值在代理池页
// 的输入框里改（落盘 proxy-config.json 的 reorderKeepSec，后端默认 8s）。
// reorderKeepMs 读输入框（秒→毫秒），缺框或非法值回落 8000ms 与后端默认一致；
// reorderKeepSecCfg 是服务端最近一次生效值，用于非法输入时回填。
let reorderKeepSecCfg = 8;
function reorderKeepMs() {
  const el = _('ppReorderKeepSec');
  const v = el ? Number(el.value) : NaN;
  return isFinite(v) && v >= 0 ? Math.round(v * 1000) : 8000;
}
function syncReorderKeepSecInput() {
  const el = _('ppReorderKeepSec');
  // 正在输入时别回写（onchange 落盘失败回填另说——那里失焦后才触发）
  if (!el || document.activeElement === el) return;
  const n = Number(reorderKeepSecCfg);
  el.value = (isFinite(n) && n > 0 ? n : 8).toFixed(1);
}
// saveReorderKeepSec 阈值即时落盘：它只影响重排行为，不进排除规则的暂存态，
// 改完（失焦/回车）就写盘，不必等「保存代理排除规则」。
async function saveReorderKeepSec(v) {
  const n = Number(v);
  if (!isFinite(n) || n < 0 || n > 600) {
    toast(T('keep_threshold_must_be_between_0_and_600_seconds'), 'error');
    syncReorderKeepSecInput();
    return;
  }
  try {
    await api('POST', '/opencode/config/update', { reorderKeepSec: n });
    reorderKeepSecCfg = n;
    toast(T('saved'), 'success');
  } catch (e) {
    toast(T('save_failed') + e.message, 'error');
    syncReorderKeepSecInput();
  }
}
// saveReorderCron 定时重排 cron（2026-11-26 用户定）：onchange 即存，空串 =
// 关闭定时。后端校验 5 字段分钟级表达式。
async function saveReorderCron(v) {
  try {
    await api('POST', '/opencode/config/update', { proxyReorderCron: v.trim() });
    toast(T('saved'), 'success');
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}
function proxyHsMsForReorder(v) {
  const r = proxyHealthByProxy[proxyHealthKey(v)];
  return Math.round(Number(r && r.avgHsMs) || 0);
}
function proxyPoolIdxForReorder(v) {
  const i = proxyListCache.indexOf(v);
  return i >= 0 ? i : Number.MAX_SAFE_INTEGER;
}
// 重排队列（三段式，行序从上到下依次取用）：
//   ① 已绑定的 ≤阈值 快代理（延迟升序，重复绑定保留多份）
//   ② 无记录代理——已绑定的无记录 + **池内未绑定的无记录代理**（合并后按池序；
//      不在池内的失效绑定排同段末尾）
//   ③ 已绑定的 >阈值 慢代理（延迟升序，重复绑定保留多份）
// 无记录段纳入池内未绑定代理，是让"无数据"节点排到慢节点之上、优先被启用的关键
//（否则从未绑定过的无记录代理永远不进队列，慢节点原位保留）。
// ===== 代理排除规则（原「自动分配规则」；平台级代理黑名单 + 每代理绑定上限）=====
// 数据源 /opencode/config 的 proxyExclusions（池条目 -> [kind...]）与
// proxyBindCaps（kind -> 上限，0/缺 = 不限），代理池页编辑。只约束一键代理
// 与延迟重排两条自动分配路径；手动绑定、配置导入与运行时路由不受影响。
let proxyExclusions = {};
// 全局排除（2026-11-24）：显式全局集（proxyExclusionsAll），对所有现有与未来
// 平台的自动分配（一键代理/延迟重排）一律排除；手动绑定不受限；不含直连。
// 顶部全局排除框的暂存集是 ppBulkSel（与 ppRulesCache 同生命周期）。
let proxyExclusionsAll = [];
let proxyBindCaps = {};
const PROXY_RULE_DIRECT_KEY = '__direct__';   // 直连在排除表里的哨兵键（与后端 proxyRuleDirectKey 一致）
// 直连不是池条目，映射到哨兵键后查同一张排除表；池条目另查全局集。
// 排除表/全局集键为备注名（2026-11-26 用户定主键）：查 RuleKeyOf 精确键，
// 存量 URL 键按别名等价兜底。
const ruleMapHas = (map, v, kind) => {
  const key = ppAliasOf(v) || v;
  if ((map[key] || []).indexOf(kind) >= 0) return true;
  for (const k in map) {
    if (k !== key && k.indexOf('#') >= 0 && ppAliasOf(k) === key && (map[k] || []).indexOf(kind) >= 0) return true;
  }
  return false;
};
const proxyExclusionsAllHas = v => {
  const key = ppAliasOf(v) || v;
  return proxyExclusionsAll.some(x => x === key || (x.indexOf('#') >= 0 && ppAliasOf(x) === key));
};
const proxyExcludedFor = (v, kind) => (v !== EGRESS_DIRECT && proxyExclusionsAllHas(v)) ||
  ruleMapHas(proxyExclusions, v === EGRESS_DIRECT ? PROXY_RULE_DIRECT_KEY : v, kind);
const proxyCapFor = kind => Math.max(0, Number(proxyBindCaps[kind]) || 0);
// 延迟档位：0=≤阈值 快 1=无记录 2=>阈值 慢（阈值见 reorderKeepMs，面板可调）。
const proxyTierFor = v => { const ms = proxyHsMsForReorder(v); return ms > reorderKeepMs() ? 2 : (ms > 0 ? 0 : 1); };

// proxyManuallyCooled 手动禁用判定（2026-11-04 用户定）：代理池健康表点「冷却」
// 产生的无到期冷却 = 手动禁用，两条自动分配路径（一键代理/延迟重排）一律排除；
// 真实请求失败触发的自动冷却（有到期时间）不影响自动分配，照旧逻辑。
// 数据源 = 最近一次 /opencode/config 快照（loadProxyPool 刷新）；r.cooling 且
// coolingUntil 为空串是后端手动标记的固定形态（proxyCooldownStatus 空串=手动）。
// 本地留存行缺 cooling 字段时视为未禁用——不猜。
const proxyManuallyCooled = v => {
  const r = proxyHealthByProxy[proxyHealthKey(v)];
  return !!r && r.cooling === true && !r.coolingUntil;
};

// CN 域账号批量操作保护（2026-11-07 用户定；2026-11-08 收窄生效范围）：
// wb cn 行不参与一键代理与延迟重排（绑定原样保留），其占用的主代理是专属
// 出口、不得再分给同平台其他凭据。cnDomainOccupiedProxies 跨表扫描各表的
// CN 行当前主槽占用（直连不算占用）。占用保护只在带域语义的平台自身的批量
// 操作里生效（调用方判定 kind）：cline/opencode 等没有 CN 域语义的平台一键
// 代理/重排不受此约束，CN 账号占用的代理照常进它们的分配序列。
// 行识别靠渲染时写入的 tr data-realm（wb 由账号 realm）。
function cnDomainOccupiedProxies() {
  const occ = new Set();
  ['#wbAccountsBody', '#otherKeysBody', '#traeworkAccountsBody', '#xhxworkAccountsBody', '#loomyAccountsBody'].forEach(sel => {
    document.querySelectorAll(sel + ' tr[data-realm="cn"]').forEach(r => {
      const m = r.querySelector('.eg-input[data-slot="main"]');
      const v = m ? m.dataset.value : '';
      if (v && v !== EGRESS_DIRECT) occ.add(v);
    });
  });
  return occ;
}
const cnRowFilter = rows => rows.filter(r => r.dataset.realm !== 'cn');
// platformHasCN 平台是否声明了国内域（占用保护生效判定，2026-11-26 用户定
// 收窄：只在有国内凭据的平台上生效）。kind = 排除规则口径。
function platformHasCN(kind) {
  const has = k => zoneRealms.indexOf(k) >= 0;
  if (kind === 'acc' || kind === 'key' || kind === 'freepi') return has(kind);
  if (kind === 'wb') return has('wb:cn');
  if (kind === 'traework') return has('traework:cn') || has('trae:cn');
  if (kind === 'trae') return has('traework:cn') || has('trae:cn') || has('cn');
  if (kind === 'loomy' || kind === 'xhxwork') return has(kind);
  if (kind === 'other') return !!currentOtherSlug && has('other:' + currentOtherSlug);
  if (kind && kind.indexOf('other:') === 0) return has(kind);
  return false;
}
// 一键代理前拉一次最新代理池状态：健康快照只在代理池页加载时刷新，
// 凭据页点按钮时缓存可能是旧的，误判会绕过手动禁用。
async function refreshProxyHealthCache() {
  try {
    const c = (await api('GET', '/opencode/config')).data;
    syncProxyHealthCache((c.runtime || {}).proxyHealth);
  } catch (e) { /* 拉不到就按现有缓存判定 */ }
}

// 冻结-供给-修复回填（取代旧的三段式全量重排 —— 那会把快代理之间也互相洗牌）：
//   冻结段：绑定健康（快代理、未拉黑、未超上限）的行原样不动，绑定关系趋稳；
//   修复段：慢 / 无记录 / 被拉黑 / 超上限的行，从剩余供给按 快→无记录→慢 取最优：
//     · 被拉黑或超上限的行必须挪（哪怕只能拿到慢代理）；
//     · 其余行只在候选严格优于现状时才换 —— 慢不动慢、无记录不动无记录，
//       没有更优供给时保持原绑定，重排 diff 最小。
// 供给容量 = 上限 − 冻结占用 − 保留占用；被拉黑代理不进供给。每代理占用超过
// 上限的部分（第 cap+1 处起）按行序判为超限进入修复段。
// 手动禁用（健康表「冷却」，2026-11-04 用户定）与拉黑同口径：不进供给，绑在
// 其上的行强制挪走（forced），哪怕只能拿到慢代理——重排后无凭据留在手动禁用
// 出口上。自动冷却（有到期时间）不影响重排，照旧逻辑。
// 返回实际改动行数。
function applyReorderRules(kind, parts) {
  const cap = proxyCapFor(kind);
  // 阈值本轮重排内固定：一次重排中途读输入框不会漂移（改值只影响下一次）
  const keepMs = reorderKeepMs();
  const inPool = v => proxyListCache.indexOf(v) >= 0;
  // 供给偏好序：池内未被拉黑且未手动禁用的代理，快（延迟升序）→ 无记录（池序）→ 慢（延迟升序）
  // CN 域凭据占用的代理不进供给（2026-11-07 用户定）：专属出口不得被重排
  // 分给其他凭据。占用保护只在有国内凭据的平台上生效（2026-11-26 用户定
  // 收窄）——未声明平台把国内出口当普通出口，不受约束。
  const cnOccupied = platformHasCN(kind) ? cnDomainOccupiedProxies() : new Set();
  const pref = proxyListCache.filter(p => !proxyExcludedFor(p, kind) && !proxyManuallyCooled(p) && !cnOccupied.has(p)).sort((a, b) => {
    const ta = proxyTierFor(a), tb = proxyTierFor(b);
    if (ta !== tb) return ta - tb;
    return ta === 1 ? proxyPoolIdxForReorder(a) - proxyPoolIdxForReorder(b)
                    : proxyHsMsForReorder(a) - proxyHsMsForReorder(b);
  });
  const cnt = {};          // 每代理已占用量（冻结 + 保留）
  const repair = [];
  const seen = {};
  parts.forEach(m => {
    const v = m.dataset.value;
    const ms = proxyHsMsForReorder(v);
    seen[v] = (seen[v] || 0) + 1;
    const overCap = cap > 0 && seen[v] > cap;
    const forced = proxyExcludedFor(v, kind) || overCap || proxyManuallyCooled(v);
    const bad = forced || ms > keepMs || ms <= 0;
    if (bad) repair.push({ m: m, v: v, forced: forced });
    else cnt[v] = (cnt[v] || 0) + 1;
  });
  const capLeft = p => cap > 0 ? cap - (cnt[p] || 0) : Infinity;
  // 修复顺序：强制挪的优先（只能拿别人挑剩的），其余按行序
  repair.sort((a, b) => (b.forced ? 1 : 0) - (a.forced ? 1 : 0));
  let n = 0, stuck = 0;
  for (const r of repair) {
    // 出口分区过滤（2026-11-26 用户定）：候选按行凭据域过滤——保留出口不进
    // 不兼容域行的候选。存量不合规绑定不强制挪（避免重排大洗牌）。
    const realm = (r.m.closest('tr') || { dataset: {} }).dataset.realm || '';
    let best = null;
    for (const p of pref) {
      if (p === r.v) continue;            // 候选 = 现状没有意义
      if (!exitZoneCompatible(p, realm)) continue;
      if (capLeft(p) > 0) { best = p; break; }
    }
    // 非强制行：没有候选或候选不严格更优 → 原样保留（保留也占容量）
    if (!best || (!r.forced && proxyTierFor(best) >= proxyTierFor(r.v))) {
      if (inPool(r.v)) cnt[r.v] = (cnt[r.v] || 0) + 1;
      if (!best) stuck++;
      continue;
    }
    cnt[best] = (cnt[best] || 0) + 1;
    if (best !== r.v) {
      r.m.dataset.value = best;
      r.m.value = egDisplayLabel(best, kind);
      egSyncBadge(r.m);
      egApplyMainLinkage(r.m.closest('tr'), best);
      markRowDirty(r.m.closest('tr'), kind);
      n++;
    }
  }
  if (stuck) toast(T('proxy_exclusion_rules') + stuck +
    T('row_s_left_unchanged_every_allowed_proxy_is_excl'), 'warning', 6000);
  return n;
}
function collectReorderParts(kind) {
  const tbody = BIND_TBODY[kind];
  if (!tbody) return [];
  // CN 域账号行不参与延迟重排（2026-11-07 用户定）：它们不出现在 parts 里，
  // applyReorderRules 的冻结语义天然保留其原绑定；其占用代理由调用方
  // （applyReorderRules 的供给过滤）从候选剔除。
  // 声明 cn 的凭据行不参与重排（2026-11-26 用户定：cn 绑定多为手动精选，
  // 定时重排不碰；zone 过滤兜底保证不被挪出保留出口）。
  // 直连被该平台排除时，绑直连的行也进入修复段（强制挪到可用代理）；
  // 未排除时直连/全局照旧完全不参与重排（保持既有口径）。
  const directIn = proxyExcludedFor(EGRESS_DIRECT, kind);
  return [...document.querySelectorAll(tbody + ' tr')]
    .filter(r => r.dataset.realm !== 'cn')
    .map(r => r.querySelector('.eg-input[data-eg="' + kind + '"][data-slot="main"]'))
    .filter(Boolean)
    .filter(m => m.dataset.value && (m.dataset.value !== EGRESS_DIRECT || directIn));
}
// testAllCredentialPlatforms 全量测试（代理池页「全量测试」，2026-10-30 用户定）：
// 等价于依次在 8 个平台的凭据列表上各点一次「批量测试」。两个必须处理的点：
//   - 批量测试依赖各平台**列表渲染时**写入的快照（accSnapshot/keySnapshot …），
//     停在代理池页时其它平台的列表从没渲染过，所以先拉齐 8 个平台的数据；
//   - Other 页一屏只渲染一个子平台，沿用 reorderOtherAll 的手法逐个切换、
//     渲染、跑测试，跑完恢复用户原本选中的子平台。
// 串行执行（每个批量测试内部本身也串行），避免同时打爆多个上游。
// 可路由性过滤在各平台 batchTestX 内逐凭据判定（2026-11-02 用户定）：没有
// 独立的"平台级跳过"——反代（路由）开关关 = 请求到不了该凭据 = 不测；平台内
// 一个可路由凭据都不剩时整平台自然跳过（batchTestX 返回 tested=0）。
async function testAllCredentialPlatforms() {
  const btn = _('ppTestAllBtn');
  const label = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  const failed = [];
  const skipped = [];      // 无可路由凭据
  const banned = [];       // 网关设置里封禁的平台（不对外提供服务）
  const safe = p => Promise.resolve(p).catch(() => {});
  try {
    // 全量测试依赖各平台列表渲染时写入的快照（accSnapshot/keySnapshot/
    // wbSnapshot/mkSnapshot/otherKeySnapshot/freepiKeySnapshot）。停在代理池页
    // 时这些列表可能从没渲染过，必须先拉齐——否则 batchTestX 看到空快照会
    // 直接判「无可路由凭据」，整平台静默跳过（2026-12-02 修复）。
    await Promise.all([
      safe(loadAccounts()),
      safe(loadOcConfig()),
      safe(loadWorkbuddyAccounts()),
      safe(loadMisakanoAccounts('traework')),
      safe(loadMisakanoAccounts('xhxwork')),
      safe(loadMisakanoAccounts('loomy')),
      safe(loadOtherConfig()),
      safe(loadFreepiConfig()),
    ]);
    const steps = [
      ['Cline', batchTestAccounts],
      ['OpenCode', batchTestKeys],
      ['WorkBuddy', batchTestWorkbuddyAccounts],
      ['TraeWork', () => batchTestMisakanoAccounts('traework')],
      ['xhxwork', () => batchTestMisakanoAccounts('xhxwork')],
      ['loomy', () => batchTestMisakanoAccounts('loomy')],
    ];
    const others = (otherConfig && otherConfig.platforms) || [];
    const hasFreepi = !!_('freepiKeysBody');
    const total = steps.length + others.length + (hasFreepi ? 1 : 0);
    let done = 0;
    const tick = name => { if (btn) btn.innerHTML = '<span class="loading"></span>' + name + ' ' + (done + 1) + '/' + total; };
    for (const st of steps) {
      tick(st[0]);
      try {
        const r = await st[1]();
        if (r && r.tested === 0) (r.banned ? banned.push(st[0]) : skipped.push(st[0]));
      } catch (e) { failed.push(st[0]); }
      done++;
    }
    // Other 逐个子平台（与 reorderOtherAll 同手法）
    const prevSlug = currentOtherSlug;
    for (const p of others) {
      currentOtherSlug = p.slug;
      const sel = _('otherPlatformSelect');
      if (sel) sel.value = p.slug;
      renderOtherKeys(p.keyStates || []);
      tick('Other');
      try {
        const r = await batchTestOtherKeys();
        if (r && r.tested === 0) (r.banned ? banned.push('other:' + p.slug) : skipped.push('other:' + p.slug));
      } catch (e) { failed.push('other:' + p.slug); }
      done++;
    }
    currentOtherSlug = prevSlug;
    const sel = _('otherPlatformSelect');
    if (sel) sel.value = prevSlug;
    await safe(loadOtherConfig());
    // FreePI（单平台 key 池）
    if (_('freepiKeysBody')) {
      await safe(loadFreepiConfig());
      tick('FreePI');
      try {
        const r = await batchTestFreepiKeys();
        if (r && r.tested === 0) (r.banned ? banned.push('FreePI') : skipped.push('FreePI'));
      } catch (e) { failed.push('FreePI'); }
      done++;
    }
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = label; }
  }
  let msg = failed.length ? T('all_platform_test_finished_with_errors') + failed.join(', ')
    : T('all_platform_test_finished');
  if (skipped.length) msg += T('skipped_no_routable_credentials') + skipped.join(', ');
  if (banned.length) msg += T('skipped_gateway_banned') + banned.join(', ');
  toast(msg, failed.length ? 'warning' : 'success', 8000);
}
// Other 子平台逐个重排：Other 页一屏只渲染一个子平台的 keys（currentOtherSlug
// 选择器），saveOtherKeyEdits 也只按 slug 保存当前子平台 —— 必须逐个切换、
// 渲染、重排、保存，最后恢复用户原本选中的子平台。
async function reorderOtherAll() {
  const prevSlug = currentOtherSlug;
  const slugs = (otherConfig.platforms || []).map(p => p.slug);
  let total = 0;
  const failed = [];
  for (const slug of slugs) {
    currentOtherSlug = slug;
    _('otherPlatformSelect').value = slug;
    const p = (otherConfig.platforms || []).find(x => x.slug === slug);
    if (!p) continue;
    renderOtherKeys(p.keyStates || []);
    const parts = collectReorderParts('other');
    if (parts.length >= 2) total += applyReorderRules('other:' + slug, parts);
    try { await saveOtherKeyEdits(); } catch (e) { failed.push(slug); }
  }
  currentOtherSlug = prevSlug;
  _('otherPlatformSelect').value = prevSlug;
  await loadOtherConfig();
  return { total: total, failed: failed };
}
async function reorderByLatency(kinds) {
  const list = (kinds && kinds.length) ? REORDER_KINDS.filter(k => kinds.indexOf(k) >= 0) : REORDER_KINDS;
  if (!list.length) return;
  // 1. 懒加载兜底：逐类加载表格（失败的类跳过，最后汇总提示）
  const failedLoads = [];
  for (const k of list) {
    try { await REORDER_LOADERS[k](); } catch (e) { failedLoads.push(k); }
  }
  // 2. 每类表内独立重排；other 例外 —— 逐子平台处理（见 reorderOtherAll）
  let total = 0;
  const failedSaves = [];
  for (const kind of list) {
    if (failedLoads.indexOf(kind) >= 0) continue;
    if (kind === 'other') {
      const r = await reorderOtherAll();
      total += r.total;
      if (r.failed.length) failedSaves.push('other(' + r.failed.join('/') + ')');
      continue;
    }
    const parts = collectReorderParts(kind);
    // 单行也进重排（2026-11-04 用户定）：绑在手动禁用/拉黑/超限代理上的单行
    // 同样需要从池里换绑——"无从重排"只对洗牌语义成立，对强制修复不成立。
    // applyReorderRules 对单行有完整语义（冻结段保留、修复段换绑），不会乱洗。
    if (!parts.length) continue;
    total += applyReorderRules(kind, parts);
  }
  // 3. 逐平台自动保存（other 已在步骤 2 内随子平台保存；其余各保存函数自带
  // diff 快照，仅提交真正变动的行）
  for (const k of list) {
    if (failedLoads.indexOf(k) >= 0 || k === 'other') continue;
    try { await REORDER_SAVERS[k](); } catch (e) { failedSaves.push(k); }
  }
  if (failedLoads.length || failedSaves.length) {
    toast(T('latency_reorder_finished_with_errors_loads_faile') + failedLoads.join(',') +
          T('saves_failed') + failedSaves.join(','), 'error');
    return;
  }
  if (!total) { toast(T('already_bound_in_this_order'), 'info'); return; }
  toast(T('saved'), 'success');
}

let accSnapshot = {};
function stageAllAccountsPool(enabled) {
  let staged = 0, same = 0;
  document.querySelectorAll('#accountTableBody input[data-pool-enabled]').forEach(cb => {
    const snap = accSnapshot[cb.dataset.poolEnabled];
    if (snap && snap.enabled === enabled) { same++; return; } // 与已保存状态一致，不产生待保存项
    cb.checked = enabled;
    markRowDirty(cb.closest('tr'), 'acc');
    staged++;
  });
  stageBatchResult(staged, same, 0);
}
function stageClearAccountProxies() {
  document.querySelectorAll('#accountTableBody tr').forEach(row => {
    const main = row.querySelector('.eg-input[data-eg="acc"][data-slot="main"]');
    if (!main) return;
    let dirty = stageRowBindingClear(row, 'acc');
    const cb = row.querySelector('input[data-pool-enabled]');
    if (cb && cb.checked) { cb.checked = false; dirty = true; }
    if (dirty) markRowDirty(row, 'acc');
  });
}
async function saveAccountEdits() {
  const rows = [...document.querySelectorAll('#accountTableBody tr')].filter(r => r.querySelector('.eg-input'));
  let changed = 0, failed = 0;
  for (const row of rows) {
    const mainInput = row.querySelector('.eg-input[data-eg="acc"][data-slot="main"]');
    const id = mainInput.dataset.egid;
    const main = mainInput.dataset.value || '';
    const cb = row.querySelector('input[data-pool-enabled]');
    const snap = accSnapshot[id] || { main: '', backup: '', enabled: true };
    // 备下拉未渲染（备用代理开关关闭）时沿用快照值：不产生假 diff；主槽变化
    // 触发的 POST 里备值也会被后端 resolveBackupSlot 的保留语义兜住。
    const backup = row.querySelector('.eg-input[data-eg="acc"][data-slot="backup"]')?.dataset.value ?? snap.backup;
    try {
      if (main !== snap.main || backup !== snap.backup) {
        await api('POST', '/accounts/proxy', { accountId: id, main: main, backup: backup });
      }
      if (cb && cb.checked !== snap.enabled) {
        await api('POST', '/accounts/pool/enabled', { accountId: id, poolEnabled: cb.checked });
      }
      if (main !== snap.main || backup !== snap.backup || (cb && cb.checked !== snap.enabled)) changed++;
      row.classList.remove('tr-dirty');
    } catch (e) { failed++; }
  }
  clearDirtyMarks('accountTableBody', 'accSaveBtn');
  if (failed) toast(T('save_failed_for') + failed + T('account_s'), 'error');
  else if (!changed) toast(T('no_changes_to_save'), 'info');
  else toast(T('saved'), 'success');
  loadAccounts(); loadStats();
}

// 复位：丢弃全部暂存修改，按上次保存的状态重绘表格
function resetAccountEdits() {
  clearDirtyMarks('accountTableBody', 'accSaveBtn');
  loadAccounts();
}

// ========== 添加凭据弹窗（2026-11-20 与 opencode 同口径：每行 凭据-----昵称，
// 类型智能识别——sk_ 前缀 = 静态 key，否则 = OAuth refreshToken） ==========
function openAccAddDialog() {
  _('accAddInput').value = '';
  _('accAddDialog').showModal();
}
function closeAccAddDialog() { _('accAddDialog').close(); }
async function accAddFromDialog() {
  const lines = _('accAddInput').value.split('\n').map(s => s.trim()).filter(Boolean);
  if (!lines.length) { toast(T('enter_at_least_one_key'), 'error'); return; }
  const items = lines.map(l => {
    let cred = l, nick = '';
    const i = l.indexOf('-----');
    if (i > 0) { cred = l.slice(0, i); nick = l.slice(i + 5).trim(); }
    return { cred, nick };
  });
  const btn = _('accAddSubmit');
  btn.disabled = true;
  let added = 0, failed = 0, lastErr = '';
  try {
    for (const it of items) {
      try {
        await api('POST', '/accounts/add', { credential: it.cred, nickname: it.nick || undefined });
        added++;
      } catch (e) { failed++; lastErr = e.message; }
    }
    if (added) toast(T('account_added') + added + ' / ' + items.length, 'success');
    if (failed) toast(T('add_failed') + lastErr, 'error');
    closeAccAddDialog();
    loadAccounts(); loadStats();
  } finally {
    btn.disabled = false;
  }
}

// 批量测试：等价于对每个账号点一次 Test（真实探测，成功即复位冷却）。
// 逐个串行执行避免打爆上游；按钮上显示进度，结束后汇总一条 toast。
async function batchTestAccounts() {
  const btn = _('accTestBtn');
  // 网关设置里封禁的平台不对外提供服务——批量测试跑在最外层，只测
  // 当前网关对外提供的服务（2026-11-02 用户定）：封禁平台整平台跳过。
  await fetchPlatformBans();
  if (platformBans.has('cline')) {
    toast(T('platform_is_banned_in_gateway_settings_test_skip'), 'info');
    return { tested: 0, skipped: 0, banned: true };
  }
  // 2026-11-02 用户定：只测**能路由**的凭据——反代开关（Pool）关闭的账号
  // 请求到不了，跳过不测。平台内一个可路由凭据都不剩 = 整平台自然跳过。
  const all = Object.keys(accSnapshot);
  const ids = all.filter(id => accSnapshot[id] && accSnapshot[id].enabled !== false);
  const skipped = all.length - ids.length;
  if (!ids.length) {
    if (all.length) toast(T('no_routable_credentials'), 'info');
    else toast(T('no_accounts_to_test'), 'info');
    return { tested: 0, skipped };
  }
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  let ok = 0, cool = 0, err = 0;
  try {
    for (let i = 0; i < ids.length; i++) {
      if (btn) btn.innerHTML = '<span class="loading"></span>' + (i + 1) + '/' + ids.length;
      try {
        const d = await api('POST', '/accounts/test', { accountId: ids[i] });
        const r = d.data || {};
        if (r.status === 'active') ok++;
        else if (r.status === 'cooldown') cool++;
        else err++;
      } catch (e) { err++; }
    }
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
  toast(T('batch_test_done') + ids.length + T('tested') + ok + T('ok') +
    (cool ? T(', ') + cool + T('cooling_1') : '') + (err ? T(', ') + err + T('error_1') : '') +
    (skipped ? T(', ') + skipped + T('skipped_unroutable') : ''),
    err ? 'warning' : 'success', 6000);
  loadAccounts(); loadStats();
  return { tested: ids.length, skipped };
}

function stageClearZenKeyProxies() {
  if (!confirm(T('clear_proxy_bindings_on_all_keys_and_disable_rou'))) return;
  document.querySelectorAll('#ocKeysBody tr').forEach(row => {
    const main = row.querySelector('.eg-input[data-eg="key"][data-slot="main"]');
    if (!main) return;
    let dirty = stageRowBindingClear(row, 'key');
    const cb = row.querySelector('input[data-zr]');
    if (cb && cb.checked) { cb.checked = false; dirty = true; }
    if (dirty) markRowDirty(row, 'key');
  });
}


// ========== 出口绑定联想下拉（combobox） ==========
// 选项固定为 全局 / 直连，其后是代理池按输入联想。联想阈值：有效字符 ≥3
//（中日韩字符按 1.5 计，即 2 个汉字触发）。value 语义：'' = 全局（默认，
// 隔离模式下沿用全局规则）；'direct' = 强制直连；代理 URL = 绑定出口。
const EGRESS_DIRECT = 'direct';
// 代理展示名：优先别名（URL 的 #fragment 随行持久化），无别名时打码凭据段。
// 绑定下拉、冷却状态等只显示别名，不暴露完整地址。
function egLabel(v) {
  if (!v) return T('global');
  if (v === EGRESS_DIRECT) return T('direct');
  try {
    const h = new URL(v).hash;
    if (h && h.length > 1) return decodeURIComponent(h.slice(1));
  } catch (e) { /* 非 URL 形态，回退打码 */ }
  return maskProxyLabel(v);
}
// egShortLabel 备注名过长时中间缩略、保留首尾（2026-11-02 用户定）：
// eg-input 固定 170px 宽，长备注名选中后被硬截断，只剩前半段看不出节点是谁。
// 宽度按半角字符当量计（CJK/全角按 2），超出 budget 时取头部约 60%、尾部
// 约 25%，中间以 … 代替。health 表 / 下拉菜单等宽裕处仍显示全名，不受影响。
function egShortLabel(label, budget) {
  const w = ch => ch.charCodeAt(0) > 0x2e7f ? 2 : 1;
  let total = 0;
  for (const ch of label) total += w(ch);
  if (total <= budget) return label;
  const chars = [...label];
  const headBudget = Math.ceil(budget * 0.6);
  const tailBudget = Math.floor(budget * 0.25);
  let head = 0, acc = 0;
  while (head < chars.length && acc + w(chars[head]) <= headBudget) { acc += w(chars[head]); head++; }
  let tailStart = chars.length; acc = 0;
  while (tailStart > head && acc + w(chars[tailStart - 1]) <= tailBudget) { acc += w(chars[tailStart - 1]); tailStart--; }
  return chars.slice(0, head).join('') + '…' + chars.slice(tailStart).join('');
}
// eg-input 显示预算（半角当量），按右侧徽章遮挡分档：输入框固定 170px 宽 /
// 12px 字号，无徽章约 22 个半角字符；仅在线率徽章时 padding-right:52px，
// 可见区约 15 字符；在线率+握手双徽章时 padding-right:96px，可见区仅约
// 9 字符——预算若不随徽章收窄，中间缩略串的头尾都会被徽章盖住，视觉上
// 仍是尾部硬截断（2026-11-03 用户反馈「缩略没生效」的根因）。
const EG_LABEL_BUDGET = 22;
const EG_LABEL_BUDGET_BADGE = 15;
const EG_LABEL_BUDGET_HS = 9;
// egBudgetFor 按该绑定值实际会显示的徽章算预算（徽章只在聚焦时被 CSS 隐藏，
// padding 恒在，按常驻遮挡算）。
function egBudgetFor(value, kind) {
  const html = egBadgeHTML(value || '', kind);
  if (html.indexOf('eg-badge hs') >= 0) return EG_LABEL_BUDGET_HS;
  if (html) return EG_LABEL_BUDGET_BADGE;
  return EG_LABEL_BUDGET;
}
// egDisplayLabel 绑定输入框的显示值：egLabel + 超长中间缩略（kind 缺省按
// 无徽章预算——空值/全局/直连本就无徽章）。
function egDisplayLabel(v, kind) { return egShortLabel(egLabel(v), egBudgetFor(v, kind)); }
// egSearchText 代理的搜索匹配域(小写):别名 + 去协议前缀的原始串(host:port#alias)。
// 协议前缀(socks5:// 等)不含检索信息,纳进来会让 "e" 这类单字符命中全池——
// 四个搜索点(绑定联想框/排除卡片/卡片 Enter/批量追加)统一走本函数。
function egSearchText(p) {
  return (egLabel(p) + ' ' + p.replace(/^[a-z0-9]+:\/\//i, '')).toLowerCase();
}
// egBadgeHTML 代理值的闭合徽标 HTML：在线率 + 平均握手延迟，与下拉菜单项的
// eg-rate 同源（proxyHealthByProxy 缓存、同一套五档配色）。全局/直连或两个
// 指标都无样本时返回空串（不占位）。槽位恒定：在线率固定最右（right:6px），
// 握手延迟（.hs）恒定 right:46px——只有延迟时在线率位置空着，延迟不右移。
function egBadgeHTML(value, kind) {
  if (!value || value === EGRESS_DIRECT) return '';
  const rate = proxyRecentRate(value, kind);
  const hs = proxyRecentHs(value);
  if (!rate && !hs) return '';
  const pcTitle = (rate && rate.platformCooling)
    ? ' title="' + esc(rate.platformCooling.map(c => T('platform_cooldown') + ': ' + c.kind + ' · ' + fmtWhen(c.until)).join('\n')) + '"' : '';
  return (rate ? '<span class="eg-badge t-' + rate.tier + (rate.text.length > 3 ? ' w3' : '') + '"' + pcTitle + '>' + esc(rate.text) + '</span>' : '') +
    (hs ? '<span class="eg-badge hs w3 t-' + hs.tier + '">' + esc(hs.text) + '</span>' : '');
}
// egSyncBadge 按当前 dataset.value 重绘右侧在线率/握手延迟徽标（选中/失焦/
// 联动后调用）。双指标皆无或全局/直连时移除徽标并收回右侧留白。
function egSyncBadge(input) {
  const wrap = input.closest ? input.closest('.eg-wrap') : null;
  if (!wrap) return;
  const old = wrap.querySelectorAll('.eg-badge');
  old.forEach(el => el.remove());
  const html = egBadgeHTML(input.dataset.value || '', input.dataset.eg || '');
  wrap.classList.toggle('has-badge', !!html);
  wrap.classList.toggle('has-hs', html.indexOf('eg-badge hs') >= 0);
  if (html) wrap.insertAdjacentHTML('beforeend', html);
}
function egComboHTML(kind, id, slot, value, title, disabled) {
  // 只读态的原因决定提示文案：备用代理开关关闭 ≠ 主槽是全局/直连
  const t = disabled
    ? T(slot === 'backup' && !backupProxyOn ? 'Backup proxies are disabled — follows the main slot' : 'Follows the main slot')
    : title;
  // 显示值与全名：备注名过长时输入框里中间缩略，完整备注名追加进 title
  //（hover 可见），缩略不丢信息。
  const full = egLabel(value || '');
  const badge = egBadgeHTML(value || '', kind);
  const disp = egShortLabel(full, egBudgetFor(value || '', kind));
  const t2 = disp !== full ? t + '\n' + full : t;
  // 在线率徽标：选中后仍显示该节点的最近在线率与平均握手延迟，聚焦输入时由 CSS 隐藏
  return '<span class="eg-wrap' + (badge ? ' has-badge' : '') + (badge.indexOf('eg-badge hs') >= 0 ? ' has-hs' : '') + '">' +
    '<input type="text" class="eg-input" data-eg="' + kind + '" data-egid="' + esc(id) + '" data-slot="' + slot + '" data-value="' + esc(value || '') + '" value="' + esc(disp) + '" title="' + esc(t2) + '"' + (disabled ? ' disabled' : '') + ' autocomplete="off" spellcheck="false">' +
    badge +
    '</span>';
}
// 主槽位联动：主 = 全局/直连 时备自动跟随相同值并只读；主 = 代理时备解锁。
// 备用代理开关关闭时备用槽无条件只读并跟随主槽 —— 关闭态下备用槽不参与出口选择，
// 留着可编辑只会让用户以为绑定生效了。
// 被锁定期间备的旧值会被跟随值覆盖（解锁后备回到"全局"，可重新选择）。
function egApplyMainLinkage(row, mainValue) {
  const backup = row ? row.querySelector('.eg-input[data-slot="backup"]') : null;
  if (!backup) return;
  if (!backupProxyOn || mainValue === '' || mainValue === EGRESS_DIRECT) {
    backup.dataset.value = mainValue;
    backup.value = egDisplayLabel(mainValue, backup.dataset.eg);
    egSyncBadge(backup);
    backup.disabled = true;
    backup.title = T(!backupProxyOn ? 'Backup proxies are disabled — follows the main slot' : 'Follows the main slot');
  } else {
    backup.disabled = false;
    backup.title = T('backup_exit_used_when_main_is_cooling_removed');
  }
}
function egCloseMenu() { const m = document.getElementById('egMenu'); if (m) m.remove(); }
function egOpenMenu(input) {
  egCloseMenu();
  const menu = document.createElement('div');
  menu.id = 'egMenu';
  menu.className = 'eg-menu';
  input.dataset.q = '';
  input.select();
  menu.addEventListener('mousedown', e => {
    const item = e.target.closest('.eg-item[data-value]');
    if (!item) return;
    e.preventDefault();
    egCommit(input, item.dataset.value);
  });
  document.body.appendChild(menu);
  egPositionMenu(input, menu);
  egRenderItems(input, menu, '');
}
function egPositionMenu(input, menu) {
  const r = input.getBoundingClientRect();
  menu.style.left = Math.min(r.left, window.innerWidth - 240) + window.scrollX + 'px';
  menu.style.top = r.bottom + window.scrollY + 4 + 'px';
  menu.style.minWidth = Math.max(r.width, 220) + 'px';
}
function egRenderItems(input, menu, q) {
  const cur = input.dataset.value || '';
  const kind = input.dataset.eg;
  const items = [
    { v: '', label: T('global'), active: cur === '' },
    { v: EGRESS_DIRECT, label: T('direct') + (kind && proxyExcludedFor(EGRESS_DIRECT, kind) ? T('excluded') : ''), active: cur === EGRESS_DIRECT }
  ];
  // 候选过滤:从第一个字符起即时过滤(与代理排除卡片输入框同一口径),
  // 空查询展示全部;别名或代理原始串任一包含即命中。无字符数门槛。
  const ql = q.toLowerCase();
  const matches = p => {
    return egSearchText(p).includes(ql);
  };
  const proxyItem = p => {
    const kind = input.dataset.eg;
    const ex = kind ? proxyExcludedFor(p, kind) : false;
    return { v: p, label: egLabel(p) + (ex ? T('excluded') : ''), active: cur === p,
             rate: proxyRecentRate(p, kind), hs: proxyRecentHs(p) };
  };
  const proxies = q === ''
    ? proxyListCache.map(proxyItem)
    : proxyListCache.filter(matches).map(proxyItem);
  // 菜单项右侧双标签：在线率恒定最右，握手延迟（.eg-rate.hs-tag）恒定在其左
  //（right:46px）——只有延迟时在线率位置空着，延迟不右移；两者同 34px 定宽、
  // 同五档配色（延迟档位为其镜像）。
  let html = items.concat(proxies).map(it =>
    '<div class="eg-item' + (it.active ? ' active' : '') + ((it.rate || it.hs) ? ' has-rates' : '') + '" data-value="' + esc(it.v) + '">' + esc(it.label) +
    (it.rate ? '<span class="eg-rate t-' + it.rate.tier + (it.rate.text.length > 3 ? ' w3' : '') + '">' + it.rate.text + '</span>' : '') +
    (it.hs ? '<span class="eg-rate hs-tag w3 t-' + it.hs.tier + '">' + it.hs.text + '</span>' : '') +
    '</div>'
  ).join('');
  if (q !== '' && !proxies.length) html += '<div class="eg-item eg-hint">' + T('no_matching_proxies') + '</div>';
  menu.innerHTML = html;
}
function egCommit(input, value) {
  input.dataset.value = value;
  input.value = egDisplayLabel(value, input.dataset.eg);
  egSyncBadge(input);
  egCloseMenu();
  input.blur();
  if (input.dataset.slot === 'main') egApplyMainLinkage(input.closest('tr'), value);
  // 暂存模型：绑定改动只落 DOM 并高亮行，由各平台"保存"按钮统一提交
  markRowDirty(input.closest('tr'), input.dataset.eg);
}
document.addEventListener('focusin', e => {
  if (e.target.classList && e.target.classList.contains('eg-input')) egOpenMenu(e.target);
});
document.addEventListener('input', e => {
  if (!e.target.classList || !e.target.classList.contains('eg-input')) return;
  const menu = document.getElementById('egMenu');
  if (menu) egRenderItems(e.target, menu, e.target.value);
  else egOpenMenu(e.target);
});
document.addEventListener('keydown', e => { if (e.key === 'Escape') egCloseMenu(); });
document.addEventListener('blur', e => {
  if (e.target.classList && e.target.classList.contains('eg-input')) {
    // 未选择直接失焦：显示还原为当前绑定值的标签
    e.target.value = egDisplayLabel(e.target.dataset.value, e.target.dataset.eg);
    egSyncBadge(e.target);
    setTimeout(egCloseMenu, 150);
  }
}, true);

async function testAccount(id, btn) {
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('testing'); }
  try {
    const d = await api('POST', '/accounts/test', { accountId: id });
    const r = d.data || {};
    const statusMap = { active: 'Available', cooldown: 'Cooldown', expired: 'Expired', error: 'Error' };
    const label = statusMap[r.status] || r.status;
    const prevMap = { active: 'Active', cooldown: 'Cooldown', expired: 'Expired', '': '' };
    // toast 用 textContent 渲染，参数一律不要再 esc()：转义会以字面量显示
    //（429 的错误体就变成可见的 &quot;error&quot;:…）
    let msg = T('account') + (r.label || '') + T('sep.emdash') + label;
    if (r.prevStatus && r.prevStatus !== r.status) msg += T('was') + (prevMap[r.prevStatus] || r.prevStatus) + T('sep.rparen');
    if (r.cooldownUntil) msg += T('sep.estimated_recovery') + fmtWhen(r.cooldownUntil);
    if (r.remaining) msg += T('remaining') + r.remaining + T('sep.rparen');
    // 成功时不显示"原因 ok / HTTP 200"这类噪音：只有非成功结果才需要原因
    if (r.status !== 'active') {
      if (r.reason) msg += T('sep.reason') + r.reason;
      if (r.httpStatus) msg += T('sep.http') + r.httpStatus;
    }
    const type = r.status === 'active' ? 'success' : (r.status === 'cooldown' ? 'warning' : 'error');
    toast(msg, type, 6000);
    loadAccounts(); loadStats();
  } catch (e) {
    toast(T('test_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
}

async function deleteAccount(id) {
  if (!confirm(T('delete_this_account'))) return;
  try {
    await api('POST', '/accounts/delete', { accountId: id });
    toast('Account deleted', 'success');
    loadAccounts(); loadStats();
  } catch (e) { toast(T('delete_failed') + e.message, 'error'); }
}

async function resetAccount(id, btn) {
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('Checking'); }
  try {
    const d = await api('POST', '/accounts/reset', { accountId: id });
    const r = d.data || {};
    const type = d.success ? 'success' : (r.status === 'cooldown' ? 'warning' : 'error');
    let msg = d.message || T('check_complete');
    // 恢复时刻与剩余时长都由面板渲染：服务器发的是 RFC3339 时刻（浏览器本地
    // 时区显示），remaining 只在这里加一次，避免与服务器消息重复。
    // toast 走 textContent，不要再 esc()（会显示成字面量 &quot;）
    if (r.cooldownUntil && r.status === 'cooldown') msg += T('estimated_recovery') + fmtWhen(r.cooldownUntil) + T('sep.rparen');
    if (r.remaining && r.status !== 'active') msg += T('remaining') + r.remaining + T('sep.rparen');
    toast(msg, type, 6000);
    loadAccounts(); loadStats();
  } catch (e) {
    toast(T('check_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
}

// ========== Config export / import ==========

async function exportConfig() {
  try {
    const res = await fetch(API + '/config/export');
    if (!res.ok) throw new Error('HTTP ' + res.status);
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url; a.download = 'afree-proxy-config-' + new Date().toISOString().slice(0, 10) + '.json';
    document.body.appendChild(a); a.click(); document.body.removeChild(a);
    URL.revokeObjectURL(url);
    toast(T('config_exported'), 'success');
  } catch (e) { toast(T('export_failed') + e.message, 'error'); }
}

let importParsed = null; // 已通过版本校验、待弹窗确认的备份 JSON

function onImportFileChange(event) {
  const file = event.target.files[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onload = () => {
    try {
      const parsed = JSON.parse(reader.result);
      if (parsed.version !== 4) throw new Error(T('unsupported_backup_version'));
      const rows = impKeepRowsFor(parsed);
      // 统计层勾选框：备份里任一平台段带 state（账号事实/统计快照）才显示，
      // 默认勾选；勾选 = 本机统计随备份还原，取消勾选 = 保留本机统计现值。
      const segs = parsed.platforms || {};
      const hasState = Object.keys(segs).some(k => segs[k] && segs[k].state);
      _('impStateRow').style.display = hasState ? 'inline-flex' : 'none';
      if (hasState) _('impStateToggle').checked = true;
      if (rows.length === 0) {
        // 备份不含任何上游身份：无沿用选项，按原确认流程直接导入
        if (!confirm(T('import_replaces_sections_present_in_the_file_acc'))) return;
        doImportConfig(parsed, {});
        return;
      }
      importParsed = parsed;
      // 两列网格、列优先填充（从上到下再从左到右）：行数按 ceil(n/2) 动态生成，
      // grid-auto-flow:column 先填满第一列再填第二列；高度随内容自适应。
      const grid = _('impKeepRows');
      grid.style.display = 'grid';
      grid.style.gridTemplateColumns = 'repeat(2, minmax(0,1fr))';
      grid.style.gridTemplateRows = 'repeat(' + Math.ceil(rows.length / 2) + ', auto)';
      grid.style.gridAutoFlow = 'column';
      grid.style.gap = '10px 18px';
      grid.style.marginBottom = '14px';
      grid.innerHTML = rows.map(r =>
        '<label class="imp-keep-row"><span>' + esc(r.label) + '</span><span class="imp-tgl"><input type="checkbox" data-keep="' + esc(r.key) + '"><i></i></span></label>'
      ).join('');
      _('impKeepDialog').showModal();
    } catch (e) {
      importParsed = null;
      toast(T('invalid_backup_file') + e.message, 'error');
    }
  };
  reader.readAsText(file);
  event.target.value = '';
}

// impKeepRowsFor 从备份 JSON 提取含上游身份的平台行（Other 子平台逐行，
// key 用 "other:<slug>" 与后端 KeepEnabled 对齐）。行序与左侧菜单一致：
// Cline → OpenCode → WorkBuddy → Other → FreePI。
function impKeepRowsFor(parsed) {
  const rows = [];
  const has = a => Array.isArray(a) && a.length > 0;
  const segs = parsed.platforms || {};
  const seg = k => segs[k] || {};
  const objHas = o => !!o && Object.keys(o).length > 0;
  // v4：平台数据全在 platforms.<kind> 段内，形状见 internal/backup/platforms.go。
  const present = {
    cline: has(seg('cline').accounts),
    zen: has(seg('zen').config && seg('zen').config.keys),
    wb: objHas(seg('workbuddy').backup && seg('workbuddy').backup.authFiles),
    freepi: has(seg('freepi').config && seg('freepi').config.keys),
    traework: objHas(seg('traework').accounts),
    xhxwork: objHas(seg('xhxwork').accounts),
    loomy: objHas(seg('loomy').accounts)
  };
  PLATFORM_SPECS.forEach(s => {
    if (s.key === 'other') {
      const op = seg('other').config;
      (op && Array.isArray(op.platforms) ? op.platforms : []).forEach(p => {
        if (p && p.slug && has(p.keys)) rows.push({ key: 'other:' + p.slug, label: p.name || p.slug });
      });
      return;
    }
    if (present[s.keep]) rows.push({ key: s.keep, label: s.label });
  });
  return rows;
}

function closeImpKeep() { _('impKeepDialog').close(); importParsed = null; }

// impKeepSetAll 全选/反选导入/重排弹窗的平台开关：invert=false 全部勾上，true 逐个取反。
function impKeepSetAll(gridId, invert) {
  _(gridId).querySelectorAll('input[type=checkbox][data-keep]').forEach(cb => {
    cb.checked = invert ? !cb.checked : true;
  });
}

function confirmImpKeep() {
  if (!importParsed) return;
  const keep = {};
  _('impKeepRows').querySelectorAll('input[type=checkbox][data-keep]').forEach(cb => {
    if (cb.checked) keep[cb.getAttribute('data-keep')] = true;
  });
  const importState = _('impStateRow').style.display !== 'none' && _('impStateToggle').checked;
  const parsed = importParsed;
  importParsed = null;
  _('impKeepDialog').close();
  doImportConfig(parsed, keep, importState);
}

async function doImportConfig(parsed, keep, importState) {
  const payload = Object.assign({}, parsed, { keepEnabled: keep });
  // 统计还原开关：仅当备份里有平台段带 state 时随请求下发（后端默认按勾选
  // 处理）；取消勾选 = false 显式下发，各平台统计保留导入时刻现值。
  const segs = parsed.platforms || {};
  const hasState = Object.keys(segs).some(k => segs[k] && segs[k].state);
  if (importState !== undefined && hasState) payload.importState = importState;
  try {
    const d = await api('POST', '/config/import', payload);
    const imp = (d.data && d.data.imported) || {};
    const parts = Object.keys(imp).map(k => k + '=' + imp[k]);
    toast(T('config_imported') + ' — ' + parts.join(', '), 'success');
    setTimeout(() => location.reload(), 1200);
  } catch (e) { toast(T('import_failed') + e.message, 'error'); }
}


// ========== Token import ==========
// Credential type auto-detection: "sk_..." = static Cline API key, anything
// else = OAuth refreshToken (the backend validates refresh tokens upstream;
// API keys are pooled as-is).

// ========== API keys ==========
async function loadKeys() {
  try {
    const d = await api('GET', '/keys');
    const keys = d.data.keys;
    const el = _('keysList');
    if (!keys || keys.length === 0) {
      el.innerHTML = '<div class="empty-state"><span class="icon"><svg viewBox="0 0 24 24" width="36" height="36" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M21 2l-2 2m-7.6 7.6a5.5 5.5 0 1 1-7.78 7.78 5.5 5.5 0 0 1 7.78-7.78zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"/></svg></span>No API keys yet</div>';
      return;
    }
    el.innerHTML = keys.map(k =>
      '<div class="flex" style="margin-bottom:8px">' +
        '<span class="key-display" style="flex:1" data-copy="' + esc(k) + '" title="Click to copy">' + esc(k) + '</span>' +
        '<button class="btn btn-sm btn-danger" data-delkey="' + esc(k) + '">' + T('delete') + '</button>' +
      '</div>'
    ).join('');
    el.onclick = e => {
      const c = e.target.closest('[data-copy]');
      if (c) { copyText(c.dataset.copy); return; }
      const d = e.target.closest('button[data-delkey]');
      if (d) deleteKey(d.dataset.delkey);
    };
  } catch (e) { _('keysList').innerHTML = '<div class="empty">Failed to load</div>'; }
}

async function generateKey() {
  try {
    const d = await api('POST', '/keys/generate');
    const key = d.data.key;
    _('keyGenResult').innerHTML =
      '<div style="background:rgba(52,211,153,.08);border:1px solid rgba(52,211,153,.4);border-radius:10px;padding:12px">' +
        '<div style="color:var(--accent2);font-weight:600;margin-bottom:8px">New key generated (click to copy)</div>' +
        '<div class="key-display" data-copy="' + esc(key) + '">' + esc(key) + '</div>' +
      '</div>';
    const kr = _('keyGenResult').querySelector('[data-copy]');
    if (kr) kr.onclick = () => copyText(kr.dataset.copy);
    loadKeys();
    toast('Key generated', 'success');
    setTimeout(() => _('keyGenResult').innerHTML = '', 8000);
  } catch (e) { toast(T('generation_failed') + e.message, 'error'); }
}

async function deleteKey(key) {
  if (!confirm(T('delete_this_key_1'))) return;
  try {
    await api('POST', '/keys/delete', { key });
    toast('Key deleted', 'success');
    loadKeys();
  } catch (e) { toast(T('delete_failed') + e.message, 'error'); }
}


async function deleteAllData() {
  if (!confirm(T('delete_all_persisted_data_this_will_clear_cline_'))) return;
  try {
    await api('POST', '/data/delete-all', {});
    toast(T('all_persisted_data_deleted'), 'success');
    setTimeout(() => location.reload(), 1000);
  } catch (e) { toast(T('delete_failed') + e.message, 'error'); }
}

function copyText(t, okMsg, fallbackEl) {
  const done = () => toast(okMsg || 'Copied to clipboard', 'success');
  const fail = () => {
    // 复制被浏览器策略挡下时必须如实报错，不能谎报成功——之前无条件弹
    // 「已复制」，用户粘贴时才发现剪贴板是空的。选中来源输入框方便手动 Ctrl+C。
    if (fallbackEl) { fallbackEl.focus(); fallbackEl.select(); }
    toast(T('copy_failed'), 'error');
  };
  // clipboard API 只在 secure context（https/localhost）可用；navigator.clipboard 为
  // undefined 时直接调用会同步抛错，.catch 接不住，必须先判空再走 execCommand 降级。
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(t).then(done, () => { if (legacyCopy(t)) done(); else fail(); });
    return;
  }
  if (legacyCopy(t)) done(); else fail();
}
function legacyCopy(t) {
  const ta = document.createElement('textarea');
  ta.value = t;
  // 模态 <dialog> 打开时其背景元素全部 inert：挂到 body 的 textarea 拿不到焦点，
  // select() 选区为空，execCommand('copy') 静默失败（实测返回 false）——添加账号
  // 弹窗里的 Copy 按钮正是这种情况。挂到焦点所在的 dialog 内即可绕开；无弹窗时
  // 退回 body（key 列表等页面内复制不受影响）。
  const host = document.activeElement && document.activeElement.closest('dialog');
  (host || document.body).appendChild(ta);
  // preventScroll 必须给：textarea 落在 body 末尾（页面最底部），默认 focus 会把
  // 视口滚到底部——请求日志点错误状态码复制后页面跳底即此因（2026-11-28 用户实测）。
  ta.focus({ preventScroll: true }); ta.select();
  const ok = document.execCommand('copy');
  ta.remove();
  return ok;
}

// ========== Request logs ==========
// 路由名与左侧菜单同名、全小写（见 nav-item data-tab）：cline / opencode /
// workbuddy / other。Other 的各子平台
// 日志展示其自定义前缀（后端 logs.go 直接写入前缀，此表兜底不命中）。
// admin / meta / unclassified 非平台路由，不在菜单中。
const ROUTE_LABEL = { zen: 'opencode', cline: 'cline', admin: 'admin', meta: 'meta', workbuddy: 'workbuddy', other: 'other', freepi: 'freepi', unclassified: 'unclassified' };
const PROXY_LABEL = { main: 'Main', backup: 'Backup', direct: 'Direct' };
// 状态列着色：>=400 红；200+error 琥珀（纯 error 帧缓冲已在网关改判 502，
// 此色仅剩"先有正文后断流"的残余形态）；干净 200 绿。
const STATUS_CLASS = (s, err) => s >= 400 ? 'color:var(--danger)' : (err ? 'color:var(--amber)' : 'color:var(--accent2)');
let logsAuto = true;

function toggleLogsAuto() {
  logsAuto = !logsAuto;
  _('logsAutoBtn').textContent = logsAuto ? 'Pause' : 'Resume';
  const pill = _('logsAutoPill');
  pill.textContent = logsAuto ? 'Auto-refreshing' : 'Paused';
  pill.classList.toggle('paused', !logsAuto);
  if (logsAuto) loadLogs();
}

async function loadLogs() {
  const tbody = _('logsTableBody');
  try {
    const d = await api('GET', '/logs');
    const logs = d.data.logs || [];
    if (!logs.length) { tbody.innerHTML = '<tr><td colspan="11" class="empty">No requests logged</td></tr>'; return; }
    tbody.innerHTML = logs.map(l => {
      const t = l.time ? new Date(l.time).toLocaleString(TZ, TIME_OPT) : '-';
      const route = ROUTE_LABEL[l.route] || l.route || '-';
      const st = l.status || 0;
      const proxy = PROXY_LABEL[l.proxyType] ? T(PROXY_LABEL[l.proxyType]) : '-';
      return '<tr>' +
        '<td class="mono" style="font-size:11px">' + t + '</td>' +
        '<td class="mono" style="font-size:11px">' + esc(l.client || '-') + '</td>' +
        '<td>' + esc(l.method || '-') + '</td>' +
        '<td class="mono" style="font-size:11px">' + esc(l.path || '-') + '</td>' +
        '<td class="mono" style="font-size:12px">' + esc(l.model || '-') + '</td>' +
        '<td><span class="model-tag">' + esc(route) + '</span></td>' +
        '<td class="mono" style="font-size:11px">' + esc(fmtUpstream(l.upstream) || '-') + '</td>' +
        '<td>' + esc(proxy) + '</td>' +
        '<td style="font-weight:600;' + STATUS_CLASS(st, l.error) + (l.error ? ';cursor:pointer' : '') + '"' +
          (l.error ? ' title="' + esc(l.error) + '" data-err="' + esc(encodeURIComponent(l.error)) + '" onclick="copyReqError(this.dataset.err)"' : '') + '>' + st + '</td>' +
        '<td class="mono" style="font-size:11px" title="' + esc(T('time_to_first_byte_from_request_start_to_the_fir')) + '">' + (l.ttfb_ms == null || l.ttfb_ms < 0 ? '-' : l.ttfb_ms + ' ms') + '</td>' +
        '<td class="mono" style="font-size:11px">' + (l.duration_ms != null ? l.duration_ms + ' ms' : '-') + '</td>' +
      '</tr>';
    }).join('');
  } catch (e) { tbody.innerHTML = '<tr><td colspan="11" class="empty">Failed to load</td></tr>'; }
}

// copyReqError 点击状态码复制错误提示（2026-11-26 用户定）：复制该请求的
// 错误日志原文到剪贴板（错误经 encodeURIComponent 存 dataset，避免引号转义）。
// 复制走 copyText 统一降级——面板常经局域网 IP 访问（非安全上下文，
// navigator.clipboard 为 undefined），直接调用 writeText 会同步抛错。
function copyReqError(enc) {
  const text = decodeURIComponent(enc || '');
  if (!text) return;
  copyText(text, T('error_copied'));
}

// ========== Config updates ==========
// saveAdminLogToggle 勾选即存：/admin 页面与接口访问是否写入请求日志。
// 关闭（默认）只影响面板自身产生的行，经过网关的模型会话请求日志不受影响。
async function saveAdminLogToggle() {
  const cb = _('settingAdminLog');
  try {
    await api('POST', '/config/update', { adminLogEnabled: cb.checked });
    toast(cb.checked ? 'Admin access logging enabled' : 'Admin access logging disabled', 'success');
  } catch (e) {
    cb.checked = !cb.checked;  // 保存失败回滚勾选，避免界面与落盘状态不一致
    toast(T('save_failed') + e.message, 'error');
  }
}

// cline 目录「筛选插件免费」（2026-11-11 用户定，2026-11-16 改文案）：插件 UI
// 的 FREE 组是官方推荐位（feed free 组），catalog 零价发现不属于该组。对外
// /v1/models 与面板同开关同口径（面板有什么，对外提供什么）。
// 勾选即存（落盘 afree-config.json）+ 热刷新目录——过滤在服务端
//（/admin/api/models），重拉即生效。
async function saveClineCatalogFeedOnly() {
  const cb = _('settingClineCatalogFeedOnly');
  try {
    await api('POST', '/config/update', { clineCatalogFeedOnly: cb.checked });
    toast(T('saved'), 'success');
    loadModels();
  } catch (e) {
    cb.checked = !cb.checked;  // 保存失败回滚勾选，避免界面与落盘状态不一致
    toast(T('save_failed') + e.message, 'error');
  }
}

function addHeaderRow() {
  const tbody = _('headersTableBody');
  const tr = document.createElement('tr');
  tr.innerHTML =
    '<td><input type="text" class="header-key" placeholder="Header-Name" style="font-size:12px;font-family:monospace"></td>' +
    '<td><input type="text" class="header-val" placeholder="value" style="font-size:12px;font-family:monospace"></td>' +
    '<td><button class="btn btn-sm btn-danger" onclick="this.closest(\'tr\').remove()">' + T('delete') + '</button></td>';
  tbody.appendChild(tr);
}

async function resetHeaders() {
  try {
    await api('POST', '/headers/reset', {});
    toast(T('headers_restored_to_defaults'), 'success');
    loadConfig();
  } catch (e) { toast(T('reset_failed') + e.message, 'error'); }
}

async function saveHeaders() {
  const tbody = _('headersTableBody');
  const rows = tbody.querySelectorAll('tr');
  const headers = {};
  let hasEmpty = false;
  rows.forEach(tr => {
    const keyInput = tr.querySelector('.header-key');
    const valInput = tr.querySelector('.header-val');
    if (keyInput && valInput) {
      const k = keyInput.value.trim();
      const v = valInput.value.trim();
      if (k) { headers[k] = v; }
      else if (v) { hasEmpty = true; }
    }
  });
  if (hasEmpty) { toast('Rows with a value but no key were ignored', 'info'); }
  try {
    const d = await api('POST', '/config/update', { headers });
    toast(T('saved'), 'success');
    loadConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

const WB_RATE_OPTIONS = [0, 0.1, 0.2, 0.3, 0.5, 1.0];
// 分域倍率筛选阈值（2026-11-07 拆分）：服务端配置（wbconfig
// pool.model_rate_filter_cn / _global）持有，网关 /v1/models 与面板同口径
// 过滤——CN 管 wbcn、Global 管 wbgb。初值 0.2 只是首屏未加载完的占位——
// loadModels / loadWorkbuddyConfig 拉到真值后立刻覆盖，落盘走 wbConfigForm 保存。
let workbuddyRateFilterCN = 0.2;
let workbuddyRateFilterGlobal = 0.2;
// 倍率解析：null / undefined / 空串 / 不可解析 → null（= 缺失），其余为数值。
// 不能用 String(value ?? '').replace(...) 一把梭：那个式子把 null/'' 洗成
// Number('') = 0，等于宣称「缺失 = 免费」，与 matchesModelRateFilter 的
// server 口径（raw == "" 或 ParseFloat 失败即 ok=false → 隐藏）相反——试用
// 模型显式清空倍率时会把付费模型当成 0 放进池子。
function wbNumber(value) {
  if (value === null || value === undefined) return null;
  // 空串/纯空白：上游"没给倍率"的常见形态（含显式清空的试用模型）
  if (typeof value === 'string' && value.trim() === '') return null;
  // 剥掉 'x0.2' 这类装饰后必须还剩数字：否则 'abc'/'NaN'/'Infinity' 会被清成
  // '' 再走成 Number('') = 0，等于把"不可解析"谎报成免费（server 侧
  // ParseFloat 失败即 ok=false）。
  const cleaned = String(value).replace(/[^\d.-]/g, '');
  if (!/\d/.test(cleaned)) return null;
  const n = Number(cleaned);
  return Number.isFinite(n) ? n : null;
}
function wbRate(m) {
  const promoted = m && m.promo_factor !== undefined && m.promo_factor !== null &&
    m.promo_credits !== undefined && m.promo_credits !== null && m.promo_credits !== '';
  return wbNumber(promoted ? m.promo_credits : m && m.credits);
}
// 倍率缺失（null）的模型一律隐藏：缺失 ≠ 免费（试用模型显式清空倍率、目录
// 未刷新时整表缺失、上游没给 credits，都可能是收费模型），无法证明 ≤ 阈值就
// 不展示，与服务端 matchesModelRateFilter 同口径。阈值分域（2026-11-07）：
// wbgb:（vendor global: 同义）走国际阈值，其余（wbcn:/裸 ID）走国内阈值——
// 与后端 workbuddyRateThresholdFor / vendor ProbeModel 的域判定同构。
function wbModelMatchesFilter(m) {
  const rate = wbRate(m);
  if (rate === null) return false;
  const id = String(m && m.id || '');
  const threshold = (id.startsWith('wbgb:') || id.startsWith('global:'))
    ? workbuddyRateFilterGlobal : workbuddyRateFilterCN;
  return rate <= threshold + 1e-9;
}
// WorkBuddy vendor realm 前缀 → 网关前缀（与后端 wbVendorToRealm 同构）。
// vendor /models 直接给 cn:/global:，但面板展示的模型 ID 必须与 /v1/models
// 里发布的（wbcn:/wbgb:）一致，否则默认模型/自定义别名存下的是 vendor 前缀，
// 而 validateCombo 用网关形态的 modelList 校验 → combo 永远校验不过。
const WB_REALM_PREFIXES = [['wbcn:', 'cn:'], ['wbgb:', 'global:']];
function wbRealmToGatewayId(id) {
  const s = String(id == null ? '' : id);
  for (const [gw, vendor] of WB_REALM_PREFIXES) {
    if (s.startsWith(vendor)) return gw + s.slice(vendor.length);
  }
  return s;
}
async function fetchWorkbuddyModels() {
  try {
    const data = await wbCall('models');
    // 副本而非原地改：同一批对象还要供倍率筛选与 context 渲染，且 wbCall
    // 的返回值可能被其他调用方复用。
    return (data.models || []).map(m => {
      if (!m || typeof m.id !== 'string') return m;
      return Object.assign({}, m, { id: wbRealmToGatewayId(m.id) });
    });
  } catch (e) {
    return [];
  }
}
function wbContextLabel(value) {
  const n = Number(value || 0) / 1000;
  if (!(n > 0)) return '—';
  const tiers = [[32, '32K'], [64, '64K'], [128, '128K'], [256, '256K'], [512, '512K'], [1024, '1M'], [2048, '2M']];
  let best = tiers[0];
  tiers.forEach(t => {
    if (Math.abs(n - t[0]) <= Math.abs(n - best[0])) best = t;
  });
  return best[1];
}
function wbContextTagHTML(value, title) {
  // 蓝色高亮与标签同口径：标签按就近档位取整（960K/981504 也显示「1M」），
  // 高亮就必须跟着标签走——此前按 >=1000000 严格判定，同一个「1M」标签
  // 时蓝时不蓝（hy4-preview 960000、mimo-v2.6-flash 981504 灰，
  // deepseek-v4.1-flash 1000000 蓝），看上去像随机（2026-10-28 修复）。
  const label = wbContextLabel(value);
  const large = label === '1M' || label === '2M';
  return '<span class="model-tag' + (large ? ' context-1m' : '') + '" title="' + esc(title) + '">' + esc(label) + '</span>';
}
function wbRateHTML(m) {
  const rate = wbRate(m);
  const base = wbNumber(m.credits);
  const value = rate === null ? '—' : 'x' + rate;
  const old = base !== null && rate !== null && base !== rate ? ' <s style="color:var(--text3)">x' + esc(base) + '</s>' : '';
  const promo = m.promo_label ? ' <span class="model-tag">' + esc(T(m.promo_label)) + '</span>' : '';
  return '<span title="' + esc(m.promo_note || '') + '">' + value + old + promo + '</span>';
}
// setWorkbuddyRateFilter 已随目录区内嵌的倍率筛选下拉移除（2026-10-24 UI 统一）：
// 倍率改在 WorkBuddy configuration 表单的 CN / Global model rate filter 调整
// （2026-11-07 起分域双下拉），保存后经 saveWorkbuddyConfig → loadModels 热刷新
// 目录，无需独立入口。

async function loadModels() {
  try {
    // 倍率阈值先于渲染拉取：它决定 wb 名单与下拉选中项（服务端配置，
    // wbconfig pool.model_rate_filter_cn / _global，分域）。
    await syncWorkbuddyRateFilter();
    // 黑名单同样先于渲染拉取：各页模型块都要剔除已封禁模型（封禁模型区的
    // 语义是「不再对外提供」，设置页列表不能还展示它们）。
    await syncModelBlacklist();
    const d = await api('GET', '/models');
    const models = d.data.models || [];
    const clineCredOk = d.data.credentialsEnabled !== false;
    let info = '';
    if (d.data.lastSync) info += T('official_feed') + new Date(d.data.lastSync).toLocaleTimeString(TZ, TIME_OPT);
    // 目录区已分平台迁回各自页面：同名 pill（data-models-info）每页一个，统一回填。
    document.querySelectorAll('[data-models-info]').forEach(el => { el.textContent = info; });
    const row = (inner) => '<div style="display:flex;align-items:center;gap:10px;padding:8px 12px;margin:5px 0;background:rgba(148,163,184,.06);border:1px solid var(--border);border-radius:10px;transition:.15s">' + inner + '</div>';
    // 黑名单过滤：zen/wb 目录返回的 ID 已是对外形态（zen 由后端 ZenPrefixedID
    // 拼（现 opcd:）、wb 已带 wbcn:/wbgb: 前缀），等值命中；cline 目录仍是
    // 内部裸 ID，而封禁/自动拉黑条目按对外形态记（cline: 前缀，2026-11-28
    // 由 cline-free/ 改名），所以裸 ID 要补前缀再查一次。曾有的 'zen:' + m.id
    // 兜底方向写反（zen 目录当时是裸 ID、需查 zen: 前缀），后端改返带前缀 ID
    // 后它只会匹配 zen:zen: 双前缀脏条目，删除。
    const notBlocked = m => m && !modelBlacklistIds.has(m.id) && !modelBlacklistIds.has('cline:' + m.id);
    // 封禁按钮（手动封禁 = 加入黑名单，原因「管理员手动封禁」）。
    const banBtn = (platform, model, refresh) =>
      '<button class="btn btn-sm btn-danger" data-bl-ban="1" data-platform="' + esc(platform) + '" data-model="' + esc(model) + '"' +
      (refresh ? ' data-refresh="' + esc(refresh) + '"' : '') + ' style="white-space:nowrap">' + T('ban') + '</button>';
    // 目录行元数据小标签（上游 2026-11-08 目录元数据能力的本地移植）：只渲染
    // 真实拿到的字段，缺失就不显示（不猜、不占位假值）。显示文本全部走 T()。
    const modelMetaTags = (m) => {
      const t = [];
      if (m.context_length) t.push(wbContextTagHTML(m.context_length, T('context')));
      const outTok = m.max_output_tokens || m.max_completion_tokens;
      if (outTok) t.push('<span class="model-tag" title="' + T('max_output_tokens') + '">' + Number(outTok).toLocaleString() + '</span>');
      if (m.supports_reasoning) {
        const eff = m.reasoning_efforts && m.reasoning_efforts.length ? ' (' + m.reasoning_efforts.join('/') + ')' : '';
        t.push('<span class="model-tag">' + T('reasoning') + esc(eff) + '</span>');
      }
      if (m.supports_tools) t.push('<span class="model-tag">' + T('supports_tools') + '</span>');
      if (m.supports_structured_output) t.push('<span class="model-tag">' + T('structured_output') + '</span>');
      return t.join('');
    };
    // Cline 免费模型（账号页底部目录区）
    const accBox = _('accModelsBody');
    if (accBox) {
      const clineV = models.filter(notBlocked);
      // 显示与封禁传参都用对外 ID（/v1/models 同形态，cline: 前缀由网关补，
      // 与 Go displayClineModelID 同语义：先剥 feed 自带的 cline-free/ 再补
      // cline:，幂等、无双前缀）。封禁必须按对外 ID 记：IsModelBlacklisted
      // 是纯等值匹配（请求路径与 /v1/models 摘除拿到的都是对外形态），存内部
      // 裸名则封禁完全不生效——此前注释声称「两种形态都认」是错的（2026-11-15
      // 实查修正）。改名前（2026-11-28 前）旧条目按 cline-free/ 形态记，硬切
      // 后成死行，面板手动清理。
      const clineDisplayID = (id) => {
        id = (id || '').trim();
        if (id.startsWith('cline:')) id = id.slice('cline:'.length);
        if (id.startsWith('cline-free/')) id = id.slice('cline-free/'.length);
        return id ? 'cline:' + id : id;
      };
      accBox.innerHTML = clineV.length
        ? clineV.map(m => row(
            '<span style="font-family:\'JetBrains Mono\',monospace;font-size:13px;flex:1"' +
            (m.metadata_source ? ' title="' + T('catalog_metadata_source') + ' ↳ ' + esc(m.metadata_source) + '"' : '') + '>' + esc(clineDisplayID(m.id)) + '</span>' +
            '<span class="model-tag free">' + T('no_charge') + '</span>' +
            modelMetaTags(m) +
            banBtn('cline', clineDisplayID(m.id)))).join('')
        : '<div class="empty">' + T(clineCredOk ? 'No models' : 'Models appear here once an account is enabled — the catalog syncs from upstream') + '</div>';
    }
    // OpenCode 免费模型（OpenCode 页底部目录区）
    const ocBox = _('ocModelsBody');
    if (ocBox) {
      const zr = await api('GET', '/opencode/models').then(r => r.data).catch(() => null);
      const zen = (zr && zr.models) || [];
      const zenCredOk = !zr || zr.credentialsEnabled !== false;
      const zenV = zen.filter(notBlocked);
      ocBox.innerHTML = zenV.length
        ? zenV.map(m => row(
              '<span style="font-family:\'JetBrains Mono\',monospace;font-size:13px;flex:1">' + esc(m.id) + '</span>' +
              '<span class="model-tag free">' + T('no_charge') + '</span>' +
              wbContextTagHTML(m.context, T('context')) +
              // 目录已返回带 opcd: 前缀的 ID（后端 ZenPrefixedID 统一，与
              // /v1/models 同口径；2026-11-28 由 zen: 改名）——直接按对外 ID
              // 记封禁，别再手拼一次前缀（2026-11-15 双前缀 bug：后端改返带
              // 前缀 ID 后，这里拼出 zen:zen:... 写进黑名单）。
              banBtn('zen', m.id))).join('')
        : '<div class="empty">' + T(zenCredOk ? 'No models' : 'Models appear here once a credential is enabled — the catalog syncs from upstream') + '</div>';
    }
    // WorkBuddy 模型（WorkBuddy 页底部目录区；行样式与 cline/OpenCode 目录
    // 完全一致，不再内嵌倍率筛选行——倍率走上方配置表单的 Model rate filter，
    // 保存后经 saveWorkbuddyConfig → loadModels 热刷新目录）
    const wbBox = _('wbModelsBody');
    if (wbBox) {
      // 空态分情境：上游目录空（无启用账号
      // 时后端 503，fetch 返回 []）→ 引导启用账号；目录有但被筛选/封禁光 →
      // 保留筛选提示。
      let wbAll = [];
      let wbUnavailable = false;
      try { wbAll = await fetchWorkbuddyModels(); } catch (e) { wbUnavailable = true; }
      const wbModels = wbAll.filter(notBlocked).filter(wbModelMatchesFilter).sort((a, b) => wbRate(a) - wbRate(b));
      const wbBlock = wbModels.length
        ? wbModels.map(m => {
            const rate = wbRate(m);
            // 无倍率（nil/0）一律视为免费，免费标签全平台保留（2026-12-02 用户定）。
            const free = (rate === 0 || rate === null) ? '<span class="model-tag free">' + T('free') + '</span>' : '';
            return row(
              '<span style="font-family:\'JetBrains Mono\',monospace;font-size:13px;flex:1" title="' + esc(m.description || '') + '">' + esc(m.id) + '</span>' +
              free +
              '<span class="model-tag">' + wbRateHTML(m) + '</span>' +
              wbContextTagHTML(m.context_length, T('maximum_context_length')) +
              banBtn('workbuddy', m.id));
          }).join('')
        : '<div class="empty">' + T((wbUnavailable || wbAll.length === 0) ? 'Models appear here once an account is enabled — the catalog syncs from upstream' : 'No WorkBuddy models under the current filter') + '</div>';
      wbBox.innerHTML = wbBlock;
    }
    loadModelBlacklist();
  } catch (e) {
    ['accModelsBody', 'ocModelsBody', 'wbModelsBody'].forEach(id => {
      const el = _(id);
      if (el) el.textContent = T('failed_to_load');
    });
  }
}

// ========== Banned models（封禁模型） ==========
// 自动封禁：上游按账号类型拒掉的模型（code 11158 等）在网关出口命中判据后进这张表。
// 手动封禁：各模型展示区的「封禁」按钮。两类均已从 /v1/models 移除。
// Test = 用该平台第一个启用凭据发一次真实请求；Unblock = 只移出名单，
// 后续同样的上游错误会再次自动封禁（手动封禁解禁后不会自动恢复）。
// 顺序与左侧导航菜单一致（Cline → FreePI → OpenCode → WorkBuddy → Other）。
const BLACKLIST_PLATFORM_LABEL = Object.fromEntries(
  PLATFORM_SPECS.filter(s => s.ban).map(s => [s.ban, s.label])
); // 派生自 PLATFORM_SPECS（封禁键 → 展示名）
// 已拉黑模型 ID 集合（对外 ID，如 wbgb:gpt-6-luna）。设置页各模型块渲染前
// 统一过滤——黑名单的语义是「不再对外提供」，不能只过滤 /v1/models 而把
// 设置页列表漏掉（此前 wb 块走 /admin/workbuddy/api/models 没过滤）。
let modelBlacklistIds = new Set();
async function syncModelBlacklist() {
  try {
    const d = await api('GET', '/models/blacklist');
    const items = (d.data || {}).items || [];
    modelBlacklistIds = new Set(items.map(i => i.model));
    return items;
  } catch (e) { return []; }
}
async function loadModelBlacklist() {
  fillBatchBanPlatforms();
  const tb = _('blacklistBody');
  if (!tb) return;
  try {
    const items = await syncModelBlacklist();
    if (_('blacklistCount')) _('blacklistCount').textContent = items.length ? '· ' + items.length : '';
    if (!items.length) {
      tb.innerHTML = '<tr><td colspan="6" class="empty">' + T('no_blocked_models') + '</td></tr>';
      return;
    }
    tb.innerHTML = items.map(it => {
      const plat = BLACKLIST_PLATFORM_LABEL[it.platform] || it.platform;
      const when = it.createdAt ? new Date(it.createdAt).toLocaleString(TZ, TIME_OPT) : '—';
      // 悬停看上游原始报文 + 业务码；表格列只放统一文案（自动/手动封禁）。
      const title = esc([it.code ? 'code ' + it.code : '', it.detail || ''].filter(Boolean).join(' · ')).slice(0, 800);
      return '<tr>' +
        '<td style="text-align:center"><input type="checkbox" class="bl-check" style="width:auto;padding:0;vertical-align:middle" data-platform="' + esc(it.platform) + '" data-model="' + esc(it.model) + '"></td>' +
        '<td>' + esc(plat) + '</td>' +
        '<td style="font-family:\'JetBrains Mono\',monospace" title="' + title + '">' + esc(it.model) + '</td>' +
        '<td style="font-size:12px;color:var(--text2)">' + esc(it.reason ? T(it.reason) : '—') + '</td>' +
        '<td style="font-size:12px;color:var(--text2)">' + esc(when) + '</td>' +
        '<td style="text-align:center;white-space:nowrap">' +
          '<button class="btn btn-sm" data-bl-test="1" data-platform="' + esc(it.platform) + '" data-model="' + esc(it.model) + '">' + T('test') + '</button> ' +
          '<button class="btn btn-sm btn-warn" data-bl-unblock="1" data-platform="' + esc(it.platform) + '" data-model="' + esc(it.model) + '">' + T('unblock') + '</button>' +
        '</td></tr>';
    }).join('');
  } catch (e) {
    tb.innerHTML = '<tr><td colspan="5" class="empty">' + esc(T('failed_to_load') + ': ' + e.message) + '</td></tr>';
  }
}

// 批量封禁（2026-10-31 用户定）：平台下拉 + 关键字（大小写不敏感）+ 批量按钮。
// 平台选项复用封禁表的平台标签表；关键字为空时后端也拒绝（空关键字=全量，危险）。
function fillBatchBanPlatforms() {
  const sel = _('batchBanPlatform');
  if (!sel || sel.options.length) return;
  const opt = document.createElement('option');
  opt.value = ''; opt.textContent = T('select_platform');
  sel.appendChild(opt);
  Object.entries(BLACKLIST_PLATFORM_LABEL).forEach(([k, label]) => {
    if (k === 'other') return; // Other 子平台模型名自定义，关键字批量封禁不适用
    const o = document.createElement('option');
    o.value = k; o.textContent = label;
    sel.appendChild(o);
  });
}
async function batchBanModels() {
  const platform = _('batchBanPlatform').value;
  const kw = _('batchBanKeyword').value.trim();
  if (!platform) { toast(T('select_platform_first'), 'warn'); return; }
  if (!kw) { toast(T('keyword_is_required'), 'warn'); return; }
  if (!confirm(T('ban_all_models_of_this_platform_containing_the_k'))) return;
  const btn = _('batchBanBtn');
  btn.disabled = true;
  try {
    const d = await api('POST', '/models/blacklist/batch-ban', { platform: platform, keyword: kw });
    const r = (d.data || {});
    toast(T('banned') + (r.banned || 0) + ' / ' + (r.matched || 0), 'success');
    _('batchBanKeyword').value = '';
    loadModelBlacklist();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}
document.getElementById('batchBanBtn')?.addEventListener('click', batchBanModels);

// 批量解禁（2026-10-31 用户定）：勾选行 → 逐条调既有解禁端点。
// 全选框只切换当前可见行；解禁完成后整表刷新（勾选态随重渲染自然清空）。
document.getElementById('blCheckAll')?.addEventListener('change', e => {
  const on = e.target.checked;
  document.querySelectorAll('#blacklistBody input.bl-check').forEach(cb => { cb.checked = on; });
});
document.getElementById('batchUnblockBtn')?.addEventListener('click', async () => {
  const picked = [...document.querySelectorAll('#blacklistBody input.bl-check:checked')]
    .map(cb => ({ platform: cb.dataset.platform, model: cb.dataset.model }));
  if (!picked.length) { toast(T('nothing_selected'), 'warn'); return; }
  if (!confirm(T('unblock_the_selected_models_they_are_re_banned_a'))) return;
  const btn = _('batchUnblockBtn');
  btn.disabled = true;
  let ok = 0;
  try {
    for (const it of picked) {
      try {
        await api('POST', '/models/blacklist/unblock', { platform: it.platform, model: it.model });
        ok++;
      } catch (e) { toast(esc(it.model) + ': ' + e.message, 'error'); }
    }
    toast(T('unblocked') + ok + ' / ' + picked.length, ok === picked.length ? 'success' : 'warn');
    loadModelBlacklist();
  } finally {
    btn.disabled = false;
  }
});

async function testBlockedModel(btn) {
  const platform = btn.dataset.platform, model = btn.dataset.model;
  const old = btn.textContent;
  btn.disabled = true; btn.textContent = T('testing_1');
  try {
    const d = await api('POST', '/models/blacklist/test', { platform: platform, model: model });
    const ok = d.success === true || (d.data && d.data.status === 'active');
    const info = (d.data && (d.data.error || d.data.reason)) || d.message || '';
    toast(model + ' → ' + (ok ? T('reachable_you_can_unblock_it') : info), ok ? 'success' : 'error');
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false; btn.textContent = old;
  }
}
async function unblockBlockedModel(btn) {
  const platform = btn.dataset.platform, model = btn.dataset.model;
  if (!confirm(T('unblock_this_model_it_becomes_available_in_v1_mo'))) return;
  btn.disabled = true;
  try {
    const d = await api('POST', '/models/blacklist/unblock', { platform: platform, model: model });
    // 后端删不到条目时返回 success=false：如实提示，不能无条件弹「已解禁」
    //（此前点了没反应却报成功，误导排查方向，2026-10-28 修复）。
    if (d.success === false) {
      toast(T('no_matching_ban_entry_it_may_have_been_unblocked'), 'error');
      btn.disabled = false;
      loadModelBlacklist();
      return;
    }
    toast(T('unblocked') + model, 'success');
    loadModelBlacklist();
  } catch (e) {
    toast(e.message, 'error'); btn.disabled = false;
  }
}
// banModel 手动封禁：模型展示区「封禁」按钮 → POST /models/blacklist/ban，
// 后端原因统一记「管理员手动封禁」。成功后刷新封禁表与当前所在页的模型列表。
async function banModel(btn) {
  const platform = btn.dataset.platform, model = btn.dataset.model;
  if (!confirm(T('ban_this_model_it_is_removed_from_v1_models_imme'))) return;
  btn.disabled = true;
  try {
    await api('POST', '/models/blacklist/ban', { platform: platform, model: model });
    toast(T('banned') + model, 'success');
    loadModelBlacklist();
    // 按 data-refresh 刷新按钮所在页的模型列表：zen 页刷 OpenCode 页，
    // misakano 页刷对应平台目录，freepi 页刷 freepi 配置；其余统一 loadModels()。
    const refresh = btn.dataset.refresh || '';
    if (refresh === 'zen') loadOcConfig();
    else if (refresh === 'freepi') loadFreepiConfig();
    else if (refresh.indexOf('mk:') === 0) renderMisakanoModels(refresh.slice(3));
    else loadModels();
  } catch (e) {
    toast(e.message, 'error'); btn.disabled = false;
  }
}
document.addEventListener('click', e => {
  const t = e.target.closest ? e.target.closest('button[data-bl-test]') : null;
  if (t) { testBlockedModel(t); return; }
  const b = e.target.closest ? e.target.closest('button[data-bl-ban]') : null;
  if (b) { banModel(b); return; }
  const u = e.target.closest ? e.target.closest('button[data-bl-unblock]') : null;
  if (u) unblockBlockedModel(u);
});

// ========== 统一「刷新模型目录」入口（2026-10-31）==========
// 此前每个平台一个 refreshXxxModels()，各自拼提示、各自判成败，结果是四处串味：
//   · Cline 页顺带刷了 OpenCode 目录，两条结果拼成一行提示（"OpenCode key 未启用"
//     出现在 Cline 页）；
//   · WorkBuddy 打的是子系统面板的 models/refresh，该端点不带 refresh=1 只重读
//     自己 60s 缓存，等于点了跟没点一样；
//   · 后端 syncXxxCatalog 把失败静默吞掉，handler 照新旧目录长度报成功，
//     于是出现「刷新成功，0 个模型」；
//   · 有的平台报新增数、有的报总数、有的只报一句 "Catalog refreshed"。
// 现在后端统一返回 {success, message, data:{platform, added, total}}（见
// internal/app/admin_models_refresh.go），前端统一在此渲染同一套提示。
async function refreshCatalog(btn, cfg) {
  const idle = btn ? btn.textContent : '';
  const busy = on => { if (btn) { btn.disabled = on; btn.textContent = on ? T('syncing') : idle; } };
  busy(true);
  let res = null;
  try {
    res = cfg.wb ? await wbCatalogSync(cfg) : await catalogSync(cfg);
    catalogResultToast(res, cfg);
    if (cfg.onDone) await cfg.onDone(res);
  } catch (e) {
    // api() 只在后端带 error 字段时抛；这里统一成「刷新失败 + 真实原因」
    toast((cfg.label ? cfg.label + ' · ' : '') + T('refresh_failed') + e.message, 'error');
  } finally {
    busy(false);
    if (cfg.reload) {
      // Cline 的目录同步是后台 goroutine，立刻重拉只会再拿一次旧结果——
      // 给它 3 秒起跑（与原实现同一节奏），其余平台同步内联完成，立即刷新。
      if (res && res.message === 'sync_started') await new Promise(r => setTimeout(r, 3000));
      await cfg.reload();
    }
  }
}

// catalogSync 标准平台：直接拿统一契约的结果。
async function catalogSync(cfg) {
  const d = await api('POST', cfg.endpoint, cfg.body);
  if (d && d.success === false) {
    // 可预期拒绝（无凭据 / 上游空目录）走 message；后端填了 error 的按异常抛
    if (d.error) throw new Error(d.error);
    return { kind: 'rejected', message: d.message || '' };
  }
  const data = (d && d.data) || {};
  return {
    kind: 'synced',
    message: d.message || '',
    total: data.total || 0,
    added: data.added || 0,
    data: data
  };
}

// wbCatalogSync WorkBuddy：子系统面板是另一套形态（{ok, models, cached}），
// 且必须带 refresh=1 才会绕过它自己的 60s 目录缓存真的重探上游。
async function wbCatalogSync(cfg) {
  // wb 的 endpoint 是子系统面板绝对路径（/admin/workbuddy/...），不能走 api()
  // 的 API 前缀拼接——会拼出 /admin/api/admin/workbuddy/... 双前缀恒 404
  //（2026-10-31 统一刷新时引入的静默缺陷，2026-11-14 用户报告）。
  const res = await fetch(cfg.endpoint + '?refresh=1', { method: 'POST', headers: { 'Accept': 'application/json' } });
  if (res.status === 401) { location.reload(); return new Promise(() => {}); }
  let data = null;
  try { data = await res.json(); } catch (_) { data = null; }
  if (!res.ok) throw new Error((data && (data.error || data.message)) || ('HTTP ' + res.status));
  if (data && data.ok === false) throw new Error(data.error || T('upstream_unavailable'));
  const total = Array.isArray(data.models) ? data.models.length : 0;
  if (!total) return { kind: 'rejected', message: 'no_models_returned' };
  return { kind: 'synced', message: 'synced', total: total, added: 0, cached: !!data.cached };
}

function catalogResultToast(res, cfg) {
  // 前缀统一「平台名 · 结果」，分隔符用 ASCII（中英双语都不跑版）
  const pre = cfg.label ? cfg.label + ' · ' : '';
  if (res.kind === 'rejected') {
    if (res.message === 'no_enabled_credential') {
      toast(pre + T('no_enabled_credential_enable_one_first_then_refr'), 'error');
      return;
    }
    if (res.message === 'no_models_returned') {
      toast(pre + T('upstream_returned_no_models_check_credentials_eg'), 'error');
      return;
    }
    toast(pre + T('refresh_failed') + (res.message || ''), 'error');
    return;
  }
  if (res.message === 'sync_started') {
    toast(pre + T('catalog_sync_started_in_the_background_reload_th'), 'info');
    return;
  }
  if (res.message === 'sync_already_running') {
    toast(pre + T('a_catalog_sync_is_already_running'), 'info');
    return;
  }
  const added = res.added > 0 ? ' · ' + T('added_2') + res.added + T('new') : '';
  toast(pre + T('catalog_synced') + res.total + T('models') + added, 'success');
}

// 各平台入口：只声明端点与刷新后要重载的视图，判成败与提示一律交给上面。
const refreshClineModels = btn => refreshCatalog(btn, { label: 'Cline', endpoint: '/models/refresh', reload: loadModels });
const refreshZenModels = btn => refreshCatalog(btn, { label: 'OpenCode', endpoint: '/opencode/models/refresh', reload: loadModels });
const refreshWbModels = btn => refreshCatalog(btn, { label: 'WorkBuddy', wb: true, endpoint: WB_API_PREFIX + '/models/refresh', reload: loadModels });

// ========== Banned platforms（封禁平台） ==========
// 整平台退出会话路由（platform_blacklist.go）：/v1/models 同步摘除、请求直接
// 503；签到/保活等维护任务不受影响。Other 的子平台可单独封禁（other:<slug>）。
// 长输入框 + chips（与代理排除规则卡片同款 tagbox 样式）+ 右侧「确认」按钮：
// 点选/去选只改暂存集（platformBansStaged），点「确认」一次性算差集批量下发
// （新增 → ban，取消 → unban）后统一落盘；chip 的 × 也只是取消暂存。
const PLATFORM_BAN_BASE = PLATFORM_SPECS.filter(s => s.ban).map(s => ({ key: s.ban, label: s.label })); // 派生：顺序即 PLATFORM_SPECS
let platformBans = new Set();       // 服务器已落盘的封禁集
let platformBansStaged = new Set(); // 面板暂存集（点「确认」才下发）
async function loadPlatformBans() {
  const box = _('platformBanBox');
  if (!box) return;
  try {
    const d = await api('GET', '/platforms/blacklist');
    platformBans = new Set(((d.data || {}).items || []).map(i => i.platform));
  } catch (e) { platformBans = new Set(); }
  platformBansStaged = new Set(platformBans);
  if (!otherConfig) {
    try { await loadOtherConfig(); } catch (e) { otherConfig = { platforms: [] }; }
  }
  renderPlatformBan();
}
function platformBanOptions() {
  const out = PLATFORM_BAN_BASE.slice();
  // Other 父级行（2026-11-26 用户定改勾选框）：勾 = 全选 Other 子平台、
  // 取消 = 全不选，部分选中半选态；样式与 Cline 等基础平台行一致。
  out.push({ group: 'Other' });
  ((otherConfig && otherConfig.platforms) || []).forEach(p => {
    out.push({ key: 'other:' + p.slug, label: p.name || p.slug, sub: true });
  });
  return out;
}
function renderPlatformBan() {
  const chips = _('platformBanChips'), menu = _('platformBanMenu');
  if (!chips || !menu) return;
  const opts = platformBanOptions();
  // chips：按选项序展示暂存集，× 取消暂存（点击不冒泡，避免开菜单）
  chips.innerHTML = opts.filter(o => platformBansStaged.has(o.key)).map(o =>
    '<span class="pr-chip" title="' + esc(T('staged_click_save_to_save')) + '"><span title="' + esc(o.key) + '">' + esc(o.label) + '</span>' +
    '<button type="button" onclick="event.stopPropagation();stagePlatformBan(\'' + esc(o.key) + '\',false)" title="' + esc(T('remove')) + '">×</button></span>'
  ).join('');
  const cnt = _('platformBanCount');
  if (cnt) cnt.textContent = platformBansStaged.size ? '· ' + platformBansStaged.size : '';
  menu.innerHTML = opts.map(o => {
    if (o.group) {
      return '<label class="pb-row">' +
        '<input type="checkbox" data-pb-parent="1" onchange="togglePlatformBanGroup(this.checked)">' +
        '<span>' + esc(o.group) + '</span>' +
      '</label>';
    }
    return '<label class="pb-row' + (o.sub ? ' pb-row-sub' : '') + '">' +
      '<input type="checkbox"' + (platformBansStaged.has(o.key) ? ' checked' : '') +
      ' data-pb="' + esc(o.key) + '" data-pb-label="' + esc(o.label) + '" onchange="stagePlatformBan(this.dataset.pb, this.checked)">' +
      '<span>' + esc(o.label) + '</span>' +
    '</label>';
  }).join('');
  // 父级态回写：全选勾、部分选中半选、全不选空（与国内平台声明同逻辑）。
  const pInput = menu.querySelector('input[data-pb-parent]');
  if (pInput) {
    const kids = opts.filter(x => x.sub).map(x => x.key);
    const on = kids.filter(k => platformBansStaged.has(k)).length;
    pInput.checked = kids.length > 0 && on === kids.length;
    pInput.indeterminate = on > 0 && on < kids.length;
  }
}
// togglePlatformBanGroup Other 父级全选/全不选（勾选态只落暂存，「保存」统一落盘）。
function togglePlatformBanGroup(on) {
  platformBanOptions().forEach(o => {
    if (!o.sub) return;
    if (on) platformBansStaged.add(o.key); else platformBansStaged.delete(o.key);
  });
  renderPlatformBan();
}
function togglePlatformBanMenu(ev) {
  ev.stopPropagation();
  pbMenuToggle(_('platformBanMenu'), _('platformBanBox'), renderPlatformBan);
}
// 点击外部收起（选项区在菜单内不收起；菜单此时挂在 body 下）
// innerHTML 重渲染会把被点节点移出文档——冒泡到这里的 ev.target 已游离
// （menu.contains 对游离节点恒 false），误判「点在外面」→ 候选点一个就收起
// （2026-11-21 实证）。游离 target 一律视作菜单内部交互。
const detachedIn = (menu, t) => !(t instanceof Element) || !t.isConnected || menu.contains(t);
document.addEventListener('click', ev => {
  const menu = _('platformBanMenu');
  if (pbMenuIsOpen(menu)) {
    if (!detachedIn(menu, ev.target)) {
      const box = _('platformBanBox');
      if (!(box && box.contains(ev.target))) pbMenuHide(menu);
    }
  }
  const trMenu = _('trPlatMenu');
  if (pbMenuIsOpen(trMenu)) {
    if (!detachedIn(trMenu, ev.target)) {
      const trBox = _('trPlatBox');
      if (!(trBox && trBox.contains(ev.target))) pbMenuHide(trMenu);
    }
  }
  const zrMenu = _('zoneRealmMenu');
  if (pbMenuIsOpen(zrMenu)) {
    if (!detachedIn(zrMenu, ev.target)) {
      const zrBox = _('zoneRealmBox');
      if (!(zrBox && zrBox.contains(ev.target))) pbMenuHide(zrMenu);
    }
  }
});
// pbMenuToggle/pbMenuHide 点选式下拉的开关：打开时把菜单挂到 body、fixed
// 定位到 anchor 正下方（同宽）。section 的 overflow:hidden 与 rise 动画层叠
// 上下文都会裁剪/盖住 section 内的绝对定位下拉（两次踩坑），body + fixed 是
// 唯一稳妥出路（同 .toast 机制）。滚动/缩放时收起（菜单自身滚动除外）。
// pbMenuOpenedAt 刚打开的宽限戳：scrollIntoView/锚点滚动产生的 scroll 事件
// 是异步派发的，会在开菜单后一帧内到达——没有宽限期菜单会被立刻关掉。
let pbMenuOpenedAt = 0;
function pbMenuHide(menu) { if (menu) menu.style.display = 'none'; }
function pbMenuIsOpen(menu) { return !!menu && menu.style.display === 'block'; }
function pbMenuToggle(menu, anchor, render) {
  if (!menu || !anchor) return;
  if (pbMenuIsOpen(menu)) { pbMenuHide(menu); return; }
  render();
  document.body.appendChild(menu);
  const r = anchor.getBoundingClientRect();
  menu.style.left = Math.round(r.left) + 'px';
  menu.style.top = Math.round(r.bottom + 4) + 'px';
  menu.style.width = Math.round(r.width) + 'px';
  menu.style.display = 'block';
  // fixed 定位已避开 .section 裁剪，但框贴近视口底部时菜单仍会溢出——
  // 下方装不下就翻到锚点上方（最坏钳到视口顶部 4px）。
  const below = window.innerHeight - r.bottom;
  if (menu.offsetHeight + 8 > below) {
    menu.style.top = Math.max(4, Math.round(r.top - menu.offsetHeight - 4)) + 'px';
  }
  pbMenuOpenedAt = Date.now();
}
window.addEventListener('scroll', ev => {
  if (Date.now() - pbMenuOpenedAt < 200) return;
  const t = ev.target;
  if (t instanceof Element && t.closest('.pb-menu')) return; // 菜单自身滚动不关
  pbMenuHide(_('platformBanMenu'));
  pbMenuHide(_('ppBulkMenu'));
  pbMenuHide(_('trPlatMenu'));
}, true);
window.addEventListener('resize', () => {
  pbMenuHide(_('platformBanMenu'));
  pbMenuHide(_('ppBulkMenu'));
  pbMenuHide(_('trPlatMenu'));
});
// fetchPlatformBans 轻量拉取封禁集（2026-11-02 用户定）：只更新已落盘的
// platformBans，**不触碰 platformBansStaged**——批量测试在任意页发起时用它
// 取最新封禁状态，不会冲掉网关设置页里未保存的暂存改动。拉取失败保留旧值
// （不拦测试，与"保守不误跳"口径一致）。
async function fetchPlatformBans() {
  try {
    const d = await api('GET', '/platforms/blacklist');
    platformBans = new Set(((d.data || {}).items || []).map(i => i.platform));
  } catch (e) { /* 保留旧值 */ }
}
// stagePlatformBan 暂存/取消暂存一个平台（不触 API，点「确认」才统一下发）
function stagePlatformBan(key, on) {
  if (on) platformBansStaged.add(key); else platformBansStaged.delete(key);
  renderPlatformBan();
}
// resetPlatformBans 复位按钮：放弃暂存改动，暂存集对齐已落盘集后重绘。
function resetPlatformBans() {
  platformBansStaged = new Set(platformBans);
  renderPlatformBan();
  toast(T('staged_selections_reset'), 'info');
}
// applyPlatformBans 确认按钮：暂存集 vs 已落盘集算差集，新增 → ban、取消 →
// unban，全部成功后才把落盘集对齐暂存并重绘；中途失败则重拉服务器状态回滚
// 面板显示（部分成功的服务器状态以 GET 结果为准）。
async function applyPlatformBans() {
  const add = [...platformBansStaged].filter(k => !platformBans.has(k));
  const del = [...platformBans].filter(k => !platformBansStaged.has(k));
  if (!add.length && !del.length) { toast(T('no_changes_to_apply'), 'info'); return; }
  try {
    for (const k of add) await api('POST', '/platforms/blacklist/ban', { platform: k });
    for (const k of del) await api('POST', '/platforms/blacklist/unban', { platform: k });
  } catch (e) {
    toast(T('save_failed') + e.message, 'error');
    try { await loadPlatformBans(); } catch (e2) { /* 重绘失败不影响错误提示 */ }
    return;
  }
  platformBans = new Set(platformBansStaged);
  renderPlatformBan();
  toast(T('saved'), 'success');
}

// ========== Config load ==========
async function loadConfig() {
  try {
    const d = await api('GET', '/config');
    const c = d.data;
    if (_('settingAdminLog')) _('settingAdminLog').checked = !!c.adminLogEnabled;
    if (_('settingClineCatalogFeedOnly')) _('settingClineCatalogFeedOnly').checked = !!c.clineCatalogFeedOnly;
    if (c.poolPath && _('settingPoolPath')) _('settingPoolPath').value = c.poolPath;
    if (c.headers) {
      const tbody = _('headersTableBody');
      tbody.innerHTML = Object.entries(c.headers).map(([k, v]) =>
        '<tr>' +
          '<td><input type="text" class="header-key" value="' + esc(k) + '" style="font-size:12px;font-family:monospace;width:100%"></td>' +
          '<td><input type="text" class="header-val" value="' + esc(v) + '" style="font-size:12px;font-family:monospace;width:100%"></td>' +
          '<td><button class="btn btn-sm btn-danger" onclick="this.closest(\'tr\').remove()">' + T('delete') + '</button></td>' +
        '</tr>'
      ).join('');
    }
  } catch (e) { /* ignore */ }
}

// ========== opencode free models ==========
// Last-seen zen config; the proxy pool fields live on the Proxy pool page now,
// so saves must carry the cached values instead of removed form inputs.
let ocCfgCache = {};
// ocCfgLoaded 只在本页成功拉到配置后为 true：加载失败时缓存为空，保存不得
// 把空缓存当真实值回传（否则会清空代理池/orgID，2026-12-03 审计修复）。
let ocCfgLoaded = false;
// zen key 昵称缓存（2026-11-19 账号列改造）：index→昵称（渲染）/key 明文→昵称
// （编辑提交随 patch 全量回传）。
let ocNickCache = {};
let ocNickByKey = {};

async function loadOcConfig() {
  try {
    await loadProxyListCache();
    const d = await api('GET', '/opencode/config');
    const c = d.data;
    ocCfgCache = c;
    ocCfgLoaded = true;
    const ks = c.keyStates || [];
    // 昵称缓存随每轮加载重建（index 键渲染 / key 明文键提交）
    ocNickCache = {}; ocNickByKey = {};
    (c.keys || []).forEach((k, i) => { if (ks[i] && ks[i].nickname) { ocNickCache[i] = ks[i].nickname; ocNickByKey[k] = ks[i].nickname; } });
    // 标题下统计：key · 可用（路由启用）· 冷却中（与 Cline 页摘要同款）
    const sum = _('ocSummary');
    if (sum) {
      const routed = ks.filter(k => k.routingEnabled !== false).length;
      const cooling = ks.filter(k => k.cooling).length;
      sum.textContent = ks.length + ' ' + T('keys') + ' · ' + routed + ' ' + T('active_1_1') + ' · ' + cooling + ' ' + T('cooling_2');
    }
    renderOcKeyStates(ks);
    _('ocBaseURL').value = c.baseURL || '';
    _('ocMaxConc').value = c.maxConcurrency || 8;
    _('ocRetries').value = c.retries || 3;
    if (_('ocOrgID')) _('ocOrgID').value = c.orgID || '';
    if (_('ocPinProxy')) _('ocPinProxy').value = String(c.pinProxyPerKey !== false);
    const eg = c.egress || {};
    if (_('ocEgressInfo')) {
      const un = eg.unassigned || 0;
      _('ocEgressInfo').innerHTML = !eg.enabled
        ? '<span style="color:var(--text2)">disabled — per-request rotation</span>'
        : (!eg.active
            ? '<span style="color:var(--text2)">no proxies — direct</span>'
            : '<span style="color:' + (un > 0 ? 'var(--danger)' : 'var(--accent2)') + '">' +
              (eg.proxies || 0) + ' prox' + ((eg.proxies || 0) === 1 ? 'y' : 'ies') + ' · ' +
              (eg.assigned || 0) + '/' + (eg.identities || 0) + ' keys bound' +
              (un > 0 ? ' · ' + un + ' key' + (un === 1 ? '' : 's') + ' skipped' : '') + '</span>');
    }
    _('ocCompactAuto').value = String(c.compaction ? c.compaction.auto : true);
    _('ocCompactBuffer').value = c.compaction ? c.compaction.buffer : 80000;
    _('ocKeepTokens').value = c.compaction ? c.compaction.keepTokens : 8000;
    _('ocSummaryModel').value = c.compaction ? (c.compaction.summaryModel || '') : '';
    _('ocMaxSummary').value = c.compaction ? c.compaction.maxSummary : 4096;
  } catch (e) { /* ignore */ }
}

async function saveOcConfig() {
  // key 列表不随本表单提交（增删在 key 表的添加凭据/删除按钮里），避免
  // 旧 textarea 快照覆盖面板当前的 key 池。
  const body = {
    baseURL: _('ocBaseURL').value.trim(),
    maxConcurrency: parseInt(_('ocMaxConc').value) || 8,
    retries: parseInt(_('ocRetries').value) || 3,
    compaction: {
      auto: _('ocCompactAuto').value === 'true',
      buffer: parseInt(_('ocCompactBuffer').value) || 80000,
      keepTokens: parseInt(_('ocKeepTokens').value) || 8000,
      summaryModel: _('ocSummaryModel').value.trim(),
      maxSummary: parseInt(_('ocMaxSummary').value) || 4096
    },
  };
  // 代理池与 orgID 只回传“成功加载过”的基线：首次 GET 失败时缓存/表单是
  // 空的，回传会把磁盘上的池和 orgID 清空（2026-12-03 审计修复）。
  if (ocCfgLoaded) {
    body.proxies = ocCfgCache.proxies || [];
    body.proxyStrategy = ocCfgCache.proxyStrategy || 'round_robin';
    if (_('ocOrgID')) body.orgID = _('ocOrgID').value.trim();
  }
  // pinProxyPerKey 当前没有面板控件：元素不存在时不得用硬编码 true 覆盖
  // 手改配置（例如出口受限时手动关掉），只有控件存在时才提交。
  const pinEl = _('ocPinProxy');
  if (pinEl) body.pinProxyPerKey = pinEl.value === 'true';
  try {
    const d = await api('POST', '/opencode/config/update', body);
    toast(T('saved'), 'success');
    loadOcConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

// per-key 状态表：key 掩码 / 今日累计 token / 最近使用 / 会话（ID + live 状态 +
// 下次轮换时刻）/ 冷却（含预计恢复时刻）/ 测试+删除。
// Test 与 cline 账号的同语义：真实探测，成功即复位该 key 的冷却。
// Proxy binding 列与 Pool（路由启用）列均为暂存编辑：改动行高亮，由
// "保存"按钮统一提交（隔离模式语义见 Proxy pool 页）。铸造跟随路由启用，
// 不再有独立的铸造开关列。
let keySnapshot = {};
function renderOcKeyStates(ks) {
  const tb = _('ocKeysBody');
  if (!tb) return;
  keySnapshot = {};
  // 状态列（停放 > 冷却 > 活跃 > 未使用）。停放是日额度耗尽，区别于冷却。
  const zenStatusCell = k => {
    const hasTraffic = (k.tokensTotal || 0) > 0 || !!k.lastUsed;
    if (k.parked) {
      return '<span class="status cooldown"><span class="status-dot cooldown"></span>' + T('quota_parked') + '</span>' +
        '<div style="font-size:10px;color:var(--danger);margin-top:2px;white-space:nowrap" title="' + esc(k.parkReason || '') + '">' + esc(fmtShort(k.parkedUntil)) + (k.parkProbes ? ' · ' + k.parkProbes + ' probe(s)' : '') + '</div>';
    }
    if (k.cooling) return credCooldownCell(true, k.cooldownUntil);
    if (hasTraffic) return '<span class="status active" title="' + esc(T('sessions_are_minted_per_call_no_sticky_snapshot')) + '"><span class="status-dot active"></span>' + T('active_1') + '</span>';
    return '<span class="status pending"><span class="status-dot pending"></span>' + T('pending_activation') + '</span>';
  };
  // Org 列（per-key org id）：'-' = 未解析；config-fallback = 回落到手工配置（黄色）。
  const orgCellOf = k => {
    if (!k.orgID) return '<span style="color:var(--text2)" title="' + esc(T('org_not_resolved')) + '">-</span>';
    const fb = k.orgSource === 'config-fallback';
    return '<span class="mono" style="font-size:11px' + (fb ? ';color:var(--warning,#c60)' : '') + '" title="' +
      esc(fb ? T('org_fallback_title') : T('org_discovered_title')) + '">' +
      esc(k.orgID) + (fb ? T('org_fallback_suffix') : '') + '</span>';
  };
  const columns = [
    { cell: k => '<td>#' + (k.index + 1) + (k.current ? ' <span style="color:var(--accent)" title="' + esc(T('next_in_rotation')) + '">●</span>' : '') + '</td>' },
    { cell: k => '<td style="cursor:pointer" title="' + esc(T('edit_account')) + '" data-zen-edit="' + k.index + '">' +
        '<div class="nick-cell"><div class="nick-wrap">' +
          '<span class="nick-name" style="max-width:118px" title="' + esc(k.nickname || k.keyMask) + '">' + esc(k.nickname || k.keyMask) + '</span>' +
        '</div>' +
        '<div class="nick-sub mono" title="' + esc(k.keyMask) + '">' + esc(k.keyMask) + '</div></div></td>' },
    { cell: k => '<td style="font-family:monospace;font-size:11px">' + orgCellOf(k) + '</td>' },
    { cell: k => '<td style="text-align:center">' + zenStatusCell(k) + '</td>' },
    { cell: k => keyTokensCell(k) },
    { cell: k => keyLastUsedCell(k) },
    { cell: (k, i, c) => c.bind },
    { cell: k => '<td style="white-space:nowrap;text-align:center">' +
        '<button class="btn btn-sm" data-zk="' + k.index + '">' + T('test') + '</button> ' +
        '<button class="btn btn-sm btn-danger" data-zdel="' + k.index + '" title="' + esc(T('remove_this_key_from_the_pool')) + '">' + T('delete') + '</button></td>' },
    { cell: k => credRoutingCell('data-zr', k.index, k.routingEnabled !== false) },
  ];
  renderAccountTable(tb, columns, ks, {
    empty: 'No opencode keys configured',
    heads: [
      '<th style="width:50px">#</th>',
      '<th style="width:130px" data-i18n="Account">' + T('Account') + '</th>',
      '<th title="x-opencode-org-id resolved per key from console/api/orgs; \'- (fallback)\' means the configured fallback is used because discovery returned nothing" data-i18n="org" data-i18n-title="org_col_title">' + T('org') + '</th>',
      '<th data-i18n="Status">' + T('Status') + '</th>',
      '<th title="' + esc(T('Counted locally by this proxy — not the official free quota')) + '" data-i18n="Today/Total tokens">' + T('Today/Total tokens') + '</th>',
      '<th data-i18n="Last used">' + T('Last used') + '</th>',
      '<th title="' + esc(T('Main exit first, backup as fallback; both down = row skipped (isolation).')) + '" data-i18n="Proxy binding">' + T('Proxy binding') + '</th>',
      '<th style="width:130px;text-align:center" data-i18n="Actions">' + T('Actions') + '</th>',
      '<th style="text-align:center" title="Routing participation: unchecked keys never enter request rotation. Newly added keys start disabled — tick Pool to enable. Sessions are minted per upstream call." data-i18n="Pool">' + T('Pool') + '</th>',
    ],
    rowAttrs: k => 'draggable="true" data-drag-id="' + k.index + '" data-realm="' + declaredRowRealm('key') + '"',
    ctx: k => {
      const pMain = k.proxyMain || '';
      const pBackup = k.proxyBackup || '';
      const b = credBindCell('key', k.index, pMain, pBackup);
      keySnapshot[k.index] = { main: pMain, backup: b.backup, routing: k.routingEnabled !== false };
      return { bind: b.html };
    },
  });
  tb.onclick = e => {
    const b = e.target.closest('button[data-zk]');
    if (b) { testZenKey(parseInt(b.dataset.zk, 10), b); return; }
    const d = e.target.closest('button[data-zdel]');
    if (d) deleteZenKey(parseInt(d.dataset.zdel, 10), d);
    const ec = e.target.closest('[data-zen-edit]');
    if (ec) { openZenKeyEditDialog(parseInt(ec.dataset.zenEdit, 10)); return; }
  };
  tb.onchange = e => {
    const r = e.target.closest('input[data-zr]');
    if (r) markRowDirty(r.closest('tr'), 'key');
  };
}

function stageAllKeysRouting(enabled) {
  let staged = 0, same = 0;
  document.querySelectorAll('#ocKeysBody input[data-zr]').forEach(cb => {
    const snap = keySnapshot[parseInt(cb.dataset.zr, 10)];
    if (snap && snap.routing === enabled) { same++; return; }
    cb.checked = enabled;
    markRowDirty(cb.closest('tr'), 'key');
    staged++;
  });
  stageBatchResult(staged, same, 0);
}
async function saveKeyEdits() {
  const rows = [...document.querySelectorAll('#ocKeysBody tr')].filter(r => r.querySelector('.eg-input'));
  let changed = 0, failed = 0;
  for (const row of rows) {
    const mainInput = row.querySelector('.eg-input[data-eg="key"][data-slot="main"]');
    const idx = parseInt(mainInput.dataset.egid, 10);
    const main = mainInput.dataset.value || '';
    const rcb = row.querySelector('input[data-zr]');
    const snap = keySnapshot[idx] || { main: '', backup: '', routing: true };
    const backup = row.querySelector('.eg-input[data-eg="key"][data-slot="backup"]')?.dataset.value ?? snap.backup;
    try {
      if (main !== snap.main || backup !== snap.backup) {
        await api('POST', '/opencode/keys/proxy', { index: idx, main: main, backup: backup });
      }
      if (rcb && rcb.checked !== snap.routing) {
        await api('POST', '/opencode/keys/routing', { index: idx, enabled: rcb.checked });
      }
      if (main !== snap.main || backup !== snap.backup || (rcb && rcb.checked !== snap.routing)) changed++;
      row.classList.remove('tr-dirty');
    } catch (e) { failed++; }
  }
  clearDirtyMarks('ocKeysBody', 'ocKeysSaveBtn');
  if (failed) toast(T('save_failed_for') + failed + T('account_s'), 'error');
  else if (!changed) toast(T('no_changes_to_save'), 'info');
  else toast(T('saved'), 'success');
  loadOcConfig();
}

// 复位：丢弃 key 表的全部暂存修改，按上次保存的状态重绘
function resetKeyEdits() {
  clearDirtyMarks('ocKeysBody', 'ocKeysSaveBtn');
  loadOcConfig();
}

// 删除单个 key：从 key 池移除并按索引刷新（索引会前移，直接重拉）。
async function deleteZenKey(index, btn) {
  if (!confirm(T('delete_this_key_1'))) return;
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  try {
    await api('POST', '/opencode/keys/delete', { index: index });
    toast(T('key') + (index + 1) + T('deleted'), 'success');
  } catch (e) {
    toast(T('delete_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
    loadOcConfig();
  }
}

// 批量测试：等价于对每个 key 点一次 Test（真实探测，成功即复位冷却）。
// 逐个串行避免打爆上游，按钮显示进度。
async function batchTestKeys() {
  const btn = _('ocTestBtn');
  // 网关设置里封禁的平台不对外提供服务——批量测试跑在最外层，只测
  // 当前网关对外提供的服务（2026-11-02 用户定）：封禁平台整平台跳过。
  await fetchPlatformBans();
  if (platformBans.has('zen')) {
    toast(T('platform_is_banned_in_gateway_settings_test_skip'), 'info');
    return { tested: 0, skipped: 0, banned: true };
  }
  // 2026-11-02 用户定：只测能路由的凭据（路由关闭的 key 请求到不了，跳过），
  // 见 batchTestAccounts 注释。
  const all = Object.keys(keySnapshot).map(Number).sort((a, b) => a - b);
  const idxs = all.filter(i => keySnapshot[i] && keySnapshot[i].routing !== false);
  const skipped = all.length - idxs.length;
  if (!idxs.length) {
    if (all.length) toast(T('no_routable_credentials'), 'info');
    else toast(T('no_keys_to_test'), 'info');
    return { tested: 0, skipped };
  }
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  let ok = 0, cool = 0, err = 0;
  try {
    for (let i = 0; i < idxs.length; i++) {
      if (btn) btn.innerHTML = '<span class="loading"></span>' + (i + 1) + '/' + idxs.length;
      try {
        const d = await api('POST', '/zen/keys/test', {
          index: idxs[i],
          model: (_('ocProbeModel') ? _('ocProbeModel').value : '')
        });
        const r = d.data || {};
        if (r.status === 'active') ok++;
        else if (r.status === 'cooldown') cool++;
        else err++;
      } catch (e) { err++; }
    }
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
  toast(T('batch_test_done') + idxs.length + T('tested') + ok + T('ok') +
    (cool ? T(', ') + cool + T('cooling_1') : '') + (err ? T(', ') + err + T('error_1') : '') +
    (skipped ? T(', ') + skipped + T('skipped_unroutable') : ''),
    err ? 'warning' : 'success', 6000);
  loadOcConfig();
  return { tested: idxs.length, skipped };
}

// ========== 添加凭据弹窗（key 逐行填入文本域，合并进当前 key 池） ==========
function openZenKeyAddDialog() {
  _('zenKeyAddInput').value = '';
  _('zenKeyAddDialog').showModal();
}
function closeZenKeyAddDialog() { _('zenKeyAddDialog').close(); }
async function zenKeyAddFromDialog() {
  const lines = _('zenKeyAddInput').value.split('\n').map(s => s.trim()).filter(Boolean);
  if (!lines.length) { toast(T('enter_at_least_one_key'), 'error'); return; }
  // key-----昵称（2026-11-19）：首个「-----」拆分，右侧为昵称（可省）
  const cur = (ocCfgCache.keys && ocCfgCache.keys.length) ? ocCfgCache.keys : [];
  const fresh = [];
  lines.forEach(l => {
    let key = l, nick = '';
    const i = l.indexOf('-----');
    if (i > 0) { key = l.slice(0, i); nick = l.slice(i + 5).trim(); }
    if (!cur.includes(key) && !fresh.some(f => f.key === key)) fresh.push({ key, nick });
  });
  if (!fresh.length) { toast(T('no_new_keys_all_already_in_the_pool'), 'info'); return; }
  const btn = _('zenKeyAddSubmit');
  btn.disabled = true;
  try {
    const nm = Object.assign({}, ocNickByKey);
    fresh.forEach(f => { if (f.nick) nm[f.key] = f.nick; });
    await api('POST', '/opencode/config/update', { keys: cur.concat(fresh.map(f => f.key)), keyNicknames: nm });
    toast(T('added_1') + fresh.length + T('key_s'), 'success');
    closeZenKeyAddDialog();
    loadOcConfig();
  } catch (e) {
    toast(T('save_failed') + e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

// ========== zen key 账号编辑弹窗（2026-11-19 账号列改造）==========
let zenEditSnapshot = null;
function openZenKeyEditDialog(index) {
  const keys = (ocCfgCache && ocCfgCache.keys) || [];
  if (index < 0 || index >= keys.length) return;
  zenEditSnapshot = { index, oldKey: keys[index] };
  _('zenKeyEditNick').value = ocNickCache[index] || '';
  _('zenKeyEditKey').value = '';
  _('zenKeyEditKey').placeholder = keys[index].length > 12 ? keys[index].slice(0, 12) + '…' : keys[index];
  _('zenKeyEditDialog').showModal();
}
function closeZenKeyEditDialog() { const d = _('zenKeyEditDialog'); if (d && d.open) d.close(); }
// 眼睛/复制（2026-11-20）：zen 明文在前端（ocCfgCache.keys），无需拉取
function zenEditToggleReveal() {
  const tok = _('zenKeyEditKey'); if (!tok || !zenEditSnapshot) return;
  if (tok.value) { tok.value = ''; return; }
  tok.value = zenEditSnapshot.oldKey;
}
function zenEditCopyKey() { if (zenEditSnapshot) copyText(zenEditSnapshot.oldKey); }
async function zenKeyEditFromDialog() {
  const snap = zenEditSnapshot;
  if (!snap) return;
  const btn = _('zenKeyEditSubmit');
  btn.disabled = true;
  try {
    const keys = ((ocCfgCache && ocCfgCache.keys) || []).slice();
    if (snap.index >= keys.length) throw new Error('key no longer exists');
    const renames = [];
    const nicknames = Object.assign({}, ocNickByKey);
    const newKey = _('zenKeyEditKey').value.trim();
    if (newKey && newKey !== snap.oldKey) {
      keys[snap.index] = newKey;
      renames.push({ from: snap.oldKey, to: newKey });
      if (nicknames[snap.oldKey] !== undefined) { nicknames[newKey] = nicknames[snap.oldKey]; delete nicknames[snap.oldKey]; }
    }
    const nick = _('zenKeyEditNick').value.trim();
    if (nick) nicknames[keys[snap.index]] = nick;
    else delete nicknames[keys[snap.index]];
    await api('POST', '/opencode/config/update', { keys: keys, keyNicknames: nicknames, keyRenames: renames });
    toast(T('saved'), 'success');
    closeZenKeyEditDialog();
    loadOcConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function testZenKey(index, btn) {
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('testing'); }
  try {
    const d = await api('POST', '/zen/keys/test', {
      index: index,
      // 下拉里的探测模型；空串 = 后端自动选（big-pickle → live → 种子）
      model: (_('ocProbeModel') ? _('ocProbeModel').value : '')
    });
    const r = d.data || {};
    const label = { active: T('ok_2'), cooldown: T('cooldown_1'), error: T('error_1_1') }[r.status] || r.status;
    let msg = T('key') + (index + 1) + T('sep.lparen') + (r.keyMask || '') + T('sep.rparen_emdash') + label;
    if (r.model) msg += T('via') + r.model;
    if (r.latencyMs != null) msg += ' (' + r.latencyMs + 'ms)';
    if (r.status === 'active') msg += T('cooldown_cleared');
    if (r.cooldownUntil) msg += T('sep.estimated_recovery') + fmtWhen(r.cooldownUntil) + (r.remaining ? T('remaining') + r.remaining + T('sep.rparen') : '');
    if (r.reason && r.reason !== 'ok') msg += '\n' + r.reason;
    const type = r.status === 'active' ? 'success' : (r.status === 'cooldown' ? 'warning' : 'error');
    toast(msg, type, 6000);
  } catch (e) {
    toast(T('test_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
    loadOcConfig();  // 冷却被清除/新设置，立即刷新状态表
  }
}

// ========== Proxy pool ==========
async function loadProxyPool() {
  try {
    const [oc, cfg] = await Promise.all([api('GET', '/opencode/config'), api('GET', '/config')]);
    const c = oc.data;
    proxyListCache = (c.proxies || []).slice();
    ppZones = c.proxyZones || {};
    zoneRealms = c.zoneRealms || [];
    zoneRealmsStaged = new Set(zoneRealms);
    syncProxyHealthCache((c.runtime || {}).proxyHealth);
    backupProxyOn = c.backupProxyEnabled === true;
    proxyExclusions = c.proxyExclusions || {};
    proxyExclusionsAll = c.proxyExclusionsAll || [];
    ppBulkSel.clear();
    proxyExclusionsAll.forEach(p => ppBulkSel.add(ppAliasOf(p) || p));
    proxyBindCaps = c.proxyBindCaps || {};
    reorderKeepSecCfg = Number(c.reorderKeepSec) > 0 ? Number(c.reorderKeepSec) : 8;
    syncReorderKeepSecInput();
    const rc = _('ppReorderCron'); if (rc) rc.value = c.proxyReorderCron || '';
    renderZoneRealms();
    renderProxyRules();
    _('ppProxies').value = (c.proxies || []).join('\n');
    _('ppStrategy').value = c.proxyStrategy || 'round_robin';
    _('ppSubURL').value = c.proxySubURL || '';
    _('ppSubCron').value = c.proxySubCron || '';
    // 测速目标预填生效值（池里没配时后端回显默认），改动 onchange 即存
    _('ppTestTarget').value = c.proxyTestTarget || 'https://www.gstatic.com/generate_204';
    syncProxyListEditable();
    _('ppCline').value = String(!!cfg.data.clineUseProxies);
    _('ppIsolation').value = String(c.proxyIsolation !== false);
    _('ppBackupEnabled').checked = c.backupProxyEnabled === true;
    const af = _('ppAutoFailover'); if (af) af.checked = c.proxyAutoFailover === true;
    if (c.proxyIsolationEnvLocked) {
      _('ppIsolation').disabled = true;
      _('ppIsolationHint').innerHTML = '<span style="color:var(--warning,#eab308)">' + T('isolation_env_locked_hint') + '</span>';
    } else {
      _('ppIsolation').disabled = false;
      _('ppIsolationHint').textContent = '';
    }
    _('ppZen').value = String(c.zenUseProxies !== false);
    _('ppWb').value = String(c.workbuddyUseProxies !== false);
    try {
      const twc = await api('GET', '/traework/config');
      _('ppTraework').value = String((twc.data && twc.data.useProxies) !== false);
    } catch (e) { _('ppTraework').value = 'true'; }
    try {
      const xhc = await api('GET', '/xhxwork/config');
      _('ppXhxwork').value = String((xhc.data && xhc.data.useProxies) !== false);
    } catch (e) { _('ppXhxwork').value = 'true'; }
    try {
      const lmc = await api('GET', '/loomy/config');
      _('ppLoomy').value = String((lmc.data && lmc.data.useProxies) !== false);
    } catch (e) { _('ppLoomy').value = 'true'; }
    try {
      const oc = await api('GET', '/other/config');
      _('ppOther').value = String(oc.data.useProxies !== false);
    } catch (e) { _('ppOther').value = 'true'; }
    try {
      const fc = await api('GET', '/freepi/config');
      _('ppFreepi').value = String(fc.data.useProxies !== false);
    } catch (e) { _('ppFreepi').value = 'true'; }
    // 展示行与后端池保持一致（只列当前池内代理），数值取本地合并快照——
    // 池编辑清零/代理暂离期间由留存层兜底，代理回归后旧数据自动恢复显示
    renderProxyHealth(proxyHealthPoolRows());
  } catch (e) { /* ignore */ }
}

// 每代理在线率表：纯被动统计（真实请求的出口成败），编辑代理池即清零。
// 在线率上色与代理下拉框同源（proxyRateTier 五档），只改展示不改路由
// 行为——换不换代理由人决定。
// ppHsSort 平均握手延迟列排序状态：0=默认(后端顺序) 1=升序 2=降序；点击表头循环切换。
let ppHsSort = 0;
function ppHsSortToggle() {
  ppHsSort = (ppHsSort + 1) % 3;
  ppTestSort = 0; // 单列排序互斥：切到本列时清掉测试延迟列的状态与箭头
  const other = _('ppTestSortMark');
  if (other) other.textContent = '';
  const mark = _('ppHsSortMark');
  if (mark) mark.textContent = ppHsSort === 1 ? ' ▲' : ppHsSort === 2 ? ' ▼' : '';
  // 与 loadProxyPool 同口径：只渲染后端池内代理的行——Object.values 会把
  // localStorage 里的孤儿行（已出池/键已变的代理）也带上，点它们的按钮
  // 后端 404（proxy not in pool），表现同样是"点了没反应"。
  renderProxyHealth(proxyHealthPoolRows());
}
// ppTestSort 测试延迟列排序状态：与 ppHsSort 同构（0=默认 1=升序 2=降序），
// 两个排序互斥——同一时刻只有一列生效。
let ppTestSort = 0;
function ppTestSortToggle() {
  ppTestSort = (ppTestSort + 1) % 3;
  ppHsSort = 0;
  const other = _('ppHsSortMark');
  if (other) other.textContent = '';
  const mark = _('ppTestSortMark');
  if (mark) mark.textContent = ppTestSort === 1 ? ' ▲' : ppTestSort === 2 ? ' ▼' : '';
  // 与 loadProxyPool 同口径：只渲染后端池内代理的行（孤儿行排除，见上）。
  renderProxyHealth(proxyHealthPoolRows());
}
function renderProxyHealth(rowsIn) {
  const tb = _('ppHealthBody');
  if (!tb) return;
  // 延迟列排序：无样本（null/undefined）恒排最后，与升降序无关
  let rows = rowsIn;
  if (ppHsSort) {
    rows = rowsIn.slice().sort((a, b) => {
      const na = a.avgHsMs === null || a.avgHsMs === undefined;
      const nb = b.avgHsMs === null || b.avgHsMs === undefined;
      if (na && nb) return 0;
      if (na) return 1;
      if (nb) return -1;
      return ppHsSort === 1 ? a.avgHsMs - b.avgHsMs : b.avgHsMs - a.avgHsMs;
    });
  } else if (ppTestSort) {
    // 测试延迟列排序：与平均握手延迟同构。键取成功测试的 minMs；无测试/
    // 失败/测试中一律视为无样本恒排最后。
    const key = r => (r.test && r.test.ok && typeof r.test.minMs === 'number') ? r.test.minMs : null;
    rows = rowsIn.slice().sort((a, b) => {
      const ka = key(a), kb = key(b);
      const na = ka === null, nb = kb === null;
      if (na && nb) return 0;
      if (na) return 1;
      if (nb) return -1;
      return ppTestSort === 1 ? ka - kb : kb - ka;
    });
  }
  tb.innerHTML = rows.length
    ? rows.map(r => {
        const pct = rate => (rate === null || rate === undefined) ? null : Math.round(rate * 100) + '%';
        // 在线率上色与代理下拉框同源：五档底色（proxyRateTier），累计/最近
        // 两列口径一致，不再单用"低率标红"。
        const rateCell = (v, rate) => v === null
          ? '<span style="color:var(--text3)">-</span>'
          : '<span class="pp-rate t-' + proxyRateTier(rate) + (v.length > 3 ? ' w3' : '') + '">' + esc(v) + '</span>';
        const cum = pct(r.rate);
        // 代理健康表是**全局视图**：只反映出口本身的成败，不混入平台级冷却
        // （平台级冷却只在对应平台页的绑定徽章上以 ∞ 表达，2026-10-30 用户定）。
        const rec = pct(r.recentRate);
        // Avg HS：成功尝试的平均握手延迟（ms），无样本显示 -。上色用凭据表
        // 代理徽标同款五档（hsTierOf/hsBadgeText，2026-11-14 用户定）——
        // 精确 ms 进列头悬浮提示，徽章文本与凭据表同款（1865ms→1.8s）。
        const hs = (r.avgHsMs === null || r.avgHsMs === undefined)
          ? '<span style="color:var(--text3)">-</span>'
          : '<span class="pp-rate t-' + hsTierOf(r.avgHsMs) + ' w3">' + hsBadgeText(Math.round(r.avgHsMs)) + '</span>';
        // Test：最近一次手动延迟测试（proxy_probe 后端，min 为主要读数，
        // 中位数/样本数/时间进悬浮提示）。测试进行中显示 …，失败显示红字。
        // 成功值上色：与握手延迟列同款五档徽章（凭据表代理徽标口径）。
        const t = r.test;
        const testCell = r.testing
          ? '<span class="mono" style="font-size:11px;color:var(--text3)">…</span>'
          : !t
            ? '<span style="color:var(--text3)">-</span>'
            : t.ok
              ? '<span class="pp-rate t-' + hsTierOf(t.minMs) + ' w3" title="' + esc(t.minMs + ' / ' + t.medianMs + ' ms · ' + (t.samples || 0) + '/' + PP_TEST_SAMPLES + ' · ' + fmtWhen(t.at)) + '">' + hsBadgeText(t.minMs) + '</span>'
              : '<span style="font-size:11px;color:var(--danger,#ef4444)" title="' + esc(t.err || '') + '">' + T('failed_3') + '</span>';
        return '<tr>' +
          '<td class="mono" style="font-size:11px">' + esc(egLabel(r.proxy)) + '</td>' +
          '<td style="text-align:center">' + (r.attempts || 0) + '</td>' +
          '<td style="text-align:center">' + rateCell(cum, r.rate) + '</td>' +
          '<td style="text-align:center">' + rateCell(rec, r.recentRate) + '</td>' +
          '<td style="text-align:center" title="' + esc(T('Avg tunnel-setup time of successful attempts (TCP+TLS+CONNECT), excluding upstream response; samples: ')) + (r.hsCount || 0) + '">' + hs + '</td>' +
          '<td style="text-align:center">' + testCell + '</td>' +
          '<td class="mono pp-health-cell-c" style="font-size:11px">' + (r.lastOk ? fmtWhen(r.lastOk) : '<span style="color:var(--text3)">-</span>') + '</td>' +
          '<td class="pp-health-cell-c">' + ppZoneCell(r.proxy) + '</td>' +
          '<td class="pp-health-cell-c">' + (r.cooling
            // 手动冷却（2026-11-02 用户定）没有到期时间：后端 coolingUntil 为空串，
            // 显示「手动」——不显示恢复时刻，因为只有点「解禁」才会恢复。
            ? '<span class="mono" style="font-size:11px;color:var(--warning,#eab308)">' + (r.coolingUntil ? esc(fmtWhen(r.coolingUntil)) : esc(T('manual'))) + '</span>'
            : '<span style="color:var(--text3)">-</span>') + '</td>' +
          '<td style="text-align:center">' +
            // 测试中：按钮整体换成禁用+转圈（2026-11-03 用户定）。渲染层按
            // r.testing 出态——整表 innerHTML 重绘会销毁原按钮节点，转圈必须
            // 由渲染逻辑承载，不能只改点击时捕获的 btn 引用。
            (r.testing
              ? '<button class="btn btn-sm" disabled title="' + esc(T('testing')) + '"><span class="loading"></span>' + T('testing') + '</button> '
              : '<button class="btn btn-sm" data-proxy="' + esc(r.proxy) + '" onclick="testOneProxy(this)" title="' + esc(T('test_just_this_exit_3_probes_to_the_configured_t')) + '">' + T('test') + '</button> ') +
            ((r.cooling || (r.platformCooling && r.platformCooling.length))
              ? '<button class="btn btn-sm btn-success" data-proxy="' + esc(r.proxy) + '" onclick="clearProxyCooldown(this.dataset.proxy)" title="' + esc(T('clear_global_and_platform_cooldowns_plus_failure')) + '">' + T('unban') + '</button>'
              : '<button class="btn btn-sm btn-warn" data-proxy="' + esc(r.proxy) + '" onclick="setProxyCooldown(this.dataset.proxy)" title="' + esc(T('take_this_exit_out_of_rotation_only_unban_clears')) + '">' + T('cool') + '</button>') +
          '</td>' +
        '</tr>';
      }).join('')
    : '<tr><td colspan="10" class="empty">No proxies configured</td></tr>';
}

// PP_TEST_SAMPLES 与后端 proxyTestSamples 对齐（3 次取最小值），仅供 tooltip 展示。
const PP_TEST_SAMPLES = 3;

// proxyHealthPoolRows 展示行的唯一口径：与后端池一致的行 + 本地合并快照的
// 数值。loadProxyPool / 排序切换 / 测试按钮三处共用，杜绝孤儿行再进表格。
function proxyHealthPoolRows() {
  return proxyHealthBackendRows.map(r => proxyHealthByProxy[proxyHealthKey(r.proxy)]).filter(Boolean);
}

// saveProxyTestTarget 保存测速目标（onchange=回车/失焦触发）：后端校验
// http(s) 形态并落盘 proxy-config.json，响应回显生效值；失败回读真实值。
async function saveProxyTestTarget(el) {
  const v = el.value.trim();
  try {
    const d = await api('POST', '/proxypool/test-target', { target: v });
    el.value = d.data.target;
    toast(T('saved'), 'success');
  } catch (e) {
    toast(T('test_target_failed') + e.message, 'error');
    loadProxyPool();
  }
}

// runProxyLatencyTest 手动批量测延迟（2026-11-03 方案一）：后端逐出口对中性
// 目标（gstatic 204）发 3 次 HTTPS 探测（与真实请求同一拨号栈），结果只做
// 展示与落盘，不触碰路由、统计与冷却。进行中批量按钮转圈，各行按钮随
// r.testing 渲染成禁用+转圈（见 renderProxyHealth 操作列），Test 列显示 …。
async function runProxyLatencyTest(btn) {
  if (!btn || btn.disabled) return;
  const original = btn.innerHTML;
  btn.disabled = true;
  btn.innerHTML = '<span class="loading"></span>' + T('testing');
  proxyHealthPoolRows().forEach(r => { r.testing = 1; });
  renderProxyHealth(proxyHealthPoolRows());
  try {
    const d = await api('POST', '/proxypool/test', {});
    (d.data.rows || []).forEach(row => {
      const k = proxyHealthKey(row.proxy);
      if (!proxyHealthByProxy[k]) return;
      delete proxyHealthByProxy[k].testing;
      proxyHealthByProxy[k].test = row;
    });
    saveProxyHealthStore();
    toast(T('latency_test_finished'), 'success');
  } catch (e) {
    toast(T('proxy_test_failed') + e.message, 'error');
  }
  // 测试样本已计入后端统计（attempts/在线率/握手均值，2026-11-03 用户定）：
  // 拉一次快照让统计列与 test 列一并刷新，而不是等下一次自然轮询。
  await loadProxyPool();
  proxyHealthPoolRows().forEach(r => { delete r.testing; });
  renderProxyHealth(proxyHealthPoolRows());
  btn.disabled = false;
  btn.innerHTML = original;
}

// proxyOneTestInflight 行内单出口测试的在途集合：防止同一条出口被连点并发，
// 也挡住批量测试进行中（后端 409）时的无谓重复请求。
const proxyOneTestInflight = new Set();

// testOneProxy 行内单出口测试（2026-11-03）：POST 带 proxy 参数只测这一条，
// 结果与批量同口径（test 列 + 统计列联动刷新，不触碰路由与冷却）。在途标记
// 让该行按钮渲染成禁用+转圈、Test 列显示 …（2026-11-03 用户定）。渲染会
// 销毁传入的 btn 节点，转圈完全由 renderProxyHealth 按 r.testing 承载。
async function testOneProxy(btn) {
  const proxy = btn.dataset.proxy;
  const k = proxyHealthKey(proxy);
  if (proxyOneTestInflight.has(k)) return;
  proxyOneTestInflight.add(k);
  const row = proxyHealthByProxy[k];
  if (row) { row.testing = 1; renderProxyHealth(proxyHealthPoolRows()); }
  try {
    const d = await api('POST', '/proxypool/test', { proxy: proxy });
    (d.data.rows || []).forEach(r => {
      const k2 = proxyHealthKey(r.proxy);
      if (!proxyHealthByProxy[k2]) return;
      delete proxyHealthByProxy[k2].testing;
      proxyHealthByProxy[k2].test = r;
    });
    saveProxyHealthStore();
    toast(T('latency_test_finished'), 'success');
  } catch (e) {
    toast(T('proxy_test_failed') + e.message, 'error');
  }
  proxyOneTestInflight.delete(k);
  await loadProxyPool();
  proxyHealthPoolRows().forEach(r => { delete r.testing; });
  renderProxyHealth(proxyHealthPoolRows());
}

// clearProxyCooldown 手动解禁：清该出口的全局/平台级冷却与失败计数。
// 入参是健康表里的打码 URL（凭据不落前端），后端按打码匹配回原始条目。
async function clearProxyCooldown(proxy) {
  try {
    await api('POST', '/proxypool/cooldown/clear', { proxy: proxy });
    toast(T('cooldown_cleared_1'), 'success');
  } catch (e) { toast(T('unban_failed') + e.message, 'error'); }
  loadProxyPool();
}

// setProxyCooldown 手动冷却（2026-11-02 用户定）：不带到期时间——面板上的
// 「冷却」= 把出口摘出轮转，只有点「解禁」才恢复，不再走 10 分钟自动到期。
async function setProxyCooldown(proxy) {
  try {
    await api('POST', '/proxypool/cooldown/set', { proxy: proxy, manual: true });
    toast(T('cooldown_set_manual'), 'success');
  } catch (e) { toast(T('cooldown_failed') + e.message, 'error'); }
  loadProxyPool();
}

// syncProxyListEditable 订阅链接有值时代理列表只读（池由订阅管理，
// 列表现值仅在拉取失败时兜底），清空订阅链接后恢复可编辑。
function syncProxyListEditable() {
  const ta = _('ppProxies');
  if (!ta) return;
  const locked = !!(_('ppSubURL').value || '').trim();
  ta.readOnly = locked;
  ta.style.opacity = locked ? '.55' : '';
  ta.title = locked ? T('managed_by_the_subscription_url_clear_it_to_edit') : '';
}
async function saveProxyPool() {
  const proxies = _('ppProxies').value.split('\n').map(s => s.trim()).filter(Boolean);
  const subUrl = _('ppSubURL').value.trim();
  if (!subUrl) {
    const PROXY_RE = /^(https?|socks5h?|socks):\/\/[^\s]+:\d+/;
    const bad = proxies.find(p => !PROXY_RE.test(p));
    if (bad) { toast(T('invalid_proxy_format') + bad + ' (need http(s)://host:port or socks5://host:port)', 'error'); return; }
  }
  try {
    const payload = { proxyStrategy: _('ppStrategy').value, proxySubURL: subUrl, proxySubCron: _('ppSubCron').value.trim() };
    // 订阅有值时不下发 proxies（后端保留现池，池只由订阅覆盖）
    if (!subUrl) payload.proxies = proxies;
    await api('POST', '/opencode/config/update', payload);
    toast(T('saved'), 'success');
    loadProxyPool();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

// ===== 代理排除规则（平台黑名单 / 每代理上限）=====
// 本地编辑态：每平台 { cap: 数值, ex: [池条目...] }。renderProxyRules 从
// proxyExclusions/proxyBindCaps 反转重建（只保留池内条目——失效规则不展示、
// 不回存），保存时再反转回 proxy -> [kind...] 整表提交。
let ppRulesCache = null;
let prOtherOpen = true;     // Other 分组展开态（默认展开，否则子平台配置不可见）
let prActiveKind = '';      // 当前聚焦的标签框（重渲染后据此恢复焦点与筛选串）
let prQuery = '';

// ruleLeaves 真正承载规则的行：6 个基础平台 + Other 各子平台。
// Other 在面板上只是归类行 —— 它本身不写规则，子平台按 "other:<slug>" 独立配置。
function ruleLeaves() {
  const out = REORDER_PLATFORMS.filter(r => r.key !== 'other').map(r => ({ key: r.key, label: r.label }));
  ((otherConfig && otherConfig.platforms) || []).forEach(p => {
    out.push({ key: 'other:' + p.slug, label: p.name || p.slug, sub: true, prefix: p.prefix });
  });
  return out;
}

// ppRulesLoadSnapshot 排除表加载快照（合并保存基线，2026-11-26 用户定快照
// 覆盖统一修）：保存时以服务端最新表为基，本地相对快照的增删覆盖下发——
// 差分自动写入/其他端改动的新条目不被本页旧快照清掉。
let ppRulesLoadSnapshot = null;
function ppRulesState() {
  if (!ppRulesCache) {
    ppRulesLoadSnapshot = JSON.parse(JSON.stringify(proxyExclusions || {}));
    ppRulesCache = {};
    ruleLeaves().forEach(r => {
      // 每平台卡片只列该平台自己的排除（原始 kinds 表），全局条目不重复展示
      // ——proxyExcludedFor 对池条目会命中全局集，用它会把全局条目塞进每张卡。
      ppRulesCache[r.key] = {
        cap: proxyCapFor(r.key),
        ex: proxyListCache.filter(p =>
          !proxyExclusionsAllHas(p) &&
          ruleMapHas(proxyExclusions, p, r.key)),
        dx: (proxyExclusions[PROXY_RULE_DIRECT_KEY] || []).indexOf(r.key) >= 0
      };
    });
  }
  return ppRulesCache;
}

// prMenuRows 卡片候选菜单行：搜索口径与批量追加框一致（别名或代理原始串任一
// 包含即命中）。抽成独立函数供 prCard 渲染与 ppRuleInput 输入时就地刷新共用——
// 输入路径绝不重建输入框节点（见 ppRuleInput）。
function prMenuRows(kind, st) {
  const left = proxyListCache.filter(p => p !== EGRESS_DIRECT && st.ex.indexOf(p) < 0 &&
    !proxyExclusionsAllHas(p));
  const q = prQuery.toLowerCase();
  const shown = left.filter(p => !q || egSearchText(p).includes(q));
  if (!shown.length) {
    return '<div class="pr-opt-empty">' + T(left.length ? 'No match' : 'No pool proxies left to exclude') + '</div>';
  }
  return shown.map(p => {
    const host = maskProxyLabel(p).replace(/^[a-z0-9]+:\/\//i, '').split(/[\/?#]/)[0];
    return '<div class="pr-opt" data-kind="' + esc(kind) + '" data-proxy="' + esc(p) + '"' +
      ' onmousedown="event.preventDefault()" onclick="ppRulePick(this.dataset.kind,this.dataset.proxy)">' +
      '<span>' + esc(egLabel(p)) + '</span><span class="pr-opt-host">' + esc(host) + '</span></div>';
  }).join('');
}

// prExSorted 卡片已排除条目按代理池顺序输出：暂存态是"代理 -> 数组"的追加
// 语义（新 pick 的 push 到尾部），直接渲染会按加入次序排；以 proxyListCache
// （池序）为骨架过滤一遍，chips 与候选菜单/绑定下拉同一顺序可对照。
function prExSorted(ex) {
  const inSt = p => ex.indexOf(p) >= 0;
  const sorted = proxyListCache.filter(inSt);
  // 池外残留（后端还有、池里已删的条目）不展示也不回存，与旧口径一致
  return sorted;
}

// prCard 单个平台/子平台卡片：标题行（名称 + 上限 + 排除直连开关）+ 标签输入框。
function prCard(leaf, s) {
  const k = leaf.key;
  const exSorted = prExSorted(s.ex);
  const chips = exSorted.map((p, i) =>
    '<span class="pr-chip" title="' + esc(egLabel(p)) + '">' + esc(egLabel(p)) +
    '<button type="button" data-kind="' + esc(k) + '" data-proxy="' + esc(encodeURIComponent(p)) + '"' +
    ' onmousedown="event.preventDefault()" onclick="ppRuleDelEx(this.dataset.kind,decodeURIComponent(this.dataset.proxy))"' +
    ' title="' + esc(T('remove')) + '">×</button></span>').join('');
  const q = prActiveKind === k ? prQuery : '';
  const menu = prMenuRows(k, s);
  return '<div class="pr-card' + (leaf.sub ? ' pr-card-sub' : '') + '">' +
    '<div class="pr-card-head">' +
      '<span class="pr-name" title="' + esc(leaf.prefix ? k + ' · ' + leaf.prefix : k) + '">' + esc(leaf.label) + '</span>' +
      '<span class="pr-ctl">' +
        '<span class="pr-capbox"><span class="pr-unit">' + T('max_reuse_per_proxy') + '</span>' +
        '<input class="pr-cap" id="ppCap-' + esc(k) + '" type="number" min="0" step="1" placeholder="1" value="' + (s.cap || 1) + '"' +
        ' oninput="ppRuleCapInput(\'' + esc(k) + '\',this.value)">' +
        '<span class="pr-unit">' + T('times') + '</span></span>' +
        '<label class="pr-switch" title="' + esc(T('exclude_direct')) + '"><input type="checkbox"' + (s.dx ? ' checked' : '') +
        ' onchange="ppRuleToggleDirect(\'' + esc(k) + '\',this.checked)"><span>' + esc(T('exclude_direct')) + '</span></label>' +
      '</span>' +
    '</div>' +
    '<div class="pr-anchor">' +
      '<div class="pr-tagbox" onclick="ppRuleFocus(\'' + esc(k) + '\')">' + chips +
        '<input class="pr-tagin" id="prTagIn-' + esc(k) + '" value="' + esc(q) + '"' +
        ' placeholder="' + esc(chips ? '' : T('search_and_add_a_proxy')) + '"' +
        ' onfocus="ppRuleFocus(\'' + esc(k) + '\')" oninput="ppRuleInput(\'' + esc(k) + '\',this.value)"' +
        ' onkeydown="ppRuleKey(event,\'' + esc(k) + '\')">' +
      '</div>' +
      (prActiveKind === k ? '<div class="pr-menu">' + menu + '</div>' : '') +
    '</div>' +
    '</div>';
}

function renderProxyRules() {
  const tb = _('ppRulesBody');
  if (!tb) return;
  // Other 子平台清单来自 /other/config：未加载时先拉一次再渲染（只拉一次，
  // 失败则退化为只有 6 个基础平台，不阻塞其余模块）。
  if (!otherConfig) {
    if (!tb.dataset.loading) {
      tb.dataset.loading = '1';
      tb.innerHTML = '<div class="pr-none" style="padding:10px 12px">Loading...</div>';
      loadOtherConfig().then(() => { ppRulesCache = null; renderProxyRules(); renderZoneRealms(); })
        .catch(() => { otherConfig = { platforms: [] }; ppRulesCache = null; renderProxyRules(); });
    }
    return;
  }
  const st = ppRulesState();
  const leaves = ruleLeaves();
  const base = leaves.filter(l => !l.sub);
  const subs = leaves.filter(l => l.sub);
  const groupHead = '<div class="pr-group-head" onclick="ppRuleToggleGroup()">' +
      '<svg class="pr-chev" viewBox="0 0 24 24"><path d="M9 6l6 6-6 6"/></svg>' +
      '<span class="pr-group-name">Other</span>' +
      '<span class="pr-group-meta">' + (subs.length
        ? subs.length + T('sub_platform_s_each_configured_separately')
        : T('no_sub_platform_yet')) + '</span>' +
    '</div>';
  tb.innerHTML =
    '<div class="pr-grid">' + base.map(l => prCard(l, st[l.key])).join('') + '</div>' +
    '<div class="pr-group' + (prOtherOpen ? ' open' : '') + '">' + groupHead +
      (prOtherOpen && subs.length
        ? '<div class="pr-group-body">' + subs.map(l => prCard(l, st[l.key])).join('') + '</div>' : '') +
    '</div>';
  if (prActiveKind) {
    const inp = _('prTagIn-' + prActiveKind);
    if (inp) { inp.focus(); inp.setSelectionRange(inp.value.length, inp.value.length); }
    prMenuPlace();
  }
  // 卡片增删会改变「已在所有平台排除」的集合，批量追加框的回显 chips 随之同步
  ppBulkSyncChips();
}

function ppRuleToggleGroup() { prOtherOpen = !prOtherOpen; renderProxyRules(); }
// prMenuPlace 候选菜单展开尺寸双约束（2026-11-20）：可用高度 = min(视口底,
// 规则区 section 底) − 菜单顶 − 8px——菜单永远完整落在规则区/视口内，不越界
// 盖到别的区域，候选在菜单内部滚动；区内下方空间不足且上方垫层够时翻到输入
// 框上方（同样被 section 顶边钳制）。注入/就地刷新两条路径都要重测。
function prMenuPlace() {
  const menu = document.querySelector('.pr-anchor > .pr-menu');
  if (!menu || !menu.parentElement) return;
  const anchor = menu.parentElement;
  const sec = menu.closest('.section');
  anchor.classList.remove('drop-up');
  menu.style.maxHeight = '';
  const r = anchor.getBoundingClientRect();
  const secTop = sec ? sec.getBoundingClientRect().top : 0;
  const secBottom = sec ? sec.getBoundingClientRect().bottom : window.innerHeight;
  const limit = Math.min(window.innerHeight, secBottom) - 8;
  const want = Math.min(menu.scrollHeight, 220);
  const below = limit - r.bottom;
  // 视口上沿也计入钳制：section 顶滚出视口后 secTop 为负，above 会被放大
  // 到上千像素（2026-11-21 实测最后一行下拉撑满整屏且顶部溢出）。
  const above = r.top - Math.max(0, secTop) - 12;
  if (below < Math.min(want, 80) && above > below) anchor.classList.add('drop-up');
  let avail = anchor.classList.contains('drop-up') ? above : below;
  // 统一固定上限：所有规则下拉同一高度、内部滚动，任何方向不溢出视口。
  avail = Math.min(avail, 280, window.innerHeight - 40);
  menu.style.maxHeight = Math.max(96, Math.round(avail)) + 'px';
}
function ppRuleFocus(kind) {
  if (prActiveKind !== kind) { prActiveKind = kind; prQuery = ''; }
  renderProxyRules();
}
// ppRuleInput 输入时只刷新候选菜单（prMenuRows），绝不重建输入框节点——
// 旧实现每个键都 renderProxyRules 重建整个网格：快速输入丢键、中文输入法
// 组合被打断，体感即「打好几个字符搜索才生效」。焦点在别的卡片时才走全量
// 渲染收口（正常输入路径焦点必然已在本卡片）。
function ppRuleInput(kind, v) {
  prQuery = v;
  if (prActiveKind !== kind) { prActiveKind = kind; renderProxyRules(); return; }
  const inp = _('prTagIn-' + kind);
  const menu = inp ? inp.closest('.pr-card').querySelector('.pr-menu') : null;
  if (!menu) { renderProxyRules(); return; }
  menu.innerHTML = prMenuRows(kind, ppRulesState()[kind]);
  prMenuPlace();
}
function ppRulePick(kind, proxy) {
  if (!proxy) return;
  const st = ppRulesState();
  if (!st[kind]) return;
  if (st[kind].ex.indexOf(proxy) < 0) st[kind].ex.push(proxy);
  prActiveKind = kind; prQuery = '';
  renderProxyRules();
}
function ppRuleKey(ev, kind) {
  const st = ppRulesState()[kind];
  if (!st) return;
  if (ev.key === 'Escape') { prActiveKind = ''; prQuery = ''; renderProxyRules(); return; }
  if (ev.key === 'Backspace' && !prQuery && st.ex.length) {
    st.ex.pop(); renderProxyRules(); return;
  }
  if (ev.key === 'Enter') {
    ev.preventDefault();
    const q = prQuery.toLowerCase();
    const cand = proxyListCache.filter(p => p !== EGRESS_DIRECT && st.ex.indexOf(p) < 0 &&
      egSearchText(p).includes(q));
    if (cand.length) ppRulePick(kind, cand[0]);
  }
}
function ppRuleCapInput(kind, v) {
  const st = ppRulesState()[kind];
  if (st) st.cap = parseInt(v, 10) || 0;
}
function ppRuleToggleDirect(kind, on) {
  const st = ppRulesState()[kind];
  if (st) st.dx = !!on;
}
function ppRuleDelEx(kind, proxy) {
  const st = ppRulesState()[kind];
  if (!st || !proxy) return;
  const i = st.ex.indexOf(proxy);
  if (i < 0) return;
  st.ex.splice(i, 1);
  renderProxyRules();
}
// 点卡片外部收起候选菜单（捕获阶段之外的冒泡即可；选项自身已 preventDefault）
document.addEventListener('mousedown', ev => {
  if (!prActiveKind) return;
  const card = ev.target && ev.target.closest ? ev.target.closest('.pr-card') : null;
  const inp = _('prTagIn-' + prActiveKind);
  if (card && inp && card.contains(inp)) return;
  prActiveKind = ''; prQuery = '';
  renderProxyRules();
});

async function saveProxyRules() {
  const st = ppRulesState();
  const exclusions = {}, caps = {};
  ruleLeaves().forEach(r => {
    (st[r.key].ex || []).forEach(p => {
      (exclusions[p] = exclusions[p] || []).push(r.key);
    });
    if (st[r.key].dx) {
      (exclusions[PROXY_RULE_DIRECT_KEY] = exclusions[PROXY_RULE_DIRECT_KEY] || []).push(r.key);
    }
    const el = _('ppCap-' + r.key);
    const cap = el && el.value !== '' ? (parseInt(el.value, 10) || 0) : (st[r.key].cap || 0);
    if (cap > 0) caps[r.key] = cap;
  });
  // 全局排除 = 顶部框暂存集，按池序整表提交（后端再按池规整一次）；空数组 =
  // 显式清空全局集。
  const globals = [];
  proxyListCache.forEach(p => {
    if (ppBulkSel.has(ppAliasOf(p) || p) && globals.indexOf(p) < 0) globals.push(p);
  });
  const af = _('ppAutoFailover');
  try {
    // 快照覆盖统一修（2026-11-26 用户定）：保存前拉服务端最新排除表为基，
    // 本地编辑（相对加载快照的增删）覆盖下发——差分自动写入的新条目不被
    // 本页旧快照清掉。
    const latest = await api('GET', '/opencode/config');
    const merged = {};
    const srv = latest.data.proxyExclusions || {};
    for (const k in srv) merged[k] = srv[k];
    for (const k in exclusions) merged[k] = exclusions[k];
    if (ppRulesLoadSnapshot) {
      for (const k in ppRulesLoadSnapshot) {
        if (!(k in exclusions)) delete merged[k]; // 本地已删除的条目
      }
    }
    await api('POST', '/opencode/config/update', { proxyExclusions: merged, proxyExclusionsAll: globals, proxyBindCaps: caps, zoneRealms: [...zoneRealmsStaged], proxyAutoFailover: af ? af.checked : undefined });
    zoneRealms = [...zoneRealmsStaged];
    toast(T('saved'), 'success');
    loadProxyPool();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

// ===== 批量追加排除（可搜索多选输入框 + 右侧按钮）=====
// 交互与下方各平台卡片的排除代理输入框同款：输入即时过滤候选、Enter 选第一个
// 匹配、Backspace（空查询时）删最后一个 chip、Esc 关闭；选中项以 chips 回显，
// 点右侧「批量追加」一键进入所有平台（含 Other 子平台）卡片的排除列表。与逐
// 卡片点选同一条暂存链路：只改本地 ppRulesCache，点「保存代理排除规则」才落
// 盘；已在所有平台排除的代理无可追加、不进菜单，但以置灰 chip 回显在本框中
// （× = 从所有平台批量取消，同为暂存）。直连不在此列（各卡片的「排除直连」开关单独管）。
const ppBulkSel = new Set();
let ppBulkQuery = '';

// ===== 平台域声明（2026-11-26 用户定，封禁平台同款交互）=====
// 勾选哪些平台可作为 cn 平台：整平台键（acc/key/freepi/zen/other:<slug>）=
// 全部凭据 cn 域；wb 提供 cn/gb 子选项按凭据区域匹配。声明集是 zone
// 兼容判定中凭据有效域的唯一来源（declaredRowRealm），未声明 = 无域 =
// 不用保留出口。点选/去选只改暂存集，「保存」整表下发落盘。
// 声明菜单（2026-11-26 用户定）：全部行带勾选框；WorkBuddy/Other
// 为父级——父级勾选 = 全选其子级，取消 = 全不选，部分子级选中呈半选态；
// 无子级的平台（Cline/OpenCode/FreePI）单勾选框 = 全部凭据国内域。声明集
// 是凭据有效域的唯一来源（declaredRowRealm），未声明 = 无域 = 国内出口当
// 普通出口用。点选/去选只改暂存集，「保存」整表下发落盘。
let zoneRealmsStaged = new Set();
// 组序 = 平台展示顺序单一口径（2026-12-01 用户定）：Cline → FreePI → OpenCode
// → WorkBuddy → Loomy → XhxWork → TraeWork → Other。
function zoneRealmGroups() {
  return [
    { key: 'acc', label: 'Cline' },
    { key: 'freepi', label: 'FreePI' },
    { key: 'key', label: 'OpenCode' },
    { group: 'WorkBuddy', children: [{ key: 'wb:cn', label: '国内', chip: 'WorkBuddy国内' }, { key: 'wb:gb', label: '国际', chip: 'WorkBuddy国际' }] },
    { key: 'loomy', label: 'Loomy' },
    { key: 'xhxwork', label: 'XhxWork' },
    { group: 'TraeWork', children: [{ key: 'traework:cn', label: '国内', chip: 'TraeWork国内' }, { key: 'traework:gb', label: '国际', chip: 'TraeWork国际' }] },
    { group: 'Other', children: ((otherConfig && otherConfig.platforms) || []).map(p => ({ key: 'other:' + p.slug, label: p.name || p.slug })) }
  ];
}
function zoneRealmChildKeys(it) { return (it.children || []).map(c => c.key); }
// zoneRealmLabelOf chip 标签：子级带平台父级前缀（WorkBuddy国内——裸"国内"
// 分不清是谁的，2026-11-26 用户定）；菜单行仍用短标签（有父级标题上下文）。
function zoneRealmLabelOf(key) {
  for (const it of zoneRealmGroups()) {
    if (it.key === key) return it.label;
    for (const c of (it.children || [])) if (c.key === key) return c.chip || c.label;
  }
  // 旧 TraeWork 引擎键（存量声明）按平台别名显示。
  if (key === 'trae:cn') return 'TraeWork国内';
  if (key === 'trae:gb') return 'TraeWork国际';
  return key.indexOf('other:') === 0 ? key.slice(6) : key;
}
function renderZoneRealms() {
  const chips = _('zoneRealmChips'), menu = _('zoneRealmMenu');
  if (!chips || !menu) return;
  const groups = zoneRealmGroups();
  // chips：按菜单顺序（组序）渲染暂存键，与下拉一致（2026-11-26 用户定）；
  // 分组未含的暂存键（otherConfig 未加载）兜底追加——不丢 chip。
  const chipHtml = k =>
    '<span class="pr-chip" title="' + esc(k) + '">' + esc(zoneRealmLabelOf(k)) +
    '<button type="button" onclick="event.stopPropagation();stageZoneRealm(\'' + esc(k) + '\',false)" title="' + esc(T('remove')) + '">×</button></span>';
  const ordered = [];
  groups.forEach(it => {
    (it.children ? zoneRealmChildKeys(it) : [it.key]).forEach(k => {
      if (zoneRealmsStaged.has(k)) ordered.push(k);
    });
  });
  [...zoneRealmsStaged].forEach(k => { if (ordered.indexOf(k) < 0) ordered.push(k); });
  chips.innerHTML = ordered.map(chipHtml).join('');
  // 菜单：父级 + 子级统一勾选框样式，子级缩进。
  let html = '';
  groups.forEach((it, gi) => {
    if (it.children) {
      html += '<label class="pb-row" style="font-weight:600">' +
        '<input type="checkbox" data-zr-parent="' + gi + '" onchange="toggleZoneRealmGroup(' + gi + ', this.checked)">' +
        '<span>' + esc(it.group) + '</span></label>';
      it.children.forEach(c => {
        html += '<label class="pb-row pb-row-sub">' +
          '<input type="checkbox"' + (zoneRealmsStaged.has(c.key) ? ' checked' : '') +
          ' data-zr="' + esc(c.key) + '" onchange="stageZoneRealm(this.dataset.zr, this.checked)">' +
          '<span>' + esc(c.label) + '</span></label>';
      });
    } else {
      html += '<label class="pb-row">' +
        '<input type="checkbox"' + (zoneRealmsStaged.has(it.key) ? ' checked' : '') +
        ' data-zr="' + esc(it.key) + '" onchange="stageZoneRealm(this.dataset.zr, this.checked)">' +
        '<span>' + esc(it.label) + '</span></label>';
    }
  });
  menu.innerHTML = html;
  // 父级态回写：全选勾、部分选中半选、全不选空。
  menu.querySelectorAll('input[data-zr-parent]').forEach(inp => {
    const it = groups[Number(inp.dataset.zrParent)];
    const keys = zoneRealmChildKeys(it);
    const on = keys.filter(k => zoneRealmsStaged.has(k)).length;
    inp.checked = keys.length > 0 && on === keys.length;
    inp.indeterminate = on > 0 && on < keys.length;
  });
}
function toggleZoneRealmGroup(gi, on) {
  const it = zoneRealmGroups()[gi];
  if (!it || !it.children) return;
  zoneRealmChildKeys(it).forEach(k => { if (on) zoneRealmsStaged.add(k); else zoneRealmsStaged.delete(k); });
  renderZoneRealms();
}
function toggleZoneRealmMenu(ev) {
  ev.stopPropagation();
  pbMenuToggle(_('zoneRealmMenu'), _('zoneRealmBox'), renderZoneRealms);
}
function stageZoneRealm(key, on) {
  if (on) zoneRealmsStaged.add(key); else zoneRealmsStaged.delete(key);
  renderZoneRealms();
}
// 声明暂存随「保存配置」统一下发（2026-11-26 用户定：声明区无独立保存按钮）。
function resetZoneRealms() {
  zoneRealmsStaged = new Set(zoneRealms);
  renderZoneRealms();
}
// ppBulkBoxClick 点框任意处 = 聚焦输入框并开菜单；已开时点框空白处收起
// （2026-11-19 用户定 toggle 语义），点 chip 只聚焦不收起。
// 焦点先于 click：第一次点击时 onfocus 已把菜单打开，随后的 click 若直接
// toggle 会「开了又关」（2026-11-20 修闪关）——刚打开（<300ms）的跟随
// click 只聚焦不收起，真正想收起的第二次点击此刻焦点已在内、无 focus
// 事件，正常走 toggle。
function ppBulkBoxClick(ev) {
  ev.stopPropagation();
  const menu = _('ppBulkMenu');
  if (!pbMenuIsOpen(menu)) { ppBulkOpenMenu(true); return; }
  if (Date.now() - pbMenuOpenedAt < 300) {
    const i = _('ppBulkIn'); if (i) i.focus();
    return;
  }
  if (ev.target && ev.target.closest && ev.target.closest('.pr-chip')) {
    const i = _('ppBulkIn'); if (i) i.focus();
    return;
  }
  pbMenuHide(menu);
}
function ppBulkFocus() {
  if (!pbMenuIsOpen(_('ppBulkMenu'))) ppBulkOpenMenu(false);
}
// ppBulkOpenMenu 开菜单（重置查询串）并按需聚焦输入框；菜单挂 body（pbMenuToggle）
function ppBulkOpenMenu(focusInput) {
  ppBulkQuery = '';
  const inp = _('ppBulkIn');
  if (inp) inp.value = '';
  pbMenuToggle(_('ppBulkMenu'), _('ppBulkBox'), ppBulkRenderMenu);
  if (focusInput && pbMenuIsOpen(_('ppBulkMenu'))) {
    const i = _('ppBulkIn');
    if (i) i.focus();
  }
}
function ppBulkInput(v) {
  ppBulkQuery = v;
  const menu = _('ppBulkMenu');
  if (!pbMenuIsOpen(menu)) {
    pbMenuToggle(menu, _('ppBulkBox'), ppBulkRenderMenu);
    if (pbMenuIsOpen(menu)) { const i = _('ppBulkIn'); if (i) i.focus(); }
  } else {
    ppBulkRenderMenu();
  }
}
// 键盘：Enter 选第一个匹配候选；空查询 Backspace 删最后一个 chip；Esc 关闭
function ppBulkKey(ev) {
  if (ev.key === 'Escape') {
    pbMenuHide(_('ppBulkMenu'));
    ppBulkQuery = '';
    const i = _('ppBulkIn');
    if (i) i.value = '';
    return;
  }
  if (ev.key === 'Backspace' && !ppBulkQuery && ppBulkSel.size) {
    const last = [...ppBulkSel].pop();
    ppBulkSel.delete(last);
    ppBulkSyncChips();
    ppBulkRenderMenu();
    return;
  }
  if (ev.key === 'Enter') {
    ev.preventDefault();
    const q = ppBulkQuery.toLowerCase();
    const st = ppRulesState();
    const leaves = ruleLeaves();
    const cand = proxyListCache.find(p => p !== EGRESS_DIRECT && !ppBulkSel.has(ppAliasOf(p) || p) &&
      !leaves.every(l => (st[l.key].ex || []).indexOf(p) >= 0) &&
      egLabel(p).toLowerCase().indexOf(q) >= 0);
    if (cand) {
      ppBulkPick(cand, true);
      ppBulkQuery = '';
      const i = _('ppBulkIn');
      if (i) i.value = '';
      ppBulkRenderMenu();
    }
  }
}
// ppBulkEverywhere 已在所有平台（含 Other 子平台）排除列表里的池内代理
// （直连不参与——它由各卡片的「排除直连」开关单独管）。
// ppBulkSyncChips 顶部框 = 全局排除暂存（2026-11-24 用户定）：框内 chips 即
// 全局集，× 移除，点「保存代理排除规则」落盘；以代理池顺序为骨架输出，
// 池外残留（后端还有、池里已删的条目）兜底排在最后。
function ppBulkSyncChips() {
  const chips = _('ppBulkChips');
  if (!chips) return;
  const chipOf = p => '<span class="pr-chip pr-chip-sel" title="' + esc(egLabel(p)) + '"><span>' + esc(egLabel(p)) + '</span>' +
    '<button type="button" onclick="event.stopPropagation();ppBulkPick(decodeURIComponent(this.dataset.pp),false)" data-pp="' + esc(encodeURIComponent(p)) + '" title="' + esc(T('remove')) + '">×</button></span>';
  const out = [];
  // 裸备注名键（无 #）ppAliasOf 返回空——整串视作备注名比对（与后端
  // IdxInPool 同口径，2026-11-26 修：此前 5 个别名键全被误判"不在池"重复渲染）。
  const inPoolByIdentity = p => {
    const ka = ppAliasOf(p) || p;
    return proxyListCache.indexOf(p) >= 0 || proxyListCache.some(x => (ppAliasOf(x) || x) === ka);
  };
  proxyListCache.forEach(p => { if (ppBulkSel.has(ppAliasOf(p) || p)) out.push(chipOf(p)); });
  // 暂存但不在池的条目（别名口径判定——URL 精确比对会把别名键误判为不在池
  // 而重复渲染，2026-11-26 修）。
  ppBulkSel.forEach(p => { if (!inPoolByIdentity(p)) out.push(chipOf(p)); });
  chips.innerHTML = out.join('');
}
// ppBulkReset 复位：丢弃代理排除规则区（含全局排除框）的全部暂存修改，按服务端
// 上次保存的状态重绘。与账号表/封禁平台的 Discard 同语义——只丢暂存，不动落盘。
async function ppBulkReset() {
  ppBulkSel.clear();
  resetZoneRealms(); // 声明暂存一并复位（与排除卡同区共用 Discard）
  ppBulkQuery = '';
  prActiveKind = '';
  prQuery = '';
  const i = _('ppBulkIn');
  if (i) i.value = '';
  pbMenuHide(_('ppBulkMenu'));
  try { await loadProxyListCache(); } catch (e) { /* 拉取失败就用现有缓存重建 */ }
  ppRulesCache = null;
  renderProxyRules();
  toast(T('staged_selections_reset'), 'info');
}
// ppBulkRenderMenu 候选 = 池内未入选代理（已入选项已是 chip，不再进菜单），
// 按 egLabel/原始串包含查询串过滤。
// 行为对齐各平台卡片菜单：无勾选框，整行点击即选中，右侧标注 host。
function ppBulkRenderMenu() {
  const menu = _('ppBulkMenu');
  if (!menu) return;
  const q = ppBulkQuery.toLowerCase();
  const rows = proxyListCache
    .filter(p => p !== EGRESS_DIRECT && !ppBulkSel.has(ppAliasOf(p) || p))
    .filter(p => !q || egSearchText(p).includes(q))
    .map(p => {
      const host = maskProxyLabel(p).replace(/^[a-z0-9]+:\/\//i, '').split(/[\/?#]/)[0];
      return '<div class="pb-row" style="justify-content:space-between" data-bulk="' + esc(p) + '" onclick="ppBulkPick(this.dataset.bulk, true)">' +
        '<span>' + esc(egLabel(p)) + '</span><span class="pr-opt-host">' + esc(host) + '</span></div>';
    }).join('');
  menu.innerHTML = (rows || '<div class="pr-opt-empty">' + T(q ? 'No match' : 'No pool proxies left to exclude') + '</div>');
}
function ppBulkPick(p, on) {
  if (on) ppBulkSel.add(p); else ppBulkSel.delete(p);
  ppBulkSyncChips();
  ppBulkRenderMenu();
}
// 点击外部收起（菜单挂在 body 下，box 判断用框元素）
document.addEventListener('click', ev => {
  const menu = _('ppBulkMenu');
  if (!pbMenuIsOpen(menu)) return;
  if (detachedIn(menu, ev.target)) return;
  const box = _('ppBulkBox');
  if (box && box.contains(ev.target)) return;
  pbMenuHide(menu);
});

// triggerProxySubUpdate 代理池"立即更新"按钮：立即执行一次订阅刷新任务
// （与 cron 定时同一条链路），结果显示在按钮下方，5s 后自动清除。
async function triggerProxySubUpdate() {
  const btn = _('ppSubUpdateBtn'), el = _('ppSubUpdateResult');
  btn.disabled = true;
  el.textContent = T('updating');
  try {
    const r = await api('POST', '/proxypool/subscription/update');
    el.innerHTML = '<span style="color:var(--accent2)">' + fmtSubUpdMsg(r.message) + '</span>';
  } catch (e) {
    el.innerHTML = '<span style="color:var(--danger)">' + esc(e.message) + '</span>';
  }
  btn.disabled = false;
  setTimeout(() => { el.textContent = ''; }, 8000);
  // 上面的提示只是一行文字，代理列表仍是点击前的旧快照——后端即便已整池替换，
  // 列表不重绘用户就看不到新池（观感像"点了没生效"，只能手动 F5）。这里必须
  // 重绘一次。只重绘代理池区：refreshBindingTables 会丢弃其他标签页的暂存编辑，
  // 而订阅刷新本身不改变绑定，没必要牵连。
  try { await loadProxyPool(); } catch (e) { /* 重绘失败不影响上面的结果提示 */ }
}

// saveGlobalPolicy 统一保存各平台的全局走池开关：一次点击依次下发
// Cline（/config/update）与 OpenCode / WorkBuddy / Other
// （/opencode/config/update、/other/config/update）。
async function saveGlobalPolicy() {
  try {
    await api('POST', '/config/update', { clineUseProxies: _('ppCline').value === 'true' });
    await api('POST', '/opencode/config/update', { zenUseProxies: _('ppZen').value === 'true', workbuddyUseProxies: _('ppWb').value === 'true' });
    await api('POST', '/traework/config/update', { useProxies: _('ppTraework').value === 'true' });
    await api('POST', '/xhxwork/config/update', { useProxies: _('ppXhxwork').value === 'true' });
    await api('POST', '/loomy/config/update', { useProxies: _('ppLoomy').value === 'true' });
    await api('POST', '/other/config/update', { useProxies: _('ppOther').value === 'true' });
    await api('POST', '/freepi/config/update', { useProxies: _('ppFreepi').value === 'true' });
    toast(T('saved'), 'success');
    loadProxyPool();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

// saveIsolationOptions 保存代理隔离区的两项：隔离模式 + 备用代理开关。两字段同在
// zen 配置但分两次请求下发——PROXY_ISOLATION=true 锁定面板时后端会整体拒绝携带
// proxyIsolation 的请求，分开才能让备用代理开关在锁定态照常保存（锁定态下拉框
// disabled，跳过第一笔）。备用代理开关联动绑定表重绘，保存失败回滚勾选。
// loadAccountStrategy 回显账号轮转策略(网关设置页)。env POOL_STRATEGY 设置时
// 后端以 env 为准,下拉置只读并给出说明——不留会撒谎的控件。
async function loadAccountStrategy() {
  const sel = _('ppAccountStrategy');
  if (!sel) return;
  try {
    const d = await api('GET', '/opencode/config');
    const c = d.data || {};
    sel.value = c.strategy || 'round_robin';
    if (c.strategyEnvLocked) {
      sel.disabled = true;
      _('ppAccountStrategyHint').innerHTML = '<span style="color:var(--warning,#eab308)">' + T('strategy_env_locked_hint') + '</span>';
    } else {
      sel.disabled = false;
      _('ppAccountStrategyHint').textContent = '';
    }
  } catch (e) { /* 面板首屏容错:读不到就保持默认选项 */ }
}

// saveAccountStrategy 保存账号选号策略(与后端 handleZenConfigUpdate 的 strategy 同键)。
// env POOL_STRATEGY 设置时后端拒绝、控件已置只读,这里只在可写时提交。
async function saveAccountStrategy() {
  const sel = _('ppAccountStrategy');
  if (!sel || sel.disabled) return;
  try {
    await api('POST', '/opencode/config/update', { strategy: sel.value });
    toast(T('saved'), 'success');
    loadAccountStrategy();
  } catch (e) {
    toast(T('save_failed') + e.message, 'error');
    loadProxyPool();
  }
}
// ---- 工具改名（封禁平台同款点选下拉）----
// trStaged 暂存勾选集。
let trStaged = new Set();
function trPlatOptions() {
  // 与平台展示顺序单一口径一致。
  return [
    { key: 'cline', label: 'Cline' },
    { key: 'freepi', label: 'FreePI' },
    { key: 'zen', label: 'OpenCode' },
    { key: 'workbuddy', label: 'WorkBuddy' },
    { key: 'loomy', label: 'Loomy' },
    { key: 'xhxwork', label: 'XhxWork' },
    { key: 'traework', label: 'TraeWork' },
    { key: 'other', label: 'Other' },
  ];
}
function renderToolRename() {
  const chips = _('trPlatChips'), menu = _('trPlatMenu');
  if (!chips || !menu) return;
  const opts = trPlatOptions();
  chips.innerHTML = opts.filter(o => trStaged.has(o.key)).map(o =>
    '<span class="pr-chip"><span>' + esc(o.label) + '</span>' +
    '<button type="button" onclick="event.stopPropagation();stageToolRename(\'' + esc(o.key) + '\',false)">×</button></span>'
  ).join('');
  menu.innerHTML = opts.map(o =>
    '<label class="pb-row">' +
      '<input type="checkbox"' + (trStaged.has(o.key) ? ' checked' : '') +
      ' data-tr="' + esc(o.key) + '" onchange="stageToolRename(this.dataset.tr, this.checked)">' +
      '<span>' + esc(o.label) + '</span>' +
    '</label>').join('');
}
function toggleToolRenameMenu(ev) {
  ev.stopPropagation();
  pbMenuToggle(_('trPlatMenu'), _('trPlatBox'), renderToolRename);
}
function stageToolRename(key, on) {
  if (on) trStaged.add(key); else trStaged.delete(key);
  renderToolRename();
}

// loadToolRename 读取工具改名全局配置（GET /admin/api/config 的 toolRename 段）。
async function loadToolRename() {
  try {
    const d = await api('GET', '/config');
    const tr = (d.data || {}).toolRename || {};
    const p = tr.platforms || {};
    _('trPrefix').value = tr.prefix || '';
    trStaged = new Set(trPlatOptions().filter(o => p[o.key]).map(o => o.key));
    renderToolRename();
  } catch (e) { /* 面板首屏容错:读不到就保持默认 */ }
}

// saveToolRename 保存工具改名全局配置（POST /admin/api/config/update）。
// 前缀非法时后端 400，api() 会把 error 透传到 toast。
async function saveToolRename() {
  const body = { toolRename: {
    prefix: (_('trPrefix').value || '').trim(),
    platforms: {
      cline: trStaged.has('cline'),
      freepi: trStaged.has('freepi'),
      zen: trStaged.has('zen'),
      traework: trStaged.has('traework'),
      xhxwork: trStaged.has('xhxwork'),
      workbuddy: trStaged.has('workbuddy'),
      loomy: trStaged.has('loomy'),
      other: trStaged.has('other'),
    },
  } };
  try {
    await api('POST', '/config/update', body);
    toast(T('saved'), 'success');
    loadToolRename();
  } catch (e) {
    toast(T('save_failed') + e.message, 'error');
  }
}
async function saveIsolationOptions() {
  const iso = _('ppIsolation');
  if (!iso.disabled) {
    try {
      await api('POST', '/opencode/config/update', { proxyIsolation: iso.value === 'true' });
    } catch (e) { toast(T('save_failed') + e.message, 'error'); return; }
  }
  const cb = _('ppBackupEnabled');
  try {
    await api('POST', '/opencode/config/update', { backupProxyEnabled: cb.checked });
    backupProxyOn = cb.checked;
    toast(T('saved'), 'success');
    loadProxyPool();
    refreshBindingTables();
  } catch (e) {
    cb.checked = !cb.checked;  // 保存失败回滚勾选
    toast(T('save_failed') + e.message, 'error');
  }
}

// refreshBindingTables 按当前 backupProxyOn 重绘绑定表：只刷新已经渲染过行的
// 表（标签页是惰性加载的，没打开过的保持未加载）。行内的暂存改动会被丢弃，
// 与"复位"同语义 —— 开关是全局设置，重绘比就地改 DOM 更不容易出现半更新。
function refreshBindingTables() {
  if (_('accountTableBody') && _('accountTableBody').querySelector('.eg-input')) loadAccounts();
  if (_('ocKeysBody') && _('ocKeysBody').querySelector('.eg-input')) loadOcConfig();
  if (_('wbAccountsBody') && _('wbAccountsBody').querySelector('.eg-input')) loadWorkbuddyAccounts();
  if (_('otherKeysBody') && _('otherKeysBody').querySelector('.eg-input')) loadOtherConfig();
}

// loadOcModels 只维护探测模型下拉（模型列表本体已并入网关设置的可用模型区）。
async function loadOcModels() {
  try {
    const d = await api('GET', '/opencode/models');
    const models = d.data.models || [];
    const sel = _('ocProbeModel');
    if (sel) {
      const prev = sel.value;
      sel.innerHTML = '<option value="">' + T('auto') + '</option>' +
        models.map(m => '<option value="' + esc(m.id) + '">' + esc(m.id) + (m.source === 'live' ? '' : T('seed')) + '</option>').join('');
      if (Array.from(sel.options).some(o => o.value === prev)) sel.value = prev;
    }
  } catch (e) { /* ignore */ }
}

/* ================= Other (multi sub-platform key pools) ================= */
let otherConfig = null;
let currentOtherSlug = '';
let otherSelectedModels = [];   // 已勾选模型 id（变更即时保存）
let otherKnownModels = [];      // Known = Fetched ∪ Manual
let otherKeySnapshot = {};      // 已保存的绑定/路由快照（id → {main, backup, routing}）
let otherSaveSelectedTimer = null;

function currentOtherPlatform() {
  if (!otherConfig || !currentOtherSlug) return null;
  return (otherConfig.platforms || []).find(p => p.slug === currentOtherSlug) || null;
}

async function loadOtherConfig() {
  let d;
  try { d = await api('GET', '/other/config'); }
  catch (e) { d = { data: { platforms: [], useProxies: null } }; }
  otherConfig = d.data || { platforms: [], useProxies: null };
  const ps = otherConfig.platforms || [];
  const sel = _('otherPlatformSelect');
  const prev = currentOtherSlug;
  // 初始态：value="" 是纯提示项，不对应任何子平台，因此不自动选中第一个。
  sel.innerHTML = ps.length
    ? '<option value="">' + T('select_a_sub_platform_to_view_details') + '</option>' +
      ps.map(p => '<option value="' + esc(p.slug) + '">' + esc(p.name || p.slug) + ' (' + esc(p.prefix) + ')</option>').join('')
    : '<option value="">' + T('no_sub_platform_yet_click_new_sub_platform_to_ad') + '</option>';
  if (ps.length && prev && ps.some(p => p.slug === prev)) currentOtherSlug = prev;
  else currentOtherSlug = '';
  sel.value = currentOtherSlug;
  const p = currentOtherPlatform();
  _('otherPlatformBody').style.display = p ? 'block' : 'none';
  if (!p) {
    _('otherSummary').textContent = ps.length
      ? T('select_a_sub_platform_on_the_left')
      : T('no_sub_platform_yet_click_new_sub_platform_to_ad_1');
    return;
  }
  _('otherSummary').textContent = ps.length + T(' sub-platform(s). Models are exposed as <prefix>:<model-id>');
  _('otherName').value = p.name || '';
  _('otherPrefix').value = p.prefix || '';
  _('otherBaseURL').value = p.baseURL || '';
  _('otherMaxConc').value = p.maxConcurrency || 8;
  _('otherRetries').value = p.retries || 3;
  otherKnownModels = p.models || [];
  otherSelectedModels = p.selectedModels || [];
  if (_('otherLivePrompt') && !_('otherLivePrompt').value) _('otherLivePrompt').value = T('test_message_please_reply_with_hello_only');
  renderOtherModelSelect(otherKnownModels, otherSelectedModels, p.manualModels || []);

  renderOtherKeys(p.keyStates || []);
}

_('otherPlatformSelect').addEventListener('change', function () { currentOtherSlug = this.value; loadOtherConfig(); });

/* ---- 多选下拉：可用模型 ---- */
// applyOtherSnapshot 把后端平台快照同步进内存与 otherConfig 缓存后重渲染
//（2026-11-20：不同步缓存的话，currentOtherPlatform().manualModels 旧值会让
// 刚加/删的手动模型一收一开就丢淡黄状态）
function applyOtherSnapshot(np) {
  if (!np) return;
  otherKnownModels = np.models || [];
  otherSelectedModels = np.selectedModels || [];
  const cp = currentOtherPlatform();
  if (cp) {
    cp.models = otherKnownModels;
    cp.selectedModels = otherSelectedModels;
    cp.manualModels = np.manualModels || [];
  }
  renderOtherModelSelect(otherKnownModels, otherSelectedModels, cp ? cp.manualModels : (np.manualModels || []));
  if (np.keyStates) renderOtherKeys(np.keyStates || []);
}

function renderOtherModelSelect(models, selected, manual) {
  const list = _('otherModelSelectList');
  const manualIds = manual || [];
  // 过期模型（2026-11-20 用户定淡黄标识）：勾选存在但当前目录（上游+手动）
  // 里没有——上游下线不清勾选，这类项补进列表尾部可见、可取消勾选。
  const stale = (selected || []).filter(id => models.indexOf(id) < 0).sort();
  if ((!models || !models.length) && !stale.length) {
    list.innerHTML = '<div class="ms-empty">' + T('no_models_yet_add_manually_or_add_a_key_and_clic') + '</div>';
  } else {
  // 排序（2026-11-20 用户定）：三组——已勾选普通模型最顶；手动添加/过期模型
  // 置顶但位于已勾选模型下方（不管勾选与否，过期项同样参与本组排序）；
  // 未勾选普通模型垫底；组内按目录原序（过期项按字母序在组尾）
  const all = models.concat(stale);
  const rank = m => {
    if (manualIds.indexOf(m) >= 0 || stale.indexOf(m) >= 0) return 1;
    return selected.indexOf(m) >= 0 ? 0 : 2;
  };
  const ordered = all.sort((a, b) => rank(a) - rank(b) || all.indexOf(a) - all.indexOf(b));
    list.innerHTML = ordered.map(m => {
      // 只有手动添加的模型可删；上游同步来的删了会被下次刷新再拉回来。
      const isManual = manualIds.indexOf(m) >= 0;
      const isStale = stale.indexOf(m) >= 0;
      // 手动添加与过期模型都用淡黄字体（2026-11-20 用户定）：一眼区分特殊状态
      const colorStyle = (isManual || isStale) ? 'color:var(--amber,#d9b04a)' : '';
      const del = isManual
        ? '<button class="ms-del" title="' + esc(T('remove_this_manually_added_model')) +
          '" onclick="removeOtherManualModel(\'' + esc(m) + '\', event)">\u00d7</button>'
        : '';
      const title = isStale ? esc(m) + ' — ' + esc(T('stale_model_hint')) : esc(m);
      return '<label class="ms-item" data-id="' + esc(m) + '">' +
        '<input type="checkbox" value="' + esc(m) + '"' + (selected.indexOf(m) >= 0 ? ' checked' : '') +
        ' onchange="onOtherModelToggle(this)"> <span title="' + title + '" style="' + colorStyle + '">' + esc(m) + '</span>' + del + '</label>';
    }).join('');
  }
  _('otherModelSelectToggle').textContent = otherModelSelectSummary();
  _('otherModelSelectSearch').value = '';
}

function otherModelSelectSummary() {
  const n = otherSelectedModels.length;
  // 无模型时给出下一步指引，而非一个无解释的破折号。
  if (!otherKnownModels.length) return T('add_a_credential_then_refresh_models_or_add_one_');
  return n ? n + ' / ' + otherKnownModels.length + T('enabled') : T('none_enabled');
}

// otherProbeModelValue 探测模型：探测显示已从面板移除，但 Test 逻辑不变——
// 未显式指定时一律取第一个已勾选模型（后端 ProbeModel 同口径）。
function otherProbeModelValue() {
  const p = currentOtherPlatform();
  if (p && p.probeModel) return p.probeModel;
  return otherSelectedModels.length ? otherSelectedModels[0] : '';
}

function toggleOtherModelSelect() {
  const panel = _('otherModelSelectPanel');
  const wrap = _('otherModelSelect');
  panel.style.display = panel.style.display === 'none' ? 'block' : 'none';
  if (panel.style.display !== 'block') { wrap.classList.remove('drop-up'); return; }
  // 展开时重排一次，已勾选模型浮顶（保存完成后顺序即确定）。
  const p = currentOtherPlatform();
  renderOtherModelSelect(otherKnownModels, otherSelectedModels, p ? (p.manualModels || []) : []);
  _('otherModelSelectSearch').focus();
  placeOtherModelSelect();
}

// placeOtherModelSelect 下方剩余高度装不下浮层时改为向上展开，
// 否则靠视口底部的列表会被裁掉（面板高度随勾选项数量变化，故每次展开重算）。
function placeOtherModelSelect() {
  const panel = _('otherModelSelectPanel');
  const wrap = _('otherModelSelect');
  wrap.classList.remove('drop-up');
  const below = window.innerHeight - wrap.getBoundingClientRect().bottom;
  if (panel.offsetHeight + 8 > below) wrap.classList.add('drop-up');
}
window.addEventListener('resize', function () {
  if (_('otherModelSelectPanel').style.display === 'block') placeOtherModelSelect();
});

function filterOtherModelSelect() {
  const q = _('otherModelSelectSearch').value.trim().toLowerCase();
  Array.prototype.forEach.call(_('otherModelSelectList').querySelectorAll('.ms-item'), function (el) {
    el.style.display = !q || el.dataset.id.toLowerCase().indexOf(q) >= 0 ? '' : 'none';
  });
}

function onOtherModelToggle(cb) {
  const id = cb.value;
  const i = otherSelectedModels.indexOf(id);
  if (cb.checked && i < 0) otherSelectedModels.push(id);
  if (!cb.checked && i >= 0) otherSelectedModels.splice(i, 1);
  _('otherModelSelectToggle').textContent = otherModelSelectSummary();

  queueSaveOtherSelected();
}

// otherModelBulkSelect 全选/清空（2026-11-19 全选限定可见项；2026-11-20 清空
// 同改）：两者都只作用于当前筛选可见项（无筛选 = 全部模型）。清空原位删除，
// 不重绑 otherSelectedModels——它与平台对象的 selectedModels 是同一数组引用；
// 走与手动勾选同一防抖保存。
function otherModelBulkSelect(all) {
  const q = _('otherModelSelectSearch').value.trim().toLowerCase();
  if (all) {
    Array.prototype.forEach.call(_('otherModelSelectList').querySelectorAll('.ms-item'), el => {
      if (q && el.style.display === 'none') return;
      const id = el.dataset.id;
      if (otherSelectedModels.indexOf(id) < 0) otherSelectedModels.push(id);
    });
  } else {
    const visible = {};
    Array.prototype.forEach.call(_('otherModelSelectList').querySelectorAll('.ms-item'), el => {
      if (q && el.style.display === 'none') return;
      visible[el.dataset.id] = true;
    });
    for (let i = otherSelectedModels.length - 1; i >= 0; i--) {
      if (visible[otherSelectedModels[i]]) otherSelectedModels.splice(i, 1);
    }
  }
  const p = currentOtherPlatform();
  renderOtherModelSelect(otherKnownModels, otherSelectedModels, p ? (p.manualModels || []) : []);
  _('otherModelSelectToggle').textContent = otherModelSelectSummary();
  queueSaveOtherSelected();
}

function queueSaveOtherSelected() {
  if (otherSaveSelectedTimer) clearTimeout(otherSaveSelectedTimer);
  otherSaveSelectedTimer = setTimeout(saveOtherSelected, 300);
}

async function saveOtherSelected() {
  const p = currentOtherPlatform();
  if (!p) return;
  try {
    const r = await api('POST', '/other/models/selected', { slug: p.slug, selected: otherSelectedModels });
    otherSelectedModels = (r.data && r.data.platform && r.data.platform.selectedModels) || otherSelectedModels;
    toast(T('models_updated'), 'success');
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

// otherLiveRequest 用第一个已启用凭据发起一次真实会话，并把上游回复回显。
// 三类前置缺失分别提示：无可用模型 / 无已启用凭据 / 成功失败内容。
async function otherLiveRequest() {
  const p = currentOtherPlatform();
  if (!p) return;
  const prompt = (_('otherLivePrompt') ? _('otherLivePrompt').value : '').trim();
  if (!otherSelectedModels.length) { toast(T('no_available_models'), 'error'); return; }
  const enabled = (p.keyStates || []).filter(k => k.routingEnabled);
  if (!enabled.length) { toast(T('no_available_credentials'), 'error'); return; }
  const btn = _('otherLiveBtn');
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('sending'); }
  try {
    const r = await api('POST', '/other/chat', { slug: p.slug, model: otherProbeModelValue(), prompt: prompt });
    const d = r.data || {};
    toast(T('request_succeeded') + ': ' + (d.reply || T('empty_reply')) + '  [' + d.model + ' · ' + d.keyMask + ' · ' + d.latencyMs + 'ms]', 'success', 12000);
  } catch (e) {
    const d = (e && e.data) || {};
    toast(T('request_failed') + ': ' + (d.reason || e.message), 'error', 12000);
  } finally {
    if (btn) { btn.disabled = false; btn.textContent = T('real_request'); }
  }
}

function refreshOtherModels(btn) {
  const p = currentOtherPlatform();
  if (!p) return;
  // 无凭据无法拉上游目录，先提示再中止。判定用 keyStates —— 平台对象只带这个
  // 字段，没有 p.keys；启用口径 routingEnabled !== false，与后端 RoutingEnabled
  // 缺省 true 一致：全部禁用时同步无意义，后端同样会拒。
  const ks = p.keyStates || [];
  if (!ks.length) { toast(T('add_a_credential_first'), 'error'); return; }
  if (!ks.some(k => k.routingEnabled !== false)) { toast(T('no_available_credentials'), 'error'); return; }
  // 成败判定与提示统一交给 refreshCatalog；这里的 onDone 只做 Other 特有的即时重绘。
  return refreshCatalog(btn, {
    label: p.name || 'Other',
    endpoint: '/other/models/refresh',
    body: { slug: p.slug },
    reload: loadOtherConfig,
    onDone: res => {
      const np = res.data && res.data.sub;   // 后端挂在 data.sub 的平台快照
      if (np) {
        applyOtherSnapshot(np);
        renderOtherKeys(np.keyStates || []);
      }
    }
  });
}

// removeOtherManualModel 删掉一个手动添加的模型（后端同时取消其勾选）。
async function removeOtherManualModel(id, ev) {
  if (ev) { ev.preventDefault(); ev.stopPropagation(); }   // 否则会连带触发 label 勾选
  const p = currentOtherPlatform();
  if (!p || !id) return;
  // 手动模型删了可原样再加回来，不做二次确认；结果由 toast 反馈。
  try {
    const r = await api('POST', '/other/models/manual/delete', { slug: p.slug, model: id });
    const np = r.data && r.data.platform;
    if (np) {
      applyOtherSnapshot(np);
    }
    toast(T('manual_model_removed'), 'success');
  } catch (e) { toast(T('remove_failed') + e.message, 'error'); }
}

async function addOtherManualModel() {
  const p = currentOtherPlatform();
  const input = _('otherManualModel');
  const m = input.value.trim();
  if (!p || !m) { toast(T('enter_a_model_id'), 'error'); return; }
  try {
    const r = await api('POST', '/other/models/manual', { slug: p.slug, model: m });
    const np = r.data && r.data.platform;
    if (np) {
      applyOtherSnapshot(np);
    }
    input.value = '';
    toast(T('added') + ': ' + m, 'success');
  } catch (e) { toast(T('add_failed') + e.message, 'error'); }
}


/* ---- 账号（key）表（与 Other 页同构：DOM diff + 事件委托 + 拖拽） ---- */
function renderOtherKeys(ks) {
  const tb = _('otherKeysBody');
  if (!tb) return;
  // 子平台域（2026-11-26 用户定）：按平台域声明推导（zoneRealms），写入行
  // data-realm，供一键代理/延迟重排的 zone 兼容过滤与 CN 占用保护识别。
  const realm = declaredRowRealm('other:' + currentOtherSlug, '');
  otherKeySnapshot = {};
  // 昵称缓存随每轮渲染重建（index 键，编辑弹窗回显用）
  otNickByIndex = {};
  ks.forEach(k => { if (k.nickname) otNickByIndex[k.index] = k.nickname; });
  const columns = [
    { cell: (k, i) => '<td>' + (i + 1) + '</td>' },
    { cell: k => '<td style="cursor:pointer" title="' + esc(T('edit_account')) + '" data-otr-edit="' + k.index + '">' +
        '<div class="nick-cell"><div class="nick-wrap">' +
          '<span class="nick-name" style="max-width:150px" title="' + esc(k.nickname || k.keyMask) + '">' + esc(k.nickname || k.keyMask) + '</span>' +
        '</div>' +
        '<div class="nick-sub mono" title="' + esc(k.keyMask) + '">' + esc(k.keyMask) + '</div></div></td>' },
    { cell: k => '<td style="text-align:center">' + credCooldownCell(k.cooling, k.cooldownUntil) + '</td>' },
    { cell: k => keyTokensCell(k) },
    { cell: k => keyLastUsedCell(k) },
    { cell: (k, i, c) => c.bind },
    { cell: k => '<td style="white-space:nowrap;text-align:center">' +
        '<button class="btn btn-sm" data-ott="' + k.index + '">' + T('test') + '</button> ' +
        '<button class="btn btn-sm btn-danger" data-otdel="' + k.index + '" title="' + esc(T('delete_this_key')) + '">' + T('delete') + '</button></td>' },
    { cell: k => credRoutingCell('data-otr', k.index, k.routingEnabled !== false) },
  ];
  renderAccountTable(tb, columns, ks, {
    heads: [
      '<th style="width:50px">#</th>',
      '<th style="width:170px" data-i18n="Account">' + T('Account') + '</th>',
      '<th data-i18n="Status">' + T('Status') + '</th>',
      '<th title="' + esc(T('Counted locally by this proxy — not the official free quota')) + '" data-i18n="Today/Total tokens">' + T('Today/Total tokens') + '</th>',
      '<th data-i18n="Last used">' + T('Last used') + '</th>',
      '<th title="' + esc(T('Main exit first, backup as fallback; both down = row skipped (isolation).')) + '" data-i18n="Proxy binding">' + T('Proxy binding') + '</th>',
      '<th style="width:130px;text-align:center" data-i18n="Actions">' + T('Actions') + '</th>',
      '<th style="text-align:center" title="' + esc(T('Routing participation. New rows start disabled — tick Pool to enable.')) + '" data-i18n="Pool">' + T('Pool') + '</th>',
    ],
    rowAttrs: k => 'draggable="true" data-drag-id="' + k.index + '" data-realm="' + esc(realm) + '"',
    ctx: k => {
      const pMain = k.proxyMain || '';
      const pBackup = k.proxyBackup || '';
      const b = credBindCell('other', k.index, pMain, pBackup);
      otherKeySnapshot[k.index] = { main: pMain, backup: b.backup, routing: k.routingEnabled !== false };
      return { bind: b.html };
    },
  });
  tb.onclick = e => {
    const t = e.target.closest('button[data-ott]');
    if (t) { testOtherKey(t.dataset.ott, t); return; }
    const d = e.target.closest('button[data-otdel]');
    if (d) deleteOtherKey(d.dataset.otdel, d);
    const ec = e.target.closest('[data-otr-edit]');
    if (ec) { openOtherKeyEditDialog(parseInt(ec.dataset.otrEdit, 10)); return; }
  };
  tb.onchange = e => {
    const r = e.target.closest('input[data-otr]');
    if (r) markRowDirty(r.closest('tr'), 'other');
  };
}

function stageAllOtherKeysRouting(enabled) {
  let staged = 0, same = 0;
  document.querySelectorAll('#otherKeysBody input[data-otr]').forEach(cb => {
    const snap = otherKeySnapshot[cb.dataset.otr];
    if (snap && snap.routing === enabled) { same++; return; }
    cb.checked = enabled;
    markRowDirty(cb.closest('tr'), 'other');
    staged++;
  });
  stageBatchResult(staged, same, 0);
}
// 清空代理（暂存）：全部 key 清绑定 + 路由全部禁用，与 Other 页同语义
function stageClearOtherKeyProxies() {
  document.querySelectorAll('#otherKeysBody tr').forEach(row => {
    const main = row.querySelector('.eg-input[data-eg="other"][data-slot="main"]');
    if (!main) return;
    let dirty = stageRowBindingClear(row, 'other');
    const cb = row.querySelector('input[data-otr]');
    if (cb && cb.checked) { cb.checked = false; dirty = true; }
    if (dirty) markRowDirty(row, 'other');
  });
}

async function saveOtherKeyEdits() {
  const p = currentOtherPlatform();
  if (!p) return;
  const rows = [...document.querySelectorAll('#otherKeysBody tr')].filter(r => r.querySelector('.eg-input'));
  let changed = 0, failed = 0;
  for (const row of rows) {
    const mainInput = row.querySelector('.eg-input[data-eg="other"][data-slot="main"]');
    const index = Number(mainInput.dataset.egid);
    const main = mainInput.dataset.value || '';
    const rcb = row.querySelector('input[data-otr]');
    const snap = otherKeySnapshot[index] || { main: '', backup: '', routing: true };
    const backup = row.querySelector('.eg-input[data-eg="other"][data-slot="backup"]')?.dataset.value ?? snap.backup;
    try {
      if (main !== snap.main || backup !== snap.backup) {
        await api('POST', '/other/keys/proxy', { slug: p.slug, index: index, main: main, backup: backup });
      }
      if (rcb && rcb.checked !== snap.routing) {
        await api('POST', '/other/keys/routing', { slug: p.slug, index: Number(rcb.dataset.otr), enabled: rcb.checked });
      }
      if (main !== snap.main || backup !== snap.backup || (rcb && rcb.checked !== snap.routing)) changed++;
      row.classList.remove('tr-dirty');
    } catch (e) { failed++; }
  }
  clearDirtyMarks('otherKeysBody', 'otherKeysSaveBtn');
  if (failed) toast(T('save_failed_for') + failed + T('account_s'), 'error');
  else if (!changed) toast(T('no_changes_to_save'), 'info');
  else toast(T('saved'), 'success');
  loadOtherConfig(); loadStats();
}

function resetOtherKeyEdits() {
  clearDirtyMarks('otherKeysBody', 'otherKeysSaveBtn');
  loadOtherConfig();
}

async function deleteOtherKey(id, btn) {
  if (!confirm(T('delete_this_key_1'))) return;
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  try {
    const p = currentOtherPlatform();
    await api('POST', '/other/keys/delete', { slug: p.slug, index: Number(id) });
    toast(T('deleted_1'), 'success');
  } catch (e) {
    toast(T('delete_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
    loadOtherConfig(); loadStats();
  }
}

/* ---- 测试（与 Other 页同构：按钮内 spinner + 结果 toast） ---- */
async function testOtherKey(id, btn) {
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('testing'); }
  try {
    const p = currentOtherPlatform();
    const d = await api('POST', '/other/keys/test', {
      slug: p.slug,
      index: Number(id),
      model: otherProbeModelValue()
    });
    const r = (d.data && d.data) || {};
    const ok = d.success === true;
    const msg = ok
      ? T('test_passed') + (r.latencyMs != null ? ' (' + r.latencyMs + 'ms)' : '') + (r.status === 'active' ? T('cooldown_cleared') : '')
      : T('test_failed') + (r.reason || r.error || '');
    toast(msg, ok ? 'success' : 'error', 6000);
  } catch (e) {
    toast(T('test_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
    loadOtherConfig();
  }
}

async function batchTestOtherKeys() {
  const p = currentOtherPlatform();
  if (!p) return;
  // 网关设置里封禁的平台不对外提供服务——批量测试跑在最外层，只测
  // 当前网关对外提供的服务（2026-11-02 用户定）：封禁平台整平台跳过。
  await fetchPlatformBans();
  if (platformBans.has('other:' + p.slug)) {
    toast(T('platform_is_banned_in_gateway_settings_test_skip'), 'info');
    return { tested: 0, skipped: 0, banned: true };
  }
  const btn = _('otherTestBtn');
  // 2026-11-02 用户定：只测能路由的凭据（路由关闭的 key 请求到不了，跳过），
  // 见 batchTestAccounts 注释。
  const all = Object.keys(otherKeySnapshot);
  const ids = all.filter(id => otherKeySnapshot[id] && otherKeySnapshot[id].routing !== false);
  const skipped = all.length - ids.length;
  if (!ids.length) {
    if (all.length) toast(T('no_routable_credentials'), 'info');
    else toast(T('no_keys_to_test'), 'info');
    return { tested: 0, skipped };
  }
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  let ok = 0, err = 0;
  try {
    for (let i = 0; i < ids.length; i++) {
      if (btn) btn.innerHTML = '<span class="loading"></span>' + (i + 1) + '/' + ids.length;
      try {
        const d = await api('POST', '/other/keys/test', {
          slug: p.slug,
          index: Number(ids[i]),
          model: otherProbeModelValue()
        });
        if (d.success === true) ok++; else err++;
      } catch (e) { err++; }
    }
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
  toast(T('batch_test_done') + ids.length + T('tested') + ok + T('ok') + (err ? T(', ') + err + T('error_1') : '') +
    (skipped ? T(', ') + skipped + T('skipped_unroutable') : ''),
    err ? 'warning' : 'success', 6000);
  loadOtherConfig();
  return { tested: ids.length, skipped };
}

/* ---- 子平台 CRUD / 配置保存 ---- */
function openOtherPlatformDialog() {
  _('opName').value = '';
  _('opPrefix').value = '';
  _('opBaseURL').value = '';
  _('otherPlatformDialog').showModal();
}
function closeOtherPlatformDialog() { _('otherPlatformDialog').close(); }

async function doOtherPlatformCreate() {
  const name = _('opName').value.trim();
  const prefix = _('opPrefix').value.trim().replace(/^:+/, '');
  const baseURL = _('opBaseURL').value.trim().replace(/\/+$/, '');
  if (!name || !prefix) { toast(T('name_and_prefix_are_required'), 'error'); return; }
  try {
    const r = await api('POST', '/other/platforms', { name: name, prefix: prefix, baseURL: baseURL });
    closeOtherPlatformDialog();
    currentOtherSlug = (r.data && r.data.platform && r.data.platform.slug) || '';
    toast(T('sub_platform_created'), 'success');
    loadOtherConfig();
  } catch (e) { toast(T('create_failed') + e.message, 'error'); }
}


/* ---- 子平台管理弹窗：列表 / 删除 / 拖动排序 ---- */
var otherManageDragSlug = '';

function openOtherManageDialog() {
  renderOtherManageList();
  _('otherManageDialog').showModal();
}
function closeOtherManageDialog() { _('otherManageDialog').close(); }

function renderOtherManageList() {
  const box = _('otherManageList');
  if (!box) return;
  const ps = (otherConfig && otherConfig.platforms) || [];
  if (!ps.length) { box.innerHTML = '<div class="mg-empty">' + esc(T('no_sub_platform_yet_click_new_sub_platform_to_ad_1')) + '</div>'; return; }
  box.innerHTML = ps.map(p =>
    '<div class="mg-row" draggable="true" data-slug="' + esc(p.slug) + '">' +
      '<span class="mg-handle" title="' + esc(T('drag_to_reorder')) + '">⣿</span>' +
      '<span class="mg-name">' + esc(p.name || p.slug) + '</span>' +
      '<span class="mg-prefix">' + esc(p.prefix) + '</span>' +
      '<span class="mg-meta" title="' + esc(p.slug + (p.baseURL ? ' · ' + p.baseURL : '')) + '">' + esc(p.slug) + ' · ' + esc(p.baseURL || '') + '</span>' +
      '<button class="btn btn-sm btn-danger" data-del="' + esc(p.slug) + '">' + esc(T('delete')) + '</button>' +
    '</div>').join('');
  // 删除走事件委托：slug 只出现在 HTML 属性里，不拼进 JS 字符串字面量。
  box.querySelectorAll('.mg-row [data-del]').forEach(btn => {
    btn.addEventListener('click', ev => { ev.stopPropagation(); deleteOtherPlatformBySlug(btn.dataset.del); });
  });
  bindOtherManageDrag();
}

function bindOtherManageDrag() {
  const rows = [...document.querySelectorAll('#otherManageList .mg-row')];
  rows.forEach(row => {
    row.addEventListener('dragstart', ev => {
      otherManageDragSlug = row.dataset.slug;
      row.classList.add('dragging');
      ev.dataTransfer.effectAllowed = 'move';
      try { ev.dataTransfer.setData('text/plain', row.dataset.slug); } catch (e) {}
    });
    row.addEventListener('dragend', () => {
      row.classList.remove('dragging');
      rows.forEach(r => r.classList.remove('dragover'));
      otherManageDragSlug = '';
    });
    row.addEventListener('dragover', ev => {
      ev.preventDefault();
      ev.dataTransfer.dropEffect = 'move';
      if (row.dataset.slug === otherManageDragSlug) return;
      row.classList.add('dragover');
    });
    row.addEventListener('dragleave', () => row.classList.remove('dragover'));
    row.addEventListener('drop', ev => {
      ev.preventDefault();
      row.classList.remove('dragover');
      const src = otherManageDragSlug || (ev.dataTransfer ? ev.dataTransfer.getData('text/plain') : '');
      if (!src || src === row.dataset.slug) return;
      const list = _('otherManageList');
      const from = list.querySelector('.mg-row[data-slug="' + (window.CSS && CSS.escape ? CSS.escape(src) : src) + '"]');
      if (!from) return;
      // 以落点行为准：拖到上方则插到它前面，拖到下方则插到它后面。
      const r = row.getBoundingClientRect();
      const after = ev.clientY > r.top + r.height / 2;
      if (after) row.after(from); else row.before(from);
      otherManageDragSlug = '';
    });
  });
}

async function deleteOtherPlatformBySlug(slug) {
  const ps = (otherConfig && otherConfig.platforms) || [];
  const p = ps.find(x => x.slug === slug);
  if (!p) return;
  if (!confirm(T('delete') + ' "' + (p.name || p.slug) + '" (' + p.prefix + ':)? ' + T('all_its_keys_will_be_removed_this_cannot_be_undo'))) return;
  try {
    await api('POST', '/other/platforms/delete', { slug: slug });
    if (currentOtherSlug === slug) currentOtherSlug = '';
    toast(T('deleted_1'), 'success');
    await loadOtherConfig(); loadStats();
    renderOtherManageList();
  } catch (e) { toast(T('delete_failed') + e.message, 'error'); }
}

async function saveOtherPlatformOrder() {
  const slugs = [...document.querySelectorAll('#otherManageList .mg-row')].map(r => r.dataset.slug);
  if (!slugs.length) { closeOtherManageDialog(); return; }
  try {
    await api('POST', '/other/platforms/reorder', { slugs: slugs });
    toast(T('saved'), 'success');
    closeOtherManageDialog();
    await loadOtherConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

async function saveOtherPlatformConfig() {
  const p = currentOtherPlatform();
  if (!p) return;
  const name = _('otherName').value.trim();
  const prefix = _('otherPrefix').value.trim().replace(/^:+/, '');
  const baseURL = _('otherBaseURL').value.trim().replace(/\/+$/, '');
  if (!name || !prefix) { toast(T('name_and_prefix_are_required'), 'error'); return; }
  try {
    await api('POST', '/other/config/update', { slug: p.slug, name: name, prefix: prefix, baseURL: baseURL });
    toast(T('saved'), 'success');
    loadOtherConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

async function saveOtherRateLimit() {
  const p = currentOtherPlatform();
  if (!p) return;
  try {
    await api('POST', '/other/config/update', {
      slug: p.slug,
      maxConcurrency: parseInt(_('otherMaxConc').value, 10) || 8,
      retries: parseInt(_('otherRetries').value, 10) || 3,
    });
    toast(T('saved'), 'success');
    loadOtherConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

/* ---- 添加 key 弹窗 ---- */
function openOtherKeyAddDialog() {
  _('otherKeyAddInput').value = '';
  _('otherKeyAddDialog').showModal();
}
function closeOtherKeyAddDialog() { _('otherKeyAddDialog').close(); }

async function otherKeyAddFromDialog() {
  const p = currentOtherPlatform();
  const text = _('otherKeyAddInput').value.trim();
  if (!p || !text) { toast(T('enter_at_least_one_key'), 'error'); return; }
  // key-----昵称（2026-11-19）：首个「-----」拆分，右侧为昵称（可省）
  const lines = text.split('\n').map(s => s.trim()).filter(Boolean);
  const keys = [], nicks = [];
  lines.forEach(l => {
    let key = l, nick = '';
    const i = l.indexOf('-----');
    if (i > 0) { key = l.slice(0, i); nick = l.slice(i + 5).trim(); }
    keys.push(key); nicks.push(nick);
  });
  try {
    const r = await api('POST', '/other/keys/update', { slug: p.slug, add: keys, nicknames: nicks.reduce((m, n, i) => { if (n) m[keys[i]] = n; return m; }, {}) });
    closeOtherKeyAddDialog();
    const added = (r.data && r.data.added) != null ? r.data.added : keys.length;
    toast(T('added') + ' ' + added + ' ' + T('keys'), 'success');
    loadOtherConfig();
  } catch (e) { toast(T('add_failed') + e.message, 'error'); }
}

// ========== other key 账号编辑弹窗（2026-11-19 账号列改造）==========
let otNickByIndex = {};
let otherEditSnapshot = null;
function openOtherKeyEditDialog(index) {
  const p = currentOtherPlatform();
  if (!p) return;
  otherEditSnapshot = { slug: p.slug, index, keyMask: '' };
  const ks = p.keyStates || [];
  if (ks[index]) otherEditSnapshot.keyMask = ks[index].keyMask || '';
  _('otherKeyEditNick').value = otNickByIndex[index] || '';
  _('otherKeyEditKey').value = '';
  const m = otherEditSnapshot.keyMask;
  _('otherKeyEditKey').placeholder = m.length > 12 ? m.slice(0, 12) : m;
  _('otherKeyEditDialog').showModal();
}
function closeOtherKeyEditDialog() { const d = _('otherKeyEditDialog'); if (d && d.open) d.close(); }
let otherEditCred = { revealed: false, plain: '' };
async function otherEditFetchPlain() {
  if (!otherEditCred.plain) {
    const d = await api('POST', '/other/keys/get', { slug: otherEditSnapshot.slug, index: otherEditSnapshot.index });
    otherEditCred.plain = (d.data && d.data.key) || '';
  }
  return otherEditCred.plain;
}
async function otherEditToggleReveal() {
  const snap = otherEditSnapshot; if (!snap) return;
  const tok = _('otherKeyEditKey');
  if (otherEditCred.revealed) { otherEditCred.revealed = false; tok.value = ''; tok.placeholder = snap.keyMask; return; }
  try { tok.value = await otherEditFetchPlain(); otherEditCred.revealed = true; }
  catch (e) { toast(T('load_failed') + e.message, 'error'); }
}
async function otherEditCopyKey() {
  try { copyText(await otherEditFetchPlain()); }
  catch (e) { toast(T('load_failed') + e.message, 'error'); }
}
async function otherKeyEditFromDialog() {
  const snap = otherEditSnapshot;
  if (!snap) return;
  const btn = _('otherKeyEditSubmit');
  btn.disabled = true;
  try {
    const body = { slug: snap.slug, nickEdits: [{ index: snap.index, nickname: _('otherKeyEditNick').value.trim() }] };
    const newKey = _('otherKeyEditKey').value.trim();
    if (newKey) body.renames = [{ index: snap.index, to: newKey }];
    await api('POST', '/other/keys/update', body);
    toast(T('saved'), 'success');
    closeOtherKeyEditDialog();
    loadOtherConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

/* 点击面板外部收起多选下拉 */
document.addEventListener('click', function (e) {
  const ms = document.getElementById('otherModelSelect');
  if (ms && !ms.contains(e.target)) {
    const panel = _('otherModelSelectPanel');
    if (panel) panel.style.display = 'none';
  }
});



// ========== misakano 面板族三平台（traework/xhxwork/loomy，2026-11-30 接入）==========
// 三平台同为 wb 血统面板（auth 文件账号池 + 引擎进程内托管 + /admin/<x>/ 源面板
// 链接）。本段是三平台共享的 JS：平台差异收进 MK 描述符（tbody id / API 前缀 /
// 路由参数名 / 凭据展示字段），表格渲染/启停/绑定/保存逻辑一份实现。
// 绑定与路由的暂存编辑（markRowDirty 黄底 + Save 提交）与 freepi 同一套体系。
const MK_PLATFORMS = {
  traework: { tbody: 'traeworkAccountsBody', api: '/traework', idField: 'uid', summary: 'traeworkSummary', models: 'traeworkModelsBody', fold: 'credFoldTraework', proxy: true, showRate: true },
  xhxwork:  { tbody: 'xhxworkAccountsBody',  api: '/xhxwork', idField: 'uid', summary: 'xhxworkSummary',  models: 'xhxworkModelsBody',  fold: 'credFoldXhxwork', proxy: true, showRate: true },
  loomy:    { tbody: 'loomyAccountsBody',     api: '/loomy',   idField: 'name', summary: 'loomySummary',    models: 'loomyModelsBody',    fold: 'credFoldLoomy', proxy: true, showRate: false },
};
const mkSnapshot = { traework: {}, xhxwork: {}, loomy: {} };
// mkRoutable 最近一次账号列表返回的可路由数（模型空态文案据此区分"没有反代账号"
// 与"目录为空"——2026-12-02）。
const mkRoutable = { traework: 0, xhxwork: 0, loomy: 0 };

function mkAccountsUrl(p) { return MK_PLATFORMS[p].api + '/accounts'; }

// loadMisakanoAccounts 拉账号列表并渲染（切 tab 时调用）。
async function loadMisakanoAccounts(p) {
  const cfg = MK_PLATFORMS[p];
  let d;
  try { d = await api('GET', mkAccountsUrl(p)); }
  catch (e) {
    const tb = _(cfg.tbody);
    if (tb) tb.innerHTML = '<tr><td colspan="' + (cfg.proxy ? 10 : 9) + '" class="empty">' + esc(T('failed_to_load_workbuddy_accounts') + e.message) + '</td></tr>';
    return;
  }
  const accs = (d.data && d.data.accounts) || [];
  const routable = (d.data && d.data.routable) || 0;
  mkRoutable[p] = routable;
  const sum = _(cfg.summary);
  if (sum) {
    const cooling = accs.filter(a => a.cooling).length;
    sum.textContent = accs.length + ' ' + T('accounts') + ' · ' + routable + ' ' + T('routable') + ' · ' + cooling + ' ' + T('cooling_2');
  }
  renderMisakanoKeys(p, accs);
  renderMisakanoModels(p);
}

// renderMisakanoHead 表头由渲染器按同一 cfg.proxy 标志生成：表头与单元格同源，
// 三个平台 tab 不再各写一份 thead（2026-12-02 列错位事故的根因就是两处结构各改
// 一半：traework 有绑定列表头但渲染器没开 proxy，xhxwork/loomy 相反）。
function misakanoHeads(cfg) {
  const cols = [
    '<th style="width:44px">#</th>',
    '<th>' + T('Account') + '</th>',
    '<th>' + T('Status') + '</th>',
    '<th>' + T('Credits') + '</th>',
    '<th title="' + esc(T('Counted locally by this proxy — not the official free quota')) + '">' + T('Today/Total tokens') + '</th>',
    '<th>' + T('Last used') + '</th>',
  ];
  if (cfg.proxy) cols.push('<th title="' + esc(T('Main exit first, backup as fallback; both down = row skipped (isolation).')) + '">' + T('Proxy binding') + '</th>');
  cols.push('<th style="text-align:center">' + T('Actions') + '</th>');
  cols.push('<th style="text-align:center" title="' + esc(T('gateway_reverse_proxy_switch_unchecked_model_ses')) + '">' + T('gateway_switch') + '</th>');
  cols.push('<th style="text-align:center" title="' + esc(T('account_switch_off_the_account_does_not_exist_c')) + '">' + T('account_switch') + '</th>');
  return cols;
}

// renderMisakanoKeys 账号表渲染（列：#/账号/状态/额度/今日累计/最近使用/[绑定]/操作/
// 网关开关/总闸；三平台均已支持 per-账号绑定，cfg.proxy 全为 true = 10 列）。
// 出口语义两层（2026-12-02 L2）：平台级走池开关（代理池页 ppXxx）+ per-账号绑定
// （三平台均已接 vendor 出站钩子，主→备 fail-closed）。
function renderMisakanoKeys(p, accs) {
  const cfg = MK_PLATFORMS[p];
  const tb = _(cfg.tbody);
  if (!tb) return;
  mkSnapshot[p] = {};
  const columns = [
    { cell: (a, i) => '<td>' + (i + 1) + '</td>' },
    { cell: a => {
        const id = a.id;
        const nick = a.nickname || id;
        return '<td style="cursor:pointer" title="' + esc(T('edit_nickname')) + '"><div class="nick-cell"><div class="nick-wrap">' +
          '<span class="nick-name" style="max-width:190px" title="' + esc(nick) + '">' + esc(nick) + '</span>' +
          nickPen(id, nick, T('edit_nickname')) +
        '</div></div></td>';
      } },
    { cell: a => {
        const cool = a.cooling
          ? '<span class="status cooldown"><span class="status-dot cooldown"></span>' + T('cooldown_1') + '</span>' +
            (a.cooling_until ? '<div style="font-size:10px;color:var(--text3);margin-top:2px;white-space:nowrap">' + T('recovers') + esc(fmtShort(a.cooling_until)) + '</div>' : '')
          : (a.disabled
            ? '<span class="status expired"><span class="status-dot expired"></span>' + T('disabled_1_1') + '</span>'
            : '<span class="status active"><span class="status-dot active"></span>' + T('active_1') + '</span>');
        // 今日签到徽章（WB 同款竖排样式）：只显示今天的结果，历史失败不常驻。
        const todayStr = new Date().toLocaleDateString('sv');
        let checkinV = '';
        if (a.checkin_day === todayStr) {
          const ok = a.checkin_ok === true;
          checkinV = '<div class="' + (ok ? 'status active' : 'status cooldown') + '" style="writing-mode:vertical-rl;text-orientation:upright;letter-spacing:2px;font-size:10px;padding:5px 2px;border-radius:8px;align-self:stretch;display:flex;align-items:center;justify-content:center">' + esc(ok ? T('checked_in') : T('check_in_failed')) + '</div>';
        }
        return '<td><div style="display:flex;gap:6px;align-items:center;justify-content:center">' +
          '<div style="display:flex;flex-direction:column;gap:2px;min-width:0;align-items:center">' + cool + '</div>' + checkinV + '</div></td>';
      } },
    { cell: a => (a.detail && a.detail.credits != null)
      ? '<td style="text-align:center;white-space:nowrap" title="' + esc(a.detail.credit_unit === 'usd' ? 'USD' : 'credits') + '"><span class="mono">' +
        esc(a.detail.credit_unit === 'usd' ? ('$' + fmtNum(a.detail.used_usd) + '/' + fmtNum(a.detail.limit_usd)) : fmtNum(a.detail.credits)) +
        (a.detail.credit_unit !== 'usd' && a.detail.credits_total ? '<span style="color:var(--text3)"> / ' + fmtNum(a.detail.credits_total) + '</span>' : '') +
        '</span></td>'
      : '<td style="text-align:center">—</td>' },
    { cell: a => (a.tokensToday == null && a.tokensTotal == null)
      ? '<td style="text-align:center">—</td>'
      : '<td title="' + T('today') + ' ' + fmtNum(a.tokensToday) + ' / ' + T('total_1_1') + ' ' + fmtNum(a.tokensTotal) + ' ' + T('tokens_exact_when_upstream_returns_usage_otherwi') + '">' + fmtTokens(a.tokensToday) + ' / ' + fmtTokens(a.tokensTotal) + '</td>' },
    { cell: a => '<td class="mono" style="font-size:11px">' + (a.lastUsed ? esc(fmtLastUsed(a.lastUsed)) : '—') + '</td>' },
  ];
  if (cfg.proxy) columns.push({ cell: (a, i, c) => c.bind });
  columns.push(
    { cell: (a, i, c) => '<td style="white-space:nowrap;text-align:center">' +
        '<button class="btn btn-sm" data-mkt="' + p + '" data-mktid="' + esc(c.id) + '">' + T('test') + '</button> ' +
        '<button class="btn btn-sm btn-danger" data-mkdel="' + p + '" data-mkdelid="' + esc(c.id) + '" title="' + esc(T('delete_this_workbuddy_account_and_its_credential')) + '">' + T('delete') + '</button></td>' },
    { cell: (a, i, c) => '<td style="text-align:center">' +
        '<input type="checkbox" data-mk="' + p + '" data-mkid="' + esc(c.id) + '"' + (c.accEnabled && c.routing ? ' checked' : '') + (!c.accEnabled ? ' disabled' : '') + ' title="' + esc(T('participates_in_request_routing')) + '"></td>' },
    { cell: (a, i, c) => '<td style="text-align:center">' +
        '<input type="checkbox" data-mka="' + p + '" data-mkaid="' + esc(c.id) + '"' + (c.accEnabled ? ' checked' : '') + ' title="' + esc(T('account_master_switch_wb')) + '"></td>' }
  );
  renderAccountTable(tb, columns, accs, {
    empty: T('no_keys_configured'),
    heads: misakanoHeads(cfg),
    rowAttrs: a => {
      const realm = (a.detail && a.detail.realm) || '';
      return 'draggable="true" data-drag-id="' + esc(a.id) + '" data-realm="' + esc(declaredRowRealm(p, realm)) + '"';
    },
    ctx: a => {
      const id = a.id;
      const routing = a.routing !== false;
      const accEnabled = a.disabled !== true;
      const pMain = a.proxy_main || '';
      const pBackup = a.proxy_backup || '';
      const b = credBindCell(p, id, pMain, pBackup);
      mkSnapshot[p][id] = { main: pMain, backup: b.backup, routing: routing, account: accEnabled };
      return { id: id, routing: routing, accEnabled: accEnabled, bind: b.html };
    },
  });
  tb.onclick = e => {
    const t = e.target.closest('button[data-mkt]');
    if (t) { testMisakanoAccount(t.dataset.mkt, t.dataset.mktid, t); return; }
    const del = e.target.closest('button[data-mkdel]');
    if (del) { deleteMisakanoAccount(del.dataset.mkdel, del.dataset.mkdelid, del); return; }
    // 备注：铅笔或整格点击都进入行内编辑（与 WB 同款交互）。
    const pen = e.target.closest('.nick-pen') || e.target.closest('.nick-cell')?.querySelector('.nick-pen');
    if (pen) startNickEdit(pen, {
      save: (id, v) => saveMisakanoNickname(p, id, v),
      reload: () => loadMisakanoAccounts(p),
      allowEmpty: true,
    });
  };
  tb.onchange = e => {
    const acc = e.target.closest('input[data-mka]');
    if (acc) {
      // 总开关联动反代开关：关 = 反代不可勾并显示未勾选；重开 = 恢复保存时的路由意愿。
      const row = acc.closest('tr');
      const poolCb = row.querySelector('input[data-mk="' + acc.dataset.mka + '"]');
      if (poolCb) {
        poolCb.disabled = !acc.checked;
        if (!acc.checked) poolCb.checked = false;
        else {
          const snap = (mkSnapshot[acc.dataset.mka] || {})[acc.dataset.mkaid];
          poolCb.checked = snap ? snap.routing !== false : true;
        }
      }
      markRowDirty(row, acc.dataset.mka);
      return;
    }
    const r = e.target.closest('input[data-mk]');
    if (r) markRowDirty(r.closest('tr'), r.dataset.mk);
  };
}

// setTraeworkMaxOnly 勾选即落盘（对齐 Cline「筛选插件免费」）：开关存
// trae-config.json 的 maxOnly（GET /traework/config 回填），服务端目录与
// 请求闸同源过滤——关掉时 /v1/models 与面板目录立刻恢复全量。
async function setTraeworkMaxOnly(on) {
  try {
    await api('POST', '/traework/config/update', { maxOnly: !!on });
    toast(T('saved'), 'success');
    renderMisakanoModels('traework');
  } catch (e) {
    const cb = _('twMaxOnly');
    if (cb) cb.checked = !on;  // 保存失败回滚勾选，避免界面与落盘状态不一致
    toast(T('save_failed') + e.message, 'error');
  }
}

// renderMisakanoModels /v1/models 的平台段展示（从网关目录接口拿）。返回条目数，
// 供刷新按钮提示用。空态区分两种原因：没有可路由账号（模型段被整段闸掉）与
// 目录尚未同步（点刷新）。
async function renderMisakanoModels(p) {
  const cfg = MK_PLATFORMS[p];
  const box = _(cfg.models);
  if (!box) return 0;
  try {
    // 平台段目录与 /v1/models 同源（后端 handleMisakanoModels 只返回该平台前缀，
    // 已含可路由闸/黑名单）。/admin/api/models 是 Cline 专用目录，不能拿来渲染。
    const d = await api('GET', cfg.api + '/models');
    let list = (d.data && d.data.models) || [];
    // TraeWork 目录「筛选Max模型」（2026-12-03）：真源在服务端 maxOnly
    // （目录/请求闸同源过滤）；这里的后缀判断只是兜底——勾选状态已更新而
    // POST 尚未落盘时（或它先于 config 回填渲染），也不会混入非 max 模型
    // （minimax-m3 这类包含 max 的不会被误选）。
    if (p === 'traework') {
      const cb = _('twMaxOnly');
      if (cb && cb.checked) list = list.filter(m => String(m.id || '').toLowerCase().endsWith('max'));
    }
    if (!list.length) {
      box.innerHTML = '<div class="empty">' + T(mkRoutable[p] === 0 ? 'mk_models_need_routing' : 'no_models_refresh_to_sync') + '</div>';
      return 0;
    }
    box.innerHTML = list.map(m => {
      const id = m.id || '';
      // 倍率/上下文与 WorkBuddy 目录同口径：credit_rate（traework/xhx）或
      // multiplier（loomy）。showRate=false 的平台（loomy）只保留免费标签，
      // 不显示 x0/xN；倍率数据链路仍在（将来 showRate=true 即恢复）。
      let rate = null;
      if (m.credit_rate !== undefined && m.credit_rate !== null) rate = Number(m.credit_rate);
      else if (m.multiplier !== undefined && m.multiplier !== null) rate = Number(m.multiplier);
      else rate = wbNumber(m.credits);
      const showRate = cfg.showRate !== false;
      let tags = '';
      if (showRate && rate !== null && Number.isFinite(rate)) {
        if (rate === 0) {
          // 与 WorkBuddy 同口径：免费 + x0（原倍率划掉）+ 上游限免文案
          const base = wbNumber(m.base_credits);
          tags += '<span class="model-tag free">' + T('free') + '</span>';
          tags += '<span class="model-tag">x0' + (base !== null && base > 0 ? ' <s style="color:var(--text3)">x' + base + '</s>' : '') + '</span>';
          if (m.free_note) tags += '<span class="model-tag">' + esc(T(m.free_note)) + '</span>';
        } else {
          tags += '<span class="model-tag">x' + rate + '</span>';
        }
      } else if (m.free === true || rate === null || rate === 0) {
        // 无倍率（nil/0）一律视为免费，与 WB 同语义；免费标签全平台保留。
        tags += '<span class="model-tag free">' + T('free') + '</span>';
      }
      if (m.context_length) tags += wbContextTagHTML(m.context_length, T('maximum_context_length'));
      return '<div style="display:flex;align-items:center;gap:10px;padding:8px 12px;margin:5px 0;background:rgba(148,163,184,.06);border:1px solid var(--border);border-radius:10px">' +
        '<span style="font-family:\'JetBrains Mono\',monospace;font-size:13px;flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + esc(id) + '</span>' + tags +
        '<button class="btn btn-sm btn-danger" data-bl-ban="1" data-platform="' + esc(p) + '" data-model="' + esc(id) + '" data-refresh="mk:' + esc(p) + '" style="white-space:nowrap">' + T('ban') + '</button>' +
        '</div>';
    }).join('');
    return list.length;
  } catch (e) {
    box.innerHTML = '<div class="empty">' + esc(T('failed_to_load_workbuddy_accounts') + e.message) + '</div>';
    return 0;
  }
}

// refreshMisakanoModels 强制刷新模型：调 afree 统一刷新端点（POST
// /admin/api/<p>/models/refresh → 各域包 RefreshModels），再重拉 afree 聚合
// 目录渲染。旧实现发 GET 源面板 /panel/api/models，只读 vendor 缓存
// （traework 10min / loomy 1h），按钮并不真正拉上游。只读刷新，不改配置。
async function refreshMisakanoModels(p, btn) {
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('refresh_models'); }
  try {
    await api('POST', MK_PLATFORMS[p].api + '/models/refresh');
    const n = await renderMisakanoModels(p);
    toast(T('catalog_synced') + n + T('models'), 'success');
  } catch (e) {
    toast(T('refresh_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
}

// ---- 启停（暂存 + Save 提交）----

// Enable all / Disable all：暂存账号总开关与反代开关，Save 时一并提交（WB 同语义）。
// misakanoRoutingAll 三平台批量开关：与 WorkBuddy 共用 stageAllDualSwitches。
// 停用只关反代开关（不改账号开关）；启用打开账号开关并恢复各自路由意愿。
function misakanoRoutingAll(p, enabled) {
  const tb = document.getElementById(MK_PLATFORMS[p].tbody);
  if (!tb) return;
  stageAllDualSwitches({
    rows: () => [...tb.querySelectorAll('tr')].filter(r => r.querySelector('input[data-mk="' + p + '"]')),
    account: r => r.querySelector('input[data-mka="' + p + '"]'),
    gateway: r => r.querySelector('input[data-mk="' + p + '"]'),
    idOf: (r, a, g) => g.dataset.mkid,
    snap: id => { const s = (mkSnapshot[p] || {})[id] || {}; return { account: s.account, gateway: s.routing }; },
    mark: r => markRowDirty(r, p),
  }, enabled);
}

async function saveMisakanoEdits(p) {
  const cfg = MK_PLATFORMS[p];
  // 行选择按路由开关定位（绑定列摘除后不再有 eg-input；2026-12-02 审计修复）。
  const rows = [...document.querySelectorAll('#' + cfg.tbody + ' tr')].filter(r => r.querySelector('input[data-mk="' + p + '"]'));
  let changed = 0, failed = 0;
  for (const row of rows) {
    const rcb = row.querySelector('input[data-mk="' + p + '"]');
    if (!rcb) continue;
    const id = rcb.dataset.mkid;
    const accCb = row.querySelector('input[data-mka="' + p + '"][data-mkaid="' + CSS.escape(id) + '"]');
    const snap = (mkSnapshot[p] || {})[id] || { routing: true, account: true };
    try {
      const accNow = accCb ? accCb.checked : snap.account !== false;
      if (accCb && accNow !== (snap.account !== false)) {
        await api('POST', cfg.api + '/accounts/enable', { [cfg.idField]: id, enabled: accNow });
        changed++;
      }
      // 账号关闭时反代开关不可勾（后端也联动）；重开时恢复保存时的路由意愿。
      if (accNow && rcb && rcb.checked !== snap.routing) {
        await api('POST', cfg.api + '/accounts/routing', { [cfg.idField]: id, enabled: rcb.checked });
        changed++;
      }
      // per-账号绑定提交（2026-12-02 L2；cfg.proxy 平台才有绑定列）。
      if (cfg.proxy) {
        const mainInput = row.querySelector('.eg-input[data-eg="' + p + '"][data-slot="main"]');
        if (mainInput) {
          const mainNow = mainInput.dataset.value || '';
          const backupInput = row.querySelector('.eg-input[data-eg="' + p + '"][data-slot="backup"]');
          const backupNow = backupInput ? (backupInput.dataset.value || '') : '';
          if (mainNow !== snap.main || backupNow !== snap.backup) {
            await api('POST', cfg.api + '/accounts/proxy', { [cfg.idField]: id, main: mainNow, backup: backupNow });
            changed++;
          }
        }
      }
      row.classList.remove('tr-dirty');
    } catch (e) { failed++; }
  }
  clearDirtyMarks(cfg.tbody, cfg.tbody.replace('Body', 'SaveBtn'));
  if (failed) toast(T('save_failed_for') + failed + T('account_s'), 'error');
  else if (!changed) toast(T('no_changes_to_save'), 'info');
  else toast(T('saved'), 'success');
  loadMisakanoAccounts(p);
}

// stageClearMisakanoBindings 清绑定（暂存语义，cfg.proxy 平台；2026-12-02 L2 恢复）。
// 与 WorkBuddy 清空代理同语义：清绑定同时关反代开关，账号开关不动。
function stageClearMisakanoBindings(p) {
  document.querySelectorAll('#' + MK_PLATFORMS[p].tbody + ' tr').forEach(row => {
    const main = row.querySelector('.eg-input[data-eg="' + p + '"][data-slot="main"]');
    if (!main) return;
    let dirty = stageRowBindingClear(row, p);
    const gw = row.querySelector('input[data-mk="' + p + '"]');
    if (gw && gw.checked && !gw.disabled) { gw.checked = false; dirty = true; }
    if (dirty) markRowDirty(row, p);
  });
}

// saveMisakanoNickname 账号备注（显示名，同 WB 昵称语义）：不改路由/选号，
// 空串 = 清除并回落显示 uid/账号名。
async function saveMisakanoNickname(p, id, value) {
  const cfg = MK_PLATFORMS[p];
  await api('POST', cfg.api + '/accounts/nickname', { [cfg.idField]: id, nickname: String(value || '').trim() });
}

function resetMisakanoEdits(p) {
  clearDirtyMarks(MK_PLATFORMS[p].tbody, MK_PLATFORMS[p].tbody.replace('Body', 'SaveBtn'));
  loadMisakanoAccounts(p);
}

// ---- 单账号动作 ----

async function deleteMisakanoAccount(p, id, btn) {
  if (!confirm(T('delete_this_workbuddy_account_and_its_credential'))) return;
  btn.disabled = true;
  try {
    await api('POST', MK_PLATFORMS[p].api + '/accounts/delete', { [MK_PLATFORMS[p].idField]: id });
    toast(T('workbuddy_account_imported') === '' ? T('saved') : T('deleted_1'), 'success');
    loadMisakanoAccounts(p);
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function testMisakanoAccount(p, id, btn) {
  // 真探活（2026-12-02 L3，与 wb Test 同语义）：经挂载的源面板单账号余额端点
  // 发一次真实上游请求——traework/xhxwork: POST /panel/api/accounts/{uid}/balance、
  // loomy: POST /panel/api/accounts/{name}/balance（挂载层已补环回 RemoteAddr，
  // vendor 空密钥闸放行）。成功展示真实余额，死凭据展示上游原话。
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('testing'); }
  try {
    const d = await mkPanelApi('POST', '/admin/' + p + '/api/accounts/' + encodeURIComponent(id) + '/balance');
    const acc = d.account || d;
    const bal = acc.credits != null ? fmtNum(acc.credits)
      : (acc.current_balance != null ? fmtNum(acc.current_balance) : '');
    toast(T('test_passed') + (bal !== '' ? ' · ' + bal : ''), 'success', 6000);
  } catch (e) {
    toast(T('test_failed') + e.message, 'error', 6000);
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
    loadMisakanoAccounts(p);
  }
}

// batchTestMisakanoAccounts 逐行真探活（与 WB Test all 同语义，2026-12-02）：
// 跳过反代关闭行与网关封禁平台，串行调用单账号余额端点并显示 i/n 进度，
// 结束汇总 ok/冷却/异常；完成后重载账号表。
async function batchTestMisakanoAccounts(p) {
  const btn = _(MK_PLATFORMS[p].tbody.replace('Body', 'TestAllBtn'));
  await fetchPlatformBans();
  if (platformBans.has(p)) {
    toast(T('platform_is_banned_in_gateway_settings_test_skip'), 'info');
    return { tested: 0, skipped: 0, banned: true };
  }
  const ids = Object.keys(mkSnapshot[p] || {}).filter(id => (mkSnapshot[p][id] || {}).routing !== false);
  const skipped = Object.keys(mkSnapshot[p] || {}).length - ids.length;
  if (!ids.length) { toast(T('no_routable_credentials'), 'info'); return { tested: 0, skipped }; }
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  let ok = 0, cool = 0, err = 0;
  try {
    for (let i = 0; i < ids.length; i++) {
      if (btn) btn.innerHTML = '<span class="loading"></span>' + (i + 1) + '/' + ids.length;
      try {
        const d = await mkPanelApi('POST', '/admin/' + p + '/api/accounts/' + encodeURIComponent(ids[i]) + '/balance');
        const a = (d && (d.account || d)) || {};
        if (a.cooling || a.in_cooldown) cool++; else ok++;
      } catch (e) { err++; }
    }
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
  toast(T('batch_test_done') + ids.length + T('tested') + ok + T('ok') +
    (cool ? T(', ') + cool + T('cooling_1') : '') + (err ? T(', ') + err + T('error_1') : '') +
    (skipped ? T(', ') + skipped + T('skipped_unroutable') : ''),
    err ? 'warning' : 'success', 6000);
  loadMisakanoAccounts(p);
  return { tested: ids.length, skipped };
}

// refreshMisakanoAccounts「Refresh all」：与 WB refreshWorkbuddyAccounts 同义，
// 先全量刷新余额再重载表（不再只重读本地列表）。
async function refreshMisakanoAccounts(p, btn) {
  await misakanoBatch(p, 'balance', btn);
  loadStats();
}

// misakanoBatch 原生批量动作（2026-12-02）：不再打开源面板弹窗。
//   traework/xhxwork: checkin/balance/keepalive（vendor 批量端点）
//   loomy: checkin_all/balance_all/onboarding_all
async function misakanoBatch(p, action, btn) {
  const eps = {
    traework: { checkin: 'checkin', balance: 'balance', keepalive: 'keepalive' },
    xhxwork: { checkin: 'checkin', balance: 'balance', keepalive: 'keepalive' },
    loomy: { checkin: 'checkin_all', balance: 'balance_all', onboarding: 'onboarding_all' },
  };
  const ep = (eps[p] || {})[action];
  if (!ep) return;
  const label = { checkin: T('check_in_all'), balance: T('refresh_credits'), keepalive: T('refresh_login'), onboarding: T('claim_newbie_tasks') }[action] || action;
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + label; }
  try {
    const d = await mkPanelApi('POST', '/admin/' + p + '/api/' + ep);
    const rows = (d && (d.results || d.checkin)) || [];
    let ok = 0, fail = 0;
    rows.forEach(r => {
      if (r.ok === true || r.status === 'ok' || r.status === 'already') ok++;
      else if (r.ok === false || r.status === 'failed') fail++;
    });
    let msg = label + T('completed');
    if (rows.length) msg += ' · ' + ok + T('ok') + (fail ? ' / ' + fail + T('error_1') : '');
    toast(msg, fail ? 'warning' : 'success', 6000);
    await loadMisakanoAccounts(p);
  } catch (e) {
    toast(label + T('failed_1') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
}

// ---- 配置表单（data-tw-path / data-xhx-path / data-lm-path 暂存绑定）----

function mkConfigPaths(p) {
  return { traework: 'data-tw-path', xhxwork: 'data-xhx-path', loomy: 'data-lm-path' }[p];
}

async function loadMisakanoConfig(p) {
  const attr = mkConfigPaths(p);
  let d;
  try { d = await api('GET', MK_PLATFORMS[p].api + '/config'); }
  catch (e) { toast(T('workbuddy_config_load_failed') + e.message, 'error'); return; }
  const cfgData = (d.data || {}).config || {};
  // TraeWork「筛选Max模型」是平台开关（trae-config.json，非引擎 config 字段），
  // 随同一响应单独回填；目录是否已过滤由服务端 maxOnly 决定。
  if (p === 'traework' && _('twMaxOnly')) _('twMaxOnly').checked = !!(d.data && d.data.maxOnly);
  document.querySelectorAll('[' + attr + ']').forEach(el => {
    const path = el.getAttribute(attr).split('.');
    let v = cfgData;
    for (const seg of path) { if (v == null) break; v = v[seg]; }
    if (v == null) return;
    if (el.type === 'checkbox') el.checked = !!v;
    else if (Array.isArray(v)) el.value = v.join(', ');
    else el.value = String(v);
  });
}

async function saveMisakanoConfig(p) {
  const btn = document.querySelector('button[onclick="saveMisakanoConfig(\'' + p + '\')"]');
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('saving'); }
  const attr = mkConfigPaths(p);
  const patch = {};
  document.querySelectorAll('[' + attr + ']').forEach(el => {
    const path = el.getAttribute(attr).split('.');
    let node = patch;
    for (let i = 0; i < path.length - 1; i++) {
      if (!node[path[i]] || typeof node[path[i]] !== 'object') node[path[i]] = {};
      node = node[path[i]];
    }
    const key = path[path.length - 1];
    if (el.type === 'checkbox') node[key] = el.checked;
    else if (el.dataset.mkType === 'ints') {
      node[key] = el.value.split(',').map(s => parseInt(s.trim(), 10)).filter(n => !Number.isNaN(n));
    } else if (el.dataset.mkType === 'number') {
      const n = parseFloat(el.value);
      if (!Number.isNaN(n)) node[key] = n;
    } else if (el.dataset.mkType === 'duration') {
      // 留空不提交：后端 time.ParseDuration("") 会 400 并阻断整次保存；
      // 与数字字段同口径，留空 = 保持现值（2026-12-03 审计修复）。
      const v = el.value.trim();
      if (v) node[key] = v;
    } else {
      node[key] = el.value;
    }
  });
  try {
    const d = await api('POST', MK_PLATFORMS[p].api + '/config/update', patch);
    const rr = (d.data || {}).restartRequired || [];
    // 全局保存提示统一「已保存」；只报重启项数量，不把 vendor 原始字段名
    // （如 listen）直接拼进 toast——字段名对用户无意义且容易误读（2026-12-02）。
    toast(rr.length ? T('saved') + ' (' + rr.length + T('restart_items') : T('saved'), 'success');
    // 保存后立即重渲染模型目录：倍率筛选/数据源改动不再等手动刷新。
    loadMisakanoConfig(p);
    renderMisakanoModels(p);
  } catch (e) { toast(T('workbuddy_config_save_failed') + e.message, 'error'); }
  finally { if (btn) { btn.disabled = false; btn.innerHTML = original; } }
}

// ---- 添加账号（2026-12-01 统一两 tab 弹窗：traework 浏览器回跳/refreshToken、
// xhxwork 授权页登录/refreshToken、loomy 验证码登录/导入 JSON；微信扫码与密码
// 登录按用户定不暴露）。源面板 API 必须直调 fetch——api() 会拼 /admin/api 前缀，
// 把 /admin/<x>/ 绝对路径翻成双前缀 404（wbCatalogSync 注释同款坑）----

// mkPanelApi 源面板 API 直调：/admin/<plat>/api/... 由 AdminHandler 重写为
// /panel/api/...。vendor 错误信封 {ok:false,error} + 真实 HTTP 状态；err.status
// 供轮询方区分终态（410 会话过期）与瞬时故障（5xx 续轮）。
async function mkPanelApi(method, path, body) {
  const opts = { method, headers: {} };
  if (body !== undefined) { opts.headers['Content-Type'] = 'application/json'; opts.body = JSON.stringify(body); }
  const res = await fetch(path, opts);
  if (res.status === 401) { location.reload(); return new Promise(() => {}); }
  let data = null;
  try { data = await res.json(); } catch (_) { data = null; }
  if (!res.ok) {
    const err = new Error((data && (data.error || data.message)) || ('HTTP ' + res.status));
    err.status = res.status;
    throw err;
  }
  return data || {};
}

// mkSwitchTab 弹窗 tab 切换：.mk-tab[data-tab] 点亮，.mk-tabpanel[data-panel] 显隐。
function mkSwitchTab(id, tab) {
  const root = _(id);
  if (!root) return;
  root.querySelectorAll('.mk-tab').forEach(b => b.classList.toggle('on', b.dataset.tab === tab));
  root.querySelectorAll('.mk-tabpanel').forEach(p => { p.hidden = p.dataset.panel !== tab; });
}

// mkAddOk 成功收尾：toast + 刷新账号表 + 关弹窗。
function mkAddOk(nickname, uid, plat, closeFn) {
  toast(T('account_added') + (nickname || uid || ''), 'success');
  closeFn();
  loadMisakanoAccounts(plat);
}

// traework：浏览器回跳（start → 官方页 127.0.0.1 环回回调 → 粘地址栏 → finish）
// + refreshToken 直登（CN/Intl 两地区）。
let twAddLoginID = '';

function openTraeworkAdd() {
  twAddLoginID = '';
  const d = _('traeworkAddDialog');
  d.showModal();
  mkSwitchTab('traeworkAddDialog', 'browser');
  _('twAddStatus').textContent = T('tw_add_browser_hint');
  _('twAddUrlRow').hidden = true;
  _('twAddUrl').value = '';
  _('twAddCallback').value = '';
  _('twAddRefresh').value = '';
  _('twAddStart').disabled = false;
}
function closeTraeworkAdd() { const d = _('traeworkAddDialog'); if (d && d.open) d.close(); }

function twCopyUrl() { copyText(_('twAddUrl').value, T('Authorization link copied'), _('twAddUrl')); }
function twOpenUrl() { const v = _('twAddUrl').value; if (v) window.open(v, '_blank', 'noopener'); }

async function twAddStart() {
  const btn = _('twAddStart');
  btn.disabled = true;
  _('twAddStatus').textContent = T('requesting');
  try {
    const d = await mkPanelApi('POST', '/admin/traework/api/login/start', { realm: _('twAddRealm').value });
    twAddLoginID = d.id || '';
    _('twAddUrl').value = d.url || '';
    _('twAddUrlRow').hidden = !d.url;
    _('twAddStatus').textContent = T('tw_add_browser_hint');
  } catch (e) { _('twAddStatus').textContent = T('oauth_failed') + e.message; }
  finally { btn.disabled = false; }
}

async function twAddFinish() {
  const cb = (_('twAddCallback').value || '').trim();
  if (!twAddLoginID || !cb) { toast(T('need_callback_url'), 'error'); return; }
  const btn = _('twAddFinish');
  btn.disabled = true;
  try {
    const d = await mkPanelApi('POST', '/admin/traework/api/login/finish', { id: twAddLoginID, callback: cb });
    mkAddOk(d.nickname, d.uid, 'traework', closeTraeworkAdd);
  } catch (e) { _('twAddStatus').textContent = T('oauth_failed') + e.message; }
  finally { btn.disabled = false; }
}

async function twAddRefreshLogin() {
  const rt = (_('twAddRefresh').value || '').trim();
  if (!rt) { toast(T('need_refresh_token'), 'error'); return; }
  const btn = _('twAddRefreshBtn');
  btn.disabled = true;
  try {
    const d = await mkPanelApi('POST', '/admin/traework/api/login/refresh', { refresh_token: rt, realm: _('twAddRealm').value });
    mkAddOk(d.nickname, d.uid, 'traework', closeTraeworkAdd);
  } catch (e) { toast(T('oauth_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

// xhxwork：授权页登录（start → 3s 轮询 poll 收号；面板与浏览器不同机时官方页
// 只回调 127.0.0.1，把地址栏链接粘进 login/code）。后端仅国内版，无地区选择。
let xhxAddID = '';
let xhxAddTimer = null;

function xhxAddStopPoll() { if (xhxAddTimer) { clearInterval(xhxAddTimer); xhxAddTimer = null; } }

function openXhxworkAdd() {
  xhxAddID = '';
  xhxAddStopPoll();
  const d = _('xhxworkAddDialog');
  // ESC（cancel）等绕过 Close 按钮的关闭路径也要停轮询（2026-12-02 审计 F7）。
  if (!d.dataset.closeHooked) {
    d.addEventListener('close', xhxAddStopPoll);
    d.dataset.closeHooked = '1';
  }
  d.showModal();
  mkSwitchTab('xhxworkAddDialog', 'browser');
  _('xhxAddStatus').textContent = T('xhx_add_browser_hint');
  _('xhxAddUrlRow').hidden = true;
  _('xhxAddUrl').value = '';
  _('xhxAddCallback').value = '';
  _('xhxAddRefresh').value = '';
  _('xhxAddManualTip').hidden = true;
  _('xhxAddStart').disabled = false;
}
function closeXhxworkAdd() { xhxAddStopPoll(); const d = _('xhxworkAddDialog'); if (d && d.open) d.close(); }

function xhxCopyUrl() { copyText(_('xhxAddUrl').value, T('Authorization link copied'), _('xhxAddUrl')); }
function xhxOpenUrl() { const v = _('xhxAddUrl').value; if (v) window.open(v, '_blank', 'noopener'); }

async function xhxAddStart() {
  const btn = _('xhxAddStart');
  btn.disabled = true;
  xhxAddStopPoll();
  _('xhxAddStatus').textContent = T('requesting');
  try {
    const d = await mkPanelApi('POST', '/admin/xhxwork/api/login/start', {});
    xhxAddID = d.id || '';
    _('xhxAddUrl').value = d.url || '';
    _('xhxAddUrlRow').hidden = !d.url;
    if (d.manual) {
      _('xhxAddManualTip').textContent = T('xhx_add_manual_tip').replace('{port}', d.callback_port || '?');
      _('xhxAddManualTip').hidden = false;
    }
    _('xhxAddStatus').textContent = T('xhx_add_browser_hint');
    if (xhxAddID) xhxAddTimer = setInterval(xhxAddPoll, 3000);
  } catch (e) { _('xhxAddStatus').textContent = T('oauth_failed') + e.message; }
  finally { btn.disabled = false; }
}

async function xhxAddPoll() {
  if (!xhxAddID) return;
  try {
    const d = await mkPanelApi('GET', '/admin/xhxwork/api/login/poll?id=' + encodeURIComponent(xhxAddID));
    if (d.done) {
      xhxAddID = '';
      xhxAddStopPoll();
      mkAddOk(d.nickname, d.uid, 'xhxwork', closeXhxworkAdd);
    }
  } catch (e) {
    // 410 = 会话过期/取消（终态，停轮）；5xx = 上游瞬时故障，下个 tick 再问。
    if (e.status === 410) {
      xhxAddID = '';
      xhxAddStopPoll();
      _('xhxAddStatus').textContent = T('oauth_failed') + e.message;
    }
  }
}

async function xhxAddSubmitCallback() {
  const raw = (_('xhxAddCallback').value || '').trim();
  if (!raw) { toast(T('need_callback_url'), 'error'); return; }
  const btn = _('xhxAddSubmitCb');
  btn.disabled = true;
  try {
    const d = await mkPanelApi('POST', '/admin/xhxwork/api/login/code', { url: raw });
    if (d.action === 'session') {
      // 交回了本次登录会话：立刻问一次，别等下一个 3s tick。
      await xhxAddPoll();
    } else {
      xhxAddID = '';
      xhxAddStopPoll();
      mkAddOk(d.nickname, d.uid, 'xhxwork', closeXhxworkAdd);
    }
  } catch (e) { toast(T('oauth_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function xhxAddRefreshLogin() {
  const rt = (_('xhxAddRefresh').value || '').trim();
  if (!rt) { toast(T('need_refresh_token'), 'error'); return; }
  const btn = _('xhxAddRefreshBtn');
  btn.disabled = true;
  try {
    const d = await mkPanelApi('POST', '/admin/xhxwork/api/login/refresh', { refresh_token: rt });
    xhxAddID = '';
    xhxAddStopPoll();
    mkAddOk(d.nickname, d.uid, 'xhxwork', closeXhxworkAdd);
  } catch (e) { toast(T('oauth_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

// loomy：验证码登录（send → msg_id → login；新账号必须带 name，后端强制）
// + 导入 JSON（POST accounts，单对象或数组，字段同 auth 文件）。
let lmSmsMsgID = '';

function openLoomyAdd() {
  lmSmsMsgID = '';
  const d = _('loomyAddDialog');
  d.showModal();
  mkSwitchTab('loomyAddDialog', 'sms');
  _('loomyAddStatus').textContent = T('lm_sms_hint');
  _('loomyAddName').value = '';
  _('loomyAddPhone').value = '';
  _('loomyAddCode').value = '';
  _('loomyAddImport').value = '';
}
function closeLoomyAdd() { const d = _('loomyAddDialog'); if (d && d.open) d.close(); }

async function loomySendSms() {
  const name = (_('loomyAddName').value || '').trim();
  const phone = (_('loomyAddPhone').value || '').trim();
  if (!phone) { toast(T('enter_a_valid_phone_number'), 'error'); return; }
  const btn = _('loomySendSms');
  btn.disabled = true;
  try {
    const d = await mkPanelApi('POST', '/admin/loomy/api/sms/send', { name: name, phone: phone });
    lmSmsMsgID = d.msg_id || '';
    _('loomyAddStatus').textContent = T('code_sent_check_your_phone');
    toast(T('code_sent_check_your_phone'), 'success');
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function loomyConfirmLogin() {
  const name = (_('loomyAddName').value || '').trim();
  const phone = (_('loomyAddPhone').value || '').trim();
  const code = (_('loomyAddCode').value || '').trim();
  if (!name) { toast(T('lm_need_account_name'), 'error'); return; }
  if (!phone || !code) { toast(T('enter_a_valid_phone_number'), 'error'); return; }
  const btn = _('loomyConfirmLogin');
  btn.disabled = true;
  try {
    await mkPanelApi('POST', '/admin/loomy/api/sms/login', { name: name, phone: phone, code: code, msg_id: lmSmsMsgID });
    mkAddOk('', name, 'loomy', closeLoomyAdd);
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function loomyImportJSON() {
  const raw = (_('loomyAddImport').value || '').trim();
  if (!raw) { toast(T('lm_need_json'), 'error'); return; }
  let items;
  try {
    const parsed = JSON.parse(raw);
    items = Array.isArray(parsed) ? parsed : [parsed];
  } catch (e) { toast(T('lm_bad_json') + e.message, 'error'); return; }
  const btn = _('loomyImportBtn');
  btn.disabled = true;
  let ok = 0;
  const errs = [];
  for (const it of items) {
    try { await mkPanelApi('POST', '/admin/loomy/api/accounts', it); ok++; }
    catch (e) { errs.push(((it && it.name) || '?') + ': ' + e.message); }
  }
  btn.disabled = false;
  const done = T('lm_import_done').replace('{ok}', ok).replace('{fail}', errs.length);
  if (errs.length) toast(done + ' — ' + errs.join('; '), 'error');
  else toast(done, 'success');
  if (ok) { closeLoomyAdd(); loadMisakanoAccounts('loomy'); }
}

// ---- 平台入口接线（switchTab / 仪表盘 / loadStats 消费）----

function misakanoSwitchTab(name) {
  if (name === 'traework') { loadMisakanoAccounts('traework'); loadMisakanoConfig('traework'); }
  if (name === 'xhxwork') { loadMisakanoAccounts('xhxwork'); loadMisakanoConfig('xhxwork'); }
  if (name === 'loomy') { loadMisakanoAccounts('loomy'); loadMisakanoConfig('loomy'); }
}

// eg-input 的 data-egid：misakano 平台 id 是字符串（uid/账号名），egComboHTML
// 直接透传字符串 dataset。

// ========== FreePI（freepi.ai 免费日额度 key 池，2026-11-20 接入）==========
let freepiConfig = null;
let freepiKnownModels = [];
let freepiRoutedModels = []; // 路由白名单（2026-11-24）：勾选的模型 ID；空 = 目录全部对外
let freepiKeySnapshot = {};
let frNickByIndex = {};
let freepiEditSnapshot = null;
let freepiEditCred = { revealed: false, plain: '' };

async function loadFreepiConfig() {
  let d;
  try { d = await api('GET', '/freepi/config'); }
  catch (e) { d = { data: {} }; }
  freepiConfig = d.data || {};
  freepiKnownModels = freepiConfig.models || [];
  freepiRoutedModels = freepiConfig.routedModels || [];
  const ks = freepiConfig.keyStates || [];
  ks.forEach(k => { if (k.nickname) frNickByIndex[k.index] = k.nickname; });
  // 标题下统计：key · 可用（路由启用）· 冷却中（与 OpenCode 页摘要同款）
  const sum = _('freepiSummary');
  if (sum) {
    const routed = ks.filter(k => k.routingEnabled !== false).length;
    const cooling = ks.filter(k => k.cooling).length;
    sum.textContent = ks.length + ' ' + T('keys') + ' · ' + routed + ' ' + T('active_1_1') + ' · ' + cooling + ' ' + T('cooling_2');
  }
  // 目录 pill：freepi 自己的目录同步时刻。用独立属性 data-freepi-models-info，
  // 绝不用 data-models-info——loadModels 会全页统一回填 cline/zen 官方源时间
  const pill = document.querySelector('[data-freepi-models-info]');
  if (pill) pill.textContent = freepiConfig.modelsSyncedAt
    ? T('official_feed') + new Date(freepiConfig.modelsSyncedAt).toLocaleTimeString(TZ, TIME_OPT)
    : '';
  _('freepiMaxConc').value = freepiConfig.maxConcurrency || 8;
  _('freepiRetries').value = freepiConfig.retries || 3;
  _('freepiWeightOpt').checked = !!freepiConfig.weightOptimize;
  _('freepiWeightInterval').value = freepiConfig.weightInterval || 30;
  _('freepiStickyOpt').checked = freepiConfig.sessionSticky !== false; // 缺省 = 开
  // 版本覆盖（2026-11-27）：输入框填覆盖值（空=未覆盖），placeholder 提示默认值
  const cv = _('freepiClientVersion');
  if (cv) {
    cv.value = freepiConfig.clientVersion || '';
    cv.placeholder = freepiConfig.clientVersionDefault || '';
  }
  await syncModelBlacklist();
  renderFreepiModels(freepiKnownModels);
  renderFreepiKeys(ks);
}

function renderFreepiModels(list) {
  const box = _('freepiModelsBody');
  if (!box) return;
  // 已封禁模型不进目录（黑名单存对外 ID：freepi:<id>；兼容旧裸名条目）。
  list = list.filter(m => !modelBlacklistIds.has('freepi:' + m.id) && !modelBlacklistIds.has(m.id));
  if (!list.length) { box.innerHTML = '<div class="empty">' + T('no_models_refresh_to_sync') + '</div>'; return; }
  // 路由白名单（2026-11-24 用户定）：每行一个勾选框，即点即存；未勾选任何
  // 模型 = 目录全部对外路由（默认）。排序对齐 other 模型目录三组口径
  // （2026-11-20 用户定）：已勾选置顶（目录原序）→ 过期项（白名单有、目录无，
  // 淡黄字色 + stale hint，字母序）→ 未勾选垫底（目录原序）。上游下线不清
  // 勾选；freepi 无手动添加模型，中间组只有过期项。提示条 + 全选/清空。
  const stale = freepiRoutedModels.filter(id => list.findIndex(m => m.id === id) < 0).sort();
  const all = list.map(m => m.id).concat(stale);
  const rank = id => stale.indexOf(id) >= 0 ? 1 : (freepiRoutedModels.indexOf(id) >= 0 ? 0 : 2);
  const ordered = all.sort((a, b) => rank(a) - rank(b) || all.indexOf(a) - all.indexOf(b));
  const byId = {};
  list.forEach(m => { byId[m.id] = m; });
  const any = freepiRoutedModels.length > 0;
  box.innerHTML =
    '<div style="display:flex;align-items:center;gap:10px;padding:6px 12px">' +
      '<span class="hint" style="margin:0">' + esc(any ? T('freepi_routing_whitelist_on') : T('freepi_routing_whitelist_off')) + '</span>' +
      '<button class="btn btn-sm" style="margin-left:auto" onclick="freepiRoutedAll(true)" data-i18n="enable_all">Enable all</button>' +
      '<button class="btn btn-sm" onclick="freepiRoutedAll(false)" data-i18n="disable_all">Disable all</button>' +
    '</div>' +
    ordered.map(id => {
      const m = byId[id];
      const isStale = stale.indexOf(id) >= 0;
      const on = freepiRoutedModels.indexOf(id) >= 0;
      const name = m ? m.name : '';
      const idStyle = 'font-family:\'JetBrains Mono\',monospace;font-size:13px;flex:1' + (isStale ? ';color:var(--amber,#d9b04a)' : '');
      return '<div style="display:flex;align-items:center;gap:10px;padding:8px 12px;margin:5px 0;background:rgba(148,163,184,.06);border:1px solid var(--border);border-radius:10px;transition:.15s">' +
        '<label style="display:flex;align-items:center;gap:6px;margin:0;cursor:pointer" data-i18n-title="freepi_routing_toggle_title" title="Tick to route this model; unticked models are not served while any tick exists.">' +
          '<input type="checkbox" style="width:auto;padding:0;accent-color:var(--accent)"' + (on ? ' checked' : '') +
          ' onchange="freepiRoutedToggle(\'' + esc(id) + '\',this.checked)"><span></span></label>' +
        '<span style="' + idStyle + '" title="' + esc(isStale ? id + ' — ' + T('stale_model_hint') : (name || id)) + '">' + esc(id) + '</span>' +
        (m ? '<span class="model-tag free">' + T('no_charge') + '</span>' : '') +
        (m && m.context ? wbContextTagHTML(m.context, T('context')) : '') +
        (m ? '<button class="btn btn-sm btn-danger" data-bl-ban="1" data-platform="freepi" data-model="' + esc('freepi:' + id) + '" data-refresh="freepi" style="white-space:nowrap">' + T('ban') + '</button>' : '') +
      '</div>';
    }).join('');
}

async function freepiRoutedToggle(id, on) {
  const set = new Set(freepiRoutedModels);
  if (on) set.add(id); else set.delete(id);
  await freepiRoutedSave([...set]);
}
async function freepiRoutedAll(all) {
  // 全选 = 目录模型 ∪ 现有白名单（保留已过期的勾选项，与 other 同语义）；
  // 清空 = 白名单清空回到全量路由。
  await freepiRoutedSave(all
    ? [...new Set(freepiKnownModels.map(m => m.id).concat(freepiRoutedModels))]
    : []);
}
async function freepiRoutedSave(ids) {
  try {
    await api('POST', '/freepi/config/update', { routedModels: ids });
    freepiRoutedModels = ids || [];
    renderFreepiModels(freepiKnownModels);
    toast(T('saved'), 'success');
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

function renderFreepiKeys(ks) {
  const tb = _('freepiKeysBody');
  if (!tb) return;
  freepiKeySnapshot = {};
  frNickByIndex = {};
  ks.forEach(k => { if (k.nickname) frNickByIndex[k.index] = k.nickname; });
  const columns = [
    { cell: (k, i) => '<td>' + (i + 1) + '</td>' },
    { cell: k => '<td style="cursor:pointer" title="' + esc(T('edit_account')) + '" data-fredit="' + k.index + '">' +
        '<div class="nick-cell"><div class="nick-wrap">' +
          '<span class="nick-name" style="max-width:150px" title="' + esc(k.nickname || k.keyMask) + '">' + esc(k.nickname || k.keyMask) + '</span>' +
        '</div>' +
        '<div class="nick-sub mono" title="' + esc(k.keyMask) + '">' + esc(k.keyMask) + '</div></div></td>' },
    { cell: k => {
        // JWT 过期时间：徽章下一行小字（绿色正常 / 红色已过期）
        const jwtState = k.jwtExpiresAt
          ? '<div style="font-size:11px;margin-top:2px;color:' + (k.jwtExpired ? 'var(--danger)' : 'var(--accent2)') + '">' +
            (k.jwtExpired ? T('token_expired') + ' ' : '') + esc(fmtShort(k.jwtExpiresAt)) + '</div>'
          : '';
        return '<td style="text-align:center">' + credCooldownCell(k.cooling, k.cooldownUntil) + jwtState + '</td>';
      } },
    { cell: k => (k.creditsLeft != null)
      ? '<td style="text-align:center;white-space:nowrap" title="' +
        esc((k.creditsRefillAt ? T('daily_credits_refill_at') + ' ' + k.creditsRefillAt : T('daily_credits')) +
            (k.handle ? ' · ' + k.handle : '')) + '">' +
        '<span class="mono">' + esc(fmtNum(k.creditsLeft)) + '/' + esc(fmtNum(k.creditsAllowance)) + '</span></td>'
      : '<td style="text-align:center">—</td>' },
    { cell: k => (k.weightShare)
      ? '<td style="text-align:center;white-space:nowrap" title="' + esc(T('freepi_weight_hint')) + '">' + esc(k.weightShare) + '%</td>'
      : '<td style="text-align:center">—</td>' },
    { cell: k => '<td style="text-align:center;white-space:nowrap" title="' +
        esc(T('active_sessions_hint')) + '"><span class="mono">' + Number(k.activeBindings || 0) + '</span></td>' },
    { cell: k => keyTokensCell(k) },
    { cell: k => keyLastUsedCell(k) },
    { cell: (k, i, c) => c.bind },
    { cell: k => '<td style="white-space:nowrap;text-align:center">' +
        '<button class="btn btn-sm" data-frt="' + k.index + '">' + T('test') + '</button> ' +
        '<button class="btn btn-sm btn-danger" data-frdel="' + k.index + '" title="' + esc(T('delete_this_key')) + '">' + T('delete') + '</button></td>' },
    { cell: k => credRoutingCell('data-fr', k.index, k.routingEnabled !== false) },
  ];
  renderAccountTable(tb, columns, ks, {
    heads: [
      '<th style="width:50px">#</th>',
      '<th style="width:170px" data-i18n="Account">' + T('Account') + '</th>',
      '<th data-i18n="Status">' + T('Status') + '</th>',
      '<th style="text-align:center" title="Remaining / daily allowance from the /me snapshot (free). Refills at UTC midnight." data-i18n="Credits">' + T('Credits') + '</th>',
      '<th style="text-align:center" title="Scheduling weight = remaining credits (unknown = 1). Higher balance serves more traffic — credits level out." data-i18n="weight_col">' + T('weight_col') + '</th>',
      '<th style="text-align:center" title="Threads bound to this key with activity in the last 10 minutes." data-i18n="Active sessions">' + T('Active sessions') + '</th>',
      '<th title="' + esc(T('Counted locally by this proxy — not the official free quota')) + '" data-i18n="Today/Total tokens">' + T('Today/Total tokens') + '</th>',
      '<th data-i18n="Last used">' + T('Last used') + '</th>',
      '<th title="' + esc(T('Main exit first, backup as fallback; both down = row skipped (isolation).')) + '" data-i18n="Proxy binding">' + T('Proxy binding') + '</th>',
      '<th style="width:130px;text-align:center" data-i18n="Actions">' + T('Actions') + '</th>',
      '<th style="text-align:center" title="' + esc(T('Routing participation. New rows start disabled — tick Pool to enable.')) + '" data-i18n="Pool">' + T('Pool') + '</th>',
    ],
    rowAttrs: k => 'draggable="true" data-drag-id="' + k.index + '" data-realm="' + declaredRowRealm('freepi') + '"',
    ctx: k => {
      const pMain = k.proxyMain || '';
      const pBackup = k.proxyBackup || '';
      const b = credBindCell('freepi', k.index, pMain, pBackup);
      freepiKeySnapshot[k.index] = { main: pMain, backup: b.backup, routing: k.routingEnabled !== false };
      return { bind: b.html };
    },
  });
  tb.onclick = e => {
    const t = e.target.closest('button[data-frt]');
    if (t) { testFreepiKey(t.dataset.frt, t); return; }
    const del = e.target.closest('button[data-frdel]');
    if (del) deleteFreepiKey(del.dataset.frdel, del);
    const ec = e.target.closest('[data-fredit]');
    if (ec) { openFreepiKeyEditDialog(parseInt(ec.dataset.fredit, 10)); return; }
  };
  tb.onchange = e => {
    const r = e.target.closest('input[data-fr]');
    if (r) markRowDirty(r.closest('tr'), 'freepi');
  };
}

function stageAllFreepiKeysRouting(enabled) {
  let staged = 0, same = 0;
  document.querySelectorAll('#freepiKeysBody input[data-fr]').forEach(cb => {
    const snap = freepiKeySnapshot[cb.dataset.fr];
    if (snap && snap.routing === enabled) { same++; return; }
    cb.checked = enabled;
    markRowDirty(cb.closest('tr'), 'freepi');
    staged++;
  });
  stageBatchResult(staged, same, 0);
}

// 清空代理（暂存）：全部 key 清绑定 + 路由全部禁用（暂存语义，随 Save 生效）
function stageClearFreepiKeyProxies() {
  document.querySelectorAll('#freepiKeysBody tr').forEach(row => {
    const main = row.querySelector('.eg-input[data-eg="freepi"][data-slot="main"]');
    if (!main) return;
    let dirty = stageRowBindingClear(row, 'freepi');
    const cb = row.querySelector('input[data-fr]');
    if (cb && cb.checked) { cb.checked = false; dirty = true; }
    if (dirty) markRowDirty(row, 'freepi');
  });
}

async function saveFreepiKeyEdits() {
  const rows = [...document.querySelectorAll('#freepiKeysBody tr')].filter(r => r.querySelector('.eg-input'));
  let changed = 0, failed = 0;
  for (const row of rows) {
    const mainInput = row.querySelector('.eg-input[data-eg="freepi"][data-slot="main"]');
    const index = Number(mainInput.dataset.egid);
    const main = mainInput.dataset.value || '';
    const rcb = row.querySelector('input[data-fr]');
    const snap = freepiKeySnapshot[index] || { main: '', backup: '', routing: true };
    const backup = row.querySelector('.eg-input[data-eg="freepi"][data-slot="backup"]')?.dataset.value ?? snap.backup;
    try {
      if (main !== snap.main || backup !== snap.backup) {
        await api('POST', '/freepi/keys/proxy', { index: index, main: main, backup: backup });
      }
      if (rcb && rcb.checked !== snap.routing) {
        await api('POST', '/freepi/keys/routing', { index: Number(rcb.dataset.fr), enabled: rcb.checked });
      }
      if (main !== snap.main || backup !== snap.backup || (rcb && rcb.checked !== snap.routing)) changed++;
      row.classList.remove('tr-dirty');
    } catch (e) { failed++; }
  }
  clearDirtyMarks('freepiKeysBody', 'freepiKeysSaveBtn');
  if (failed) toast(T('save_failed_for') + failed + T('account_s'), 'error');
  else if (!changed) toast(T('no_changes_to_save'), 'info');
  else toast(T('saved'), 'success');
  loadFreepiConfig(); loadStats();
}

function resetFreepiKeyEdits() {
  clearDirtyMarks('freepiKeysBody', 'freepiKeysSaveBtn');
  loadFreepiConfig();
}

async function saveFreepiRateLimit() {
  try {
    await api('POST', '/freepi/config/update', {
      maxConcurrency: parseInt(_('freepiMaxConc').value, 10) || 8,
      retries: parseInt(_('freepiRetries').value, 10) || 3,
    });
    toast(T('saved'), 'success');
    loadFreepiConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

async function saveFreepiWeightConfig() {
  // 同一按钮保存权重优化、会话粘性与版本覆盖（都在 FreePI configuration 区）。
  const iv = parseInt(_('freepiWeightInterval').value, 10);
  if (Number.isNaN(iv) || iv < 0) { toast(T('freepi_weight_interval_invalid'), 'error'); return; }
  // 版本覆盖：空 = 清除回落内置默认；非空必须 x.y.z（服务端同样校验）
  const cvEl = _('freepiClientVersion');
  const cv = cvEl ? cvEl.value.trim() : '';
  if (cv && !/^\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(cv)) { toast(T('freepi_client_version_invalid'), 'error'); return; }
  try {
    await api('POST', '/freepi/config/update', {
      weightOptimize: _('freepiWeightOpt').checked, weightInterval: iv,
      sessionSticky: _('freepiStickyOpt').checked, clientVersion: cv
    });
    toast(T('saved'), 'success');
    loadFreepiConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

async function clearFreepiStickySessions() {
  if (!confirm(T('clear_session_bindings_confirm'))) return;
  try {
    await api('POST', '/freepi/sticky/clear', {});
    toast(T('session_bindings_cleared'), 'success');
    loadFreepiConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

async function deleteFreepiKey(id, btn) {
  if (!confirm(T('delete_this_key_1'))) return;
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  try {
    await api('POST', '/freepi/keys/delete', { index: Number(id) });
    toast(T('deleted_1'), 'success');
  } catch (e) {
    toast(T('delete_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
    loadFreepiConfig(); loadStats();
  }
}

/* ---- 测试（/me 免费，不打对话额度） ---- */
async function testFreepiKey(id, btn) {
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('testing'); }
  try {
    const d = await api('POST', '/freepi/keys/test', { index: Number(id) });
    const r = (d.data && d.data) || {};
    const ok = d.success === true;
    const msg = ok
      ? T('test_passed') + (r.latencyMs != null ? ' (' + r.latencyMs + 'ms)' : '') + (r.creditsLeft != null ? ' · ' + fmtNum(r.creditsLeft) + '/' + fmtNum(r.creditsAllowance) : '')
      : T('test_failed') + (r.reason || r.error || '');
    toast(msg, ok ? 'success' : 'error', 6000);
  } catch (e) {
    toast(T('test_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
    loadFreepiConfig();
  }
}

async function batchTestFreepiKeys() {
  // 封禁平台整平台跳过（批量测试跑在最外层，2026-11-02 用户定）
  await fetchPlatformBans();
  if (platformBans.has('freepi')) {
    toast(T('platform_is_banned_in_gateway_settings_test_skip'), 'info');
    return { tested: 0, skipped: 0, banned: true };
  }
  const btn = _('freepiTestBtn');
  // 只测能路由的凭据（路由关闭的 key 请求到不了，跳过）
  const all = Object.keys(freepiKeySnapshot);
  const ids = all.filter(id => freepiKeySnapshot[id] && freepiKeySnapshot[id].routing !== false);
  const skipped = all.length - ids.length;
  if (!ids.length) {
    if (all.length) toast(T('no_routable_credentials'), 'info');
    else toast(T('no_keys_to_test'), 'info');
    return { tested: 0, skipped };
  }
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  let ok = 0, err = 0;
  try {
    for (let i = 0; i < ids.length; i++) {
      if (btn) btn.innerHTML = '<span class="loading"></span>' + (i + 1) + '/' + ids.length;
      try {
        const d = await api('POST', '/freepi/keys/test', { index: Number(ids[i]) });
        if (d.success === true) ok++; else err++;
      } catch (e) { err++; }
    }
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
  toast(T('batch_test_done') + ids.length + T('tested') + ok + T('ok') + (err ? T(', ') + err + T('error_1') : '') +
    (skipped ? T(', ') + skipped + T('skipped_unroutable') : ''),
    err ? 'warning' : 'success', 6000);
  loadFreepiConfig();
  return { tested: ids.length, skipped };
}

// 批量刷新每日 credits（串行 /me，免费；testAllCredentialPlatforms 复用同函数）
async function batchFreepiCredits() {
  const btn = _('freepiCreditsBtn');
  const all = Object.keys(freepiKeySnapshot);
  const ids = all.filter(id => freepiKeySnapshot[id] && freepiKeySnapshot[id].routing !== false);
  if (!ids.length) { toast(T('no_routable_credentials'), 'info'); return; }
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  let ok = 0, err = 0;
  try {
    const d = await api('POST', '/freepi/credits/refresh', {});
    ok = (d.data && d.data.refreshed) || 0;
    err = (d.data && d.data.failed) || 0;
  } catch (e) { err = ids.length; }
  finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
  }
  toast(T('credits_refreshed') + ok + (err ? T(', ') + err + T('failed_1') : ''), err ? 'warning' : 'success', 6000);
  loadFreepiConfig();
}

async function refreshFreepiModels(btn) {
  const ks = (freepiConfig && freepiConfig.keyStates) || [];
  if (!ks.length) { toast(T('add_a_credential_first'), 'error'); return; }
  if (!ks.some(k => k.routingEnabled !== false)) { toast(T('no_available_credentials'), 'error'); return; }
  return refreshCatalog(btn, {
    label: 'FreePI',
    endpoint: '/freepi/models/refresh',
    body: {},
    reload: loadFreepiConfig
  });
}

/* ---- 添加 key 弹窗（JWT-----昵称 多行，other 同款格式） ---- */
function openFreepiKeyAddDialog() {
  _('freepiKeyAddInput').value = '';
  freepiDeviceResetUI();
  _('freepiKeyAddDialog').showModal();
}
function closeFreepiKeyAddDialog() {
  freepiDeviceResetUI();
  _('freepiKeyAddDialog').close();
}

/* ---- GitHub 设备码授权（面板加号通道；start/poll 形态对齐 wb 面板内嵌
   OAuth 登录——轮询由前端驱动，服务端无会话状态，sessionId 回传） ---- */
let freepiDeviceTimer = null;
function freepiDeviceResetUI() {
  if (freepiDeviceTimer) { clearTimeout(freepiDeviceTimer); freepiDeviceTimer = null; }
  const p = _('freepiDeviceProgress');
  if (p) p.style.display = 'none';
  const s = _('freepiDeviceStatus');
  if (s) s.textContent = '';
}
async function freepiDeviceStartFlow() {
  const btn = _('freepiDeviceBtn');
  btn.disabled = true;
  try {
    const d = await api('POST', '/freepi/device/start', {});
    _('freepiDeviceProgress').style.display = 'block';
    const a = _('freepiDeviceLink');
    a.href = d.data.url; a.textContent = d.data.url;
    _('freepiDeviceCode').textContent = d.data.userCode;
    _('freepiDeviceStatus').textContent = T('freepi_device_waiting');
    const interval = Math.max(Number(d.data.interval) || 5, 3) * 1000;
    freepiDevicePollLoop(d.data.sessionId, interval);
  } catch (e) { toast(T('freepi_device_start_failed') + e.message, 'error', 8000); }
  finally { btn.disabled = false; }
}
async function freepiDevicePollLoop(sessionId, interval) {
  let errStreak = 0;
  const tick = async () => {
    if (!_('freepiKeyAddDialog').open) { freepiDeviceTimer = null; return; }
    let d = null;
    try {
      d = await api('POST', '/freepi/device/poll', { sessionId });
      errStreak = 0;
    } catch (e) {
      if (++errStreak >= 10) {
        _('freepiDeviceStatus').textContent = T('freepi_device_stopped') + e.message;
        freepiDeviceTimer = null;
        return;
      }
      _('freepiDeviceStatus').textContent = T('freepi_device_retrying') + e.message;
      freepiDeviceTimer = setTimeout(tick, interval);
      return;
    }
    const st = d.data && d.data.status;
    if (st === 'done') {
      freepiDeviceTimer = null;
      const nick = d.data.nickname ? ' (' + d.data.nickname + ')' : '';
      toast(T('added') + ': ' + (d.data.handle || T('freepi_account')) + nick, 'success');
      closeFreepiKeyAddDialog();
      loadFreepiConfig();
      return;
    }
    if (st === 'failed') {
      freepiDeviceTimer = null;
      _('freepiDeviceStatus').textContent = T('freepi_device_failed') + (d.data.message || '');
      return;
    }
    _('freepiDeviceStatus').textContent = T('freepi_device_waiting');
    freepiDeviceTimer = setTimeout(tick, interval);
  };
  freepiDeviceTimer = setTimeout(tick, interval);
}

async function freepiKeyAddFromDialog() {
  const text = _('freepiKeyAddInput').value.trim();
  if (!text) { toast(T('enter_at_least_one_key'), 'error'); return; }
  const lines = text.split('\n').map(s => s.trim()).filter(Boolean);
  const keys = [], nicks = [];
  lines.forEach(l => {
    let key = l, nick = '';
    const i = l.indexOf('-----');
    if (i > 0) { key = l.slice(0, i); nick = l.slice(i + 5).trim(); }
    keys.push(key); nicks.push(nick);
  });
  try {
    const r = await api('POST', '/freepi/keys/update', { add: keys, nicknames: nicks.reduce((m, n, i) => { if (n) m[keys[i]] = n; return m; }, {}) });
    closeFreepiKeyAddDialog();
    const added = (r.data && r.data.added) != null ? r.data.added : keys.length;
    toast(T('added') + ' ' + added + ' ' + T('keys'), 'success');
    loadFreepiConfig();
  } catch (e) { toast(T('add_failed') + e.message, 'error', 8000); }
}

/* ---- 账号编辑弹窗（昵称 + key 明文可改，other 同款） ---- */
function openFreepiKeyEditDialog(index) {
  freepiEditSnapshot = { index, keyMask: '' };
  const ks = (freepiConfig && freepiConfig.keyStates) || [];
  if (ks[index]) freepiEditSnapshot.keyMask = ks[index].keyMask || '';
  _('freepiKeyEditNick').value = frNickByIndex[index] || '';
  _('freepiKeyEditKey').value = '';
  const m = freepiEditSnapshot.keyMask;
  _('freepiKeyEditKey').placeholder = m.length > 12 ? m.slice(0, 12) : m;
  freepiEditCred = { revealed: false, plain: '' };
  _('freepiKeyEditDialog').showModal();
}
function closeFreepiKeyEditDialog() { const d = _('freepiKeyEditDialog'); if (d && d.open) d.close(); }
async function freepiEditFetchPlain() {
  if (!freepiEditCred.plain) {
    const d = await api('POST', '/freepi/keys/get', { index: freepiEditSnapshot.index });
    freepiEditCred.plain = (d.data && d.data.key) || '';
  }
  return freepiEditCred.plain;
}
async function freepiEditToggleReveal() {
  const snap = freepiEditSnapshot; if (!snap) return;
  const tok = _('freepiKeyEditKey');
  if (freepiEditCred.revealed) { freepiEditCred.revealed = false; tok.value = ''; tok.placeholder = snap.keyMask; return; }
  try { tok.value = await freepiEditFetchPlain(); freepiEditCred.revealed = true; }
  catch (e) { toast(T('load_failed') + e.message, 'error'); }
}
async function freepiEditCopyKey() {
  try { copyText(await freepiEditFetchPlain()); }
  catch (e) { toast(T('load_failed') + e.message, 'error'); }
}
async function freepiKeyEditFromDialog() {
  const snap = freepiEditSnapshot;
  if (!snap) return;
  const btn = _('freepiKeyEditSubmit');
  btn.disabled = true;
  try {
    const body = { nickEdits: [{ index: snap.index, nickname: _('freepiKeyEditNick').value.trim() }] };
    const newKey = _('freepiKeyEditKey').value.trim();
    if (newKey) {
      const shape = newKey.split('.');
      if (shape.length !== 3) { toast(T('freepi_jwt_shape'), 'error', 8000); return; }
      body.renames = [{ index: snap.index, to: newKey }];
    }
    await api('POST', '/freepi/keys/update', body);
    toast(T('saved'), 'success');
    closeFreepiKeyEditDialog();
    loadFreepiConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
  finally { btn.disabled = false; }
}

// ========== Combos (alias models) ==========
const comboModels = { cline: [], zen: [], workbuddy: [] };

async function fillComboModels() {
  const platform = _('comboPlatform').value;
  const sel = _('comboTarget');
  try {
    if (!comboModels[platform].length) {
      if (platform === 'cline') {
        const d = await api('GET', '/models');
        // /admin/api/models 返回 feed 原样 ID（内部裸形态，cline-free/* 条目
        // 自带前缀）——combo target 用上游真实 ID，不经对外 cline: 展示前缀，
        // 改写后按裸名/双形态查找直连上游。
        comboModels.cline = (d.data.models || []).map(m => m.id).filter(Boolean);
      } else if (platform === 'zen') {
        const d = await api('GET', '/opencode/models');
        comboModels.zen = (d.data.models || []).map(m => m.id).filter(Boolean);
      } else if (platform === 'workbuddy') {
        const all = await fetchWorkbuddyModels();
        comboModels.workbuddy = all.filter(wbModelMatchesFilter)
          .sort((a, b) => wbRate(a) - wbRate(b))
          .map(m => m.id).filter(Boolean);
      } else if (platform === 'freepi') {
        const d = await api('GET', '/freepi/config');
        comboModels.freepi = ((d.data || {}).models || [])
          .map(m => (typeof m === 'string' ? m : m.id)).filter(Boolean);
      }
    }
    if (!comboModels[platform].length) { sel.innerHTML = '<option value="">' + T('no_models_on_this_platform') + '</option>'; return; }
    sel.innerHTML = comboModels[platform].map(id => '<option value="' + esc(id) + '">' + esc(id) + '</option>').join('');
  } catch (e) { sel.innerHTML = '<option value="">Failed to load model list</option>'; }
}

async function loadCombos() {
  try {
    const d = await api('GET', '/combos');
    const combos = d.data.combos || [];
    if (!combos.length) { _('combosList').innerHTML = '<div class="hint">No combos yet — create one with the form above.</div>'; return; }
    _('combosList').innerHTML = '<div class="table-wrap"><table><thead><tr><th style="text-align:left" data-i18n="Alias ID">Alias ID</th><th data-i18n="Platform">Platform</th><th style="text-align:left" data-i18n="Target model">Target model</th><th data-i18n="Proxy">Proxy</th><th data-i18n="Created">Created</th><th data-i18n="Actions">Actions</th></tr></thead><tbody>' +
      combos.map(c => '<tr>' +
        '<td style="text-align:left;font-family:monospace;font-weight:600">' + esc(c.id) + '</td>' +
        '<td><span class="model-tag">' + esc(c.platform === 'zen' ? 'opencode' : c.platform) + '</span></td>' +
        '<td style="text-align:left;font-family:monospace">' + esc(c.target) + '</td>' +
        '<td>' + (c.useProxies ? '<span class="model-tag" style="color:var(--accent2)">socks5 pool</span>' : '-') + '</td>' +
        '<td style="font-size:11px">' + (c.createdAt ? new Date(c.createdAt).toLocaleString(TZ, TIME_OPT) : '-') + '</td>' +
        '<td><button class="btn btn-sm btn-danger" data-delcombo="' + esc(c.id) + '">' + T('delete') + '</button></td>' +
      '</tr>').join('') +
      '</tbody></table></div>';
    _('combosList').onclick = e => {
      const b = e.target.closest('button[data-delcombo]');
      if (b) deleteCombo(b.dataset.delcombo);
    };
  } catch (e) { _('combosList').textContent = T('failed_to_load_1') + e.message; }
}

async function createCombo() {
  const id = _('comboId').value.trim();
  const platform = _('comboPlatform').value;
  const target = _('comboTarget').value;
  if (!id) { toast('Enter an alias ID', 'error'); return; }
  if (!target) { toast('Select a target model', 'error'); return; }
  try {
    await api('POST', '/combos/create', { id, platform, target, useProxies: _('comboUseProxies').checked });
    toast(T('combo_created') + id + ' → ' + target, 'success');
    _('comboId').value = '';
    _('comboUseProxies').checked = false;
    loadCombos();
  } catch (e) { toast(T('create_failed') + e.message, 'error'); }
}

async function deleteCombo(id) {
  if (!confirm(T('delete_combo') + id + T('clients_using_this_alias_will_no_longer_be_able_'))) return;
  try {
    await api('POST', '/combos/delete', { id });
    toast('Combo deleted', 'success');
    loadCombos();
  } catch (e) { toast(T('delete_failed') + e.message, 'error'); }
}

// ========== Init ==========
loadStats();
loadAccounts();
loadKeys();
loadModels();
loadConfig();
loadRuntimeFlags();
restoreTab();
// 凭据列表折叠（六平台 details.cred-fold）：初始态取 localStorage（缺省展开）。
// toggle 事件不冒泡，用 capture 委托统一收口；写 localStorage 失败（隐私模式）静默降级为不记忆。
document.querySelectorAll('details.cred-fold[id]').forEach(d => {
  try { const v = localStorage.getItem('credfold.' + d.id); if (v !== null) d.open = v === '1'; } catch (e) {}
});
document.addEventListener('toggle', e => {
  const d = e.target;
  if (d.tagName === 'DETAILS' && d.classList.contains('cred-fold') && d.id) {
    try { localStorage.setItem('credfold.' + d.id, d.open ? '1' : '0'); } catch (e) {}
  }
}, true);
// 拖拽排序（Account pool 三菜单）：submit 即时落库，reload 重拉对齐派生状态
// （ocKeysBody 的 index 暂存协议、Cline 的轮转游标、wb 的 order 持久化）。
enableRowDragReorder('accountTableBody', ids => api('POST', '/accounts/reorder', { order: ids }), loadAccounts);
enableRowDragReorder('ocKeysBody', ids => api('POST', '/opencode/keys/reorder', { order: ids.map(Number) }), loadOcConfig);
enableRowDragReorder('otherKeysBody', ids => {
  const p = currentOtherSlug;
  return api('POST', '/other/keys/reorder', { slug: p, order: ids.map(Number) });
}, loadOtherConfig);
enableRowDragReorder('freepiKeysBody', ids => api('POST', '/freepi/keys/reorder', { order: ids.map(Number) }), loadFreepiConfig);
enableRowDragReorder('wbAccountsBody', ids => api('POST', '/workbuddy/reorder', { uids: ids }), loadWorkbuddyAccounts);
// 平台概览只在仪表盘可见时轮询（loadStats 现在打三个接口，隐藏页轮询纯浪费）
setInterval(() => { if (_('tab-dashboard').style.display !== 'none') loadStats(); }, 10000);
setInterval(() => { if (logsAuto && _('tab-logs').style.display !== 'none') loadLogs(); }, 8000);
</script>
</body>
</html>`
