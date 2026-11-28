import { useMemo } from 'react';
import type { Team } from '@/data/schemas';
import { useCompetitionData } from '@/data/useCompetitionData';
import { Fixtures } from '@/features/fixtures/Fixtures';
import { Standings } from '@/features/standings/Standings';
import { formatAgo } from '@/lib/time';
import { useNow } from '@/lib/useNow';
import { Card } from '@/ui/Card';
import { Skeleton } from '@/ui/Skeleton';
import styles from './App.module.css';

export function App() {
  const { fixtures, standings, teams, status, updatedAt, retry } =
    useCompetitionData('epl');
  const now = useNow(60_000);
  const teamsBySlug = useMemo(
    () => new Map<string, Team>((teams ?? []).map((t) => [t.slug, t])),
    [teams],
  );
  const loading = status === 'loading';

  return (
    <div className={styles.page}>
      <div className={styles.scene} aria-hidden="true" />
      <main className={styles.main}>
        <h1 className="visually-hidden">Matchday: Premier League</h1>
        {status === 'error' && (
          <Card title="Couldn't load the latest data" hideTitle>
            <div className={styles.alert} role="alert">
              <p className={styles.alertText}>
                Couldn&apos;t load the latest football data. Check your
                connection.
              </p>
              <button type="button" className={styles.retry} onClick={retry}>
                Try again
              </button>
            </div>
          </Card>
        )}
        {loading && (
          <Card title="Next matches">
            <div className={styles.skeletonStack} aria-busy="true">
              <Skeleton height="3.5rem" />
              <Skeleton height="1.25rem" width="70%" />
              <Skeleton height="1.25rem" width="70%" />
            </div>
          </Card>
        )}
        {fixtures && <Fixtures matches={fixtures} teams={teamsBySlug} />}
        {status === 'stale' && updatedAt && (
          <p className={styles.updated}>Updated {formatAgo(updatedAt, now)}</p>
        )}
      </main>
      <aside className={styles.side} aria-label="League table">
        {loading && (
          <Card title="Table">
            <div className={styles.skeletonStack} aria-busy="true">
              {Array.from({ length: 10 }, (_, i) => (
                <Skeleton key={i} height="1.25rem" />
              ))}
            </div>
          </Card>
        )}
        {standings && <Standings rows={standings} teams={teamsBySlug} />}
      </aside>
    </div>
  );
}
