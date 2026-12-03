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
      <span className={styles.label}>{label}</span>
    </label>
  );
}
