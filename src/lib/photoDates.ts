/** Date the picture was taken from EXIF ("2026:03:21 18:04:05"), or null. */
export function parseExifDate(value: unknown): number | null {
  if (typeof value !== 'string') return null;
  const match = /^(\d{4}):(\d{2}):(\d{2}) (\d{2}):(\d{2}):(\d{2})/.exec(value);
  if (!match) return null;
  const [year, month, day, hour, minute, second] = match.slice(1).map(Number) as [
    number, number, number, number, number, number,
  ];
  return makeDate(year, month, day, hour, minute, second);
}

function makeDate(year: number, month: number, day: number, hour = 0, minute = 0, second = 0): number | null {
  const date = new Date(year, month - 1, day, hour, minute, second);
  // new Date() turns 31 February into 3 March; such input is a typo.
  const valid = date.getFullYear() === year && date.getMonth() === month - 1 && date.getDate() === day;
  return valid && year >= 1970 ? date.getTime() : null;
}

/** "21.03.2026" (also with other separators and a two-digit year). Null when invalid or in the future. */
export function parseDateInput(text: string, now: number): number | null {
  const match = /^(\d{1,2})[.,/\- ](\d{1,2})[.,/\- ](\d{4}|\d{2})$/.exec(text.trim());
  if (!match) return null;
  const year = Number(match[3]);
  // Noon keeps the day the same after small clock or time zone changes.
  const time = makeDate(year < 100 ? 2000 + year : year, Number(match[2]), Number(match[1]), 12);
  if (time === null) return null;
  const endOfToday = new Date(now).setHours(23, 59, 59, 999);
  return time <= endOfToday ? time : null;
}

export function dateToInput(timestamp: number): string {
  const date = new Date(timestamp);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(date.getDate())}.${pad(date.getMonth() + 1)}.${date.getFullYear()}`;
}

const WEEK_MS = 7 * 24 * 60 * 60 * 1000;

/** A new photo once a week is enough: changes from day to day can't be seen. */
export function isPhotoDue(latestTakenAt: number | undefined, now: number): boolean {
  return latestTakenAt !== undefined && now - latestTakenAt >= WEEK_MS;
}
