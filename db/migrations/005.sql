ALTER TABLE registrations ADD COLUMN charge bigint CHECK(charge>=0);
