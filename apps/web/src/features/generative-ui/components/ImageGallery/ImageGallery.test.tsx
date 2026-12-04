import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { ImageGallery } from './ImageGallery';

const images = [
  { url: 'https://example.com/one.png', label: '第一张', alt: '第一张图片' },
  { url: 'https://example.com/two.png', label: '第二张', alt: '第二张图片' },
];

describe('image gallery presentation', () => {
  it('places navigation on both sides of the image region and preserves image descriptions', () => {
    const html = renderToStaticMarkup(<ImageGallery label='参考图片' images={images} />);
    const region = html.indexOf('role="region"');
    expect(html.indexOf('aria-label="上一张图片"')).toBeLessThan(region);
    expect(html.indexOf('aria-label="下一张图片"')).toBeGreaterThan(region);
    expect(html).toMatch(/<button[^>]*aria-label="上一张图片"[^>]*disabled/);
    expect(html).toContain('alt="第一张图片"');
    expect(html).toContain('alt="第二张图片"');
    expect(html).toContain('第一张</figcaption>');
    expect(html).toContain('第二张</figcaption>');
  });

  it('omits navigation for a single image while retaining its caption', () => {
    const html = renderToStaticMarkup(<ImageGallery label='参考图片' images={images.slice(0, 1)} />);
    expect(html).not.toContain('aria-label="上一张图片"');
    expect(html).not.toContain('aria-label="下一张图片"');
    expect(html).toContain('aria-haspopup="dialog"');
    expect(html).toContain('alt="第一张图片"');
    expect(html).toContain('第一张</figcaption>');
  });
});
