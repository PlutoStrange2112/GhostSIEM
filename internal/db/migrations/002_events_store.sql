-- PostgreSQL-backed event store for non-GCP / dev deployments
CREATE TABLE IF NOT EXISTS events (
    id          UUID        PRIMARY KEY,
    tenant_id   UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    agent_id    UUID        NOT NULL,
    source      TEXT        NOT NULL,
    category    TEXT        NOT NULL,
    severity    TEXT        NOT NULL CHECK (severity IN ('info','low','medium','high','critical')),
    timestamp   TIMESTAMPTZ NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    raw         TEXT        NOT NULL DEFAULT '',
    parsed      JSONB       NOT NULL DEFAULT '{}',
    tags        TEXT[]      NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_events_tenant_time ON events(tenant_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_events_agent       ON events(agent_id);
CREATE INDEX IF NOT EXISTS idx_events_severity    ON events(tenant_id, severity);
CREATE INDEX IF NOT EXISTS idx_events_source      ON events(tenant_id, source);
