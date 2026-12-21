/* WebSocket / HTTP JSON-RPC 2.0 transport with backoff reconnect and pending-promise cleanup */

import { state, $ } from './state.js';
import { nextReconnectDelay } from './format.js';

let pushHandler = null;

export function setPushHandler(fn) {
  pushHandler = fn;
}

export function rejectPendingRPCs(reason, pendingMap = state.pending) {
  for (const [id, entry] of pendingMap.entries()) {
    clearTimeout(entry.timer);
    entry.reject(new Error(reason));
    pendingMap.delete(id);
  }
}

export async function rpc(method, params = {}) {
  if (state.ws && state.wsReady && state.ws.readyState === WebSocket.OPEN) {
    return new Promise((resolve, reject) => {
      const id = state.nextRpcId++;
      const timer = setTimeout(() => {
        state.pending.delete(id);
        reject(new Error(`RPC timeout: ${method}`));
      }, 15000);
      state.pending.set(id, { resolve, reject, timer });
      state.ws.send(JSON.stringify({ jsonrpc: '2.0', id, method, params }));
    });
  }
  const id = state.nextRpcId++;
  const res = await fetch('/rpc', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ jsonrpc: '2.0', id, method, params }),
  });
  const body = await res.json();
  if (body.error) {
    throw new Error(`${body.error.message} (${body.error.code})`);
  }
  return body.result;
}

export function connectWS() {
  clearTimeout(state.wsReconnectTimer);
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
  const ws = new WebSocket(`${proto}//${location.host}/ws`, ['birthseed-v1']);
  state.ws = ws;
  ws.addEventListener('open', () => {
    state.wsReady = true;
    state.wsReconnectDelay = 1000;
    const el = $('ws-status');
    if (el) {
      el.textContent = 'WS: LIVE';
      el.className = 'pill pos';
    }
  });
  ws.addEventListener('close', () => {
    state.wsReady = false;
    rejectPendingRPCs('WebSocket disconnected');
    const el = $('ws-status');
    if (el) {
      el.textContent = 'HTTP FALLBACK';
      el.className = 'pill warn';
    }
    const delay = state.wsReconnectDelay;
    state.wsReconnectDelay = nextReconnectDelay(state.wsReconnectDelay, 30000);
    state.wsReconnectTimer = setTimeout(() => connectWS(), delay);
  });
  ws.addEventListener('error', () => {
    state.wsReady = false;
  });
  ws.addEventListener('message', (ev) => {
    let frame;
    try {
      frame = JSON.parse(ev.data);
    } catch {
      return;
    }
    if (frame.id !== undefined && state.pending.has(frame.id)) {
      const { resolve, reject, timer } = state.pending.get(frame.id);
      clearTimeout(timer);
      state.pending.delete(frame.id);
      if (frame.error) {
        reject(new Error(`${frame.error.message} (${frame.error.code})`));
      } else {
        resolve(frame.result);
      }
      return;
    }
    if (frame.method === 'sim.tick_delta' && frame.params && pushHandler) {
      pushHandler(frame.params);
    }
  });
}
