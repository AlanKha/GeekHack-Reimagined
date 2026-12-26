import { expect, post, register, startThread, test, unique } from './support';

const PAYLOAD = [
  '<script>window.pwned = 1</script>',
  '<img src="x" onerror="window.pwned = 1">',
  '<svg onload="window.pwned = 1"></svg>',
  '<iframe srcdoc="<script>parent.pwned = 1</script>"></iframe>',
  '<a href="javascript:window.pwned=1">raw link</a>',
  '[markdown link](javascript:window.pwned=1)',
  '[data link](data:text/html,<script>alert(1)</script>)',
].join('\n\n');

test('script in a title or post is shown as text and never runs', async ({ page }) => {
  const { username } = await register(page);
  const word = `x${unique()}`;
  const title = `${word} </script><script>window.pwned = 1</script>`;
  const thread = await startThread(page, title, `${word}\n\n${PAYLOAD}`);

  for (const path of [thread, '/', '/c/switches?sort=new', `/u/${username}`, `/search?q=${word}`]) {
    await page.goto(path);
    await expect(page.getByText(word).filter({ visible: true }).first(), path).toBeVisible();
    await page.waitForLoadState('networkidle');
    expect(await page.evaluate(() => 'pwned' in window), path).toBe(false);
    const active = page.locator(
      'main :is(iframe, object, embed, [onerror], [onload], a[href^="javascript:" i], a[href^="data:" i])',
    );
    await expect(active, path).toHaveCount(0);
  }
  await page.goto(thread);
  await expect(post(page, 1, username).locator('script, img, svg')).toHaveCount(0);
});

test('pages send a strict content security policy and the session cookie is HttpOnly', async ({ page }) => {
  await register(page);
  for (const path of ['/', '/login', '/settings']) {
    const headers = (await page.goto(path))!.headers();
    const policy = headers['content-security-policy'] ?? '';
    expect(policy, path).toContain("default-src 'none'");
    expect(policy, path).toContain("frame-ancestors 'none'");
    expect(policy, path).not.toMatch(/unsafe-|\*/);
    expect(headers['x-content-type-options'], path).toBe('nosniff');
  }
  const session = (await page.context().cookies()).find(({ name }) => name === 'gh_session');
  expect(session).toMatchObject({ httpOnly: true, sameSite: 'Lax' });
});
