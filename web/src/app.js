import { marked } from 'marked';
import DOMPurify from 'dompurify';
import hljs from 'highlight.js/lib/common';
import { render as renderDiagram } from 'pele';
import './style.css';

const $ = selector => document.querySelector(selector);
let graph;
let entities = new Map();
let files = new Map();
let byId = new Map();
let selectedKey = null;
let navigationVersion = 0;
let searchVersion = 0;
const documents = new Map();
let diagramNumber = 0;

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}
function badge(type) { return element('span', `type-badge ${type}`, ({ concept: 'Co', capability: 'C', requirement: 'R', assumption: 'A', decision: 'D' })[type] || 'F'); }
function plural(number, word) { return `${number} ${word}${number === 1 ? '' : 's'}`; }
function name(key) { const item = entities.get(key) || files.get(key); return key === graph.entry_point ? 'Introduction' : item?.title || item?.name || 'Unresolved reference'; }
function routeFor(key, section = '') {
  if (key === graph.entry_point) return section ? `#section=${encodeURIComponent(section)}` : '#';
  const item = entities.get(key);
  const params = new URLSearchParams();
  if (item && byId.get(item.id)?.length === 1) params.set('id', item.id);
  else params.set('key', key);
  if (section) params.set('section', section);
  return `#${params}`;
}
function linkTo(key, className, text) {
  const anchor = element('a', className, text ?? name(key));
  anchor.href = routeFor(key);
  return anchor;
}
async function api(path, parameters = {}) {
  const response = await fetch(`${path}?${new URLSearchParams(parameters)}`);
  const result = await response.json();
  if (!response.ok) throw new Error(result.error || `Request failed (${response.status})`);
  return result;
}
function notice(message) { $('#notice').hidden = !message; $('#notice').textContent = message || ''; }
function setBreadcrumb(items) {
  const nav = $('#breadcrumbs'); nav.replaceChildren();
  const home = element('a', '', 'Specification'); home.href = '#'; nav.append(home);
  for (const item of items) nav.append(element('span', 'breadcrumb-separator', '/'), element('span', '', item));
}
function closeNavigation() {
  $('#sidebar').classList.remove('mobile-open');
  $('#menu').setAttribute('aria-expanded', 'false');
  $('#nav-backdrop').hidden = true;
}

async function load(refresh = false) {
  $('#refresh').disabled = true;
  try {
    const updated = await api('/api/graph', { refresh });
    ++navigationVersion; ++searchVersion;
    graph = updated;
    $('#introduction-link').hidden = !graph.entry_point;
    entities = new Map(graph.entities.map(entity => [entity.key, entity]));
    files = new Map(graph.files.map(file => [file.key, file]));
    byId = new Map();
    for (const entity of graph.entities) {
      const group = byId.get(entity.id) || []; group.push(entity.key); byId.set(entity.id, group);
    }
    documents.clear();
    selectedKey = null;
    const rootParts = graph.root.split(/[\\/]/).filter(Boolean);
    const project = rootParts.at(-1) === 'specs' ? rootParts.at(-2) : rootParts.at(-1);
    $('#project-name').textContent = project || 'Specification';
    $('#project-name').title = graph.root;
    $('#findings-link').textContent = `Structural findings${graph.findings.length ? ` · ${graph.findings.length}` : ''}`;
    $('#findings-link').classList.toggle('has-findings', graph.findings.length > 0);
    notice(graph.complete ? '' : 'This specification has structural findings. Available documents remain readable.');
    $('#search').value = '';
    drawNavigation();
    await route();
  } catch (error) {
    notice(error.message);
    if (!graph) $('#main').replaceChildren(element('div', 'empty-state', 'The specification could not be opened.'));
  } finally { $('#refresh').disabled = false; }
}

