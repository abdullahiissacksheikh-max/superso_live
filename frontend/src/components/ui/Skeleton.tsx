import type { CSSProperties } from 'react';

interface SkeletonProps {
  width?: string | number;
  height?: string | number;
  borderRadius?: string | number;
  style?: CSSProperties;
}

export default function Skeleton({
  width = '100%',
  height = 16,
  borderRadius = 'var(--radius-sm)',
  style,
}: SkeletonProps) {
  return (
    <div
      aria-hidden="true"
      style={{
        width,
        height,
        borderRadius,
        backgroundColor: 'var(--bg-raised)',
        animation: 'ss-pulse 1.6s cubic-bezier(0.4, 0, 0.6, 1) infinite',
        flexShrink: 0,
        ...style,
      }}
    />
  );
}
