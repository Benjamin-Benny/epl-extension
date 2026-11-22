// Validates JSON files against contracts/schema: the golden files in contracts/examples
// by default, or the files in the directory given as the first argument (e.g. an ingest
// run's out/v1/epl). Run with `pnpm contracts [dir]` (Node strips the types natively).
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import process from 'node:process';
import { Ajv2020 } from 'ajv/dist/2020.js';
import addFormats from 'ajv-formats';

const contractsDir = join(import.meta.dirname, '..', '..', 'contracts');
const dataDir = process.argv[2] ?? join(contractsDir, 'examples');
const readJson = (path: string): unknown =>
  JSON.parse(readFileSync(path, 'utf8'));

const ajv = new Ajv2020({ allErrors: true, strict: true });
addFormats.default(ajv);

const schemaFiles = readdirSync(join(contractsDir, 'schema')).filter((f) =>
  f.endsWith('.schema.json'),
);
let failed = false;

for (const schemaFile of schemaFiles) {
  const name = schemaFile.replace('.schema.json', '');
  const validate = ajv.compile(
    readJson(join(contractsDir, 'schema', schemaFile)) as object,
  );
  if (validate(readJson(join(dataDir, `${name}.json`)))) {
    console.log(`ok    ${name}.json`);
  } else {
    failed = true;
    console.error(`FAIL  ${name}.json`);
    for (const err of validate.errors ?? []) {
      console.error(`      ${err.instancePath || '/'} ${err.message ?? ''}`);
    }
  }
}

if (schemaFiles.length === 0) {
  console.error('no schemas found');
  failed = true;
}
process.exit(failed ? 1 : 0);
