/* Birthseed v4.8.1 js/wasm Browser Demo Bootstrapper (10-year stateless adult showcase) */

const statusEl = document.getElementById('wasm-status-text');
const overlayEl = document.getElementById('wasm-loading');

function setStatus(msg, isError = false) {
  if (!statusEl) return;
  statusEl.textContent = msg;
  statusEl.classList.toggle('text-negative', isError);
  statusEl.classList.toggle('text-positive', !isError);
}

function wirePresetSelect(currentLang) {
  const presetSel = document.getElementById('demo-preset-select');
  if (!presetSel) return;
  presetSel.addEventListener('change', () => {
    const next = new URL(location.href);
    next.searchParams.set('preset', presetSel.value);
    if (currentLang === 'ru') next.searchParams.set('lang', 'ru');
    else next.searchParams.delete('lang');
    globalThis.birthseedWasmPreset = presetSel.value;
    if (typeof history !== 'undefined' && typeof history.replaceState === 'function') {
      history.replaceState(null, '', next.toString());
    }
  });
}

async function bootWasmDemo() {
  const qp = new URLSearchParams(location.search);
  const reqPreset = (qp.get('preset') || 'age35').trim().toLowerCase();
  let savedLang = 'en';
  try {
    const stored = localStorage.getItem('birthseed_lang');
    if (stored === 'en' || stored === 'ru') savedLang = stored;
  } catch { /* ignore storage errors */ }
  const reqLang = (qp.get('lang') || savedLang || 'en').trim().toLowerCase();
  const normLang = reqLang === 'ru' ? 'ru' : 'en';

  globalThis.birthseedWasmPreset = reqPreset;
  globalThis.birthseedWasmLang = normLang;

  const presetSel = document.getElementById('demo-preset-select');
  if (presetSel && ['age35', 'age25', 'age18', 'birth'].includes(reqPreset)) {
    presetSel.value = reqPreset;
  }
  wirePresetSelect(normLang);

  if (typeof Go !== 'function') {
    setStatus('Missing wasm_exec.js runtime. Build the WASM demo via GitHub Pages or packaging/itch/build_itch_html5.sh.', true);
    return;
  }

  const go = new Go();
  setStatus('Fetching and compiling birthseed.wasm v4.8.1…');
  try {
    let inst;
    if (typeof WebAssembly.instantiateStreaming === 'function') {
      try {
        const res = await fetch('./birthseed.wasm');
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const obj = await WebAssembly.instantiateStreaming(res, go.importObject);
        inst = obj.instance;
      } catch {
        const res = await fetch('./birthseed.wasm');
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const buf = await res.arrayBuffer();
        const obj = await WebAssembly.instantiate(buf, go.importObject);
        inst = obj.instance;
      }
    } else {
      const res = await fetch('./birthseed.wasm');
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const buf = await res.arrayBuffer();
      const obj = await WebAssembly.instantiate(buf, go.importObject);
      inst = obj.instance;
    }

    setStatus('Initializing 186-country simulation kernel · Adult Showcase…');
    go.run(inst);

    const deadline = Date.now() + 15000;
    while (!globalThis.birthseedWasmReady && !globalThis.birthseedWasmError && Date.now() < deadline) {
      await new Promise((r) => setTimeout(r, 30));
    }
    if (globalThis.birthseedWasmError) {
      throw new Error(globalThis.birthseedWasmError);
    }
    if (!globalThis.birthseedWasmReady) {
      throw new Error('WASM runtime timed out before exposing birthseedWasmRPC');
    }

    setStatus('Launching Birthseed v4.8.1 Workstation…');
    await import('./js/main.js');
    if (overlayEl) overlayEl.classList.add('hidden');
  } catch (err) {
    setStatus(`WASM boot failed: ${err && err.message ? err.message : String(err)}`, true);
  }
}

bootWasmDemo();
