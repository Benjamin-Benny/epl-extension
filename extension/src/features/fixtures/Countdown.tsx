import { formatCountdown } from '@/lib/time';
import { useNow } from '@/lib/useNow';

interface Props {
  utcKickoff: string;
  /** The provider already reports the match as under way. */
  live: boolean;
}

/** Counts down to kickoff once a second; shows LIVE from kickoff on. */
export function Countdown({ utcKickoff, live }: Props) {
  const kickoff = Date.parse(utcKickoff);
  const now = useNow(1000);
  const started = live || now >= kickoff;

  if (started) {
    return <strong aria-live="polite">LIVE</strong>;
  }
  return (
    <time dateTime={utcKickoff} aria-label="Time to kickoff">
      {formatCountdown(kickoff - now)}
    </time>
  );
}
