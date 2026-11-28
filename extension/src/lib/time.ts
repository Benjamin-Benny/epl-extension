// Time formatting with Intl only. Data times are UTC ISO strings; these helpers show
// them in the user's zone unless a zone is passed (tests pass one).

export interface CountdownParts {
  days: number;
  hours: number;
  minutes: number;
  seconds: number;
}

/** Splits a duration into whole days, hours, minutes and seconds, never negative. */
export function countdownParts(ms: number): CountdownParts {
  const total = Math.max(0, Math.floor(ms / 1000));
  return {
    days: Math.floor(total / 86400),
    hours: Math.floor((total % 86400) / 3600),
    minutes: Math.floor((total % 3600) / 60),
    seconds: total % 60,
  };
}

/**
 * "2 days, 4 hours, 12 minutes": a screen-reader label that only changes once a
 * minute, so it is not noisy while the visual countdown ticks.
 */
export function describeCountdown(ms: number, locale?: string): string {
  const { days, hours, minutes } = countdownParts(ms);
  const unit = (value: number, u: 'day' | 'hour' | 'minute') =>
    new Intl.NumberFormat(locale, {
      style: 'unit',
      unit: u,
      unitDisplay: 'long',
    }).format(value);
  const parts = [
    days > 0 && unit(days, 'day'),
    (days > 0 || hours > 0) && unit(hours, 'hour'),
    unit(minutes, 'minute'),
  ].filter((p): p is string => typeof p === 'string');
  return new Intl.ListFormat(locale, { type: 'unit' }).format(parts);
}

/** "just now", "12 minutes ago", "3 hours ago", "2 days ago". */
export function formatAgo(iso: string, now: number, locale?: string): string {
  const minutes = Math.round((now - Date.parse(iso)) / 60000);
  if (minutes < 1) return 'just now';
  const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });
  if (minutes < 60) return rtf.format(-minutes, 'minute');
  if (minutes < 60 * 24) return rtf.format(-Math.round(minutes / 60), 'hour');
  return rtf.format(-Math.round(minutes / 1440), 'day');
}

/** The calendar date of an instant in a zone, as a UTC midnight timestamp. */
function calendarDay(ms: number, timeZone?: string): number {
  const parts = new Intl.DateTimeFormat('en-US', {
    year: 'numeric',
    month: 'numeric',
    day: 'numeric',
    timeZone,
  }).formatToParts(ms);
  const get = (type: Intl.DateTimeFormatPartTypes) =>
    Number(parts.find((p) => p.type === type)?.value);
  return Date.UTC(get('year'), get('month') - 1, get('day'));
}

/**
 * Calendar days from `now` to `iso` in the zone: 0 is today, 1 tomorrow. Counts
 * dates, not 24-hour periods, so it stays right across clock changes.
 */
export function daysFromToday(
  iso: string,
  now: number,
  timeZone?: string,
): number {
  return Math.round(
    (calendarDay(Date.parse(iso), timeZone) - calendarDay(now, timeZone)) /
      86_400_000,
  );
}

/** "Today", "Tomorrow", else "Sat 28 Nov", for the date in the zone. */
export function formatDay(
  iso: string,
  now: number,
  locale?: string,
  timeZone?: string,
): string {
  const diff = daysFromToday(iso, now, timeZone);
  if (diff === 0 || diff === 1) {
    const word = new Intl.RelativeTimeFormat(locale, {
      numeric: 'auto',
    }).format(diff, 'day');
    return word.charAt(0).toLocaleUpperCase(locale) + word.slice(1);
  }
  return new Intl.DateTimeFormat(locale, {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    timeZone,
  }).format(new Date(iso));
}

/** "15:00" or "3:00 PM", following the locale. */
export function formatTime(
  iso: string,
  locale?: string,
  timeZone?: string,
): string {
  return new Intl.DateTimeFormat(locale, {
    hour: 'numeric',
    minute: '2-digit',
    timeZone,
  }).format(new Date(iso));
}

/** "15:00 GMT" or "8:30 PM IST": the time with the zone's short name. */
export function formatTimeWithZone(
  iso: string,
  locale?: string,
  timeZone?: string,
): string {
  return new Intl.DateTimeFormat(locale, {
    hour: 'numeric',
    minute: '2-digit',
    timeZoneName: 'short',
    timeZone,
  }).format(new Date(iso));
}
