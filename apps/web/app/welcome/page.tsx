'use client';
import { ArrowRight, Zap } from 'lucide-react';
import Link from 'next/link';
import { useEffect, useState } from 'react';
type Match = {
  id: string;
  title: string;
  pitch: string;
  city: string;
  players: number;
  capacity: number;
  kickoff: string;
  cost: number;
};
export default function Welcome() {
  const [games, setGames] = useState<Match[]>([]);
  const [error, setError] = useState(false);
  useEffect(() => {
    fetch('/api/matches')
      .then((r) => {
        if (!r.ok) throw Error();
        return r.json();
      })
      .then(setGames)
      .catch(() => setError(true));
  }, []);
  return (
    <div className="welcome">
      <header>
        <Link className="brand" href="/welcome">
          <div className="mark">
            <Zap />
          </div>
          <strong>
            FREE AGENT <em>FC</em>
          </strong>
        </Link>
        <Link className="primary" href="/">
          Match centre <ArrowRight size={16} />
        </Link>
      </header>
      <section className="welcomeHero">
        <div>
          <div className="tag">
            <span className="dot" /> COMMUNITY FOOTBALL
          </div>
          <h1>Your next game starts here.</h1>
          <p>
            Find local seven-a-side games, join as a free agent and get on the pitch with a team
            built for you.
          </p>
          <div className="welcomeActions">
            <Link className="primary" href="/?view=Discover%20Games">
              Discover games <ArrowRight size={16} />
            </Link>
            <Link className="outline" href="/?auth=Register">
              Create an account
            </Link>
          </div>
        </div>
      </section>
      <div className="welcomeContent">
        <div className="sectionHead">
          <h2>Upcoming games</h2>
        </div>
        {error && <p>Games could not be loaded.</p>}
        {games.map((g) => (
          <article className="matchrow" key={g.id}>
            <div className="grow">
              <h3>{g.title}</h3>
              <p>
                {g.pitch} · {g.city} · {new Date(g.kickoff).toLocaleString()}
              </p>
            </div>
            <span className="slots">{g.capacity - g.players} places</span>
            <Link className="outline" href="/?view=Discover%20Games">
              View games
            </Link>
          </article>
        ))}
        <div className="sectionHead">
          <h2>How it works</h2>
        </div>
        <div className="tactical">
          <div>
            <h3>Find your place</h3>
            <p>
              Choose a game by location and availability. Organizers assemble teams around positions
              and skill.
            </p>
          </div>
          <div>
            <h3>Share the pitch cost</h3>
            <p>Review your individual share before joining. Accepted charges stay fixed.</p>
          </div>
          <div>
            <h3>Show up reliably</h3>
            <p>Verified attendance builds a participation record over time.</p>
          </div>
        </div>
      </div>
    </div>
  );
}
