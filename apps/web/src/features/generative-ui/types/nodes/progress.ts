import type { CountCheckedExpression } from '../expression';

export interface ProgressNode {
  id: string;
  type: 'progress';
  label: string;
  max: number;
  valueFrom: CountCheckedExpression;
}
