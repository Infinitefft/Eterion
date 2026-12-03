import type { ImageItem } from './image';

export interface ImageGalleryNode {
  id: string;
  type: 'imageGallery';
  label: string;
  images: ImageItem[];
}
