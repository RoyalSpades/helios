-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE tenant (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name TEXT UNIQUE NOT NULL,
  max_concurrency INT DEFAULT 10,
  rate_limit_per_min INT DEFAULT 600
);

CREATE TABLE queue (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID REFERENCES tenant(id),
  name TEXT NOT NULL,
  priority SMALLINT NOT NULL CHECK (priority IN (1,2,3)),
  UNIQUE (tenant_id, name)
);

DO $$ BEGIN
  CREATE TYPE job_state AS ENUM ('queued','leased','running','succeeded','failed','deadletter');
EXCEPTION WHEN duplicate_object THEN null; END $$;

CREATE TABLE job (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID REFERENCES tenant(id),
  queue_id UUID REFERENCES queue(id),
  type TEXT NOT NULL,
  payload JSONB NOT NULL,
  idempotency_key TEXT,
  state job_state NOT NULL DEFAULT 'queued',
  priority SMALLINT NOT NULL DEFAULT 2,
  not_before TIMESTAMPTZ DEFAULT now(),
  next_run_at TIMESTAMPTZ,
  attempts INT NOT NULL DEFAULT 0,
  max_attempts INT NOT NULL DEFAULT 5,
  lease_owner TEXT,
  lease_expires_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS job_ready_idx ON job (state, priority, not_before);
CREATE UNIQUE INDEX IF NOT EXISTS job_dedupe_idx ON job (tenant_id, idempotency_key) WHERE idempotency_key IS NOT NULL;

CREATE TABLE job_attempt (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id UUID REFERENCES job(id),
  started_at TIMESTAMPTZ,
  finished_at TIMESTAMPTZ,
  result JSONB,
  error TEXT,
  success BOOLEAN
);

CREATE TABLE schedule (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id UUID REFERENCES tenant(id),
  queue_id UUID REFERENCES queue(id),
  cron_expr TEXT NOT NULL,
  type TEXT NOT NULL,
  payload JSONB NOT NULL,
  last_enqueued_at TIMESTAMPTZ
);

CREATE TABLE worker (
  id TEXT PRIMARY KEY,
  tenant_id UUID REFERENCES tenant(id),
  capabilities TEXT[],
  last_heartbeat TIMESTAMPTZ
);

-- +goose Down
DROP TABLE IF EXISTS worker;
DROP TABLE IF EXISTS schedule;
DROP TABLE IF EXISTS job_attempt;
DROP TABLE IF EXISTS job;
DROP TYPE IF EXISTS job_state;
DROP TABLE IF EXISTS queue;
DROP TABLE IF EXISTS tenant;
