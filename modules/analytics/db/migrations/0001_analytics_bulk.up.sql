-- Pilot OSS DDL for analytics: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS analytics;

CREATE TABLE IF NOT EXISTS analytics.connections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  base_url varchar(500) NOT NULL,
  code varchar(100) NOT NULL,
  credential_secret_ref varchar(240) NOT NULL,
  name varchar(180) NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  source_module varchar(80) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  timeout_seconds integer NOT NULL DEFAULT 5,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'inactive', 'error')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_connections_code ON analytics.connections (code);
CREATE INDEX IF NOT EXISTS idx_analytics_connections_created_at ON analytics.connections (created_at);
CREATE INDEX IF NOT EXISTS idx_analytics_connections_deleted_at ON analytics.connections (deleted_at);
CREATE INDEX IF NOT EXISTS idx_analytics_connections_source_module ON analytics.connections (source_module);
CREATE INDEX IF NOT EXISTS idx_analytics_connections_status ON analytics.connections (status);
CREATE INDEX IF NOT EXISTS idx_analytics_connections_tenant ON analytics.connections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_connections_tenant_id ON analytics.connections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_connections_updated_at ON analytics.connections (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_analytics_connections_tenant_id ON analytics.connections (id, tenant_id);

CREATE TABLE IF NOT EXISTS analytics.dashboards (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  description text,
  layout_json jsonb NOT NULL DEFAULT '{}',
  name varchar(200) NOT NULL,
  owner_id varchar(80) NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  role_ids_json jsonb NOT NULL DEFAULT '[]',
  status varchar(24) NOT NULL DEFAULT 'draft',
  visibility varchar(24) NOT NULL DEFAULT 'private',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'published', 'archived')),
  CHECK (visibility IN ('private', 'tenant', 'role')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_code ON analytics.dashboards (code);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_created_at ON analytics.dashboards (created_at);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_deleted_at ON analytics.dashboards (deleted_at);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_owner_id ON analytics.dashboards (owner_id);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_status ON analytics.dashboards (status);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_tenant ON analytics.dashboards (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_tenant_id ON analytics.dashboards (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_updated_at ON analytics.dashboards (updated_at);
CREATE INDEX IF NOT EXISTS idx_analytics_dashboards_visibility ON analytics.dashboards (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_analytics_dashboards_tenant_id ON analytics.dashboards (id, tenant_id);

CREATE TABLE IF NOT EXISTS analytics.datasets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  connection_id varchar(36) NOT NULL,
  default_query_json jsonb NOT NULL DEFAULT '{}',
  dimensions_json jsonb NOT NULL DEFAULT '[]',
  measures_json jsonb NOT NULL DEFAULT '[]',
  mode varchar(24) NOT NULL DEFAULT 'connector',
  name varchar(200) NOT NULL,
  refresh_interval_seconds integer NOT NULL DEFAULT 900,
  remote_dataset varchar(120) NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (mode IN ('connector', 'projection')),
  CHECK (status IN ('draft', 'active', 'inactive', 'error')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_code ON analytics.datasets (code);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_connection_id ON analytics.datasets (connection_id);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_created_at ON analytics.datasets (created_at);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_deleted_at ON analytics.datasets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_mode ON analytics.datasets (mode);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_status ON analytics.datasets (status);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_tenant ON analytics.datasets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_tenant_id ON analytics.datasets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_datasets_updated_at ON analytics.datasets (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_analytics_datasets_tenant_id ON analytics.datasets (id, tenant_id);

CREATE TABLE IF NOT EXISTS analytics.projections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  dataset_id varchar(36) NOT NULL,
  expires_at timestamptz NOT NULL,
  query_hash varchar(64) NOT NULL,
  query_json jsonb NOT NULL,
  refreshed_at timestamptz NOT NULL,
  result_json jsonb NOT NULL,
  row_count bigint NOT NULL DEFAULT 0,
  source_generated_at timestamptz,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_created_at ON analytics.projections (created_at);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_dataset_id ON analytics.projections (dataset_id);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_deleted_at ON analytics.projections (deleted_at);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_expires_at ON analytics.projections (expires_at);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_query_hash ON analytics.projections (query_hash);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_refreshed_at ON analytics.projections (refreshed_at);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_source_generated_at ON analytics.projections (source_generated_at);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_tenant ON analytics.projections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_tenant_id ON analytics.projections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_projections_updated_at ON analytics.projections (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_analytics_projections_tenant_id ON analytics.projections (id, tenant_id);

CREATE TABLE IF NOT EXISTS analytics.refresh_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempts integer NOT NULL DEFAULT 0,
  completed_at timestamptz,
  dataset_id varchar(36) NOT NULL,
  error_message text,
  query_json jsonb NOT NULL DEFAULT '{}',
  requested_by varchar(80) NOT NULL,
  started_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'queued',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('queued', 'running', 'completed', 'failed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_completed_at ON analytics.refresh_jobs (completed_at);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_created_at ON analytics.refresh_jobs (created_at);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_dataset_id ON analytics.refresh_jobs (dataset_id);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_deleted_at ON analytics.refresh_jobs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_requested_by ON analytics.refresh_jobs (requested_by);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_started_at ON analytics.refresh_jobs (started_at);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_status ON analytics.refresh_jobs (status);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_tenant ON analytics.refresh_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_tenant_id ON analytics.refresh_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_refresh_jobs_updated_at ON analytics.refresh_jobs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_analytics_refresh_jobs_tenant_id ON analytics.refresh_jobs (id, tenant_id);

CREATE TABLE IF NOT EXISTS analytics.widgets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  dashboard_id varchar(36) NOT NULL,
  dataset_id varchar(36) NOT NULL,
  display_json jsonb NOT NULL DEFAULT '{}',
  query_json jsonb NOT NULL DEFAULT '{}',
  revision bigint NOT NULL DEFAULT 1,
  sort_order integer NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'active',
  title varchar(200) NOT NULL,
  visualization varchar(24) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'hidden', 'archived')),
  CHECK (visualization IN ('metric', 'table', 'bar', 'line', 'area', 'pie', 'funnel')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_created_at ON analytics.widgets (created_at);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_dashboard_id ON analytics.widgets (dashboard_id);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_dataset_id ON analytics.widgets (dataset_id);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_deleted_at ON analytics.widgets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_sort_order ON analytics.widgets (sort_order);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_status ON analytics.widgets (status);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_tenant ON analytics.widgets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_tenant_id ON analytics.widgets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_updated_at ON analytics.widgets (updated_at);
CREATE INDEX IF NOT EXISTS idx_analytics_widgets_visualization ON analytics.widgets (visualization);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_analytics_widgets_tenant_id ON analytics.widgets (id, tenant_id);

CREATE TABLE IF NOT EXISTS analytics.commerce_facts (
  id uuid PRIMARY KEY,
  event_id text,
  tenant_id uuid NOT NULL,
  source_module text NOT NULL,
  event_type text NOT NULL,
  event_version integer NOT NULL CHECK (event_version > 0),
  occurred_at timestamptz NOT NULL,
  correlation_id text NOT NULL DEFAULT '',
  causation_id text NOT NULL DEFAULT '',
  metric_key text NOT NULL,
  status text NOT NULL,
  subject_ref text NOT NULL,
  payload_digest char(64) NOT NULL CHECK (payload_digest ~ '^[0-9a-f]{64}$'),
  source_data jsonb NOT NULL CHECK (jsonb_typeof(source_data) = 'object'),
  received_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_analytics_commerce_facts_event_id_event_type_event_version_source_module_tenant_id UNIQUE (tenant_id, source_module, event_type, event_version, event_id),
  CONSTRAINT uq_analytics_commerce_facts_legacy_key UNIQUE (event_id),
  -- stale metric_key CHECKs (9- and 10-value forms) dropped by legacy 000030/000031; only the final 11-value CHECK is live.
  CHECK (metric_key IN ('checkout_conversion','promotion_decision','payment_authorization','payment_capture','return_refund','invoice_allocation','accounting_posting','fulfillment_duration','cancellation_stage','notification_acceptance','notification_delivery')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_commerce_facts_query ON analytics.commerce_facts (tenant_id, metric_key, occurred_at, status);
CREATE INDEX IF NOT EXISTS idx_analytics_commerce_facts_subject ON analytics.commerce_facts (tenant_id, subject_ref, occurred_at);

CREATE TABLE IF NOT EXISTS analytics.commerce_reconciliation_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('query','rebuild')),
  actor_id text NOT NULL,
  request_id text NOT NULL,
  input_digest char(64) NOT NULL CHECK (input_digest ~ '^[0-9a-f]{64}$'),
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  fact_count integer NOT NULL CHECK (fact_count >= 0),
  metric_count integer NOT NULL CHECK (metric_count >= 0),
  recorded_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_analytics_commerce_reconciliation_receipts_kind_request_id_tenant_id UNIQUE (tenant_id, kind, request_id),
  CONSTRAINT uq_analytics_commerce_reconciliation_receipts_input_digest_kind_result_digest_tenant_id UNIQUE (tenant_id, kind, input_digest, result_digest),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_commerce_reconciliation_tenant_cursor ON analytics.commerce_reconciliation_receipts (tenant_id, recorded_at, id);

CREATE TABLE IF NOT EXISTS analytics.commerce_report_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id text NOT NULL,
  actor_id text NOT NULL,
  actor_type text NOT NULL CHECK (actor_type IN ('user','service')),
  input_digest char(64) NOT NULL CHECK (input_digest ~ '^[0-9a-f]{64}$'),
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  report_json jsonb NOT NULL CHECK (jsonb_typeof(report_json) = 'object'),
  reconciliation_receipt_id uuid NOT NULL,
  audit_event_id uuid NOT NULL,
  recorded_at timestamptz NOT NULL,
  request_id text NOT NULL,
  CONSTRAINT uq_analytics_commerce_report_commands_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_analytics_commerce_report_commands_audit_event_id_tenant_id UNIQUE (tenant_id, audit_event_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_commerce_report_commands_tenant_cursor ON analytics.commerce_report_commands (tenant_id, recorded_at, id);
CREATE INDEX IF NOT EXISTS idx_analytics_commerce_report_commands_receipt_fk ON analytics.commerce_report_commands (reconciliation_receipt_id);

CREATE TABLE IF NOT EXISTS analytics.commerce_audit_acceptances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  report_command_id uuid NOT NULL,
  audit_event_id uuid NOT NULL,
  ledger_event_id uuid NOT NULL,
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  checkpoint_reference uuid NOT NULL,
  checkpoint_digest char(64) NOT NULL CHECK (checkpoint_digest ~ '^[0-9a-f]{64}$'),
  accepted_at timestamptz NOT NULL,
  CONSTRAINT uq_analytics_commerce_audit_acceptances_report_command_id_tenant_id UNIQUE (tenant_id, report_command_id),
  CONSTRAINT uq_analytics_commerce_audit_acceptances_audit_event_id_tenant_id UNIQUE (tenant_id, audit_event_id),
  CONSTRAINT uq_analytics_commerce_audit_acceptances_ledger_event_id_tenant_id UNIQUE (tenant_id, ledger_event_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_analytics_commerce_audit_acceptance_tenant_cursor ON analytics.commerce_audit_acceptances (tenant_id, accepted_at, id);
CREATE INDEX IF NOT EXISTS idx_analytics_commerce_audit_acceptance_command_fk ON analytics.commerce_audit_acceptances (report_command_id);
