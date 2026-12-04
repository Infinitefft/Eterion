import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { Select } from './Select';

const options = [
  { label: '官网 / 品牌站', value: 'brand' },
  { label: '内部工具', value: '0' },
];

describe('select field', () => {
  it('renders the model label and controlled choice independently', () => {
    const html = renderToStaticMarkup(
      <Select label='项目类型（必选）' options={options} value='0' onValueChange={() => {}} />,
    );
    expect(html).toContain('role="combobox"');
    expect(html).toContain('项目类型（必选）');
    expect(html).toContain('内部工具');
    expect(html).toContain('data-empty="false"');
    expect(html).not.toContain('aria-invalid="true"');
    const labelId = /aria-labelledby="([^"]+)"/.exec(html)?.[1];
    expect(labelId).toBeDefined();
    expect(html).toContain(`id="${labelId}"`);
  });

  it('shows the empty prompt inside the control without repeating required guidance', () => {
    const html = renderToStaticMarkup(
      <Select label='项目类型' options={options} value='' error='请选择项目类型' onValueChange={() => {}} />,
    );
    expect(html).toContain('请选择');
    expect(html).toContain('data-empty="true"');
    expect(html).toContain('aria-invalid="true"');
    const errorId = /aria-describedby="([^"]+)"/.exec(html)?.[1];
    expect(errorId).toBeDefined();
    expect(html).toContain(`id="${errorId}"`);
    expect(html).toContain('请选择项目类型');
    expect(html).toMatch(/<span[^>]*hidden=""[^>]*>请选择项目类型<\/span>/);
  });

  it('keeps invalid nonempty choices explained below the control', () => {
    const html = renderToStaticMarkup(
      <Select label='项目类型' options={options} value='missing'
        error='请选择有效的项目类型' onValueChange={() => {}} />,
    );
    expect(html).toContain('aria-invalid="true"');
    expect(html).toContain('请选择有效的项目类型');
    expect(html).not.toContain('hidden=""');
  });

  it('keeps a standalone field usable while choices are still empty', () => {
    const html = renderToStaticMarkup(
      <Select label='项目类型' options={[]} value='' onValueChange={() => {}} />,
    );
    expect(html).toContain('role="combobox"');
    expect(html).toContain('请选择');
    expect(html).not.toContain('aria-describedby');
  });
});
