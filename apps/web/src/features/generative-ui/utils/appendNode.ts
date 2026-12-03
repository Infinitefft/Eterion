import type { FlatNode, UINode } from '../types/ui-node';

export function appendNode(
  tree: UINode | null,
  incoming: FlatNode,
): UINode {
  // parentId 用于定位父节点，不需要保留在组装后的树节点中。
  const { parentId, ...properties } = incoming;

  // 传输中的 card 没有 children，加入渲染树时先建立空数组。
  const node: UINode = properties.type === 'card'
    ? { ...properties, children: [] }
    : properties;

  // Go 已保证根节点先到且唯一，因此空树时收到的一定是根节点。
  if (tree === null) {
    return node;
  }

  function visit(current: UINode): UINode {
    // 叶子节点不能承载子节点，直接保留。
    if (current.type !== 'card') {
      return current;
    }

    if (current.id === parentId) {
      // 创建新容器和新数组，避免修改 React 上一次状态里的树。
      return {
        ...current,
        children: [...current.children, node],
      };
    }

    // 父节点可能位于嵌套容器中，因此继续向下寻找。
    return {
      ...current,
      children: current.children.map((child) => visit(child)),
    };
  }

  return visit(tree);
}