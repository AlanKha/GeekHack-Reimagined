import { ImageResponse } from 'next/og';

export const size = { width: 180, height: 180 };
export const contentType = 'image/png';

export default function AppleIcon() {
  return new ImageResponse(
    <div
      style={{ display: 'flex', width: '100%', height: '100%', padding: 34, background: '#ffcd00' }}
    >
      <div
        style={{
          display: 'flex',
          flexGrow: 1,
          padding: '6px 11px 28px',
          borderRadius: 28,
          background: '#232425',
        }}
      >
        <div style={{ flexGrow: 1, borderRadius: 20, background: '#393b3b' }} />
      </div>
    </div>,
    size,
  );
}
