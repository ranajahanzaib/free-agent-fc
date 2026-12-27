CREATE TABLE player_availability (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
 weekday int NOT NULL CHECK(weekday BETWEEN 0 AND 6),
 starts time NOT NULL, ends time NOT NULL CHECK(ends>starts),
 hard boolean NOT NULL DEFAULT false
);
CREATE INDEX availability_player ON player_availability(user_id);
CREATE FUNCTION player_available_at(player uuid, begins timestamptz, finishes timestamptz, zone text)
RETURNS boolean LANGUAGE sql STABLE AS $$
 SELECT NOT EXISTS(SELECT 1 FROM player_availability WHERE user_id=player AND hard)
 OR EXISTS(SELECT 1 FROM player_availability a WHERE a.user_id=player AND a.hard
  AND a.weekday=extract(dow FROM begins AT TIME ZONE zone)
  AND (begins AT TIME ZONE zone)::date=(finishes AT TIME ZONE zone)::date
  AND a.starts<=(begins AT TIME ZONE zone)::time AND a.ends>=(finishes AT TIME ZONE zone)::time)
$$;
