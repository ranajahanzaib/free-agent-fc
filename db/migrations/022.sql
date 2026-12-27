ALTER TABLE divisions ADD COLUMN tie_breakers text[] NOT NULL DEFAULT ARRAY['difference','for','head_to_head'];
