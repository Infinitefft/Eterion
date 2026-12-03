import styles from './Slider.module.css';

interface SliderProps {
  label: string;
  max: number;
  min: number;
  step: number;
  value: number;
  onValueChange: (value: number) => void;
}

export function Slider({
  label,
  min,
  max,
  step,
  value,
  onValueChange
}: SliderProps) {
  return (
    <label className={styles.slider}>
      <span className={styles.label}>{label}</span>
      <span className={styles.value}>{value}</span>
      <input 
        type="range" 
        className={styles.input}
        min={min}
        max={max}
        step={step}
        value={value}
        onChange={(event) => {
          onValueChange(event.currentTarget.valueAsNumber);
        }}
      />
    </label>
  )
}
