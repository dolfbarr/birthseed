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

export interface SidecarOptions {
  binaryPath: string;
  dataDir: string;
  lang?: string;
  workshopDirs?: string[];
  extraArgs?: string[];
  startupTimeoutMs?: number;
  shutdownTimeoutMs?: number;
}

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

export function resolveSidecarBinaryPath(resourcesPath: string, devRepoRoot?: string): string {
  const exe = process.platform === 'win32' ? 'birthseed.exe' : 'birthseed';
  const candidates: string[] = [
    join(resourcesPath, 'bin', exe),
    join(resourcesPath, exe),
  ];
  if (process.env.BIRTHSEED_SIDECAR_BIN) {
    candidates.unshift(process.env.BIRTHSEED_SIDECAR_BIN);
  }
  if (devRepoRoot) {
    candidates.push(join(devRepoRoot, 'desktop', 'electron', 'resources', 'bin', exe));
    candidates.push(join(devRepoRoot, exe));
  }
  for (const p of candidates) {
    if (p && existsSync(p)) return p;
  }
  throw new Error(`Birthseed sidecar binary not found. Checked: ${candidates.join(', ')}`);
}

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

    const child = spawn(this.opts.binaryPath, args, {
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
        this.proc = null;
        reject(err);
      });

      child.once('exit', (code: number | null, signal: NodeJS.Signals | null) => {
        const wasStopping = this.stopping;
        this.proc = null;
        this.readyInfo = null;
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
        }
      });
    });
  }

  public async stop(): Promise<void> {
    const child = this.proc;
    if (!child) return;
    this.stopping = true;
    const timeoutMs = this.opts.shutdownTimeoutMs ?? 5000;

    await new Promise<void>((resolve) => {
      let done = false;
      const finish = () => {
        if (done) return;
        done = true;
        clearTimeout(killTimer);
        this.proc = null;
        this.readyInfo = null;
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
