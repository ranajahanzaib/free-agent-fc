'use client';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
type Api = (p: string, d?: unknown) => Promise<any>;
export function SquadWorkspace({
  api,
  matches,
}: {
  api: Api;
  matches: { id: string; title: string }[];
}) {
  const qc = useQueryClient();
  const squads = useQuery<any[]>({ queryKey: ['squads'], queryFn: () => api('squads') });
  const players = useQuery<any[]>({ queryKey: ['free-agents'], queryFn: () => api('free-agents') });
  const [squad, setSquad] = useState(''),
    [message, setMessage] = useState('');
  const members = useQuery<any[]>({
    queryKey: ['squad-members', squad],
    queryFn: () => api('squad-members?squad=' + squad),
    enabled: !!squad,
  });
  async function run(action: string, data: Record<string, unknown> = {}) {
    try {
      await api('squads', { action, squad, ...data });
      setMessage('Saved');
      await qc.invalidateQueries();
    } catch (e) {
      setMessage((e as Error).message);
    }
  }
  return (
    <div className="panelForm">
      <h3>Squads</h3>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          run('create', { name: new FormData(e.currentTarget).get('name') });
        }}
      >
        <label>
          Squad name
          <input name="name" required />
        </label>
        <button className="primary">Create squad</button>
      </form>
      {squads.data?.map((s) => (
        <article key={s.id}>
          <h3>{s.name}</h3>
          <p>
            {s.members} members · {s.status}
          </p>
          {s.status === 'invited' ? (
            <>
              <button className="primary" onClick={() => run('accept', { squad: s.id })}>
                Accept
              </button>
              <button className="outline" onClick={() => run('decline', { squad: s.id })}>
                Decline
              </button>
            </>
          ) : (
            s.status === 'accepted' && (
              <button className="outline" onClick={() => setSquad(s.id)}>
                Manage
              </button>
            )
          )}
        </article>
      ))}
      {squad && (
        <>
          <h3>Members</h3>
          {members.data?.map((p) => (
            <p key={p.id}>
              {p.name} · {p.status}
            </p>
          ))}
          <form
            onSubmit={(e) => {
              e.preventDefault();
              run('invite', { user: new FormData(e.currentTarget).get('user') });
            }}
          >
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
            <button className="outline">Invite to squad</button>
          </form>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              run('register', { match: new FormData(e.currentTarget).get('match') });
            }}
          >
            <label>
              Match
              <select name="match" required>
                <option value="">Select match</option>
                {matches.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.title}
                  </option>
                ))}
              </select>
            </label>
            <button className="primary">Register accepted squad</button>
          </form>
        </>
      )}
      {message && <p role="status">{message}</p>}
    </div>
  );
}
