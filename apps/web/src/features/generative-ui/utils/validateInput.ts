import type { InputNode } from '../types/nodes/input';

export function validateInput(
  node: InputNode,
  value: string,
): string | undefined {
  const text = value.trim();

  if (text.length === 0) {
    return node.required ? `请填写${node.label}` : undefined;
  }

  if (node.minLength !== undefined && text.length < node.minLength) {
    return `${node.label}至少输入 ${node.minLength} 个字符`;
  }

  if (node.maxLength !== undefined && text.length > node.maxLength) {
    return `${node.label}最多输入 ${node.maxLength} 个字符`;
  }

  return undefined;
}