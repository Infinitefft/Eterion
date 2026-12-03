export interface CountCheckedExpression {
  fn: 'countChecked';
  // 引用当前 UI 块的状态键，统计值为 true 的项数。
  args: string[];
}

export type MathExpression =
  | ConstantExpression
  | VariableExpression
  | OperatorExpression;

export interface ConstantExpression {
  type: 'constant';
  value: number;
}

export interface VariableExpression {
  type: 'variable';
  key: string;
}

export interface OperatorExpression {
  type: 'operator';
  operator: '+' | '-' | '*' | '/';

  // 左右两侧都可以继续嵌套表达式。
  // 例如 (a + b) * c，根节点是 *，左侧子树是 a + b。
  left: MathExpression;
  right: MathExpression;
}