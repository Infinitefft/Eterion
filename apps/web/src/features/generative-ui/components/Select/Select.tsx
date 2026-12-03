import type { SelectOption } from "../../types/nodes/select";
import styles from './Select.module.css';

interface SelectOptionProps {
  label: string;
  options: SelectOption[];
  value: string;
  error?: string;
  onValueChange: (value: string) => void;
}

export function Select({
  label,
  options,
  value,
  error,
  onValueChange
}: SelectOptionProps) {
  return (
    <label className={styles.field}>
      <span className={styles.label}>{label}</span>
      <select
        className={styles.select}
        value={value}
        aria-invalid={error !== undefined}
        onChange={(event) => {
          onValueChange(event.currentTarget.value);
        }}
      >
        <option value="">请选择</option>
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
      {error !== undefined && <span className={styles.error}>{error}</span>}
    </label>
  );
}
