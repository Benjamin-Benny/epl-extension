import type { StandingsRow, Team } from '@/data/schemas';
import { useStoredFlag } from '@/lib/useStoredFlag';
import { Card } from '@/ui/Card';
import { TeamChip } from '@/ui/TeamChip';
import { describeForm, formatGoalDifference, zoneFor } from './format';
import styles from './Standings.module.css';

/** Rows shown before the user expands the table. */
export const COLLAPSED_ROWS = 6;

interface Props {
  rows: StandingsRow[];
  teams: Map<string, Team>;
}

/** The league table: the top six by default, all of it on request. */
export function Standings({ rows, teams }: Props) {
  const [expanded, setExpanded] = useStoredFlag('ui:tableExpanded', false);
  const shown = expanded ? rows : rows.slice(0, COLLAPSED_ROWS);
  const showForm = rows.some((r) => r.form !== null);
  const zones = new Set(shown.map((r) => zoneFor(r.position, rows.length)));
  const canExpand = rows.length > COLLAPSED_ROWS;

  return (
    <Card
      title="Table"
      className={styles.card}
      action={
        canExpand && (
          <button
            type="button"
            className={styles.toggle}
            aria-expanded={expanded}
            onClick={() => setExpanded(!expanded)}
          >
            {expanded ? 'Top 6' : 'Full table'}
          </button>
        )
      }
    >
      <div className={styles.wrap}>
        <table className={styles.table}>
          <caption className="visually-hidden">
            Premier League table
            {expanded ? '' : `, top ${COLLAPSED_ROWS}`}
          </caption>
          <colgroup>
            <col className={styles.colPos} />
            <col />
            <col className={styles.colNum} />
            <col className={`${styles.colNum} ${styles.wdl}`} />
            <col className={`${styles.colNum} ${styles.wdl}`} />
            <col className={`${styles.colNum} ${styles.wdl}`} />
            <col className={styles.colGd} />
            <col className={styles.colPts} />
            {showForm && <col className={styles.colForm} />}
          </colgroup>
          <thead>
            <tr>
              <th scope="col">
                <abbr title="Position">#</abbr>
              </th>
              <th scope="col" className={styles.teamHead}>
                Club
              </th>
              <th scope="col">
                <abbr title="Played">P</abbr>
              </th>
              <th scope="col" className={styles.wdl}>
                <abbr title="Won">W</abbr>
              </th>
              <th scope="col" className={styles.wdl}>
                <abbr title="Drawn">D</abbr>
              </th>
              <th scope="col" className={styles.wdl}>
                <abbr title="Lost">L</abbr>
              </th>
              <th scope="col">
                <abbr title="Goal difference">GD</abbr>
              </th>
              <th scope="col">
                <abbr title="Points">Pts</abbr>
              </th>
              {showForm && (
                <th scope="col" className={styles.formHead}>
                  Form
                </th>
              )}
            </tr>
          </thead>
          <tbody>
            {shown.map((r) => (
              <tr key={r.team} data-zone={zoneFor(r.position, rows.length)}>
                <td className={styles.pos}>{r.position}</td>
                <th scope="row" className={styles.team}>
                  <TeamChip slug={r.team} team={teams.get(r.team)} />
                </th>
                <td>{r.played}</td>
                <td className={styles.wdl}>{r.won}</td>
                <td className={styles.wdl}>{r.drawn}</td>
                <td className={styles.wdl}>{r.lost}</td>
                <td>{formatGoalDifference(r.goalDifference)}</td>
                <td className={styles.pts}>{r.points}</td>
                {showForm && (
                  <td className={styles.form}>
                    {r.form && r.form.length > 0 && (
                      <span aria-label={describeForm(r.form)} role="img">
                        {r.form.map((result, i) => (
                          <span
                            key={i}
                            className={styles.result}
                            data-result={result}
                            aria-hidden="true"
                          >
                            {result}
                          </span>
                        ))}
                      </span>
                    )}
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {(zones.has('champions-league') || zones.has('relegation')) && (
        <ul className={styles.legend}>
          {zones.has('champions-league') && (
            <li data-zone="champions-league">Champions League</li>
          )}
          {zones.has('relegation') && (
            <li data-zone="relegation">Relegation</li>
          )}
        </ul>
      )}
    </Card>
  );
}
