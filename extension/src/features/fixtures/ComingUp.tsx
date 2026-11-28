import type { Match, Team } from '@/data/schemas';
import { daysFromToday, formatDay, formatTime } from '@/lib/time';
import { Card } from '@/ui/Card';
import { TeamChip } from '@/ui/TeamChip';
import styles from './Fixtures.module.css';

interface Props {
  matches: Match[];
  teams: Map<string, Team>;
  now: number;
}

/** The matches after the hero, grouped by the user's local day. */
export function ComingUp({ matches, teams, now }: Props) {
  if (matches.length === 0) return null;

  const days = new Map<number, Match[]>();
  for (const m of matches) {
    const key = daysFromToday(m.utcKickoff, now);
    days.set(key, [...(days.get(key) ?? []), m]);
  }

  return (
    <Card title="Coming up">
      {[...days.values()].map((dayMatches) => {
        const first = dayMatches[0];
        if (!first) return null;
        return (
          <section key={first.id} className={styles.day}>
            <h3 className={styles.dayHeading}>
              {formatDay(first.utcKickoff, now)}
            </h3>
            <ul className={styles.rows}>
              {dayMatches.map((m) => (
                <li key={m.id} className={styles.row}>
                  <span className={styles.when}>
                    <When match={m} />
                  </span>
                  <span className={styles.home}>
                    <TeamChip slug={m.home} team={teams.get(m.home)} />
                  </span>
                  <span className={styles.mid}>
                    {m.score ? `${m.score.home}–${m.score.away}` : 'v'}
                  </span>
                  <span className={styles.away}>
                    <TeamChip slug={m.away} team={teams.get(m.away)} />
                  </span>
                </li>
              ))}
            </ul>
          </section>
        );
      })}
    </Card>
  );
}

function When({ match }: { match: Match }) {
  switch (match.status) {
    case 'postponed':
      return <span className={styles.flag}>Postponed</span>;
    case 'live':
      return <span className={styles.liveFlag}>Live</span>;
    case 'paused':
      return <span className={styles.flag}>HT</span>;
    default:
      return (
        <time dateTime={match.utcKickoff}>{formatTime(match.utcKickoff)}</time>
      );
  }
}
