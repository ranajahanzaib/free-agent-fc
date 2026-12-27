'use client';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { TacticalBoard } from './tactical-board';
type Assignment = { player: string; team: number; position: string };
type Match = { id: string; title: string };
type Api = (p: string, d?: unknown) => Promise<any>;
export function DraftWorkspace({ matches, api }: { matches: Match[]; api: Api }) {
  const qc = useQueryClient();
  const [match, setMatch] = useState(''),
    [seed, setSeed] = useState(42),
    [formation, setFormation] = useState('2-2-2');
  const [assignments, setAssignments] = useState<Assignment[]>([]),
    [locks, setLocks] = useState<string[]>([]),
    [group, setGroup] = useState<string[]>([]);
  const [evaluation, setEvaluation] = useState<any>(null),
    [bench, setBench] = useState<string[]>([]),
    [warnings, setWarnings] = useState<string[]>([]);
  const [replace, setReplace] = useState(false),
    [message, setMessage] = useState(''),
    [comparison, setComparison] = useState('');
  const roster = useQuery<any[]>({
    queryKey: ['manage-roster'],
    queryFn: () => api('manage-roster'),
  });
  const history = useQuery<any[]>({
    queryKey: ['draft-history', match],
    queryFn: () => api('draft-history?match=' + match),
    enabled: !!match,
  });
  const players = roster.data?.filter((p) => p.match === match && p.status === 'confirmed') || [];
  const name = (id: string) => players.find((p) => p.id === id)?.name || id.slice(0, 8);
  const formations: Record<string, string[]> = {
    '2-2-2': ['GK', 'DEF', 'DEF', 'MID', 'MID', 'FWD', 'FWD'],
    '3-2-1': ['GK', 'DEF', 'DEF', 'DEF', 'MID', 'MID', 'FWD'],
    '2-3-1': ['GK', 'DEF', 'DEF', 'MID', 'MID', 'MID', 'FWD'],
  };
  function options() {
    return {
      match,
      seed,
      formation: formations[formation],
      locked: assignments.filter((a) => locks.includes(a.player)),
      groups: group.length > 1 ? [group] : [],
    };
  }
  async function generate(publish = false) {
    try {
      const data = await api('draft', {
        ...options(),
        publish,
        assignments: publish ? assignments : undefined,
        republish: replace,
      });
      setAssignments(data.assignments || []);
      setEvaluation(data.evaluation);
      setBench(data.bench || []);
      setWarnings(data.warnings || []);
      setMessage(publish ? 'Teams published' : 'Draft generated');
      await qc.invalidateQueries();
    } catch (e) {
      setMessage((e as Error).message);
    }
  }
  function toggle(list: string[], id: string, set: (v: string[]) => void) {
    set(list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);
  }
  function load(h: any) {
    try {
      const a = JSON.parse(h.assignments);
      const o = JSON.parse(h.options);
      const v = JSON.parse(h.evaluation);
      setAssignments(a);
      setEvaluation(v);
      setSeed(h.seed);
      setLocks((o.Locked || []).map((x: Assignment) => x.player));
      setGroup(o.Groups?.[0] || []);
      const f = o.Formation?.join(',');
      setFormation(Object.keys(formations).find((k) => formations[k].join(',') === f) || '2-2-2');
      setComparison('Selected score ' + v.score + ' · current score ' + (evaluation?.score ?? '—'));
      setMessage('Draft loaded');
    } catch {
      setMessage('Unable to load draft');
    }
  }
  return (
    <div className="panelForm">
      <h3>Tactical draft</h3>
      <label>
        Match
        <select
          value={match}
          onChange={(e) => {
            setMatch(e.target.value);
            setAssignments([]);
            setLocks([]);
            setGroup([]);
            setEvaluation(null);
            setBench([]);
            setWarnings([]);
            setReplace(false);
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
      <label>
        Seed
        <input type="number" value={seed} onChange={(e) => setSeed(Number(e.target.value))} />
      </label>
      <label>
        Formation
        <select value={formation} onChange={(e) => setFormation(e.target.value)}>
          {Object.keys(formations).map((f) => (
            <option key={f}>{f}</option>
          ))}
        </select>
      </label>
      <button className="primary" disabled={!match} onClick={() => generate()}>
        Generate teams
      </button>
      {evaluation && (
        <div>
          <h3>Balance</h3>
          <p>
            Skill gap {evaluation.skillGap} · Position penalty {evaluation.positionMisses} · Score{' '}
            {evaluation.score} (lower is better)
          </p>
          {warnings.map((w) => (
            <p key={w} role="status">
              ⚠ {w}
            </p>
          ))}
        </div>
      )}
      <TacticalBoard
        assignments={assignments}
        change={setAssignments}
        names={Object.fromEntries(players.map((p) => [p.id, p.name]))}
      />
      {!!assignments.length && (
        <>
          <fieldset>
            <legend>Lock positions for regeneration</legend>
            {assignments.map((a) => (
              <label key={a.player}>
                <input
                  type="checkbox"
                  checked={locks.includes(a.player)}
                  onChange={() => toggle(locks, a.player, setLocks)}
                />{' '}
                {name(a.player)} · Team {a.team + 1} {a.position}
              </label>
            ))}
          </fieldset>
          <h3>Substitutes</h3>
          <p>{bench.length ? bench.map(name).join(', ') : 'No substitutes'}</p>
          <label>
            <input
              type="checkbox"
              checked={replace}
              onChange={(e) => setReplace(e.target.checked)}
            />{' '}
            Explicitly replace any published teams
          </label>
          <button
            className="outline"
            disabled={assignments.length !== 14}
            onClick={() => generate(true)}
          >
            Publish teams
          </button>
        </>
      )}
      {match && (
        <fieldset>
          <legend>Keep selected players together</legend>
          {players.map((p) => (
            <label key={p.id}>
              <input
                type="checkbox"
                checked={group.includes(p.id)}
                onChange={() => toggle(group, p.id, setGroup)}
              />{' '}
              {p.name}
            </label>
          ))}
        </fieldset>
      )}
      {match && (
        <>
          <h3>Draft history</h3>
          {history.data?.map((h) => (
            <button className="outline" key={h.id} onClick={() => load(h)}>
              {new Date(h.created_at).toLocaleString()} · {h.published ? 'Published' : 'Draft'} ·
              Load
            </button>
          ))}
        </>
      )}
      {comparison && <p>{comparison}</p>}
      {message && <p role="status">{message}</p>}
    </div>
  );
}
