// Loads every contract file for a competition through the SWR cache, and derives one
// status for the UI.
import { readCache, revalidate, type Cached } from './cache';
import { contractPath } from './config';
import {
  fixturesSchema,
  metaSchema,
  standingsSchema,
  teamsSchema,
  type Fixtures,
  type Meta,
  type Standings,
  type Teams,
} from './schemas';

/** Data older than this (by meta.generatedAt) is shown as stale even if fetching works. */
export const STALE_AFTER_MS = 60 * 60 * 1000;

export interface Bundle {
  meta: Cached<Meta> | null;
  fixtures: Cached<Fixtures> | null;
  standings: Cached<Standings> | null;
  teams: Cached<Teams> | null;
}

export const EMPTY_BUNDLE: Bundle = {
  meta: null,
  fixtures: null,
  standings: null,
  teams: null,
};

export type Status = 'loading' | 'ready' | 'stale' | 'error';

/** Reads every file from the cache only. Fast: used for the first paint. */
export async function readBundle(competition: string): Promise<Bundle> {
  const [meta, fixtures, standings, teams] = await Promise.all([
    readCache(contractPath(competition, 'meta.json'), metaSchema),
    readCache(contractPath(competition, 'fixtures.json'), fixturesSchema),
    readCache(contractPath(competition, 'standings.json'), standingsSchema),
    readCache(contractPath(competition, 'teams.json'), teamsSchema),
  ]);
  return { meta, fixtures, standings, teams };
}

/** Refreshes the stale files in `bundle`. Returns the newest data and the first error. */
export async function revalidateBundle(
  competition: string,
  bundle: Bundle,
  now: number = Date.now(),
): Promise<{ bundle: Bundle; error: string | null }> {
  const [meta, fixtures, standings, teams] = await Promise.all([
    revalidate(
      contractPath(competition, 'meta.json'),
      metaSchema,
      bundle.meta,
      now,
    ),
    revalidate(
      contractPath(competition, 'fixtures.json'),
      fixturesSchema,
      bundle.fixtures,
      now,
    ),
    revalidate(
      contractPath(competition, 'standings.json'),
      standingsSchema,
      bundle.standings,
      now,
    ),
    revalidate(
      contractPath(competition, 'teams.json'),
      teamsSchema,
      bundle.teams,
      now,
    ),
  ]);
  return {
    bundle: {
      meta: meta.entry,
      fixtures: fixtures.entry,
      standings: standings.entry,
      teams: teams.entry,
    },
    error: meta.error ?? fixtures.error ?? standings.error ?? teams.error,
  };
}

/**
 * loading: nothing to show yet. error: nothing to show and fetching failed.
 * stale: showing data, but the last refresh failed or the data itself is old.
 */
export function deriveStatus(
  bundle: Bundle,
  error: string | null,
  pending: boolean,
  now: number,
): Status {
  const hasData =
    bundle.fixtures !== null &&
    bundle.standings !== null &&
    bundle.teams !== null;
  if (!hasData) {
    return pending ? 'loading' : 'error';
  }
  const generatedAt = bundle.meta
    ? Date.parse(bundle.meta.data.generatedAt)
    : 0;
  if (error !== null || now - generatedAt > STALE_AFTER_MS) {
    return 'stale';
  }
  return 'ready';
}
