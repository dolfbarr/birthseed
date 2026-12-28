import { ChildProcessWithoutNullStreams, spawn } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { existsSync } from 'node:fs';
import { join } from 'node:path';
import * as readline from 'node:readline';

export interface ReadyEnvelope {
  ready: boolean;
  mode: string;
  addr: string;
  http_url: string;
  ws_url: string;
  sim_version: string;
  wire_version: number;
}

interface UnexpectedExitInfo {
  code: number | null;
  signal: NodeJS.Signals | null;
  attempt: number;
  maxRestarts: number;
}

export interface SidecarOptions {
  binaryPath: string;
  dataDir: string;
  lang?: string;
  workshopDirs?: string[];
  extraArgs?: string[];
  startupTimeoutMs?: number;
  shutdownTimeoutMs?: number;
  maxRestarts?: number;
  restartBackoffMs?: number;
  healthyResetMs?: number;
  onUnexpectedExit?: (info: UnexpectedExitInfo) => void;
  onRecovered?: (env: ReadyEnvelope, attempt: number) => void;
  onRecoveryFailed?: (err: Error, attempts: number) => void;
}

const DEFAULT_MAX_RESTARTS = 3;
const DEFAULT_RESTART_BACKOFF_MS = 400;
const MAX_RESTART_BACKOFF_MS = 4000;
const DEFAULT_HEALTHY_RESET_MS = 30_000;

/** @testExport */
export function parseWorkshopDirsEnv(raw?: string): string[] {
  if (!raw) return [];
  const sep = process.platform === 'win32' ? /[;,]/ : /[:,]/;
  const out: string[] = [];
  for (const part of raw.split(sep)) {
    const trimmed = part.trim();
    if (trimmed && !out.includes(trimmed)) {
      out.push(trimmed);
    }
  }
  return out;
}

/**
 * Resolves the Birthseed Go sidecar binary path.
 * Security (AUD-19): When `isPackaged === true`, `BIRTHSEED_SIDECAR_BIN` and `devRepoRoot`
 * are strictly ignored so an attacker cannot hijack the bundled sidecar via environment variables.
 */
export function resolveSidecarBinaryPath(
  resourcesPath: string,
  devRepoRoot?: string,
  isPackaged: boolean = false,
): string {
  const exe = process.platform === 'win32' ? 'birthseed.exe' : 'birthseed';
  const candidates: string[] = resourcesPath
    ? [join(resourcesPath, 'bin', exe), join(resourcesPath, exe)]
    : [];
  if (!isPackaged) {
    if (process.env.BIRTHSEED_SIDECAR_BIN) {
      candidates.unshift(process.env.BIRTHSEED_SIDECAR_BIN);
    }
    if (devRepoRoot) {
      candidates.push(join(devRepoRoot, 'desktop', 'electron', 'resources', 'bin', exe));
      candidates.push(join(devRepoRoot, 'bin', exe));
      candidates.push(join(devRepoRoot, exe));
    }
  }
  for (const p of candidates) {
    if (p && existsSync(p)) return p;
  }
  throw new Error(`Birthseed sidecar binary not found. Checked: ${candidates.join(', ')}`);
}

function isLoopbackHostname(host: string): boolean {
  const h = host.toLowerCase();
  return h === '127.0.0.1' || h === 'localhost' || h === '[::1]' || h === '::1';
}

/** @testExport */
export function parseReadyEnvelopeLine(line: string): ReadyEnvelope | null {
  const trimmed = line.trim();
  if (!trimmed.startsWith('{') || !trimmed.endsWith('}')) return null;
  try {
    const parsed = JSON.parse(trimmed) as Partial<ReadyEnvelope>;
    if (
      parsed.ready === true &&
      typeof parsed.addr === 'string' &&
      typeof parsed.http_url === 'string' &&
      typeof parsed.ws_url === 'string'
    ) {
      const httpParsed = new URL(parsed.http_url);
      const wsParsed = new URL(parsed.ws_url);
      if (
        (httpParsed.protocol !== 'http:' && httpParsed.protocol !== 'https:') ||
        (wsParsed.protocol !== 'ws:' && wsParsed.protocol !== 'wss:') ||
        httpParsed.username ||
        httpParsed.password ||
        wsParsed.username ||
        wsParsed.password ||
        !isLoopbackHostname(httpParsed.hostname) ||
        !isLoopbackHostname(wsParsed.hostname) ||
        httpParsed.host !== wsParsed.host
      ) {
        return null;
      }
      return {
        ready: true,
        mode: typeof parsed.mode === 'string' ? parsed.mode : 'web',
        addr: parsed.addr,
        http_url: parsed.http_url,
        ws_url: parsed.ws_url,
        sim_version: typeof parsed.sim_version === 'string' ? parsed.sim_version : '',
        wire_version: typeof parsed.wire_version === 'number' ? parsed.wire_version : 1,
      };
    }
  } catch {
    return null;
  }
  return null;
}

