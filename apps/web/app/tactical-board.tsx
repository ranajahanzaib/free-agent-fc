'use client';
import { useEffect, useRef } from 'react';
type Assignment = { player: string; team: number; position: string };
export function TacticalBoard({
  assignments,
  change,
  names = {},
}: {
  assignments: Assignment[];
  change: (a: Assignment[]) => void;
  names?: Record<string, string>;
}) {
  const board = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!board.current || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    let cancelled = false;
    let cleanup: (() => void) | undefined;
    import('gsap').then(({ gsap }) => {
      if (cancelled || !board.current) return;
      const animation = gsap.fromTo(
        board.current.querySelectorAll('.player'),
        { opacity: 0, scale: 0.8 },
        { opacity: 1, scale: 1, duration: 0.25, stagger: 0.012, clearProps: 'opacity,transform' },
      );
      cleanup = () => animation.kill();
    });
    return () => {
      cancelled = true;
      cleanup?.();
    };
  }, [assignments.length]);
  function swap(a: string, b: string) {
    if (a === b) return;
    const x = assignments.find((p) => p.player === a),
      y = assignments.find((p) => p.player === b);
    if (!x || !y) return;
    change(
      assignments.map((p) =>
        p.player === a
          ? { ...p, team: y.team, position: y.position }
          : p.player === b
            ? { ...p, team: x.team, position: x.position }
            : p,
      ),
    );
  }
  if (!assignments.length) return null;
  return (
    <>
      <div ref={board} className="pitch draftPitch">
        <div className="pitchlines">
          <i className="midline" />
          <i className="circle" />
          <i className="box left" />
          <i className="box right" />
        </div>
        {[0, 1].flatMap((t) => {
          const counts: Record<string, number> = {};
          return assignments
            .filter((p) => p.team === t)
            .map((p) => {
              const positions: Record<string, number[][]> = {
                GK: [[7, 50]],
                DEF: [
                  [23, 25],
                  [23, 75],
                ],
                MID: [
                  [38, 25],
                  [38, 75],
                ],
                FWD: [
                  [45, 38],
                  [45, 62],
                ],
              };
              const n = counts[p.position] || 0;
              counts[p.position] = n + 1;
              const [x, y] = positions[p.position]?.[n] || [40, 50];
              return (
                <button
                  draggable
                  onDragStart={(e) => e.dataTransfer.setData('text/plain', p.player)}
                  onDragOver={(e) => e.preventDefault()}
                  onDrop={(e) => {
                    e.preventDefault();
                    swap(e.dataTransfer.getData('text/plain'), p.player);
                  }}
                  onClick={() => document.getElementById('assign-' + p.player)?.focus()}
                  key={p.player}
                  className={'player ' + (t === 0 ? 'green' : 'orange')}
                  style={{ left: (t === 0 ? x : 100 - x) + '%', top: y + '%' }}
                  aria-label={'Team ' + (t + 1) + ' ' + p.position + ' ' + p.player.slice(0, 6)}
                >
                  {p.position}
                </button>
              );
            });
        })}
      </div>
      <h3>Player assignments</h3>
      <p>Drag players to swap positions or use the controls below.</p>
      {assignments.map((p) => (
        <label key={p.player}>
          {names[p.player] || p.player.slice(0, 8)} · Team {p.team + 1} · {p.position}
          <select
            id={'assign-' + p.player}
            value=""
            onChange={(e) => swap(p.player, e.target.value)}
          >
            <option value="">Swap with player</option>
            {assignments
              .filter((x) => x.player !== p.player)
              .map((x) => (
                <option key={x.player} value={x.player}>
                  Team {x.team + 1} · {x.position} · {names[x.player] || x.player.slice(0, 8)}
                </option>
              ))}
          </select>
        </label>
      ))}
    </>
  );
}
