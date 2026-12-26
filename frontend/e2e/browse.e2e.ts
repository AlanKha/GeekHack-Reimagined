import { expect, longThread, test, unique } from './support';

test('anyone can go from the home page to a thread', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('link', { name: 'Log in', exact: true })).toBeVisible();
  await page.getByRole('navigation', { name: 'Categories' }).getByRole('link').first().click();
  await expect(page).toHaveURL(/\/c\/[\w-]+$/);

  const thread = page.getByRole('main').getByRole('heading', { level: 3 }).getByRole('link').first();
  const title = await thread.innerText();
  await thread.click();
  await expect(page).toHaveURL(/\/t\/\d+$/);
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(title);
  await expect(page.getByRole('article', { name: /^Post 1 by / })).toBeVisible();
  await expect(page.getByRole('textbox', { name: 'Reply' })).toBeHidden();
});

test('a long thread is split into pages without gaps', async ({ page }) => {
  const thread = await longThread(page);
  const numbers = () =>
    page.getByRole('article').evaluateAll((posts) => posts.map((post) => Number(post.id.replace('post-', ''))));
  const count = (from: number, length: number) => Array.from({ length }, (_, i) => from + i);

  await page.goto(thread);
  expect(await numbers()).toEqual(count(1, 20));

  const pages = page.getByRole('navigation', { name: 'Pages' }).last();
  await pages.getByRole('link', { name: 'Next' }).click();
  await expect(page).toHaveURL(`${thread}?page=2`);
  await expect(page.locator('#post-21')).toBeVisible();
  const second = await numbers();
  expect(second).toEqual(count(21, second.length));
  await expect(pages.getByRole('link', { name: 'Page 2' })).toHaveAttribute('aria-current', 'page');

  await pages.getByRole('link', { name: 'Previous' }).click();
  await expect(page.locator('#post-1')).toBeVisible();
});

test('pages past the end and unknown addresses are 404', async ({ page }) => {
  test.info().annotations.push({ type: 'expects-errors' });
  for (const path of ['/?page=99999', '/t/999999999', '/c/no-such-category', `/u/${unique()}`, '/nowhere']) {
    expect((await page.goto(path))?.status(), path).toBe(404);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  }
});

test('search finds posts and says when it finds none', async ({ page }) => {
  await page.goto('/');
  const search = page.getByRole('searchbox', { name: 'Search' });
  await search.fill('switch');
  await search.press('Enter');
  await expect(page).toHaveURL(/\/search\?q=switch$/);
  await expect(page.locator('mark').first()).toHaveText(/switch/i);

  await search.fill(`zz${unique()}`);
  await search.press('Enter');
  await expect(page.getByRole('main')).toContainText('Nothing matches');
});

test('the chosen theme survives a reload', async ({ page }) => {
  const background = () => page.evaluate(() => getComputedStyle(document.documentElement).backgroundColor);
  await page.goto('/');
  const before = await background();
  // The button does nothing until the page has hydrated, so press until it takes.
  await expect(async () => {
    await page.getByRole('button', { name: /^Theme/ }).click();
    expect(await background()).not.toBe(before);
  }).toPass();
  const chosen = await background();
  await page.reload();
  expect(await background()).toBe(chosen);
});

test('keyboard shortcuts', async ({ page, isMobile }) => {
  test.skip(isMobile, 'needs a keyboard');
  await page.goto('/');
  const search = page.getByRole('searchbox', { name: 'Search' });
  const help = page.getByRole('dialog', { name: 'Keyboard shortcuts' });

  await expect(async () => {
    await page.keyboard.press('/');
    await expect(search).toBeFocused({ timeout: 250 });
  }).toPass();
  await page.keyboard.type('?/j');
  await expect(search).toHaveValue('?/j');
  await expect(help).toBeHidden();
  await search.blur();

  await page.keyboard.press('?');
  await expect(help).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(help).toBeHidden();

  const threads = page.getByRole('main').getByRole('heading', { level: 3 }).getByRole('link');
  await page.keyboard.press('j');
  await expect(threads.nth(0)).toBeFocused();
  await page.keyboard.press('j');
  await expect(threads.nth(1)).toBeFocused();
  await page.keyboard.press('k');
  await expect(threads.nth(0)).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL(/\/t\/\d+$/);

  await page.goto('/');
  await page.keyboard.press('?');
  await help.getByRole('checkbox', { name: 'Use single-key shortcuts' }).uncheck();
  await page.keyboard.press('Escape');
  await page.keyboard.press('/');
  await expect(search).not.toBeFocused();
});

test.describe('without JavaScript', () => {
  test.use({ javaScriptEnabled: false });

  test('reading, paging and searching still work', async ({ page }) => {
    await page.goto('/');
    await page.getByRole('navigation', { name: 'Categories' }).getByRole('link').first().click();
    await expect(page).toHaveURL(/\/c\/[\w-]+$/);
    await page.getByRole('main').getByRole('heading', { level: 3 }).getByRole('link').first().click();
    await expect(page.getByRole('article', { name: /^Post 1 by / })).toBeVisible();

    await page.goto('/');
    await page.getByRole('navigation', { name: 'Pages' }).getByRole('link', { name: 'Next' }).click();
    await expect(page).toHaveURL(/\/\?page=2$/);

    const search = page.getByRole('searchbox', { name: 'Search' });
    await search.fill('switch');
    await search.press('Enter');
    await expect(page).toHaveURL(/\/search\?q=switch$/);
    await expect(page.locator('mark').first()).toBeVisible();
    await expect(page.getByRole('link', { name: 'Log in', exact: true })).toBeVisible();
  });
});
