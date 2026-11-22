import { describe, expect, it } from 'vitest';
import fixturesJson from '../../../contracts/examples/fixtures.json';
import metaJson from '../../../contracts/examples/meta.json';
import standingsJson from '../../../contracts/examples/standings.json';
import teamsJson from '../../../contracts/examples/teams.json';
import {
  deriveStatus,
  EMPTY_BUNDLE,
  STALE_AFTER_MS,
  type Bundle,
} from './competition';
import {
  fixturesSchema,
  metaSchema,
  standingsSchema,
  teamsSchema,
} from './schemas';

const generatedAt = Date.parse(metaJson.generatedAt);
const full: Bundle = {
  meta: { data: metaSchema.parse(metaJson), fetchedAt: generatedAt },
  fixtures: {
    data: fixturesSchema.parse(fixturesJson),
    fetchedAt: generatedAt,
  },
  standings: {
    data: standingsSchema.parse(standingsJson),
    fetchedAt: generatedAt,
  },
  teams: { data: teamsSchema.parse(teamsJson), fetchedAt: generatedAt },
};

describe('deriveStatus', () => {
  it.each([
    [
      'loading with no data while fetching',
      EMPTY_BUNDLE,
      null,
      true,
      0,
      'loading',
    ],
    [
      'error with no data after a failed fetch',
      EMPTY_BUNDLE,
      'offline',
      false,
      0,
      'error',
    ],
    ['ready with fresh data', full, null, false, generatedAt + 60_000, 'ready'],
    [
      'stale when the refresh failed',
      full,
      'offline',
      false,
      generatedAt + 60_000,
      'stale',
    ],
    [
      'stale when the data itself is old',
      full,
      null,
      false,
      generatedAt + STALE_AFTER_MS + 1,
      'stale',
    ],
    [
      'loading when one file is missing',
      { ...full, teams: null },
      null,
      true,
      0,
      'loading',
    ],
  ] as const)('%s', (_name, bundle, error, pending, now, want) => {
    expect(deriveStatus(bundle, error, pending, now)).toBe(want);
  });
});
