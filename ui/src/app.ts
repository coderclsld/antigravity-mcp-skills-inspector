import {
  App,
  applyDocumentTheme,
  applyHostStyleVariables,
} from '@modelcontextprotocol/ext-apps';

interface ToolParam {
  name: string;
  required: boolean;
}

interface McpToolItem {
  name: string;
  description: string;
  parameters: ToolParam[];
}

interface McpServerItem {
  id: string;
  name: string;
  source: string;
  status: 'connected' | 'configured' | 'disabled';
  transport: string;
  endpoint: string;
  headers: Record<string, string>;
  env: Record<string, string>;
  toolCount: number;
  tools: McpToolItem[];
  lastSyncedAt: string | null;
}

interface SkillItem {
  name: string;
  description: string;
  source: string;
  path: string;
}

interface PluginItem {
  dir: string;
  name: string;
  displayName: string;
  version: string;
  description: string;
  enabled: boolean;
  mcpCount: number;
  skillCount: number;
}

interface Inventory {
  generatedAt: string;
  initialTab?: TabKey;
  initialQuery?: string;
  summary: {
    mcpTotal: number;
    mcpConnected: number;
    mcpToolsTotal: number;
    skillsTotal: number;
    pluginsTotal: number;
  };
  mcpServers: McpServerItem[];
  skills: SkillItem[];
  plugins: PluginItem[];
}

type TabKey = 'mcp' | 'skills' | 'plugins';
type McpStatusFilter = 'all' | 'connected' | 'configured' | 'disabled';
type SkillSourceFilter = 'all' | 'global' | 'shared' | 'plugin' | 'builtin';

const state: {
  inventory: Inventory | null;
  tab: TabKey;
  query: string;
  mcpFilter: McpStatusFilter;
  skillFilter: SkillSourceFilter;
  expandedMcp: Set<string>;
  loading: boolean;
  error: string | null;
  skillModal: {
    name: string;
    path: string;
    source: string;
    content: string | null;
    loading: boolean;
    error: string | null;
  } | null;
} = {
  inventory: null,
  tab: 'mcp',
  query: '',
  mcpFilter: 'all',
  skillFilter: 'all',
  expandedMcp: new Set<string>(),
  loading: true,
  error: null,
  skillModal: null,
};

const rootEl = document.getElementById('root')!;

