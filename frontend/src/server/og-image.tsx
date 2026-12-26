import 'server-only';
import { readFile } from 'node:fs/promises';
import { join } from 'node:path';
import { ImageResponse } from 'next/og';
import { SITE_NAME } from '@/lib/site';

const loadFont = () => readFile(join(process.cwd(), 'src/fonts/display.woff'));

/** The image library would fetch fonts for other scripts from Google. Keep to what we ship. */
const printable = (text: string) =>
  text
    .normalize('NFKD')
    .replace(/[^\x20-\x7e‘’–—…]/g, '')
    .trim();

/** A link preview: the page's title on a desk mat, over the top edge of a board. */
export async function ogImage(title: string, detail: string): Promise<ImageResponse> {
  const heading = printable(title) || SITE_NAME;
  const size = heading.length > 90 ? 54 : heading.length > 50 ? 66 : 84;
  return new ImageResponse(
    <div
      style={{
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        width: '100%',
        height: '100%',
        padding: '56px 64px 0',
        background: '#ffcd00',
        color: '#241d00',
        fontFamily: 'Display',
      }}
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
        <span style={{ fontSize: 32 }}>{SITE_NAME}</span>
        <span style={{ fontSize: size, lineHeight: 1.06, letterSpacing: '-0.03em' }}>
          {heading}
        </span>
        <span style={{ fontSize: 32 }}>{printable(detail)}</span>
      </div>
      <div
        style={{
          display: 'flex',
          gap: 8,
          height: 104,
          padding: '14px 14px 0',
          borderRadius: '24px 24px 0 0',
          background: '#111113',
        }}
      >
        {Array.from({ length: 11 }, (_, index) => (
          <div
            key={index}
            style={{
              flexGrow: index === 10 ? 2 : 1,
              borderRadius: '12px 12px 0 0',
              background: index === 0 ? '#393b3b' : index === 10 ? '#ffcd00' : '#f3eddc',
            }}
          />
        ))}
      </div>
    </div>,
    {
      width: 1200,
      height: 630,
      fonts: [{ name: 'Display', data: await loadFont(), weight: 700, style: 'normal' }],
      headers: { 'Cache-Control': 'public, max-age=3600, stale-while-revalidate=86400' },
    },
  );
}
