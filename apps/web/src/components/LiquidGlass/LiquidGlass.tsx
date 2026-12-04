import { useId, useLayoutEffect, useState } from 'react';

import styles from './LiquidGlass.module.css';
import { createRefractionMap } from './refraction';
import { useLiquidGlassMotion } from './useLiquidGlassMotion';

import type { CSSProperties } from 'react';

interface LiquidGlassProps {
  active: boolean;
  className?: string;
  style?: CSSProperties;
}

interface RefractionTexture {
  width: number;
  height: number;
  url: string;
}

/** 装饰性材质表面；点击、拖动和无障碍语义由外部的原生控件承担。 */
export function LiquidGlass({ active, className, style }: LiquidGlassProps) {
  const filterId = `liquid-glass-${useId()}`;
  const { ref, displacementRef } = useLiquidGlassMotion(active);
  const [texture, setTexture] = useState<RefractionTexture | null>(null);

  useLayoutEffect(() => {
    const element = ref.current;
    if (!element) return;
    if (!CSS.supports('backdrop-filter', `url("#${filterId}")`)) return;
    let previousSize = '';

    function updateTexture() {
      if (!element) return;
      // 使用布局尺寸，按压缩放与弹性形变不会反复生成贴图。
      const width = element.offsetWidth;
      const height = element.offsetHeight;
      if (!width || !height) return;
      const radius = Number.parseFloat(getComputedStyle(element).borderTopLeftRadius) || 0;
      const size = `${width}:${height}:${radius}`;
      if (size === previousSize) return;
      previousSize = size;

      const map = createRefractionMap(width, height, radius);
      const canvas = document.createElement('canvas');
      canvas.width = map.width;
      canvas.height = map.height;
      const context = canvas.getContext('2d');
      if (!context) return;
      context.putImageData(new ImageData(map.data, map.width, map.height), 0, 0);
      setTexture({ width, height, url: canvas.toDataURL() });
    }

    updateTexture();
    const observer = new ResizeObserver(updateTexture);
    observer.observe(element);
    return () => observer.disconnect();
  }, [ref, filterId]);

  return (
    <span
      ref={ref}
      className={`${styles.glass}${className ? ` ${className}` : ''}`}
      data-active={active}
      aria-hidden='true'
      style={{
        ...style,
        ...(texture ? { '--glass-filter': `url("#${filterId}") blur(0.2px) saturate(1.1)` } : {}),
      }}
    >
      {texture && (
        <svg className={styles.definitions} width='0' height='0' focusable='false'>
          <defs>
            <filter
              id={filterId}
              x='0'
              y='0'
              width={texture.width}
              height={texture.height}
              filterUnits='userSpaceOnUse'
              colorInterpolationFilters='sRGB'
            >
              <feImage
                href={texture.url}
                width={texture.width}
                height={texture.height}
                preserveAspectRatio='none'
                result='normals'
              />
              <feDisplacementMap
                ref={displacementRef}
                in='SourceGraphic'
                in2='normals'
                scale='1.5'
                xChannelSelector='R'
                yChannelSelector='G'
              />
            </filter>
          </defs>
        </svg>
      )}
    </span>
  );
}
