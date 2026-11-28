import type { CSSProperties } from 'react';
import type { Team } from '@/data/schemas';
import styles from './TeamChip.module.css';

interface Props {
  slug: string;
  /** Undefined when teams.json is missing or does not know the slug yet. */
  team: Team | undefined;
  label?: 'name' | 'shortName' | 'code';
}

/** A team as a club-colour bar plus its name. The name is text, never colour alone. */
export function TeamChip({ slug, team, label = 'shortName' }: Props) {
  const style = team
    ? ({
        '--team-primary': team.colors.primary,
        '--team-secondary': team.colors.secondary,
      } as CSSProperties)
    : undefined;
  return (
    <span className={styles.chip} style={style}>
      <span className={styles.bar} aria-hidden="true" />
      <span className={styles.name} title={team?.name}>
        {team ? team[label] : slug}
      </span>
    </span>
  );
}
