CREATE TABLE divisions (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), league_id uuid NOT NULL REFERENCES leagues ON DELETE CASCADE,
 name text NOT NULL, starts date NOT NULL, ends date NOT NULL CHECK(ends>=starts),
 win_points int NOT NULL DEFAULT 3 CHECK(win_points>=0), draw_points int NOT NULL DEFAULT 1 CHECK(draw_points>=0),
 loss_points int NOT NULL DEFAULT 0 CHECK(loss_points>=0), double_round boolean NOT NULL DEFAULT false,
 UNIQUE(league_id,name), created_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE league_teams ADD COLUMN division_id uuid REFERENCES divisions ON DELETE CASCADE,
 ADD COLUMN confirmed boolean NOT NULL DEFAULT false;
CREATE TABLE team_roster(team_id uuid REFERENCES league_teams ON DELETE CASCADE,user_id uuid REFERENCES users ON DELETE CASCADE,
 PRIMARY KEY(team_id,user_id));
CREATE TABLE division_slots(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),division_id uuid NOT NULL REFERENCES divisions ON DELETE CASCADE,
 pitch_id uuid NOT NULL REFERENCES pitches,starts timestamptz NOT NULL,ends timestamptz NOT NULL CHECK(ends>starts),
 referee_id uuid REFERENCES users, UNIQUE(division_id,starts,pitch_id));
CREATE TABLE division_blackouts(division_id uuid REFERENCES divisions ON DELETE CASCADE,day date NOT NULL,PRIMARY KEY(division_id,day));
ALTER TABLE fixtures ADD COLUMN division_id uuid REFERENCES divisions ON DELETE CASCADE,
 ADD COLUMN slot_id uuid REFERENCES division_slots, ADD COLUMN published boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX fixture_slot_unique ON fixtures(slot_id) WHERE slot_id IS NOT NULL;
