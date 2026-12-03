import type { UINode } from './ui-node';

export type UIState = Record<string, boolean | number | string>;

export interface UIBlock {
  id: string;
  // 每个块独立保存初始状态，组件通过绑定键共享这份状态。
  initialState: UIState;
  tree: UINode | null;
}
