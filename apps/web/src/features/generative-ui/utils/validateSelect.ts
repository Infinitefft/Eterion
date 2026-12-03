import type { SelectNode } from '../types/nodes/select';

export function validateSelect(
  node: SelectNode,
  value: string,
): string | undefined {
  // 空字符串代表未选择。非必填的下拉框允许保持空值。
  if (value === '') {
    return node.required ? `请选择${node.label}` : undefined;
  }

  // 非空值必须来自声明的选项。
  // 比较的是 option.value，不是展示用的 option.label。
  if (!node.options.some((option) => option.value === value)) {
    return `请选择有效的${node.label}`;
  }

  return undefined;
}