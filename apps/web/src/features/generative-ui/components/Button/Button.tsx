import styles from './Button.module.css';

interface ButtonProps {
  label: string;
  disabled: boolean;
  onClick: () => void;
}

export function Button({ label, disabled, onClick }: ButtonProps) {
  return (
    <button
      // 明确使用普通按钮，避免触发外层可能存在的原生表单提交。
      type="button"
      className={styles.button}
      disabled={disabled}
      onClick={onClick}
    >
      {label}
    </button>
  );
}
