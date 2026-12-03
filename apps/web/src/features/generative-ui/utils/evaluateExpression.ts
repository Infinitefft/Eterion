import type { MathExpression } from '../types/expression';
import type { UIState } from '../types/ui-block';

export function evaluateExpression(
  expression: MathExpression,
  state: UIState,
): number | undefined  {
  switch (expression.type) {
    case "constant": {
      return Number.isFinite(expression.value)
        ? expression.value : undefined;
    }

    case "variable": {
      const value = state[expression.key];

      return typeof value === 'number' && Number.isFinite(value)
        ? value : undefined;
    }

    case "operator": {
      const left = evaluateExpression(expression.left, state);
      const right = evaluateExpression(expression.right, state);

      if (left === undefined || right === undefined) {
        return undefined;
      }

      let result: number;

      switch (expression.operator) {
        case "+": {
          result = left + right;
          break;
        }

        case '-': {
          result = left - right;
          break;
        }

        case '*': {
          result = left * right;
          break;
        }

        case "/": {
          if (right === 0) {
            return undefined;
          }
          result = left / right;
          break;
        }
      }

      return Number.isFinite(result) ? result : undefined;
    }
  }
}