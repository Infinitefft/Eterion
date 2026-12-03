import type { UINode } from '../types/ui-node';
import type { UIState } from '../types/ui-block';
import { validateInput } from './validateInput';
import { validateSelect } from './validateSelect';

export function validateFields(
  tree: UINode,
  state: UIState,
): Record<string, string | undefined> {
  const errors: Record<string, string | undefined> = {};

  function visit(node: UINode): void {
    switch (node.type) {
      case 'card':
        // 字段可能在嵌套容器中，因此继续递归。
        node.children.forEach(visit);
        break;

      case 'input': {
        const error = validateInput(node, state[node.bind] as string);
        if (error !== undefined) {
          errors[node.bind] = error;
        }
        break;
      }

      case 'select': {
        const error = validateSelect(node, state[node.bind] as string);
        if (error !== undefined) {
          errors[node.bind] = error;
        }
        break;
      }
    }
  }

  // 只校验 Input 和 Select，其他节点不执行表单校验。
  visit(tree);
  return errors;
}
