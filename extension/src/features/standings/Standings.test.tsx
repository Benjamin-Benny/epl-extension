import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import type { StandingsRow } from '@/data/schemas';
import { COLLAPSED_ROWS, Standings } from './Standings';

const row = (
  position: number,
  form: StandingsRow['form'] = null,
): StandingsRow => ({
  position,
  team: `team-${position}`,
  played: 11,
  won: 5,
  drawn: 3,
  lost: 3,
  goalsFor: 15,
  goalsAgainst: 12,
  goalDifference: 3,
  points: 18,
  form,
});

const render = (rows: StandingsRow[]) =>
  renderToStaticMarkup(<Standings rows={rows} teams={new Map()} />);

const table = (n: number, form: StandingsRow['form'] = null) =>
  Array.from({ length: n }, (_, i) => row(i + 1, form));

describe('Standings', () => {
  it('shows the top rows until expanded', () => {
    const html = render(table(20));
    expect(html.match(/<th scope="row"/g)).toHaveLength(COLLAPSED_ROWS);
    expect(html).toContain('aria-expanded="false"');
    expect(html).toContain('Full table');
  });

  it('hides the form column when the provider has no form', () => {
    const html = render(table(20));
    expect(html).not.toContain('Form');
  });

  it('shows form oldest first, with a spoken label', () => {
    const html = render(table(20, ['L', 'D', 'W']));
    expect(html).toContain('Form');
    expect(html).toContain(
      'aria-label="Last 3, oldest first: lost, drew, won"',
    );
    const letters = [...html.matchAll(/data-result="([WDL])"/g)]
      .slice(0, 3)
      .map((m) => m[1]);
    expect(letters).toEqual(['L', 'D', 'W']);
  });

  it('marks zones only for the rows shown', () => {
    const html = render(table(20));
    expect(html).toContain('Champions League');
    expect(html).not.toContain('Relegation');
  });

  it('has no toggle for a short table', () => {
    expect(render(table(4))).not.toContain('aria-expanded');
  });
});
