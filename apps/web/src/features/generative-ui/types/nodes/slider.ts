export interface SliderNode {
  id: string;
  type: 'slider';
  label: string;
  min: number;
  max: number;
  step: number;
  bind: string;
}