function hierarchyChildren(key) {
  return graph.edges.filter(edge => edge.target_key === key && edge.resolution === 'resolved' && ['part_of', 'refines'].includes(edge.relation))
    .map(edge => edge.source_key).sort((a, b) => name(a).localeCompare(name(b)));
}
function treeNode(key, ancestors = new Set()) {
  const entity = entities.get(key);
  const row = element('div', 'tree-node'); row.dataset.key = key;
  const repeated = ancestors.has(key);
  const children = repeated ? [] : hierarchyChildren(key);
  const line = element('div', 'tree-line');
  const toggle = element('button', 'tree-toggle', children.length ? '›' : repeated ? '↩' : '');
  toggle.disabled = !children.length;
  if (children.length) {
    toggle.setAttribute('aria-label', `Expand ${entity.title}`);
    toggle.setAttribute('aria-expanded', 'false');
    toggle.addEventListener('click', () => {
      const expanded = toggle.getAttribute('aria-expanded') === 'true';
      toggle.setAttribute('aria-expanded', String(!expanded));
      toggle.setAttribute('aria-label', `${expanded ? 'Expand' : 'Collapse'} ${entity.title}`);
      row.classList.toggle('expanded', !expanded);
      if (!expanded && !row.querySelector(':scope > .tree-children')) {
        const list = element('div', 'tree-children');
        const path = new Set(ancestors); path.add(key);
        for (const child of children) list.append(treeNode(child, path));
        row.append(list);
      }
    });
  }
  const anchor = linkTo(key, 'tree-link'); anchor.title = `${entity.id} · ${entity.path}`;
  anchor.prepend(badge(entity.type));
  line.append(toggle, anchor);
  if (entity.promoted) line.append(element('span', 'warning-dot', '!'));
  row.append(line);
  return row;
}
function drawNavigation(matches = null) {
  const nav = $('#navigation'); nav.replaceChildren();
  if (matches) {
    nav.append(element('div', 'nav-heading', `${matches.length} matching specifications`));
    if (!matches.length) nav.append(element('p', 'nav-empty', 'No specifications match this search.'));
    for (const key of matches) {
      const entity = entities.get(key); if (!entity) continue;
      const anchor = linkTo(key, 'search-result'); anchor.prepend(badge(entity.type));
      anchor.append(element('small', '', entity.id)); nav.append(anchor);
    }
  } else {
    for (const section of graph.sections) {
      const group = element('section', 'nav-section');
      const title = element('h2', 'nav-heading', section.title); title.append(element('span', '', section.roots.length));
      group.append(title);
      for (const key of section.roots) group.append(treeNode(key));
      if (!section.roots.length) group.append(element('p', 'nav-empty', 'No hierarchy roots'));
      nav.append(group);
    }
    const supporting = graph.files.filter(file => !file.entry_point);
    if (supporting.length) {
      const group = element('section', 'nav-section');
      const title = element('h2', 'nav-heading', 'Files & contracts'); title.append(element('span', '', supporting.length)); group.append(title);
      for (const file of supporting.sort((a, b) => a.path.localeCompare(b.path))) {
        const anchor = linkTo(file.key, 'file-link', file.name); anchor.title = file.path;
        anchor.prepend(element('span', 'file-symbol', '{}')); group.append(anchor);
      }
      nav.append(group);
    }
  }
  markSelection();
}
function markSelection() {
  revealSelection();
  for (const anchor of document.querySelectorAll('#navigation a, #reading-views a')) {
    const active = selectedKey ? anchor.getAttribute('href') === routeFor(selectedKey)
      : anchor.getAttribute('href') === '#view=graph' && new URLSearchParams(location.hash.slice(1)).get('view') !== 'findings';
    anchor.classList.toggle('selected', active);
    if (active) anchor.setAttribute('aria-current', 'page'); else anchor.removeAttribute('aria-current');
  }
}
function revealSelection() {
  if (!entities.has(selectedKey) || $('#navigation .search-result')) return;
  const roots = new Set(graph.sections.flatMap(section => section.roots));
  const next = new Map([[selectedKey, null]]);
  const pending = [selectedKey]; let root;
  for (let cursor = 0; cursor < pending.length; cursor++) {
    const key = pending[cursor];
    if (roots.has(key)) { root = key; break; }
    for (const edge of graph.edges) {
      if (edge.source_key !== key || !edge.target_key || !['part_of', 'refines'].includes(edge.relation) || next.has(edge.target_key)) continue;
      next.set(edge.target_key, key); pending.push(edge.target_key);
    }
  }
  let row = [...$('#navigation').querySelectorAll('.nav-section > .tree-node')].find(row => row.dataset.key === root);
  for (let child = next.get(root); row && child; child = next.get(child)) {
    const toggle = row.querySelector(':scope > .tree-line > .tree-toggle');
    if (toggle.getAttribute('aria-expanded') === 'false') toggle.click();
    row = [...row.querySelector(':scope > .tree-children').children].find(row => row.dataset.key === child);
  }
}

