/* Optional isolated Steamworks adapter — strictly opt-in (--steam flavor only), zero coupling to pure-Go engine. */

export interface SteamBridge {
  readonly enabled: boolean;
  unlockAchievement(id: string): boolean;
  shutdown(): void;
}

class NoopSteamBridge implements SteamBridge {
  public readonly enabled = false;
  public unlockAchievement(_id: string): boolean {
    return false;
  }
  public shutdown(): void {
    // No-op in standalone / itch.io / direct builds.
  }
}

export function initOptionalSteamBridge(argv: string[]): SteamBridge {
  const requested = argv.includes('--steam') || process.env.BIRTHSEED_STEAM === '1';
  if (!requested) {
    return new NoopSteamBridge();
  }
  // Steamworks native bindings (e.g. steamworks.js) are dynamically resolved only in Steam depot builds.
  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const steamMod = require('steamworks.js') as {
      init?: (appId?: number) => { achievement?: { activate?: (name: string) => boolean } };
    };
    if (typeof steamMod.init === 'function') {
      const appId = process.env.STEAM_APP_ID ? Number(process.env.STEAM_APP_ID) : undefined;
      const client = steamMod.init(appId);
      return {
        enabled: true,
        unlockAchievement(id: string): boolean {
          try {
            return Boolean(client.achievement?.activate?.(id));
          } catch {
            return false;
          }
        },
        shutdown(): void {
          // Managed by Steamworks native client process lifecycle.
        },
      };
    }
  } catch {
    process.stderr.write('Birthseed Desktop: Steamworks module unavailable; continuing in offline standalone mode.\n');
  }
  return new NoopSteamBridge();
}
