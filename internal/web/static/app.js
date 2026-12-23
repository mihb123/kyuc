import { h, api, link, state } from './lib.js';
import * as views from './views.js';

const TABS = [['overview', 'Tổng quan'], ['commits', 'Commit'], ['sessions', 'Phiên chat'], ['decisions', 'Quyết định']];
const KEY = 'kyuc:project';
const top = document.getElementById('top');
const main = document.getElementById('main');
let projects = [];
let running;

const remember = (v) => { try { localStorage.setItem(KEY, v); } catch { return; } };
const remembered = () => { try { return localStorage.getItem(KEY) || ''; } catch { return ''; } };

function where() {
  const [path, query = ''] = location.hash.replace(/^#\/?/, '').split('?');
  const params = new URLSearchParams(query);
  const known = (p) => projects.some((x) => x.uid === p);
  const name = Object.hasOwn(views, path) ? path : 'overview';
  let project = params.has('p') ? params.get('p') : remembered();
  if (!known(project)) project = '';
  return { name, params, project };
}

function header({ name, params, project }) {
  const same = projects.reduce((m, p) => m.set(p.name, (m.get(p.name) || 0) + 1), new Map());
  const pick = h('select', { 'aria-label': 'Dự án', onchange: () => {
    remember(pick.value);
    const to = name === 'session' ? 'overview' : name === 'range' ? 'commits' : name;
    const next = link(to, { q: params.get('q') });
    if (location.hash === next) show(); else location.hash = next;
  } }, h('option', { value: '' }, 'Mọi dự án'), projects.map((p) => h('option', { value: p.uid }, same.get(p.name) > 1 ? `${p.name} (${p.paths[0]})` : p.name)));
  pick.value = project;
  const box = h('input', { type: 'search', value: params.get('q') || '', placeholder: 'Tìm trong lịch sử', 'aria-label': 'Tìm trong lịch sử', enterkeyhint: 'search' });
  const tab = { range: 'commits', session: 'sessions' }[name] || name;
  top.replaceChildren(
    h('a', { class: 'brand', href: link('overview') }, h('img', { src: 'icon.svg', alt: '' }), 'kyuc'), pick,
    h('nav', { 'aria-label': 'Trang' }, TABS.map(([v, t]) => h('a', { href: link(v), 'aria-current': v === tab ? 'page' : null }, t))),
    h('form', { role: 'search', onsubmit: (e) => { e.preventDefault(); if (box.value.trim()) location.hash = link('search', { q: box.value.trim() }); } }, box));
}

async function show() {
  running?.abort();
  const job = (running = new AbortController());
  const at = where();
  if (at.params.has('p')) remember(at.project);
  header(at);
  main.setAttribute('aria-busy', 'true');
  const wait = setTimeout(() => main.replaceChildren(state('Đang tải…')), 150);
  const later = [];
  try {
    const ctx = { ...at, name: projects.find((p) => p.uid === at.project)?.name || '', signal: job.signal, after: (fn) => later.push(fn) };
    const out = await views[at.name](ctx);
    if (job.signal.aborted) return;
    main.replaceChildren(...out.filter(Boolean));
    window.scrollTo(0, 0);
    later.forEach((fn) => fn());
  } catch (e) {
    if (job.signal.aborted) return;
    main.replaceChildren(state(e.message, show));
  } finally {
    clearTimeout(wait);
    if (!job.signal.aborted) main.removeAttribute('aria-busy');
  }
}

async function start() {
  try {
    projects = await api('projects');
  } catch (e) {
    main.replaceChildren(state(e.message, start));
    return;
  }
  window.addEventListener('hashchange', show);
  show();
}

start();
