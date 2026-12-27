import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
test('match centre displays database games accessibly', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Your match centre' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Games near you' })).toBeVisible();
  const results = await new AxeBuilder({ page }).analyze();
  expect(results.violations.filter((v) => v.impact === 'critical')).toEqual([]);
});
test('discover and inspect a game', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Discover games', exact: true }).click();
  const openGame = page.getByRole('article').filter({ hasText: '· open' }).first();
  await expect(openGame).toBeVisible();
  await openGame.getByRole('button', { name: 'Details' }).click();
  const dialog = page.getByRole('dialog');
  await expect(dialog).toBeVisible();
  await dialog.getByRole('button', { name: 'Join match' }).click();
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible();
});
test('demo player can authenticate', async ({ request }) => {
  const response = await request.post('/api/auth/login', {
    data: { email: 'player@demo.local', password: 'DemoPassword123!' },
  });
  expect(response.ok()).toBeTruthy();
  const me = await request.get('/api/auth/me');
  expect((await me.json())[0].role).toBe('player');
});
test('discovery filters and calendar respect the configured timezone', async ({
  page,
  request,
}) => {
  const matches = await (await request.get('/api/matches')).json();
  expect(matches.length).toBeGreaterThan(0);
  await page.route('**/api/environment', (route) =>
    route.fulfill({ json: { timezone: 'America/New_York', demo: true } }),
  );
  await page.goto('/?view=Discover%20Games');
  await page.getByText('Filter games', { exact: true }).click();
  await page.getByLabel('Max price (£)').fill('0');
  await expect(page.getByText('No games available in this selection.')).toBeVisible();
  await page.getByRole('button', { name: 'Clear filters' }).click();
  await page.getByRole('button', { name: 'Calendar', exact: true }).click();
  const time = new Date(matches[0].kickoff).toLocaleTimeString('en-GB', {
    hour: '2-digit',
    minute: '2-digit',
    timeZone: 'America/New_York',
  });
  await expect(
    page.getByRole('button', { name: time + ' · ' + matches[0].title }).first(),
  ).toBeVisible();
});
