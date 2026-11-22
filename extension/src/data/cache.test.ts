import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fakeBrowser } from 'wxt/testing/fake-browser';
import { browser } from 'wxt/browser';
import standingsJson from '../../../contracts/examples/standings.json';
import { MAX_AGE_MS, readCache, revalidate, type Cached } from './cache';
import { DATA_BASE_URL } from './config';
import { standingsSchema, type Standings } from './schemas';

const path = 'epl/standings.json';
const key = `cache:${path}`;
const now = Date.parse('2026-11-23T20:47:00Z');
const golden = standingsSchema.parse(standingsJson);

function mockFetch(
  respond: (url: string, init?: RequestInit) => Promise<Response>,
) {
  const fetchMock = vi.fn(respond);
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

const jsonResponse = (body: unknown, status = 200) =>
  Promise.resolve(new Response(JSON.stringify(body), { status }));

async function seed(fetchedAt: number): Promise<Cached<Standings>> {
  const entry = { data: golden, fetchedAt };
  await browser.storage.local.set({ [key]: entry });
  return entry;
}

const stored = async () => (await browser.storage.local.get(key))[key];

beforeEach(() => {
  fakeBrowser.reset();
  vi.unstubAllGlobals();
});

describe('readCache', () => {
  it('returns null when nothing is cached', async () => {
    expect(await readCache(path, standingsSchema)).toBeNull();
  });

  it('returns the cached entry', async () => {
    const entry = await seed(now);
    expect(await readCache(path, standingsSchema)).toEqual(entry);
  });

  it('ignores an entry that no longer matches the schema', async () => {
    await browser.storage.local.set({
      [key]: { data: { rows: 'nope' }, fetchedAt: now },
    });
    expect(await readCache(path, standingsSchema)).toBeNull();
  });

  it('treats a storage failure as a miss', async () => {
    vi.spyOn(browser.storage.local, 'get').mockRejectedValueOnce(
      new Error('storage gone'),
    );
    expect(await readCache(path, standingsSchema)).toBeNull();
  });
});

describe('revalidate', () => {
  it('serves a fresh cache without fetching', async () => {
    const fetchMock = mockFetch(() => jsonResponse(golden));
    const entry = await seed(now - MAX_AGE_MS + 1000);

    const result = await revalidate(path, standingsSchema, entry, now);

    expect(result).toEqual({ entry, error: null });
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('refreshes a stale cache and writes it back', async () => {
    const newer = { rows: golden.rows.slice().reverse() };
    const fetchMock = mockFetch(() => jsonResponse(newer));
    const entry = await seed(now - MAX_AGE_MS - 1);

    const result = await revalidate(path, standingsSchema, entry, now);

    expect(fetchMock).toHaveBeenCalledWith(
      `${DATA_BASE_URL}/${path}`,
      expect.anything(),
    );
    expect(result.error).toBeNull();
    expect(result.entry).toEqual({ data: newer, fetchedAt: now });
    expect(await stored()).toEqual({ data: newer, fetchedAt: now });
  });

  it('fetches when nothing is cached', async () => {
    mockFetch(() => jsonResponse(golden));
    const result = await revalidate(path, standingsSchema, null, now);
    expect(result.entry).toEqual({ data: golden, fetchedAt: now });
  });

  it('keeps serving the cache when the network fails', async () => {
    mockFetch(() => Promise.reject(new TypeError('Failed to fetch')));
    const entry = await seed(now - 2 * MAX_AGE_MS);

    const result = await revalidate(path, standingsSchema, entry, now);

    expect(result.entry).toEqual(entry);
    expect(result.error).toContain('Failed to fetch');
    expect(await stored()).toEqual(entry);
  });

  it('keeps serving the cache on an HTTP error', async () => {
    mockFetch(() => jsonResponse({}, 503));
    const entry = await seed(now - 2 * MAX_AGE_MS);

    const result = await revalidate(path, standingsSchema, entry, now);

    expect(result).toEqual({ entry, error: `${path}: HTTP 503` });
  });

  it('rejects data that fails the schema and keeps the cache', async () => {
    mockFetch(() => jsonResponse({ rows: [{ position: 'first' }] }));
    const entry = await seed(now - 2 * MAX_AGE_MS);

    const result = await revalidate(path, standingsSchema, entry, now);

    expect(result.entry).toEqual(entry);
    expect(result.error).toContain('invalid data');
    expect(await stored()).toEqual(entry);
  });

  it('rejects a body that is not JSON', async () => {
    mockFetch(() =>
      Promise.resolve(new Response('<html>oops</html>', { status: 200 })),
    );
    const result = await revalidate(path, standingsSchema, null, now);
    expect(result).toEqual({
      entry: null,
      error: expect.stringContaining(path),
    });
    expect(await stored()).toBeUndefined();
  });

  it('times out a request that hangs', async () => {
    vi.useFakeTimers();
    mockFetch(
      (_url, init) =>
        new Promise((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () =>
            reject(new DOMException('aborted', 'AbortError')),
          );
        }),
    );
    const pending = revalidate(path, standingsSchema, null, now);
    await vi.advanceTimersByTimeAsync(5000);
    expect(await pending).toEqual({ entry: null, error: `${path}: timed out` });
    vi.useRealTimers();
  });
});
