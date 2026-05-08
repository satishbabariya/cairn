import { test, expect } from '@playwright/test';

test('repo index renders fixture content', async ({ page }) => {
  await page.goto('/npub1abc/fixture');
  await expect(page.locator('section.repo-head h1')).toContainText('npub1abc/fixture');
  await expect(page.locator('body')).toContainText('README.md');
  await expect(page.locator('section.repo-head')).toContainText('add GUIDE.md');
});

test('tree view lists subfolder', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+/HEAD/src/');
  await expect(page.locator('a:has-text("main.go")')).toBeVisible();
});

test('blob view shows source', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+/HEAD/src/main.go');
  await expect(page.locator('body')).toContainText('package');
  await expect(page.locator('body')).toContainText('main');
});

test('blob view has tree-sitter highlight spans', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+/HEAD/src/main.go');
  await expect(page.locator('.hl-keyword').first()).toBeVisible();
});

test('raw blob endpoint returns plain text', async ({ request }) => {
  const r = await request.get('/npub1abc/fixture/+raw/HEAD/README.md');
  expect(r.ok()).toBeTruthy();
  expect(await r.text()).toContain('fixture');
});

test('log shows commits', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+log/HEAD');
  await expect(page.locator('body')).toContainText('initial commit');
  await expect(page.locator('body')).toContainText('second commit');
});

test('refs lists branches', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+refs');
  await expect(page.locator('body')).toContainText('Branches');
  await expect(page.locator('body')).toContainText('main');
});
