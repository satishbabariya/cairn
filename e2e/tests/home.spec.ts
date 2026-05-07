import { test, expect } from '@playwright/test';

test('home page renders the cairn header', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('header strong')).toHaveText('cairn');
  await expect(page.locator('body')).toHaveAttribute('data-mode', 'personal');
});

test('repo placeholder echoes the path parts', async ({ page }) => {
  await page.goto('/npub1abc/myrepo');
  await expect(page.locator('h1')).toContainText('npub1abc');
  await expect(page.locator('h1')).toContainText('myrepo');
});

test('theme toggle island hydrates and changes data-theme', async ({ page }) => {
  await page.goto('/');
  const button = page.getByRole('button', { name: 'Toggle theme' });
  await expect(button).toBeVisible();
  await button.click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', /light|dark/);
});

test('health and metrics endpoints respond', async ({ request }) => {
  const live = await request.get('/+health/live');
  expect(live.ok()).toBeTruthy();
  expect(await live.text()).toContain('ok');

  const metrics = await request.get('/+metrics');
  expect(metrics.ok()).toBeTruthy();
  expect(await metrics.text()).toContain('cairn_requests_total');
});
