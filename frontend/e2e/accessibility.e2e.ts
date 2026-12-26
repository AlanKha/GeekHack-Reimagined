import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';
import { DEMO_PASSWORD, expect, longThread, register, startThread, submitLogin, test, unique } from './support';

const WCAG_22_AA = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];

async function audit(page: Page, state: string) {
  const { violations } = await new AxeBuilder({ page }).withTags(WCAG_22_AA).analyze();
  const summary = violations.map(({ id, help, nodes }) => ({ id, help, nodes: nodes.map(({ target }) => target) }));
  expect.soft(summary, state).toEqual([]);
}

for (const colorScheme of ['light', 'dark'] as const) {
  test.describe(`axe, ${colorScheme} theme`, () => {
    test.use({ colorScheme });

    test('public pages', async ({ page }) => {
      test.slow();
      const thread = await longThread(page);
      const paths = ['/', '/?page=2', '/c/keyboards', thread, `${thread}?page=2`, '/u/demo', '/search', '/search?q=switch', '/login', '/register'];
      for (const path of paths) {
        expect((await page.goto(path))?.ok(), path).toBe(true);
        await audit(page, path);
      }
    });

    test('page not found', async ({ page }) => {
      test.info().annotations.push({ type: 'expects-errors' });
      await page.goto('/nowhere');
      await audit(page, '404');
    });

    test('member pages, editor, menu and dialogs', async ({ page }) => {
      test.slow();
      await register(page);
      for (const path of ['/new', '/settings']) {
        await page.goto(path);
        await audit(page, path);
      }
      await startThread(page, `Accessible ${unique()}`, 'Some **bold** text, `code` and a [link](https://example.com).');
      await audit(page, 'own thread');
      await page.getByRole('button', { name: 'Edit' }).click();
      await expect(page.getByRole('button', { name: 'Save changes' })).toBeVisible();
      await audit(page, 'editing a post');
      await page.getByRole('button', { name: 'Account menu' }).click();
      await audit(page, 'account menu open');
      await page.keyboard.press('Escape');
      await page.getByRole('button', { name: 'Delete thread' }).click();
      await audit(page, 'delete dialog open');
    });

    test('moderation log', async ({ page }) => {
      await page.goto('/login');
      await submitLogin(page, 'mod@example.com', DEMO_PASSWORD);
      await page.goto('/moderation');
      await audit(page, '/moderation');
    });
  });
}
