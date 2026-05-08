import { test, expect } from '@playwright/test';

test('search page renders the form', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+search');
  await expect(page.locator('.search-form')).toBeVisible();
  await expect(page.locator('input[type="search"]')).toBeVisible();
});

test('static search returns results for a known token', async ({ page }) => {
  await page.goto('/npub1abc/fixture/+search?q=fixture&ref=HEAD');
  await expect(page.locator('.search-results li').first()).toBeVisible();
});

test('search.json endpoint returns JSON', async ({ request }) => {
  const r = await request.get('/npub1abc/fixture/+search.json?q=fixture&ref=HEAD');
  expect(r.ok()).toBeTruthy();
  const ct = r.headers()['content-type'] ?? '';
  expect(ct).toContain('application/json');
  const body = await r.json();
  expect(Array.isArray(body.results)).toBe(true);
});

test('repo index links to search', async ({ page }) => {
  await page.goto('/npub1abc/fixture');
  await expect(page.locator('section.repo-head a:has-text("search")')).toBeVisible();
});
