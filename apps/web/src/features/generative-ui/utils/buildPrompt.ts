import type { ButtonNode } from '../types/nodes/button';
import type { UIState } from '../types/ui-block';

export function buildPrompt(button: ButtonNode, state: UIState): string {
  const parts = button.promptTemplate.split('{{');

  return parts.map((part, index) => {
    if (index === 0) {
      return part;
    }

    const end = part.indexOf('}}');

    if (end === -1) {
      throw new Error('消息模板的占位符缺少结束标记');
    }

    const key = part.slice(0, end);

    if (!button.keys.includes(key) || !Object.hasOwn(state, key)) {
      throw new Error(`消息模板引用了未声明的字段：${key}`);
    }

    const value = state[key];
    // 字符串保留原文，数字转字符串，布尔值显示为“是 / 否”。
    const text = typeof value === 'boolean'
      ? (value ? '是' : '否')
      : String(value);

    return text + part.slice(end + 2);
  }).join('');
}