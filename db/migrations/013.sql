CREATE TABLE squads(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),name text NOT NULL,
 captain uuid NOT NULL REFERENCES users,created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE squad_members(squad_id uuid REFERENCES squads ON DELETE CASCADE,user_id uuid REFERENCES users ON DELETE CASCADE,
 status text NOT NULL CHECK(status IN ('invited','accepted','declined')),PRIMARY KEY(squad_id,user_id));
