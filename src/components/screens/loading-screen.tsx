import { SpyIllustration } from '../common/spy-illustration';

export function LoadingScreen() {
  return (
    <main className="s c">
      <SpyIllustration size={120} />
      <p className="m">Đang tải ván chơi…</p>
    </main>
  );
}
