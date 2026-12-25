package panel

// 面板 JS 核心段：tailHTML（script 开头/主题/工具/i18n 语言判定）+ jsCorePostHTML（T()/导航），i18nJS 插在两者之间拼装。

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
// ===== key 表暂存/保存共享实现（2026-12-04）=====
// zen/other/freepi 三张 key 表的「批量路由暂存 / 清代理暂存 / 保存」此前
// 各写一份（相似度 0.87~0.94），差异只有 tbody、data-eg、路由属性名、
// 快照表、接口前缀与 slug。这里收成一份，平台用 KEY_TABLE 声明差异。
const KEY_TABLE = {
  key:    { body: 'ocKeysBody',    eg: 'key',    attr: 'data-zr',  snap: () => keySnapshot,      api: '/opencode/keys', slug: () => '' },
  other:  { body: 'otherKeysBody', eg: 'other',  attr: 'data-otr', snap: () => otherKeySnapshot, api: '/other/keys',    slug: () => (currentOtherPlatform() || {}).slug || '' },
  freepi: { body: 'freepiKeysBody', eg: 'freepi', attr: 'data-fr', snap: () => freepiKeySnapshot, api: '/freepi/keys',   slug: () => '' },
};
function stageAllKeyRouting(plat, enabled) {
  const spec = KEY_TABLE[plat];
  let staged = 0, same = 0;
  document.querySelectorAll('#' + spec.body + ' input[' + spec.attr + ']').forEach(cb => {
    const snap = spec.snap()[cb.dataset[spec.attr.slice(5)]];
    if (snap && snap.routing === enabled) { same++; return; }
    cb.checked = enabled;
    markRowDirty(cb.closest('tr'), plat);
    staged++;
  });
  stageBatchResult(staged, same, 0);
}
function stageClearKeyTableProxies(plat) {
  const spec = KEY_TABLE[plat];
  document.querySelectorAll('#' + spec.body + ' tr').forEach(row => {
    if (!row.querySelector('.eg-input[data-eg="' + spec.eg + '"][data-slot="main"]')) return;
    let dirty = stageRowBindingClear(row, plat);
    const cb = row.querySelector('input[' + spec.attr + ']');
    if (cb && cb.checked) { cb.checked = false; dirty = true; }
    if (dirty) markRowDirty(row, plat);
  });
}
// saveRowsSkeleton 暂存行保存的公共骨架（2026-12-06 抽象重构 A4）：四张凭据
// 表（wb / acc / misakano×3 / KEY_TABLE×3）共用「遍历行 → 行级 diff 提交 →
// 计数 → 清暂存标记 → 统一 toast → 重载」序列。submitRow 返回 'skip'（行缺
// 主输入框等，不碰暂存标记）/ true（有变更）/ false（无变更）；抛错计 failed。
// 行数收益有限（各表行级逻辑本就不同），价值在 toast/清标语义单点化防漂移。
async function saveRowsSkeleton(spec) {
  let changed = 0, failed = 0;
  for (const row of spec.rows()) {
    let out;
    try {
      out = await spec.submitRow(row);
    } catch (e) { failed++; continue; }
    if (out !== 'skip') {
      if (out === true) changed++;
      row.classList.remove('tr-dirty');
    }
  }
  clearDirtyMarks(spec.dirtyBody, spec.saveBtn);
  if (failed) toast(T('save_failed_for') + failed + T('account_s'), 'error');
  else if (!changed) toast(T('no_changes_to_save'), 'info');
  else toast(T('saved'), 'success');
  await spec.reload();
}

async function saveKeyTableEdits(plat, reload) {
  const spec = KEY_TABLE[plat];
  await saveRowsSkeleton({
    rows: () => [...document.querySelectorAll('#' + spec.body + ' tr')].filter(r => r.querySelector('.eg-input')),
    dirtyBody: spec.body,
    saveBtn: spec.body.replace('Body', '') + 'SaveBtn',
    reload: reload,
    submitRow: async row => {
      const mainInput = row.querySelector('.eg-input[data-eg="' + spec.eg + '"][data-slot="main"]');
      const index = Number(mainInput.dataset.egid);
      const main = mainInput.dataset.value || '';
      const rcb = row.querySelector('input[' + spec.attr + ']');
      const snap = spec.snap()[index] || { main: '', backup: '', routing: true };
      const backup = row.querySelector('.eg-input[data-eg="' + spec.eg + '"][data-slot="backup"]')?.dataset.value ?? snap.backup;
      const slug = spec.slug();
      const extra = slug ? { slug: slug } : {};
      let changed = false;
      if (main !== snap.main || backup !== snap.backup) {
        await api('POST', spec.api + '/proxy', Object.assign({ index: index, main: main, backup: backup }, extra));
        changed = true;
      }
      if (rcb && rcb.checked !== snap.routing) {
        await api('POST', spec.api + '/routing', Object.assign({ index: index, enabled: rcb.checked }, extra));
        changed = true;
      }
      return changed;
    },
  });
}

// ========== i18n（English / 简体中文） ==========
// 机制：I18N 按 key→{en,zh} 对照（将来加德语只需在 LANGS 追加 'de' 并在
// 各词条加 de 列，lookup 逻辑不动）。静态文案用 data-i18n="key" 标记；
// 动态拼接串在渲染处用 T('key')；其余静态/动态纯文本节点由
// MutationObserver 按英文源文即时翻译（过渡兜底）；confirm() 只能显式 T()。
// 切换语言 = 保存 localStorage 偏好 + location.reload()（避免维护反向映射，
// 也保证重载后静态文本从首次渲染起就是目标语言）。
const LANGS = ['en', 'zh']; // 加语言：在此追加语言码，并给 I18N 每个 key 加同名语言列
let LANG = LANGS.includes(localStorage.getItem('lang')) ? localStorage.getItem('lang') : ((navigator.language || '').toLowerCase().startsWith('zh') ? 'zh' : 'en'); // 无偏好时跟随浏览器语言
function lookup(key) { // 按当前语言查词条；缺 key/缺语言列回退 en，没有则回退 key 本身
  const e = I18N[key];
  if (!e) return key;
  return e[LANG] || e.en || key;
}
`

const jsCorePostHTML = `function T(key) { return lookup(key); }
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
  // 隐藏平台页签不允许经 URL hash / 直接调用打开（服务端 API 会 404，前端也不应
  // 展示隐藏平台或触发其加载请求）。
  const tabPlatform = { accounts: 'cline', opencode: 'zen', workbuddy: 'workbuddy', other: 'other', freepi: 'freepi', traework: 'traework', xhxwork: 'xhxwork', loomy: 'loomy', codearts: 'codearts' };
  if (tabPlatform[name] && platformKeyHidden(tabPlatform[name])) name = 'dashboard';
  document.querySelectorAll('.nav-item').forEach(e => {
    e.classList.toggle('active', e.dataset.tab === name);
  });
  document.querySelectorAll('.tab-panel').forEach(e => e.style.display = 'none');
  _('tab-' + name).style.display = 'block';
  if (name === 'dashboard') { loadStats(); loadAccounts(); }
  if (name === 'accounts') { loadAccounts(); loadModels(); }
  if (name === 'traework' || name === 'xhxwork' || name === 'loomy' || name === 'codearts') misakanoSwitchTab(name);
  if (name === 'settings') { loadKeys(); loadConfig(); loadPlatformBans(); loadExclusivePlatforms(); loadAccountStrategy(); loadHedgeEnabled(); loadToolRename(); }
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

`
