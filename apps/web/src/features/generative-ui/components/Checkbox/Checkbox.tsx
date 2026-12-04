import styles from './Checkbox.module.css';

interface CheckboxProps {
  label: string;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
}

export function Checkbox({ 
  label,
  checked,
  onCheckedChange,
}: CheckboxProps) {
  return (
    <label className={styles.option}>
      <input
        className={styles.input}
        type="checkbox"
        checked={checked}
        onChange={(event) => onCheckedChange(event.currentTarget.checked)}
      />
      <span className={styles.indicator} aria-hidden="true">
        <svg viewBox="0 0 20 20" fill="none">
          <path d="m5 10 3.25 3.25L15 6.5" />
        </svg>
      </span>
      <span className={styles.label}>{label}</span>
    </label>
  );
}
