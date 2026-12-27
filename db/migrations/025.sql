ALTER TABLE notification_preferences ADD COLUMN categories jsonb NOT NULL DEFAULT '{}';
CREATE FUNCTION notification_category(message text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
 SELECT CASE
  WHEN lower(message) LIKE '%dispute%' THEN 'attendance'
  WHEN lower(message) LIKE '%payment%' OR lower(message) LIKE '%refund%' THEN 'payments'
  WHEN lower(message) LIKE '%fixture%' THEN 'fixtures'
  WHEN lower(message) LIKE '%referee%' OR lower(message) LIKE '%equipment%' OR lower(message) LIKE '%kit%' THEN 'coordination'
  WHEN lower(message) LIKE '%team assignment%' THEN 'teams'
  WHEN lower(message) LIKE '%reminder%' THEN 'reminders'
  ELSE 'matches' END
$$;
CREATE OR REPLACE FUNCTION enqueue_notification_email() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF coalesce((SELECT email FROM notification_preferences WHERE user_id=NEW.user_id),true)
 AND coalesce((SELECT (categories->>notification_category(NEW.message))::boolean
  FROM notification_preferences WHERE user_id=NEW.user_id),true) THEN
  INSERT INTO jobs(kind,payload) VALUES('notification',jsonb_build_object('user',NEW.user_id,'message',NEW.message));
 END IF;
 RETURN NEW;
END $$;
