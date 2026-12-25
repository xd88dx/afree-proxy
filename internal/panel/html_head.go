package panel

// 面板共享骨架 HTML 段（head/CSS/导航骨架/共享 tab），由 html.go 按序拼装。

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
.gw-grid{display:grid;grid-template-columns:1fr 1fr;gap:0}
.gw-cell{padding:2px 18px 14px 0}
.gw-cell+.gw-cell{border-left:1px solid var(--border);padding-left:18px;padding-right:0}
.gw-wide{border-top:1px solid var(--border);padding:14px 0 2px}
.gw-row{display:flex;gap:10px;align-items:center}
@media(max-width:900px){.gw-grid{grid-template-columns:1fr}.gw-cell{padding-right:0}.gw-cell+.gw-cell{border-left:none;border-top:1px solid var(--border);padding-left:0;padding-top:14px}}
.gw-sub-title{font-weight:600;font-size:13.5px;display:flex;align-items:center;gap:8px;margin-bottom:12px}
.gw-sub-title .sec-ico{width:17px;height:17px;display:inline-flex;align-items:center;justify-content:center;flex-shrink:0}
.gw-sub-title .sec-ico svg{width:15px;height:15px;stroke:var(--text2);fill:none;stroke-width:1.7;stroke-linecap:round;stroke-linejoin:round}

/* ===== Tables ===== */
.table-wrap{overflow-x:auto}

table{width:100%;border-collapse:collapse}
th,td{text-align:left;padding:10px 14px;border-bottom:1px solid var(--border);font-size:13px;white-space:nowrap}
/* 凭据表统一对齐（2026-12-02 用户定）：除账号列外，表头与数据全部居中。
   账号列用 :has(#tbody) 提高优先级，压过上面按 tbody 的通用 th 居中规则。 */
table.cred-grid th,table.cred-grid td{text-align:center}
/* 自定义别名列表：表头与数据全部居中（2026-12-05 用户定）。 */
table.combo-grid th,table.combo-grid td{text-align:center}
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
/* 凭据表格全列居中（2026-10-29 用户定；2026-12-06 去冗余，视觉不变）：
   裸 th 已覆盖全页所有表头（现状口径：所有表头居中，不止凭据表），td 仍按
   各凭据表枚举；nick-wrap / wb-account 是 flex 容器，text-align 管不到，
   单独补 justify-content。 */
