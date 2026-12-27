'use client';
import { request } from '@freeagent/api-client';
import { matchSchema, registrationSchema } from '@freeagent/config';
import { Button } from '@freeagent/ui/button';
import { QueryClient, QueryClientProvider, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Activity,
  ArrowRight,
  Bell,
  CalendarDays,
  Check,
  ChevronDown,
  CircleUserRound,
  ClipboardList,
  CreditCard,
  Crosshair,
  LayoutDashboard,
  MapPin,
  Menu,
  Search,
  Settings,
  Shield,
  Shirt,
  Trophy,
  Users,
  X,
  Zap,
} from 'lucide-react';
import Image from 'next/image';
import { useEffect, useState } from 'react';
import { useForm } from 'react-hook-form';
import { z } from 'zod';
import { DiscoveryMap } from './discovery-map';
import { WorkspacePanel } from './workspace-panel';
type Match = {
  id: string;
  pitchId: string;
  lat: number;
  lng: number;
  indoor: boolean;
  hasPhoto: boolean;
  organizer: string;
  deadline: string;
  approval: boolean;
  instructions: string;
  state: string;
  title: string;
  kickoff: string;
  minutes: number;
  cost: number;
  capacity: number;
  players: number;
  pitch: string;
  city: string;
  surface: string;
  level: string;
};
type User = { id: string; name: string; role: string; city: string };
async function api(path: string, data?: unknown) {
  if (path === 'auth/register') registrationSchema.parse(data);
  if (path === 'matches' && data === undefined)
    return request(path, undefined, z.array(matchSchema));
  return request(path, data);
}
const client = new QueryClient();
const links = [
  ['Overview', LayoutDashboard],
  ['Discover Games', Crosshair],
  ['Free Agent Pool', Users],
  ['My Matches', CalendarDays],
  ['My Teams', Shirt],
  ['Leagues', Trophy],
  ['Payments', CreditCard],
  ['Profile', CircleUserRound],
] as const;
const ops = [
  ['Operations', Activity],
  ['Matches', ClipboardList],
  ['Team Draft', Crosshair],
  ['Player Pool', Users],
  ['Pitches', MapPin],
  ['Referees', Shield],
  ['Attendance', Check],
  ['Leagues', Trophy],
  ['Finances', CreditCard],
  ['Settings', Settings],
] as const;
const money = (n: number) => '£' + (n / 100).toFixed(2);
function date(s: string, timeZone = 'Europe/London') {
  return new Date(s).toLocaleDateString('en-GB', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    timeZone,
  });
}
function time(s: string, timeZone = 'Europe/London') {
  return new Date(s).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit', timeZone });
}
function distanceKm(a: { lat: number; lng: number }, b: { lat: number; lng: number }) {
  const rad = Math.PI / 180;
  const d =
    Math.sin(((b.lat - a.lat) * rad) / 2) ** 2 +
    Math.cos(a.lat * rad) * Math.cos(b.lat * rad) * Math.sin(((b.lng - a.lng) * rad) / 2) ** 2;
  return 6371 * 2 * Math.asin(Math.sqrt(Math.min(1, d)));
}
function Pitch() {
  return (
    <div className="pitch">
      <div className="pitchlines">
        <i className="midline" />
        <i className="circle" />
        <i className="box left" />
        <i className="box right" />
      </div>
      {[
        [7, 50],
        [24, 23],
        [24, 77],
        [42, 22],
        [42, 78],
        [39, 43],
        [39, 59],
        [93, 50],
        [76, 23],
        [76, 77],
        [58, 22],
        [58, 78],
        [61, 43],
        [61, 59],
      ].map(([x, y], i) => (
        <span
          key={i}
          className={'player ' + (i < 7 ? 'green' : 'orange')}
          style={{ left: x + '%', top: y + '%' }}
        >
          {i % 7 === 0 ? 'GK' : i % 7}
        </span>
      ))}
    </div>
  );
}
function App() {
  const qc = useQueryClient();
  const matches = useQuery({
    queryKey: ['matches'],
    queryFn: () => api('matches') as Promise<Match[]>,
  });
  const me = useQuery({
    queryKey: ['me'],
    queryFn: () => api('auth/me') as Promise<User[] | null>,
  });
  const reliability = useQuery({
    queryKey: ['reliability'],
    queryFn: () => api('reliability'),
    enabled: !!me.data,
  });
  const mine = useQuery({ queryKey: ['mine'], queryFn: () => api('mine'), enabled: !!me.data });
  const [view, setView] = useState('List');
  const [filters, setFilters] = useState({
    date: '',
    time: '',
    price: '',
    surface: '',
    level: '',
    slots: false,
    registration: '',
    origin: '',
  });
  const env = useQuery({ queryKey: ['environment'], queryFn: () => api('environment') });
  const zone = env.data?.timezone || 'Europe/London';
  const [page, setPage] = useState('Overview'),
    [modal, setModal] = useState(''),
    [search, setSearch] = useState(''),
    [city, setCity] = useState('All cities'),
    [light, setLight] = useState(false),
    [collapsed, setCollapsed] = useState(false),
    [organizer, setOrganizer] = useState(false),
    [notice, setNotice] = useState('');
  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const view = params.get('view');
    const auth = params.get('auth');
    queueMicrotask(() => {
      if (view) setPage(view);
      if (auth === 'Register') setModal(auth);
      if (params.get('recovery')) setModal('Reset password');
      if (params.get('checkin')) setModal('Sign in');
    });
    const verify = params.get('verify');
    if (verify)
      api('verify', { token: verify })
        .then(() => setNotice('Email verified'))
        .catch(() => setNotice('Verification link expired'));
  }, []);
  const user = me.data?.[0];
  useEffect(() => {
    const check = new URLSearchParams(window.location.search).get('checkin');
    if (check && user?.id) queueMicrotask(() => setModal('Check in'));
  }, [user?.id]);
  const list = matches.data || [];
  const origin = list.find((m) => m.pitchId === filters.origin);
  const filtered = list
    .filter((m) => {
      const local = new Intl.DateTimeFormat('en-CA', {
        timeZone: zone,
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
      }).formatToParts(new Date(m.kickoff));
      const part = (t: string) => local.find((p) => p.type === t)?.value;
      const day = [part('year'), part('month'), part('day')].join('-');
      const hour = new Intl.DateTimeFormat('en-GB', {
        timeZone: zone,
        hour: '2-digit',
        hourCycle: 'h23',
      }).format(new Date(m.kickoff));
      const distance = origin ? distanceKm(origin, m) : 0;
      return (
        (!filters.date || day === filters.date) &&
        (!filters.time ||
          (filters.time === 'morning'
            ? Number(hour) < 12
            : filters.time === 'afternoon'
              ? Number(hour) >= 12 && Number(hour) < 17
              : Number(hour) >= 17)) &&
        (!filters.price || m.cost <= Number(filters.price) * 100) &&
        (!filters.surface || (m.indoor ? 'indoor' : 'outdoor') === filters.surface) &&
        (!filters.level || m.level === filters.level) &&
        (!filters.slots || m.players < m.capacity) &&
        (!origin || distance <= 10) &&
        (!filters.registration ||
          mine.data?.some(
            (r: { match_id: string; status: string }) =>
              r.match_id === m.id && r.status === filters.registration,
          ))
      );
    })
    .filter(
      (m) =>
        (city === 'All cities' || m.city === city) &&
        [m.title, m.pitch, m.city].join(' ').toLowerCase().includes(search.toLowerCase()),
    );
  function go(p: string) {
    setPage(p);
    setModal('');
    window.scrollTo(0, 0);
  }
  async function act(path: string, data: unknown) {
    try {
      await api(path, data);
      await qc.invalidateQueries();
      setModal('');
      setNotice(
        path === 'auth/register'
          ? 'Account created. Check your email to verify.'
          : 'Saved successfully',
      );
    } catch (e) {
      setNotice((e as Error).message);
    }
  }
  useEffect(() => {
    if (notice) {
      const t = setTimeout(() => setNotice(''), 4500);
      return () => clearTimeout(t);
    }
  }, [notice]);
  const upcoming =
    list.find((m) =>
      mine.data?.some(
        (r: { match_id: string; status: string }) =>
          r.match_id === m.id && r.status === 'confirmed',
      ),
    ) || list[0];
  const nextRegistration = mine.data?.find(
    (r: { match_id: string }) => r.match_id === upcoming?.id,
  );
  return (
    <div className={'app ' + (light ? 'light' : '') + ' ' + (collapsed ? 'compact' : '')}>
      <aside>
        <div className="brand">
          <div className="mark">
            <Zap size={22} fill="currentColor" />
          </div>
          <strong>
            FREE AGENT <em>FC</em>
          </strong>
          <button
            className="collapse"
            onClick={() => setCollapsed(!collapsed)}
            aria-label="Toggle sidebar"
          >
            <Menu size={18} />
          </button>
        </div>
        <div className="workspace">
          <span className="eyebrow">WORKSPACE</span>
          <button
            onClick={() => {
              setOrganizer(!organizer);
              go(!organizer ? 'Operations' : 'Overview');
            }}
            disabled={user?.role !== 'organizer' && user?.role !== 'admin'}
          >
            <div className="workspaceIcon">
              <Shirt size={19} />
            </div>
            <span>{organizer ? 'Organizer' : 'Player'} workspace</span>
            <ChevronDown size={15} />
          </button>
        </div>
        <nav>
          <div className="eyebrow">PLAYER SPACE</div>
          {links.map(([n, I]) => (
            <button className={page === n ? 'active' : ''} key={n} onClick={() => go(n)}>
              <I size={19} />
              <span>{n}</span>
            </button>
          ))}
          {(user?.role === 'organizer' || user?.role === 'admin') && (
            <>
              <div className="eyebrow ops">ORGANIZER SPACE</div>
              {ops.map(([n, I]) => (
                <button
                  key={n}
                  className={page === n ? 'active' : ''}
                  onClick={() => {
                    setOrganizer(true);
                    go(n);
                  }}
                >
                  <I size={19} />
                  <span>{n}</span>
                </button>
              ))}
            </>
          )}
        </nav>
        <div className="sidefoot">
          <a className="textbtn" href="/welcome">
            Public website
          </a>
          <button onClick={() => setModal(user ? 'Profile' : 'Sign in')}>
            <CircleUserRound size={23} />
            <span>{user?.name || 'Sign in to your account'}</span>
          </button>
        </div>
      </aside>
      <section className="main">
        <header>
          <button
            onClick={() => setCollapsed(!collapsed)}
            className="mobileMenu"
            aria-label="Toggle navigation"
          >
            <Menu />
          </button>
          <div className="crumb">
            Workspace <span>/</span> <b>{page}</b>
          </div>
          <div className="headerActions">
            <label className="search">
              <Search size={17} />
              <input
                placeholder="Search games..."
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage('Discover Games');
                }}
              />
            </label>
            <button onClick={() => setModal('Notifications')} aria-label="Notifications">
              <Bell size={19} />
            </button>
            <button onClick={() => setLight(!light)} aria-label="Switch theme">
              <Settings size={19} />
            </button>
            <button onClick={() => setModal(user ? 'Profile' : 'Sign in')} className="avatar">
              {user?.name?.[0] || 'FA'}
            </button>
          </div>
        </header>
        <main>
          {page === 'Overview' && (
            <>
              <div className="intro">
                <div>
                  <div className="kicker">
                    <span className="dot" /> PLAYER WORKSPACE{' '}
                    {env.data?.demo && <span className="pill">Fictional demo</span>}
                  </div>
                  <h1>Your match centre</h1>
                  <p>Everything you need for your next game.</p>
                </div>
                <Button className="primary" onClick={() => go('Discover Games')}>
                  <Search size={17} /> Discover games
                </Button>
              </div>
              {matches.isLoading ? (
                <p>Loading matches…</p>
              ) : matches.isError ? (
                <p role="alert">Unable to load matches.</p>
              ) : (
                upcoming && (
                  <section className="hero">
                    <div className="heroText">
                      <div className="tag">
                        <span className="dot" />{' '}
                        {mine.data?.some((r: { match_id: string }) => r.match_id === upcoming.id)
                          ? 'YOUR NEXT MATCH'
                          : 'UPCOMING GAME'}
                      </div>
                      <h2>{upcoming.title}</h2>
                      <div className="meta">
                        <span>
                          <CalendarDays size={17} />
                          {date(upcoming.kickoff, zone)} · {time(upcoming.kickoff, zone)}
                        </span>
                        <span>
                          <MapPin size={17} />
                          {upcoming.pitch}
                        </span>
                      </div>
                      <div className="heroBottom">
                        <span>{upcoming.minutes} min</span>
                        <span>7 v 7</span>
                        <span>{money(upcoming.cost)} / player</span>
                      </div>
                      {nextRegistration?.status === 'confirmed' && (
                        <div className="meta">
                          <span>Confirmed · {nextRegistration.payment}</span>
                          {nextRegistration.team != null && (
                            <span>
                              Team {nextRegistration.team + 1} · {nextRegistration.position}
                            </span>
                          )}
                          {nextRegistration.referee && (
                            <span>Referee · {nextRegistration.referee}</span>
                          )}
                          {nextRegistration.kit_holder && (
                            <span>Equipment · {nextRegistration.kit_holder}</span>
                          )}
                          {nextRegistration.instructions && (
                            <span>{nextRegistration.instructions}</span>
                          )}
                        </div>
                      )}
                      <button className="primary" onClick={() => setModal(upcoming.id)}>
                        View match <ArrowRight size={17} />
                      </button>
                    </div>
                    <div className="heroArt">
                      <Pitch />
                    </div>
                  </section>
                )
              )}
              {user && reliability.data && (
                <div className="matchrow">
                  <div className="grow">
                    <div className="kicker">ATTENDANCE RECORD</div>
                    <h3>
                      {reliability.data.Established
                        ? Math.round(reliability.data.Percent) + '% reliability'
                        : 'New player'}
                    </h3>
                    <p>{reliability.data.Samples} verified commitments</p>
                  </div>
                </div>
              )}
              {user && (
                <PlayerActivity
                  mine={mine.data || []}
                  open={setModal}
                  profile={() => go('Profile')}
                />
              )}
              <div className="sectionHead">
                <div>
                  <div className="kicker">MATCHDAY</div>
                  <h2>Tactical preview</h2>
                </div>
                <span className="pill">7 v 7 formation</span>
              </div>
              <div className="tactical">
                <Pitch />
                <div className="tacticalInfo">
                  <div className="kicker">FORMATION</div>
                  <h3>2 – 2 – 2</h3>
                  <p>Goalkeeper, two defenders, two midfielders and two forwards.</p>
                  <div className="legend">
                    <span>
                      <i className="green" /> Team A
                    </span>
                    <span>
                      <i className="orange" /> Team B
                    </span>
                  </div>
                  <button
                    className="outline"
                    onClick={() => {
                      if (user?.role === 'organizer' || user?.role === 'admin') {
                        setOrganizer(true);
                        go('Team Draft');
                      } else if (!user) setModal('Sign in');
                      else go('Profile');
                    }}
                  >
                    Open team draft <ArrowRight size={15} />
                  </button>
                </div>
              </div>
            </>
          )}
          {['Overview', 'Discover Games', 'My Matches', 'Matches'].includes(page) && (
            <>
              <div className="sectionHead">
                <div>
                  <div className="kicker">LOCAL FOOTBALL</div>
                  <h2>{page === 'Overview' ? 'Games near you' : page}</h2>
                </div>
                <select aria-label="City" value={city} onChange={(e) => setCity(e.target.value)}>
                  <option>All cities</option>
                  {[...new Set(list.map((m) => m.city))].map((c) => (
                    <option key={c}>{c}</option>
                  ))}
                </select>
              </div>
              {page === 'Discover Games' && (
                <div className="viewTabs" aria-label="Discovery view">
                  {['List', 'Calendar', 'Map'].map((v) => (
                    <button
                      className={v === view ? 'selected' : ''}
                      key={v}
                      onClick={() => setView(v)}
                    >
                      {v}
                    </button>
                  ))}
                </div>
              )}
              {page === 'Discover Games' && (
                <details className="panelForm">
                  <summary>Filter games</summary>
                  <div className="filterGrid">
                    <label>
                      Date
                      <input
                        type="date"
                        value={filters.date}
                        onChange={(e) => setFilters({ ...filters, date: e.target.value })}
                      />
                    </label>
                    <label>
                      Time
                      <select
                        value={filters.time}
                        onChange={(e) => setFilters({ ...filters, time: e.target.value })}
                      >
                        <option value="">Any time</option>
                        <option value="morning">Morning</option>
                        <option value="afternoon">Afternoon</option>
                        <option value="evening">Evening</option>
                      </select>
                    </label>
                    <label>
                      Max price (£)
                      <input
                        type="number"
                        min="0"
                        value={filters.price}
                        onChange={(e) => setFilters({ ...filters, price: e.target.value })}
                      />
                    </label>
                    <label>
                      Venue
                      <select
                        value={filters.surface}
                        onChange={(e) => setFilters({ ...filters, surface: e.target.value })}
                      >
                        <option value="">Any venue</option>
                        <option value="indoor">Indoor</option>
                        <option value="outdoor">Outdoor</option>
                      </select>
                    </label>
                    <label>
                      Skill
                      <select
                        value={filters.level}
                        onChange={(e) => setFilters({ ...filters, level: e.target.value })}
                      >
                        <option value="">Any level</option>
                        {[...new Set(list.map((m) => m.level))].map((v) => (
                          <option key={v}>{v}</option>
                        ))}
                      </select>
                    </label>
                    <label>
                      Within 10 km of pitch
                      <select
                        value={filters.origin}
                        onChange={(e) => setFilters({ ...filters, origin: e.target.value })}
                      >
                        <option value="">Any area</option>
                        {[...new Map(list.map((m) => [m.pitchId, m])).values()].map((m) => (
                          <option key={m.pitchId} value={m.pitchId}>
                            {m.pitch}
                          </option>
                        ))}
                      </select>
                    </label>
                    <label>
                      My registration
                      <select
                        value={filters.registration}
                        onChange={(e) => setFilters({ ...filters, registration: e.target.value })}
                      >
                        <option value="">Any</option>
                        {['confirmed', 'pending', 'waitlisted'].map((s) => (
                          <option key={s}>{s}</option>
                        ))}
                      </select>
                    </label>
                    <label>
                      <input
                        type="checkbox"
                        checked={filters.slots}
                        onChange={(e) => setFilters({ ...filters, slots: e.target.checked })}
                      />{' '}
                      Available slots only
                    </label>
                    <button
                      className="outline"
                      onClick={() =>
                        setFilters({
                          date: '',
                          time: '',
                          price: '',
                          surface: '',
                          level: '',
                          slots: false,
                          registration: '',
                          origin: '',
                        })
                      }
                    >
                      Clear filters
                    </button>
                  </div>
                </details>
              )}
              {page === 'Discover Games' && view === 'Map' && <DiscoveryMap city={city} />}
              {page === 'Discover Games' && view === 'Calendar' && (
                <div className="calendarList">
                  {[...new Set(filtered.map((m) => date(m.kickoff, zone)))].map((d) => (
                    <div key={d}>
                      <h3>{d}</h3>
                      {filtered
                        .filter((m) => date(m.kickoff, zone) === d)
                        .map((m) => (
                          <button className="outline" key={m.id} onClick={() => setModal(m.id)}>
                            {time(m.kickoff, zone)} · {m.title}
                          </button>
                        ))}
                    </div>
                  ))}
                </div>
              )}
              {(page !== 'Discover Games' || view === 'List') &&
                filtered
                  .filter(
                    (m) =>
                      page !== 'My Matches' ||
                      mine.data?.some((r: { match_id: string }) => r.match_id === m.id),
                  )
                  .slice(0, page === 'Overview' ? 4 : undefined)
                  .map((m) => (
                    <article className="matchrow" key={m.id}>
                      {m.hasPhoto && (
                        <Image
                          unoptimized
                          width={100}
                          height={70}
                          className="pitchThumb"
                          src={'/api/pitch-photo?pitch=' + m.pitchId}
                          alt={m.pitch}
                        />
                      )}
                      <div className="datebox">
                        <b>
                          {new Intl.DateTimeFormat('en-GB', {
                            day: 'numeric',
                            timeZone: zone,
                          }).format(new Date(m.kickoff))}
                        </b>
                        <small>
                          {new Date(m.kickoff).toLocaleDateString('en-GB', {
                            month: 'short',
                            timeZone: zone,
                          })}
                        </small>
                      </div>
                      <div className="grow">
                        <h3>{m.title}</h3>
                        <p>
                          {m.pitch} · {time(m.kickoff, zone)} · {m.surface}
                        </p>
                        <p>
                          {m.minutes} min · {money(m.cost)} · {m.organizer} · {m.state}
                        </p>
                      </div>
                      <div className="slots">
                        {m.players}/{m.capacity} players
                      </div>
                      <button className="outline" onClick={() => setModal(m.id)}>
                        Details <ArrowRight size={15} />
                      </button>
                    </article>
                  ))}
              {!filtered.length && <p>No games available in this selection.</p>}
            </>
          )}
          {page === 'My Matches' && user && <MyResponsibilities act={act} open={setModal} />}
          {!['Overview', 'Discover Games', 'My Matches'].includes(page) && (
            <Extra page={page} user={user} act={act} setModal={setModal} matches={list} />
          )}
        </main>
      </section>
      <div className="bottomNav">
        {links.slice(0, 4).map(([n, I]) => (
          <button key={n} onClick={() => go(n)}>
            <I size={20} />
            <small>{n}</small>
          </button>
        ))}
      </div>
      {modal && (
        <div className="overlay" onClick={() => setModal('')}>
          <div
            className="dialog"
            role="dialog"
            aria-modal="true"
            onClick={(e) => e.stopPropagation()}
          >
            <button className="close" onClick={() => setModal('')} aria-label="Close">
              <X />
            </button>
            {modal === 'Check in' ? (
              <>
                <h2>Match check-in</h2>
                <p>Confirm your attendance for this match.</p>
                <button
                  className="primary"
                  onClick={async () => {
                    try {
                      await api('checkin', {
                        token: new URLSearchParams(location.search).get('checkin'),
                      });
                      await qc.invalidateQueries();
                      setModal('');
                      setNotice('Attendance confirmed');
                      history.replaceState(null, '', '/');
                    } catch (e) {
                      setNotice((e as Error).message);
                    }
                  }}
                >
                  Confirm check-in
                </button>
              </>
            ) : modal === 'Reset password' ? (
              <ResetPassword />
            ) : ['Sign in', 'Register'].includes(modal) ? (
              <Auth mode={modal} change={setModal} act={act} />
            ) : modal === 'Notifications' ? (
              <Notifications />
            ) : modal === 'Profile' ? (
              <>
                <h2>Profile</h2>
                <p>{user?.name || 'Guest'}</p>
                <button className="primary" onClick={() => act('auth/logout', {})}>
                  Sign out
                </button>
              </>
            ) : matches.data?.find((m) => m.id === modal) ? (
              <>
                <h2>{list.find((m) => m.id === modal)?.title}</h2>
                <p>
                  {list.find((m) => m.id === modal)?.pitch} ·{' '}
                  {money(list.find((m) => m.id === modal)?.cost || 0)}
                </p>
                <p>
                  Registration closes {date(list.find((m) => m.id === modal)!.deadline, zone)} ·{' '}
                  {time(list.find((m) => m.id === modal)!.deadline, zone)}
                </p>
                <p>{list.find((m) => m.id === modal)?.instructions}</p>
                <p>
                  {list.find((m) => m.id === modal)?.approval
                    ? 'Organizer approval required'
                    : 'Direct registration'}
                </p>
                <MatchDetails id={modal} />
                {mine.data?.find((r: { match_id: string }) => r.match_id === modal) ? (
                  <>
                    <p>
                      Registration ·{' '}
                      {mine.data.find((r: { match_id: string }) => r.match_id === modal).status}
                    </p>
                    <button
                      className="outline"
                      onClick={() =>
                        act('registration-action', { match: modal, action: 'withdraw' })
                      }
                    >
                      Withdraw registration
                    </button>
                  </>
                ) : (
                  <button
                    className="primary"
                    disabled={list.find((m) => m.id === modal)?.state !== 'open'}
                    onClick={() => (user ? act('join', { match: modal }) : setModal('Sign in'))}
                  >
                    Join match <ArrowRight size={16} />
                  </button>
                )}
              </>
            ) : null}
          </div>
        </div>
      )}
      {notice && (
        <div className="toast" role="status">
          {notice}
        </div>
      )}
    </div>
  );
}
function Auth({
  mode,
  change,
  act,
}: {
  mode: string;
  change: (s: string) => void;
  act: (p: string, d: unknown) => Promise<void>;
}) {
  const { register, handleSubmit } = useForm<{
    email: string;
    password: string;
    name: string;
    city: string;
    adult: boolean;
  }>();
  return (
    <>
      <h2>{mode}</h2>
      <form
        onSubmit={handleSubmit((d) =>
          act('auth/' + (mode === 'Register' ? 'register' : 'login'), d),
        )}
      >
        {mode === 'Register' && (
          <>
            <label>
              Display name
              <input required {...register('name')} />
            </label>
            <label>
              City
              <input required {...register('city')} />
            </label>
            <label>
              <input type="checkbox" required {...register('adult')} /> I am 18 or older
            </label>
          </>
        )}
        <label>
          Email
          <input type="email" required {...register('email')} />
        </label>
        <label>
          Password
          <input type="password" minLength={12} required {...register('password')} />
        </label>
        <button className="primary">{mode}</button>
      </form>
      {mode === 'Sign in' && (
        <button
          className="textbtn"
          onClick={async () => {
            const email = window.prompt('Email address for password recovery');
            if (email) {
              try {
                await api('recover', { email });
                change('Sign in');
                alert('If the account exists, recovery instructions were sent.');
              } catch {
                alert('Recovery unavailable');
              }
            }
          }}
        >
          Forgot password?
        </button>
      )}
      <button
        className="textbtn"
        onClick={() => change(mode === 'Register' ? 'Sign in' : 'Register')}
      >
        {mode === 'Register' ? 'Sign in' : 'Create account'}
      </button>
    </>
  );
}
function MyResponsibilities({
  act,
  open,
}: {
  act: (p: string, d: unknown) => Promise<void>;
  open: (s: string) => void;
}) {
  const roles = useQuery({ queryKey: ['my-roles'], queryFn: () => api('my-roles') });
  const invites = useQuery({ queryKey: ['invitations'], queryFn: () => api('invitations') });
  return (
    <>
      <div className="sectionHead">
        <h2>Invitations and duties</h2>
      </div>
      {invites.data?.map((v: { id: string; match: string; title: string }) => (
        <article className="matchrow" key={v.id}>
          <div className="grow">
            <h3>{v.title}</h3>
            <p>Match invitation</p>
          </div>
          <button className="outline" onClick={() => open(v.match)}>
            View
          </button>
        </article>
      ))}
      {roles.data?.map((v: { match: string; kind: string; title: string; accepted: boolean }) => (
        <article className="matchrow" key={v.match + v.kind}>
          <div className="grow">
            <h3>{v.title}</h3>
            <p>
              {v.kind} · {v.accepted ? 'Accepted' : 'Pending'}
            </p>
          </div>
          {!v.accepted && (
            <button
              className="primary"
              onClick={() => act('accept-role', { match: v.match, kind: v.kind })}
            >
              Accept
            </button>
          )}
        </article>
      ))}
    </>
  );
}
function ResetPassword() {
  const [message, setMessage] = useState('');
  return (
    <>
      <h2>Reset password</h2>
      <form
        onSubmit={async (e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          try {
            await api('reset', {
              token: new URLSearchParams(location.search).get('recovery'),
              password: f.get('password'),
            });
            setMessage('Password updated. Sign in again.');
          } catch (err) {
            setMessage((err as Error).message);
          }
        }}
      >
        <label>
          New password
          <input type="password" name="password" minLength={12} required />
        </label>
        <button className="primary">Reset password</button>
      </form>
      <p role="status">{message}</p>
    </>
  );
}
function PlayerActivity({
  mine,
  open,
  profile,
}: {
  mine: { match_id: string; status: string; payment: string }[];
  open: (id: string) => void;
  profile: () => void;
}) {
  const invitations = useQuery<{ id: string; match: string; title: string; expires: string }[]>({
    queryKey: ['invitations'],
    queryFn: () => api('invitations'),
  });
  return (
    <section className="panelForm">
      <h3>Your activity</h3>
      <p>
        {mine.filter((r) => r.status === 'confirmed').length} confirmed commitments ·{' '}
        {mine.filter((r) => r.payment === 'unpaid').length} unpaid registrations
      </p>
      <button className="outline" onClick={profile}>
        Availability and attendance history
      </button>
      {!!invitations.data?.length && (
        <>
          <h3>Open invitations</h3>
          {invitations.data.map((i) => (
            <button className="outline" key={i.id} onClick={() => open(i.match)}>
              {i.title}
            </button>
          ))}
        </>
      )}
    </section>
  );
}

