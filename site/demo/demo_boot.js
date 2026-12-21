/* BIRTHSEED js/wasm Browser Demo Bootstrapper (10-year stateless adult showcase) */

const statusEl = document.getElementById('wasm-status-text');
const overlayEl = document.getElementById('wasm-loading');

function setStatus(msg, isError = false) {
  if (!statusEl) return;
  statusEl.textContent = msg;
  statusEl.classList.toggle('wasm-error', isError);
}

async function bootWasmDemo() {
  if (typeof Go !== 'function') {
    setStatus('Missing wasm_exec.js runtime. Build the WASM demo via GitHub Pages or packaging/itch/build_itch_html5.sh.', true);
    return;
  }
  const qp = new URLSearchParams(location.search);
  const reqPreset = (qp.get('preset') || 'age35').trim().toLowerCase();
  const reqLang = (qp.get('lang') || 'en').trim().toLowerCase();
  globalThis.birthseedWasmPreset = reqPreset;
  globalThis.birthseedWasmLang = reqLang === 'ru' ? 'ru' : 'en';

  const presetSel = document.getElementById('demo-preset-select');
  if (presetSel && ['age35', 'age25', 'age18', 'birth'].includes(reqPreset)) {
    presetSel.value = reqPreset;
  }

  const go = new Go();
  setStatus('Fetching & compiling birthseed.wasm (pure-Go simulation engine)…');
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

    setStatus('Initializing 186-country simulation kernel (Adult Showcase)…');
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

    setStatus('Launching Workstation UI…');
    await import('./js/main.js');
    if (overlayEl) overlayEl.classList.add('hidden');
  } catch (err) {
    setStatus(`WASM boot failed: ${err && err.message ? err.message : String(err)}`, true);
  }
}

bootWasmDemo();
