export interface SelectNode {
  id: string;
  type: 'select';
  label: string;
  bind: string;
  required?: boolean;
  options: SelectOption[];
}

export interface SelectOption {
  label: string;
  value: string;
}