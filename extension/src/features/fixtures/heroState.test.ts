import { describe, expect, it } from 'vitest';
import type { Match } from '@/data/schemas';
import { heroState } from './heroState';

const kickoff = '2026-11-28T15:00:00Z';
const before = Date.parse('2026-11-28T14:00:00Z');
const after = Date.parse('2026-11-28T15:02:00Z');

const match = (
  status: Match['status'],
  score: Match['score'] = null,
): Match => ({
  id: 'epl-2026-27-arsenal-chelsea',
  utcKickoff: kickoff,
  status,
  matchday: 13,
  home: 'arsenal',
  away: 'chelsea',
  venue: null,
  score,
});

describe('heroState', () => {
  it('is empty without a match', () => {
    expect(heroState(undefined, before).kind).toBe('empty');
  });

  it('counts down before kickoff', () => {
    expect(heroState(match('scheduled'), before).kind).toBe('countdown');
  });

  it('shows kick-off, not a negative countdown, when the data is behind', () => {
    expect(heroState(match('scheduled'), after).kind).toBe('kickoff');
    expect(heroState(match('scheduled'), Date.parse(kickoff)).kind).toBe(
      'kickoff',
    );
  });

  it('shows the score when live or at half-time', () => {
    const score = { home: 2, away: 1 };
    expect(heroState(match('live', score), after)).toMatchObject({
      kind: 'live',
      score,
    });
    expect(heroState(match('paused', score), after)).toMatchObject({
      kind: 'halftime',
      score,
    });
  });
});
