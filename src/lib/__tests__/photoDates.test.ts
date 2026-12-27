import { dateToInput, isPhotoDue, parseDateInput, parseExifDate } from '../photoDates';

const now = new Date(2026, 11, 27, 9).getTime();

describe('parseExifDate', () => {
  it('reads the EXIF format', () => {
    expect(parseExifDate('2026:03:21 18:04:05')).toBe(new Date(2026, 2, 21, 18, 4, 5).getTime());
  });

  it.each([undefined, 5, '', '2026-03-21', '0000:00:00 00:00:00'])('rejects %p', (value) => {
    expect(parseExifDate(value)).toBeNull();
  });
});

describe('parseDateInput', () => {
  it.each(['21.03.2026', '21/3/2026', '21,03,26', ' 21-03-2026 '])('reads %p', (text) => {
    expect(dateToInput(parseDateInput(text, now)!)).toBe('21.03.2026');
  });

  it('accepts today but not tomorrow', () => {
    expect(parseDateInput('27.12.2026', now)).not.toBeNull();
    expect(parseDateInput('28.12.2026', now)).toBeNull();
  });

  it.each(['', '21.03', '31.02.2026', '1.13.2026', 'abc'])('rejects %p', (text) => {
    expect(parseDateInput(text, now)).toBeNull();
  });
});

describe('isPhotoDue', () => {
  const day = 24 * 60 * 60 * 1000;
  it('asks for a new photo a week after the latest one', () => {
    expect(isPhotoDue(now - 7 * day, now)).toBe(true);
    expect(isPhotoDue(now - 6 * day, now)).toBe(false);
    expect(isPhotoDue(undefined, now)).toBe(false);
  });
});