th,#accountTableBody td,#ocKeysBody td,#wbAccountsBody td,#otherKeysBody td,#wbShareBody td,#freepiKeysBody td{text-align:center}
/* 账号/Key 列（各表第 2 列）：表头居中，内容左对齐（2026-10-29 用户定） */
#accountTableBody td:nth-child(2),#ocKeysBody td:nth-child(2),#wbAccountsBody td:nth-child(2),#otherKeysBody td:nth-child(2),#freepiKeysBody td:nth-child(2){text-align:left}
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
      <div class="dash-card" onclick="switchTab('codearts')">
        <div class="dash-name">CodeArts</div>
        <div class="dash-stats" id="dashCodearts">-</div>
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
      <div class="stat-card" data-plat="cline"><div class="stat-name">Cline</div><div class="stat-line" id="reqCline">-</div></div>
      <div class="stat-card" data-plat="freepi"><div class="stat-name">FreePI</div><div class="stat-line" id="reqFreepi">-</div></div>
      <div class="stat-card" data-plat="zen"><div class="stat-name">OpenCode</div><div class="stat-line" id="reqZen">-</div></div>
      <div class="stat-card" data-plat="workbuddy"><div class="stat-name">WorkBuddy</div><div class="stat-line" id="reqWb">-</div></div>
      <div class="stat-card" data-plat="loomy"><div class="stat-name">Loomy</div><div class="stat-line" id="reqLoomy">-</div></div>
      <div class="stat-card" data-plat="xhxwork"><div class="stat-name">XhxWork</div><div class="stat-line" id="reqXhxwork">-</div></div>
      <div class="stat-card" data-plat="codearts"><div class="stat-name">CodeArts</div><div class="stat-line" id="reqCodearts">-</div></div>
      <div class="stat-card" data-plat="traework"><div class="stat-name">TraeWork</div><div class="stat-line" id="reqTraework">-</div></div>
      <div class="stat-card" data-plat="other"><div class="stat-name">Other</div><div class="stat-line" id="reqOther">-</div></div>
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
      <div style="font-size:12px;color:var(--text2);margin-bottom:6px" data-i18n="zone_realms_hint">Platform declaration: tick a platform to mark it as having a domestic side. WorkBuddy and TraeWork split by credential region automatically — domestic credentials prefer CN exits, international (gb) credentials use non-CN exits only. Every other platform is domestic-only. Unticked platforms have no domestic side and may use every exit.</div>
      <div style="display:flex;gap:10px;align-items:flex-start;margin-bottom:10px">
        <div style="flex:1;position:relative">
          <div class="pr-tagbox pb-box" id="zoneRealmBox" style="margin-top:0;min-height:34px" onclick="toggleZoneRealmMenu(event)">
            <span id="zoneRealmChips" style="display:contents"></span>
            <input class="pr-tagin" readonly placeholder="Click to pick CN platforms…" data-i18n-placeholder="pick_cn_platforms">
          </div>
          <div id="zoneRealmMenu" class="pb-menu" style="display:none"></div>
        </div>
        <div style="display:flex;gap:8px;margin-top:2px">
          <button class="btn btn-sm btn-warn btn-static" onclick="resetZoneRealms()" data-i18n="discard">Discard</button>
        </div>
      </div>
    </div>
    <div class="hint" style="margin-bottom:14px" data-i18n="exclusion_scope_hint">Exclusions and manual cooldowns apply to both batch operations — one-click bind and reorder-by-latency — and manual cooldowns are also skipped by runtime routing; the binding cap applies to reorder only. Manual bindings are unrestricted. Credentials of platforms declared CN-domain above skip automatic assignment, and the exits they hold are never reassigned within the same platform.</div>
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
      <div class="pp-card" data-plat="cline">
        <label>Cline</label>
        <select id="ppCline"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">Cline accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card" data-plat="freepi">
        <label>FreePI</label>
        <select id="ppFreepi"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">FreePI keys without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card" data-plat="zen">
        <label>OpenCode</label>
        <select id="ppZen"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">OpenCode keys without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card" data-plat="workbuddy">
        <label>WorkBuddy</label>
        <select id="ppWb"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">WorkBuddy accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card" data-plat="loomy">
        <label>Loomy</label>
        <select id="ppLoomy"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">Loomy accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card" data-plat="xhxwork">
        <label>XhxWork</label>
        <select id="ppXhxwork"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">XhxWork accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card" data-plat="codearts">
        <label>CodeArts</label>
        <select id="ppCodearts"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">CodeArts accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card" data-plat="traework">
        <label>TraeWork</label>
        <select id="ppTraework"><option value="true">Proxy</option><option value="false">Direct connection</option></select>
        <div class="hint">TraeWork accounts without proxy bindings follow this switch.</div>
      </div>
      <div class="pp-card" data-plat="other">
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
        <th style="text-align:center;cursor:pointer;user-select:none" onclick="ppTestSortToggle()" title="Latest manual latency test: min / median over up to 3 HTTPS probes to the configured target through the same dial stack as real traffic; the samples also feed the rate and handshake stats. Routing and cooldowns are untouched. Click to sort."><span data-i18n="test_latency">Test latency</span><span id="ppTestSortMark"></span></th>
        <th style="text-align:center" data-i18n="Last OK">Last OK</th>
        <th style="text-align:center" data-i18n="pp_zone_col">CN prefer</th>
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
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.7 1.7 0 0 0-1.87-.34 1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09a1.7 1.7 0 0 0-1-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.7 1.7 0 0 0 .34-1.87 1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09a1.7 1.7 0 0 0 1.55-1 1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.7 1.7 0 0 0 1.87.34h0a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.55h0a1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.7 1.7 0 0 0-.34 1.87v0a1.7 1.7 0 0 0 1.55 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.55 1z"/></svg></span> <span data-i18n="gateway_policy">Gateway policy</span></div>
  <div class="section-body">
    <div class="gw-grid">
      <div class="gw-cell">
        <div class="gw-sub-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M4 7h11a4 4 0 0 1 0 8H6"/><path d="M8 11l-4 4 4 4"/><path d="M20 17H9"/></svg></span> <span data-i18n="account_rotation_strategy">Account strategy</span></div>
        <div class="gw-row">
          <select id="ppAccountStrategy" style="flex:1;min-width:0">
            <option value="round_robin" data-i18n="round_robin_default_rotate_through_every_routable_credential_in_order">Round robin (default) — rotate through every routable credential in order</option>
            <option value="fill" data-i18n="fill_always_the_first_routable_credential_no_rotation">Fill — always the first routable credential, no rotation</option>
            <option value="random" data-i18n="random_pick_a_routable_credential_at_random">Random — pick a routable credential at random</option>
          </select>
        </div>
        <div class="hint" data-i18n="strategy_scope_hint">Per-platform account selection strategy; WorkBuddy follows its own engine scheduling. POOL_STRATEGY env var takes precedence when set.</div>
        <div class="hint" id="ppAccountStrategyHint"></div>
      </div>
      <div class="gw-cell">
        <div class="gw-sub-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M13 2L4.5 12.5H11L9.5 22 19 10h-6.5L13 2z"/></svg></span> <span data-i18n="hedge_requests">Hedge requests</span></div>
        <div class="gw-row">
          <label class="pr-switch">
            <input type="checkbox" id="ppHedgeEnabled">
            <span data-i18n="hedge_requests_enable">Enable hedge requests</span>
          </label>
        </div>
        <div class="hint" data-i18n="hedge_requests_hint">If the first attempt returns no response headers within 8 seconds, a second attempt is sent in parallel with another credential/exit and whichever answers first wins. Platforms with session stickiness enabled are skipped automatically. The extra quota is only spent on slow tail requests.</div>
      </div>
    </div>
    <div class="gw-cell gw-wide">
      <div class="gw-sub-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><path d="M4 7h16M4 12h16M4 17h10"/></svg></span> <span data-i18n="tool_rename">Tool rename</span>
        <span class="hint" style="margin:0;font-weight:normal" data-i18n="tool_rename_hint">Outbound requests rename client tools to prefix+hash; responses restore original names automatically.</span>
      </div>
      <div class="gw-row">
        <div style="flex:2;position:relative;min-width:0">
          <div class="pr-tagbox tr-box" id="trPlatBox" onclick="toggleToolRenameMenu(event)">
            <span id="trPlatChips" style="display:contents"></span>
            <input class="pr-tagin" readonly placeholder="Click to pick platforms…" data-i18n-placeholder="tool_rename_pick_placeholder">
          </div>
          <div id="trPlatMenu" class="pb-menu" style="display:none"></div>
        </div>
        <input id="trPrefix" placeholder="mygw" style="flex:1;min-width:0">
      </div>
    </div>
    <div style="margin-top:12px">
      <button class="btn btn-primary" id="gatewayPolicySaveBtn" onclick="saveGatewayPolicy()" data-i18n="save">Save</button>
    </div>
  </div>
