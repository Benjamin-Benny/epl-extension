import { useCallback, useEffect, useState } from 'react';
import { MAX_AGE_MS } from './cache';
import {
  deriveStatus,
  EMPTY_BUNDLE,
  readBundle,
  revalidateBundle,
  type Status,
} from './competition';
import type { Match, StandingsRow, Team } from './schemas';

export interface CompetitionData {
  fixtures: Match[] | null;
  standings: StandingsRow[] | null;
  teams: Team[] | null;
  status: Status;
  /** When the backend generated the data shown (meta.generatedAt), if known. */
  updatedAt: string | null;
  retry: () => void;
}

/**
 * Paints from the cache first, then refreshes in the background, and again every
 * MAX_AGE_MS while the tab stays open.
 */
export function useCompetitionData(competition: string): CompetitionData {
  const [bundle, setBundle] = useState(EMPTY_BUNDLE);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(true);
  const [checkedAt, setCheckedAt] = useState(0);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let cancelled = false;

    async function cycle() {
      const cached = await readBundle(competition);
      if (cancelled) return;
      setBundle(cached);
      const result = await revalidateBundle(competition, cached);
      if (cancelled) return;
      setBundle(result.bundle);
      setError(result.error);
      setPending(false);
      setCheckedAt(Date.now());
    }

    void cycle();
    const id = setInterval(() => void cycle(), MAX_AGE_MS);
    return () => {
      cancelled = true;
      clearInterval(id);
    };
  }, [competition, attempt]);

  const retry = useCallback(() => {
    setPending(true);
    setAttempt((n) => n + 1);
  }, []);

  return {
    fixtures: bundle.fixtures?.data.matches ?? null,
    standings: bundle.standings?.data.rows ?? null,
    teams: bundle.teams?.data.teams ?? null,
    status: deriveStatus(bundle, error, pending, checkedAt),
    updatedAt: bundle.meta?.data.generatedAt ?? null,
    retry,
  };
}
