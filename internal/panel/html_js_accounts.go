package panel

// 面板 JS：API helper/仪表盘/账号表/代理绑定/延迟重排/添加凭据。

const jsAccountsHTML = `// ========== API helper ==========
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
// 请求序号守卫（2026-12-11 审计 L2）：轮询与切页重入的在途响应不得
// 乱序覆盖；nextSeq 取号、isStale 比对，与 vendor seq 模式同口径。
const _seqs = {};
function nextSeq(kind) { _seqs[kind] = (_seqs[kind] || 0) + 1; return _seqs[kind]; }
function isStaleSeq(kind, n) { return _seqs[kind] !== n; }

async function loadStats() {
  const mySeq = nextSeq('stats');
  // 隐藏平台不再发注定 404 的请求（2026-12-11 审计 C3）：判定未加载完成
  // 时（hiddenPlatforms 为空且未 loaded）保守直发，与测试路径口径一致。
  const visible = (key) => !platformKeyHidden(key);
  const stale = () => isStaleSeq('stats', mySeq);
  try {
    if (stale()) return;
    const d = await api('GET', '/stats');
    if (stale()) return;
    const s = d.data;
    setDash('dashCline', 'accounts', s.total, s.active, s.cooldown);
  } catch (e) { /* ignore */ }
  try {
    if (!visible('zen')) throw new Error('hidden');
    const d = await api('GET', '/opencode/config');
    if (stale()) return;
    const ks = (d.data && d.data.keyStates) || [];
    setDash('dashOc', 'keys', ks.length, ks.filter(k => k.routingEnabled !== false).length, ks.filter(k => k.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    if (!visible('workbuddy')) throw new Error('hidden');
    const ov = await wbCall('overview');
    if (stale()) return;
    setDash('dashWb', 'accounts', ov.total, ov.healthy, ov.cooling);
  } catch (e) { /* ignore */ }
  try {
    if (!visible('other')) throw new Error('hidden');
    const d = await api('GET', '/other/config');
    if (stale()) return;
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
    if (!visible('freepi')) throw new Error('hidden');
    const d = await api('GET', '/freepi/config');
    if (stale()) return;
    const ks = (d.data && d.data.keyStates) || [];
    setDash('dashFreepi', 'keys', ks.length, ks.filter(k => k.routingEnabled !== false).length, ks.filter(k => k.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    if (!visible('traework')) throw new Error('hidden');
    const twd = await api('GET', '/traework/accounts');
    if (stale()) return;
    const twa = (twd.data && twd.data.accounts) || [];
    setDash('dashTraework', 'accounts', twa.length, (twd.data && twd.data.routable) || 0, twa.filter(a => a.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    if (!visible('xhxwork')) throw new Error('hidden');
    const xhd = await api('GET', '/xhxwork/accounts');
    if (stale()) return;
    const xha = (xhd.data && xhd.data.accounts) || [];
    setDash('dashXhxwork', 'accounts', xha.length, (xhd.data && xhd.data.routable) || 0, xha.filter(a => a.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    if (!visible('loomy')) throw new Error('hidden');
    const lmd = await api('GET', '/loomy/accounts');
    if (stale()) return;
    const lma = (lmd.data && lmd.data.accounts) || [];
    setDash('dashLoomy', 'accounts', lma.length, (lmd.data && lmd.data.routable) || 0, lma.filter(a => a.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    if (!visible('codearts')) throw new Error('hidden');
    const cad = await api('GET', '/codearts/accounts');
    if (stale()) return;
    const caa = (cad.data && cad.data.accounts) || [];
    setDash('dashCodearts', 'accounts', caa.length, (cad.data && cad.data.routable) || 0, caa.filter(a => a.cooling).length);
  } catch (e) { /* ignore */ }
  try {
    const d = await api('GET', '/request-stats');
    if (stale()) return;
    const rs = (d.data && d.data.routes) || {};
    setReq('reqCline', rs.cline);
    setReq('reqZen', rs.zen);
    setReq('reqTraework', rs.traework);
    setReq('reqXhxwork', rs.xhxwork);
    setReq('reqLoomy', rs.loomy);
    setReq('reqCodearts', rs.codearts);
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
  const mySeq = nextSeq('accounts');
  try {
    await loadProxyListCache();
    const d = await api('GET', '/accounts');
    if (isStaleSeq('accounts', mySeq)) return;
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
    zoneRealms = normalizeZoneRealms(d.data.zoneRealms || []);
    // 只刷新落盘态；暂存（zoneRealmsStaged/ppBulkSel）由代理池页 loadProxyPool
    // 或显式 Discard 重置——本函数被 Other/FreePI/misakano 页的绑定列复用，
    // 在这里重置会把用户在代理池页尚未保存的勾选静默清空（2026-12-09 审计）。
    backupProxyOn = d.data.backupProxyEnabled === true;
    proxyExclusions = d.data.proxyExclusions || {};
    proxyExclusionsAll = d.data.proxyExclusionsAll || [];
    proxyBindCaps = d.data.proxyBindCaps || {};
    reorderKeepSecCfg = Number(d.data.reorderKeepSec) > 0 ? Number(d.data.reorderKeepSec) : 8;
    const af = _('ppAutoFailover'); if (af) af.checked = d.data.proxyAutoFailover === true;
    syncReorderKeepSecInput();
    syncProxyHealthCache((d.data.runtime || {}).proxyHealth);
  } catch (e) { /* keep previous cache */ }
}
const maskProxyLabel = p => String(p || '').replace(/\/\/[^@/]*@/, '//***@');
// ppZones 出口分区缓存（2026-11-26 立，2026-12-05 简化为平台级二分）：出口
// URL → 'cn'（空 = 不限）。平台只有两种：有国内 / 没有国内——没有国内的平台
//（cline 等）不区分出口属性，所有出口都能用；有国内的平台国内凭据用国内
// 专属出口、非国内凭据只用非国内出口。手动绑定不受限。
let ppZones = {};
// zoneRealms 平台域声明集（2026-11-26 立，2026-12-05 改为每平台一个勾选）：
// 勾选 = 该平台有国内。键为平台键（'acc'/'key'/'freepi'/'loomy'/'xhxwork'/
// 'wb'/'traework'/'other:<slug>'）；旧子键（'wb:cn' 等）不再兼容。
let zoneRealms = [];
// zoneSplitPlatforms 声明后按凭据区域分 cn/gb 两侧的平台（与后端 zone.go
// 同表）；其余平台只有国内一侧，声明后全部凭据算国内。
const zoneSplitPlatforms = { wb: true, traework: true };
// declaredRowRealm 凭据行的分区归属（与后端 DeclaredRealm 同矩阵）：行渲染时
// 写入 data-realm，供 zone 兼容过滤与 CN 占用保护统一消费。
// kind = 排除规则口径（acc/key/wb/traework/freepi/loomy/xhxwork/other:<slug>）；
// rowRealm = 凭据自身区域（wb/traework=账号 realm，其余空）。
// 三种值：cn（国内）/ gb（有国内平台的国际凭据）/ ''（平台没有国内，不区分）。
function declaredRowRealm(kind, rowRealm) {
  if (zoneRealms.indexOf(kind) < 0) return ''; // 平台没有国内：不区分出口属性
  if (zoneSplitPlatforms[kind]) return rowRealm === 'cn' ? 'cn' : 'gb';
  return 'cn'; // 只有国内一侧：全部凭据算国内
}
// ppAliasOf 代理行备注名（#fragment 后段）：备注名是规则/统计/区域的主键
//（2026-11-26 用户定），ppZones 与排除表均按别名键。
const ppAliasOf = u => { const i = String(u || '').lastIndexOf('#'); return i >= 0 ? String(u).slice(i + 1).trim() : ''; };
// exitZoneCompatible 凭据与出口区域兼容判定（与后端 zone.go 同矩阵，
// 2026-12-05 平台级二分）：不限出口对所有人可用；国内专属出口对国内凭据
// 与没有国内的平台（空值，不区分出口）可用，国际（gb）凭据不分配。
function exitZoneCompatible(url, realm) {
  const z = ppZones[ppAliasOf(url)] || '';
  if (!z) return true;
  return realm !== 'gb';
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
//   tab    面板页签 id（导航/仪表盘卡片/独享可见性共用）
const PLATFORM_SPECS = [
  { key: 'acc',      kind: 'cline',     label: 'Cline',     keep: 'cline',     ban: 'cline',     tbody: '#accountTableBody',        tab: 'accounts' },
  { key: 'freepi',   kind: 'freepi',    label: 'FreePI',    keep: 'freepi',    ban: 'freepi',    tbody: '#freepiKeysBody',          tab: 'freepi' },
  { key: 'key',      kind: 'zen',       label: 'OpenCode',  keep: 'zen',       ban: 'zen',       tbody: '#ocKeysBody',              tab: 'opencode' },
  { key: 'wb',       kind: 'wb',        label: 'WorkBuddy', keep: 'wb',        ban: 'workbuddy', tbody: '#wbAccountsBody',          tab: 'workbuddy' },
  { key: 'loomy',    kind: 'loomy',     label: 'Loomy',     keep: 'loomy',     ban: 'loomy',     tbody: '#loomyAccountsBody',       tab: 'loomy' },
  { key: 'xhxwork',  kind: 'xhxwork',   label: 'XhxWork',   keep: 'xhxwork',   ban: 'xhxwork',   tbody: '#xhxworkAccountsBody',     tab: 'xhxwork' },
  { key: 'codearts', kind: 'codearts',  label: 'CodeArts',  keep: 'codearts',  ban: 'codearts',  tbody: '#codeartsAccountsBody',    tab: 'codearts' },
  { key: 'traework', kind: 'traework',  label: 'TraeWork',  keep: 'traework',  ban: 'traework',  tbody: '#traeworkAccountsBody',    tab: 'traework' },
  { key: 'other',    kind: 'other',     label: 'Other',     keep: 'other',     ban: null,        tbody: '#otherKeysBody',           tab: 'other' }
];
const EG_KIND_TO_PK = Object.fromEntries(PLATFORM_SPECS.map(s => [s.key, s.kind]));
// 备用实例（BACKUP_NODE=true）上「独享且当前隐藏」的平台键：由 loadExclusivePlatforms
// 填充。所有平台选择控件共用 platformKeyHidden 判定，与页签/服务端闸同口径。
let hiddenPlatforms = new Set();
// 平台规范键（ban 优先，Other 用 kind）→ 标签；内部键（acc/key/wb）→ 规范键。
const PLATFORM_SPEC_KEYS = PLATFORM_SPECS.map(s => ({ key: s.ban || s.kind, label: s.label }));
const PLATFORM_HIDDEN_ALIAS = Object.fromEntries(PLATFORM_SPECS.map(s => [s.key, s.ban || s.kind]));
function platformKeyHidden(key) {
  if (!key) return false;
  return hiddenPlatforms.has(PLATFORM_HIDDEN_ALIAS[key] || key);
}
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
const EDIT_SAVE_BTN = { acc: 'accSaveBtn', key: 'ocKeysSaveBtn', wb: 'wbSaveBtn', other: 'otherKeysSaveBtn', freepi: 'freepiKeysSaveBtn', traework: 'traeworkSaveBtn', xhxwork: 'xhxworkSaveBtn', loomy: 'loomySaveBtn', codearts: 'codeartsSaveBtn' };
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
  // 绑定原样保留（手动绑定）。行级出口分区过滤仍由 exitZoneCompatible 负责
  //（2026-12-05 澄清：声明国内平台的非 cn 行不分配国内专属出口；未声明平台
  // 不区分出口属性）；cnOccupied 只是把已被国内凭据占用的出口提前移出候选，
  // 避免空转。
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
                          traework: () => loadMisakanoAccounts('traework'), xhxwork: () => loadMisakanoAccounts('xhxwork'), loomy: () => loadMisakanoAccounts('loomy'), codearts: () => loadMisakanoAccounts('codearts') };
const REORDER_SAVERS = { acc: saveAccountEdits, key: saveKeyEdits, wb: saveWorkbuddyEdits,
                         other: saveOtherKeyEdits, freepi: saveFreepiKeyEdits,
                         traework: () => saveMisakanoEdits('traework'), xhxwork: () => saveMisakanoEdits('xhxwork'), loomy: () => saveMisakanoEdits('loomy'), codearts: () => saveMisakanoEdits('codearts') };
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
  const rows = REORDER_PLATFORMS.filter(r => !platformKeyHidden(r.key));
  grid.style.gridTemplateRows = 'repeat(' + Math.ceil(rows.length / 2) + ', auto)';
  grid.style.gridAutoFlow = 'column';
  grid.style.gap = '10px 18px';
  grid.innerHTML = rows.map(r =>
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
  Object.values(BIND_TBODY).forEach(sel => {
    document.querySelectorAll(sel + ' tr[data-realm="cn"]').forEach(r => {
      const m = r.querySelector('.eg-input[data-slot="main"]');
      const v = m ? m.dataset.value : '';
      if (v && v !== EGRESS_DIRECT) occ.add(v);
    });
  });
  return occ;
}
const cnRowFilter = rows => rows.filter(r => r.dataset.realm !== 'cn');
// platformHasCN 平台是否声明了国内（占用保护生效判定，2026-11-26 用户定
// 收窄：只在有国内凭据的平台上生效）。kind = 排除规则口径。
function platformHasCN(kind) {
  const has = k => zoneRealms.indexOf(k) >= 0;
  if (kind === 'other') return !!currentOtherSlug && has('other:' + currentOtherSlug);
  return has(kind);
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
  // 分给其他凭据。2026-12-05 澄清：只有声明国内平台的非 cn 行在候选阶段被
  // exitZoneCompatible 排除；未声明平台不区分出口属性，cnOccupied 提前移出
  // 只是避免空转。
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
      safe(loadMisakanoAccounts('codearts')),
      safe(loadOtherConfig()),
      safe(loadFreepiConfig()),
    ]);
    const steps = [
      { key: 'cline', label: 'Cline', fn: batchTestAccounts },
      { key: 'zen', label: 'OpenCode', fn: batchTestKeys },
      { key: 'workbuddy', label: 'WorkBuddy', fn: batchTestWorkbuddyAccounts },
      { key: 'traework', label: 'TraeWork', fn: () => batchTestMisakanoAccounts('traework') },
      { key: 'xhxwork', label: 'xhxwork', fn: () => batchTestMisakanoAccounts('xhxwork') },
      { key: 'loomy', label: 'loomy', fn: () => batchTestMisakanoAccounts('loomy') },
      { key: 'codearts', label: 'CodeArts', fn: () => batchTestMisakanoAccounts('codearts') },
    ].filter(st => !platformKeyHidden(st.key));
    // 备用实例：独享（隐藏）子平台不参与全量测试——否则这里的批量探测会
    // 直接打上游，违背「隐藏平台零上游调用」。
    const others = ((otherConfig && otherConfig.platforms) || []).filter(p => !platformKeyHidden('other:' + p.slug));
    const hasFreepi = !!_('freepiKeysBody') && !platformKeyHidden('freepi');
    const total = steps.length + others.length + (hasFreepi ? 1 : 0);
    let done = 0;
    const tick = name => { if (btn) btn.innerHTML = '<span class="loading"></span>' + name + ' ' + (done + 1) + '/' + total; };
    for (const st of steps) {
      tick(st.label);
      try {
        const r = await st.fn();
        if (r && r.tested === 0) (r.banned ? banned.push(st.label) : skipped.push(st.label));
      } catch (e) { failed.push(st.label); }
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
    if (hasFreepi) {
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
  await saveRowsSkeleton({
    rows: () => [...document.querySelectorAll('#accountTableBody tr')].filter(r => r.querySelector('.eg-input')),
    dirtyBody: 'accountTableBody',
    saveBtn: 'accSaveBtn',
    reload: async () => { loadAccounts(); loadStats(); },
    submitRow: async row => {
      const mainInput = row.querySelector('.eg-input[data-eg="acc"][data-slot="main"]');
      const id = mainInput.dataset.egid;
      const main = mainInput.dataset.value || '';
      const cb = row.querySelector('input[data-pool-enabled]');
      const snap = accSnapshot[id] || { main: '', backup: '', enabled: true };
      // 备下拉未渲染（备用代理开关关闭）时沿用快照值：不产生假 diff；主槽变化
      // 触发的 POST 里备值也会被后端 resolveBackupSlot 的保留语义兜住。
      const backup = row.querySelector('.eg-input[data-eg="acc"][data-slot="backup"]')?.dataset.value ?? snap.backup;
      let changed = false;
      if (main !== snap.main || backup !== snap.backup) {
        await api('POST', '/accounts/proxy', { accountId: id, main: main, backup: backup });
        changed = true;
      }
      if (cb && cb.checked !== snap.enabled) {
        await api('POST', '/accounts/pool/enabled', { accountId: id, poolEnabled: cb.checked });
        changed = true;
      }
      return changed;
    },
  });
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
  return stageClearKeyTableProxies('key');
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
    toast(T('account_deleted'), 'success');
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

`
