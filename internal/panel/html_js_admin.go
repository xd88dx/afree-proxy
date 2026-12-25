package panel

// 面板 JS：配置导入导出/日志/封禁/目录刷新/独享平台/opencode。

const jsAdminHTML = `// ========== Config export / import ==========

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
    loomy: objHas(seg('loomy').accounts),
    codearts: objHas(seg('codearts').accounts)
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
  } catch (e) { _('keysList').innerHTML = '<div class="empty">' + T('failed_to_load') + '</div>'; }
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
    toast(T('key_generated'), 'success');
    setTimeout(() => _('keyGenResult').innerHTML = '', 8000);
  } catch (e) { toast(T('generation_failed') + e.message, 'error'); }
}

async function deleteKey(key) {
  if (!confirm(T('delete_this_key_1'))) return;
  try {
    await api('POST', '/keys/delete', { key });
    toast(T('key_deleted'), 'success');
    // 刚生成的 key 提示框里可能还留着这把已删 key 的明文——删除后立即清掉，
    // 不留已失效凭据的残留（2026-12-05 用户定）。
    const shown = _('keyGenResult').querySelector('[data-copy]');
    if (shown && shown.dataset.copy === key) _('keyGenResult').innerHTML = '';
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
  _('logsAutoBtn').textContent = logsAuto ? T('pause') : T('resume');
  const pill = _('logsAutoPill');
  pill.textContent = logsAuto ? T('auto_refreshing') : T('paused');
  pill.classList.toggle('paused', !logsAuto);
  if (logsAuto) loadLogs();
}

async function loadLogs() {
  const mySeq = nextSeq('logs');
  const tbody = _('logsTableBody');
  try {
    const d = await api('GET', '/logs');
    if (isStaleSeq('logs', mySeq)) return;
    const logs = d.data.logs || [];
    if (!logs.length) { tbody.innerHTML = '<tr><td colspan="11" class="empty">' + T('No requests logged') + '</td></tr>'; return; }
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
  } catch (e) { tbody.innerHTML = '<tr><td colspan="11" class="empty">' + T('failed_to_load') + '</td></tr>'; }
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
  if (hasEmpty) { toast(T('rows_with_value_no_key_ignored'), 'info'); }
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
      // 2026-12-06 用户定：目录元数据只保留上下文长度标签——max_output_tokens/
      // reasoning/tools/structured_output 在 3bc513e 修复 snake_case 不匹配后
      // 开始渲染，用户裁定这些标签在 Cline 目录里是噪声。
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
    const items = (await syncModelBlacklist()).filter(it => !platformKeyHidden(it.platform));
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
    tb.innerHTML = '<tr><td colspan="6" class="empty">' + esc(T('failed_to_load') + ': ' + e.message) + '</td></tr>';
  }
}

// 批量封禁（2026-10-31 用户定）：平台下拉 + 关键字（大小写不敏感）+ 批量按钮。
// 平台选项复用封禁表的平台标签表；关键字为空时后端也拒绝（空关键字=全量，危险）。
function fillBatchBanPlatforms() {
  const sel = _('batchBanPlatform');
  if (!sel) return;
  const prev = sel.value;
  sel.innerHTML = '';
  const opt = document.createElement('option');
  opt.value = ''; opt.textContent = T('select_platform');
  sel.appendChild(opt);
  Object.entries(BLACKLIST_PLATFORM_LABEL).forEach(([k, label]) => {
    if (k === 'other') return; // Other 子平台模型名自定义，关键字批量封禁不适用
    if (platformKeyHidden(k)) return; // 备用实例上隐藏平台不出现在下拉
    const o = document.createElement('option');
    o.value = k; o.textContent = label;
    sel.appendChild(o);
  });
  if (prev && [...sel.options].some(o => o.value === prev)) sel.value = prev;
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
function platformBanOptions(includeHidden) {
  // 默认按「备用实例上不接入」隐藏平台；独享平台选择器传 true 才能配置隐藏项。
  const out = PLATFORM_BAN_BASE.filter(o => includeHidden || !platformKeyHidden(o.key));
  if (includeHidden || !platformKeyHidden('other')) {
    // Other 父级行（2026-11-26 用户定改勾选框）：勾 = 全选 Other 子平台、
    // 取消 = 全不选，部分选中半选态；样式与 Cline 等基础平台行一致。
    out.push({ group: 'Other' });
    ((otherConfig && otherConfig.platforms) || []).forEach(p => {
      if (!includeHidden && platformKeyHidden('other:' + p.slug)) return;
      out.push({ key: 'other:' + p.slug, label: p.name || p.slug, sub: true });
    });
  }
  return out;
}
function renderPlatformBan() {
  const chips = _('platformBanChips'), menu = _('platformBanMenu');
  if (!chips || !menu) return;
  const opts = platformBanOptions();
  // chips：按选项序展示暂存集，× 取消暂存（点击不冒泡，避免开菜单）
  chips.innerHTML = opts.filter(o => platformBansStaged.has(o.key)).map(o =>
    '<span class="pr-chip" title="' + esc(T('staged_click_save_to_save')) + '"><span title="' + esc(o.key) + '">' + esc(o.label) + '</span>' +
    '<button type="button" data-bk="' + esc(encodeURIComponent(o.key)) + '" onclick="event.stopPropagation();stagePlatformBan(decodeURIComponent(this.dataset.bk),false)" title="' + esc(T('remove')) + '">×</button></span>'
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
  const exMenu = _('exclusiveMenu');
  if (pbMenuIsOpen(exMenu)) {
    if (!detachedIn(exMenu, ev.target)) {
      const exBox = _('exclusiveBox');
      if (!(exBox && exBox.contains(ev.target))) pbMenuHide(exMenu);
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
  pbMenuHide(_('exclusiveMenu'));
  pbMenuHide(_('zoneRealmMenu'));
  pbMenuHide(_('ppBulkMenu'));
  pbMenuHide(_('trPlatMenu'));
}, true);
window.addEventListener('resize', () => {
  pbMenuHide(_('platformBanMenu'));
  pbMenuHide(_('exclusiveMenu'));
  pbMenuHide(_('zoneRealmMenu'));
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

// ========== Exclusive platforms（独享平台） ==========
// 只有 BACKUP_NODE=false 的独享实例接入；BACKUP_NODE=true 的备用实例上完全
// 不存在（不列目录/404/无页签/零后台调用）。列表实时生效，无需重启。
const EXCLUSIVE_TAB = Object.fromEntries(PLATFORM_SPECS.map(s => [s.ban || s.kind, s.tab]));
let exclusivePlatforms = new Set();
let exclusiveStaged = new Set();
let backupNode = false;
let exclusiveLoaded = false; // 是否成功拿到过服务端列表（失败时状态行显示「未知」，不冒充独享实例）
async function loadExclusivePlatforms() {
  try {
    const d = await api('GET', '/platforms/exclusive');
    const data = d.data || {};
    exclusivePlatforms = new Set(data.items || []);
    backupNode = !!data.backupNode;
    exclusiveLoaded = true;
  } catch (e) {
    // fail-closed：保留上一次成功值；首次失败保持空集并显示「未知」，绝不把
    // 隐藏平台重新放出来（2026-12-10 审计）。
  }
  exclusiveStaged = new Set(exclusivePlatforms);
  if (!otherConfig) {
    try { await loadOtherConfig(); } catch (e) { otherConfig = { platforms: [] }; }
  }
  applyPlatformVisibility();
  renderExclusivePlatforms();
}
function exclusiveOptions() { return platformBanOptions(true); }
function renderExclusivePlatforms() {
  const chips = _('exclusiveChips'), menu = _('exclusiveMenu');
  if (!chips || !menu) return;
  const opts = exclusiveOptions();
  chips.innerHTML = opts.filter(o => exclusiveStaged.has(o.key)).map(o =>
    '<span class="pr-chip" title="' + esc(T('staged_click_save_to_save')) + '"><span title="' + esc(o.key) + '">' + esc(o.label) + '</span>' +
    '<button type="button" data-ek="' + esc(encodeURIComponent(o.key)) + '" onclick="event.stopPropagation();stageExclusivePlatform(decodeURIComponent(this.dataset.ek),false)" title="' + esc(T('remove')) + '">×</button></span>'
  ).join('');
  const cnt = _('exclusiveCount');
  if (cnt) cnt.textContent = exclusiveStaged.size ? '· ' + exclusiveStaged.size : '';
  menu.innerHTML = opts.map(o => {
    if (o.group) {
      return '<label class="pb-row"><input type="checkbox" data-ex-parent="1" onchange="toggleExclusiveGroup(this.checked)"><span>' + esc(o.group) + '</span></label>';
    }
    return '<label class="pb-row' + (o.sub ? ' pb-row-sub' : '') + '"><input type="checkbox"' + (exclusiveStaged.has(o.key) ? ' checked' : '') +
      ' data-ex="' + esc(o.key) + '" onchange="stageExclusivePlatform(this.dataset.ex, this.checked)"><span>' + esc(o.label) + '</span></label>';
  }).join('');
  const pInput = menu.querySelector('input[data-ex-parent]');
  if (pInput) {
    const kids = opts.filter(x => x.sub).map(x => x.key);
    const on = kids.filter(k => exclusiveStaged.has(k)).length;
    pInput.checked = kids.length > 0 && on === kids.length;
    pInput.indeterminate = on > 0 && on < kids.length;
  }
  const st = _('exclusiveNodeState');
  if (st) st.textContent = !exclusiveLoaded ? T('exclusive_state_unknown') : (backupNode ? T('exclusive_backup_state') : T('exclusive_primary_state'));
}
function toggleExclusiveGroup(on) {
  exclusiveOptions().forEach(o => {
    if (!o.sub) return;
    if (on) exclusiveStaged.add(o.key); else exclusiveStaged.delete(o.key);
  });
  renderExclusivePlatforms();
}
function toggleExclusiveMenu(ev) {
  ev.stopPropagation();
  pbMenuToggle(_('exclusiveMenu'), _('exclusiveBox'), renderExclusivePlatforms);
}
function stageExclusivePlatform(key, on) {
  if (on) exclusiveStaged.add(key); else exclusiveStaged.delete(key);
  renderExclusivePlatforms();
}
function resetExclusivePlatforms() {
  exclusiveStaged = new Set(exclusivePlatforms);
  renderExclusivePlatforms();
  toast(T('staged_selections_reset'), 'info');
}
async function applyExclusivePlatforms() {
  try {
    await api('POST', '/platforms/exclusive/set', { platforms: [...exclusiveStaged] });
  } catch (e) {
    toast(T('save_failed') + e.message, 'error');
    return;
  }
  await loadExclusivePlatforms();
  toast(T('saved'), 'success');
}
// applyPlatformVisibility 按「备用实例 + 独享列表」隐藏平台导航与页签；
// 当前页被隐藏时退回 Dashboard。独享选择器本身不受影响。
function applyPlatformVisibility() {
  hiddenPlatforms = new Set();
  if (backupNode) exclusivePlatforms.forEach(k => hiddenPlatforms.add(k));
  // Other 子平台全部隐藏时，Other 页签/卡片整体视为「未接入」——独享键空间
  // 允许 other:<slug>，而 EXCLUSIVE_TAB 只有顶层键（2026-12-10 审计）。
  if (backupNode && otherConfig) {
    const subs = (otherConfig.platforms || []).map(p => 'other:' + p.slug);
    if (subs.length && subs.every(k => hiddenPlatforms.has(k))) hiddenPlatforms.add('other');
  }
  Object.entries(EXCLUSIVE_TAB).forEach(([kind, tab]) => {
    const hidden = hiddenPlatforms.has(kind);
    document.querySelectorAll('.nav-item[data-tab="' + tab + '"]').forEach(el => { el.style.display = hidden ? 'none' : ''; });
    const panel = _('tab-' + tab);
    if (panel && hidden) panel.style.display = 'none';
    // 仪表盘平台卡片同样视为「未接入」（卡片 onclick 固定指向该 tab）。
    document.querySelectorAll('.dash-card').forEach(el => {
      if ((el.getAttribute('onclick') || '').indexOf("switchTab('" + tab + "')") >= 0) {
        el.style.display = hidden ? 'none' : '';
      }
    });
  });
  // 仪表盘统计卡 / 代理池全局策略卡等带 data-plat 的平台块一并隐藏。
  document.querySelectorAll('[data-plat]').forEach(el => {
    el.style.display = hiddenPlatforms.has(el.getAttribute('data-plat')) ? 'none' : '';
  });
  // 自定义别名的平台下拉：直接移除隐藏平台选项，选中项失效时回落到第一个可见平台。
  const csel = _('comboPlatform');
  if (csel) {
    const curVal = csel.value;
    const kept = [...csel.options].filter(o => !platformKeyHidden(o.value));
    csel.innerHTML = kept.map(o => '<option value="' + esc(o.value) + '">' + esc(o.textContent) + '</option>').join('');
    const next = kept.some(o => o.value === curVal) ? curVal : (kept[0] ? kept[0].value : '');
    csel.value = next;
    if (next !== curVal || !comboModels[next] || !comboModels[next].length) fillComboModels();
  }
  // 批量封禁/封禁/国内域/工具改名下拉按新列表重渲染。
  fillBatchBanPlatforms();
  renderPlatformBan();
  renderZoneRealms();
  renderToolRename();
  const active = document.querySelector('.nav-item.active');
  if (active && active.style.display === 'none') switchTab('dashboard');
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
    _('ocRetries').value = (c.retries === 0 ? 0 : (c.retries || 3));
    if (_('ocOrgID')) _('ocOrgID').value = c.orgID || '';
    if (_('ocPinProxy')) _('ocPinProxy').value = String(c.pinProxyPerKey !== false);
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
    // 仅 NaN 兜底：0 是显式“不重试”，必须能发出（2026-12-12 Fix4）。
    retries: (function(){ const v = parseInt(_('ocRetries').value); return Number.isNaN(v) ? 3 : v; })(),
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
        '<div style="font-size:10px;color:var(--danger);margin-top:2px;white-space:nowrap" title="' + esc(k.parkReason || '') + '">' + esc(fmtShort(k.parkedUntil)) + (k.parkProbes ? T('park_probes_suffix').replace('{n}', k.parkProbes) : '') + '</div>';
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
  return stageAllKeyRouting('key', enabled);
}

async function saveKeyEdits() {
  return saveKeyTableEdits('key', () => loadOcConfig());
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

`
