'use strict';
(() => {
 const links = [...document.querySelectorAll('.pack-list a')];
 const form = document.querySelector('#appearance');
 let sheet = document.querySelector('#pack-style');
 const theme = document.querySelector('#theme');
 let revision = 0;
 async function apply(name, mode, push = true, view = document.body.dataset.view) {
  if (!['overview', 'detail', 'workspace'].includes(view)) return;
  if (view === 'workspace' && name !== 'atlas') view = 'overview';
  const chosen = links.find(a => a.dataset.pack === name);
  if (!chosen || !['system', 'light', 'dark'].includes(mode)) return;
  const current = ++revision;
  // Load the new sheet before discarding the previous one. Input and focus stay.
  const next = document.createElement('link');
  next.rel = 'stylesheet';
  next.href = '/pack.css?' + new URLSearchParams({pack: name, theme: mode});
  await new Promise((resolve, reject) => {
   next.onload = resolve; next.onerror = reject;
   document.head.insertBefore(next, sheet.nextSibling);
  }).catch(() => { next.remove(); });
  if (current !== revision) { next.remove(); return; }
  if (!next.isConnected) { document.querySelector('#pack-status').textContent = 'Appearance could not load. Your current view is unchanged.'; return; }
  const previous = sheet;
  sheet = next; previous.remove(); next.id = 'pack-style';
  document.documentElement.toggleAttribute('data-brand-dark', mode !== 'light');
  document.body.dataset.theme = mode;
  for (const key of ['pack', 'material', 'navigation', 'texture', 'density']) document.body.dataset[key] = chosen.dataset[key];
  document.querySelector('#pack-name').textContent = chosen.dataset.title;
  document.querySelector('#pack-intent').textContent = chosen.dataset.intent;
  document.querySelector('#pack-status').textContent = '';
  document.querySelector('#pack-review-status').textContent = chosen.dataset.status;
  form.elements.pack.value = name; theme.value = mode;
  setView(view, false);
  for (const link of links) {
   if (link === chosen) link.setAttribute('aria-current', 'page'); else link.removeAttribute('aria-current');
   link.href = '/?' + new URLSearchParams({pack: link.dataset.pack, theme: mode, view: view === "workspace" && link.dataset.pack !== "atlas" ? "overview" : view});
  }
  if (push) history.pushState(null, '', '/?' + new URLSearchParams({pack: name, theme: mode, view}));
 }
 function setView(view, push = true) {
  if (!['overview', 'detail', 'workspace'].includes(view)) return;
  document.querySelectorAll('[popover]:popover-open').forEach(p => p.hidePopover());
  if (view === 'workspace' && document.body.dataset.pack !== 'atlas') return;
  document.body.dataset.view = view;
  form.elements.view.value = view;
  const name = document.body.dataset.pack, mode = theme.value;
  document.querySelectorAll('.screen-list a').forEach(a => {
   if (a.dataset.view === 'overview') a.textContent = name === 'atlas' ? 'Journal' : 'Overview';
   if (a.dataset.view === 'detail') a.textContent = name === 'helm' ? 'Activity' : name === 'atlas' ? 'Article' : 'Detail';
   if (a.dataset.view === view) a.setAttribute('aria-current','page'); else a.removeAttribute('aria-current');
   a.href = '/?' + new URLSearchParams({pack:name,theme:mode,view:a.dataset.view});
  });
  links.forEach(a => { a.href = '/?' + new URLSearchParams({pack:a.dataset.pack,theme:mode,view:view === "workspace" && a.dataset.pack !== "atlas" ? "overview" : view}); });
  document.querySelectorAll('.scene [data-screen]').forEach(a => {
   const pack = a.closest('.scene').dataset.language;
   a.href = '/?' + new URLSearchParams({pack,theme:mode,view:a.dataset.screen});
   if (a.matches('.instrument-tabs a,.sc-mast nav a,.harbour-shelf nav a,.cr-rail nav a')) {
    if (a.dataset.screen === view) a.setAttribute('aria-current','page');
    else a.removeAttribute('aria-current');
   }
  });
  if (push) history.pushState(null,'','/?'+new URLSearchParams({pack:name,theme:mode,view}));
 }
 document.querySelectorAll('[data-screen],.screen-list a').forEach(a => a.addEventListener('click', e => {
  if (e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  e.preventDefault(); setView(a.dataset.screen || a.dataset.view);
  if (a.dataset.screen) document.querySelector('#example').focus();
 }));
 links.forEach(link => link.addEventListener('click', e => {
  if (e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  e.preventDefault(); apply(link.dataset.pack, theme.value);
 }));
 form.addEventListener('submit', e => { e.preventDefault(); apply(form.elements.pack.value, theme.value); });
 theme.addEventListener('change', () => apply(form.elements.pack.value, theme.value));
 form.elements.pack.addEventListener('change', () => apply(form.elements.pack.value, theme.value));
 const catalogueRows = [...document.querySelectorAll('.atlas-catalogue tbody tr')];
 const catalogueSearch = document.querySelector('#atlas-search');
 const reviewOnly = document.querySelector('#atlas-review-only');
 function filterCatalogue() {
  const query = catalogueSearch.value.trim().toLocaleLowerCase();
  let visible = 0;
  for (const row of catalogueRows) {
   row.hidden = !row.querySelector('.atlas-entry-title').textContent.toLocaleLowerCase().includes(query);
   if (!row.hidden && (!reviewOnly.checked || row.dataset.review === 'needed')) visible++;
  }
  document.querySelector('#atlas-record-count').textContent = `${visible} ${visible === 1 ? 'record' : 'records'}`;
  document.querySelector('#atlas-no-results').hidden = visible !== 0;
 }
 catalogueSearch.addEventListener('input', filterCatalogue);
 reviewOnly.addEventListener('change', filterCatalogue);
 document.querySelector('#atlas-search-control').hidden = false;
 filterCatalogue();
 const inspectionChecks = [...document.querySelectorAll('.dock-checks input')];
 function updateInspectionCount() {
  const marked = inspectionChecks.filter(input => input.checked).length;
  document.querySelector('#dock-check-count').textContent = `${marked} of ${inspectionChecks.length} checks marked · boat remains held`;
 }
 inspectionChecks.forEach(input => input.addEventListener('change', updateInspectionCount));
 updateInspectionCount();
 document.querySelectorAll('[data-audit-scope]').forEach(link => link.addEventListener('click', e => {
  if (e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  const input = document.querySelector(`input[name="hm-audit-scope"][value="${link.dataset.auditScope}"]`);
  if (input) input.checked = true;
 }));
 window.addEventListener('popstate', () => {
  const q = new URLSearchParams(location.search); apply(q.get('pack') || 'sailcloth', q.get('theme') || 'system', false, q.get('view') || 'overview');
 });
})();
