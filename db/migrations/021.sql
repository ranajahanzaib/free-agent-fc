ALTER TABLE profiles ADD COLUMN available_for_games boolean NOT NULL DEFAULT false;
CREATE INDEX profiles_available ON profiles(city) WHERE available_for_games;