export class SidecarSupervisor {
  private readonly opts: SidecarOptions;
  private readonly authToken: string;
  private proc: ChildProcessWithoutNullStreams | null = null;
  private readyInfo: ReadyEnvelope | null = null;
  private stopping = false;
  private recovering = false;
  private consecutiveRestarts = 0;
  private restartTimer: ReturnType<typeof setTimeout> | null = null;
  private cancelRestartWait: (() => void) | null = null;
  private healthyTimer: ReturnType<typeof setTimeout> | null = null;

  constructor(opts: SidecarOptions) {
    this.opts = opts;
    this.authToken = randomBytes(32).toString('hex');
  }

  public getAuthToken(): string {
    return this.authToken;
  }

  public getReadyInfo(): ReadyEnvelope | null {
    return this.readyInfo;
  }

  public getPid(): number | undefined {
    return this.proc?.pid;
  }

  public getConsecutiveRestarts(): number {
    return this.consecutiveRestarts;
  }

  public buildLaunchArgs(): string[] {
    const args: string[] = [
      '--serve', 'web',
      '--no-browser',
      '--listen', '127.0.0.1:0',
      '--auth-token-env', 'BIRTHSEED_AUTH_TOKEN',
      '--ready-json',
      '--data-dir', this.opts.dataDir,
    ];
    if (this.opts.lang) {
      args.push('--lang', this.opts.lang);
    }
    const orderedPackDirs: string[] = [];
    for (const d of [...(this.opts.workshopDirs ?? []), ...parseWorkshopDirsEnv(process.env.BIRTHSEED_WORKSHOP_DIRS)]) {
      const trimmed = d.trim();
      if (trimmed && !orderedPackDirs.includes(trimmed)) {
        orderedPackDirs.push(trimmed);
      }
    }
    for (const dir of orderedPackDirs) {
      args.push('--pack-dir', dir);
    }
    if (this.opts.extraArgs && this.opts.extraArgs.length > 0) {
      args.push(...this.opts.extraArgs);
    }
    return args;
  }

  private clearHealthyTimer(): void {
    if (this.healthyTimer) {
      clearTimeout(this.healthyTimer);
      this.healthyTimer = null;
    }
  }

  private armHealthyResetTimer(): void {
    this.clearHealthyTimer();
    const resetMs = this.opts.healthyResetMs ?? DEFAULT_HEALTHY_RESET_MS;
    if (resetMs <= 0) return;
    this.healthyTimer = setTimeout(() => {
      this.healthyTimer = null;
      if (this.proc && this.readyInfo && !this.stopping) {
        this.consecutiveRestarts = 0;
      }
    }, resetMs);
    this.healthyTimer.unref();
  }

  private waitBackoff(ms: number): Promise<void> {
    if (ms <= 0 || this.stopping) return Promise.resolve();
    return new Promise<void>((resolve) => {
      const finish = () => {
        if (this.restartTimer) {
          clearTimeout(this.restartTimer);
          this.restartTimer = null;
        }
        this.cancelRestartWait = null;
        resolve();
      };
      this.cancelRestartWait = finish;
      // Keep restartTimer ref'd during active crash recovery so Node's event loop
      // cannot drain mid-backoff; stop() clears it via cancelRestartWait().
      this.restartTimer = setTimeout(finish, ms);
    });
  }

  private async handleUnexpectedExit(code: number | null, signal: NodeJS.Signals | null): Promise<void> {
    if (this.stopping || this.recovering) return;
    this.recovering = true;
    const maxRestarts = Math.max(0, this.opts.maxRestarts ?? DEFAULT_MAX_RESTARTS);
    const baseBackoffMs = Math.max(0, this.opts.restartBackoffMs ?? DEFAULT_RESTART_BACKOFF_MS);
    let lastError = new Error(`Birthseed sidecar exited unexpectedly (code=${code}, signal=${signal})`);

    try {
      while (!this.stopping && this.consecutiveRestarts < maxRestarts) {
        this.consecutiveRestarts += 1;
        const attempt = this.consecutiveRestarts;
        this.opts.onUnexpectedExit?.({ code, signal, attempt, maxRestarts });
        const delayMs = Math.min(MAX_RESTART_BACKOFF_MS, baseBackoffMs * Math.pow(2, attempt - 1));
        await this.waitBackoff(delayMs);
        if (this.stopping) return;
        try {
          const recovered = await this.start();
          if (this.stopping) return;
          this.opts.onRecovered?.(recovered, attempt);
          return;
        } catch (err: unknown) {
          lastError = err instanceof Error ? err : new Error(String(err));
        }
      }
      if (!this.stopping) {
        this.opts.onRecoveryFailed?.(lastError, this.consecutiveRestarts);
      }
    } finally {
      this.recovering = false;
    }
  }

