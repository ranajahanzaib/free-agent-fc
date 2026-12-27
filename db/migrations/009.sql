ALTER TABLE profiles ADD COLUMN secondary_positions text[] NOT NULL DEFAULT '{}',
 ADD COLUMN experience text NOT NULL DEFAULT '', ADD COLUMN preferred_times text NOT NULL DEFAULT '';
CREATE TABLE role_requests(user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE,
 status text NOT NULL DEFAULT 'pending', created_at timestamptz NOT NULL DEFAULT now());
