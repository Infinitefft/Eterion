import { Check, ChevronDown, ChevronUp } from 'lucide-react';
import { Select as SelectPrimitive } from 'radix-ui';
import { useId } from 'react';

import styles from './Select.module.css';

import type { SelectOption } from '../../types/nodes/select';

interface SelectOptionProps {
  label: string;
  options: SelectOption[];
  value: string;
  error?: string;
  onValueChange: (value: string) => void;
}

export function Select({ label, options, value, error, onValueChange }: SelectOptionProps) {
  const id = useId();
  const labelId = `${id}-label`;
  const errorId = `${id}-error`;
  const placeholder = `请选择${label}`;
  // Radix Item 不接受空字符串，用内部索引保留“请选择”和外部选项的原始值。
  const choices = [{ label: '请选择', value: '' }, ...options];
  const selectedIndex = Math.max(0, choices.findIndex((option) => option.value === value));

  return (
    <div className={styles.field}>
      <label id={labelId} htmlFor={id} className={styles.label}>
        {label}
      </label>
      <SelectPrimitive.Root
        value={String(selectedIndex)}
        onValueChange={(index) => onValueChange(choices[Number(index)].value)}
      >
        <SelectPrimitive.Trigger
          id={id}
          className={styles.trigger}
          data-empty={selectedIndex === 0}
          aria-labelledby={labelId}
          aria-invalid={error !== undefined}
          aria-describedby={error !== undefined ? errorId : undefined}
        >
          <SelectPrimitive.Value className={styles.value}>
            {selectedIndex === 0 ? placeholder : choices[selectedIndex].label}
          </SelectPrimitive.Value>
          <SelectPrimitive.Icon className={styles.icon}>
            <ChevronDown size={16} aria-hidden='true' />
          </SelectPrimitive.Icon>
        </SelectPrimitive.Trigger>
        <SelectPrimitive.Portal>
          <SelectPrimitive.Content
            className={styles.content}
            position='popper'
            align='start'
            sideOffset={8}
            collisionPadding={12}
          >
            <SelectPrimitive.ScrollUpButton className={styles.scrollButton}>
              <ChevronUp size={14} aria-hidden='true' />
            </SelectPrimitive.ScrollUpButton>
            <SelectPrimitive.Viewport className={styles.viewport}>
              {choices.map((option, index) => (
                <SelectPrimitive.Item
                  key={index}
                  className={styles.option}
                  value={String(index)}
                  data-empty={index === 0}
                >
                  <SelectPrimitive.ItemText>{option.label}</SelectPrimitive.ItemText>
                  <SelectPrimitive.ItemIndicator className={styles.indicator}>
                    <Check size={16} strokeWidth={2} aria-hidden='true' />
                  </SelectPrimitive.ItemIndicator>
                </SelectPrimitive.Item>
              ))}
            </SelectPrimitive.Viewport>
            <SelectPrimitive.ScrollDownButton className={styles.scrollButton}>
              <ChevronDown size={14} aria-hidden='true' />
            </SelectPrimitive.ScrollDownButton>
          </SelectPrimitive.Content>
        </SelectPrimitive.Portal>
      </SelectPrimitive.Root>
      {error !== undefined && (
        <span
          id={errorId}
          className={styles.error}
          hidden={value === '' && error === placeholder}
        >
          {error}
        </span>
      )}
    </div>
  );
}