  public async start(): Promise<ReadyEnvelope> {
    if (this.proc) {
      if (this.readyInfo) return this.readyInfo;
      throw new Error('Sidecar start already in progress');
    }
    this.stopping = false;
    const args = this.buildLaunchArgs();
    const env: NodeJS.ProcessEnv = {
      ...process.env,
      BIRTHSEED_AUTH_TOKEN: this.authToken,
    };

    const isWinNodeScript =
      process.platform === 'win32' && /\.(mjs|cjs|js)$/i.test(this.opts.binaryPath);
    const spawnBin = isWinNodeScript ? process.execPath : this.opts.binaryPath;
    const spawnArgs = isWinNodeScript ? [this.opts.binaryPath, ...args] : args;
    const child = spawn(spawnBin, spawnArgs, {
      env,
      stdio: ['pipe', 'pipe', 'pipe'],
      windowsHide: true,
    });
    this.proc = child;

    const timeoutMs = this.opts.startupTimeoutMs ?? 15000;
    const stderrBuf: string[] = [];

    return new Promise<ReadyEnvelope>((resolve, reject) => {
      let settled = false;
      const timer = setTimeout(() => {
        if (settled) return;
        settled = true;
        void this.stop();
        reject(new Error(`Birthseed sidecar timed out after ${timeoutMs}ms. stderr=${stderrBuf.join('')}`));
      }, timeoutMs);

      const rl = readline.createInterface({ input: child.stdout });
      rl.on('line', (line: string) => {
        if (settled) return;
        const envObj = parseReadyEnvelopeLine(line);
        if (envObj) {
          settled = true;
          clearTimeout(timer);
          rl.close();
          this.readyInfo = envObj;
          this.armHealthyResetTimer();
          resolve(envObj);
        }
      });

      child.stderr.on('data', (chunk: Buffer) => {
        if (stderrBuf.length < 32) {
          stderrBuf.push(chunk.toString('utf8'));
        }
      });

      child.once('error', (err: Error) => {
        if (settled) return;
        settled = true;
        clearTimeout(timer);
        rl.close();
        this.clearHealthyTimer();
        this.proc = null;
        reject(err);
      });

      child.once('exit', (code: number | null, signal: NodeJS.Signals | null) => {
        const wasStopping = this.stopping;
        this.clearHealthyTimer();
        if (this.proc === child) {
          this.proc = null;
          this.readyInfo = null;
        }
        if (!settled) {
          settled = true;
          clearTimeout(timer);
          rl.close();
          reject(
            new Error(
              `Birthseed sidecar exited before ready (code=${code}, signal=${signal}): ${stderrBuf.join('')}`,
            ),
          );
        } else if (!wasStopping) {
          process.stderr.write(`Birthseed sidecar exited unexpectedly (code=${code}, signal=${signal})\n`);
          void this.handleUnexpectedExit(code, signal);
        }
      });
    });
  }

  public async stop(): Promise<void> {
    this.stopping = true;
    this.clearHealthyTimer();
    if (this.cancelRestartWait) {
      this.cancelRestartWait();
    }
    const child = this.proc;
    if (!child) return;
    const timeoutMs = this.opts.shutdownTimeoutMs ?? 5000;

    await new Promise<void>((resolve) => {
      let done = false;
      const finish = () => {
        if (done) return;
        done = true;
        clearTimeout(killTimer);
        if (this.proc === child) {
          this.proc = null;
          this.readyInfo = null;
        }
        resolve();
      };

      const killTimer = setTimeout(() => {
        try {
          child.kill('SIGKILL');
        } catch {
          // Process already gone
        }
        finish();
      }, timeoutMs);

      child.once('exit', finish);
      try {
        // SIGTERM lets Go server flush & checkpoint SQLite WAL cleanly before closing.
        child.kill('SIGTERM');
      } catch {
        finish();
      }
    });
  }
}
