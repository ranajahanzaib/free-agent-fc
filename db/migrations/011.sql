ALTER TABLE drafts ADD COLUMN options jsonb NOT NULL DEFAULT '{}', ADD COLUMN evaluation jsonb NOT NULL DEFAULT '{}';
