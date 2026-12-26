import { SITE_DESCRIPTION, SITE_NAME } from '@/lib/site';
import { ogImage } from '@/server/og-image';

export const dynamic = 'force-static';

export const GET = () => ogImage(SITE_DESCRIPTION, `${SITE_NAME}, a portfolio project`);