function MatchDetails({ id }: { id: string }) {
  const q = useQuery({
    queryKey: ['match-details', id],
    queryFn: () => api('match-details?match=' + encodeURIComponent(id)),
  });
  if (q.isLoading) return <p>Loading match details…</p>;
  if (q.isError) return <p role="alert">Match details unavailable.</p>;
  const d = q.data?.details,
    b = q.data?.breakdown;
  if (!d) return null;
  return (
    <div>
      <p>Minimum players · {d.minimum}</p>
      <p>
        Open positions ·{' '}
        {Object.entries(d.positions || {})
          .map(([p, n]) => p + ' ' + n)
          .join(' · ')}
      </p>
      <p>Payment deadline · {new Date(d.paymentDeadline).toLocaleString()}</p>
      {d.reliabilityReviewBelow != null && (
        <p>
          Organizer review below {d.reliabilityReviewBelow}% reliability after five verified
          commitments.
        </p>
      )}
      {b && (
        <details>
          <summary>Cost breakdown</summary>
          {['pitch', 'referee', 'equipment', 'discount', 'subsidy', 'fee'].map((k) => (
            <p key={k}>
              {k} · {money(Number(b[k] || 0))}
            </p>
          ))}
        </details>
      )}
    </div>
  );
}
function Notifications() {
  const qc = useQueryClient();
  const [error, setError] = useState('');
  const q = useQuery({ queryKey: ['notifications'], queryFn: () => api('notifications') });
  return (
    <>
      <h2>Notifications</h2>
      {q.isLoading ? (
        <p>Loading…</p>
      ) : q.isError ? (
        <p role="alert">Unable to load notifications.</p>
      ) : q.data?.length ? (
        q.data.map((n: { id: string; message: string; read: boolean; created_at: string }) => (
          <article key={n.id}>
            <p>{n.message}</p>
            <small>{new Date(n.created_at).toLocaleString()}</small>
            {!n.read && (
              <button
                className="outline"
                onClick={async () => {
                  try {
                    await api('notifications', { id: n.id });
                    await qc.invalidateQueries({ queryKey: ['notifications'] });
                  } catch (e) {
                    setError((e as Error).message);
                  }
                }}
              >
                Mark as read
              </button>
            )}
          </article>
        ))
      ) : (
        <p>No notifications.</p>
      )}
      {error && <p role="alert">{error}</p>}
    </>
  );
}
function Extra(props: {
  page: string;
  user?: User;
  act: (p: string, d: unknown) => Promise<void>;
  setModal: (s: string) => void;
  matches: Match[];
}) {
  return <WorkspacePanel {...props} api={api} />;
}
export default function Page() {
  return (
    <QueryClientProvider client={client}>
      <App />
    </QueryClientProvider>
  );
}
