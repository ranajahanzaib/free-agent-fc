'use client';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import Image from 'next/image';
import { useRouter } from 'next/navigation';
import QRCode from 'qrcode';
import { useEffect, useState } from 'react';
import { DraftWorkspace } from './draft-workspace';
import { LeagueWorkspace } from './league-workspace';
import { OperationsChart } from './operations-chart';
import { SquadWorkspace } from './squad-workspace';
type User = { id: string; name: string; role: string; city: string };
type Match = { id: string; title: string; state: string; players: number; capacity: number };
type Api = (p: string, d?: unknown) => Promise<any>;
export function WorkspacePanel({
  page,
  user,
  act,
  setModal,
  matches,
  api,
}: {
  page: string;
  user?: User;
  act: (p: string, d: unknown) => Promise<void>;
  setModal: (s: string) => void;
  matches: Match[];
  api: Api;
}) {
  const qc = useQueryClient();
  const routes: Record<string, string> = {
    'Free Agent Pool': 'free-agents',
    'Player Pool': 'players',
    Profile: 'profile-data',
    Settings: 'profile-data',
    Pitches: 'pitches',
    Payments: 'finance',
    Finances: 'reconciliation',
    Leagues: 'league-data',
    Attendance: 'roster',
    Referees: 'players',
    Operations: 'roster',
    'My Teams': 'my-teams',
  };
  const route = routes[page];
  const q = useQuery({ queryKey: [route], queryFn: () => api(route!), enabled: !!route && !!user });
  const capabilities = useQuery({
    queryKey: ['capabilities'],
    queryFn: () => api('capabilities'),
    enabled: page === 'Payments' && !!user,
  });
  const managed = useQuery<any[]>({
    queryKey: ['operations-dashboard'],
    queryFn: () => api('operations-dashboard'),
    enabled: !!user && ['organizer', 'admin'].includes(user.role),
  });
  const managedPitches = useQuery<any[]>({
    queryKey: ['manage-pitches'],
    queryFn: () => api('manage-pitches'),
    enabled: page === 'Pitches' && !!user && ['organizer', 'admin'].includes(user.role),
  });
  const ownedMatches: Match[] = (managed.data || []).map(
    (x) => matches.find((m) => m.id === x.id) || x,
  );
  const [qr, setQr] = useState('');
  const [position, setPosition] = useState(''),
    [cityFilter, setCityFilter] = useState('');
  const [match, setMatch] = useState(''),
    [seed, setSeed] = useState(42),
    [draft, setDraft] = useState<any[]>([]),
    [err, setErr] = useState(''),
    [league, setLeague] = useState('');
  useEffect(() => {
    if (page === 'Matches') {
      const selected = new URLSearchParams(location.search).get('match') || '';
      queueMicrotask(() => setMatch(selected));
    }
  }, [page]);
  async function run(p: string, d: unknown) {
    try {
      const v = await api(p, d);
      await qc.invalidateQueries();
      setErr('');
      return v;
    } catch (e) {
      setErr((e as Error).message);
      return null;
    }
  }
  async function submit(
    e: React.FormEvent<HTMLFormElement>,
    p: string,
    transform: (f: FormData) => unknown,
  ) {
    e.preventDefault();
    await run(p, transform(new FormData(e.currentTarget)));
  }
  const pitches = useQuery({
    queryKey: ['pitches'],
    queryFn: () => api('pitches'),
    enabled: page === 'Matches' && !!user,
  });
  const people = useQuery({
    queryKey: ['players'],
    queryFn: () => api('players'),
    enabled: !!user && ['Referees', 'Player Pool'].includes(page),
  });
  const roster = useQuery({
    queryKey: ['manage-roster'],
    queryFn: () => api('manage-roster'),
    enabled: page === 'Matches' && !!user && ['organizer', 'admin'].includes(user.role),
  });
  const profile = q.data?.[0];
  return (
    <>
      <div className="sectionHead">
        <div>
          <div className="kicker">WORKSPACE</div>
          <h2>{page}</h2>
        </div>
      </div>
      {!user ? (
        <button className="primary" onClick={() => setModal('Sign in')}>
          Sign in to continue
        </button>
      ) : (
        <>
          {page === 'Operations' && ['organizer', 'admin'].includes(user.role) && (
            <OperationsChart api={api} />
          )}
          {q.isError && (
            <p role="alert">
              Unable to load records. <button onClick={() => q.refetch()}>Retry</button>
            </p>
          )}
          {q.isLoading && route && <p>Loading…</p>}
          {['Profile', 'Settings'].includes(page) && profile && (
            <form
              className="panelForm"
              key={profile.name}
              onSubmit={(e) =>
                submit(e, 'profile', (f) => ({
                  name: f.get('name'),
                  city: f.get('city'),
                  area: f.get('area'),
                  availability: f.get('availability'),
                  experience: f.get('experience'),
                  preferredTimes: f.get('preferredTimes'),
                  secondaryPositions: f.getAll('secondaryPositions'),
                  skill: Number(f.get('skill')),
                  positions: f.getAll('positions'),
                  keeper: f.has('keeper'),
                  referee: f.has('referee'),
                  kit: f.has('kit'),
                  availableForGames: f.has('availableForGames'),
                }))
              }
            >
              <label>
                Display name
                <input name="name" required defaultValue={profile.name} />
              </label>
              <label>
                City
                <input name="city" required defaultValue={profile.city} />
              </label>
              <label>
                Playing area
                <input name="area" defaultValue={profile.area} />
              </label>
              <label>
                Weekly availability
                <input name="availability" defaultValue={profile.availability} />
              </label>
              <label>
                Playing experience
                <input name="experience" defaultValue={profile.experience} />
              </label>
              <label>
                Preferred playing times
                <input name="preferredTimes" defaultValue={profile.preferred_times} />
              </label>
              <label>
                Skill level
                <select name="skill" defaultValue={profile.skill}>
                  {[1, 2, 3, 4, 5].map((n) => (
                    <option key={n}>{n}</option>
                  ))}
                </select>
              </label>
              <fieldset>
                <legend>Positions</legend>
                {['GK', 'DEF', 'MID', 'FWD'].map((p) => (
                  <label key={p}>
                    <input
                      type="checkbox"
                      name="positions"
                      value={p}
                      defaultChecked={profile.positions?.includes(p)}
                    />{' '}
                    {p}
                  </label>
                ))}
              </fieldset>
              <fieldset>
                <legend>Secondary positions</legend>
                {['GK', 'DEF', 'MID', 'FWD'].map((p) => (
                  <label key={p}>
                    <input
                      type="checkbox"
                      name="secondaryPositions"
                      value={p}
                      defaultChecked={profile.secondary_positions?.includes(p)}
                    />{' '}
                    {p}
                  </label>
                ))}
              </fieldset>
              {['keeper', 'referee', 'kit'].map((p) => (
                <label key={p}>
                  <input type="checkbox" name={p} defaultChecked={profile[p]} /> Willing to {p}
                </label>
              ))}
              <label>
                <input
                  type="checkbox"
                  name="availableForGames"
                  defaultChecked={profile.available_for_games}
                />
                List me as an available free agent
              </label>
              <button className="primary">Save profile</button>
            </form>
          )}
          {page === 'Profile' && <AccountControls api={api} role={user.role} run={run} />}
          {page === 'Profile' && <AvailabilityCalendar api={api} run={run} />}
          {page === 'Profile' && ['organizer', 'admin'].includes(user.role) && (
            <OrganizationControls api={api} run={run} />
          )}
          {page === 'Profile' && <AttendanceDisputes api={api} run={run} organizer={false} />}
          {page === 'Attendance' && ['organizer', 'admin'].includes(user.role) && (
            <AttendanceDisputes api={api} run={run} organizer />
          )}
          {page === 'Settings' && user.role === 'admin' && <RoleReviews api={api} run={run} />}
          {page === 'Settings' && <NotificationSettings api={api} run={run} />}
          {['Free Agent Pool', 'Player Pool'].includes(page) && (
            <div className="viewTabs">
              <label>
                Position{' '}
                <select value={position} onChange={(e) => setPosition(e.target.value)}>
                  <option value="">All</option>
                  {['GK', 'DEF', 'MID', 'FWD'].map((p) => (
                    <option key={p}>{p}</option>
                  ))}
                </select>
              </label>
              <label>
                City{' '}
                <input
                  value={cityFilter}
                  onChange={(e) => setCityFilter(e.target.value)}
                  placeholder="Filter city"
                />
              </label>
            </div>
          )}
          {['Free Agent Pool', 'Player Pool', 'Referees', 'Pitches'].includes(page) &&
            q.data
              ?.filter(
                (p: any) =>
                  (!position || p.positions?.includes(position)) &&
                  (!cityFilter || p.city?.toLowerCase().includes(cityFilter.toLowerCase())),
              )
              .filter((p: any) => page !== 'Referees' || p.referee)
              .map((p: any) => (
                <article className="matchrow" key={p.id || p.user_id}>
                  <div className="grow">
                    {page === 'Pitches' && p.has_photo && (
                      <Image
                        unoptimized
                        width={100}
                        height={70}
                        className="pitchThumb"
                        src={'/api/pitch-photo?pitch=' + p.id}
                        alt={p.name}
                      />
                    )}
                    <h3>{p.name}</h3>
                    <p>
                      {p.city} · {p.surface || 'Skill ' + p.skill + '/5'} {p.positions?.join(' / ')}
                    </p>
                    {page === 'Free Agent Pool' && (
                      <p>
                        {p.availability || 'Availability not specified'} ·{' '}
                        {p.reliability == null
                          ? 'New attendance record'
                          : p.reliability + '% reliability'}
                      </p>
                    )}
                  </div>
                </article>
              ))}
          {page === 'My Teams' && <SquadWorkspace api={api} matches={matches} />}
          {page === 'My Teams' &&
            q.data?.map((p: any) => (
              <article className="matchrow" key={p.id + p.name}>
                <div className="grow">
                  <h3>{p.title}</h3>
                  <p>
                    Team {p.team + 1} · {p.name} · {p.position}
                  </p>
                </div>
              </article>
            ))}
          {page === 'Payments' &&
            q.data?.map((p: any) => (
              <article className="matchrow" key={p.match}>
                <div className="grow">
                  <h3>{p.title}</h3>
                  <p>
                    £{(p.cost / 100).toFixed(2)} · {p.payment}
                  </p>
                  {p.payment !== 'unpaid' && <PaymentReceipt match={p.match} api={api} />}
                </div>
                {p.payment === 'unpaid' && (
                  <>
                    {capabilities.data?.stripe && (
                      <button
                        className="primary"
                        onClick={async () => {
                          const v = await run('checkout', { match: p.match });
                          if (v?.url) window.location.href = v.url;
                        }}
                      >
                        Stripe checkout
                      </button>
                    )}
                    {capabilities.data?.demoPayments && (
                      <button
                        className="outline"
                        onClick={() => run('demo-pay', { match: p.match })}
                      >
                        Demo payment
                      </button>
                    )}
                  </>
                )}
              </article>
            ))}
          {page === 'Pitches' && ['organizer', 'admin'].includes(user.role) && (
            <form
              className="panelForm"
              onSubmit={async (e) => {
                e.preventDefault();
                const f = new FormData(e.currentTarget);
                const file = f.get('photo');
                if (!(file instanceof File) || !file.size) return;
                try {
                  const res = await fetch(
                    '/api/pitch-photo?pitch=' + encodeURIComponent(String(f.get('pitch'))),
                    { method: 'POST', headers: { 'Content-Type': file.type }, body: file },
                  );
                  if (!res.ok) throw Error('Photo upload failed');
                  setErr('Photo saved');
                  await qc.invalidateQueries();
                } catch (err) {
                  setErr((err as Error).message);
                }
              }}
            >
              <h3>Upload pitch photograph</h3>
              <label>
                Pitch
                <select name="pitch" required>
                  <option value="">Select pitch</option>
                  {managedPitches.data?.map((p: any) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Licensed JPEG or PNG
                <input type="file" name="photo" accept="image/jpeg,image/png" required />
              </label>
              <button className="primary">Upload photograph</button>
            </form>
          )}
          {page === 'Pitches' && ['organizer', 'admin'].includes(user.role) && (
            <PitchManager pitches={managedPitches.data || []} run={run} />
          )}
          {['Referees', 'Player Pool'].includes(page) &&
            ['organizer', 'admin'].includes(user.role) && (
              <form
                className="panelForm"
                onSubmit={(e) =>
                  submit(e, page === 'Referees' ? 'assign' : 'invite', (f) => ({
                    match: f.get('match'),
                    user: f.get('user'),
                    kind: 'referee',
                  }))
                }
              >
                <h3>{page === 'Referees' ? 'Assign referee' : 'Invite player'}</h3>
                <label>
                  Match
                  <select name="match" required>
                    <option value="">Select match</option>
                    {ownedMatches.map((m) => (
                      <option key={m.id} value={m.id}>
                        {m.title}
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  Player
                  <select name="user" required>
                    <option value="">Select player</option>
                    {people.data?.map((p: any) => (
                      <option key={p.user_id} value={p.user_id}>
                        {p.name}
                      </option>
                    ))}
                  </select>
                </label>
                <button className="primary">Send request</button>
              </form>
            )}
          {page === 'Referees' && (
            <EquipmentPanel api={api} run={run} matches={ownedMatches} role={user.role} />
          )}
          {page === 'Team Draft' && <DraftWorkspace matches={ownedMatches} api={api} />}
          {page === 'Matches' && ['organizer', 'admin'].includes(user.role) && (
            <form
              className="panelForm"
              onSubmit={(e) =>
                submit(e, 'matches', (f) => ({
                  title: f.get('title'),
                  pitch: f.get('pitch'),
                  kickoff: new Date(String(f.get('kickoff'))).toISOString(),
                  minutes: Number(f.get('minutes')),
                  cost: Math.round(Number(f.get('cost')) * 100),
                  weeks: Number(f.get('weeks')),
                  approval: f.has('approval'),
                  instructions: f.get('instructions'),
                  deadline: f.get('deadline')
                    ? new Date(String(f.get('deadline'))).toISOString()
                    : '',
                  paymentDeadline: f.get('paymentDeadline')
                    ? new Date(String(f.get('paymentDeadline'))).toISOString()
                    : '',
                  capacity: Number(f.get('capacity')),
                  reliabilityReviewBelow:
                    f.get('reliabilityReviewBelow') === ''
                      ? null
                      : Number(f.get('reliabilityReviewBelow')),
                  minimum: Number(f.get('minimum')),
                  level: f.get('level'),
                  formation: (
                    {
                      '2-2-2': ['GK', 'DEF', 'DEF', 'MID', 'MID', 'FWD', 'FWD'],
                      '3-2-1': ['GK', 'DEF', 'DEF', 'DEF', 'MID', 'MID', 'FWD'],
                      '2-3-1': ['GK', 'DEF', 'DEF', 'MID', 'MID', 'MID', 'FWD'],
                    } as Record<string, string[]>
                  )[String(f.get('formation'))],
                }))
              }
            >
              <h3>Create match</h3>
              <label>
                Title
                <input required name="title" />
              </label>
              <label>
                Pitch
                <select required name="pitch">
                  <option value="">Select pitch</option>
                  {pitches.data?.map((p: any) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Kickoff
                <input required type="datetime-local" name="kickoff" />
              </label>
              <label>
                Minutes
                <input type="number" name="minutes" defaultValue="90" />
              </label>
              <label>
                Cost per player (£)
                <input type="number" step=".01" min="0" name="cost" defaultValue="10" />
              </label>
              <label>
                Player cap
                <input type="number" name="capacity" min="2" max="100" defaultValue="14" required />
              </label>
              <label>
                Minimum players
                <input type="number" name="minimum" min="2" max="100" defaultValue="14" required />
              </label>
              <label>
                Level
                <select name="level">
                  <option>All levels</option>
                  <option>Casual</option>
                  <option>Competitive</option>
                </select>
              </label>
              <label>
                Formation
                <select name="formation">
                  <option>2-2-2</option>
                  <option>3-2-1</option>
                  <option>2-3-1</option>
                </select>
              </label>
              <label>
                Repeat weeks
                <input type="number" name="weeks" min="1" max="12" defaultValue="1" />
              </label>
              <label>
                <input type="checkbox" name="approval" /> Require approval
              </label>
              <label>
                Registration deadline (optional)
                <input name="deadline" type="datetime-local" />
              </label>
              <label>
                Payment deadline (optional)
                <input name="paymentDeadline" type="datetime-local" />
              </label>
              <label>
                Review established reliability below (%) (optional)
                <input name="reliabilityReviewBelow" type="number" min="0" max="100" />
              </label>
              <label>
                Arrival instructions
                <input name="instructions" />
              </label>
              <button className="primary">Create match</button>
            </form>
          )}
          {page === 'Matches' && ['organizer', 'admin'].includes(user.role) && (
            <div className="panelForm">
              <h3>Match management</h3>
              <label>
                Match
                <select
                  value={match}
                  onChange={(e) => {
                    setMatch(e.target.value);
                    setQr('');
                  }}
                >
                  <option value="">Select match</option>
                  {ownedMatches.map((m) => (
                    <option key={m.id} value={m.id}>
                      {m.title} · {m.state}
                    </option>
                  ))}
                </select>
              </label>
              {match && (
                <>
                  {['in_progress', 'completed'].includes(
                    ownedMatches.find((m) => m.id === match)?.state || '',
                  ) && (
                    <form
                      onSubmit={(e) =>
                        submit(e, 'match-result', (f) => ({
                          match,
                          home: Number(f.get('home')),
                          away: Number(f.get('away')),
                        }))
                      }
                    >
                      <h3>Match result</h3>
                      <label>
                        Team A score
                        <input name="home" type="number" min="0" max="99" required />
                      </label>
                      <label>
                        Team B score
                        <input name="away" type="number" min="0" max="99" required />
                      </label>
                      <button className="outline">Save result</button>
                    </form>
                  )}
                  <button
                    className="outline"
                    onClick={async () => {
                      const v = await run('checkin-code', { match });
                      if (v?.url) setQr(await QRCode.toDataURL(v.url));
                    }}
                  >
                    Generate check-in QR
                  </button>
                  <form
                    onSubmit={(e) =>
                      submit(e, 'reschedule', (f) => ({
                        match,
                        pitch: f.get('pitch'),
                        starts: new Date(String(f.get('starts'))).toISOString(),
                      }))
                    }
                  >
                    <h3>Reschedule match</h3>
                    <label>
                      New pitch
                      <select name="pitch" required>
                        <option value="">Select pitch</option>
                        {pitches.data?.map((p: any) => (
                          <option key={p.id} value={p.id}>
                            {p.name}
                          </option>
                        ))}
                      </select>
                    </label>
                    <label>
                      New kickoff
                      <input type="datetime-local" name="starts" required />
                    </label>
                    <button className="outline">Save new schedule</button>
                  </form>
                  <form
                    onSubmit={(e) =>
                      submit(e, 'reserve', (f) => ({
                        match,
                        pitch: f.get('pitch'),
                        starts: new Date(String(f.get('starts'))).toISOString(),
                        ends: new Date(String(f.get('ends'))).toISOString(),
                      }))
                    }
                  >
                    <h3>Pitch reservation</h3>
                    <label>
                      Pitch
                      <select name="pitch" required>
                        <option value="">Select pitch</option>
                        {pitches.data?.map((p: any) => (
                          <option key={p.id} value={p.id}>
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
                    <button className="outline">Request reservation</button>
                  </form>
                  <form
                    onSubmit={(e) =>
                      submit(e, 'confirm-reservation', (f) => ({
                        match,
                        reference: f.get('reference'),
                      }))
                    }
                  >
                    <label>
                      External booking reference
                      <input name="reference" />
                    </label>
                    <button className="outline">Confirm external booking</button>
                  </form>
                  {qr && (
                    <Image
                      unoptimized
                      src={qr}
                      alt="Time-limited match check-in QR code"
                      width={180}
                      height={180}
                    />
                  )}
                  <div className="viewTabs">
                    {(nextStates[ownedMatches.find((m) => m.id === match)?.state || ''] || []).map(
                      (s) => (
                        <button key={s} onClick={() => run('transition', { match, state: s })}>
                          Set {s.replaceAll('_', ' ')}
                        </button>
                      ),
                    )}
                  </div>
                  {roster.data
                    ?.filter((r: any) => r.match === match)
                    .map((r: any) => (
                      <div className="matchrow" key={r.id}>
                        <div className="grow">
                          <h3>{r.name}</h3>
                          <p>
                            {r.status} · {r.payment}
                          </p>
                        </div>
                        {['pending', 'waitlisted'].includes(r.status) && (
                          <>
                            <button
                              className="primary"
                              onClick={() =>
                                run('registration-action', { match, user: r.id, action: 'approve' })
                              }
                            >
                              Approve
                            </button>
                            <button
                              className="outline"
                              onClick={() =>
                                run('registration-action', { match, user: r.id, action: 'reject' })
                              }
                            >
                              Reject
                            </button>
                          </>
                        )}
                      </div>
                    ))}
                </>
              )}
            </div>
          )}
          {page === 'Finances' &&
            q.data?.map((p: any) => <RefundForm key={p.id} payment={p} run={run} />)}
          {page === 'Finances' && ['organizer', 'admin'].includes(user.role) && (
            <form
              className="panelForm"
              onSubmit={(e) =>
                submit(e, 'costs', (f) => ({
                  match: f.get('match'),
                  ...Object.fromEntries(
                    ['pitch', 'referee', 'equipment', 'discount', 'subsidy', 'fee'].map((k) => [
                      k,
                      Math.round(Number(f.get(k)) * 100),
                    ]),
                  ),
                  players: Number(f.get('players')),
                }))
              }
            >
              <h3>Calculate pitch shares</h3>
              <label>
                Match
                <select name="match" required>
                  <option value="">Select match</option>
                  {ownedMatches.map((m) => (
                    <option key={m.id} value={m.id}>
                      {m.title}
                    </option>
                  ))}
                </select>
              </label>
              {['pitch', 'referee', 'equipment', 'discount', 'subsidy', 'fee'].map((k) => (
                <label key={k}>
                  {k} (£)
                  <input type="number" min="0" step=".01" name={k} defaultValue="0" required />
                </label>
              ))}
              <label>
                Paying players
                <input type="number" min="1" max="100" name="players" defaultValue="14" required />
              </label>
              <button className="primary">Save cost breakdown</button>
            </form>
          )}
          {['Attendance', 'Operations'].includes(page) &&
            q.data?.map((p: any) => (
              <article className="matchrow" key={p.match + p.id}>
                <div className="grow">
                  <h3>{p.name}</h3>
                  <p>
                    {p.attendance} · {p.payment}
                  </p>
                </div>
                <select
                  aria-label={'Attendance for ' + p.name}
                  value={p.attendance}
                  onChange={(e) =>
                    run('attendance', { match: p.match, user: p.id, status: e.target.value })
                  }
                >
                  {[
                    'unverified',
                    'attended',
                    'late',
                    'excused',
                    'late_cancel',
                    'no_show',
                    'disputed',
                  ].map((s) => (
                    <option key={s}>{s}</option>
                  ))}
                </select>
              </article>
            ))}
          {page === 'Leagues' && <LeagueWorkspace api={api} admin={user.role === 'admin'} />}
          {err && <p role="alert">{err}</p>}
        </>
      )}
    </>
  );
}

const nextStates: Record<string, string[]> = {
  draft: ['open', 'cancelled'],
  open: ['closed', 'cancelled'],
  closed: ['assigned', 'cancelled'],
  assigned: ['payment_pending', 'cancelled'],
  payment_pending: ['confirmed', 'cancelled'],
  confirmed: ['in_progress', 'cancelled'],
  in_progress: ['completed'],
};

function AccountControls({
  api,
  role,
  run,
}: {
  api: Api;
  role: string;
  run: (p: string, d: unknown) => Promise<any>;
}) {
  const router = useRouter();
  const q = useQuery({ queryKey: ['role-request'], queryFn: () => api('role-request') });
  const [confirm, setConfirm] = useState(false),
    [password, setPassword] = useState('');
  return (
    <div className="panelForm">
      <h3>Account controls</h3>
      {role === 'player' && (
        <>
          <p>Organizer request: {q.data?.[0]?.status || 'None'}</p>
          <button
            className="outline"
            disabled={q.data?.[0]?.status === 'pending'}
            onClick={() => run('role-request', { action: 'request' })}
          >
            Request organizer access
          </button>
        </>
      )}
      <button
        className="outline"
        onClick={async () => {
          const data = await api('account-export');
          const url = URL.createObjectURL(
            new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }),
          );
          const a = document.createElement('a');
          a.href = url;
          a.download = 'free-agent-account.json';
          a.click();
          URL.revokeObjectURL(url);
        }}
      >
        Export account data
      </button>
      {!confirm ? (
        <button className="outline" onClick={() => setConfirm(true)}>
          Delete account
        </button>
      ) : (
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            const v = await run('account-delete', { password });
            if (v) router.replace('/');
          }}
        >
          <p>
            This removes your profile and access. Required transaction records are retained without
            your profile.
          </p>
          <label>
            Confirm password
            <input
              type="password"
              required
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </label>
          <button className="primary">Confirm deletion</button>
          <button type="button" onClick={() => setConfirm(false)}>
            Cancel
          </button>
        </form>
      )}
    </div>
  );
}
function RoleReviews({ api, run }: { api: Api; run: (p: string, d: unknown) => Promise<any> }) {
  const q = useQuery({ queryKey: ['role-request'], queryFn: () => api('role-request') });
  return (
    <div className="panelForm">
      <h3>Organizer requests</h3>
      {q.data?.map((r: any) => (
        <div key={r.id}>
          <p>{r.name}</p>
          <button
            className="outline"
            onClick={() => run('role-request', { user: r.id, action: 'approve' })}
          >
            Approve
          </button>
          <button
            className="outline"
            onClick={() => run('role-request', { user: r.id, action: 'reject' })}
          >
            Reject
          </button>
        </div>
      ))}
    </div>
  );
}

function OrganizationControls({
  api,
  run,
}: {
  api: Api;
  run: (p: string, d: unknown) => Promise<any>;
}) {
  const q = useQuery<any[]>({ queryKey: ['organization'], queryFn: () => api('organization') });
  const [organization, setOrganization] = useState('');
  const orgs = [...new Map((q.data || []).map((o) => [o.id, o])).values()];
  return (
    <div className="panelForm">
      <h3>Organization access</h3>
      {orgs.map((o) => (
        <p key={o.id}>{o.name}</p>
      ))}
      <form
        onSubmit={async (e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          await run('organization', {
            organization,
            email: f.get('email'),
            role: f.get('role'),
            action: 'add',
          });
        }}
      >
        <label>
          Workspace
          <select required value={organization} onChange={(e) => setOrganization(e.target.value)}>
            <option value="">Select workspace</option>
            {orgs.map((o) => (
              <option key={o.id} value={o.id}>
                {o.name}
              </option>
            ))}
          </select>
        </label>
        <label>
          Approved workspace email
          <input type="email" name="email" required />
        </label>
        <label>
          Access role
          <select name="role">
            <option value="organizer">Organizer</option>
            <option value="admin">Administrator</option>
          </select>
        </label>
        <button className="primary">Grant access</button>
        <button
          type="button"
          className="outline"
          onClick={async (e) => {
            const f = new FormData(e.currentTarget.form!);
            await run('organization', { organization, email: f.get('email'), action: 'remove' });
          }}
        >
          Remove access
        </button>
      </form>
    </div>
  );
}

function PaymentReceipt({ match, api }: { match: string; api: Api }) {
  const [open, setOpen] = useState(false);
  const q = useQuery<any[]>({
    queryKey: ['receipt', match],
    queryFn: () => api('receipt?match=' + match),
    enabled: open,
  });
  const receipt = q.data?.[0];
  return (
    <div>
      <button className="outline" onClick={() => setOpen(!open)}>
        {open ? 'Hide receipt' : 'View receipt'}
      </button>
      {open &&
        (q.isLoading ? (
          <p>Loading receipt…</p>
        ) : q.isError ? (
          <p role="alert">Receipt unavailable.</p>
        ) : (
          receipt && (
            <div>
              <p>Receipt {receipt.id}</p>
              <p>
                {receipt.title} · {receipt.currency.toUpperCase()}{' '}
                {(receipt.amount / 100).toFixed(2)}
              </p>
              <p>
                {new Date(receipt.created_at).toLocaleString()} · Refunded{' '}
                {(receipt.refunded / 100).toFixed(2)}
              </p>
              {receipt.test_simulated && <p>Simulated payment</p>}
            </div>
          )
        ))}
    </div>
  );
}

function AvailabilityCalendar({
  api,
  run,
}: {
  api: Api;
  run: (p: string, d: unknown) => Promise<any>;
}) {
  const q = useQuery<any[]>({ queryKey: ['availability'], queryFn: () => api('availability') });
  const env = useQuery({ queryKey: ['environment'], queryFn: () => api('environment') });
  const days = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
  return (
    <div className="panelForm">
      <h3>Weekly availability</h3>
      <p>
        Times use {env.data?.timezone || 'Europe/London'}. Hard windows restrict match registration.
      </p>
      {q.data?.map((w) => (
        <div key={w.id}>
          <p>
            {days[w.weekday]} · {w.starts.slice(0, 5)}–{w.ends.slice(0, 5)} ·{' '}
            {w.hard ? 'Required' : 'Preferred'}
          </p>
          <button
            className="outline"
            onClick={() => run('availability', { action: 'delete', id: w.id })}
          >
            Remove window
          </button>
        </div>
      ))}
      <form
        onSubmit={async (e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          await run('availability', {
            action: 'add',
            weekday: Number(f.get('day')),
            starts: f.get('starts'),
            ends: f.get('ends'),
            hard: f.has('hard'),
          });
        }}
      >
        <label>
          Day
          <select name="day">
            {days.map((day, i) => (
              <option key={day} value={i}>
                {day}
              </option>
            ))}
          </select>
        </label>
        <label>
          Starts
          <input type="time" name="starts" required />
        </label>
        <label>
          Ends
          <input type="time" name="ends" required />
        </label>
        <label>
          <input type="checkbox" name="hard" /> Hard availability window
        </label>
        <button className="primary">Add window</button>
      </form>
    </div>
  );
}

function PitchManager({
  pitches,
  run,
}: {
  pitches: any[];
  run: (p: string, d: unknown) => Promise<any>;
}) {
  const [id, setId] = useState('');
  const pitch = pitches.find((p) => p.id === id) || {};
  return (
    <form
      className="panelForm"
      key={id}
      onSubmit={async (e) => {
        e.preventDefault();
        const f = new FormData(e.currentTarget);
        await run('manage-pitches', {
          id,
          ...Object.fromEntries(
            [
              'name',
              'city',
              'address',
              'surface',
              'facilities',
              'accessibility',
              'bookingPolicy',
              'contact',
            ].map((k) => [k, f.get(k)]),
          ),
          lat: Number(f.get('lat')),
          lng: Number(f.get('lng')),
          hourly: Math.round(Number(f.get('hourly')) * 100),
          indoor: f.has('indoor'),
          lighting: f.has('lighting'),
        });
      }}
    >
      <h3>Manage pitches</h3>
      <label>
        Pitch
        <select value={id} onChange={(e) => setId(e.target.value)}>
          <option value="">Create pitch</option>
          {pitches.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </label>
      {(
        [
          'name',
          'city',
          'address',
          'surface',
          'facilities',
          'accessibility',
          'bookingPolicy',
          'contact',
        ] as const
      ).map((k) => (
        <label key={k}>
          {k === 'bookingPolicy' ? 'Booking policy' : k[0].toUpperCase() + k.slice(1)}
          <input
            name={k}
            required={['name', 'city', 'address', 'surface'].includes(k)}
            defaultValue={pitch[k === 'bookingPolicy' ? 'booking_policy' : k] || ''}
          />
        </label>
      ))}
      <label>
        Latitude
        <input
          name="lat"
          type="number"
          step="any"
          min="-90"
          max="90"
          required
          defaultValue={pitch.lat}
        />
      </label>
      <label>
        Longitude
        <input
          name="lng"
          type="number"
          step="any"
          min="-180"
          max="180"
          required
          defaultValue={pitch.lng}
        />
      </label>
      <label>
        Hourly cost (£)
        <input
          name="hourly"
          type="number"
          min="0"
          step=".01"
          required
          defaultValue={(pitch.hourly || 0) / 100}
        />
      </label>
      <label>
        <input type="checkbox" name="indoor" defaultChecked={pitch.indoor} /> Indoor
      </label>
      <label>
        <input type="checkbox" name="lighting" defaultChecked={pitch.lighting} /> Lighting
      </label>
      <button className="primary">Save pitch</button>
    </form>
  );
}

function AttendanceDisputes({
  api,
  run,
  organizer,
}: {
  api: Api;
  run: (p: string, d: unknown) => Promise<any>;
  organizer: boolean;
}) {
  const history = useQuery<any[]>({
    queryKey: ['attendance-history'],
    queryFn: () => api('attendance-history'),
    enabled: !organizer,
  });
  const disputes = useQuery<any[]>({
    queryKey: ['attendance-disputes'],
    queryFn: () => api('attendance-disputes'),
    enabled: organizer,
  });
  return (
    <div className="panelForm">
      <h3>{organizer ? 'Attendance disputes' : 'Attendance history'}</h3>
      {!organizer &&
        history.data?.map((h) => (
          <article key={h.match}>
            <p>
              {h.title} · {h.attendance}
              {h.disputed ? ' · Under review' : ''}
            </p>
            {!h.disputed &&
              ['attended', 'late', 'excused', 'late_cancel', 'no_show'].includes(h.attendance) && (
                <form
                  onSubmit={async (e) => {
                    e.preventDefault();
                    const f = new FormData(e.currentTarget);
                    await run('attendance-disputes', {
                      action: 'open',
                      match: h.match,
                      reason: f.get('reason'),
                    });
                  }}
                >
                  <label>
                    Reason for dispute
                    <input name="reason" minLength={3} maxLength={1000} required />
                  </label>
                  <button className="outline">Dispute attendance</button>
                </form>
              )}
          </article>
        ))}
      {organizer &&
        disputes.data?.map((d) => (
          <article key={d.id}>
            <p>
              {d.title} · {d.name} · {d.status}
            </p>
            <p>{d.reason}</p>
            {d.status === 'open' && (
              <form
                onSubmit={async (e) => {
                  e.preventDefault();
                  const f = new FormData(e.currentTarget);
                  await run('attendance-disputes', {
                    action: 'resolve',
                    dispute: d.id,
                    status: f.get('status'),
                    reason: f.get('reason'),
                  });
                }}
              >
                <label>
                  Resolution
                  <select name="status">
                    {[
                      'dismissed',
                      'attended',
                      'late',
                      'excused',
                      'late_cancel',
                      'no_show',
                      'unverified',
                    ].map((s) => (
                      <option key={s}>{s}</option>
                    ))}
                  </select>
                </label>
                <label>
                  Review notes
                  <input name="reason" minLength={3} maxLength={1000} required />
                </label>
                <button className="outline">Resolve dispute</button>
              </form>
            )}
          </article>
        ))}
    </div>
  );
}

function RefundForm({
  payment: p,
  run,
}: {
  payment: any;
  run: (p: string, d: unknown) => Promise<any>;
}) {
  const [key] = useState(() => crypto.randomUUID());
  return (
    <article className="panelForm">
      <h3>{p.title}</h3>
      <p>
        {p.name} · £{(p.amount / 100).toFixed(2)} paid · £{(p.refunded / 100).toFixed(2)}{' '}
        reserved/refunded
      </p>
      {p.amount > p.refunded && (
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            await run('refund', {
              match: p.match,
              user: p.user,
              key,
              amount: Math.round(Number(f.get('amount')) * 100),
              reason: f.get('reason'),
            });
          }}
        >
          <label>
            Refund amount (£)
            <input
              name="amount"
              type="number"
              min=".01"
              max={(p.amount - p.refunded) / 100}
              step=".01"
              required
            />
          </label>
          <label>
            Reason
            <input name="reason" minLength={3} required />
          </label>
          <button className="outline">Issue refund</button>
        </form>
      )}
    </article>
  );
}

function NotificationSettings({
  api,
  run,
}: {
  api: Api;
  run: (p: string, d: unknown) => Promise<any>;
}) {
  const q = useQuery({
    queryKey: ['notification-preferences'],
    queryFn: () => api('notification-preferences'),
  });
  return (
    <form
      className="panelForm"
      key={JSON.stringify(q.data)}
      onSubmit={async (e) => {
        e.preventDefault();
        const f = new FormData(e.currentTarget);
        const categories = [
          'matches',
          'payments',
          'teams',
          'coordination',
          'reminders',
          'attendance',
          'fixtures',
        ];
        await run('notification-preferences', {
          email: f.has('email'),
          categories: Object.fromEntries(categories.map((k) => [k, f.has(k)])),
        });
      }}
    >
      <h3>Notification preferences</h3>
      <label>
        <input type="checkbox" name="email" defaultChecked={q.data?.email ?? true} /> Email
        notifications
      </label>
      {['matches', 'payments', 'teams', 'coordination', 'reminders', 'attendance', 'fixtures'].map(
        (k) => (
          <label key={k}>
            <input type="checkbox" name={k} defaultChecked={q.data?.categories?.[k] ?? true} />{' '}
            {k[0].toUpperCase() + k.slice(1)}
          </label>
        ),
      )}
      <button className="primary" disabled={!q.data}>
        Save preferences
      </button>
    </form>
  );
}
function EquipmentPanel({
  api,
  run,
  matches,
  role,
}: {
  api: Api;
  run: (p: string, d: unknown) => Promise<any>;
  matches: Match[];
  role: string;
}) {
  const q = useQuery<any[]>({ queryKey: ['equipment'], queryFn: () => api('equipment') });
  const players = useQuery<any[]>({
    queryKey: ['players'],
    queryFn: () => api('players'),
    enabled: ['organizer', 'admin'].includes(role),
  });
  const [qr, setQr] = useState('');
  const [position, setPosition] = useState(''),
    [cityFilter, setCityFilter] = useState('');
  const [match, setMatch] = useState('');
  const readiness = useQuery({
    queryKey: ['match-readiness', match],
    queryFn: () => api('match-readiness?match=' + match),
    enabled: !!match && ['organizer', 'admin'].includes(role),
  });
  return (
    <div className="panelForm">
      <h3>Equipment and readiness</h3>
      {['organizer', 'admin'].includes(role) && (
        <>
          <form
            onSubmit={async (e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget);
              await run('equipment', { action: 'create', name: f.get('name') });
            }}
          >
            <label>
              Equipment name
              <input name="name" required />
            </label>
            <button className="primary">Add item</button>
          </form>
          <label>
            Match
            <select
              value={match}
              onChange={(e) => {
                setMatch(e.target.value);
                setQr('');
              }}
            >
              <option value="">Select match</option>
              {matches.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.title}
                </option>
              ))}
            </select>
          </label>
          {readiness.data && (
            <p>
              {readiness.data.players}/14 players · {readiness.data.paid} paid ·{' '}
              {readiness.data.referees} referees · {readiness.data.holders} holders ·{' '}
              {readiness.data.equipment} collected items
            </p>
          )}
          <form
            onSubmit={async (e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget);
              await run('equipment', {
                action: 'assign',
                match,
                item: f.get('item'),
                holder: f.get('holder'),
              });
            }}
          >
            <label>
              Item
              <select name="item" required>
                <option value="">Select item</option>
                {[...new Map((q.data || []).map((x) => [x.id, x])).values()].map((x) => (
                  <option key={x.id} value={x.id}>
                    {x.name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Holder
              <select name="holder" required>
                <option value="">Select volunteer</option>
                {players.data?.map((p) => (
                  <option key={p.user_id} value={p.user_id}>
                    {p.name}
                  </option>
                ))}
              </select>
            </label>
            <button className="primary" disabled={!match}>
              Request handover
            </button>
          </form>
        </>
      )}
      {q.data?.map((x, i) => (
        <div key={x.handover || i}>
          <p>
            {x.name} · {x.status || x.condition}
          </p>
          {x.handover && ['requested', 'collected'].includes(x.status) && (
            <button
              className="outline"
              onClick={() =>
                run('handover', {
                  handover: x.handover,
                  status: x.status === 'requested' ? 'collected' : 'returned',
                })
              }
            >
              {x.status === 'requested' ? 'Confirm collection' : 'Confirm return'}
            </button>
          )}
        </div>
      ))}
    </div>
  );
}
