export async function register() {
  if (process.env.NEXT_RUNTIME === 'nodejs') {
    const { installHttpHooks } = await import('./server/http');
    installHttpHooks();
  }
}
