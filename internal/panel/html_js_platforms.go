package panel

// 面板 JS：Other/misakano 三平台/FreePI。

const jsPlatformsHTML = `// ========== other key 账号编辑弹窗（2026-11-19 账号列改造）==========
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
  codearts: { tbody: 'codeartsAccountsBody',  api: '/codearts', idField: 'uid', summary: 'codeartsSummary', models: 'codeartsModelsBody', fold: 'credFoldCodearts', proxy: true, showRate: true },
};
const mkSnapshot = { traework: {}, xhxwork: {}, loomy: {}, codearts: {} };
// mkRoutable 最近一次账号列表返回的可路由数（模型空态文案据此区分"没有反代账号"
// 与"目录为空"——2026-12-02）。
const mkRoutable = { traework: 0, xhxwork: 0, loomy: 0, codearts: 0 };

function mkAccountsUrl(p) { return MK_PLATFORMS[p].api + '/accounts'; }

// loadMisakanoAccounts 拉账号列表并渲染（切 tab 时调用）。
async function loadMisakanoAccounts(p) {
  const cfg = MK_PLATFORMS[p];
  // 绑定列依赖代理池缓存与 backupProxyEnabled；首屏不先拉缓存时，
  // 已绑定代理会被误判为“不在池”并隐藏备用槽（切到代理池页再回来才恢复）。
  await loadProxyListCache();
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
  await saveRowsSkeleton({
    // 行选择按路由开关定位（绑定列摘除后不再有 eg-input；2026-12-02 审计修复）。
    rows: () => [...document.querySelectorAll('#' + cfg.tbody + ' tr')].filter(r => r.querySelector('input[data-mk="' + p + '"]')),
    dirtyBody: cfg.tbody,
    saveBtn: EDIT_SAVE_BTN[p],
    reload: () => loadMisakanoAccounts(p),
    submitRow: async row => {
      const rcb = row.querySelector('input[data-mk="' + p + '"]');
      if (!rcb) return 'skip';
      const id = rcb.dataset.mkid;
      const accCb = row.querySelector('input[data-mka="' + p + '"][data-mkaid="' + CSS.escape(id) + '"]');
      const snap = (mkSnapshot[p] || {})[id] || { routing: true, account: true };
      const accNow = accCb ? accCb.checked : snap.account !== false;
      let changed = false;
      // 账号关闭时反代开关不可勾（后端也联动）；重开时恢复保存时的路由意愿。
      if (accCb && accNow !== (snap.account !== false)) {
        await api('POST', cfg.api + '/accounts/enable', { [cfg.idField]: id, enabled: accNow });
        changed = true;
      }
      if (accNow && rcb && rcb.checked !== snap.routing) {
        await api('POST', cfg.api + '/accounts/routing', { [cfg.idField]: id, enabled: rcb.checked });
        changed = true;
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
            changed = true;
          }
        }
      }
      return changed;
    },
  });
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
        const d = p === 'codearts' ? await mkPanelApi('GET', '/admin/codearts/admin/api/credits/balance') : await mkPanelApi('POST', '/admin/' + p + '/api/accounts/' + encodeURIComponent(ids[i]) + '/balance');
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
    codearts: { checkin: 'checkin', balance: 'credits', keepalive: 'keepalive' },
  };
  const ep = (eps[p] || {})[action];
  if (!ep) return;
  const label = { checkin: T('check_in_all'), balance: T('refresh_credits'), keepalive: T('refresh_login'), onboarding: T('claim_newbie_tasks') }[action] || action;
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + label; }
  try {
    const d = await mkPanelApi('POST', p === 'codearts' ? '/admin/codearts/admin/api/' + ep : '/admin/' + p + '/api/' + ep);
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
  return { traework: 'data-tw-path', xhxwork: 'data-xhx-path', loomy: 'data-lm-path', codearts: 'data-ca-path' }[p];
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


// codearts 添加账号：OAuth ticket 轮询 + callback 粘贴导入（vendor admin API）。
// vendor 协议：start 返回 session_id+auth_url；浏览器授权后跳
// http://127.0.0.1:<afree端口>/oauth/callback，浏览器与服务同机时回调直达
// 服务自动完成；异机时该页打不开，把地址栏完整链接粘到 callback 页提交
// （带 session_id），服务端回 next_url 继续授权，poll 检测完成。
let codeartsPollTimer = null;
let codeartsSessionID = '';
function openCodeartsAdd() {
  codeartsSessionID = '';
  _('codeartsAuthUrl').value = '';
  _('codeartsCallbackUrl').value = '';
  _('codeartsAddStatus').textContent = '';
  _('codeartsUrlRow').hidden = true;
  _('codeartsAddStatus').textContent = T('ca_oauth_hint');
  _('codeartsAddDialog').showModal();
}
function closeCodeartsAdd() {
  if (codeartsPollTimer) { clearInterval(codeartsPollTimer); codeartsPollTimer = null; }
  const d = _('codeartsAddDialog'); if (d && d.open) d.close();
}
function codeartsPoll() {
  const st = _('codeartsAddStatus');
  if (codeartsPollTimer) clearInterval(codeartsPollTimer);
  codeartsPollTimer = setInterval(async () => {
    try {
      const p = await mkPanelApi('POST', '/admin/codearts/admin/api/oauth/poll', { session_id: codeartsSessionID });
      if (p.status === 'done') {
        clearInterval(codeartsPollTimer); codeartsPollTimer = null;
        mkAddOk('', (p.account && p.account.nickname) || '', 'codearts', closeCodeartsAdd);
      } else if (p.status === 'error') {
        clearInterval(codeartsPollTimer); codeartsPollTimer = null;
        st.textContent = p.message || T('save_failed');
      }
    } catch (e) {
      clearInterval(codeartsPollTimer); codeartsPollTimer = null;
      st.textContent = e.message;
    }
  }, 2000);
}
function codeartsCopyUrl() { copyText(_('codeartsAuthUrl').value, T('Authorization link copied'), _('codeartsAuthUrl')); }
function codeartsOpenUrl() { const v = _('codeartsAuthUrl').value; if (v) window.open(v, '_blank', 'noopener'); }
async function codeartsStartLogin() {
  const st = _('codeartsAddStatus');
  try {
    const d = await mkPanelApi('POST', '/admin/codearts/admin/api/oauth/start', {});
    codeartsSessionID = d.session_id || '';
    const url = d.auth_url || '';
    _('codeartsAuthUrl').value = url;
    _('codeartsUrlRow').hidden = !url;
    st.textContent = T('ca_waiting_login');
    if (codeartsSessionID) codeartsPoll();
  } catch (e) { st.textContent = e.message; }
}
async function codeartsImportCallback() {
  const raw = (_('codeartsCallbackUrl').value || '').trim();
  if (!raw) { toast(T('ca_need_callback'), 'error'); return; }
  if (!codeartsSessionID) { toast(T('ca_need_start_first'), 'error'); return; }
  try {
    const d = await mkPanelApi('POST', '/admin/codearts/admin/api/oauth/import-callback', { session_id: codeartsSessionID, callback_url: raw });
    if (d.status === 'done') {
      mkAddOk('', (d.account && d.account.nickname) || '', 'codearts', closeCodeartsAdd);
    } else if (d.next_url) {
      window.open(d.next_url, '_blank', 'noopener');
      _('codeartsAddStatus').textContent = T('ca_waiting_login');
      codeartsPoll();
    }
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

// ---- 平台入口接线（switchTab / 仪表盘 / loadStats 消费）----

function misakanoSwitchTab(name) {
  if (name === 'traework') { loadMisakanoAccounts('traework'); loadMisakanoConfig('traework'); }
  if (name === 'xhxwork') { loadMisakanoAccounts('xhxwork'); loadMisakanoConfig('xhxwork'); }
  if (name === 'loomy') { loadMisakanoAccounts('loomy'); loadMisakanoConfig('loomy'); }
  if (name === 'codearts') { loadMisakanoAccounts('codearts'); loadMisakanoConfig('codearts'); }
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
  // 绑定列同样依赖代理池缓存；首屏不先拉会让已绑定代理误判不在池。
  await loadProxyListCache();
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
  _('freepiRetries').value = (freepiConfig.retries === 0 ? 0 : (freepiConfig.retries || 3));
  _('freepiWeightOpt').checked = !!freepiConfig.weightOptimize;
  _('freepiWeightInterval').value = freepiConfig.weightInterval || 30;
  _('freepiStickyOpt').checked = freepiConfig.sessionSticky !== false; // 缺省 = 开
  _('freepiRotateCompactOpt').checked = !!freepiConfig.rotateOnCompact; // 缺省 = 关
  syncFreepiRotateSwitch(); // 粘性关时置灰（没有线程身份就无从换号）
  // 版本覆盖（2026-11-27）：输入框填覆盖值（空=未覆盖），placeholder 提示默认值
  const cv = _('freepiClientVersion');
  if (cv) {
    cv.value = freepiConfig.clientVersion || '';
    cv.placeholder = freepiConfig.clientVersionDefault || '';
  }
  // 生效值提示（2026-12-09）：覆盖值与默认值取最大后可能不同于输入框。
  // 仅在「填了覆盖值但不是实际生效值」（即旧覆盖值被新默认顶掉）时显示，
  // 否则保持空 pill，不给正常配置添噪音。
  const cvInfo = document.querySelector('[data-freepi-cv-info]');
  if (cvInfo) {
    const raw = freepiConfig.clientVersion || '';
    const eff = freepiConfig.clientVersionEffective || '';
    cvInfo.textContent = (raw && eff && eff !== raw) ? T('freepi_client_version_effective') + ' ' + eff : '';
    cvInfo.title = cvInfo.textContent ? T('freepi_client_version_effective_hint') : '';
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
  // 模型 = 目录全部对外路由（默认）。排序：已勾选置顶（目录原序）→ 未勾选
  // 垫底（目录原序）。过期勾选不再展示（2026-12-07 用户定：过期即弃，目录
  // 同步时后端清理）。提示条 + 全选/清空。
  const rank = id => freepiRoutedModels.indexOf(id) >= 0 ? 0 : 1;
  const ordered = list.map(m => m.id).sort((a, b) => rank(a) - rank(b) || list.findIndex(m => m.id === a) - list.findIndex(m => m.id === b));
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
      const on = freepiRoutedModels.indexOf(id) >= 0;
      const name = m ? m.name : '';
      const idStyle = 'font-family:\'JetBrains Mono\',monospace;font-size:13px;flex:1';
      return '<div style="display:flex;align-items:center;gap:10px;padding:8px 12px;margin:5px 0;background:rgba(148,163,184,.06);border:1px solid var(--border);border-radius:10px;transition:.15s">' +
        '<label style="display:flex;align-items:center;gap:6px;margin:0;cursor:pointer" data-i18n-title="freepi_routing_toggle_title" title="Tick to route this model; unticked models are not served while any tick exists.">' +
          '<input type="checkbox" style="width:auto;padding:0;accent-color:var(--accent)"' + (on ? ' checked' : '') +
          ' data-freepi-model="' + esc(id) + '"><span></span></label>' +
        '<span style="' + idStyle + '" title="' + esc(name || id) + '">' + esc(id) + '</span>' +
        (m ? '<span class="model-tag free">' + T('no_charge') + '</span>' : '') +
        (m && m.context ? wbContextTagHTML(m.context, T('context')) : '') +
        (m ? '<button class="btn btn-sm btn-danger" data-bl-ban="1" data-platform="freepi" data-model="' + esc('freepi:' + id) + '" data-refresh="freepi" style="white-space:nowrap">' + T('ban') + '</button>' : '') +
      '</div>';
    }).join('');
    // S21（2026-12-06）：模型 id 改经 data-* + 事件委托——onclick 字符串拼接
    // 在 id 含单引号时语法断裂（esc 的 &#39; 解码还原后提前终止 JS 字符串）。
    box.onchange = ev => {
      const cb = ev.target.closest('input[data-freepi-model]');
      if (cb) freepiRoutedToggle(cb.dataset.freepiModel, cb.checked);
    };
}

async function freepiRoutedToggle(id, on) {
  const set = new Set(freepiRoutedModels);
  if (on) set.add(id); else set.delete(id);
  await freepiRoutedSave([...set]);
}
async function freepiRoutedAll(all) {
  // 全选 = 当前目录全部模型（过期项已由后端在目录同步时清理）；
  // 清空 = 白名单清空回到全量路由。
  await freepiRoutedSave(all ? freepiKnownModels.map(m => m.id) : []);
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
        // 上游降级惩罚徽章（WB 签到徽章同款竖排样式）：惩罚期内该 key 按冷却
        // 处理（状态列显示冷却），右侧竖排「降级」，悬浮看截止时间与上游原文。
        let slowV = '';
        if (k.slowPenalty) {
          const slowTitle = T('slow_tier') +
            (k.cooldownUntil ? ' · ' + T('recovers') + fmtWhen(k.cooldownUntil) : '') +
            (k.slowNotice ? ' — ' + k.slowNotice : '');
          slowV = '<div class="status cooldown" title="' + esc(slowTitle) + '" style="writing-mode:vertical-rl;text-orientation:upright;letter-spacing:2px;font-size:10px;padding:5px 2px;border-radius:8px;align-self:stretch;display:flex;align-items:center;justify-content:center">' + esc(T('slow_tier_badge')) + '</div>';
        }
        return '<td><div style="display:flex;gap:6px;align-items:center;justify-content:center">' +
          '<div style="display:flex;flex-direction:column;gap:2px;min-width:0;align-items:center">' +
          credCooldownCell(k.cooling, k.cooldownUntil) + jwtState + '</div>' + slowV + '</div></td>';
      } },
    { cell: k => (k.creditsLeft != null)
      ? '<td style="text-align:center;white-space:nowrap" title="' +
        esc((k.creditsRefillAt ? T('daily_credits_refill_at') + ' ' + k.creditsRefillAt : T('daily_credits')) +
            (k.handle ? ' · ' + k.handle : '')) + '">' +
        '<span class="mono">' + esc(fmtNum(k.creditsLeft)) + '/' + esc(fmtNum(k.creditsAllowance)) + '</span></td>'
      : '<td style="text-align:center">—</td>' },
    { cell: k => (k.weightShare)
      ? '<td style="text-align:center;white-space:nowrap" title="' + esc(T('misakano_weight_hint')) + '">' + esc(k.weightShare) + '%</td>'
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
  return stageAllKeyRouting('freepi', enabled);
}

// 清空代理（暂存）：全部 key 清绑定 + 路由全部禁用（暂存语义，随 Save 生效）
function stageClearFreepiKeyProxies() {
  return stageClearKeyTableProxies('freepi');
}

async function saveFreepiKeyEdits() {
  return saveKeyTableEdits('freepi', () => { loadFreepiConfig(); loadStats(); });
}

function resetFreepiKeyEdits() {
  clearDirtyMarks('freepiKeysBody', 'freepiKeysSaveBtn');
  loadFreepiConfig();
}

async function saveFreepiRateLimit() {
  try {
    await api('POST', '/freepi/config/update', {
      maxConcurrency: parseInt(_('freepiMaxConc').value, 10) || 8,
      // 仅 NaN 兜底：0 是显式“不重试”（2026-12-12 Fix4）。
      retries: (function(){ const v = parseInt(_('freepiRetries').value, 10); return Number.isNaN(v) ? 3 : v; })(),
    });
    toast(T('saved'), 'success');
    loadFreepiConfig();
  } catch (e) { toast(T('save_failed') + e.message, 'error'); }
}

// 压缩后换号依赖会话粘性（没有线程身份就无从换号）：粘性关时置灰。
function syncFreepiRotateSwitch() {
  const s = _('freepiStickyOpt'), r = _('freepiRotateCompactOpt');
  if (r) r.disabled = !(s && s.checked);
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
      sessionSticky: _('freepiStickyOpt').checked,
      rotateOnCompact: _('freepiRotateCompactOpt').checked, clientVersion: cv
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
  return deleteKeyPoolItem('freepi', id, btn);
}

async function testFreepiKey(id, btn) {
  const original = btn ? btn.innerHTML : '';
  if (btn) { btn.disabled = true; btn.innerHTML = '<span class="loading"></span>' + T('testing'); }
  try {
    const d = await api('POST', '/freepi/keys/test', { index: Number(id) });
    const r = (d.data && d.data) || {};
    const ok = d.success === true;
    const msg = ok
      ? T('test_passed') + (r.latencyMs != null ? ' (' + r.latencyMs + 'ms)' : '') + (r.creditsLeft != null ? ' · ' + fmtNum(r.creditsLeft) + '/' + fmtNum(r.creditsAllowance) : '') + (r.slowPenalty ? ' · ' + T('slow_tier') : '')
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
  // 全量刷新（含反代开关关闭的行）：反代开关只管反代，不参与额度刷新判定；
  // 上游降级惩罚的解除也只认 /me，必须让被停用的 key 也能被查到（2026-12-09）。
  const all = Object.keys(freepiKeySnapshot);
  if (!all.length) { toast(T('add_a_credential_first'), 'info'); return; }
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  let ok = 0, err = 0;
  try {
    const d = await api('POST', '/freepi/credits/refresh', {});
    ok = (d.data && d.data.refreshed) || 0;
    err = (d.data && d.data.failed) || 0;
  } catch (e) { err = all.length; }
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
let freepiDeviceSeq = 0;
function freepiDeviceResetUI() {
  freepiDeviceSeq++;
  if (freepiDeviceTimer) { clearTimeout(freepiDeviceTimer); freepiDeviceTimer = null; }
  const p = _('freepiDeviceProgress');
  if (p) p.style.display = 'none';
  const s = _('freepiDeviceStatus');
  if (s) s.textContent = '';
}
async function freepiDeviceStartFlow() {
  // 先停旧轮询链：重复点击（例如上次授权的 sessionId 仍被轮询）不得分裂出多条链。
  freepiDeviceSeq++;
  if (freepiDeviceTimer) { clearTimeout(freepiDeviceTimer); freepiDeviceTimer = null; }
  const seq = freepiDeviceSeq;
  const btn = _('freepiDeviceBtn');
  btn.disabled = true;
  try {
    const d = await api('POST', '/freepi/device/start', {});
    if (seq !== freepiDeviceSeq || !_('freepiKeyAddDialog').open) return;
    _('freepiDeviceProgress').style.display = 'block';
    const a = _('freepiDeviceLink');
    a.href = d.data.url; a.textContent = d.data.url;
    _('freepiDeviceCode').textContent = d.data.userCode;
    _('freepiDeviceStatus').textContent = T('freepi_device_waiting');
    const interval = Math.max(Number(d.data.interval) || 5, 3) * 1000;
    freepiDevicePollLoop(d.data.sessionId, interval, seq);
  } catch (e) { toast(T('freepi_device_start_failed') + e.message, 'error', 8000); }
  finally { btn.disabled = false; }
}
async function freepiDevicePollLoop(sessionId, interval, seq) {
  let errStreak = 0;
  const live = () => seq === freepiDeviceSeq && _('freepiKeyAddDialog').open;
  const tick = async () => {
    if (!live()) { if (seq === freepiDeviceSeq) freepiDeviceTimer = null; return; }
    let d = null;
    try {
      d = await api('POST', '/freepi/device/poll', { sessionId });
      errStreak = 0;
    } catch (e) {
      if (!live()) return;
      if (++errStreak >= 10) {
        _('freepiDeviceStatus').textContent = T('freepi_device_stopped') + e.message;
        freepiDeviceTimer = null;
        return;
      }
      _('freepiDeviceStatus').textContent = T('freepi_device_retrying') + e.message;
      freepiDeviceTimer = setTimeout(tick, interval);
      return;
    }
    if (!live()) return;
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

`
