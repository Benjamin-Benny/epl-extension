// Zod mirror of contracts/schema (v1). Objects are not strict on purpose: v1 only grows
// additively, so an older extension must accept files that carry new fields.
import { z } from 'zod';

const slug = z.string().regex(/^[a-z0-9]+(-[a-z0-9]+)*$/);
const utcDateTime = z.iso.datetime();
const count = z.int().nonnegative();
const hexColor = z.string().regex(/^#[0-9A-F]{6}$/);

const fileInfoSchema = z.object({ updatedAt: utcDateTime });

export const metaSchema = z.object({
  schemaVersion: z.literal(1),
  competition: z.object({
    id: slug,
    name: z.string().min(1),
    season: z.string().regex(/^\d{4}-\d{2}$/),
  }),
  generatedAt: utcDateTime,
  source: z.string().min(1),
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
  matchday: z.int().positive().nullable(),
  home: slug,
  away: slug,
  venue: z.string().min(1).nullable(),
  score: scoreSchema.nullable(),
});

export const fixturesSchema = z.object({ matches: z.array(matchSchema) });

export const formResultSchema = z.enum(['W', 'D', 'L']);

export const standingsRowSchema = z.object({
  position: z.int().positive(),
  team: slug,
  played: count,
  won: count,
  drawn: count,
  lost: count,
  goalsFor: count,
  goalsAgainst: count,
  goalDifference: z.int(),
  points: z.int(),
  form: z.array(formResultSchema).max(5).nullable(),
});

export const standingsSchema = z.object({ rows: z.array(standingsRowSchema) });

export const teamSchema = z.object({
  slug,
  name: z.string().min(1),
  shortName: z.string().min(1),
  code: z.string().regex(/^[A-Z]{3}$/),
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
