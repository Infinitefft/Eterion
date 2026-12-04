import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { downloadImage } from './downloadImage';

describe('image download', () => {
  const anchor = { href: '', download: '', click: vi.fn(), remove: vi.fn() };
  const append = vi.fn();
  const createObjectUrl = vi.fn<typeof URL.createObjectURL>();
  const revokeObjectUrl = vi.fn<typeof URL.revokeObjectURL>();
  const fetchImage = vi.fn<typeof fetch>();

  beforeEach(() => {
    vi.useFakeTimers();
    anchor.href = '';
    anchor.download = '';
    anchor.click.mockReset();
    anchor.remove.mockReset();
    append.mockReset();
    fetchImage.mockReset();
    vi.stubGlobal('fetch', fetchImage);
    vi.stubGlobal('document', { createElement: () => anchor, body: { append } });
    vi.stubGlobal('window', { setTimeout: globalThis.setTimeout });
    createObjectUrl.mockReset().mockReturnValue('blob:test-image');
    revokeObjectUrl.mockReset();
    vi.spyOn(URL, 'createObjectURL').mockImplementation(createObjectUrl);
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(revokeObjectUrl);
  });

  afterEach(() => {
    vi.runAllTimers();
    vi.useRealTimers();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('downloads image bytes with a usable filename and releases its temporary URL', async () => {
    fetchImage.mockResolvedValue(new Response(new Blob(['image'], { type: 'image/png' })));
    await downloadImage('/image', '城镇/海岸:精选');
    expect(anchor.download).toBe('城镇_海岸_精选.png');
    expect(anchor.href).toBe('blob:test-image');
    expect(append).toHaveBeenCalledWith(anchor);
    expect(anchor.click).toHaveBeenCalledOnce();
    expect(anchor.remove).toHaveBeenCalledOnce();
    expect(revokeObjectUrl).not.toHaveBeenCalled();
    vi.runAllTimers();
    expect(revokeObjectUrl).toHaveBeenCalledWith('blob:test-image');
  });

  it.each([
    ['image/jpeg', 'jpg'],
    ['image/svg+xml', 'svg'],
    ['image/avif', 'avif'],
  ])('keeps the correct extension for %s', async (type, extension) => {
    fetchImage.mockResolvedValue(new Response(new Blob(['image'], { type })));
    await downloadImage('/image', '风景');
    expect(anchor.download).toBe(`风景.${extension}`);
  });

  it('reports server and network failures instead of starting a download', async () => {
    fetchImage.mockResolvedValueOnce(new Response(null, { status: 403 }));
    await expect(downloadImage('/image', '风景')).rejects.toThrow('HTTP 403');
    fetchImage.mockRejectedValueOnce(new TypeError('Failed to fetch'));
    await expect(downloadImage('/image', '风景')).rejects.toThrow('Failed to fetch');
    expect(anchor.click).not.toHaveBeenCalled();
    expect(createObjectUrl).not.toHaveBeenCalled();
  });

  it('does not trigger a download after the preview was closed', async () => {
    const controller = new AbortController();
    fetchImage.mockImplementation(() => {
      controller.abort();
      return Promise.resolve(new Response(new Blob(['image'], { type: 'image/png' })));
    });
    await expect(downloadImage('/image', '风景', controller.signal)).rejects.toMatchObject({
      name: 'AbortError',
    });
    expect(anchor.click).not.toHaveBeenCalled();
    expect(createObjectUrl).not.toHaveBeenCalled();
  });

  it('still cleans up when the browser rejects the download action', async () => {
    fetchImage.mockResolvedValue(new Response(new Blob(['image'], { type: 'image/png' })));
    anchor.click.mockImplementationOnce(() => {
      throw new Error('Download unavailable');
    });
    await expect(downloadImage('/image', '风景')).rejects.toThrow('Download unavailable');
    expect(anchor.remove).toHaveBeenCalledOnce();
    vi.runAllTimers();
    expect(revokeObjectUrl).toHaveBeenCalledWith('blob:test-image');
  });

  it('resolves a Commons file redirect through its CORS-enabled API before downloading', async () => {
    const direct =
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/d/d7/example.jpg/1280px-example.jpg';
    fetchImage.mockResolvedValueOnce(
      Response.json({
        query: {
          pages: [
            {
              imageinfo: [
                {
                  url: 'https://upload.wikimedia.org/wikipedia/commons/d/d7/example.jpg',
                  thumburl: direct,
                },
              ],
            },
          ],
        },
      }),
    );
    fetchImage.mockResolvedValueOnce(new Response(new Blob(['jpeg'], { type: 'image/jpeg' })));
    const controller = new AbortController();
    await downloadImage(
      'https://commons.wikimedia.org/wiki/Special:FilePath/Aerial%20view%20to%20Motovun.jpg?width=1200',
      '风景',
      controller.signal,
    );
    const requested = fetchImage.mock.calls[0][0];
    if (typeof requested !== 'string') {
      throw new Error('Expected a string API URL');
    }
    const api = new URL(requested);
    expect(api.origin + api.pathname).toBe('https://commons.wikimedia.org/w/api.php');
    expect(api.searchParams.get('titles')).toBe('File:Aerial view to Motovun.jpg');
    expect(api.searchParams.get('origin')).toBe('*');
    expect(api.searchParams.get('iiurlwidth')).toBe('1200');
    expect(fetchImage).toHaveBeenNthCalledWith(2, direct, { signal: controller.signal });
    expect(anchor.download).toBe('风景.jpg');
    expect(anchor.click).toHaveBeenCalledOnce();
  });

  it('uses the original when Commons does not return a thumbnail', async () => {
    const direct = 'https://upload.wikimedia.org/wikipedia/commons/a/a7/Balaklava_bay.jpg';
    fetchImage.mockResolvedValueOnce(
      Response.json({ query: { pages: [{ imageinfo: [{ url: direct }] }] } }),
    );
    fetchImage.mockResolvedValueOnce(new Response(new Blob(['jpeg'], { type: 'image/jpeg' })));
    await downloadImage(
      'https://commons.wikimedia.org/wiki/Special:FilePath/Balaklava%20bay.jpg',
      '海湾',
    );
    expect(fetchImage).toHaveBeenNthCalledWith(2, direct, { signal: undefined });
  });

  it.each([
    { query: { pages: [{ missing: true }] } },
    { query: { pages: [{ imageinfo: [{ url: 'https://unexpected.example/image.jpg' }] }] } },
    { invalid: true },
  ])('rejects missing, invalid or unexpected Commons responses', async (payload) => {
    fetchImage.mockResolvedValueOnce(Response.json(payload));
    await expect(
      downloadImage('https://commons.wikimedia.org/wiki/Special:FilePath/Test.jpg', '风景'),
    ).rejects.toThrow();
    expect(fetchImage).toHaveBeenCalledOnce();
    expect(anchor.click).not.toHaveBeenCalled();
  });
});
