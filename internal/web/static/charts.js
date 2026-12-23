import { h, num, link, time, day, clock, short, agent } from './lib.js';

const AGENTS = ['claude', 'codex', 'agy'];

export function activity(rows, days) {
  const by = new Map();
  for (const r of rows) {
    if (!by.has(r.day)) by.set(r.day, {});
    by.get(r.day)[r.agent] = r;
  }
  const list = [];
  const at = new Date();
  at.setHours(12, 0, 0, 0);
  at.setDate(at.getDate() - days + 1);
  for (let i = 0; i < days; i++, at.setDate(at.getDate() + 1)) {
    const key = `${at.getFullYear()}-${String(at.getMonth() + 1).padStart(2, '0')}-${String(at.getDate()).padStart(2, '0')}`;
    list.push({ label: day(at), data: by.get(key) || {} });
  }
  const total = (d) => AGENTS.reduce((n, a) => n + (d[a]?.messages || 0), 0);
  const top = Math.max(1, ...list.map((d) => total(d.data)));
  const W = 1000, H = 160, step = W / days;
  const svg = h('svg:svg', { class: 'chart', viewBox: `0 0 ${W} ${H}`, preserveAspectRatio: 'none', role: 'img', 'aria-label': `Số tin mỗi ngày trong ${days} ngày` },
    list.map((d, i) => {
      let y = H;
      const parts = AGENTS.filter((a) => d.data[a]);
      const tip = [d.label, ...parts.map((a) => `${a}: ${num(d.data[a].messages)} tin, ${num(d.data[a].sessions)} phiên`), parts.length ? '' : 'không có tin'].filter(Boolean).join('\n');
      return h('svg:g', null, h('svg:title', null, tip), h('svg:rect', { class: 'hit', x: i * step, y: 0, width: step, height: H }),
        parts.map((a) => {
          const height = (d.data[a].messages / top) * (H - 6);
          y -= height;
          return h('svg:rect', { class: `bar ${a}`, x: i * step + step * 0.12, y, width: step * 0.76, height });
        }));
    }),
    h('svg:line', { class: 'axis', x1: 0, x2: W, y1: H - 0.5, y2: H - 0.5 }));
  return h('div', null,
    h('div', { class: 'row small dim' }, AGENTS.map(agent), h('span', { class: 'num' }, `cao nhất ${num(top)} tin/ngày`)),
    svg, h('div', { class: 'chart-days small dim' }, h('span', null, list[0].label), h('span', null, 'hôm nay')));
}

export function timeline(v) {
  const start = v.start, width = Math.max(1, v.end - v.start);
  const x = (ms) => `${Math.min(100, Math.max(0, ((ms - start) / width) * 100)).toFixed(3)}%`;
  const sameDay = day(v.start) === day(v.end);
  const axis = [0, 0.25, 0.5, 0.75, 1].map((f) => {
    const ms = start + width * f;
    return h('span', { style: { left: `${f * 100}%` } }, sameDay ? clock(ms) : `${day(ms).slice(0, 5)} ${clock(ms)}`);
  });
  const guides = () => (v.commits.length <= 40 ? v.commits.map((c) => h('i', { class: 'guide', style: { left: x(c.at) } })) : []);
  const lane = (name, ...marks) => [name, h('div', { class: 'lane' }, guides(), marks)];
  return h('div', { class: 'lanes' },
    h('div', { class: 'lane-name lane-axis' }), h('div', { class: 'lane lane-axis' }, axis),
    lane(h('div', { class: 'lane-name' }, h('strong', null, 'Commit')),
      v.commits.map((c) => h('span', { class: 'dot', style: { left: x(c.at) }, title: `${c.hash} ${c.subject}\n${time(c.at)}` }))),
    (v.decisions || []).length > 0 && lane(h('div', { class: 'lane-name' }, h('strong', null, 'Quyết định')),
      v.decisions.map((d) => h('span', { class: 'dot fork', style: { left: x(d.CreatedAt) }, title: `${d.Title}: ${d.Choice}\n${time(d.CreatedAt)}` }))),
    (v.sessions || []).map((s) => {
      const a = s.session.Agent;
      const href = link('session', { ref: s.session.UID, n: s.from });
      return lane(
        h('a', { class: 'lane-name', href, title: s.session.Title }, h('div', { class: 'cut' }, short(s.session.Title || s.messages?.[0]?.Text || s.session.UID, 80)), agent(a)),
        h('a', { class: `span ${a}`, href, 'aria-label': `Mở phiên ${s.session.Title || s.session.UID}`, title: `${s.session.Title || s.session.UID}\n${time(s.first_at)} đến ${time(s.last_at)}\ntin ${s.from} đến ${s.to}`, style: { left: `min(${x(s.first_at)}, calc(100% - 6px))`, width: `${(Math.max(0, s.last_at - s.first_at) / width * 100).toFixed(3)}%` } }),
        (s.messages || []).filter((m) => m.N >= s.from).map((m) => h('a', { class: `dot ask ${a}`, href: link('session', { ref: s.session.UID, n: m.N }), 'aria-label': `Yêu cầu ${short(m.Text, 60)}`, title: `${clock(m.TS)} ${short(m.Text, 200)}`, style: { left: x(m.TS) } })));
    }));
}
