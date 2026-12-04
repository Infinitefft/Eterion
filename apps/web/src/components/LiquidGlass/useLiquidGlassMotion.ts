import { useLayoutEffect, useRef } from 'react';

interface SpringState {
  position: number;
  velocity: number;
}

/** 小步长积分使 30/60/120Hz 下的弹簧手感接近，保留速度以产生自然过冲。 */
export function advanceSpring(state: SpringState, target: number, elapsed: number): SpringState {
  const steps = Math.max(1, Math.ceil(elapsed / (1 / 120)));
  const dt = elapsed / steps;
  let { position, velocity } = state;
  for (let index = 0; index < steps; index += 1) {
    velocity += ((target - position) * 380 - velocity * 22) * dt;
    position += velocity * dt;
  }
  return { position, velocity };
}

export function useLiquidGlassMotion(active: boolean) {
  const ref = useRef<HTMLSpanElement>(null);
  const displacementRef = useRef<SVGFEDisplacementMapElement>(null);
  const physics = useRef({
    press: { position: 0, velocity: 0 },
    flow: { position: 0, velocity: 0 },
  });

  useLayoutEffect(() => {
    const element = ref.current;
    if (!element) return;

    const state = physics.current;
    const preference = window.matchMedia('(prefers-reduced-motion: reduce)');
    let frame: number | null = null;
    let previousTime: number | null = null;
    let previousX = 0;

    function paint() {
      if (!element) return;
      const press = state.press.position;
      const amount = Math.min(1, Math.max(0, press));
      const flow = Math.min(1, Math.max(-1, state.flow.position));
      const stretch = Math.abs(flow);
      element.style.setProperty('--glass-amount', amount.toFixed(4));
      element.style.setProperty('--glass-scale-x', (1 + press * 0.12 + stretch * 0.1).toFixed(4));
      element.style.setProperty('--glass-scale-y', (1 + press * 0.12 - stretch * 0.06).toFixed(4));
      element.style.setProperty('--glass-skew', `${(-flow * 3).toFixed(3)}deg`);
      element.style.setProperty('--glass-light-x', `${(50 + flow * 24).toFixed(2)}%`);
      element.style.setProperty('--glass-light-angle', `${(145 + flow * 22).toFixed(2)}deg`);
      displacementRef.current?.setAttribute(
        'scale',
        (1.5 + amount * 3.5 + stretch * 1.5).toFixed(3),
      );
    }

    function tick(time: number) {
      frame = null;
      if (!element) return;
      const elapsed = previousTime === null ? 1 / 60 : Math.min(0.05, (time - previousTime) / 1000);
      previousTime = time;
      const bounds = element.getBoundingClientRect();
      const x = bounds.left + bounds.width / 2;
      const speed = elapsed > 0 ? (x - previousX) / elapsed : 0;
      previousX = x;

      state.press = advanceSpring(state.press, active ? 1 : 0, elapsed);
      state.flow = advanceSpring(
        state.flow,
        active ? Math.min(1, Math.max(-1, speed / 1000)) : 0,
        elapsed,
      );
      paint();

      const moving =
        Math.abs(state.press.position - (active ? 1 : 0)) +
          Math.abs(state.press.velocity) +
          Math.abs(state.flow.position) +
          Math.abs(state.flow.velocity) >
        0.001;
      if (active || moving) {
        frame = window.requestAnimationFrame(tick);
      } else {
        state.press = { position: 0, velocity: 0 };
        state.flow = { position: 0, velocity: 0 };
        paint();
      }
    }

    function restart() {
      if (frame !== null) window.cancelAnimationFrame(frame);
      frame = null;
      previousTime = null;
      if (!element) return;
      if (preference.matches) {
        state.press = { position: active ? 1 : 0, velocity: 0 };
        state.flow = { position: 0, velocity: 0 };
        paint();
      } else if (!document.hidden) {
        const bounds = element.getBoundingClientRect();
        previousX = bounds.left + bounds.width / 2;
        frame = window.requestAnimationFrame(tick);
      }
    }

    restart();
    preference.addEventListener('change', restart);
    document.addEventListener('visibilitychange', restart);
    return () => {
      if (frame !== null) window.cancelAnimationFrame(frame);
      preference.removeEventListener('change', restart);
      document.removeEventListener('visibilitychange', restart);
    };
  }, [active]);

  return { ref, displacementRef };
}
