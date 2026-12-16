-- Pilot OSS DDL for integration: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS integration;

CREATE TABLE IF NOT EXISTS integration.connector_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(100) NOT NULL,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  transport varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'deprecated', 'disabled')),
  CHECK (transport IN ('http', 'webhook')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_integration_connector_definitions_tenant ON integration.connector_definitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_integration_connectors_code ON integration.connector_definitions (code);

CREATE TABLE IF NOT EXISTS integration.connections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  base_url varchar(1000) NOT NULL,
  connector_id uuid NOT NULL,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'inactive',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('inactive', 'active', 'degraded', 'disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_integration_connections_connector_id_tenant_id ON integration.connections (connector_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_integration_connections_tenant ON integration.connections (tenant_id);

CREATE TABLE IF NOT EXISTS integration.executions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempt_count integer NOT NULL DEFAULT 0,
  connection_id uuid NOT NULL,
  idempotency_key varchar(180) NOT NULL,
  operation varchar(120) NOT NULL,
  request_json jsonb NOT NULL,
  response_json jsonb,
  status varchar(32) NOT NULL DEFAULT 'queued',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'dead_lettered')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_integration_executions_connection_id_tenant_id ON integration.executions (connection_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_integration_executions_tenant ON integration.executions (tenant_id);

CREATE TABLE IF NOT EXISTS integration.webhook_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  connection_id uuid NOT NULL,
  event_type varchar(120) NOT NULL,
  external_event_id uuid NOT NULL,
  payload_json jsonb NOT NULL,
  received_at timestamptz NOT NULL,
  signature_status varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (signature_status IN ('verified', 'rejected', 'not_configured')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_integration_webhook_receipts_connection_id_tenant_id ON integration.webhook_receipts (connection_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_integration_webhook_receipts_tenant ON integration.webhook_receipts (tenant_id);
