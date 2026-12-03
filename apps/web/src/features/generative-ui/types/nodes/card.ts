import type { UINode } from '../ui-node';

export interface CardNode {
  // 节点 ID 在当前块内唯一，递归渲染时作为 React key。
  id: string;
  type: 'card';
  label: string;
  children: UINode[];
}
