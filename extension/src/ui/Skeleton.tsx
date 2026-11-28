import styles from './Skeleton.module.css';

interface Props {
  width?: string;
  height: string;
}

/** A placeholder block with the size of the content it stands in for. */
export function Skeleton({ width = '100%', height }: Props) {
  return (
    <span
      className={styles.skeleton}
      style={{ width, height }}
      aria-hidden="true"
    />
  );
}
