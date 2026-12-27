/* WebSocket / HTTP / in-browser js/wasm JSON-RPC 2.0 transport with structured error codes & backoff reconnect */

import { state } from './state.js';
import { nextReconnectDelay } from './format.js';
import type {
  PendingRPCEntry,
  RPCErrorLike,
  StructuredRPCError,
  TickDeltaDTO,
} from './types/app.js';

interface JSONRPCFrame {
  jsonrpc?: string;
  id?: number;
  method?: string;
  params?: TickDeltaDTO;
  result?: unknown;
  error?: RPCErrorLike | null;
}

type PushHandler = (delta: TickDeltaDTO) => void;
type ReconnectHandler = () => void;

let pushHandler: PushHandler | null = null;
let reconnectHandler: ReconnectHandler | null = null;
let hasEverOpenedWS = false;

export function setPushHandler(fn: PushHandler | null): void {
  pushHandler = fn;
}

export function setReconnectHandler(fn: ReconnectHandler | null): void {
  reconnectHandler = fn;
}

/** @testExport */
export function isWasmMode(): boolean {
  return typeof globalThis !== 'undefined' && typeof globalThis.birthseedWasmRPC === 'function';
}

/** @testExport */
export function makeRPCError(errObj: RPCErrorLike | null | undefined): StructuredRPCError {
  const rawMsg = (errObj && errObj.message) || 'RPC error';
  const err = new Error(rawMsg) as StructuredRPCError;
  err.rawMessage = rawMsg;
  err.code = errObj && errObj.code !== undefined ? errObj.code : 0;
  err.data = errObj ? errObj.data : undefined;
  return err;
}

/** @testExport */
export function rejectPendingRPCs(
  reason: string,
  pendingMap: Map<number, PendingRPCEntry> = state.pending,
): void {
  for (const [id, entry] of pendingMap.entries()) {
    clearTimeout(entry.timer);
    entry.reject(new Error(reason));
    pendingMap.delete(id);
  }
}

function desktopAuthToken(): string {
  if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.authToken === 'string') {
    return window.birthseedDesktop.authToken.trim();
  }
  return '';
}

export async function rpc<T = unknown>(
  method: string,
  params: Record<string, unknown> = {},
): Promise<T> {
  if (isWasmMode() && typeof globalThis.birthseedWasmRPC === 'function') {
    const id = state.nextRpcId++;
    const raw = globalThis.birthseedWasmRPC(JSON.stringify({ jsonrpc: '2.0', id, method, params }));
    const body = JSON.parse(raw) as JSONRPCFrame;
    if (body.error) {
      throw makeRPCError(body.error);
    }
    return body.result as T;
  }
  if (state.ws && state.wsReady && state.ws.readyState === WebSocket.OPEN) {
    const ws = state.ws;
    return new Promise<T>((resolve, reject) => {
      const id = state.nextRpcId++;
      const timer = setTimeout(() => {
        state.pending.delete(id);
        reject(makeRPCError({ code: -32098, message: `RPC timeout: ${method}` }));
      }, 15000);
      state.pending.set(id, {
        resolve: (value: unknown) => resolve(value as T),
        reject,
        timer,
      });
      ws.send(JSON.stringify({ jsonrpc: '2.0', id, method, params }));
    });
  }
  const id = state.nextRpcId++;
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const token = desktopAuthToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch('/rpc', {
    method: 'POST',
    headers,
    body: JSON.stringify({ jsonrpc: '2.0', id, method, params }),
  });
  let body: JSONRPCFrame | null = null;
  try {
    body = (await res.json()) as JSONRPCFrame;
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
  return body.result as T;
}

export function connectWS(): void {
  if (isWasmMode()) {
    state.wsReady = false;
    return;
  }
  if (state.wsReconnectTimer !== null) {
    clearTimeout(state.wsReconnectTimer);
  }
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
  ws.addEventListener('message', (ev: MessageEvent) => {
    let frame: JSONRPCFrame;
    try {
      frame = JSON.parse(String(ev.data)) as JSONRPCFrame;
    } catch {
      return;
    }
    if (frame.id !== undefined && state.pending.has(frame.id)) {
      const entry = state.pending.get(frame.id);
      if (entry) {
        clearTimeout(entry.timer);
        state.pending.delete(frame.id);
        if (frame.error) {
          entry.reject(makeRPCError(frame.error));
        } else {
          entry.resolve(frame.result);
        }
      }
      return;
    }
    if (frame.method === 'sim.tick_delta' && frame.params && pushHandler) {
      pushHandler(frame.params);
    }
  });
}
