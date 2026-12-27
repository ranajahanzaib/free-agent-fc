ALTER TABLE equipment ADD COLUMN condition text NOT NULL DEFAULT 'available';
CREATE TABLE equipment_handover (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),equipment_id uuid NOT NULL REFERENCES equipment,
 match_id uuid NOT NULL REFERENCES matches,holder uuid NOT NULL REFERENCES users,
 status text NOT NULL DEFAULT 'requested' CHECK(status IN ('requested','collected','returned','missing')),
 updated_at timestamptz NOT NULL DEFAULT now(),UNIQUE(equipment_id,match_id)
);
ALTER TABLE notifications ADD COLUMN event_key text;
CREATE UNIQUE INDEX notification_dedupe ON notifications(user_id,event_key) WHERE event_key IS NOT NULL;
CREATE TABLE notification_preferences(user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE,email boolean NOT NULL DEFAULT true);
CREATE FUNCTION enqueue_notification_email() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF coalesce((SELECT email FROM notification_preferences WHERE user_id=NEW.user_id),true) THEN
  INSERT INTO jobs(kind,payload) VALUES('notification',jsonb_build_object('user',NEW.user_id,'message',NEW.message));
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER notification_email AFTER INSERT ON notifications FOR EACH ROW EXECUTE FUNCTION enqueue_notification_email();
