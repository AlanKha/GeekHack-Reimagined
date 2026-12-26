import { getThread } from '@/lib/api/server';
import { plural } from '@/lib/format';
import { ogImage } from '@/server/og-image';

export async function GET(_: Request, { params }: RouteContext<'/og/t/[id]'>) {
  const { id } = await params;
  const thread = /^[1-9]\d{0,17}$/.test(id) ? await getThread(id) : null;
  if (!thread) return new Response(null, { status: 404 });
  return ogImage(
    thread.title,
    `${thread.category.name}, ${plural(thread.reply_count, 'reply', 'replies')}`,
  );
}
