/** 返回相邻图片的对齐位置；末尾按实际滚动边界收齐，避免留白或重复停靠。 */
export function getImageTarget(
  offsets: readonly number[],
  current: number,
  maximum: number,
  direction: -1 | 1,
): number | undefined {
  const positions = offsets.map((offset) => Math.min(maximum, offset));
  if (direction === -1) {
    positions.reverse();
  }
  return positions.find((position) => direction * (position - current) > 1);
}
