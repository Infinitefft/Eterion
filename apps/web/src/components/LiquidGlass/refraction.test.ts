import { describe, expect, it } from 'vitest';

import { createRefractionMap } from './refraction';

describe('rounded glass refraction map', () => {
  it('keeps the center neutral and bends opposite edges in opposite directions', () => {
    const map = createRefractionMap(80, 40, 12);
    const pixel = (x: number, y: number) => [
      ...map.data.slice((y * map.width + x) * 4, (y * map.width + x) * 4 + 4),
    ];
    const center = pixel(80, 40);
    expect(center).toEqual([128, 128, 128, 255]);
    expect(pixel(1, 40)[0]).toBeLessThan(128);
    expect(pixel(158, 40)[0]).toBeGreaterThan(128);
    expect(pixel(80, 1)[1]).toBeLessThan(128);
    expect(pixel(80, 78)[1]).toBeGreaterThan(128);
    expect(pixel(1, 40)[0] + pixel(158, 40)[0]).toBeCloseTo(256, 0);
  });

  it('curves both axes at rounded corners without adding random distortion', () => {
    const first = createRefractionMap(28, 20, 9);
    const second = createRefractionMap(28, 20, 9);
    expect(first.data).toEqual(second.data);
    const offset = (9 * first.width + 9) * 4;
    expect(first.data[offset]).toBeLessThan(128);
    expect(first.data[offset + 1]).toBeLessThan(128);
  });

  it('concentrates refraction in the rim and continues normals across the silhouette', () => {
    const map = createRefractionMap(48, 32, 16);
    const red = (x: number, y: number) => map.data[(y * map.width + x) * 4];
    // 距侧边约 7px 已恢复通透中心，靠边约 1px 仍有明确折射。
    expect(red(14, 32)).toBe(128);
    expect(red(2, 32)).toBeLessThan(64);
    // 圆角裁切线外的法线仍连续，滤镜采样时不会突然混入中性色。
    expect(red(0, 0)).toBeLessThan(128);
    expect(map.data[1]).toBeLessThan(128);
  });

  it('bounds texture size for large surfaces', () => {
    const map = createRefractionMap(1000, 600, 20);
    expect(map.width).toBe(512);
    expect(map.height).toBe(512);
    expect(map.data.length).toBe(512 * 512 * 4);
  });
});
