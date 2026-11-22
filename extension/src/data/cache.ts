// Stale-while-revalidate over browser.storage.local (chrome.storage.local in Chrome).
// Entries are keyed by contract path, so a new competition needs no code here.
import { browser } from 'wxt/browser';
import type { z } from 'zod/mini';
import { fetchJson } from './client';

export const MAX_AGE_MS = 5 * 60 * 1000;

export interface Cached<T> {
  data: T;
  /** When this copy was fetched (ms since epoch). */
  fetchedAt: number;
}

export interface Revalidated<T> {
  /** The newest good data we have: fresh from the network, or the cache. */
  entry: Cached<T> | null;
  /** Set when a refresh was needed and failed. */
  error: string | null;
}

const storageKey = (path: string) => `cache:${path}`;

/** Returns the cached copy of `path`, or null if missing or no longer valid. */
export async function readCache<T>(
  path: string,
  schema: z.ZodMiniType<T>,
): Promise<Cached<T> | null> {
  const key = storageKey(path);
  let stored: unknown;
  try {
    stored = (await browser.storage.local.get(key))[key];
  } catch {
    return null; // storage unavailable: the cache is an optimisation, carry on without it
  }
  if (
    typeof stored !== 'object' ||
    stored === null ||
    !('fetchedAt' in stored)
  ) {
    return null;
  }
  const { fetchedAt, data } = stored as { fetchedAt: unknown; data: unknown };
  const parsed = schema.safeParse(data);
  // Data cached by an older build may not match today's schema: treat it as a miss.
  return typeof fetchedAt === 'number' && parsed.success
    ? { data: parsed.data, fetchedAt }
    : null;
}

export const isFresh = (entry: Cached<unknown>, now: number): boolean =>
  now - entry.fetchedAt < MAX_AGE_MS;

/**
 * Returns `cached` if it is fresh. Otherwise fetches `path` and caches the result. On
 * failure the old entry is returned untouched: an error never replaces good data.
 */
export async function revalidate<T>(
  path: string,
  schema: z.ZodMiniType<T>,
  cached: Cached<T> | null,
  now: number = Date.now(),
): Promise<Revalidated<T>> {
  if (cached && isFresh(cached, now)) {
    return { entry: cached, error: null };
  }
  const result = await fetchJson(path, schema);
  if (!result.ok) {
    return { entry: cached, error: result.error };
  }
  const entry: Cached<T> = { data: result.data, fetchedAt: now };
  try {
    await browser.storage.local.set({ [storageKey(path)]: entry });
  } catch {
    // Quota or storage failure: still show the fresh data, just without caching it.
  }
  return { entry, error: null };
}