function pageHeader(title, description, eyebrow = '') {
  const header = element('header', 'page-header');
  if (eyebrow) header.append(element('div', 'eyebrow', eyebrow));
  header.append(element('h1', '', title));
  if (description) header.append(element('p', 'page-description', description));
  return header;
}
function overview() {
  selectedKey = null; setBreadcrumb([]); document.title = 'Intent · Specification';
  const page = element('div', 'overview');
  page.append(pageHeader('Specification overview', 'Explore what the application does, the rules it follows, and the assumptions it relies on.', 'The intent of the software'));
  const metrics = element('div', 'metrics');
  for (const [number, label] of [[graph.entities.length, 'specifications'], [graph.edges.length, 'relationships'], [graph.files.filter(file => !file.entry_point).length, 'supporting files']]) {
    const metric = element('div', 'metric'); metric.append(element('strong', '', number), element('span', '', label)); metrics.append(metric);
  }
  page.append(metrics);
  for (const section of graph.sections) {
    const group = element('section', 'overview-section');
    group.append(element('h2', '', section.title));
    const cards = element('div', 'root-cards');
    for (const key of section.roots) {
      const entity = entities.get(key);
      const card = linkTo(key, 'root-card', '');
      card.append(badge(entity.type), element('strong', '', entity.title), element('small', '', entity.id), element('span', 'card-arrow', '↗'));
      cards.append(card);
    }
    if (!section.roots.length) cards.append(element('p', 'muted', 'No hierarchy roots in this section.'));
    group.append(cards); page.append(group);
  }
  const note = element('p', 'overview-note', 'The tree follows capability composition and requirement refinement. Other relationships are available on each specification page.'); page.append(note);
  $('#main').replaceChildren(page); markSelection();
}

async function route() {
  if (!graph) return;
  const version = ++navigationVersion;
  const params = new URLSearchParams(location.hash.slice(1));
  closeNavigation();
  if (params.get('view') === 'findings') { findings(); return; }
  if (params.get('view') === 'graph') { overview(); return; }
  let key = params.get('key');
  if (params.has('id')) {
    const keys = byId.get(params.get('id')) || [];
    if (keys.length === 1) key = keys[0];
    else if (keys.length > 1) { showAmbiguity(params.get('id'), keys); return; }
    else { showError('Specification not found', `No entity has ID ${params.get('id')}.`); return; }
  }
  if (!key) key = graph.entry_point;
  if (!key) { overview(); return; }
  if (key === selectedKey && $('#article')) { scrollToSection(params.get('section')); return; }
  try {
    let document = documents.get(key);
    if (!document) {
      document = await api('/api/document', { key });
      if (version !== navigationVersion) return;
      documents.set(key, document);
    }
    if (version !== navigationVersion) return;
    selectedKey = key;
    await showDocument(document);
    if (version !== navigationVersion) return;
    scrollToSection(params.get('section'));
    markSelection();
  } catch (error) { if (version === navigationVersion) showError('Unable to read document', error.message); }
}
function scrollToSection(section) {
  if (section) document.getElementById(section)?.scrollIntoView({ block: 'start' });
  else window.scrollTo({ top: 0 });
}
function showError(title, message) { selectedKey = null; setBreadcrumb([]); $('#main').replaceChildren(pageHeader(title, message)); }
function showAmbiguity(id, keys) {
  selectedKey = null; setBreadcrumb(['Ambiguous ID']);
  const page = element('div', 'overview'); page.append(pageHeader('Choose a definition', `${id} is defined in multiple files. These instances remain separate.`));
  for (const key of keys) { const card = linkTo(key, 'ambiguity-card', entities.get(key).path); card.href = `#key=${encodeURIComponent(key)}`; page.append(card); }
  $('#main').replaceChildren(page);
}

