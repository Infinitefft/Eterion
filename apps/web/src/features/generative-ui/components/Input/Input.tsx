import { useId } from 'react';

import styles from './Input.module.css';

interface InputProps {
  label: string;
  value: string;
  error?: string;
  onValueChange: (value: string) => void;
}

export function Input({ label, value, error, onValueChange }: InputProps) {
  const errorId = useId();
  const placeholder = `请填写${label}`;

  return (
    <label className={styles.field}>
      <span className={styles.label}>{label}</span>
      <input
        type='text'
        className={styles.input}
        value={value}
        placeholder={placeholder}
        aria-invalid={error !== undefined}
        aria-describedby={error !== undefined ? errorId : undefined}
        onChange={(event) => onValueChange(event.currentTarget.value)}
      />
      {error !== undefined && (
        <span
          id={errorId}
          className={styles.error}
          hidden={value === '' && error === placeholder}
        >
          {error}
        </span>
      )}
    </label>
  );
}
