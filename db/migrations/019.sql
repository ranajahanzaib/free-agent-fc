ALTER TABLE matches ADD COLUMN minimum_players int NOT NULL DEFAULT 2 CHECK(minimum_players>=2 AND minimum_players<=capacity),
 ADD COLUMN formation text[] NOT NULL DEFAULT ARRAY['GK','DEF','DEF','MID','MID','FWD','FWD'],
 ADD COLUMN payment_deadline timestamptz;
ALTER TABLE pitches ADD COLUMN lighting boolean NOT NULL DEFAULT false,
 ADD COLUMN facilities text NOT NULL DEFAULT '', ADD COLUMN accessibility text NOT NULL DEFAULT '',
 ADD COLUMN booking_policy text NOT NULL DEFAULT '', ADD COLUMN contact text NOT NULL DEFAULT '';
