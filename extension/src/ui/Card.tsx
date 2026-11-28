import { useId, type ReactNode } from 'react';
import styles from './Card.module.css';

interface Props {
  title: string;
  /** Hide the heading visually but keep it for screen readers. */
  hideTitle?: boolean;
  className?: string;
  /** A control shown beside the heading, e.g. a toggle. */
  action?: ReactNode;
  children: ReactNode;
}

/** A translucent surface over the background scene, labelled by its heading. */
export function Card({
  title,
  hideTitle = false,
  className,
  action,
  children,
}: Props) {
  const headingId = useId();
  return (
    <section
      aria-labelledby={headingId}
      className={className ? `${styles.card} ${className}` : styles.card}
    >
      <div className={styles.header}>
        <h2
          id={headingId}
          className={hideTitle ? 'visually-hidden' : styles.heading}
        >
          {title}
        </h2>
        {action}
      </div>
      {children}
    </section>
  );
}
