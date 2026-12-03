import type { CardNode } from './nodes/card';
import type { CheckboxNode } from './nodes/checkbox';
import type { ProgressNode } from './nodes/progress';
import type { NumberNode } from './nodes/number';
import type { SliderNode } from './nodes/slider';
import type { InputNode } from './nodes/input';
import type { SelectNode } from './nodes/select';
import type { ButtonNode } from './nodes/button';
import type { ImageNode } from './nodes/image';
import type { ImageGalleryNode } from './nodes/image-gallery';

export type UINode = 
  | CardNode 
  | CheckboxNode
  | ProgressNode
  | NumberNode
  | SliderNode
  | InputNode
  | SelectNode
  | ButtonNode
  | ImageNode
  | ImageGalleryNode;

export type FlatNode = (
  | Omit<CardNode, "children">
  | Exclude<UINode, CardNode>
) & {
  parentId: string | null;
}