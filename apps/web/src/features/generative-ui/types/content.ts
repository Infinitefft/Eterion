import type { UIBlock } from './ui-block';
import type { FlatNode } from './ui-node';

export type ContentPart =
  | { type: 'text'; text: string }
  | { type: 'ui'; id: string; block: UIBlock };

export interface UIWarning {
  type: 'warning';
  code: 'invalid_ui';
  message: string;
  blockId?: string;
}

export type ContentEvent =
  | { type: 'text.delta'; text: string }
  | { type: 'ui.start'; block: Pick<UIBlock, 'id' | 'initialState'> }
  | { type: 'ui.node'; blockId: string; node: FlatNode }
  | { type: 'ui.end'; blockId: string }
  | UIWarning;
