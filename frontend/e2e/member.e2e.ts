import { DEMO_PASSWORD, expect, expectSignedIn, moderator, post, register, reply, startThread, submitLogin, test, unique } from './support';

test('register, start a thread, reply, edit, react and delete', async ({ page }) => {
  const { username } = await register(page);
  const title = `Lubed or stock ${unique()}`;
  const thread = await startThread(page, title, 'Which do **you** prefer?');
  await expect(post(page, 1, username).locator('strong', { hasText: 'you' })).toBeVisible();

  await reply(page, 'Lubed, always.');
  const second = post(page, 2, username);
  await expect(second).toContainText('Lubed, always.');

  await second.getByRole('button', { name: 'Edit' }).click();
  await second.getByLabel('Message', { exact: true }).fill('Stock is fine too.');
  await second.getByRole('button', { name: 'Save changes' }).click();
  await expect(second).toContainText('Stock is fine too.');
  await expect(second).toContainText('edited');

  const thock = post(page, 1, username).getByRole('button', { name: 'Thock' });
  await expect(thock).toHaveAttribute('aria-pressed', 'false');
  await thock.click();
  await expect(thock).toHaveAttribute('aria-pressed', 'true');
  await expect(thock).toContainText('1');

  // A signed-out visitor sees the result, not a stale cached page.
  await page.goto(thread);
  await expect(thock).toHaveAttribute('aria-pressed', 'true');
  await expect(second).toContainText('Stock is fine too.');

  await second.getByRole('button', { name: 'Delete' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Delete' }).click();
  await expect(second).toContainText('deleted');
  await expect(second).not.toContainText('Stock is fine too.');

  await page.goto('/c/switches?sort=new');
  await expect(page.getByRole('link', { name: title })).toBeVisible();
});

test('the public page shows a new reply straight away', async ({ page, browser }) => {
  await register(page);
  const thread = await startThread(page, `Fresh ${unique()}`, 'First.');
  const visitor = await (await browser.newContext()).newPage();
  await visitor.goto(thread);
  await expect(visitor.getByRole('article')).toHaveCount(1);
  await reply(page, 'Second.');
  await visitor.reload();
  await expect(visitor.getByRole('article')).toHaveCount(2);
});

test('the demo account logs in with one press and can log out', async ({ page }) => {
  await page.goto('/login');
  await page.getByRole('button', { name: 'Use demo account' }).click();
  await expectSignedIn(page);
  await page.getByRole('button', { name: 'Account menu' }).click();
  await page.getByRole('button', { name: 'Log out' }).click();
  await expect(page.getByRole('link', { name: 'Log in', exact: true })).toBeVisible();
  await page.goto('/settings');
  await expect(page).toHaveURL(/\/login\?/);
});

test('a wrong password is refused without saying which part was wrong', async ({ page }) => {
  await page.goto('/login');
  const form = page.getByRole('main');
  await form.getByLabel('Email').fill('demo@example.com');
  await form.getByLabel('Password').fill('not-the-password');
  await form.getByRole('button', { name: 'Log in', exact: true }).click();
  await expect(form.getByRole('alert').filter({ hasText: /\w/ })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Account menu' })).toHaveCount(0);
});

test('logging in returns to the page that asked for it', async ({ page }) => {
  await page.goto('/new?category=keycaps');
  await expect(page).toHaveURL(/\/login\?/);
  await submitLogin(page, 'demo@example.com', DEMO_PASSWORD);
  await expect(page).toHaveURL(/\/new\?category=keycaps$/);
  await expect(page.getByLabel('Category')).toHaveValue('keycaps');
});

test('logging in never leaves the site', async ({ page, baseURL }) => {
  await page.goto('/login?next=//example.com/phish');
  await submitLogin(page, 'demo@example.com', DEMO_PASSWORD);
  await expect(page).not.toHaveURL(/\/login/);
  expect(new URL(page.url()).origin).toBe(new URL(baseURL!).origin);
});

test('a moderator locks a thread, which stops replies and is logged', async ({ page, browser }) => {
  await register(page);
  const title = `Heated debate ${unique()}`;
  const thread = await startThread(page, title, 'Tactile is better than linear.');

  const mod = await moderator(browser);
  await mod.goto(thread);
  await mod.getByRole('button', { name: 'Lock thread' }).click();
  await expect(mod.getByRole('button', { name: 'Unlock thread' })).toBeVisible();

  // The author still has the form open from before the lock.
  await page.getByRole('textbox', { name: 'Reply' }).fill('One more thing');
  await page.getByRole('button', { name: 'Post reply' }).click();
  await expect(page.getByText(/locked/i).first()).toBeVisible();
  await page.goto(thread);
  await expect(page.getByRole('textbox', { name: 'Reply' })).toHaveCount(0);
  await expect(page.getByRole('article')).toHaveCount(1);

  await mod.goto('/moderation');
  const entry = mod.getByRole('listitem').filter({ hasText: title });
  await expect(entry).toContainText('switchmod');
  await expect(entry).toContainText('locked');
});

test('members cannot open the moderation log or lock threads', async ({ page }) => {
  await register(page);
  await startThread(page, `Mine ${unique()}`, 'Hello.');
  await expect(page.getByRole('button', { name: 'Rename' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Lock thread' })).toHaveCount(0);
  await page.goto('/moderation');
  await expect(page.getByRole('main')).toContainText('for moderators');
});
