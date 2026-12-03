import type { MathExpression } from '../expression';

export interface NumberNode {
  id: string;
  type: 'number';
  label: string;
  valueFrom: MathExpression;
}