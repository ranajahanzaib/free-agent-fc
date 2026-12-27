'use client';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
type Api = (path: string, data?: unknown) => Promise<any>;
type Item = { id: string; name: string; [key: string]: any };
export function LeagueWorkspace({ api, admin }: { api: Api; admin: boolean }) {
  const qc = useQueryClient();
  const leagues = useQuery<Item[]>({
    queryKey: ['league-data'],
    queryFn: () => api('league-data'),
  });
  const divisions = useQuery<Item[]>({ queryKey: ['divisions'], queryFn: () => api('divisions') });
  const [division, setDivision] = useState(''),
    [message, setMessage] = useState(''),
    [ready, setReady] = useState<any>(null);
  const details = useQuery({
    queryKey: ['division-detail', division],
    queryFn: () => api('division-detail?division=' + division),
    enabled: !!division,
  });
  const fixtures = useQuery<Item[]>({
    queryKey: ['division-fixtures', division],
    queryFn: () => api('division-fixtures?division=' + division),
    enabled: !!division,
  });
  const slots = useQuery<Item[]>({
    queryKey: ['division-slots', division],
    queryFn: () => api('division-slots?division=' + division),
    enabled: !!division && admin,
  });
  const players = useQuery<Item[]>({
    queryKey: ['players'],
    queryFn: () => api('players'),
    enabled: admin,
  });
  const pitches = useQuery<Item[]>({
    queryKey: ['pitches'],
    queryFn: () => api('pitches'),
    enabled: admin,
  });
  const applicants = useQuery<any[]>({
    queryKey: ['league-free-agents', division],
    queryFn: () => api('league-free-agents?division=' + division),
    enabled: !!division,
  });
  async function run(path: string, data: unknown) {
    try {
      const v = await api(path, data);
      setMessage('Saved successfully');
      await qc.invalidateQueries();
      return v;
    } catch (e) {
      setMessage((e as Error).message);
      return null;
    }
  }
  async function action(a: string, data: Record<string, unknown> = {}) {
    const v = await run('divisions', { action: a, division, ...data });
    if (a === 'readiness' && v) setReady(v);
    else if (v) setReady(null);
    return v;
  }
  function submit(e: React.FormEvent<HTMLFormElement>, fn: (f: FormData) => void) {
    e.preventDefault();
    fn(new FormData(e.currentTarget));
  }
  return (
    <>
      <h2>Leagues</h2>
      {admin && (
        <form
          className="panelForm"
          onSubmit={(e) =>
            submit(e, (f) =>
              run('league', { action: 'create', name: f.get('name'), starts: f.get('starts') }),
            )
          }
        >
          <h3>Create league</h3>
          <label>
            Name
            <input name="name" required />
          </label>
          <label>
            Season starts
            <input type="date" name="starts" required />
          </label>
          <button className="primary">Create league</button>
        </form>
      )}
      {admin && (
        <form
          className="panelForm"
          onSubmit={(e) =>
            submit(e, (f) =>
              run('divisions', {
                action: 'create',
                league: f.get('league'),
                name: f.get('name'),
                starts: f.get('starts'),
                ends: f.get('ends'),
                double: f.has('double'),
              }),
            )
          }
        >
          <h3>Create division</h3>
          <label>
            League
            <select name="league" required>
              <option value="">Select league</option>
              {leagues.data?.map((l) => (
                <option key={l.id} value={l.id}>
                  {l.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            Division name
            <input name="name" required />
          </label>
          <label>
            Starts
            <input name="starts" type="date" required />
          </label>
          <label>
            Ends
            <input name="ends" type="date" required />
          </label>
          <label>
            <input name="double" type="checkbox" /> Double round robin
          </label>
          <button className="primary">Create division</button>
        </form>
      )}
      <div className="panelForm">
        <label>
          Division
          <select
            value={division}
            onChange={(e) => {
              setDivision(e.target.value);
              setReady(null);
            }}
          >
            <option value="">Select division</option>
            {divisions.data?.map((d) => (
              <option key={d.id} value={d.id}>
                {d.league} · {d.name}
              </option>
            ))}
          </select>
        </label>
        {division && (
          <>
            <section className="panelForm">
              <h3>League free agents</h3>
              {!admin && (
                <button
                  className="outline"
                  onClick={() => run('league-free-agents', { action: 'apply', division })}
                >
                  Apply as a free agent
                </button>
              )}
              {applicants.data?.map((a) => (
                <article key={a.user}>
                  <p>
                    {a.name} · {a.status}
                  </p>
                  {a.status === 'pending' &&
                    (!admin ? (
                      <button
                        className="outline"
                        onClick={() => run('league-free-agents', { action: 'withdraw', division })}
                      >
                        Withdraw application
                      </button>
                    ) : (
                      <>
                        <form
                          onSubmit={(e) =>
                            submit(e, (f) =>
                              action('roster', { user: a.user, team: f.get('team') }),
                            )
                          }
                        >
                          <label>
                            Assign team
                            <select name="team" required>
                              <option value="">Select team</option>
                              {Object.entries(details.data?.names || {}).map(([id, name]) => (
                                <option key={id} value={id}>
                                  {String(name)}
                                </option>
                              ))}
                            </select>
                          </label>
                          <button className="primary">Assign player</button>
                        </form>
                        <button
                          className="outline"
                          onClick={() =>
                            run('league-free-agents', { action: 'reject', division, user: a.user })
                          }
                        >
                          Reject application
                        </button>
                      </>
                    ))}
                </article>
              ))}
            </section>
            {admin && (
              <>
                <form
                  onSubmit={(e) =>
                    submit(e, (f) =>
                      action('team', { name: f.get('name'), confirmed: f.has('confirmed') }),
                    )
                  }
                >
                  <h3>Register team</h3>
                  <label>
                    Name
                    <input name="name" required />
                  </label>
                  <label>
                    <input type="checkbox" name="confirmed" defaultChecked /> Confirm team
                  </label>
                  <button className="primary">Add team</button>
                </form>
                <form
                  onSubmit={(e) =>
                    submit(e, (f) => action('roster', { team: f.get('team'), user: f.get('user') }))
                  }
                >
                  <h3>Roster player</h3>
                  <label>
                    Team
                    <select name="team" required>
                      <option value="">Select team</option>
                      {Object.entries(details.data?.names || {}).map(([id, n]) => (
                        <option key={id} value={id}>
                          {String(n)}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label>
                    Player
                    <select name="user" required>
                      <option value="">Select player</option>
                      {players.data?.map((p) => (
                        <option key={p.user_id} value={p.user_id}>
                          {p.name}
                        </option>
                      ))}
                    </select>
                  </label>
                  <button className="primary">Add player</button>
                </form>
                <form
                  onSubmit={(e) =>
                    submit(e, (f) =>
                      action('slot', {
                        pitch: f.get('pitch'),
                        referee: f.get('referee'),
                        starts: new Date(String(f.get('starts'))).toISOString(),
                        ends: new Date(String(f.get('ends'))).toISOString(),
                      }),
                    )
                  }
                >
                  <h3>Venue slot</h3>
                  <label>
                    Pitch
                    <select name="pitch" required>
                      <option value="">Select pitch</option>
                      {pitches.data?.map((p) => (
                        <option key={p.id} value={p.id}>
                          {p.name}
                        </option>
                      ))}
                    </select>
                  </label>
                  <label>
                    Referee
                    <select name="referee">
                      <option value="">Unassigned</option>
                      {players.data
                        ?.filter((p) => p.referee)
                        .map((p) => (
                          <option key={p.user_id} value={p.user_id}>
                            {p.name}
                          </option>
                        ))}
                    </select>
                  </label>
                  <label>
                    Starts
                    <input type="datetime-local" name="starts" required />
                  </label>
                  <label>
                    Ends
                    <input type="datetime-local" name="ends" required />
                  </label>
                  <button className="primary">Add slot</button>
                </form>
                <form onSubmit={(e) => submit(e, (f) => action('blackout', { day: f.get('day') }))}>
                  <label>
                    Blackout date
                    <input type="date" name="day" required />
                  </label>
                  <button className="outline">Add blackout</button>
                </form>
                <button className="outline" onClick={() => action('readiness')}>
                  Check launch readiness
                </button>
                {ready && (
                  <div>
                    <p>
                      {ready.teams} teams · {ready.players} players · {ready.slots} slots ·{' '}
                      {ready.refereed} refereed
                    </p>
                    <p>
                      {ready.coverage} teams with goalkeeper coverage · {ready.substitutes}{' '}
                      substitutes · {ready.reliable} players with attendance history
                    </p>
                    {ready.blockers?.map((b: string) => (
                      <p key={b}>⚠ {b}</p>
                    ))}
                  </div>
                )}
                <button
                  className="primary"
                  disabled={!ready || ready.blockers?.length > 0}
                  onClick={() => action('generate')}
                >
                  Publish fixtures
                </button>
              </>
            )}
            {admin && (
              <form
                key={division + JSON.stringify(details.data?.points)}
                onSubmit={(e) =>
                  submit(e, (f) =>
                    action('configure', {
                      win: Number(f.get('win')),
                      draw: Number(f.get('draw')),
                      loss: Number(f.get('loss')),
                      tieBreakers: [f.get('first'), f.get('second'), f.get('third')],
                    }),
                  )
                }
              >
                <h3>Scoring rules</h3>
                {(['win', 'draw', 'loss'] as const).map((key, i) => (
                  <label key={key}>
                    {key} points
                    <input
                      type="number"
                      name={key}
                      min="0"
                      max="100"
                      required
                      defaultValue={
                        details.data?.points?.[key[0].toUpperCase() + key.slice(1)] ?? [3, 1, 0][i]
                      }
                    />
                  </label>
                ))}
                {(['first', 'second', 'third'] as const).map((key, i) => (
                  <label key={key}>
                    {key} tie breaker
                    <select
                      name={key}
                      defaultValue={
                        details.data?.tieBreakers?.[i] || ['difference', 'for', 'head_to_head'][i]
                      }
                    >
                      {['difference', 'for', 'head_to_head'].map((rule) => (
                        <option key={rule} value={rule}>
                          {rule.replaceAll('_', ' ')}
                        </option>
                      ))}
                    </select>
                  </label>
                ))}
                <button className="outline">Save scoring rules</button>
              </form>
            )}
            <h3>League table</h3>
            {details.data?.table?.map((t: any) => (
              <p key={t.id}>
                {details.data.names[t.id]} · P {t.played} · GD {t.difference} · H2H {t.headToHead} ·{' '}
                {t.points} pts
              </p>
            ))}
            <h3>Fixtures</h3>
            {fixtures.data?.map((f) => (
              <div className="matchrow" key={f.id}>
                <div className="grow">
                  <h3>
                    {f.home} v {f.away}
                  </h3>
                  <p>
                    Round {f.round} · {f.starts ? new Date(f.starts).toLocaleString() : ''} ·{' '}
                    {f.pitch}
                  </p>
                  <p>
                    {f.home_score ?? '–'} : {f.away_score ?? '–'}
                  </p>
                </div>
                {admin && (
                  <form
                    onSubmit={(e) =>
                      submit(e, (d) =>
                        action('result', {
                          fixture: f.id,
                          home: Number(d.get('home')),
                          away: Number(d.get('away')),
                        }),
                      )
                    }
                  >
                    <label>
                      Home score
                      <input type="number" name="home" min="0" max="99" required />
                    </label>
                    <label>
                      Away score
                      <input type="number" name="away" min="0" max="99" required />
                    </label>
                    <button className="outline">Save result</button>
                  </form>
                )}
                {admin && f.home_score == null && (
                  <form
                    onSubmit={(e) =>
                      submit(e, (d) => action('move', { fixture: f.id, slot: d.get('slot') }))
                    }
                  >
                    <label>
                      New slot
                      <select name="slot" required>
                        <option value="">Select slot</option>
                        {slots.data?.map((s) => (
                          <option key={s.id} value={s.id}>
                            {new Date(s.starts).toLocaleString()} · {s.pitch}
                          </option>
                        ))}
                      </select>
                    </label>
                    <button className="outline">Move fixture</button>
                  </form>
                )}
              </div>
            ))}
          </>
        )}
      </div>
      {message && <p role="status">{message}</p>}
    </>
  );
}
