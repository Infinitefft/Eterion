import { Card } from './components/Card/Card';
import { Checkbox } from './components/Checkbox/Checkbox';
import { Progress } from './components/Progress/Progress';
import { Slider } from './components/Slider/Slider';
import { NumberDisplay } from './components/Number/Number';
import { Input } from './components/Input/Input';
import { Select } from './components/Select/Select';
import { Button } from './components/Button/Button';
import { Image } from './components/Image/Image';
import { ImageGallery } from './components/ImageGallery/ImageGallery';
import type { ButtonNode } from './types/nodes/button';
import { evaluateExpression } from './utils/evaluateExpression';
import type { UIState } from './types/ui-block';
import type { UINode } from './types/ui-node';

interface UINodeRendererProps {
  node: UINode;
  // 只记录字段是否已进入错误展示状态，不记录字段是否合法。
  errors: Record<string, string | undefined>;
  touched: Record<string, boolean>;
  state: UIState;
  onStateChange: (key: string, value: string | boolean | number) => void;
  isStreaming: boolean;
  onSubmit: (button: ButtonNode) => void;
}

export function UINodeRenderer({ 
  node, 
  state,
  errors,
  touched,
  onStateChange,
  isStreaming,
  onSubmit,
}: UINodeRendererProps) {
  // 组件映射、状态绑定和递归集中在这里，新增类型时增加对应分支。
  switch (node.type) {
    case 'image':
      return <Image url={node.url} label={node.label} alt={node.alt} />;

    case 'imageGallery':
      return <ImageGallery label={node.label} images={node.images} />;

    case 'card':
      return (
        <Card label={node.label}>
          {node.children.map((child) => (
            <UINodeRenderer
              key={child.id}
              node={child}
              state={state}
              isStreaming={isStreaming}
              onSubmit={onSubmit}
              touched={touched}
              errors={errors}
              onStateChange={onStateChange}
            />
          ))}
        </Card>
      );

    case 'checkbox':
      return (
        <Checkbox
          label={node.label}
          checked={state[node.bind] === true}
          onCheckedChange={(checked) => onStateChange(node.bind, checked)}
        />
      );

    case 'progress': {
      // 进度条使用 countChecked，统计所引用状态中值为 true 的项数。
      const completed = node.valueFrom.args.filter((key) => state[key] === true).length;
      return <Progress label={node.label} value={completed} max={node.max} />;
    }

    case 'number': {
      const value = evaluateExpression(node.valueFrom, state);

      return <NumberDisplay label={node.label} value={value} />;
    }

    case 'slider': {
      return (
        <Slider 
          label={node.label}
          min={node.min}
          max={node.max}
          step={node.step}
          value={state[node.bind] as number}
          onValueChange={(value) => onStateChange(node.bind, value)}
        />
      );
    }

    case 'input': {
      const value = state[node.bind] as string;

      // 校验结果随当前值计算，不单独保存。
      // 未操作过的字段先隐藏错误，后续点击提交时也会将关联字段标记为可展示。
      // 这里只决定展示时机，不再执行校验。
      const error = touched[node.bind] ? errors[node.bind] : undefined;
      return (
        <Input 
          label={node.label}
          value={value}
          error={error}
          onValueChange={(value) => onStateChange(node.bind, value)}
        />
      )
    }

    case 'select': {
      const value = state[node.bind] as string;
      const error = touched[node.bind] ? errors[node.bind] : undefined;

      return (
        <Select
          label={node.label}
          options={node.options}
          value={value}
          error={error}
          onValueChange={(value) => onStateChange(node.bind, value)}
        />
      )
    }

    case 'button': {
      return (
        <Button
          label={node.label}
          disabled={isStreaming}
          onClick={() => onSubmit(node)}
        />
      )
    }
  }
}
