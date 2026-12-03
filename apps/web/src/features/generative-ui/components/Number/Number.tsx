import styles from './Number.module.css';

interface NumberDisplayProps {
  label: string;
  value: number | undefined;
}

export function NumberDisplay({
  label,
  value
}: NumberDisplayProps) {
  return (
    <div className={styles.result}>
      <span className={styles.label}>{label}</span>
      <strong className={styles.value}>
        {value === undefined ? '无效运算' : value.toFixed(2)}
      </strong>
    </div>
  );
}
