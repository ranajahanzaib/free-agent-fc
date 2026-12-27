CREATE TABLE checkin_tokens(match_id uuid PRIMARY KEY REFERENCES matches ON DELETE CASCADE,
 token_hash text NOT NULL UNIQUE,expires timestamptz NOT NULL);