async function showDocument(item) {
  const isEntity = item.kind === 'entity';
  const isEntry = item.entry_point === true;
  const typeLabel = isEntry ? 'Introduction' : isEntity ? `${item.type[0].toUpperCase()}${item.type.slice(1)}` : item.schema ? 'JSON Schema' : 'Supporting file';
  setBreadcrumb(isEntry ? [] : [isEntity ? `${typeLabel}s` : 'Files & contracts', item.title || item.name]);
  document.title = `${item.title || item.name} · Intent`;
  const layout = element('div', 'document-layout');
  const page = element('div', 'document-page');
  const header = pageHeader(isEntry ? 'Introduction' : item.title || item.name, '', typeLabel);
  const metadata = element('div', 'document-meta');
  if (item.id) metadata.append(element('code', '', item.id));
  metadata.append(element('span', 'file-path', item.path)); header.append(metadata);
  page.append(header);
  const article = element('article', 'prose'); article.id = 'article';
  page.append(article);
  const aside = element('aside', 'context-panel'); aside.setAttribute('aria-label', 'Document context');
  layout.append(page, aside); $('#main').replaceChildren(layout);
  if (item.body === null) article.append(element('p', 'inline-error', 'The body is unavailable. See structural findings for the read error.'));
  else if (isEntity || item.language === 'markdown') {
    const body = item.body || '';
    if (!body.trim()) article.append(element('p', 'muted', 'This document has no body content.'));
    else article.innerHTML = DOMPurify.sanitize(marked.parse(body), { USE_PROFILES: { html: true }, FORBID_TAGS: ['style', 'form', 'input', 'button'], FORBID_ATTR: ['style', 'srcset'] });
    assignHeadings(article);
    await enhanceMarkdown(article, item, page);
    // Move a redundant title only after assigning anchors from the complete
    // document, preserving validated fragments and duplicate-heading numbering.
    if (article.firstElementChild?.tagName === 'H1'
      && (isEntry || article.firstElementChild.textContent.trim() === item.title)) {
      const title = article.firstElementChild;
      if (isEntry) document.title = `${title.textContent} · Intent`;
      header.querySelector('h1').replaceWith(title);
    }
  } else if (item.language === 'image') {
    const image = element('img', 'document-image'); image.alt = item.name; image.src = `/api/content?${new URLSearchParams({ key: item.key })}`; article.append(image);
  } else article.append(codeBlock(item.body || '', item.language));
  if (selectedKey !== item.key) return;
  const headings = [...article.querySelectorAll('h1, h2, h3')];
  if (headings.length) {
    const toc = element('nav', 'toc'); toc.setAttribute('aria-label', 'On this page'); toc.append(element('h2', 'context-heading', 'On this page'));
    for (const heading of headings) { const anchor = element('a', `toc-level-${heading.tagName}`, heading.textContent); anchor.href = routeFor(item.key, heading.id); toc.append(anchor); }
    aside.append(toc);
  }
  drawRelationships(aside, item.key);
  if (isEntity || item.language === 'markdown') {
    const source = element('details', 'source-view'); source.append(element('summary', '', 'View Markdown source'), codeBlock(item.body || '', 'markdown')); page.append(source);
  }
}

