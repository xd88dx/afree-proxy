package panel

// 面板 JS：Combos 与 Init 收尾（含 </script></body></html>）。

const jsInitHTML = `// ========== Combos (alias models) ==========
const comboModels = { cline: [], zen: [], workbuddy: [] };

async function fillComboModels() {
  const platform = _('comboPlatform').value;
  const sel = _('comboTarget');
  if (!platform || platformKeyHidden(platform)) {
    sel.innerHTML = '<option value="">' + T('no_models_on_this_platform') + '</option>';
    return;
  }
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
    const combos = (d.data.combos || []).filter(c => !platformKeyHidden(c.platform));
    if (!combos.length) { _('combosList').innerHTML = '<div class="hint">No combos yet — create one with the form above.</div>'; return; }
    _('combosList').innerHTML = '<div class="table-wrap"><table class="combo-grid"><thead><tr><th data-i18n="Alias ID">Alias ID</th><th data-i18n="Platform">Platform</th><th data-i18n="Target model">Target model</th><th data-i18n="Proxy">Proxy</th><th data-i18n="Created">Created</th><th data-i18n="Actions">Actions</th></tr></thead><tbody>' +
      combos.map(c => '<tr>' +
        '<td style="font-family:monospace;font-weight:600">' + esc(c.id) + '</td>' +
        '<td><span class="model-tag">' + esc(c.platform === 'zen' ? 'opencode' : c.platform) + '</span></td>' +
        '<td style="font-family:monospace">' + esc(c.target) + '</td>' +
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
  if (!id) { toast(T('enter_alias_id'), 'error'); return; }
  if (!target) { toast(T('select_target_model'), 'error'); return; }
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
    toast(T('combo_deleted'), 'success');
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
loadExclusivePlatforms().then(() => restoreTab());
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
// misakano 三平台拖拽排序（2026-12-12 补齐）：行已带 draggable/data-drag-id，此前
// 未注册 enableRowDragReorder 且无重排端点——拖了不落库、reload 按 UID 序回滚。
for (const mkP of ['traework', 'xhxwork', 'loomy', 'codearts']) {
  enableRowDragReorder(MK_PLATFORMS[mkP].tbody,
    ids => api('POST', MK_PLATFORMS[mkP].api + '/accounts/reorder', { order: ids }),
    () => loadMisakanoAccounts(mkP));
}
// 平台概览只在仪表盘可见时轮询（loadStats 现在打三个接口，隐藏页轮询纯浪费）
setInterval(() => { if (_('tab-dashboard').style.display !== 'none') loadStats(); }, 10000);
setInterval(() => { if (logsAuto && _('tab-logs').style.display !== 'none') loadLogs(); }, 8000);
</script>
</body>
</html>`
