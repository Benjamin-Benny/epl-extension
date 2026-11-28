import { countdownParts, describeCountdown } from '@/lib/time';
import { useNow } from '@/lib/useNow';
import styles from './Fixtures.module.css';

interface Props {
  utcKickoff: string;
}

/**
 * Days, hours, minutes and seconds to kickoff, ticking once a second. Screen readers
 * get a label that changes once a minute instead of the ticking digits.
 */
export function Countdown({ utcKickoff }: Props) {
  const now = useNow(1000);
  const msLeft = Date.parse(utcKickoff) - now;

  if (msLeft <= 0) {
    return <KickoffNotice />;
  }

  const { days, hours, minutes, seconds } = countdownParts(msLeft);
  const cells: [number, string][] = [
    ...(days > 0 ? [[days, 'Days'] as [number, string]] : []),
    [hours, 'Hrs'],
    [minutes, 'Mins'],
    [seconds, 'Secs'],
  ];

  return (
    <div className={styles.countdown}>
      <span className="visually-hidden">
        Kick-off in {describeCountdown(msLeft)}
      </span>
      <ol className={styles.cells} aria-hidden="true">
        {cells.map(([value, label]) => (
          <li key={label} className={styles.cell}>
            <span className={styles.value}>
              {String(value).padStart(2, '0')}
            </span>
            <span className={styles.unit}>{label}</span>
          </li>
        ))}
      </ol>
    </div>
  );
}

/** Shown once kickoff has passed but the data does not say the match is live yet. */
export function KickoffNotice() {
  return (
    <div className={styles.countdown}>
      <p className={styles.kickoff}>Kick-off</p>
      <p className={styles.note}>The score appears within a few minutes.</p>
    </div>
  );
}
