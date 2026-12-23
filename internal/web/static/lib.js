const SVG = 'http://www.w3.org/2000/svg';

export function h(tag, props, ...kids) {
  const el = tag.startsWith('svg:') ? document.createElementNS(SVG, tag.slice(4)) : document.createElement(tag);
  for (const [k, v] of Object.entries(props || {})) {
    if (v === undefined || v === null || v === false) continue;
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'style') for (const [a, b] of Object.entries(v)) el.style.setProperty(a, b);
    else if (k === 'value' || k === 'checked' || k === 'disabled') el[k] = v;
    else el.setAttribute(k, v === true ? '' : v);
  }
  el.append(...kids.flat(9).filter((x) => x !== undefined && x !== null && x !== false && x !== ''));
  return el;
}

export async function api(path, params, signal) {
  const q = new URLSearchParams(Object.entries(params || {}).filter(([, v]) => v !== undefined && v !== null && v !== ''));
  let r;
  try {
    r = await fetch(`/api/${path}?${q}`, { signal });
  } catch (e) {
    if (e.name === 'AbortError') throw e;
    throw new Error('Không kết nối được. Lệnh kyuc web còn chạy không?');
  }
  const text = await r.text();
  let data;
  try { data = JSON.parse(text); } catch { throw new Error(text.trim() || `Lỗi ${r.status}`); }
  if (!r.ok) throw new Error(data.error || `Lỗi ${r.status}`);
  return data;
}

export function link(view, params) {
  const q = new URLSearchParams(Object.entries(params || {}).filter(([, v]) => v !== undefined && v !== null && v !== ''));
  return `#/${view}?${q}`;
}

const two = (n) => String(n).padStart(2, '0');
export const day = (ms) => { const d = new Date(ms); return `${two(d.getDate())}/${two(d.getMonth() + 1)}/${d.getFullYear()}`; };
export const clock = (ms) => { const d = new Date(ms); return `${two(d.getHours())}:${two(d.getMinutes())}`; };
export const time = (ms) => (ms ? `${day(ms)} ${clock(ms)}` : 'không rõ giờ');
export const num = (n) => Number(n || 0).toLocaleString('vi-VN');
export const short = (s, n) => { const t = (s || '').replace(/\s+/g, ' ').trim(); const r = [...t]; return r.length > n ? r.slice(0, n).join('') + '…' : t; };

export const agent = (name) => h('span', { class: `agent ${name}` }, name);
export const agentOf = (uid) => (uid || '').split(':')[0];

export function state(text, retry) {
  return h('div', { class: 'state', role: 'status' }, h('p', null, text), retry && h('button', { type: 'button', class: 'btn', onclick: retry }, 'Thử lại'));
}

function inline(s) {
  const out = [];
  const re = /`([^`]+)`|\*\*([^*]+)\*\*|\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)|(https?:\/\/[^\s<>)\]]+)/g;
  let at = 0;
  for (const m of s.matchAll(re)) {
    if (m.index > at) out.push(s.slice(at, m.index));
    if (m[1]) out.push(h('code', null, m[1]));
    else if (m[2]) out.push(h('strong', null, inline(m[2])));
    else out.push(h('a', { href: m[4] || m[5], target: '_blank', rel: 'noopener noreferrer' }, m[3] || m[5]));
    at = m.index + m[0].length;
  }
  if (at < s.length) out.push(s.slice(at));
  return out;
}

const cells = (l) => l.trim().replace(/^\||\|$/g, '').split('|').map((c) => inline(c.trim()));

export function markdown(text) {
  const lines = (text || '').split('\n');
  const out = [];
  let i = 0;
  const item = /^\s*(?:[-*+]|(\d+)[.)])\s+(.*)$/;
  while (i < lines.length) {
    const l = lines[i];
    if (!l.trim()) { i++; continue; }
    const fence = l.match(/^\s*(`{3,}|~{3,})/);
    if (fence) {
      const body = [];
      for (i++; i < lines.length && !lines[i].trim().startsWith(fence[1]); i++) body.push(lines[i]);
      i++;
      out.push(h('pre', null, h('code', null, body.join('\n'))));
      continue;
    }
    const head = l.match(/^#{1,6}\s+(.*)$/);
    if (head) { out.push(h('h3', null, inline(head[1]))); i++; continue; }
    if (l.includes('|') && /^\s*\|?\s*:?-{2,}/.test(lines[i + 1] || '')) {
      const rows = [];
      const top = cells(l);
      for (i += 2; i < lines.length && lines[i].includes('|'); i++) rows.push(cells(lines[i]));
      out.push(h('div', { class: 'scroll' }, h('table', null, h('thead', null, h('tr', null, top.map((c) => h('th', null, c)))), h('tbody', null, rows.map((r) => h('tr', null, r.map((c) => h('td', null, c))))))));
      continue;
    }
    const first = l.match(item);
    if (first) {
      const items = [];
      for (; i < lines.length && lines[i].trim(); i++) {
        const m = lines[i].match(item);
        if (m) items.push([m[2]]);
        else items[items.length - 1].push(lines[i].trim());
      }
      out.push(h(first[1] ? 'ol' : 'ul', first[1] ? { start: first[1] } : null, items.map((x) => h('li', null, inline(x.join(' '))))));
      continue;
    }
    const para = [];
    for (; i < lines.length && lines[i].trim() && !/^\s*(`{3,}|~{3,}|#{1,6}\s)/.test(lines[i]) && !(para.length && item.test(lines[i])); i++) {
      if (para.length) para.push(h('br'));
      para.push(...inline(lines[i]));
    }
    out.push(h('p', null, para));
  }
  return h('div', { class: 'md' }, out);
}
