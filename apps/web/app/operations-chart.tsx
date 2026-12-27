'use client';
import { useQuery } from '@tanstack/react-query';
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
type Row = {
  id: string;
  title: string;
  kickoff: string;
  upcoming: boolean;
  state: string;
  capacity: number;
  players: number;
  unpaid: number;
  referees: number;
  equipment: number;
  reserved: boolean;
  published: boolean;
  attended: number;
  received: number;
  refunded: number;
};
export function OperationsChart({ api }: { api: (path: string) => Promise<any> }) {
  const q = useQuery<Row[]>({
    queryKey: ['operations-dashboard'],
    queryFn: () => api('operations-dashboard'),
  });
  if (q.isLoading) return <p>Loading operations…</p>;
  if (q.isError)
    return (
      <p role="alert">
        Unable to load operations. <button onClick={() => q.refetch()}>Retry</button>
      </p>
    );
  const rows = q.data || [];
  const upcoming = rows.filter((m) => m.upcoming && m.state !== 'cancelled');
  const data = upcoming
    .slice(0, 8)
    .map((m, i) => ({ name: 'Game ' + (i + 1), confirmed: m.players, capacity: m.capacity }));
  const money = (n: number) => '£' + (n / 100).toFixed(2);
  return (
    <div>
      <section className="panelForm" aria-label="Registration coverage">
        <h3>Registration coverage</h3>
        {data.length ? (
          <>
            <div style={{ height: 220 }}>
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={data}>
                  <CartesianGrid stroke="#485249" vertical={false} />
                  <XAxis dataKey="name" stroke="#9ba79d" />
                  <YAxis allowDecimals={false} stroke="#9ba79d" />
                  <Tooltip />
                  <Bar dataKey="capacity" fill="#48584a" />
                  <Bar dataKey="confirmed" fill="#b4f65c" />
                </BarChart>
              </ResponsiveContainer>
            </div>
            <details>
              <summary>View registration counts</summary>
              {data.map((d) => (
                <p key={d.name}>
                  {d.name} · {d.confirmed} of {d.capacity}
                </p>
              ))}
            </details>
          </>
        ) : (
          <p>No upcoming matches.</p>
        )}
      </section>
      <section className="panelForm">
        <h3>Match operations</h3>
        <p>
          {upcoming.length} upcoming matches ·{' '}
          {money(rows.reduce((n, m) => n + m.received - m.refunded, 0))} net receipts ·{' '}
          {rows.reduce((n, m) => n + m.attended, 0)} check-ins
        </p>
        {upcoming.map((m) => {
          const risks = [
            m.players < m.capacity ? 'Open places' : null,
            !m.reserved ? 'Pitch unconfirmed' : null,
            !m.referees ? 'Referee needed' : null,
            !m.equipment ? 'Equipment pending' : null,
            m.unpaid ? 'Payments outstanding' : null,
          ].filter(Boolean);
          return (
            <article className="matchrow" key={m.id}>
              <div className="grow">
                <h3>{m.title}</h3>
                <p>
                  {new Date(m.kickoff).toLocaleString()} · {m.state} · {m.players}/{m.capacity}{' '}
                  players
                </p>
                <p>{risks.length ? risks.join(' · ') : 'Ready'}</p>
                <details>
                  <summary>Operations timeline</summary>
                  <p>Registration · {m.players} confirmed</p>
                  <p>Draft · {m.published ? 'Published' : 'Pending'}</p>
                  <p>Payments · {m.unpaid} outstanding</p>
                  <p>
                    Assignments · {m.referees} referees, {m.equipment} equipment items
                  </p>
                  <p>Attendance · {m.attended} checked in</p>
                  <p>Match · {m.state}</p>
                </details>
              </div>
              <a className="outline" href={'/?view=Matches&match=' + encodeURIComponent(m.id)}>
                Manage match
              </a>
            </article>
          );
        })}
      </section>
    </div>
  );
}
