export interface ImageItem {
  url: string;
  label: string;
  alt: string;
}

export interface ImageNode extends ImageItem {
  id: string;
  type: 'image';
}
