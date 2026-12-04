import { Download, LoaderCircle, X } from 'lucide-react';
import { Dialog } from 'radix-ui';
import { useEffect, useRef, useState } from 'react';
import { TransformComponent, TransformWrapper } from 'react-zoom-pan-pinch';

import { downloadImage } from './downloadImage';
import styles from './ImagePreview.module.css';

import type { ReactElement } from 'react';

interface ImagePreviewProps {
  src: string;
  alt: string;
  label?: string;
  children: ReactElement;
}

/** children 提供触发按钮，预览只接收图片信息，不依赖业务节点。 */
export function ImagePreview({ src, alt, label, children }: ImagePreviewProps) {
  return (
    <Dialog.Root>
      <Dialog.Trigger asChild>{children}</Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className={styles.overlay} />
        <PreviewContent key={src} src={src} alt={alt} label={label} />
      </Dialog.Portal>
    </Dialog.Root>
  );
}

function PreviewContent({ src, alt, label }: Omit<ImagePreviewProps, 'children'>) {
  const closeButton = useRef<HTMLButtonElement>(null);
  const request = useRef<AbortController | null>(null);
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading');
  const [downloading, setDownloading] = useState(false);
  const [downloadError, setDownloadError] = useState(false);
  const title = label || alt || '图片预览';
  const downloadLabel = downloading ? '正在下载图片' : '下载图片';
  const canOpenOriginal = /^(https?:\/\/|\/(?!\/))/i.test(src);

  useEffect(() => () => request.current?.abort(), []);

  async function handleDownload() {
    if (request.current) {
      return;
    }
    const controller = new AbortController();
    request.current = controller;
    setDownloading(true);
    setDownloadError(false);
    try {
      await downloadImage(src, title, controller.signal);
    } catch {
      if (!controller.signal.aborted) {
        setDownloadError(true);
      }
    } finally {
      if (!controller.signal.aborted) {
        request.current = null;
        setDownloading(false);
      }
    }
  }

  return (
    <Dialog.Content
      className={styles.content}
      aria-describedby={undefined}
      onOpenAutoFocus={(event) => {
        event.preventDefault();
        closeButton.current?.focus({ preventScroll: true });
      }}
      // Portal 中的方向键不应冒泡给背景中的图片轮播。
      onKeyDown={(event) => event.stopPropagation()}
      onPointerDown={(event) => event.stopPropagation()}
      onWheel={(event) => event.stopPropagation()}
    >
      <Dialog.Title className='sr-only'>{title}</Dialog.Title>
      <div className={styles.toolbar}>
        <button
          type='button'
          className={styles.tool}
          aria-label={downloadLabel}
          title={downloadLabel}
          disabled={downloading || status !== 'ready'}
          onClick={() => {
            void handleDownload();
          }}
        >
          {downloading ? (
            <LoaderCircle size={20} className={styles.spinner} aria-hidden='true' />
          ) : (
            <Download size={20} strokeWidth={1.75} aria-hidden='true' />
          )}
        </button>
        <Dialog.Close asChild>
          <button
            ref={closeButton}
            type='button'
            className={styles.tool}
            aria-label='关闭图片预览'
            title='关闭'
          >
            <X size={20} strokeWidth={1.75} aria-hidden='true' />
          </button>
        </Dialog.Close>
        {downloadError && (
          <p className={styles.downloadError} role='alert'>
            下载失败，请重试。
            {canOpenOriginal && (
              <a href={src} target='_blank' rel='noopener noreferrer'>
                打开原图保存
              </a>
            )}
          </p>
        )}
      </div>
      <TransformWrapper
        initialScale={1}
        minScale={1}
        maxScale={4}
        centerOnInit
        centerZoomedOut
        limitToBounds
        disablePadding
        disabled={status !== 'ready'}
        wheel={{ step: 0.12 }}
        panning={{ velocityDisabled: true }}
        doubleClick={{ disabled: true }}
        velocityAnimation={{ disabled: true }}
        zoomAnimation={{ disabled: true }}
        autoAlignment={{ animationTime: 0 }}
        keyboard={{ disabled: false, animationTime: 0 }}
      >
        <TransformComponent
          wrapperClass={styles.viewport}
          wrapperStyle={{ width: '100%', height: '100%' }}
          wrapperProps={{ tabIndex: 0, 'aria-label': '图片预览，支持滚轮、双指或加减键缩放' }}
          contentClass={styles.canvas}
        >
          {status === 'error' ? (
            <div className={styles.failure} role='img' aria-label={alt}>
              图片暂时无法加载，请关闭后重试
            </div>
          ) : (
            <img
              className={styles.image}
              src={src}
              alt={alt}
              draggable={false}
              data-ready={status === 'ready'}
              onLoad={() => setStatus('ready')}
              onError={() => setStatus('error')}
            />
          )}
        </TransformComponent>
      </TransformWrapper>
      {status === 'loading' && (
        <div className={styles.loading} role='status'>
          <LoaderCircle size={24} className={styles.spinner} aria-hidden='true' />
          <span className='sr-only'>图片加载中</span>
        </div>
      )}
    </Dialog.Content>
  );
}
