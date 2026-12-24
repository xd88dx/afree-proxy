package panel

// 面板 JS：代理池/排除规则/工具改名。

const jsProxyHTML = `// ========== Proxy pool ==========
async function loadProxyPool() {
  try {
    const [oc, cfg] = await Promise.all([api('GET', '/opencode/config'), api('GET', '/config')]);
    const c = oc.data;
    proxyListCache = (c.proxies || []).slice();
    ppZones = c.proxyZones || {};
    zoneRealms = normalizeZoneRealms(c.zoneRealms || []);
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
    : '<tr><td colspan="10" class="empty">' + T('No proxies configured') + '</td></tr>';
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
    const rows = Array.isArray(d.data) ? d.data : ((d.data && d.data.rows) || []);
    rows.forEach(row => {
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
    const rows = Array.isArray(d.data) ? d.data : ((d.data && d.data.rows) || []);
    rows.forEach(r => {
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
  const out = REORDER_PLATFORMS.filter(r => r.key !== 'other' && !platformKeyHidden(r.key)).map(r => ({ key: r.key, label: r.label }));
  if (platformKeyHidden('other')) return out;
  ((otherConfig && otherConfig.platforms) || []).forEach(p => {
    if (platformKeyHidden('other:' + p.slug)) return;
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
        ' data-pk="' + esc(encodeURIComponent(k)) + '" oninput="ppRuleCapInput(decodeURIComponent(this.dataset.pk),this.value)">' +
        '<span class="pr-unit">' + T('times') + '</span></span>' +
        '<label class="pr-switch" title="' + esc(T('exclude_direct')) + '"><input type="checkbox"' + (s.dx ? ' checked' : '') +
        ' data-pk="' + esc(encodeURIComponent(k)) + '" onchange="ppRuleToggleDirect(decodeURIComponent(this.dataset.pk),this.checked)"><span>' + esc(T('exclude_direct')) + '</span></label>' +
      '</span>' +
    '</div>' +
    '<div class="pr-anchor">' +
      '<div class="pr-tagbox" data-pk="' + esc(encodeURIComponent(k)) + '" onclick="ppRuleFocus(decodeURIComponent(this.dataset.pk))">' + chips +
        '<input class="pr-tagin" id="prTagIn-' + esc(k) + '" value="' + esc(q) + '"' +
        ' placeholder="' + esc(chips ? '' : T('search_and_add_a_proxy')) + '"' +
        ' data-pk="' + esc(encodeURIComponent(k)) + '" onfocus="ppRuleFocus(decodeURIComponent(this.dataset.pk))" oninput="ppRuleInput(decodeURIComponent(this.dataset.pk),this.value)"' +
        ' data-pk="' + esc(encodeURIComponent(k)) + '" onkeydown="ppRuleKey(event,decodeURIComponent(this.dataset.pk))">' +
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
      tb.innerHTML = '<div class="pr-none" style="padding:10px 12px">' + T('Loading...') + '</div>';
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
// 勾选哪些平台有国内：每平台一个勾选框（2026-12-05 扁平化，与封禁平台
// 下拉同形态）；Other 保留子平台多选。声明集是 zone 兼容判定中凭据有效域
// 的唯一来源（declaredRowRealm），未声明 = 没有国内 = 不区分出口属性。
// 声明后：WorkBuddy/TraeWork 按凭据区域自动分 cn/gb 两侧；其余平台只有
// 国内一侧。点选/去选只改暂存集，「保存」整表下发落盘。
let zoneRealmsStaged = new Set();
// 合法声明键前缀（与后端 zone.go/AdminZen 校验同口径）；其余键（含旧子键
// wb:cn 等）加载时直接丢弃，不做兼容映射。
const zoneRealmKnownKeys = ['acc', 'key', 'freepi', 'loomy', 'xhxwork', 'wb', 'traework'];
// 声明集过滤非法键、去重（空串丢弃，保序）。
function normalizeZoneRealms(keys) {
  const out = [];
  (keys || []).forEach(k => {
    if (!k || out.indexOf(k) >= 0) return;
    if (zoneRealmKnownKeys.indexOf(k) < 0 && k.indexOf('other:') !== 0) return;
    out.push(k);
  });
  return out;
}
// 组序 = 平台展示顺序单一口径（2026-12-01 用户定）：Cline → FreePI → OpenCode
// → WorkBuddy → Loomy → XhxWork → TraeWork → Other。
function zoneRealmGroups() {
  const groups = PLATFORM_SPECS.filter(s => s.key !== 'other')
    .map(s => ({ key: s.key, label: s.label }));
  groups.push({ group: 'Other', children: ((otherConfig && otherConfig.platforms) || []).map(p => ({ key: 'other:' + p.slug, label: p.name || p.slug })) });
  return groups.map(it => {
    if (it.children) {
      it.children = it.children.filter(c => !platformKeyHidden(c.key));
      return it.children.length ? it : null;
    }
    return platformKeyHidden(it.key) ? null : it;
  }).filter(Boolean);
}
function zoneRealmChildKeys(it) { return (it.children || []).map(c => c.key); }
// zoneRealmLabelOf chip 标签：Other 子级直接显示子平台名；其余平台显示平台名。
function zoneRealmLabelOf(key) {
  for (const it of zoneRealmGroups()) {
    if (it.key === key) return it.label;
    for (const c of (it.children || [])) if (c.key === key) return c.chip || c.label;
  }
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
    '<button type="button" data-zk="' + esc(encodeURIComponent(k)) + '" onclick="event.stopPropagation();stageZoneRealm(decodeURIComponent(this.dataset.zk),false)" title="' + esc(T('remove')) + '">×</button></span>';
  const ordered = [];
  groups.forEach(it => {
    (it.children ? zoneRealmChildKeys(it) : [it.key]).forEach(k => {
      if (zoneRealmsStaged.has(k)) ordered.push(k);
    });
  });
  [...zoneRealmsStaged].forEach(k => { if (!platformKeyHidden(k) && ordered.indexOf(k) < 0) ordered.push(k); });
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
  resetZoneRealms(); // 声明暂存一并复位（与排除卡同区共用 Discard）
  ppBulkQuery = '';
  prActiveKind = '';
  prQuery = '';
  const i = _('ppBulkIn');
  if (i) i.value = '';
  pbMenuHide(_('ppBulkMenu'));
  try { await loadProxyListCache(); } catch (e) { /* 拉取失败就用现有缓存重建 */ }
  // 全局排除暂存按服务端落盘态重填（loadProxyListCache 只刷新 cache，不碰暂存）。
  ppBulkSel.clear();
  proxyExclusionsAll.forEach(p => ppBulkSel.add(ppAliasOf(p) || p));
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
  // 暂存集统一按备注名（ppAliasOf）作键——加载、chips 渲染、保存提交都按这个
  // 口径查（2026-11-26 主键）。菜单行与 chip 的 × 传的是池内完整 URL，这里
  // 必须先归一再写入，否则加进去查不到（chip 不出现）、按 URL 也删不掉备注名
  // 键（× 无效）——2026-12-05 修。
  const k = ppAliasOf(p) || p;
  if (on) ppBulkSel.add(k); else ppBulkSel.delete(k);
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
// loadHedgeEnabled 回显对冲请求全局开关(网关设置页)。缺省启用。
async function loadHedgeEnabled() {
  const cb = _('ppHedgeEnabled');
  if (!cb) return;
  try {
    const d = await api('GET', '/config');
    cb.checked = (d.data || {}).hedgeEnabled !== false;
  } catch (e) { /* 面板首屏容错:读不到就保持默认勾选 */ }
}

// saveHedgeEnabled 保存对冲请求全局开关（POST /admin/api/config/update）。
async function saveHedgeEnabled() {
  const cb = _('ppHedgeEnabled');
  if (!cb) return;
  try {
    await api('POST', '/config/update', { hedgeEnabled: cb.checked });
    toast(T('saved'), 'success');
    loadHedgeEnabled();
  } catch (e) {
    toast(T('save_failed') + e.message, 'error');
    loadHedgeEnabled();
  }
}
// ---- 工具改名（封禁平台同款点选下拉）----
// trStaged 暂存勾选集。
let trStaged = new Set();
function trPlatOptions() {
  // 与平台展示顺序单一口径一致（PLATFORM_SPEC_KEYS 派生，含 Other）。
  return PLATFORM_SPEC_KEYS.filter(o => !platformKeyHidden(o.key));
}
function renderToolRename() {
  const chips = _('trPlatChips'), menu = _('trPlatMenu');
  if (!chips || !menu) return;
  const opts = trPlatOptions();
  chips.innerHTML = opts.filter(o => trStaged.has(o.key)).map(o =>
    '<span class="pr-chip"><span>' + esc(o.label) + '</span>' +
    '<button type="button" data-tk="' + esc(encodeURIComponent(o.key)) + '" onclick="event.stopPropagation();stageToolRename(decodeURIComponent(this.dataset.tk),false)">×</button></span>'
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
    // 用全量规范键装载：隐藏平台的状态保留在 staged 里，保存时不丢配置。
    trStaged = new Set(PLATFORM_SPEC_KEYS.filter(o => p[o.key]).map(o => o.key));
    renderToolRename();
  } catch (e) { /* 面板首屏容错:读不到就保持默认 */ }
}

// saveToolRename 保存工具改名全局配置（POST /admin/api/config/update）。
// 前缀非法时后端 400，api() 会把 error 透传到 toast。
async function saveToolRename() {
  const platforms = {};
  PLATFORM_SPEC_KEYS.forEach(o => { platforms[o.key] = trStaged.has(o.key); });
  const body = { toolRename: {
    prefix: (_('trPrefix').value || '').trim(),
    platforms,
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
  // 绑定列同样依赖代理池缓存；首屏不先拉会让已绑定代理误判不在池。
  await loadProxyListCache();
  let d;
  try { d = await api('GET', '/other/config'); }
  catch (e) { d = { data: { platforms: [], useProxies: null } }; }
  otherConfig = d.data || { platforms: [], useProxies: null };
  const ps = otherConfig.platforms || [];
  // 备用实例上独享的 other:<slug> 不进入下拉：既不能看配置，也不能被 Test 选中。
  const visiblePs = ps.filter(p => !platformKeyHidden('other:' + p.slug));
  const sel = _('otherPlatformSelect');
  const prev = currentOtherSlug;
  // 初始态：value="" 是纯提示项，不对应任何子平台，因此不自动选中第一个。
  sel.innerHTML = visiblePs.length
    ? '<option value="">' + T('select_a_sub_platform_to_view_details') + '</option>' +
      visiblePs.map(p => '<option value="' + esc(p.slug) + '">' + esc(p.name || p.slug) + ' (' + esc(p.prefix) + ')</option>').join('')
    : '<option value="">' + T('no_sub_platform_yet_click_new_sub_platform_to_ad') + '</option>';
  if (visiblePs.length && prev && visiblePs.some(p => p.slug === prev)) currentOtherSlug = prev;
  else currentOtherSlug = '';
  sel.value = currentOtherSlug;
  const p = currentOtherPlatform();
  _('otherPlatformBody').style.display = p ? 'block' : 'none';
  if (!p) {
    _('otherSummary').textContent = visiblePs.length
      ? T('select_a_sub_platform_on_the_left')
      : T('no_sub_platform_yet_click_new_sub_platform_to_ad_1');
    return;
  }
  _('otherSummary').textContent = visiblePs.length + T(' sub-platform(s). Models are exposed as <prefix>:<model-id>');
  _('otherName').value = p.name || '';
  _('otherPrefix').value = p.prefix || '';
  _('otherBaseURL').value = p.baseURL || '';
  _('otherMaxConc').value = p.maxConcurrency || 8;
  _('otherRetries').value = (p.retries === 0 ? 0 : (p.retries || 3));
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
  if (!models || !models.length) {
    list.innerHTML = '<div class="ms-empty">' + T('no_models_yet_add_manually_or_add_a_key_and_clic') + '</div>';
  } else {
  // 排序（2026-11-20 用户定）：两组——已勾选普通模型最顶；手动添加置顶但
  // 位于已勾选模型下方；未勾选普通模型垫底；组内按目录原序。
  // 过期勾选不再展示（2026-12-07 用户定：过期即弃，目录同步时后端清理）。
  const rank = m => {
    if (manualIds.indexOf(m) >= 0) return 1;
    return selected.indexOf(m) >= 0 ? 0 : 2;
  };
  const ordered = models.slice().sort((a, b) => rank(a) - rank(b) || models.indexOf(a) - models.indexOf(b));
    list.innerHTML = ordered.map(m => {
      // 只有手动添加的模型可删；上游同步来的删了会被下次刷新再拉回来。
      const isManual = manualIds.indexOf(m) >= 0;
      // 手动添加模型用淡黄字体（2026-11-20 用户定）：一眼区分特殊状态
      const colorStyle = isManual ? 'color:var(--amber,#d9b04a)' : '';
      const del = isManual
        ? '<button class="ms-del" title="' + esc(T('remove_this_manually_added_model')) +
          '" data-mm="' + esc(encodeURIComponent(m)) + '" onclick="removeOtherManualModel(decodeURIComponent(this.dataset.mm), event)">\u00d7</button>'
        : '';
      return '<label class="ms-item" data-id="' + esc(m) + '">' +
        '<input type="checkbox" value="' + esc(m) + '"' + (selected.indexOf(m) >= 0 ? ' checked' : '') +
        ' onchange="onOtherModelToggle(this)"> <span title="' + esc(m) + '" style="' + colorStyle + '">' + esc(m) + '</span>' + del + '</label>';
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
  return stageAllKeyRouting('other', enabled);
}

// 清空代理（暂存）：全部 key 清绑定 + 路由全部禁用，与 Other 页同语义
function stageClearOtherKeyProxies() {
  return stageClearKeyTableProxies('other');
}

async function saveOtherKeyEdits() {
  return saveKeyTableEdits('other', () => { loadOtherConfig(); loadStats(); });
}

function resetOtherKeyEdits() {
  clearDirtyMarks('otherKeysBody', 'otherKeysSaveBtn');
  loadOtherConfig();
}

// deleteKeyPoolItem 三平台 key 删除的统一实现（差异只有接口前缀与 slug）。
async function deleteKeyPoolItem(plat, id, btn) {
  const spec = KEY_TABLE[plat];
  // other 的删除必须带 slug：未选中子平台时不发请求（否则后端 404，
  // 提示语会误导成"删除失败"而不是"先选子平台"）。
  if (plat === 'other' && !spec.slug()) { toast(T('select_a_sub_platform_to_view_details'), 'error'); return; }
  if (!confirm(T('delete_this_key_1'))) return;
  const original = btn ? btn.innerHTML : '';
  if (btn) btn.disabled = true;
  try {
    const slug = spec.slug();
    await api('POST', spec.api + '/delete', Object.assign({ index: Number(id) }, slug ? { slug: slug } : {}));
    toast(T('deleted_1'), 'success');
  } catch (e) {
    toast(T('delete_failed') + e.message, 'error');
  } finally {
    if (btn) { btn.disabled = false; btn.innerHTML = original; }
    if (plat === 'key') loadOcConfig();
    else if (plat === 'other') { loadOtherConfig(); loadStats(); }
    else { loadFreepiConfig(); loadStats(); }
  }
}

async function deleteOtherKey(id, btn) {
  return deleteKeyPoolItem('other', id, btn);
}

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
  const ps = ((otherConfig && otherConfig.platforms) || []).filter(p => !platformKeyHidden('other:' + p.slug));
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
      // 仅 NaN 兜底：0 是显式“不重试”（2026-12-12 Fix4）。
      retries: (function(){ const v = parseInt(_('otherRetries').value, 10); return Number.isNaN(v) ? 3 : v; })(),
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

`
