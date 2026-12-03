import styles from './Input.module.css';

interface InputProps {
  label: string;
  value: string;
  error?: string;
  onValueChange: (value: string) => void;
}

export function Input({
  label,
  value,
  error,
  onValueChange
}: InputProps) {
  return (
    <label className={styles.field}>
      <span className={styles.label}>{label}</span>
      <input 
        type="text" 
        className={styles.input}
        value={value}
        // 将无效状态提供给浏览器的辅助功能。
        aria-invalid={error !== undefined}
        onChange={(event) => {
          onValueChange(event.currentTarget.value);
        }}
      />
      {error !== undefined && <span>{error}</span>}
    </label>
  )
}
