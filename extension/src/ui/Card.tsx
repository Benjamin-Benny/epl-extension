import { useId, type ReactNode } from 'react';
import styles from './Card.module.css';

interface Props {
  title: string;
  /** Hide the heading visually but keep it for screen readers. */
  hideTitle?: boolean;
  className?: string;
  children: ReactNode;
}

/** A translucent surface over the background scene, labelled by its heading. */
export function Card({ title, hideTitle = false, className, children }: Props) {
  const headingId = useId();
  return (
    <section
      aria-labelledby={headingId}
      className={className ? `${styles.card} ${className}` : styles.card}
    >
      <h2
        id={headingId}
        className={hideTitle ? 'visually-hidden' : styles.heading}
      >
        {title}
      </h2>
      {children}
    </section>
  );
}
