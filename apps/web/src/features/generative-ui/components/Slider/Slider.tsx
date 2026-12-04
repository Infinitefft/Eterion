import { useState, type CSSProperties } from 'react';

import { LiquidGlass } from '@/components/LiquidGlass/LiquidGlass';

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
  // 连续位置留在组件内；只有跨入另一个步长区间时才更新业务值。
  const [selection, setSelection] = useState({ position: value, value, min, max, step });
  const [pressed, setPressed] = useState(false);
  let position = selection.position;
  if (selection.value !== value || selection.min !== min || selection.max !== max || selection.step !== step) {
    position = value;
    setSelection({ position: value, value, min, max, step });
  }
  const progress = max > min ? Math.min(100, Math.max(0, (position - min) / (max - min) * 100)) : 0;

  function updatePosition(next: number) {
    const snapped = Number((min + Math.round((next - min) / step) * step).toPrecision(12));
    const nextValue = Math.min(max, Math.max(min, snapped));
    setSelection({ position: next, value: nextValue, min, max, step });
    if (nextValue !== value) onValueChange(nextValue);
  }

  return (
    <label className={styles.slider}>
      <span className={styles.label}>{label}</span>
      <span className={styles.value}>{value}</span>
      <span className={styles.control} style={{
        '--slider-progress': `${progress}%`,
        '--slider-ratio': progress / 100,
      } as CSSProperties}>
        <input
          type="range"
          className={styles.input}
          min={min}
          max={max}
          step='any'
          value={position}
          aria-valuetext={String(value)}
          onPointerDown={(event) => {
            if (!event.isPrimary || event.button !== 0) return;
            event.currentTarget.setPointerCapture(event.pointerId);
            setPressed(true);
          }}
          onPointerUp={() => setPressed(false)}
          onPointerCancel={() => setPressed(false)}
          onLostPointerCapture={() => setPressed(false)}
          onBlur={() => setPressed(false)}
          onKeyDown={(event) => {
            let next: number;
            switch (event.key) {
              case 'ArrowLeft':
              case 'ArrowDown': next = value - step; break;
              case 'ArrowRight':
              case 'ArrowUp': next = value + step; break;
              case 'PageDown': next = value - step * 10; break;
              case 'PageUp': next = value + step * 10; break;
              case 'Home': next = min; break;
              case 'End': next = max; break;
              default: return;
            }
            event.preventDefault();
            updatePosition(Math.min(max, Math.max(min, next)));
          }}
          onChange={(event) => updatePosition(event.currentTarget.valueAsNumber)}
        />
        <LiquidGlass active={pressed} className={styles.thumb} />
      </span>
    </label>
  )
}
