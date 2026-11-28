import { useMemo } from 'react';
import type { Match, Team } from '@/data/schemas';
import { useNow } from '@/lib/useNow';
import { ComingUp } from './ComingUp';
import { heroState } from './heroState';
import { MatchHero } from './MatchHero';
import { selectFollowing, selectUpcoming } from './selectUpcoming';

interface Props {
  matches: Match[];
  teams: Map<string, Team>;
}

/** The next match as a hero, then the following three. */
export function Fixtures({ matches, teams }: Props) {
  const now = useNow(60_000);
  const { hero, following } = useMemo(() => {
    const [next] = selectUpcoming(matches, now, 1);
    return {
      hero: next,
      following: next ? selectFollowing(matches, next, now, 3) : [],
    };
  }, [matches, now]);

  return (
    <>
      <MatchHero state={heroState(hero, now)} teams={teams} now={now} />
      <ComingUp matches={following} teams={teams} now={now} />
    </>
  );
}
