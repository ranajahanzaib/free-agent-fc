ALTER TABLE matches ADD COLUMN approval_required boolean NOT NULL DEFAULT false,
 ADD COLUMN recurrence_id uuid, ADD COLUMN arrival_instructions text NOT NULL DEFAULT '';
ALTER TABLE registrations ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
CREATE INDEX registrations_queue ON registrations(match_id,status,created_at);
