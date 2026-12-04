import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { ImagePreview } from './ImagePreview';

describe('image preview entry', () => {
  it('uses the supplied accessible trigger without opening a dialog during initial rendering', () => {
    const html = renderToStaticMarkup(
      <ImagePreview src='/photo.png' alt='海岸风景' label='海岸'>
        <button type='button' aria-label='查看大图：海岸'>
          <img src='/photo.png' alt='海岸风景' />
        </button>
      </ImagePreview>,
    );
    expect(html).toContain('aria-haspopup="dialog"');
    expect(html).toContain('data-state="closed"');
    expect(html).toContain('aria-label="查看大图：海岸"');
    expect(html).toContain('alt="海岸风景"');
    expect(html).not.toContain('role="dialog"');
  });
});
