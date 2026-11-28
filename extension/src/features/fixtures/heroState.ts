import type { Match, Score } from '@/data/schemas';

export type HeroState =
  | { kind: 'empty' }
  | { kind: 'countdown'; match: Match }
  | { kind: 'kickoff'; match: Match }
  | { kind: 'live'; match: Match; score: Score | null }
  | { kind: 'halftime'; match: Match; score: Score | null };

/**
 * What the hero shows for the next match. A scheduled match past its kickoff is
 * "kickoff" (our data is up to 5 minutes behind), never a negative countdown.
 */
export function heroState(match: Match | undefined, now: number): HeroState {
  if (!match) return { kind: 'empty' };
  switch (match.status) {
    case 'live':
      return { kind: 'live', match, score: match.score };
    case 'paused':
      return { kind: 'halftime', match, score: match.score };
    default:
      return now >= Date.parse(match.utcKickoff)
        ? { kind: 'kickoff', match }
        : { kind: 'countdown', match };
  }
}