function esc(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function extractPayload(result: any): Inventory | null {
  if (!result) return null;
  if (result.structuredContent && typeof result.structuredContent === 'object') {
    return result.structuredContent as Inventory;
  }
  const text = result.content?.[0]?.text;
  if (typeof text === 'string') {
    try {
      return JSON.parse(text) as Inventory;
    } catch {
      return null;
    }
  }
  return null;
}

function statusLabel(status: McpServerItem['status']): string {
  if (status === 'connected') return '已连接';
  if (status === 'configured') return '未同步';
  return '已禁用';
}

function sourceLabel(source: string): string {
  if (source === 'global') return 'Global';
  if (source === 'shared') return 'Shared (.agents)';
  if (source === 'builtin') return 'Built-in';
  if (source === 'runtime') return 'Runtime';
  if (source.startsWith('plugin:')) return `Plugin: ${source.slice(7)}`;
  return source;
}

function applyTheme(ctx: any): void {
  if (!ctx) return;
  if (ctx.theme) {
    applyDocumentTheme(ctx.theme);
    document.documentElement.setAttribute('data-theme', ctx.theme);
  }
  if (ctx.styles?.variables) {
    applyHostStyleVariables(ctx.styles.variables);
  }
}

const app = new App({ name: 'MCP & Skills Inspector', version: '1.0.0' }, {});

app.ontoolinput = ({ arguments: args }: any) => {
  if (args && typeof args === 'object') {
    if (args.tab === 'mcp' || args.tab === 'skills' || args.tab === 'plugins') {
      state.tab = args.tab;
    }
    if (typeof args.query === 'string') {
      state.query = args.query;
    }
  }
  state.loading = !state.inventory;
  render();
};

app.ontoolresult = (result: any) => {
  const data = extractPayload(result);
  state.loading = false;
  if (data && Array.isArray(data.mcpServers)) {
    state.inventory = data;
    state.error = null;
    if (data.initialTab) state.tab = data.initialTab;
    if (typeof data.initialQuery === 'string' && data.initialQuery) {
      state.query = data.initialQuery;
    }
  } else {
    state.error = '未能解析返回的数据结构';
  }
  render();
};

app.onhostcontextchanged = (ctx: any) => {
  applyTheme(ctx);
};

async function refreshInventory(): Promise<void> {
  const caps = app.getHostCapabilities();
  if (!caps?.serverTools) {
    state.error = '当前视图不支持直接刷新工具调用';
    render();
    return;
  }
  state.loading = true;
  state.error = null;
  render();
  try {
    const res = await app.callServerTool({ name: 'app_get_inventory', arguments: {} });
    const data = extractPayload(res);
    if (data && Array.isArray(data.mcpServers)) {
      state.inventory = data;
    } else {
      state.error = '刷新返回数据为空';
    }
  } catch (err: any) {
    state.error = err?.message || '刷新失败';
  } finally {
    state.loading = false;
    render();
  }
}

async function openSkillModal(skill: SkillItem): Promise<void> {
  state.skillModal = {
    name: skill.name,
    path: skill.path,
    source: skill.source,
    content: null,
    loading: true,
    error: null,
  };
  render();
  try {
    const res = await app.callServerTool({
      name: 'app_read_skill',
      arguments: { path: skill.path },
    });
    const sc: any = res?.structuredContent;
    let content = sc?.content;
    if (typeof content !== 'string' && typeof res?.content?.[0]?.text === 'string') {
      try {
        content = JSON.parse(res.content[0].text).content;
      } catch {
        content = res.content[0].text;
      }
    }
    if (state.skillModal) {
      state.skillModal.loading = false;
      state.skillModal.content = typeof content === 'string' ? content : '';
    }
  } catch (err: any) {
    if (state.skillModal) {
      state.skillModal.loading = false;
      state.skillModal.error = err?.message || '读取 SKILL.md 失败';
    }
  }
  render();
}

function renderMcpList(servers: McpServerItem[]): string {
  const q = state.query.trim().toLowerCase();
  const filtered = servers.filter((srv) => {
    if (state.mcpFilter !== 'all' && srv.status !== state.mcpFilter) return false;
    if (!q) return true;
    const inHeader =
      srv.id.toLowerCase().includes(q) ||
      srv.name.toLowerCase().includes(q) ||
      srv.source.toLowerCase().includes(q) ||
      srv.endpoint.toLowerCase().includes(q);
    if (inHeader) return true;
    return srv.tools.some(
      (t) =>
        t.name.toLowerCase().includes(q) ||
        t.description.toLowerCase().includes(q)
    );
  });

  if (filtered.length === 0) {
    return '<div class="empty">没有匹配的 MCP 服务</div>';
  }

  return `<div class="list">${filtered
    .map((srv) => {
      const open = state.expandedMcp.has(srv.id);
      const headerEntries = Object.entries(srv.headers || {});
      const envEntries = Object.entries(srv.env || {});
      const metaDetails = [
        headerEntries.length
          ? `Headers: ${headerEntries.map(([k, v]) => `${k}=${v}`).join(', ')}`
          : '',
        envEntries.length
          ? `Env: ${envEntries.map(([k, v]) => `${k}=${v}`).join(', ')}`
          : '',
      ].filter(Boolean);

      return `
        <div class="card">
          <div class="card-header" data-toggle-mcp="${esc(srv.id)}">
            <div class="card-main">
              <div class="card-title-row">
                <span class="dot ${esc(srv.status)}"></span>
                <span class="card-name">${esc(srv.name)}</span>
                <span class="badge ${esc(srv.status)}">${esc(statusLabel(srv.status))}</span>
                <span class="badge neutral">${esc(sourceLabel(srv.source))}</span>
                <span class="badge accent">${esc(srv.transport.toUpperCase())}</span>
              </div>
              ${srv.endpoint ? `<div class="mono-line">${esc(srv.endpoint)}</div>` : ''}
              <div class="meta-line">
                <span>Runtime ID: ${esc(srv.id)}</span>
                <span>Tools: ${srv.toolCount}</span>
                ${srv.lastSyncedAt ? `<span>Synced: ${esc(srv.lastSyncedAt)}</span>` : ''}
              </div>
            </div>
            <div class="card-right">
              <span class="badge neutral">${srv.toolCount} tools</span>
              <span class="chevron ${open ? 'open' : ''}">▶</span>
            </div>
          </div>
          ${
            open
              ? `<div class="card-body">
                  ${
                    metaDetails.length
                      ? `<div class="kv-block">${metaDetails.map(esc).join('<br/>')}</div>`
                      : ''
                  }
                  ${
                    srv.tools.length === 0
                      ? '<div class="meta-line">暂无已同步的工具 schema（可能尚未连接、被禁用，或未触发懒加载同步）。</div>'
                      : `<div class="tool-list">${srv.tools
                          .map(
                            (t) => `
                          <div class="tool-item">
                            <div class="tool-name">${esc(t.name)}</div>
                            ${t.description ? `<div class="tool-desc">${esc(t.description)}</div>` : ''}
                            ${
                              t.parameters.length
                                ? `<div class="param-row">${t.parameters
                                    .map(
                                      (p) =>
                                        `<span class="param-tag ${p.required ? 'req' : ''}">${esc(
                                          p.name + (p.required ? '*' : '')
                                        )}</span>`
                                    )
                                    .join('')}</div>`
                                : ''
                            }
                          </div>`
                          )
                          .join('')}</div>`
                  }
                </div>`
              : ''
          }
        </div>`;
    })
    .join('')}</div>`;
}

function renderSkillList(skills: SkillItem[]): string {
  const q = state.query.trim().toLowerCase();
  const filtered = skills.filter((sk) => {
    if (state.skillFilter !== 'all') {
      if (state.skillFilter === 'plugin') {
        if (!sk.source.startsWith('plugin:')) return false;
      } else if (sk.source !== state.skillFilter) {
        return false;
      }
    }
    if (!q) return true;
    return (
      sk.name.toLowerCase().includes(q) ||
      sk.description.toLowerCase().includes(q) ||
      sk.source.toLowerCase().includes(q)
    );
  });

  if (filtered.length === 0) {
    return '<div class="empty">没有匹配的 Skill</div>';
  }

  return `<div class="list">${filtered
    .map(
      (sk, idx) => `
      <div class="card">
        <div class="card-header" data-open-skill="${idx}" data-skill-path="${esc(sk.path)}">
          <div class="card-main">
            <div class="card-title-row">
              <span class="card-name">${esc(sk.name)}</span>
              <span class="badge neutral">${esc(sourceLabel(sk.source))}</span>
            </div>
            ${sk.description ? `<div class="skill-desc">${esc(sk.description)}</div>` : ''}
            <div class="mono-line">${esc(sk.path)}</div>
          </div>
          <div class="card-right">
            <span class="badge accent">查看 SKILL.md</span>
          </div>
        </div>
      </div>`
    )
    .join('')}</div>`;
}

function renderPluginList(plugins: PluginItem[]): string {
  const q = state.query.trim().toLowerCase();
  const filtered = plugins.filter((p) => {
    if (!q) return true;
    return (
      p.dir.toLowerCase().includes(q) ||
      p.name.toLowerCase().includes(q) ||
      p.displayName.toLowerCase().includes(q) ||
      p.description.toLowerCase().includes(q)
    );
  });

  if (filtered.length === 0) {
    return '<div class="empty">没有匹配的 Plugin</div>';
  }

  return `<div class="list">${filtered
    .map(
      (p) => `
      <div class="card">
        <div class="card-header" style="cursor:default">
          <div class="card-main">
            <div class="card-title-row">
              <span class="dot ${p.enabled ? 'connected' : 'disabled'}"></span>
              <span class="card-name">${esc(p.displayName)}</span>
              ${p.version ? `<span class="badge neutral">v${esc(p.version)}</span>` : ''}
              <span class="badge ${p.enabled ? 'connected' : 'disabled'}">${
                p.enabled ? '已启用' : '已禁用'
              }</span>
            </div>
            ${p.description ? `<div class="skill-desc">${esc(p.description)}</div>` : ''}
            <div class="meta-line">
              <span>Dir: ${esc(p.dir)}</span>
              <span>MCP: ${p.mcpCount}</span>
              <span>Skills: ${p.skillCount}</span>
            </div>
          </div>
        </div>
      </div>`
    )
    .join('')}</div>`;
}

function render(): void {
  const inv = state.inventory;
  const activeElement = document.activeElement as HTMLInputElement | null;
  const wasSearchFocused = activeElement?.id === 'search-box';
  const selStart = wasSearchFocused ? activeElement.selectionStart : null;
  const selEnd = wasSearchFocused ? activeElement.selectionEnd : null;

  if (!inv) {
    rootEl.innerHTML = `
      <div class="header">
        <div class="title-wrap">
          <h1 class="title">MCP &amp; Skills Inspector</h1>
          <div class="subtitle">${state.loading ? '正在扫描配置与运行态工具…' : '等待数据'}</div>
        </div>
        <button class="btn" id="refresh-btn" ${state.loading ? 'disabled' : ''}>刷新</button>
      </div>
      ${state.error ? `<div class="error-banner">${esc(state.error)}</div>` : ''}
      <div class="empty">${state.loading ? '加载中…' : '暂无数据，请点击右上角刷新'}</div>
    `;
    document.getElementById('refresh-btn')?.addEventListener('click', refreshInventory);
    return;
  }

  const s = inv.summary;
  const filterBar =
    state.tab === 'mcp'
      ? `
      <div class="filter-group">
        ${(['all', 'connected', 'configured', 'disabled'] as McpStatusFilter[])
          .map((f) => {
            const label =
              f === 'all' ? '全部' : f === 'connected' ? '已连接' : f === 'configured' ? '未同步' : '已禁用';
            return `<button class="chip ${state.mcpFilter === f ? 'active' : ''}" data-mcp-filter="${f}">${label}</button>`;
          })
          .join('')}
      </div>`
      : state.tab === 'skills'
      ? `
      <div class="filter-group">
        ${(['all', 'global', 'shared', 'plugin', 'builtin'] as SkillSourceFilter[])
          .map((f) => {
            const label =
              f === 'all'
                ? '全部'
                : f === 'global'
                ? 'Global'
                : f === 'shared'
                ? 'Shared'
                : f === 'plugin'
                ? 'Plugin'
                : 'Built-in';
            return `<button class="chip ${state.skillFilter === f ? 'active' : ''}" data-skill-filter="${f}">${label}</button>`;
          })
          .join('')}
      </div>`
      : '';

  const content =
    state.tab === 'mcp'
      ? renderMcpList(inv.mcpServers)
      : state.tab === 'skills'
      ? renderSkillList(inv.skills)
      : renderPluginList(inv.plugins);

  const modalHtml = state.skillModal
    ? `
      <div class="modal-backdrop" id="modal-backdrop">
        <div class="modal">
          <div class="modal-header">
            <div>
              <div class="modal-title">${esc(state.skillModal.name)}</div>
              <div class="modal-sub">${esc(state.skillModal.path)}</div>
            </div>
            <button class="btn" id="close-modal">关闭</button>
          </div>
          <pre class="modal-body">${
            state.skillModal.loading
              ? '正在读取 SKILL.md…'
              : state.skillModal.error
              ? esc(state.skillModal.error)
              : esc(state.skillModal.content || '')
          }</pre>
        </div>
      </div>`
    : '';

  rootEl.innerHTML = `
    <div class="header">
      <div class="title-wrap">
        <h1 class="title">MCP &amp; Skills Inspector</h1>
        <div class="subtitle">最近扫描：${esc(inv.generatedAt)}</div>
      </div>
      <div class="header-actions">
        <div class="stats">
          <span class="stat-pill"><span class="dot connected"></span>已连接 MCP ${s.mcpConnected}/${s.mcpTotal}</span>
          <span class="stat-pill">Tools ${s.mcpToolsTotal}</span>
          <span class="stat-pill">Skills ${s.skillsTotal}</span>
          <span class="stat-pill">Plugins ${s.pluginsTotal}</span>
        </div>
        <button class="btn" id="refresh-btn" ${state.loading ? 'disabled' : ''}>${
          state.loading ? '刷新中…' : '刷新'
        }</button>
      </div>
    </div>
    ${state.error ? `<div class="error-banner">${esc(state.error)}</div>` : ''}
    <div class="tabs">
      <button class="tab ${state.tab === 'mcp' ? 'active' : ''}" data-tab="mcp">
        MCP Servers <span class="tab-count">${s.mcpTotal}</span>
      </button>
      <button class="tab ${state.tab === 'skills' ? 'active' : ''}" data-tab="skills">
        Skills <span class="tab-count">${s.skillsTotal}</span>
      </button>
      <button class="tab ${state.tab === 'plugins' ? 'active' : ''}" data-tab="plugins">
        Plugins <span class="tab-count">${s.pluginsTotal}</span>
      </button>
    </div>
    <div class="toolbar">
      <input id="search-box" class="search-input" type="search" placeholder="搜索名称、工具、描述或路径…" value="${esc(
        state.query
      )}" />
      ${filterBar}
    </div>
    ${content}
    ${modalHtml}
  `;

  document.getElementById('refresh-btn')?.addEventListener('click', refreshInventory);

  const searchEl = document.getElementById('search-box') as HTMLInputElement | null;
  if (searchEl) {
    searchEl.addEventListener('input', (e) => {
      state.query = (e.target as HTMLInputElement).value;
      render();
    });
    if (wasSearchFocused) {
      searchEl.focus();
      if (selStart !== null && selEnd !== null) {
        searchEl.setSelectionRange(selStart, selEnd);
      }
    }
  }

  rootEl.querySelectorAll('[data-tab]').forEach((el) => {
    el.addEventListener('click', () => {
      state.tab = (el as HTMLElement).dataset.tab as TabKey;
      render();
    });
  });

  rootEl.querySelectorAll('[data-mcp-filter]').forEach((el) => {
    el.addEventListener('click', () => {
      state.mcpFilter = (el as HTMLElement).dataset.mcpFilter as McpStatusFilter;
      render();
    });
  });

  rootEl.querySelectorAll('[data-skill-filter]').forEach((el) => {
    el.addEventListener('click', () => {
      state.skillFilter = (el as HTMLElement).dataset.skillFilter as SkillSourceFilter;
      render();
    });
  });

  rootEl.querySelectorAll('[data-toggle-mcp]').forEach((el) => {
    el.addEventListener('click', () => {
      const id = (el as HTMLElement).dataset.toggleMcp!;
      if (state.expandedMcp.has(id)) {
        state.expandedMcp.delete(id);
      } else {
        state.expandedMcp.add(id);
      }
      render();
    });
  });

  rootEl.querySelectorAll('[data-skill-path]').forEach((el) => {
    el.addEventListener('click', () => {
      const path = (el as HTMLElement).dataset.skillPath!;
      const sk = inv.skills.find((item) => item.path === path);
      if (sk) openSkillModal(sk);
    });
  });

  document.getElementById('close-modal')?.addEventListener('click', () => {
    state.skillModal = null;
    render();
  });
  document.getElementById('modal-backdrop')?.addEventListener('click', (e) => {
    if (e.target === e.currentTarget) {
      state.skillModal = null;
      render();
    }
  });
}

async function init(): Promise<void> {
  render();
  await app.connect();
  applyTheme(app.getHostContext());
  // Fallback: if host opened resource without delivering an initial tool result quickly, fetch inventory
  setTimeout(() => {
    if (!state.inventory && app.getHostCapabilities()?.serverTools) {
      refreshInventory();
    }
  }, 400);
}

init().catch((err) => {
  state.loading = false;
  state.error = err?.message || '初始化连接失败';
  render();
});
