import { describe, expect, it } from 'vitest';

import { getImageTarget } from './getImageTarget';

describe('image gallery navigation', () => {
  const offsets = [0, 252, 504, 756, 1008];
  const maximum = 594;

  it('advances by one image rather than a viewport and can continue from a pending target', () => {
    expect(getImageTarget(offsets, 0, maximum, 1)).toBe(252);
    expect(getImageTarget(offsets, 252, maximum, 1)).toBe(504);
  });

  it('aligns the last group to the end without leaving blank space', () => {
    expect(getImageTarget(offsets, 504, maximum, 1)).toBe(594);
    expect(getImageTarget(offsets, maximum, maximum, 1)).toBeUndefined();
    expect(getImageTarget(offsets, maximum, maximum, -1)).toBe(504);
  });

  it('finds the adjacent image after a manual partial scroll', () => {
    expect(getImageTarget(offsets, 120, maximum, 1)).toBe(252);
    expect(getImageTarget(offsets, 120, maximum, -1)).toBe(0);
  });

  it('stays within the start and handles content that already fits', () => {
    expect(getImageTarget(offsets, 0, maximum, -1)).toBeUndefined();
    expect(getImageTarget([0, 252], 0, 0, 1)).toBeUndefined();
    expect(getImageTarget([], 0, 0, 1)).toBeUndefined();
  });

  it('uses measured positions and tolerates fractional scroll rounding', () => {
    expect(getImageTarget([0, 180.5, 420.75], 0, 500, 1)).toBe(180.5);
    expect(getImageTarget([0, 180.5, 420.75], 180.2, 500, 1)).toBe(420.75);
    expect(getImageTarget([0, 180.5, 420.75], 180.2, 500, -1)).toBe(0);
  });
});