</div>
<div class="section">
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M5.6 5.6l12.8 12.8"/></svg></span> Banned platforms <span id="platformBanCount" class="probe-pill" style="font-weight:normal"></span></div>
  <div class="section-body">
    <div class="hint" style="margin-top:0" data-i18n="banned_platforms_hint">Banned platforms leave session routing: models disappear from /v1/models and calls fail immediately; maintenance tasks still run. Other sub-platforms can be banned separately. Changes are staged — click Save.</div>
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
  <div class="section-title"><span class="sec-ico"><svg viewBox="0 0 24 24"><rect x="4" y="10" width="16" height="11" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/></svg></span> Exclusive platforms <span id="exclusiveCount" class="probe-pill" style="font-weight:normal"></span></div>
  <div class="section-body">
    <div class="hint" style="margin-top:0" data-i18n="exclusive_platforms_hint">Exclusive platforms are served only by the exclusive instance. On a backup instance they are treated as never integrated: no models, 404, no tab, no maintenance. A stopped platform needs a process restart to re-enable. Changes are staged — click Save.</div>
    <div style="display:flex;gap:10px;align-items:flex-start;margin-top:10px">
      <div style="flex:1;position:relative">
        <div class="pr-tagbox pb-box" id="exclusiveBox" style="margin-top:0;min-height:38px" onclick="toggleExclusiveMenu(event)">
          <span id="exclusiveChips" style="display:contents"></span>
          <input class="pr-tagin" readonly placeholder="Click to pick exclusive platforms…" data-i18n-placeholder="pick_exclusive_platforms">
        </div>
        <div class="hint" style="margin-top:4px"><span id="exclusiveNodeState" style="font-weight:600"></span></div>
        <div id="exclusiveMenu" class="pb-menu" style="display:none"></div>
      </div>
      <div style="display:flex;gap:8px;margin-top:6px">
        <button class="btn btn-sm btn-warn btn-static" id="exclusiveResetBtn" style="white-space:nowrap" onclick="resetExclusivePlatforms()" title="Discard staged selections and reload the saved list" data-i18n="discard">Discard</button>
        <button class="btn btn-sm btn-primary btn-static" id="exclusiveApplyBtn" style="white-space:nowrap" onclick="applyExclusivePlatforms()" data-i18n="save">Save</button>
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
        <select id="comboPlatform" onchange="fillComboModels()"><option value="cline">Cline</option><option value="freepi">FreePI</option><option value="zen">OpenCode</option><option value="workbuddy">WorkBuddy</option><option value="loomy">Loomy</option><option value="xhxwork">XhxWork</option><option value="codearts">CodeArts</option><option value="traework">TraeWork</option></select>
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
