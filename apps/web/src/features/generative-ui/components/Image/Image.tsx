import { useState } from 'react';
import type { ImageItem } from '../../types/nodes/image';
import styles from './Image.module.css';

export function Image({ url, label, alt }: ImageItem) {
  // 加载失败是展示状态，不写入 UI 块的业务状态。
  const [failedUrl, setFailedUrl] = useState<string | null>(null);

  return (
    <figure className={styles.image}>
      {failedUrl === url ? (
        <div className={styles.fallback} role="img" aria-label={alt}>图片暂时无法加载</div>
      ) : (
        <img src={url} alt={alt} loading="lazy" onError={() => setFailedUrl(url)} />
      )}
      <figcaption>{label}</figcaption>
    </figure>
  );
}
