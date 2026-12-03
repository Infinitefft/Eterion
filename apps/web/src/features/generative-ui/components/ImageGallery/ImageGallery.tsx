import { useId, useRef, useState } from 'react';
import type { ImageItem } from '../../types/nodes/image';
import styles from './ImageGallery.module.css';

interface ImageGalleryProps {
  label: string;
  images: ImageItem[];
}

export function ImageGallery({ label, images }: ImageGalleryProps) {
  const track = useRef<HTMLDivElement>(null);
  const trackId = useId();

  function scroll(direction: number) {
    const element = track.current;
    if (!element) return;
    // 按可见区域翻动，滚动位置交给浏览器维护，不增加业务状态。
    element.scrollBy({
      left: direction * element.clientWidth,
      behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth',
    });
  }

  return (
    <section className={styles.gallery} aria-label={label}>
      <div className={styles.header}>
        <h2>{label}</h2>
        {images.length > 1 && (
          <div className={styles.controls}>
            <button type="button" aria-label="向前浏览图片" aria-controls={trackId} onClick={() => scroll(-1)}>←</button>
            <button type="button" aria-label="向后浏览图片" aria-controls={trackId} onClick={() => scroll(1)}>→</button>
          </div>
        )}
      </div>
      <div id={trackId} ref={track} className={styles.track} tabIndex={0} role="region" aria-label={`${label}，可横向滚动`}>
        {images.map((image, index) => (
          // 图片项不是 UI 节点，当前静态列表以位置区分，可重复展示同一 URL。
          <GalleryItem key={`${index}-${image.url}`} image={image} />
        ))}
      </div>
    </section>
  );
}

function GalleryItem({ image }: { image: ImageItem }) {
  const [failed, setFailed] = useState(false);

  return (
    <figure className={styles.item}>
      {failed ? (
        <div className={styles.fallback} role="img" aria-label={image.alt}>图片暂时无法加载</div>
      ) : (
        <img src={image.url} alt={image.alt} loading="lazy" onError={() => setFailed(true)} />
      )}
      <figcaption>{image.label}</figcaption>
    </figure>
  );
}