function assignHeadings(article) {
  const used = new Set();
  for (const heading of article.querySelectorAll('h1, h2, h3, h4, h5, h6')) {
    const base = heading.textContent.toLowerCase().replace(/[^\p{Alphabetic}\p{N}_\-\p{White_Space}]/gu, '').replace(/\p{White_Space}/gu, '-');
    let slug = base; let suffix = 0;
    while (used.has(slug)) slug = `${base}-${++suffix}`;
    used.add(slug); heading.id = slug;
  }
}
function codeBlock(source, language = 'plaintext') {
  const box = element('div', 'code-block'); const toolbar = element('div', 'code-toolbar');
  toolbar.append(element('span', '', language.toUpperCase()));
  const copy = element('button', 'copy-code', 'Copy'); copy.type = 'button';
  copy.addEventListener('click', async () => { try { await navigator.clipboard.writeText(source); copy.textContent = 'Copied'; setTimeout(() => { copy.textContent = 'Copy'; }, 1500); } catch { copy.textContent = 'Select text to copy'; } });
  toolbar.append(copy);
  const pre = element('pre'); const code = element('code', 'hljs');
  const normalized = language.replace(/-schema$/, '');
  if (hljs.getLanguage(normalized)) code.innerHTML = hljs.highlight(source, { language: normalized }).value;
  else code.textContent = source;
  pre.append(code); box.append(toolbar, pre); return box;
}
async function enhanceMarkdown(article, item, page) {
  for (const code of [...article.querySelectorAll('pre > code')]) {
    const language = [...code.classList].find(name => name.startsWith('language-'))?.slice(9) || 'plaintext';
    const source = code.textContent;
    if (language === 'mermaid') {
      const box = element('figure', 'diagram');
      const image = element('div', 'diagram-image'); box.append(image);
      const details = element('details', 'diagram-source'); details.append(element('summary', '', 'Diagram source'), codeBlock(source, 'plaintext'));
      try {
        const { svg } = renderDiagram(source, { idPrefix: `intent-diagram-${++diagramNumber}`, maxWidth: article.clientWidth || 760, fontSize: 14, links: false, images: false });
        image.innerHTML = DOMPurify.sanitize(svg, { USE_PROFILES: { svg: true, svgFilters: true } });
      } catch (error) {
        box.classList.add('diagram-error'); image.append(element('p', 'inline-error', `Diagram could not be rendered: ${error.message}`)); details.open = true;
      }
      box.append(details); code.parentElement.replaceWith(box);
    } else code.parentElement.replaceWith(codeBlock(source, language));
  }
  // Include headings moved into the page header as well as body links.
  page.addEventListener('click', async event => {
    const anchor = event.target.closest('a[href]'); if (!anchor || !page.contains(anchor)) return;
    const destination = anchor.getAttribute('href');
    if (/^[a-z][a-z\d+.-]*:/i.test(destination) || destination.startsWith('//')) return;
    event.preventDefault();
    const version = navigationVersion;
    try {
      const link = await api('/api/link', { source: item.key, destination });
      if (version === navigationVersion) location.hash = routeFor(link.key, link.fragment);
    } catch (error) { notice(error.message); }
  });
  for (const anchor of article.querySelectorAll('a[href]')) {
    if (/^(https?:)?\/\//i.test(anchor.getAttribute('href'))) { anchor.target = '_blank'; anchor.rel = 'noopener noreferrer'; }
  }
  await Promise.all([...article.querySelectorAll('img')].map(async image => {
    const source = image.getAttribute('src'); image.removeAttribute('src');
    if (!source || /^[a-z][a-z\d+.-]*:/i.test(source) || source.startsWith('//')) return;
    try { const link = await api('/api/link', { source: item.key, destination: source }); image.src = `/api/content?${new URLSearchParams({ key: link.key })}`; }
    catch { image.alt = `${image.alt || 'Image'} (unavailable)`; }
  }));
}

const relationLabels = {
  'part_of:in': 'Parts', 'part_of:out': 'Part of', 'specifies:in': 'Requirements', 'specifies:out': 'Applies to',
  'refines:in': 'Refinements', 'refines:out': 'Refines', 'assumes:out': 'Assumptions', 'assumes:in': 'Relied on by',
  'addresses:out': 'Addresses', 'addresses:in': 'Decisions',
  'reference:out': 'References', 'reference:in': 'Mentioned by',
};
function drawRelationships(aside, key) {
  const groups = new Map();
  for (const edge of graph.edges) {
    const outgoing = edge.source_key === key;
    const incoming = edge.target_key === key || (!entities.has(key) && edge.file_key === key);
    if (!outgoing && !incoming) continue;
    const direction = outgoing ? 'out' : 'in';
    const label = relationLabels[`${edge.relation}:${direction}`] || edge.relation;
    const group = groups.get(label) || [];
    const target = outgoing ? edge.target_key || edge.file_key : edge.source_key;
    const identity = target || edge.target || edge.target_path || edge.destination;
    if (!group.some(item => item.identity === identity && item.edge.resolution === edge.resolution)) group.push({ target, identity, edge, outgoing });
    groups.set(label, group);
  }
  for (const [title, connections] of groups) {
    const group = element('section', 'connections'); group.append(element('h2', 'context-heading', title));
    for (const { target, edge, outgoing } of connections) {
      const label = target ? name(target) : outgoing ? edge.target || edge.target_path || edge.destination : edge.source;
      const card = target ? linkTo(target, 'connection', '') : element('div', 'connection unresolved');
      card.append(element('span', 'connection-label', label));
      card.title = `${edge.location.path}:${edge.location.line}`;
      if (target && entities.has(target)) card.prepend(badge(entities.get(target).type));
      if (!['resolved', 'file'].includes(edge.resolution)) card.append(element('small', 'connection-warning', edge.resolution));
      group.append(card);
    }
    aside.append(group);
  }
}
function findings() {
  ++navigationVersion; selectedKey = null; setBreadcrumb(['Structural findings']);
  const page = element('div', 'findings-page');
  page.append(pageHeader('Structural findings', 'These checks cover graph structure and local links. Prose consistency and contract meta-validation are separate.', `${graph.findings.length} findings`));
  if (!graph.findings.length) page.append(element('div', 'success-panel', 'No structural findings.'));
  for (const finding of graph.findings) {
    const card = element('section', 'finding');
    card.append(element('span', 'finding-code', finding.code), element('h2', '', finding.message));
    const document = [...graph.entities, ...graph.files].find(entity => entity.path === finding.location.path);
    const location = `${finding.location.path}:${finding.location.line}:${finding.location.column}`;
    card.append(document ? linkTo(document.key, 'finding-location', location) : element('code', 'finding-location', location));
    if (finding.related?.length) card.append(element('p', 'muted', `Related: ${finding.related.join(', ')}`));
    page.append(card);
  }
  $('#main').replaceChildren(page); markSelection();
}

$('#refresh').addEventListener('click', () => load(true));
$('#menu').addEventListener('click', () => { const open = $('#sidebar').classList.toggle('mobile-open'); $('#menu').setAttribute('aria-expanded', String(open)); $('#nav-backdrop').hidden = !open; });
$('#nav-backdrop').addEventListener('click', closeNavigation);
$('#sidebar').addEventListener('click', event => { if (event.target.closest('a[href]')) closeNavigation(); });
$('#search').addEventListener('input', async event => {
  const version = ++searchVersion; const q = event.target.value.trim();
  if (!q) { drawNavigation(); return; }
  try { const result = await api('/api/search', { q }); if (version === searchVersion) drawNavigation(result.keys); }
  catch (error) { if (version === searchVersion) notice(error.message); }
});
window.addEventListener('hashchange', route);
document.addEventListener('keydown', event => {
  if (event.key === '/' && !['INPUT', 'TEXTAREA'].includes(document.activeElement.tagName)) { event.preventDefault(); $('#search').focus(); }
  if (event.key === 'Escape') { closeNavigation(); $('#search').blur(); }
});
await load();
