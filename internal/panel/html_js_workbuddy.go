package panel

// 面板 JS：WorkBuddy 控制台与凭据权重优化。

const jsWorkbuddyHTML = `// ========== Integrated WorkBuddy console ==========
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
  if (tbody) tbody.innerHTML = '<tr><td colspan="11" class="empty">' + T('Loading...') + '</td></tr>';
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
  await saveRowsSkeleton({
    rows: () => [...document.querySelectorAll('#wbAccountsBody tr')].filter(r => r.querySelector('.eg-input')),
    dirtyBody: 'wbAccountsBody',
    saveBtn: 'wbSaveBtn',
    reload: loadWorkbuddyAccounts,
    submitRow: async row => {
      const mainInput = row.querySelector('.eg-input[data-eg="wb"][data-slot="main"]');
      if (!mainInput) return 'skip';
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
      let changed = false;
      if (main !== snapMain || backup !== snapBackup) {
        await workbuddyProxyAdminCall('POST', 'proxy/set', { uid: uid, main: main, backup: backup });
        changed = true;
      }
      if (nextAccount !== snapAccount) {
        await api('POST', '/workbuddy/account-enabled', { uid: uid, enabled: nextAccount });
        changed = true;
      }
      if (nextPool !== snapEnabled) {
        await api('POST', '/workbuddy/enabled', { uid: uid, enabled: nextPool });
        changed = true;
      }
      return changed;
    },
  });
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
  wbOAuthSeq++;
  if (wbOAuthTimer) { clearTimeout(wbOAuthTimer); wbOAuthTimer = null; }
  const dialog = _('wbAddDialog');
  showWorkbuddyDialog(dialog);
  _('wbAddStatus').textContent = T('choose_realm_request_auth_link');
  _('wbOAuthUrl').value = '';
  _('wbStartLogin').disabled = false;
}
let wbOAuthSeq = 0;
function wbOAuthLive(seq) {
  const dialog = _('wbAddDialog');
  return seq === wbOAuthSeq && dialog && dialog.open;
}
function closeWorkbuddyAdd() {
  wbOAuthSeq++;
  if (wbOAuthTimer) { clearTimeout(wbOAuthTimer); wbOAuthTimer = null; }
  const dialog = _('wbAddDialog');
  if (dialog && dialog.open) dialog.close();
}
async function startWorkbuddyOAuth() {
  if (wbOAuthTimer) { clearTimeout(wbOAuthTimer); wbOAuthTimer = null; }
  const seq = ++wbOAuthSeq;
  const button = _('wbStartLogin');
  button.disabled = true;
  button.textContent = T('requesting');
  _('wbAddStatus').textContent = T('requesting_auth_link');
  try {
    const payload = await wbCall('login/start', {}, { site: _('wbRealm').value });
    if (!wbOAuthLive(seq)) return;
    const url = payload.url || '';
    _('wbOAuthUrl').value = url;
    _('wbAddStatus').textContent = url ? T('open_link_complete_login') : T('auth_session_created');
    if (url) wbOAuthTimer = setTimeout(() => pollWorkbuddyOAuth(payload.state, seq), 1200);
  } catch (e) {
    if (wbOAuthLive(seq)) _('wbAddStatus').textContent = T('oauth_failed') + e.message;
  } finally {
    button.disabled = false;
    button.textContent = T('get_auth_link');
  }
}
async function pollWorkbuddyOAuth(oauthId, seq) {
  if (!oauthId || !wbOAuthLive(seq)) return;
  try {
    const payload = await wbCall('login/poll', { state: oauthId });
    if (!wbOAuthLive(seq)) return;
    if (payload.done) {
      _('wbAddStatus').textContent = T('account_added') + (payload.nickname || payload.uid || '');
      toast(T('workbuddy_account_added'), 'success');
      await loadWorkbuddyAccounts();
      return;
    }
    if (payload.status === 'failed' || payload.error) throw new Error(payload.error || payload.status || 'failed');
    if (!wbOAuthLive(seq)) return;
    wbOAuthTimer = setTimeout(() => pollWorkbuddyOAuth(oauthId, seq), 1500);
  } catch (e) {
    if (wbOAuthLive(seq)) _('wbAddStatus').textContent = T('oauth_failed') + e.message;
  }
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

`
