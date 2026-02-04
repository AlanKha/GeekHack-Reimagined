import type { Metadata } from 'next';
import { JetBrains_Mono, Space_Grotesk } from 'next/font/google';
import './globals.css';
import Providers from '@/components/providers/Providers';
import Layout from '@/components/layout/Layout';

const jetbrainsMono = JetBrains_Mono({
  subsets: ['latin'],
  variable: '--font-mono',
  display: 'swap',
});

const spaceGrotesk = Space_Grotesk({
  subsets: ['latin'],
  variable: '--font-sans',
  display: 'swap',
});

export const metadata: Metadata = {
  title: 'GeekHack Reimagined - Keyboard Enthusiasts Forum',
  description:
    'A modern, high-performance keyboard enthusiast forum built from the ground up with cutting-edge web technologies.',
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      className={`h-full ${jetbrainsMono.variable} ${spaceGrotesk.variable}`}
    >
      <body className="h-full antialiased font-sans">
        <Providers>
          <Layout>{children}</Layout>
        </Providers>
      </body>
    </html>
  );
}
