/* WebSocket / HTTP / in-browser js/wasm JSON-RPC 2.0 transport with structured error codes & backoff reconnect */

import { state } from './state.js';
import { nextReconnectDelay } from './format.js';

let pushHandler = null;
let reconnectHandler = null;
let hasEverOpenedWS = false;

export function setPushHandler(fn) {
  pushHandler = fn;
}

export function setReconnectHandler(fn) {
  reconnectHandler = fn;
}

export function isWasmMode() {
  return typeof globalThis !== 'undefined' && typeof globalThis.birthseedWasmRPC === 'function';
}

export function makeRPCError(errObj) {
  const rawMsg = (errObj && errObj.message) || 'RPC error';
  const err = new Error(rawMsg);
  err.rawMessage = rawMsg;
  err.code = errObj ? errObj.code : 0;
  err.data = errObj ? errObj.data : undefined;
  return err;
}

export function rejectPendingRPCs(reason, pendingMap = state.pending) {
  for (const [id, entry] of pendingMap.entries()) {
    clearTimeout(entry.timer);
    entry.reject(new Error(reason));
    pendingMap.delete(id);
  }
}

function desktopAuthToken() {
  if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.authToken === 'string') {
    return window.birthseedDesktop.authToken.trim();
  }
  return '';
}

export async function rpc(method, params = {}) {
  if (isWasmMode()) {
    const id = state.nextRpcId++;
    const raw = globalThis.birthseedWasmRPC(JSON.stringify({ jsonrpc: '2.0', id, method, params }));
    const body = JSON.parse(raw);
    if (body.error) {
      throw makeRPCError(body.error);
    }
    return body.result;
  }
  if (state.ws && state.wsReady && state.ws.readyState === WebSocket.OPEN) {
    return new Promise((resolve, reject) => {
      const id = state.nextRpcId++;
      const timer = setTimeout(() => {
        state.pending.delete(id);
        reject(makeRPCError({ code: -32098, message: `RPC timeout: ${method}` }));
      }, 15000);
      state.pending.set(id, { resolve, reject, timer });
      state.ws.send(JSON.stringify({ jsonrpc: '2.0', id, method, params }));
    });
  }
  const id = state.nextRpcId++;
  const headers = { 'Content-Type': 'application/json' };
  const token = desktopAuthToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch('/rpc', {
    method: 'POST',
    headers,
    body: JSON.stringify({ jsonrpc: '2.0', id, method, params }),
  });
  let body = null;
  try {
    body = await res.json();
  } catch {
    body = null;
  }
  if (res.ok === false) {
    if (body && body.error) {
      throw makeRPCError(body.error);
    }
    throw makeRPCError({ code: -32099, message: `HTTP ${res.status || 500}` });
  }
  if (!body || typeof body !== 'object') {
    throw makeRPCError({ code: -32099, message: 'HTTP 502' });
  }
  if (body.error) {
    throw makeRPCError(body.error);
  }
  return body.result;
}

export function connectWS() {
  if (isWasmMode()) {
    state.wsReady = false;
    return;
  }
  clearTimeout(state.wsReconnectTimer);
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
  const token = desktopAuthToken();
  const protocols = token ? ['birthseed-v1', `bearer.${token}`] : ['birthseed-v1'];
  const ws = new WebSocket(`${proto}//${location.host}/ws`, protocols);
  state.ws = ws;
  ws.addEventListener('open', () => {
    const isReconnect = hasEverOpenedWS;
    hasEverOpenedWS = true;
    state.wsReady = true;
    state.wsReconnectDelay = 1000;
    if (isReconnect && typeof reconnectHandler === 'function') {
      reconnectHandler();
    }
  });
  ws.addEventListener('close', () => {
    state.wsReady = false;
    rejectPendingRPCs('WebSocket disconnected');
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
        reject(makeRPCError(frame.error));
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
