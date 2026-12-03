export interface CheckboxNode {
  id: string;
  type: 'checkbox';
  label: string;
  // 读取和修改当前块的同一个状态键。
  bind: string;
}
