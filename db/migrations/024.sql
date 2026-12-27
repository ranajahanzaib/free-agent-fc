CREATE TABLE match_results (
 match_id uuid PRIMARY KEY REFERENCES matches ON DELETE CASCADE,
 home_score int NOT NULL CHECK(home_score BETWEEN 0 AND 99),
 away_score int NOT NULL CHECK(away_score BETWEEN 0 AND 99),
 recorded_by uuid NOT NULL REFERENCES users,
 updated_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE matches ADD COLUMN reliability_review_below int CHECK(reliability_review_below BETWEEN 0 AND 100);
