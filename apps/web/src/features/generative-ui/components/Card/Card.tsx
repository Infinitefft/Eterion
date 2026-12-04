import type { ReactNode } from 'react';

import todoListIcon from '@/assets/icons/todo-list.svg';

import styles from './Card.module.css';

interface CardProps {
  label: string;
  children: ReactNode;
}

export function Card({ label, children }: CardProps) {
  return (
    <section className={styles.card}>
      <header className={styles.header}>
        <h2 className={styles.title}>{label}</h2>
        <span className={styles.icon} aria-hidden='true'>
          <img src={todoListIcon} alt='' width={20} height={20} />
        </span>
      </header>
      <div className={styles.content}>{children}</div>
    </section>
  );
}
