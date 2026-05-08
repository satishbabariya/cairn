import { test, expect } from '@playwright/test';

test('readme on repo index renders as markdown', async ({ page }) => {
  await page.goto('/npub1abc/fixture');
  // README.md from the fixture starts with "# fixture", so an h1 should appear.
  await expect(page.locator('section.readme h1')).toContainText('fixture');
});

test('GUIDE.md heading and link rewriting', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+/HEAD/GUIDE.md');
  await expect(page.locator('article.md h1')).toContainText('Guide');
  await expect(
    page.locator('article.md a[href*="/npub1abc/fixture/+/HEAD/README.md"]'),
  ).toBeVisible();
});

test('GUIDE.md admonition and fenced go highlight', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+/HEAD/GUIDE.md');
  await expect(page.locator('.admonition.admonition-note')).toBeVisible();
  await expect(page.locator('article.md .hl-keyword').first()).toBeVisible();
});

test('GUIDE.md mermaid placeholder is emitted', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+/HEAD/GUIDE.md');
  // Either the placeholder is still present or the island has converted it
  // into a <figure class="mermaid">. Accept either.
  const mermaid = page.locator('pre.mermaid, figure.mermaid');
  await expect(mermaid.first()).toBeVisible();
});

test('GUIDE.md math placeholder', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+/HEAD/GUIDE.md');
  await expect(page.locator('span.math.math-inline').first()).toBeVisible();
  await expect(page.locator('pre.math.math-display').first()).toBeVisible();
});
