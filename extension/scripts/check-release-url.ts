// Refuses a store build whose data URL is missing or not https. Without it the
// bundle silently falls back to the localhost dev server (src/data/config.ts).
const url = process.env.WXT_DATA_BASE_URL ?? '';

if (!url.startsWith('https://')) {
  console.error(
    'zip: set WXT_DATA_BASE_URL to the public https data URL, e.g.\n' +
      '  make build WXT_DATA_BASE_URL=https://data.example.com/v1',
  );
  process.exit(1);
}
