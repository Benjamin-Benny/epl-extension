import { useMemo } from 'react';
import type { Match, Team } from '@/data/schemas';
import { formatKickoff } from '@/lib/time';
import { useNow } from '@/lib/useNow';
import { Countdown } from './Countdown';
import { selectUpcoming } from './selectUpcoming';

interface Props {
  matches: Match[];
  teams: Map<string, Team>;
}

export function Fixtures({ matches, teams }: Props) {
  const now = useNow(60_000);
  const upcoming = useMemo(
    () => selectUpcoming(matches, now, 3),
    [matches, now],
  );
  const name = (slug: string) => teams.get(slug)?.shortName ?? slug;
  const [next] = upcoming;

  if (!next) {
    return (
      <section aria-labelledby="fixtures-heading">
        <h2 id="fixtures-heading">Next matches</h2>
        <p>No matches in the next 30 days.</p>
      </section>
    );
  }

  return (
    <section aria-labelledby="fixtures-heading">
      <h2 id="fixtures-heading">Next matches</h2>
      <p>
        {name(next.home)} v {name(next.away)}:{' '}
        <Countdown
          key={next.id}
          utcKickoff={next.utcKickoff}
          live={next.status === 'live' || next.status === 'paused'}
        />
      </p>
      <ol>
        {upcoming.map((m) => (
          <li key={m.id}>
            {name(m.home)} {m.score ? `${m.score.home}–${m.score.away}` : 'v'}{' '}
            {name(m.away)}
            {' · '}
            <time dateTime={m.utcKickoff}>{formatKickoff(m.utcKickoff)}</time>
            {m.status === 'paused' && ' · HT'}
          </li>
        ))}
      </ol>
    </section>
  );
}
