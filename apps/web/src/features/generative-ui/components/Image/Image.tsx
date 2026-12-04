import { useState } from 'react';

import styles from './Image.module.css';

import type { ImageItem } from '../../types/nodes/image';

export function Image({ url, label, alt }: ImageItem) {
  // 加载失败是展示状态，不写入 UI 块的业务状态。
  const [failedUrl, setFailedUrl] = useState<string | null>(null);

  return (
    <figure className={styles.image}>
      <div className={styles.media}>
        {failedUrl === url ? (
          <div className={styles.fallback} role='img' aria-label={alt}>
            图片暂时无法加载
          </div>
        ) : (
          <img src={url} alt={alt} loading='lazy' onError={() => setFailedUrl(url)} />
        )}
      </div>
      <figcaption>{label}</figcaption>
    </figure>
  );
}
