export interface InputNode {
  id: string;
  type: 'input';
  label: string;
  bind: string;
  required?: boolean;
  minLength?: number;
  maxLength?: number;
}