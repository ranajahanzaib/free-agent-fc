import { expect, request as playwrightRequest, test } from '@playwright/test';
import { readdir, readFile } from 'node:fs/promises';

async function verificationLink(email: string, dir: string) {
  let link = '';
  await expect
    .poll(
      async () => {
        const files = await readdir(dir).catch(() => [] as string[]);
        for (const file of files.filter((f) => f.endsWith('.eml'))) {
          const content = await readFile(dir + '/' + file, 'utf8');
          if (content.includes('To: ' + email + '\r\n')) {
            link = content.match(/https?:\/\/[^\s]+\?verify=[a-f0-9]+/)?.[0] || '';
            if (link) return true;
          }
        }
        return false;
      },
      { timeout: 20000 },
    )
    .toBeTruthy();
  return link;
}

test('player and organizer complete a match lifecycle', async ({ page, baseURL }, info) => {
  test.skip(
    info.project.name !== 'desktop',
    'Lifecycle is covered on desktop; responsive checks run separately.',
  );
  const organizer = await playwrightRequest.newContext({ baseURL });
  const password = 'DemoPassword123!';
  try {
    expect(
      (
        await organizer.post('/api/auth/login', {
          data: { email: 'organizer@demo.local', password },
        })
      ).ok(),
    ).toBeTruthy();
    const pitches = await (await organizer.get('/api/pitches')).json();
    const title = 'Lifecycle ' + Date.now();
    const created = await organizer.post('/api/matches', {
      data: {
        title,
        pitch: pitches[0].id,
        kickoff: new Date(Date.now() + 10 * 60_000).toISOString(),
        minutes: 90,
        cost: 1000,
        approval: true,
        weeks: 1,
      },
    });
    expect(created.ok(), await created.text()).toBeTruthy();
    const { id: match } = await created.json();
    await page.goto('/');
    await page.getByRole('button', { name: 'FA', exact: true }).click();
    if (process.env.EMAIL_PREVIEW_DIR) {
      const email = 'new-player-' + Date.now() + '@example.test';
      await page.getByRole('button', { name: 'Create account' }).click();
      await page.getByLabel('Display name').fill('New player');
      await page.getByRole('dialog').getByLabel('City', { exact: true }).fill('London');
      await page.getByLabel('I am 18 or older').check();
      await page.getByLabel('Email', { exact: true }).fill(email);
      await page.getByLabel('Password', { exact: true }).fill(password);
      await page.getByRole('button', { name: 'Register', exact: true }).click();
      await expect(page.getByRole('status')).toContainText('Account created');
      await page.goto(await verificationLink(email, process.env.EMAIL_PREVIEW_DIR));
      await expect(page.getByRole('status')).toContainText('Email verified');
      await page.getByRole('button', { name: 'Profile', exact: true }).click();
      await page
        .getByRole('group', { name: 'Positions', exact: true })
        .getByLabel('MID', { exact: true })
        .check();
      const [saved] = await Promise.all([
        page.waitForResponse(
          (r) => r.url().endsWith('/api/profile') && r.request().method() === 'POST',
        ),
        page.getByRole('button', { name: 'Save profile' }).click(),
      ]);
      expect(saved.ok(), await saved.text()).toBeTruthy();
    } else {
      await page.getByLabel('Email', { exact: true }).fill('player@demo.local');
      await page.getByLabel('Password', { exact: true }).fill(password);
      await page.getByRole('button', { name: 'Sign in', exact: true }).click();
    }
    await expect(page.getByRole('button', { name: 'FA', exact: true })).toBeHidden();
    await page.getByRole('button', { name: 'Discover Games', exact: true }).click();
    const card = page
      .locator('article')
      .filter({ has: page.getByRole('heading', { name: title }) });
    await card.getByRole('button', { name: 'Details' }).click();
    await page.getByRole('button', { name: 'Join match' }).click();
    await expect(page.getByRole('status')).toContainText('Saved successfully');
    const me = await (await page.request.get('/api/auth/me')).json();
    expect(
      (
        await organizer.post('/api/registration-action', {
          data: { match, user: me[0].id, action: 'approve' },
        })
      ).ok(),
    ).toBeTruthy();
    let second = '';
    for (let i = 1; i <= 13; i++) {
      const p = await playwrightRequest.newContext({ baseURL });
      try {
        expect(
          (
            await p.post('/api/auth/login', {
              data: { email: 'player' + i + '@demo.local', password },
            })
          ).ok(),
        ).toBeTruthy();
        const user = (await (await p.get('/api/auth/me')).json())[0];
        if (i === 1) second = user.id;
        expect((await p.post('/api/join', { data: { match } })).ok()).toBeTruthy();
        expect(
          (
            await organizer.post('/api/registration-action', {
              data: { match, user: user.id, action: 'approve' },
            })
          ).ok(),
        ).toBeTruthy();
        expect((await p.post('/api/demo-pay', { data: { match } })).ok()).toBeTruthy();
      } finally {
        await p.dispose();
      }
    }
    const draftResponse = await organizer.post('/api/draft', { data: { match, seed: 42 } });
    expect(draftResponse.ok(), await draftResponse.text()).toBeTruthy();
    const draft = await draftResponse.json();
    expect(draft.assignments).toHaveLength(14);
    expect(
      (
        await organizer.post('/api/draft', {
          data: { match, seed: 42, publish: true, assignments: draft.assignments },
        })
      ).ok(),
    ).toBeTruthy();
    const payment = await page.request.post('/api/demo-pay', { data: { match } });
    expect(payment.ok(), await payment.text()).toBeTruthy();
    const organizerId = (await (await organizer.get('/api/auth/me')).json())[0].id;
    const referee = await playwrightRequest.newContext({ baseURL });
    try {
      if (process.env.EMAIL_PREVIEW_DIR) {
        const email = 'referee-' + Date.now() + '@example.test';
        expect(
          (
            await referee.post('/api/auth/register', {
              data: { email, password, name: 'Test referee', city: 'London', adult: true },
            })
          ).ok(),
        ).toBeTruthy();
        const link = new URL(await verificationLink(email, process.env.EMAIL_PREVIEW_DIR));
        expect(
          (
            await referee.post('/api/verify', { data: { token: link.searchParams.get('verify') } })
          ).ok(),
        ).toBeTruthy();
        expect(
          (
            await referee.post('/api/profile', {
              data: {
                name: 'Test referee',
                city: 'London',
                skill: 3,
                positions: ['DEF'],
                referee: true,
              },
            })
          ).ok(),
        ).toBeTruthy();
      } else {
        expect(
          (
            await referee.post('/api/auth/login', {
              data: { email: 'referee@demo.local', password },
            })
          ).ok(),
        ).toBeTruthy();
      }
      const refereeId = (await (await referee.get('/api/auth/me')).json())[0].id;
      const assigned = await organizer.post('/api/assign', {
        data: { match, user: refereeId, kind: 'referee' },
      });
      expect(assigned.ok(), await assigned.text()).toBeTruthy();
      expect(
        (await referee.post('/api/accept-role', { data: { match, kind: 'referee' } })).ok(),
      ).toBeTruthy();
    } finally {
      await referee.dispose();
    }
    expect(
      (
        await organizer.post('/api/assign', { data: { match, user: organizerId, kind: 'kit' } })
      ).ok(),
    ).toBeTruthy();
    expect(
      (await organizer.post('/api/accept-role', { data: { match, kind: 'kit' } })).ok(),
    ).toBeTruthy();
    const start = new Date(Date.now() + 10 * 60_000).toISOString(),
      end = new Date(Date.now() + 100 * 60_000).toISOString();
    expect(
      (
        await organizer.post('/api/reserve', {
          data: { match, pitch: pitches[0].id, starts: start, ends: end },
        })
      ).ok(),
    ).toBeTruthy();
    expect(
      (await organizer.post('/api/confirm-reservation', { data: { match } })).ok(),
    ).toBeTruthy();
    for (const state of ['closed', 'assigned', 'payment_pending', 'confirmed']) {
      const transition = await organizer.post('/api/transition', { data: { match, state } });
      expect(transition.ok(), await transition.text()).toBeTruthy();
    }
    const code = await organizer.post('/api/checkin-code', { data: { match } });
    expect(code.ok()).toBeTruthy();
    await page.goto((await code.json()).url);
    await page.getByRole('button', { name: 'Confirm check-in' }).click();
    await expect(page.getByRole('status')).toContainText('Attendance confirmed');
    expect(
      (
        await organizer.post('/api/attendance', {
          data: { match, user: second, status: 'attended' },
        })
      ).ok(),
    ).toBeTruthy();
  } finally {
    await organizer.dispose();
  }
});
