import { useMemo } from 'react';
import type { Team } from '@/data/schemas';
import { useCompetitionData } from '@/data/useCompetitionData';
import { Fixtures } from '@/features/fixtures/Fixtures';
import { Standings } from '@/features/standings/Standings';
import { formatAgo } from '@/lib/time';
import { useNow } from '@/lib/useNow';

export function App() {
  const { fixtures, standings, teams, status, updatedAt, retry } =
    useCompetitionData('epl');
  const now = useNow(60_000);
  const teamsBySlug = useMemo(
    () => new Map<string, Team>((teams ?? []).map((t) => [t.slug, t])),
    [teams],
  );

  return (
    <main>
      <h1>Matchday</h1>
      {status === 'loading' && <Skeleton />}
      {status === 'error' && (
        <section role="alert">
          <p>
            Couldn&apos;t load the latest football data. Check your connection.
          </p>
          <button type="button" onClick={retry}>
            Try again
          </button>
        </section>
      )}
      {fixtures && standings && (
        <>
          {status === 'stale' && updatedAt && (
            <p>
              <small>Updated {formatAgo(updatedAt, now)}</small>
            </p>
          )}
          <Fixtures matches={fixtures} teams={teamsBySlug} />
          <Standings rows={standings} teams={teamsBySlug} />
        </>
      )}
    </main>
  );
}

function Skeleton() {
  return (
    <div aria-busy="true" aria-label="Loading">
      <p>Loading fixtures…</p>
      <p>Loading table…</p>
    </div>
  );
}
