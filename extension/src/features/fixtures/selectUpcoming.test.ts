import { describe, expect, it } from 'vitest';
import type { Match } from '@/data/schemas';
import { selectFollowing, selectUpcoming } from './selectUpcoming';

const now = Date.parse('2026-11-23T20:47:00Z');

const match = (
  id: string,
  utcKickoff: string,
  status: Match['status'],
): Match => ({
  id,
  utcKickoff,
  status,
  matchday: 12,
  home: 'arsenal',
  away: 'chelsea',
  venue: null,
  score:
    status === 'scheduled' || status === 'postponed' || status === 'cancelled'
      ? null
      : { home: 0, away: 0 },
});

const ids = (ms: Match[]) => ms.map((m) => m.id);

describe('selectUpcoming', () => {
  it('skips finished, postponed and cancelled matches', () => {
    const matches = [
      match('finished', '2026-11-22T15:00:00Z', 'finished'),
      match('postponed', '2026-11-24T15:00:00Z', 'postponed'),
      match('cancelled', '2026-11-25T15:00:00Z', 'cancelled'),
      match('next', '2026-11-28T15:00:00Z', 'scheduled'),
    ];
    expect(ids(selectUpcoming(matches, now, 3))).toEqual(['next']);
  });

  it('puts live and paused matches first and limits the count', () => {
    const matches = [
      match('live', '2026-11-23T19:30:00Z', 'live'),
      match('paused', '2026-11-23T20:00:00Z', 'paused'),
      match('a', '2026-11-28T12:30:00Z', 'scheduled'),
      match('b', '2026-11-28T15:00:00Z', 'scheduled'),
    ];
    expect(ids(selectUpcoming(matches, now, 3))).toEqual([
      'live',
      'paused',
      'a',
    ]);
  });

  it('keeps a scheduled match that just kicked off but drops long-past ones', () => {
    const matches = [
      match('long-ago', '2026-11-23T12:00:00Z', 'scheduled'),
      match('just-started', '2026-11-23T20:30:00Z', 'scheduled'),
    ];
    expect(ids(selectUpcoming(matches, now, 3))).toEqual(['just-started']);
  });

  it('returns nothing in an empty week such as an international break', () => {
    const matches = [match('done', '2026-11-16T15:00:00Z', 'finished')];
    expect(selectUpcoming(matches, now, 3)).toEqual([]);
    expect(selectUpcoming([], now, 3)).toEqual([]);
  });
});

describe('selectFollowing', () => {
  const hero = match('hero', '2026-11-28T12:30:00Z', 'scheduled');

  it('lists later matches without the hero, including postponed ones', () => {
    const matches = [
      match('finished', '2026-11-22T15:00:00Z', 'finished'),
      hero,
      match('postponed', '2026-11-28T15:00:00Z', 'postponed'),
      match('next', '2026-11-28T17:30:00Z', 'scheduled'),
      match('cancelled', '2026-11-29T14:00:00Z', 'cancelled'),
      match('later', '2026-11-29T16:30:00Z', 'scheduled'),
      match('too-late', '2026-11-30T20:00:00Z', 'scheduled'),
    ];
    expect(ids(selectFollowing(matches, hero, now, 3))).toEqual([
      'postponed',
      'next',
      'later',
    ]);
  });

  it('drops postponed matches whose original kickoff has passed', () => {
    const matches = [
      hero,
      match('old-postponed', '2026-11-22T15:00:00Z', 'postponed'),
    ];
    expect(selectFollowing(matches, hero, now, 3)).toEqual([]);
  });
});
