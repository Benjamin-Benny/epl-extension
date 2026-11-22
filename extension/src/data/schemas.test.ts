import { describe, expect, it } from 'vitest';
import fixturesJson from '../../../contracts/examples/fixtures.json';
import metaJson from '../../../contracts/examples/meta.json';
import standingsJson from '../../../contracts/examples/standings.json';
import teamsJson from '../../../contracts/examples/teams.json';
import {
  fixturesSchema,
  metaSchema,
  standingsSchema,
  teamsSchema,
} from './schemas';

describe('golden files', () => {
  it('parses meta.json', () => {
    expect(metaSchema.parse(metaJson).competition.id).toBe('epl');
  });

  it('parses fixtures.json', () => {
    expect(fixturesSchema.parse(fixturesJson).matches.length).toBeGreaterThan(
      0,
    );
  });

  it('parses standings.json', () => {
    expect(standingsSchema.parse(standingsJson).rows).toHaveLength(20);
  });

  it('parses teams.json', () => {
    expect(teamsSchema.parse(teamsJson).teams).toHaveLength(20);
  });
});

describe('schemas', () => {
  const match = fixturesSchema.parse(fixturesJson).matches[0];

  it('rejects non-UTC times', () => {
    const result = fixturesSchema.safeParse({
      matches: [{ ...match, utcKickoff: '2026-11-21T15:00:00+01:00' }],
    });
    expect(result.success).toBe(false);
  });

  it('rejects a missing nullable key', () => {
    const withoutVenue: Record<string, unknown> = { ...match };
    delete withoutVenue.venue;
    expect(fixturesSchema.safeParse({ matches: [withoutVenue] }).success).toBe(
      false,
    );
  });

  it('accepts additive fields', () => {
    const result = metaSchema.parse({ ...metaJson, newField: true });
    expect(result).not.toHaveProperty('newField');
  });
});
