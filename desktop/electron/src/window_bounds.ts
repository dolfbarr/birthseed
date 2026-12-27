import { chmodSync, mkdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs';
import { dirname } from 'node:path';

export interface DisplayRect {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface WindowBoundsState {
  x?: number;
  y?: number;
  width: number;
  height: number;
  isMaximized: boolean;
}

/** @testExport */
export const DEFAULT_WINDOW_WIDTH = 1440;
/** @testExport */
export const DEFAULT_WINDOW_HEIGHT = 900;
export const MIN_WINDOW_WIDTH = 1024;
export const MIN_WINDOW_HEIGHT = 680;

function isFiniteInt(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value);
}

function clamp(value: number, min: number, max: number): number {
  if (max < min) return min;
  return Math.min(Math.max(value, min), max);
}

function intersectionArea(a: DisplayRect, b: DisplayRect): number {
  const left = Math.max(a.x, b.x);
  const top = Math.max(a.y, b.y);
  const right = Math.min(a.x + a.width, b.x + b.width);
  const bottom = Math.min(a.y + a.height, b.y + b.height);
  if (right <= left || bottom <= top) return 0;
  return (right - left) * (bottom - top);
}

function defaultBounds(): WindowBoundsState {
  return {
    width: DEFAULT_WINDOW_WIDTH,
    height: DEFAULT_WINDOW_HEIGHT,
    isMaximized: false,
  };
}

/**
 * Clamps persisted window geometry onto visible display workAreas so disconnected monitors
 * or DPI changes never leave the window unreachable off-screen.
 * @testExport
 */
export function clampBoundsToDisplays(
  bounds: Partial<WindowBoundsState> | null | undefined,
  workAreas: readonly DisplayRect[],
  minWidth: number = MIN_WINDOW_WIDTH,
  minHeight: number = MIN_WINDOW_HEIGHT,
): WindowBoundsState {
  const rawWidth = isFiniteInt(bounds?.width) ? Math.round(bounds.width) : DEFAULT_WINDOW_WIDTH;
  const rawHeight = isFiniteInt(bounds?.height) ? Math.round(bounds.height) : DEFAULT_WINDOW_HEIGHT;
  const width = Math.max(minWidth, rawWidth);
  const height = Math.max(minHeight, rawHeight);
  const isMaximized = Boolean(bounds?.isMaximized);

  const validAreas = workAreas.filter(
    (area) =>
      isFiniteInt(area.x) &&
      isFiniteInt(area.y) &&
      isFiniteInt(area.width) &&
      isFiniteInt(area.height) &&
      area.width > 0 &&
      area.height > 0,
  );

  if (validAreas.length === 0) {
    return { width, height, isMaximized };
  }

  const hasPosition = isFiniteInt(bounds?.x) && isFiniteInt(bounds?.y);
  if (hasPosition) {
    const candidate: DisplayRect = {
      x: Math.round(bounds.x as number),
      y: Math.round(bounds.y as number),
      width,
      height,
    };

    let bestArea: DisplayRect | null = null;
    let bestOverlap = 0;
    for (const area of validAreas) {
      const overlap = intersectionArea(candidate, area);
      if (overlap > bestOverlap) {
        bestOverlap = overlap;
        bestArea = area;
      }
    }

    // Require meaningful visible overlap (>= 100x60 px) so off-screen monitors snap back cleanly.
    if (bestArea && bestOverlap >= 6000) {
      const clampedW = Math.min(width, bestArea.width);
      const clampedH = Math.min(height, bestArea.height);
      const clampedX = clamp(candidate.x, bestArea.x, bestArea.x + bestArea.width - clampedW);
      const clampedY = clamp(candidate.y, bestArea.y, bestArea.y + bestArea.height - clampedH);
      return {
        x: Math.round(clampedX),
        y: Math.round(clampedY),
        width: Math.round(clampedW),
        height: Math.round(clampedH),
        isMaximized,
      };
    }
  }

  // Fallback: fit and center onto primary display workArea.
  const primary = validAreas[0];
  const fittedW = Math.min(width, primary.width);
  const fittedH = Math.min(height, primary.height);
  const centeredX = primary.x + Math.floor((primary.width - fittedW) / 2);
  const centeredY = primary.y + Math.floor((primary.height - fittedH) / 2);
  return {
    x: centeredX,
    y: centeredY,
    width: Math.round(fittedW),
    height: Math.round(fittedH),
    isMaximized,
  };
}

export function loadWindowBounds(
  filePath: string,
  workAreas: readonly DisplayRect[],
  minWidth: number = MIN_WINDOW_WIDTH,
  minHeight: number = MIN_WINDOW_HEIGHT,
): WindowBoundsState {
  try {
    const raw = readFileSync(filePath, 'utf8');
    const parsed = JSON.parse(raw) as Partial<WindowBoundsState>;
    if (!parsed || typeof parsed !== 'object') {
      return clampBoundsToDisplays(defaultBounds(), workAreas, minWidth, minHeight);
    }
    return clampBoundsToDisplays(parsed, workAreas, minWidth, minHeight);
  } catch {
    return clampBoundsToDisplays(defaultBounds(), workAreas, minWidth, minHeight);
  }
}

export function saveWindowBounds(filePath: string, bounds: WindowBoundsState): boolean {
  try {
    const sanitized: WindowBoundsState = {
      ...(isFiniteInt(bounds.x) ? { x: Math.round(bounds.x) } : {}),
      ...(isFiniteInt(bounds.y) ? { y: Math.round(bounds.y) } : {}),
      width: Math.max(MIN_WINDOW_WIDTH, isFiniteInt(bounds.width) ? Math.round(bounds.width) : DEFAULT_WINDOW_WIDTH),
      height: Math.max(MIN_WINDOW_HEIGHT, isFiniteInt(bounds.height) ? Math.round(bounds.height) : DEFAULT_WINDOW_HEIGHT),
      isMaximized: Boolean(bounds.isMaximized),
    };
    mkdirSync(dirname(filePath), { recursive: true, mode: 0o750 });
    const tmpPath = `${filePath}.${process.pid}.tmp`;
    writeFileSync(tmpPath, `${JSON.stringify(sanitized, null, 2)}\n`, {
      encoding: 'utf8',
      mode: 0o600,
    });
    try {
      chmodSync(tmpPath, 0o600);
    } catch {
      // Ignore platforms without POSIX chmod
    }
    renameSync(tmpPath, filePath);
    return true;
  } catch {
    return false;
  }
}
