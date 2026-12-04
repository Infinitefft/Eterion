import { z } from 'zod';

const commonsImageInfo = z.object({
  query: z.object({
    pages: z.array(
      z.object({
        imageinfo: z
          .array(
            z.object({
              url: z.string().url(),
              thumburl: z.string().url().optional(),
            }),
          )
          .optional(),
      }),
    ),
  }),
});

/** Commons 的文件跳转页没有 CORS 头，通过公开 API 获取允许跨域的图片直链。 */
function getCommonsInfoUrl(src: string): string | undefined {
  if (!/^https?:\/\//i.test(src)) {
    return undefined;
  }
  const source = new URL(src);
  const filePath = /^\/wiki\/Special:FilePath\/(.+)$/i.exec(source.pathname);
  if (source.hostname !== 'commons.wikimedia.org' || !filePath) {
    return undefined;
  }

  const api = new URL('https://commons.wikimedia.org/w/api.php');
  api.search = new URLSearchParams({
    action: 'query',
    format: 'json',
    formatversion: '2',
    prop: 'imageinfo',
    iiprop: 'url',
    titles: `File:${decodeURIComponent(filePath[1])}`,
    origin: '*',
  }).toString();
  const width = source.searchParams.get('width');
  if (width !== null && /^[1-9]\d*$/.test(width)) {
    api.searchParams.set('iiurlwidth', width);
  }
  return api.href;
}

async function resolveImageUrl(src: string, signal?: AbortSignal): Promise<string> {
  const api = getCommonsInfoUrl(src);
  if (api === undefined) {
    return src;
  }
  const response = await fetch(api, { signal, credentials: 'omit' });
  if (!response.ok) {
    throw new Error(`获取图片地址失败（HTTP ${response.status}）`);
  }
  const info = commonsImageInfo.parse(await response.json());
  const image = info.query.pages[0]?.imageinfo?.[0];
  if (!image) {
    throw new Error('未找到这张 Wikimedia 图片');
  }
  const direct = new URL(image.thumburl ?? image.url);
  if (
    direct.protocol !== 'https:' ||
    !['upload.wikimedia.org', 'thumb.wikimedia.org'].includes(direct.hostname)
  ) {
    throw new Error('Wikimedia 返回了无效的图片地址');
  }
  return direct.href;
}

const imageExtensions: Record<string, string> = {
  'image/jpeg': 'jpg',
  'image/png': 'png',
  'image/webp': 'webp',
  'image/gif': 'gif',
  'image/avif': 'avif',
  'image/svg+xml': 'svg',
  'image/bmp': 'bmp',
};

export async function downloadImage(
  src: string,
  label: string,
  signal?: AbortSignal,
): Promise<void> {
  const url = await resolveImageUrl(src, signal);
  const response = await fetch(url, { signal });
  if (!response.ok) {
    throw new Error(`图片下载失败（HTTP ${response.status}）`);
  }
  const blob = await response.blob();
  if (signal?.aborted) {
    throw new DOMException('下载已取消', 'AbortError');
  }

  const name =
    Array.from(label.trim().replace(/[<>:"/\\|?*\p{Cc}]/gu, '_'))
      .slice(0, 100)
      .join('') || 'image';
  const extension = imageExtensions[blob.type.split(';')[0]] ?? 'img';
  const anchor = document.createElement('a');
  const objectUrl = URL.createObjectURL(blob);
  anchor.href = objectUrl;
  anchor.download = `${name}.${extension}`;

  try {
    document.body.append(anchor);
    anchor.click();
  } finally {
    anchor.remove();
    // 给浏览器接收下载的时间，再释放临时地址。
    window.setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
  }
}
