import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useCallback, useId, useLayoutEffect, useRef, useState } from 'react';

import { ImagePreview } from '@/components/ImagePreview/ImagePreview';

import { getImageTarget } from './getImageTarget';
import styles from './ImageGallery.module.css';

import type { ImageItem } from '../../types/nodes/image';

interface ImageGalleryProps {
  label: string;
  images: ImageItem[];
}

export function ImageGallery({ label, images }: ImageGalleryProps) {
  const track = useRef<HTMLDivElement>(null);
  const destination = useRef<number | null>(null);
  const trackId = useId();
  const [navigation, setNavigation] = useState({ previous: false, next: images.length > 1 });

  const updateNavigation = useCallback(() => {
    const element = track.current;
    if (!element) {
      return;
    }
    const maximum = Math.max(0, element.scrollWidth - element.clientWidth);
    if (destination.current !== null && Math.abs(element.scrollLeft - destination.current) <= 1) {
      destination.current = null;
    }
    const position = destination.current ?? element.scrollLeft;
    const previous = position > 1;
    const next = position < maximum - 1;
    setNavigation((current) =>
      current.previous === previous && current.next === next ? current : { previous, next },
    );
  }, []);

  useLayoutEffect(() => {
    const element = track.current;
    if (!element) {
      return;
    }
    const measure = () => {
      destination.current = null;
      updateNavigation();
    };
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    measure();
    return () => observer.disconnect();
  }, [images.length, updateNavigation]);

  function goTo(position: number) {
    const element = track.current;
    if (!element) {
      return;
    }
    // 连续点击从上一次目标继续，避免平滑动画途中反复定位到同一张图。
    destination.current = position;
    updateNavigation();
    element.scrollTo({
      left: position,
      behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
    });
  }

  function move(direction: -1 | 1) {
    const element = track.current;
    const first = element?.firstElementChild;
    if (!element || !first) {
      return;
    }
    const origin = first.getBoundingClientRect().left;
    const offsets = Array.from(element.children, (item) => item.getBoundingClientRect().left - origin);
    const position = getImageTarget(
      offsets,
      destination.current ?? element.scrollLeft,
      Math.max(0, element.scrollWidth - element.clientWidth),
      direction,
    );
    if (position !== undefined) {
      goTo(position);
    }
  }

  function beginManualScroll() {
    destination.current = null;
    updateNavigation();
  }

  return (
    <section className={styles.gallery} aria-label={label}>
      <p className={styles.caption}>{label}</p>
      <div className={styles.carousel}>
        {images.length > 1 && (
          <button
            className={`${styles.arrow} ${styles.previous}`}
            type='button'
            aria-label='上一张图片'
            aria-controls={trackId}
            disabled={!navigation.previous}
            onClick={() => move(-1)}
          >
            <ChevronLeft size={16} strokeWidth={2.5} aria-hidden='true' />
          </button>
        )}
        <div
          id={trackId}
          ref={track}
          className={styles.track}
          tabIndex={images.length > 1 ? 0 : undefined}
          role='region'
          aria-label={`${label}，使用左右方向键切换图片`}
          onScroll={updateNavigation}
          onPointerDown={beginManualScroll}
          onWheel={beginManualScroll}
          onKeyDown={(event) => {
            if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
              event.preventDefault();
              move(event.key === 'ArrowLeft' ? -1 : 1);
            } else if (event.key === 'Home' || event.key === 'End') {
              event.preventDefault();
              const element = track.current;
              if (element) {
                goTo(event.key === 'Home' ? 0 : Math.max(0, element.scrollWidth - element.clientWidth));
              }
            }
          }}
        >
          {images.map((image, index) => (
            <GalleryItem key={`${index}-${image.url}`} image={image} />
          ))}
        </div>
        {images.length > 1 && (
          <button
            className={`${styles.arrow} ${styles.next}`}
            type='button'
            aria-label='下一张图片'
            aria-controls={trackId}
            disabled={!navigation.next}
            onClick={() => move(1)}
          >
            <ChevronRight size={16} strokeWidth={2.5} aria-hidden='true' />
          </button>
        )}
      </div>
    </section>
  );
}

function GalleryItem({ image }: { image: ImageItem }) {
  const [failed, setFailed] = useState(false);

  return (
    <figure className={styles.item}>
      {failed ? (
        <div className={styles.media}>
          <div className={styles.fallback} role='img' aria-label={image.alt}>
            图片暂时无法加载
          </div>
        </div>
      ) : (
        <ImagePreview src={image.url} alt={image.alt} label={image.label}>
          <button type='button' className={styles.media} aria-label={`查看大图：${image.label}`}>
            <img src={image.url} alt={image.alt} loading='lazy' onError={() => setFailed(true)} />
          </button>
        </ImagePreview>
      )}
      <figcaption>{image.label}</figcaption>
    </figure>
  );
}
