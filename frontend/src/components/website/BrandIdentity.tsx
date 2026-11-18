import { useState } from 'react';

/** A wordmark can replace visible text; a failed image can never erase identity. */
export default function BrandIdentity({ name, sources, imageClass, fallback }: {
  name: string; sources: string[]; imageClass: string; fallback?: React.ReactNode;
}) {
  const [broken, setBroken] = useState<string[]>([]);
  const source = sources.find(src => !broken.includes(src));
  const visibleName = name.trim();
  const accessibleName = visibleName || 'Superso Live';
  return <>
    {source ? <img className={imageClass} src={source} alt={visibleName ? '' : accessibleName} decoding="async" referrerPolicy="no-referrer"
      onError={() => setBroken(old => [...old, source])} /> : fallback}
    {(visibleName || !source) && <span>{accessibleName}</span>}
  </>;
}
