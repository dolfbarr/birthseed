/* SA-50: Synchronous pre-paint theme & Desktop Main Menu boot guard (zero flash on launch). */
(function initBootPrepaint(): void {
  if (typeof document === 'undefined' || !document.documentElement) return;
  const docEl = document.documentElement;
  const search = (typeof location !== 'undefined' && location.search) || '';
  const qp = new URLSearchParams(search);
  const reqTheme = qp.get('theme');
  let savedTheme = '';
  try {
    savedTheme = (typeof localStorage !== 'undefined' && localStorage.getItem('birthseed_webui_theme')) || '';
  } catch { /* ignore storage errors */ }
  const serverTheme = (docEl.getAttribute('data-theme') || '').trim();
  const rawTheme = reqTheme || savedTheme || serverTheme || 'auto';
  const prefersDark = typeof window !== 'undefined'
    && typeof window.matchMedia === 'function'
    && window.matchMedia('(prefers-color-scheme: dark)').matches;
  const resolved = rawTheme === 'auto' ? (prefersDark ? 'obsidian' : 'light') : rawTheme;
  docEl.setAttribute('data-theme', resolved);

  const reqTutorial = qp.get('tutorial') === '1';
  const reqTab = qp.get('tab');
  const isElectron = typeof window !== 'undefined' && Boolean(window.birthseedDesktop);
  const willOpenMainMenu = !reqTutorial && (
    qp.get('menu') === '1'
    || (isElectron && qp.get('autostart') !== '1' && !reqTab)
  );
  if (willOpenMainMenu) {
    docEl.setAttribute('data-boot-menu', '1');
  }
}());
