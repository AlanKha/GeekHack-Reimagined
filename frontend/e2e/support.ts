import { randomBytes, randomInt } from 'node:crypto';
import { test as base, expect, type Browser, type Page } from '@playwright/test';

export { expect };
export const DEMO_PASSWORD = 'keyboard-demo';
export const unique = () => randomBytes(5).toString('hex');

export const test = base.extend<{ cleanConsole: void }>({
  // One visitor per test, so the per-address limits on logging in stay switched on.
  extraHTTPHeaders: async ({}, provide) => {
    await provide({ 'X-Forwarded-For': `10.${randomInt(256)}.${randomInt(256)}.${randomInt(1, 255)}` });
  },
  // Every test also fails on an uncaught error, a failed request or a CSP violation.
  cleanConsole: [
    async ({ page }, provide, info) => {
      const problems: string[] = [];
      page.on('pageerror', (error) => problems.push(String(error)));
      page.on('console', (message) => {
        if (message.type() === 'error') problems.push(`${message.text()} (${message.location().url})`);
      });
      await provide();
      if (!info.annotations.some(({ type }) => type === 'expects-errors')) {
        expect(problems, 'browser console').toEqual([]);
      }
    },
    { auto: true },
  ],
});

export type Account = { username: string; email: string; password: string };

export async function register(page: Page): Promise<Account> {
  const username = `e2e-${unique()}`;
  const account = { username, email: `${username}@example.com`, password: `pw-${unique()}` };
  await page.goto('/register');
  const form = page.getByRole('main');
  await form.getByLabel('Username').fill(account.username);
  await form.getByLabel('Email').fill(account.email);
  await form.getByLabel('Password').fill(account.password);
  await form.getByRole('button', { name: 'Create account' }).click();
  await expectSignedIn(page);
  return account;
}

export async function submitLogin(page: Page, email: string, password: string) {
  const form = page.getByRole('main');
  await form.getByLabel('Email').fill(email);
  await form.getByLabel('Password').fill(password);
  await form.getByRole('button', { name: 'Log in', exact: true }).click();
  await expectSignedIn(page);
}

export const expectSignedIn = (page: Page) =>
  expect(page.getByRole('button', { name: 'Account menu' })).toBeVisible();

/** A second person, in a separate browser session. */
export async function moderator(browser: Browser): Promise<Page> {
  const page = await (await browser.newContext()).newPage();
  await page.goto('/login');
  await submitLogin(page, 'mod@example.com', DEMO_PASSWORD);
  return page;
}

export async function startThread(page: Page, title: string, message: string, category = 'Switches') {
  await page.goto('/new');
  await page.getByLabel('Category').selectOption({ label: category });
  await page.getByLabel('Title').fill(title);
  await page.getByLabel('Message', { exact: true }).fill(message);
  await page.getByRole('button', { name: 'Post thread' }).click();
  await expect(page).toHaveURL(/\/t\/\d+$/);
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(title);
  return new URL(page.url()).pathname;
}

export async function reply(page: Page, message: string) {
  await page.getByRole('textbox', { name: 'Reply' }).fill(message);
  await page.getByRole('button', { name: 'Post reply' }).click();
  await expect(page.getByRole('article').filter({ hasText: message })).toBeVisible();
}

export const post = (page: Page, number: number, username: string) =>
  page.getByRole('article', { name: `Post ${number} by ${username}`, exact: true });

/** The first thread on the forum with more than one page of posts, following "Next" to find it. */
export async function longThread(page: Page): Promise<string> {
  const next = page.getByRole('navigation', { name: 'Pages' }).getByRole('link', { name: 'Next' });
  for (let path: string | null = '/'; path; ) {
    await page.goto(path);
    const href = await page.locator('main ol > li').evaluateAll((items) => {
      const replies = (item: Element) => Number(/([\d,]+)\s*repl/.exec(item.querySelector('.thread-replies')?.textContent ?? '')?.[1]?.replace(',', ''));
      return items.find((item) => replies(item) >= 20)?.querySelector('h3 a')?.getAttribute('href');
    });
    if (href) return href;
    path = (await next.count()) ? await next.getAttribute('href') : null;
  }
  throw new Error('The demo data needs a thread longer than one page');
}
