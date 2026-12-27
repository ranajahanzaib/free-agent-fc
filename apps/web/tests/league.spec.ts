import { expect, request, test } from '@playwright/test';

test('league administrator publishes fixtures and records results', async ({
  page,
  baseURL,
}, info) => {
  test.skip(info.project.name !== 'desktop', 'League workflow runs on desktop.');
  const admin = await request.newContext({ baseURL });
  async function post(path: string, data: unknown) {
    const response = await admin.post('/api/' + path, { data });
    expect(response.ok(), await response.text()).toBeTruthy();
    return response.json();
  }
  try {
    await post('auth/login', { email: 'league@demo.local', password: 'DemoPassword123!' });
    const players = await (await admin.get('/api/players')).json();
    const pitches = await (await admin.get('/api/pitches')).json();
    const keepers = players.filter((p: any) => p.positions.includes('GK'));
    const referee = players.find((p: any) => p.referee);
    expect(keepers.length).toBeGreaterThanOrEqual(2);
    expect(referee).toBeTruthy();
    const start = new Date(Date.now() + 10 * 86400000);
    const end = new Date(Date.now() + 40 * 86400000);
    const name = 'Season ' + Date.now();
    const league = await post('league', {
      action: 'create',
      name,
      starts: start.toISOString().slice(0, 10),
    });
    const division = await post('divisions', {
      action: 'create',
      league: league.id,
      name: 'Division',
      starts: start.toISOString().slice(0, 10),
      ends: end.toISOString().slice(0, 10),
    });
    const teams = [];
    for (let i = 0; i < 2; i++) {
      teams.push(
        await post('divisions', {
          action: 'team',
          division: division.id,
          name: 'Team ' + i,
          confirmed: true,
        }),
      );
    }
    const selected = [
      ...keepers.slice(0, 2),
      ...players
        .filter((p: any) => !keepers.slice(0, 2).some((k: any) => k.user_id === p.user_id))
        .slice(0, 12),
    ];
    for (let i = 0; i < 14; i++) {
      await post('divisions', {
        action: 'roster',
        division: division.id,
        team: teams[i % 2].id,
        user: selected[i].user_id,
      });
    }
    await post('divisions', {
      action: 'slot',
      division: division.id,
      pitch: pitches[0].id,
      referee: referee.user_id,
      starts: start.toISOString(),
      ends: new Date(start.getTime() + 90 * 60000).toISOString(),
    });
    const ready = await post('divisions', { action: 'readiness', division: division.id });
    expect(ready.blockers).toEqual([]);
    await post('divisions', { action: 'generate', division: division.id });
    const fixtures = await (
      await admin.get('/api/division-fixtures?division=' + division.id)
    ).json();
    expect(fixtures).toHaveLength(1);
    await post('divisions', {
      action: 'result',
      division: division.id,
      fixture: fixtures[0].id,
      home: 3,
      away: 1,
    });
    const detail = await (await admin.get('/api/division-detail?division=' + division.id)).json();
    expect(detail.table[0].points).toBe(3);
  } finally {
    await admin.dispose();
  }
});
