import type { FormResult } from '@/data/schemas';

/**
 * Table zones by position. UEFA coefficients and cup winners change the number of
 * European places each season and our data does not carry them, so this marks only
 * the usual Champions League places and the three relegation places.
 */
export const ZONES = { championsLeague: 4, relegation: 3 } as const;

export type Zone = 'champions-league' | 'relegation';

export function zoneFor(position: number, teamCount: number): Zone | null {
  if (position <= ZONES.championsLeague) return 'champions-league';
  if (position > teamCount - ZONES.relegation) return 'relegation';
  return null;
}

/** "+5", "0" or "−3" (a real minus sign, which lines up with the plus). */
export function formatGoalDifference(gd: number): string {
  if (gd > 0) return `+${gd}`;
  if (gd < 0) return `−${Math.abs(gd)}`;
  return '0';
}

const FORM_WORDS: Record<FormResult, string> = {
  W: 'won',
  D: 'drew',
  L: 'lost',
};

/** "Last 5, oldest first: won, drew, lost, won, won" for screen readers. */
export function describeForm(form: FormResult[]): string {
  return `Last ${form.length}, oldest first: ${form.map((r) => FORM_WORDS[r]).join(', ')}`;
}
