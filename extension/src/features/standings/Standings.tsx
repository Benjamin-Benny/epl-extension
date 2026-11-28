import type { StandingsRow, Team } from '@/data/schemas';
import { Card } from '@/ui/Card';
import styles from './Standings.module.css';

interface Props {
  rows: StandingsRow[];
  teams: Map<string, Team>;
}

export function Standings({ rows, teams }: Props) {
  const showForm = rows.some((r) => r.form !== null);
  return (
    <Card title="Table">
      <table className={styles.table}>
        <thead>
          <tr>
            <th scope="col">#</th>
            <th scope="col">Team</th>
            <th scope="col" title="Played">
              P
            </th>
            <th scope="col" title="Won">
              W
            </th>
            <th scope="col" title="Drawn">
              D
            </th>
            <th scope="col" title="Lost">
              L
            </th>
            <th scope="col" title="Goal difference">
              GD
            </th>
            <th scope="col" title="Points">
              Pts
            </th>
            {showForm && <th scope="col">Form</th>}
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => {
            const team = teams.get(r.team);
            return (
              <tr key={r.team}>
                <td>{r.position}</td>
                <th scope="row">
                  <abbr title={team?.name}>{team?.shortName ?? r.team}</abbr>
                </th>
                <td>{r.played}</td>
                <td>{r.won}</td>
                <td>{r.drawn}</td>
                <td>{r.lost}</td>
                <td>
                  {r.goalDifference > 0
                    ? `+${r.goalDifference}`
                    : r.goalDifference}
                </td>
                <td>{r.points}</td>
                {showForm && <td>{r.form?.join(' ') ?? ''}</td>}
              </tr>
            );
          })}
        </tbody>
      </table>
    </Card>
  );
}
