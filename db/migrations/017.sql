CREATE TABLE attendance_disputes (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 match_id uuid NOT NULL, user_id uuid NOT NULL,
 reason text NOT NULL, status text NOT NULL DEFAULT 'open' CHECK(status IN ('open','resolved','dismissed')),
 resolution text, resolved_by uuid REFERENCES users, created_at timestamptz NOT NULL DEFAULT now(),
 resolved_at timestamptz,
 FOREIGN KEY(match_id,user_id) REFERENCES registrations(match_id,user_id)
);
CREATE UNIQUE INDEX one_open_attendance_dispute ON attendance_disputes(match_id,user_id) WHERE status='open';
