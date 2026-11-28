import { describe, expect, it } from 'vitest';
import {
  countdownParts,
  daysFromToday,
  describeCountdown,
  formatAgo,
  formatDay,
  formatTime,
  formatTimeWithZone,
} from './time';

// ICU puts narrow no-break spaces before AM/PM; compare with plain spaces.
const plain = (s: string) => s.replace(/\s/g, ' ');

describe('countdownParts', () => {
  it.each([
    [0, { days: 0, hours: 0, minutes: 0, seconds: 0 }],
    [-5000, { days: 0, hours: 0, minutes: 0, seconds: 0 }],
    [59_999, { days: 0, hours: 0, minutes: 0, seconds: 59 }],
    [3_723_000, { days: 0, hours: 1, minutes: 2, seconds: 3 }],
    [
      2 * 86_400_000 + 4 * 3_600_000 + 5_000,
      { days: 2, hours: 4, minutes: 0, seconds: 5 },
    ],
  ])('%i ms', (ms, want) => {
    expect(countdownParts(ms)).toEqual(want);
  });
});

describe('describeCountdown', () => {
  it.each([
    [
      2 * 86_400_000 + 4 * 3_600_000 + 12 * 60_000 + 59_000,
      '2 days, 4 hours, 12 minutes',
    ],
    [3_600_000 + 60_000, '1 hour, 1 minute'],
    [30_000, '0 minutes'],
  ])('%i ms -> %s', (ms, want) => {
    expect(describeCountdown(ms, 'en')).toBe(want);
  });

  it('only changes once a minute', () => {
    expect(describeCountdown(125_000, 'en')).toBe(
      describeCountdown(179_000, 'en'),
    );
  });
});

// The UK leaves summer time on 25 Oct 2026, the US on 1 Nov 2026: for that week
// Los Angeles is 7 hours behind London instead of 8. India has no clock change.
describe('kickoff times across the UK clock change', () => {
  const cases = [
    // [utc, London, Los Angeles, Kolkata]
    ['2026-10-24T14:00:00Z', '15:00 BST', '7:00 AM PDT', '7:30 pm IST'],
    ['2026-10-31T15:00:00Z', '15:00 GMT', '8:00 AM PDT', '8:30 pm IST'],
    ['2026-11-07T15:00:00Z', '15:00 GMT', '7:00 AM PST', '8:30 pm IST'],
  ] as const;

  it.each(cases)('%s', (iso, london, la, kolkata) => {
    expect(plain(formatTimeWithZone(iso, 'en-GB', 'Europe/London'))).toBe(
      london,
    );
    expect(plain(formatTimeWithZone(iso, 'en-US', 'America/Los_Angeles'))).toBe(
      la,
    );
    expect(plain(formatTimeWithZone(iso, 'en-IN', 'Asia/Kolkata'))).toBe(
      kolkata,
    );
  });

  it('formatTime follows the locale clock', () => {
    expect(formatTime('2026-10-31T15:00:00Z', 'en-GB', 'Europe/London')).toBe(
      '15:00',
    );
    expect(
      plain(formatTime('2026-10-31T15:00:00Z', 'en-US', 'America/Los_Angeles')),
    ).toBe('8:00 AM');
  });
});

describe('local days', () => {
  // 12:00 UTC on Sat 28 Nov; the match kicks off at 20:00 UTC.
  const now = Date.parse('2026-11-28T12:00:00Z');
  const kickoff = '2026-11-28T20:00:00Z';

  it.each([
    ['Europe/London', 0, 'Today'], // Sat 20:00
    ['America/Los_Angeles', 0, 'Today'], // Sat 12:00
    ['Asia/Kolkata', 1, 'Tomorrow'], // Sun 01:30, while it is Sat 17:30
    ['Pacific/Auckland', 0, 'Today'], // Sun 09:00, while it is Sun 01:00
  ])('%s', (zone, days, label) => {
    expect(daysFromToday(kickoff, now, zone)).toBe(days);
    expect(formatDay(kickoff, now, 'en-GB', zone)).toBe(label);
  });

  it('names later days by date', () => {
    expect(
      formatDay('2026-12-01T20:00:00Z', now, 'en-GB', 'Europe/London'),
    ).toBe('Tue 1 Dec');
  });

  it('counts calendar days across a clock change', () => {
    // 23:30 BST on Sat 24 Oct to 00:30 GMT on Mon 26 Oct is 25 hours but 2 days.
    expect(
      daysFromToday(
        '2026-10-26T00:30:00Z',
        Date.parse('2026-10-24T22:30:00Z'),
        'Europe/London',
      ),
    ).toBe(2);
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
