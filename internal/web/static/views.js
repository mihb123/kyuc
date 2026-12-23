import { h, api, link, time, num, short, agent, agentOf, state, markdown } from './lib.js';
import { activity, timeline } from './charts.js';

const refLink = (ref, text) => {
  const [uid, n] = ref.split('#');
  return h('a', { href: link('session', { ref: uid, n }), class: 'mono' }, text || `${uid.slice(0, 15)}${n ? `#${n}` : ''}`);
};

const sessionItem = (s) => h('li', null,
  h('div', { class: 'row' }, h('a', { class: 'grow cut', href: link('session', { ref: s.UID }) }, s.Title || s.UID), agent(s.Agent)),
  h('div', { class: 'small dim' }, `${time(s.UpdatedAt)} · ${s.Project} · ${num(s.Messages)} tin`));

const decisionItem = (d) => h('li', null, h('div', { class: `decision wrap${d.ReplacedBy ? ' old' : ''}` },
  h('div', { class: 'row' }, h('strong', { class: 'grow' }, d.Title), d.ReplacedBy && h('span', { class: 'tag' }, 'đã thay')),
  h('p', null, d.Choice),
  d.Why && h('p', { class: 'small' }, h('span', { class: 'dim' }, 'Vì: '), d.Why),
  d.Rejected && h('p', { class: 'small' }, h('span', { class: 'dim' }, 'Đã loại: '), d.Rejected),
  h('p', { class: 'small dim' }, `${time(d.CreatedAt)} · ${d.Project} `, d.Session && refLink(d.Session + (d.N ? `#${d.N}` : ''), 'mở đoạn chat'))));

const tile = (n, label, href) => h(href ? 'a' : 'div', { class: 'tile', href }, h('b', null, n), h('span', null, label));

export async function overview(ctx) {
  const p = ctx.project;
  const [o, sessions, decisions] = await Promise.all([
    api('overview', { project: p, days: 60 }, ctx.signal), api('sessions', { project: p, limit: 8 }, ctx.signal), api('decisions', { project: p }, ctx.signal)]);
  const s = o.summary;
  return [
    h('h1', null, ctx.name || 'Mọi dự án'),
    h('div', { class: 'tiles' },
      tile(num(s.sessions), 'phiên chat', link('sessions', { p })), tile(num(s.children), 'phiên agent gọi agent'), tile(num(s.requests), 'yêu cầu của bạn'),
      tile(num(s.files), 'file agent đã sửa'), tile(num(s.decisions), 'quyết định', link('decisions', { p })), tile(num(s.messages), 'tin và lệnh')),
    h('section', { class: 'card' }, h('h2', null, 'Hoạt động 60 ngày'), activity(o.activity, o.days)),
    h('div', { class: 'two' },
      h('section', { class: 'card' }, h('h2', null, 'Phiên gần đây'), sessions.length ? h('ul', { class: 'list' }, sessions.map(sessionItem)) : state('Chưa có phiên nào.')),
      h('section', { class: 'card' }, h('h2', null, 'Quyết định gần đây'), decisions.length ? h('ul', { class: 'list' }, decisions.slice(0, 6).map(decisionItem)) : state('Chưa có quyết định nào.'))),
  ];
}

export async function commits(ctx) {
  if (!ctx.project) return [h('h1', null, 'Commit'), h('div', { class: 'card' }, state('Chọn một dự án ở trên để xem commit.'))];
  const limit = Number(ctx.params.get('limit')) || 50;
  const list = await api('commits', { project: ctx.project, limit }, ctx.signal);
  if (!list.length) return [h('h1', null, 'Commit'), h('div', { class: 'card' }, state('Repo chưa có commit nào.'))];
  let from = Math.min(1, list.length - 1), to = 0;
  const open = (r) => { location.hash = link('range', { p: ctx.project, r }); };
  const note = h('span', { class: 'grow' });
  const go = h('button', { type: 'button', class: 'btn main', onclick: () => open(`${list[from].hash}..${list[to].hash}`) }, 'Xem khoảng này');
  const rows = list.map((c, i) => h('tr', null,
    h('td', { class: 'pick' }, h('input', { type: 'radio', name: 'from', 'aria-label': `Từ ${c.hash}`, checked: i === from, onchange: () => { from = i; paint(); } })),
    h('td', { class: 'pick' }, h('input', { type: 'radio', name: 'to', 'aria-label': `Đến ${c.hash}`, checked: i === to, onchange: () => { to = i; paint(); } })),
    h('td', null,
      h('div', { class: 'wrap' }, c.subject, c.refs && [' ', c.refs.split(', ').map((r) => [h('span', { class: 'tag' }, r.replace('HEAD -> ', '')), ' '])]),
      h('div', { class: 'small dim' }, h('span', { class: 'mono' }, c.hash), ` · ${time(c.at)} · ${c.author}`,
        c.parents?.length > 0 && [' · ', h('a', { href: link('range', { p: ctx.project, r: `${c.hash}^..${c.hash}` }) }, 'xem riêng commit này')])),
    h('td', { class: 'num small wide' }, `${num(c.files)} file `, h('span', { class: 'add' }, `+${num(c.added)}`), ' ', h('span', { class: 'del' }, `-${num(c.deleted)}`))));
  function paint() {
    const ok = from > to;
    rows.forEach((r, i) => r.classList.toggle('in', ok && i >= to && i < from));
    go.disabled = !ok;
    note.textContent = ok ? `${from - to} commit, sau ${list[from].hash} đến ${list[to].hash}` : 'Commit "Từ" phải cũ hơn commit "Đến"';
  }
  paint();
  return [
    h('h1', null, `Commit của ${ctx.name}`), rangeForm(ctx, '', ''),
    h('section', { class: 'card' }, h('table', { class: 'commits' },
      h('thead', null, h('tr', null, h('th', { class: 'pick' }, 'Từ'), h('th', { class: 'pick' }, 'Đến'), h('th', null, 'Commit'), h('th', { class: 'wide' }, 'Thay đổi'))), h('tbody', null, rows)),
    list.length === limit && limit < 2000 && h('p', null, h('a', { class: 'btn', href: link('commits', { p: ctx.project, limit: Math.min(2000, limit * 2) }) }, 'Xem commit cũ hơn'))),
    h('div', { class: 'card stick row' }, note, go),
  ];
}

function rangeForm(ctx, a, b) {
  const from = h('input', { value: a, placeholder: 'v0.1.0', 'aria-label': 'Từ commit, tag hoặc nhánh', required: true, size: 14 });
  const to = h('input', { value: b, placeholder: 'HEAD', 'aria-label': 'Đến commit, tag hoặc nhánh', size: 14 });
  return h('form', { class: 'row', onsubmit: (e) => { e.preventDefault(); location.hash = link('range', { p: ctx.project, r: `${from.value.trim()}..${to.value.trim() || 'HEAD'}` }); } },
    h('span', { class: 'dim' }, 'Từ'), from, h('span', { class: 'dim' }, 'đến'), to, h('button', { type: 'submit', class: 'btn' }, 'Xem'));
}

const count = (s) => Number(s) || 0;

export async function range(ctx) {
  const r = ctx.params.get('r') || '';
  if (!ctx.project || !r) return commits(ctx);
  const v = await api('range', { project: ctx.project, range: r }, ctx.signal);
  const files = v.files || [], sessions = v.sessions || [], decisions = v.decisions || [];
  const asks = sessions.reduce((n, s) => n + (s.messages || []).filter((m) => m.Role === 'user' && m.N >= s.from).length, 0);
  const most = Math.max(1, ...files.map((f) => count(f.added) + count(f.deleted)));
  const plus = files.reduce((n, f) => n + count(f.added), 0), minus = files.reduce((n, f) => n + count(f.deleted), 0);
  return [
    h('div', null, h('h1', null, `Giữa ${v.from} và ${v.to}`), h('p', { class: 'dim' }, `${ctx.name} · ${time(v.start)} đến ${time(v.end)}`)),
    rangeForm(ctx, v.from, v.to),
    h('div', { class: 'tiles' }, tile(num(v.commits.length), 'commit'), tile([h('span', { class: 'add' }, `+${num(plus)}`), ' ', h('span', { class: 'del' }, `-${num(minus)}`)], `dòng, ${num(files.length)} file`),
      tile(num(asks), 'yêu cầu của bạn'), tile(num(decisions.length), 'quyết định'), tile(num(sessions.length), 'phiên chat')),
    h('section', { class: 'card' }, h('h2', null, 'Trục thời gian'), timeline(v),
      h('p', { class: 'small dim' }, 'Vạch đậm trong mỗi thanh là một yêu cầu. Bấm để mở đoạn chat. Phiên lấy theo thời gian nên có thể có phiên không liên quan.')),
    h('section', { class: 'card' }, h('h2', null, `Commit (${num(v.commits.length)})`), h('ul', { class: 'list' }, v.commits.map((c) => h('li', null,
      h('div', { class: 'wrap' }, c.subject),
      h('div', { class: 'small dim' }, h('a', { class: 'mono', href: link('range', { p: ctx.project, r: `${c.hash}^..${c.hash}` }) }, c.hash), ` · ${time(c.at)} · ${c.author} · `,
        c.ref ? [refLink(c.ref, 'đoạn chat đã commit'), c.guess && ' (đoán theo giờ)'] : 'không có agent nào chạy lệnh commit này'))))),
    h('section', { class: 'card' }, h('h2', null, `File đã đổi (${num(files.length)})`), files.map((f) => fileRow(ctx, `${v.from}..${v.to}`, f, most))),
    decisions.length > 0 && h('section', { class: 'card' }, h('h2', null, `Quyết định (${num(decisions.length)})`), h('ul', { class: 'list' }, decisions.map(decisionItem))),
    h('section', { class: 'card' }, h('h2', null, `Phiên chat (${num(sessions.length)})`), sessions.length ? h('ul', { class: 'list' }, sessions.map(rangeSession)) : state('Không có phiên chat nào trong khoảng này.')),
  ];
}

function rangeSession(s) {
  const v = s.session;
  return h('li', null,
    h('div', { class: 'row' }, h('a', { class: 'grow cut', href: link('session', { ref: v.UID, n: s.from }) }, v.Title || v.UID), agent(v.Agent)),
    h('div', { class: 'small dim' }, `${v.Project} · ${time(s.first_at)} đến ${time(s.last_at)} · tin ${s.from} đến ${s.to}`, v.ParentUID && [' · được gọi từ ', refLink(v.ParentUID)],
      s.other_children > 0 && ` · còn ${s.other_children} phiên con khác`),
    s.messages?.length > 0 && h('ul', { class: 'ask-list' }, s.messages.map((m) => h('li', null, h('a', { href: link('session', { ref: v.UID, n: m.N }) },
      h('span', { class: 'dim num small' }, `#${m.N}`), h('span', { class: 'grow wrap' }, m.N < s.from && h('span', { class: 'dim' }, '(trước khoảng này) '), short(m.Text, 240)))))),
    s.files?.length > 0 && h('p', { class: 'small dim wrap' }, `Sửa: ${s.files.join(', ')}`));
}

function fileRow(ctx, r, f, most) {
  const added = count(f.added), deleted = count(f.deleted), all = added + deleted;
  const box = h('div', { class: 'diff', hidden: true });
  let loaded = false;
  const path = f.path.replace(/\{(.*?) => (.*?)\}/, '$2').replace(/^.* => /, '').replace(/\/\//g, '/');
  const load = async () => {
    box.replaceChildren(h('div', null, 'Đang tải…'));
    try {
      const { patch } = await api('diff', { project: ctx.project, range: r, path }, ctx.signal);
      box.replaceChildren(...diffLines(patch));
      loaded = true;
    } catch (e) {
      if (e.name !== 'AbortError') box.replaceChildren(h('div', { class: 'bad' }, e.message));
    }
  };
  const btn = h('button', { type: 'button', class: 'file', 'aria-expanded': 'false', onclick: () => {
    box.hidden = !box.hidden;
    btn.setAttribute('aria-expanded', String(!box.hidden));
    if (!box.hidden && !loaded) load();
  } },
    h('span', { class: 'mono wrap' }, f.path),
    h('span', { class: 'num small' }, f.added === '-' ? 'nhị phân' : [h('span', { class: 'add' }, `+${num(added)}`), ' ', h('span', { class: 'del' }, `-${num(deleted)}`)]),
    h('span', { class: 'meter' }, all > 0 && [h('i', { class: 'plus', style: { width: `${(added / most) * 100}%` } }), h('i', { class: 'minus', style: { width: `${(deleted / most) * 100}%` } })]));
  return h('div', null, btn, box);
}

function diffLines(patch) {
  const lines = patch.replace(/\n$/, '').split('\n');
  const shown = lines.slice(0, 3000);
  let body = false;
  const out = shown.map((l) => {
    if (l.startsWith('diff --git')) body = false;
    if (l.startsWith('@@')) body = true;
    const kind = !body || l.startsWith('@@') ? 'h' : l[0] === '+' ? 'p' : l[0] === '-' ? 'm' : '';
    return h('div', { class: kind }, l || ' ');
  });
  if (lines.length > shown.length) out.push(h('div', { class: 'h' }, `… còn ${num(lines.length - shown.length)} dòng, xem bằng git diff`));
  return out;
}

export async function sessions(ctx) {
  const limit = Number(ctx.params.get('limit')) || 50, who = ctx.params.get('agent') || '';
  const list = await api('sessions', { project: ctx.project, agent: who, limit }, ctx.signal);
  const pick = h('select', { 'aria-label': 'Lọc theo agent', onchange: () => { location.hash = link('sessions', { p: ctx.project, agent: pick.value }); } },
    [['', 'Mọi agent'], ['claude', 'Claude'], ['codex', 'Codex'], ['agy', 'agy']].map(([v, t]) => h('option', { value: v }, t)));
  pick.value = who;
  return [
    h('div', { class: 'row' }, h('h1', { class: 'grow' }, 'Phiên chat'), pick),
    h('section', { class: 'card' }, list.length ? h('ul', { class: 'list' }, list.map(sessionItem)) : state('Không có phiên nào.'),
      list.length === limit && limit < 2000 && h('p', null, h('a', { class: 'btn', href: link('sessions', { p: ctx.project, agent: who, limit: Math.min(2000, limit * 2) }) }, 'Xem phiên cũ hơn'))),
  ];
}

const WHO = { user: 'Bạn', agent: 'Agent khác', assistant: 'Agent' };
const PAGE = 150;

function message(m, focus) {
  const cls = `msg ${m.Role}${m.N === focus ? ' here' : ''}`;
  if (m.Role === 'tool') {
    return h('article', { class: cls, id: `n${m.N}` }, h('details', { open: m.N === focus },
      h('summary', null, h('strong', { class: m.Failed ? 'bad' : '' }, m.Tool, m.Failed && ' (lỗi)'), ' ', h('span', { class: 'mono dim' }, short(m.Input, 160))),
      h('pre', null, m.Input), m.Output && h('pre', null, m.Output)));
  }
  return h('article', { class: cls, id: `n${m.N}` }, h('div', { class: 'who' }, h('strong', null, WHO[m.Role] || m.Role), h('span', { class: 'num' }, `#${m.N} · ${time(m.TS)}`)), h('div', { class: 'body' }, markdown(m.Text)));
}

export async function session(ctx) {
  const ref = ctx.params.get('ref') || '', focus = Number(ctx.params.get('n')) || 0;
  let first = Math.max(1, focus - 10);
  const v = await api('session', { ref, from: first, to: first + PAGE - 1 }, ctx.signal);
  const s = v.Session, total = s.Messages;
  let last = first + PAGE - 1;
  const chat = h('div', { class: 'chat' }, (v.Messages || []).map((m) => message(m, focus)));
  const more = (label, run) => h('button', { type: 'button', class: 'btn', onclick: async (e) => {
    const b = e.currentTarget;
    b.disabled = true;
    try { await run(); } catch (err) { if (err.name !== 'AbortError') b.textContent = `${err.message} Bấm để thử lại.`; }
    b.disabled = false;
    sync();
  } }, label);
  const before = more('Xem tin cũ hơn', async () => {
    const from = Math.max(1, first - PAGE);
    const r = await api('session', { ref: s.UID, from, to: first - 1 }, ctx.signal);
    const height = document.documentElement.scrollHeight;
    chat.prepend(...(r.Messages || []).map((m) => message(m, focus)));
    window.scrollBy(0, document.documentElement.scrollHeight - height);
    first = from;
  });
  const after = more('Xem tin tiếp theo', async () => {
    const r = await api('session', { ref: s.UID, from: last + 1, to: last + PAGE }, ctx.signal);
    chat.append(...(r.Messages || []).map((m) => message(m, focus)));
    last += PAGE;
  });
  function sync() { before.hidden = first <= 1; after.hidden = last >= total; }
  sync();
  const tools = h('input', { type: 'checkbox', checked: true, onchange: () => chat.classList.toggle('no-tools', !tools.checked) });
  const kids = v.Children || [];
  if (focus) ctx.after(() => document.getElementById(`n${focus}`)?.scrollIntoView({ block: 'start' }));
  return [
    h('section', { class: 'card' },
      h('div', { class: 'row' }, h('h1', { class: 'grow wrap' }, s.Title || s.UID), agent(s.Agent)),
      h('p', { class: 'dim small wrap' }, `${s.Project} · ${time(s.StartedAt)} đến ${time(s.UpdatedAt)} · ${num(total)} tin${s.Model ? ` · ${s.Model}` : ''}${s.Branch ? ` · nhánh ${s.Branch}` : ''}`),
      h('p', { class: 'small mono dim wrap' }, s.UID),
      v.Parent && h('p', { class: 'small' }, 'Được gọi từ ', refLink(v.Parent)),
      kids.length > 0 && h('details', null, h('summary', null, `${num(kids.length)} phiên con`), h('ul', { class: 'list' }, kids.map(sessionItem))),
      h('label', { class: 'row small' }, tools, 'Hiện lệnh và kết quả')),
    before, chat, after,
  ];
}

export async function decisions(ctx) {
  const list = await api('decisions', { project: ctx.project }, ctx.signal);
  return [h('h1', null, 'Quyết định'), h('section', { class: 'card' }, list.length ? h('ul', { class: 'list' }, list.map(decisionItem)) : state('Chưa có quyết định nào được ghi.'))];
}

const ROLE = { user: 'bạn', agent: 'agent khác', assistant: 'agent', tool: 'lệnh', decision: 'quyết định' };

export async function search(ctx) {
  const q = ctx.params.get('q') || '';
  if (!q) return [h('h1', null, 'Tìm kiếm'), h('div', { class: 'card' }, state('Gõ câu cần tìm ở ô phía trên, viết có dấu để tìm theo nghĩa.'))];
  const r = await api('search', { q, project: ctx.project, limit: 40 }, ctx.signal);
  return [
    h('div', null, h('h1', { class: 'wrap' }, `Kết quả cho “${q}”`), h('p', { class: 'dim small' }, ctx.name || 'Mọi dự án', r.note && ` · ${r.note}`)),
    h('section', { class: 'card' }, r.results.length ? h('ul', { class: 'list' }, r.results.map((x) => h('li', null,
      h('div', { class: 'row small dim' }, x.agent ? agent(x.agent) : x.ref && agent(agentOf(x.ref)), h('span', { class: x.role === 'decision' ? 'tag' : '' }, ROLE[x.role] || x.role), h('span', null, `${time(x.at)} · ${x.project}`)),
      x.ref ? h('a', { class: 'wrap', href: link('session', { ref: x.ref.split('#')[0], n: x.ref.split('#')[1] }) }, x.title || (x.role === 'decision' ? 'Mở đoạn chat' : x.ref)) : h('strong', null, x.title),
      h('p', { class: 'wrap' }, x.snippet)))) : state('Không có kết quả. Thử cách diễn đạt khác, viết có dấu, hoặc chọn mọi dự án.')),
  ];
}
