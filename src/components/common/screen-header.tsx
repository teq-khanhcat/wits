import type { ReactNode } from 'react';
import { SpyIllustration } from './spy-illustration';

export function ScreenHeader({
  title,
  children,
}: {
  title: string;
  children?: ReactNode;
}) {
  return (
    <header className="r screen-header">
      <SpyIllustration size={76} />
      <h2>{title}</h2>
      {children}
    </header>
  );
}
