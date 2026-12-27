export type FrameStep = { frame: number; ms: number };

const END_MS = 450;
const UP_MS = 120;
const DOWN_MS = 180;
const CYCLE_MS = 130;

/**
 * Order and duration of the frames of an exercise animation.
 * Strength movements go up and back down with a short stop at both ends;
 * cyclic ones (running, cycling) repeat from the first frame.
 */
export function frameSequence(count: number, cyclic: boolean): FrameStep[] {
  if (count <= 0) return [];
  const last = count - 1;
  const up = Array.from({ length: count }, (_, frame) => ({
    frame,
    ms: cyclic ? CYCLE_MS : frame === 0 || frame === last ? END_MS : UP_MS,
  }));
  if (cyclic) return up;
  const down = Array.from({ length: Math.max(0, count - 2) }, (_, i) => ({ frame: last - 1 - i, ms: DOWN_MS }));
  return [...up, ...down];
}
