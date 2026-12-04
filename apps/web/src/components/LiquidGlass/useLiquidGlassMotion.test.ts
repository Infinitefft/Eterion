import { describe, expect, it } from 'vitest';

import { advanceSpring } from './useLiquidGlassMotion';

describe('liquid glass spring', () => {
  it('overshoots on release and settles without losing the release velocity', () => {
    let state = { position: 1, velocity: 0 };
    let minimum = 1;
    for (let frame = 0; frame < 120; frame += 1) {
      state = advanceSpring(state, 0, 1 / 60);
      minimum = Math.min(minimum, state.position);
    }
    expect(minimum).toBeLessThan(-0.03);
    expect(minimum).toBeGreaterThan(-0.2);
    expect(Math.abs(state.position)).toBeLessThan(0.0001);
    expect(Math.abs(state.velocity)).toBeLessThan(0.0001);
    const withMomentum = advanceSpring({ position: 1, velocity: 2 }, 0, 1 / 120);
    const withoutMomentum = advanceSpring({ position: 1, velocity: 0 }, 0, 1 / 120);
    expect(withMomentum.position).toBeGreaterThan(withoutMomentum.position);
  });

  it('gives similar motion across display refresh rates', () => {
    const positions = [30, 60, 120].map((rate) => {
      let state = { position: 0, velocity: 0 };
      for (let frame = 0; frame < rate / 5; frame += 1) {
        state = advanceSpring(state, 1, 1 / rate);
      }
      return state.position;
    });
    expect(Math.max(...positions) - Math.min(...positions)).toBeLessThan(0.01);
  });
});
