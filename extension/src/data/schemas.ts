// Zod mirror of contracts/schema (v1). Objects are not strict on purpose: v1 only grows
// additively, so an older extension must accept files that carry new fields.
// Uses zod/mini (same validation, tree-shakable) to keep the new tab bundle small.
import { z } from 'zod/mini';

const slug = z.string().check(z.regex(/^[a-z0-9]+(-[a-z0-9]+)*$/));
const utcDateTime = z.iso.datetime();
const count = z.int().check(z.nonnegative());
const hexColor = z.string().check(z.regex(/^#[0-9A-F]{6}$/));

const fileInfoSchema = z.object({ updatedAt: utcDateTime });

export const metaSchema = z.object({
  schemaVersion: z.literal(1),
  competition: z.object({
    id: slug,
    name: z.string().check(z.minLength(1)),
    season: z.string().check(z.regex(/^\d{4}-\d{2}$/)),
  }),
  generatedAt: utcDateTime,
  source: z.string().check(z.minLength(1)),
  files: z.object({
    fixtures: fileInfoSchema,
    standings: fileInfoSchema,
    teams: fileInfoSchema,
  }),
});

export const matchStatusSchema = z.enum([
  'scheduled',
  'live',
  'paused',
  'finished',
  'postponed',
  'cancelled',
]);

export const scoreSchema = z.object({ home: count, away: count });

export const matchSchema = z.object({
  id: slug,
  utcKickoff: utcDateTime,
  status: matchStatusSchema,
  matchday: z.nullable(z.int().check(z.positive())),
  home: slug,
  away: slug,
  venue: z.nullable(z.string().check(z.minLength(1))),
  score: z.nullable(scoreSchema),
});

export const fixturesSchema = z.object({ matches: z.array(matchSchema) });

export const formResultSchema = z.enum(['W', 'D', 'L']);

export const standingsRowSchema = z.object({
  position: z.int().check(z.positive()),
  team: slug,
  played: count,
  won: count,
  drawn: count,
  lost: count,
  goalsFor: count,
  goalsAgainst: count,
  goalDifference: z.int(),
  points: z.int(),
  form: z.nullable(z.array(formResultSchema).check(z.maxLength(5))),
});

export const standingsSchema = z.object({ rows: z.array(standingsRowSchema) });

export const teamSchema = z.object({
  slug,
  name: z.string().check(z.minLength(1)),
  shortName: z.string().check(z.minLength(1)),
  code: z.string().check(z.regex(/^[A-Z]{3}$/)),
  colors: z.object({ primary: hexColor, secondary: hexColor, text: hexColor }),
});

export const teamsSchema = z.object({ teams: z.array(teamSchema) });

export type Meta = z.infer<typeof metaSchema>;
export type MatchStatus = z.infer<typeof matchStatusSchema>;
export type Score = z.infer<typeof scoreSchema>;
export type Match = z.infer<typeof matchSchema>;
export type Fixtures = z.infer<typeof fixturesSchema>;
export type FormResult = z.infer<typeof formResultSchema>;
export type StandingsRow = z.infer<typeof standingsRowSchema>;
export type Standings = z.infer<typeof standingsSchema>;
export type Team = z.infer<typeof teamSchema>;
export type Teams = z.infer<typeof teamsSchema>;
