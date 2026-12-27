import 'maplibre-gl/dist/maplibre-gl.css';
import type { Metadata } from 'next';
import './style.css';
export const metadata: Metadata = {
  title: 'Free Agent FC',
  description: 'Find your next seven-a-side game.',
};
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
