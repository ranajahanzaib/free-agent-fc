import { chromium } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';

const baseURL = process.env.SHOWCASE_URL || 'http://localhost:3000';
const host = new URL(baseURL).hostname;
if (!['localhost', '127.0.0.1'].includes(host)) {
  throw new Error('Showcase capture requires a local development instance.');
}
const output = fileURLToPath(new URL('../../../docs/screenshots/', import.meta.url));
await mkdir(output, { recursive: true });
const browser = await chromium.launch();
try {
  const context = await browser.newContext({
    baseURL,
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 1,
  });
  const environment = await context.request.get('/api/environment');
  if (!environment.ok() || !(await environment.json()).demo) {
    throw new Error('Enable demo mode on a seeded local instance before capturing.');
  }
  const page = await context.newPage();
  async function capture(name) {
    await page.evaluate(() => document.fonts.ready);
    await page.screenshot({ path: output + name + '.png', animations: 'disabled', fullPage: true });
    console.log('Captured ' + name + '.png');
  }
  await page.goto('/');
  await page.getByRole('heading', { name: 'Your match centre' }).waitFor();
  await page.locator('.hero h2').waitFor();
  await page.getByRole('heading', { name: 'Games near you' }).waitFor();
  await capture('overview');

  await page.getByRole('button', { name: 'Discover games', exact: true }).first().click();
  await page.getByRole('heading', { name: 'Discover Games', exact: true }).waitFor();
  await page.getByRole('button', { name: 'Details', exact: true }).first().waitFor();
  await capture('discovery');

  const login = await context.request.post('/api/auth/login', {
    data: { email: 'organizer@demo.local', password: 'DemoPassword123!' },
  });
  if (!login.ok()) throw new Error('Demo organizer login failed.');
  await page.goto('/');
  await page.getByRole('button', { name: 'Player workspace' }).click();
  await page.getByRole('heading', { name: 'Operations', exact: true }).waitFor();
  await page.getByRole('heading', { name: 'Registration coverage' }).waitFor();
  await page.locator('.recharts-bar-rectangle path').first().waitFor();
  // Allow the chart animation to finish before recording the populated view.
  await page.waitForTimeout(1500);
  // Capture complete panels without the unbounded schedule below.
  await page
    .locator('section.panelForm')
    .first()
    .screenshot({
      path: output + 'operations.png',
      animations: 'disabled',
    });
  await page
    .locator('section.panelForm .matchrow')
    .first()
    .screenshot({
      path: output + 'match-readiness.png',
      animations: 'disabled',
    });
  console.log('Captured operations.png and match-readiness.png');

  const mobile = await browser.newContext({
    baseURL,
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 2,
    isMobile: true,
    hasTouch: true,
  });
  const mobilePage = await mobile.newPage();
  await mobilePage.goto('/');
  await mobilePage.locator('.hero h2').waitFor();
  await mobilePage.evaluate(() => document.fonts.ready);
  const navTop = await mobilePage.evaluate(() => {
    const nav = document.querySelector('.bottomNav');
    return document.documentElement.scrollHeight - (nav?.getBoundingClientRect().height || 0);
  });
  // Place the fixed navigation at the end of the full-page capture.
  await mobilePage.screenshot({
    path: output + 'mobile.png',
    animations: 'disabled',
    fullPage: true,
    style: `.bottomNav { position: absolute !important; top: ${navTop}px !important; bottom: auto !important; }`,
  });
  console.log('Captured mobile.png');
  await mobile.close();
  await context.close();
} finally {
  await browser.close();
}
