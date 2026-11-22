import { describe, expect, it } from 'vitest';
import { formatAgo, formatCountdown, formatKickoff } from './time';

describe('formatCountdown', () => {
  it.each([
    [0, '00:00:00'],
    [-5000, '00:00:00'],
    [59_999, '00:00:59'],
    [3_723_000, '01:02:03'],
    [2 * 86_400_000 + 4 * 3_600_000 + 5_000, '2d 04:00:05'],
  ])('%i ms -> %s', (ms, want) => {
    expect(formatCountdown(ms)).toBe(want);
  });
});

describe('formatKickoff', () => {
  it('formats in the given zone', () => {
    expect(
      formatKickoff('2026-11-28T15:00:00Z', 'en-GB', 'Europe/London'),
    ).toBe('Sat 28 Nov, 15:00');
  });

  it('shifts to the local zone', () => {
    expect(formatKickoff('2026-11-28T15:00:00Z', 'en-GB', 'Asia/Kolkata')).toBe(
      'Sat 28 Nov, 20:30',
    );
  });
});

describe('formatAgo', () => {
  const now = Date.parse('2026-11-23T12:00:00Z');
  it.each([
    ['2026-11-23T11:59:45Z', 'just now'],
    ['2026-11-23T11:48:00Z', '12 minutes ago'],
    ['2026-11-23T09:00:00Z', '3 hours ago'],
    ['2026-11-22T12:00:00Z', 'yesterday'],
    ['2026-11-20T12:00:00Z', '3 days ago'],
  ])('%s -> %s', (iso, want) => {
    expect(formatAgo(iso, now, 'en')).toBe(want);
  });
});
