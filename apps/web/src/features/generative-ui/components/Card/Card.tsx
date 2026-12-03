import type { ReactNode } from 'react';
import styles from './Card.module.css';

interface CardProps {
  label: string;
  children: ReactNode;
}

export function Card({ label, children }: CardProps) {
  return (
    <section className={styles.card}>
      <h2 className={styles.title}>{label}</h2>
      <div className={styles.content}>{children}</div>
    </section>
  );
}
