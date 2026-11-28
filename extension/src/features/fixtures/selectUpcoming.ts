import type { Match } from '@/data/schemas';

/**
 * A scheduled match whose kickoff passed less than this long ago is probably under way
 * and our data is just behind, so it still counts as upcoming (the countdown shows LIVE).
 */
const IN_PROGRESS_GRACE_MS = 3 * 60 * 60 * 1000;

/**
 * The next `count` matches to show: live or paused ones first, then scheduled ones by
 * kickoff. Finished, postponed and cancelled matches are skipped.
 */
export function selectUpcoming(
  matches: Match[],
  now: number,
  count: number,
): Match[] {
  return matches
    .filter((m) => {
      if (m.status === 'live' || m.status === 'paused') return true;
      return (
        m.status === 'scheduled' &&
        Date.parse(m.utcKickoff) > now - IN_PROGRESS_GRACE_MS
      );
    })
    .sort((a, b) => Date.parse(a.utcKickoff) - Date.parse(b.utcKickoff))
    .slice(0, count);
}

/**
 * The matches listed after `hero`: upcoming ones as in selectUpcoming, plus postponed
 * ones whose original kickoff is still ahead, so users see that they moved.
 */
export function selectFollowing(
  matches: Match[],
  hero: Match,
  now: number,
  count: number,
): Match[] {
  const upcoming = new Set(selectUpcoming(matches, now, matches.length));
  return matches
    .filter(
      (m) =>
        m.id !== hero.id &&
        (upcoming.has(m) ||
          (m.status === 'postponed' && Date.parse(m.utcKickoff) > now)),
    )
    .sort((a, b) => Date.parse(a.utcKickoff) - Date.parse(b.utcKickoff))
    .slice(0, count);
}
