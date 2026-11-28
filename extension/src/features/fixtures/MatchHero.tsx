import type { CSSProperties } from 'react';
import type { Score, Team } from '@/data/schemas';
import { formatDay, formatTimeWithZone } from '@/lib/time';
import { Card } from '@/ui/Card';
import { Countdown, KickoffNotice } from './Countdown';
import styles from './Fixtures.module.css';
import type { HeroState } from './heroState';

interface Props {
  state: HeroState;
  teams: Map<string, Team>;
  now: number;
}

/** The next match, large: a countdown before kickoff, the score once it is live. */
export function MatchHero({ state, teams, now }: Props) {
  if (state.kind === 'empty') {
    return (
      <Card title="Next match">
        <p className={styles.empty}>
          No Premier League matches in the next 30 days.
        </p>
      </Card>
    );
  }

  const { match } = state;
  return (
    <Card title="Next match" className={styles.hero}>
      <div className={styles.matchup}>
        <HeroTeam slug={match.home} team={teams.get(match.home)} />
        <span className={styles.versus} aria-label="versus">
          v
        </span>
        <HeroTeam slug={match.away} team={teams.get(match.away)} />
      </div>
      {state.kind === 'countdown' && (
        <Countdown key={match.id} utcKickoff={match.utcKickoff} />
      )}
      {state.kind === 'kickoff' && <KickoffNotice />}
      {(state.kind === 'live' || state.kind === 'halftime') && (
        <LiveScore score={state.score} halftime={state.kind === 'halftime'} />
      )}
      <p className={styles.meta}>
        <time dateTime={match.utcKickoff}>
          {formatDay(match.utcKickoff, now)},{' '}
          {formatTimeWithZone(match.utcKickoff)}
        </time>
        {match.matchday !== null && <span>Matchday {match.matchday}</span>}
        {match.venue && <span>{match.venue}</span>}
      </p>
    </Card>
  );
}

function HeroTeam({ slug, team }: { slug: string; team: Team | undefined }) {
  const style = team
    ? ({ '--team-primary': team.colors.primary } as CSSProperties)
    : undefined;
  return (
    <span className={styles.heroTeam} style={style}>
      {team?.name ?? slug}
    </span>
  );
}

function LiveScore({
  score,
  halftime,
}: {
  score: Score | null;
  halftime: boolean;
}) {
  return (
    <div className={styles.countdown}>
      <p className={styles.score}>
        {score ? (
          <>
            {score.home}
            <span aria-hidden="true"> – </span>
            <span className="visually-hidden"> to </span>
            {score.away}
          </>
        ) : (
          'Under way'
        )}
      </p>
      <p className={halftime ? styles.statusPill : styles.livePill}>
        {halftime ? 'Half-time' : 'Live'}
      </p>
    </div>
  );
}
