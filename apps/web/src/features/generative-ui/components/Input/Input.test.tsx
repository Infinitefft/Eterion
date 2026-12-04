import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { Input } from './Input';

describe('input field guidance', () => {
  it('shows a placeholder without filling the actual value or marking an untouched field invalid', () => {
    const html = renderToStaticMarkup(
      <Input label='项目名称（必填）' value='' onValueChange={() => {}} />,
    );
    expect(html).toContain('placeholder="请填写项目名称（必填）"');
    expect(html).toContain('value=""');
    expect(html).not.toContain('aria-invalid="true"');
    expect(html).not.toContain('aria-describedby');
  });

  it('avoids repeating the empty required prompt while retaining its accessible description', () => {
    const html = renderToStaticMarkup(
      <Input label='项目名称' value='' error='请填写项目名称' onValueChange={() => {}} />,
    );
    expect(html).toContain('aria-invalid="true"');
    expect(html).toMatch(/<span[^>]*hidden=""[^>]*>请填写项目名称<\/span>/);
    const errorId = /aria-describedby="([^"]+)"/.exec(html)?.[1];
    expect(errorId).toBeDefined();
    expect(html).toContain(`id="${errorId}"`);
  });

  it('keeps length errors visible and preserves the entered text', () => {
    const html = renderToStaticMarkup(
      <Input label='项目名称' value='A' error='项目名称至少输入 2 个字符' onValueChange={() => {}} />,
    );
    expect(html).toContain('value="A"');
    expect(html).toContain('项目名称至少输入 2 个字符');
    expect(html).not.toContain('hidden=""');
  });

  it('keeps whitespace-only validation visible because a native placeholder cannot show over spaces', () => {
    const html = renderToStaticMarkup(
      <Input label='项目名称' value='   ' error='请填写项目名称' onValueChange={() => {}} />,
    );
    expect(html).toContain('aria-invalid="true"');
    expect(html).not.toContain('hidden=""');
  });
});
