CREATE TABLE league_free_agent_requests (
 division_id uuid NOT NULL REFERENCES divisions ON DELETE CASCADE,
 user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','assigned','rejected','withdrawn')),
 team_id uuid REFERENCES league_teams,
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(division_id,user_id)
);
