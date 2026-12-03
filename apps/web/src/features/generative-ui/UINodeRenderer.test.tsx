import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { UINodeRenderer } from './UINodeRenderer';
import { buildPrompt } from './utils/buildPrompt';
import { evaluateExpression } from './utils/evaluateExpression';
import { validateFields } from './utils/validateFields';

import type { UIState } from './types/ui-block';
import type { UINode } from './types/ui-node';

const tree: UINode = { id: 'root', type: 'card', label: 'Interactive card', children: [
  { id: 'checkbox', type: 'checkbox', label: 'Task', bind: 'done' },
  { id: 'progress', type: 'progress', label: 'Progress', max: 1, valueFrom: { fn: 'countChecked', args: ['done'] } },
  { id: 'slider', type: 'slider', label: 'Quantity', bind: 'amount', min: 0, max: 10, step: 1 },
  { id: 'number', type: 'number', label: 'Total', valueFrom: {
    type: 'operator', operator: '*', left: { type: 'variable', key: 'amount' }, right: { type: 'constant', value: 2 },
  } },
  { id: 'input', type: 'input', label: 'Name', bind: 'name', required: true, minLength: 2 },
  { id: 'select', type: 'select', label: 'Choice', bind: 'choice', required: true, options: [{ label: 'First', value: 'first' }] },
  { id: 'button', type: 'button', label: 'Submit', keys: ['name', 'choice', 'done'], promptTemplate: '{{name}}/{{choice}}/{{done}}' },
  { id: 'image', type: 'image', label: 'Photo', alt: 'Example photo', url: 'https://example.com/photo.png' },
  { id: 'gallery', type: 'imageGallery', label: 'Gallery', images: [
    { label: 'Gallery photo', alt: 'Gallery example', url: 'https://example.com/other.png' },
  ] },
] };
function render(state: UIState, blocked = false, touched: Record<string, boolean> = {}) {
  return renderToStaticMarkup(<UINodeRenderer node={tree} state={state} touched={touched}
    errors={validateFields(tree, state)} onStateChange={() => {}} isStreaming={blocked} onSubmit={() => {}} />);
}

describe('MVP renderer and derived interactions', () => {
  it('maps all ten components and updates dependent progress and number output', () => {
    const initial = { done: false, amount: 1, name: '', choice: '' };
    const before = render(initial);
    expect(before).toContain('Interactive card');
    expect(before).toContain('type="checkbox"');
    expect(before).toContain('type="range"');
    expect(before).toContain('<select');
    expect(before).toContain('2.00');
    expect(before).toContain('0/1');
    expect(before).toContain('Example photo');
    expect(before).toContain('Gallery example');
    const after = render({ ...initial, done: true, amount: 4 });
    expect(after).toContain('8.00');
    expect(after).toContain('1/1');
    expect(initial).toEqual({ done: false, amount: 1, name: '', choice: '' });
  });

  it('blocks submission during generation while keeping fields editable', () => {
    const html = render({ done: true, amount: 4, name: 'Alice', choice: 'first' }, true);
    expect(html).toMatch(/<button[^>]*disabled/);
    expect(html).not.toMatch(/<(input|select)[^>]*disabled/);
  });

  it('shows validation only for touched fields and builds the exact MVP submission text', () => {
    const state = { done: true, amount: 4, name: '', choice: '' };
    expect(render(state)).not.toContain('aria-invalid="true"');
    expect(render(state, false, { name: true, choice: true })).toContain('aria-invalid="true"');
    const errors = validateFields(tree, state);
    expect(errors.name).toBeDefined();
    expect(errors.choice).toBeDefined();
    const button = tree.children.find((node) => node.type === 'button');
    if (!button) throw new Error('missing fixture');
    expect(buildPrompt(button, { ...state, name: ' Alice ', choice: 'first' })).toBe(' Alice /first/是');
    expect(() => buildPrompt({ ...button, promptTemplate: '{{unknown}}' }, state)).toThrow();
  });

  it('retains the MVP invalid arithmetic behavior', () => {
    expect(evaluateExpression({ type: 'operator', operator: '/',
      left: { type: 'constant', value: 1 }, right: { type: 'constant', value: 0 } }, {})).toBeUndefined();
  });
});
