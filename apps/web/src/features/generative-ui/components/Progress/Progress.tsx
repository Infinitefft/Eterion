import styles from './Progress.module.css';

interface ProgressProps {
  label: string;
  value: number;
  max: number;
}

export function Progress({ label, value, max }: ProgressProps) {
  return (
    <div className={styles.progress}>
      <div className={styles.header}>
        <span className={styles.label}>{label}</span>
        <span className={styles.count}>{value}/{max}</span>
      </div>
      <progress className={styles.track} aria-label={label} value={value} max={max} />
    </div>
  );
}
