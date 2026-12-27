CREATE TABLE payments (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),match_id uuid NOT NULL,user_id uuid NOT NULL,
 amount bigint NOT NULL CHECK(amount>=0),currency text NOT NULL DEFAULT 'gbp',
 intent text UNIQUE, test_simulated boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(match_id,user_id), FOREIGN KEY(match_id,user_id) REFERENCES registrations(match_id,user_id)
);
CREATE TABLE refunds (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),payment_id uuid NOT NULL REFERENCES payments,
 request_key text UNIQUE NOT NULL,amount bigint NOT NULL CHECK(amount>0),status text NOT NULL,
 provider_id text UNIQUE,reason text NOT NULL,created_at timestamptz NOT NULL DEFAULT now()
);
