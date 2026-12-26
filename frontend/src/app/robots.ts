import type { MetadataRoute } from 'next';
import { env } from '@/lib/env';

// SITE_URL is only known when the server runs.
export const dynamic = 'force-dynamic';

export default function robots(): MetadataRoute.Robots {
  return {
    rules: { userAgent: '*', allow: '/', disallow: ['/api/', '/cached/', '/session/', '/search'] },
    sitemap: `${env.siteUrl}/sitemap.xml`,
  };
}
