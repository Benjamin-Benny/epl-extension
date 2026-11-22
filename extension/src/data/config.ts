const DEV_DATA_BASE_URL = 'http://localhost:8787/v1';

/** Base URL of the contract files, without a trailing slash. Fixed at build time. */
export const DATA_BASE_URL = (
  import.meta.env.WXT_DATA_BASE_URL || DEV_DATA_BASE_URL
).replace(/\/+$/, '');

/** Contract path of a file for a competition, e.g. "epl/fixtures.json". Doubles as cache key. */
export const contractPath = (competition: string, file: string): string =>
  `${competition}/${file}`;
