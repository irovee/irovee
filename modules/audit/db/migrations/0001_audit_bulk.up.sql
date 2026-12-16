-- Pilot OSS DDL for audit: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS audit;

CREATE TABLE IF NOT EXISTS audit.events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(80) NOT NULL,
  actor_label varchar(220),
  actor_type varchar(40) NOT NULL DEFAULT 'user',
  actor_user_id varchar(36),
  after_json jsonb,
  before_json jsonb,
  category varchar(40) NOT NULL DEFAULT 'data',
  event_number varchar(100) NOT NULL,
  ip_address varchar(80),
  metadata_json jsonb,
  module varchar(80) NOT NULL,
  occurred_at timestamptz NOT NULL,
  request_id varchar(120),
  resource varchar(120) NOT NULL,
  resource_id varchar(120),
  user_agent text,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (actor_type IN ('user', 'service', 'system', 'anonymous')),
  CHECK (category IN ('data', 'security', 'access', 'workflow', 'system', 'integration')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_events_action ON audit.events (action);
CREATE INDEX IF NOT EXISTS idx_audit_events_actor_label ON audit.events (actor_label);
CREATE INDEX IF NOT EXISTS idx_audit_events_actor_type ON audit.events (actor_type);
CREATE INDEX IF NOT EXISTS idx_audit_events_actor_user_id ON audit.events (actor_user_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_category ON audit.events (category);
CREATE INDEX IF NOT EXISTS idx_audit_events_created_at ON audit.events (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_events_deleted_at ON audit.events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_audit_events_ip_address ON audit.events (ip_address);
CREATE INDEX IF NOT EXISTS idx_audit_events_module ON audit.events (module);
CREATE INDEX IF NOT EXISTS idx_audit_events_number ON audit.events (event_number);
CREATE INDEX IF NOT EXISTS idx_audit_events_occurred_at ON audit.events (occurred_at);
CREATE INDEX IF NOT EXISTS idx_audit_events_request_id ON audit.events (request_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_resource ON audit.events (resource);
CREATE INDEX IF NOT EXISTS idx_audit_events_resource_id ON audit.events (resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_tenant ON audit.events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_tenant_id ON audit.events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_updated_at ON audit.events (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_audit_events_tenant_id ON audit.events (id, tenant_id);

CREATE TABLE IF NOT EXISTS audit.exports (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  completed_at timestamptz,
  export_number varchar(100) NOT NULL,
  file_url varchar(500),
  format varchar(40) NOT NULL DEFAULT 'json',
  from_time timestamptz,
  metadata_json jsonb,
  module varchar(80),
  name varchar(220) NOT NULL,
  requested_by varchar(36),
  resource varchar(120),
  status varchar(40) NOT NULL DEFAULT 'requested',
  to_time timestamptz,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (format IN ('json', 'csv', 'parquet')),
  CHECK (status IN ('requested', 'running', 'completed', 'failed', 'expired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_exports_completed_at ON audit.exports (completed_at);
CREATE INDEX IF NOT EXISTS idx_audit_exports_created_at ON audit.exports (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_exports_deleted_at ON audit.exports (deleted_at);
CREATE INDEX IF NOT EXISTS idx_audit_exports_format ON audit.exports (format);
CREATE INDEX IF NOT EXISTS idx_audit_exports_from_time ON audit.exports (from_time);
CREATE INDEX IF NOT EXISTS idx_audit_exports_module ON audit.exports (module);
CREATE INDEX IF NOT EXISTS idx_audit_exports_name ON audit.exports (name);
CREATE INDEX IF NOT EXISTS idx_audit_exports_number ON audit.exports (export_number);
CREATE INDEX IF NOT EXISTS idx_audit_exports_requested_by ON audit.exports (requested_by);
CREATE INDEX IF NOT EXISTS idx_audit_exports_resource ON audit.exports (resource);
CREATE INDEX IF NOT EXISTS idx_audit_exports_status ON audit.exports (status);
CREATE INDEX IF NOT EXISTS idx_audit_exports_tenant ON audit.exports (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_exports_tenant_id ON audit.exports (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_exports_to_time ON audit.exports (to_time);
CREATE INDEX IF NOT EXISTS idx_audit_exports_updated_at ON audit.exports (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_audit_exports_tenant_id ON audit.exports (id, tenant_id);

CREATE TABLE IF NOT EXISTS audit.retention_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  archive_before_delete boolean NOT NULL DEFAULT false,
  category varchar(40) NOT NULL DEFAULT 'data',
  code varchar(80) NOT NULL,
  metadata_json jsonb,
  module varchar(80),
  name varchar(220) NOT NULL,
  retention_days integer NOT NULL DEFAULT 365,
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (category IN ('data', 'security', 'access', 'workflow', 'system', 'integration', 'all')),
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_category ON audit.retention_policies (category);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_code ON audit.retention_policies (code);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_created_at ON audit.retention_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_deleted_at ON audit.retention_policies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_module ON audit.retention_policies (module);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_name ON audit.retention_policies (name);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_status ON audit.retention_policies (status);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_tenant ON audit.retention_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_tenant_id ON audit.retention_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policies_updated_at ON audit.retention_policies (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_audit_retention_policies_tenant_id ON audit.retention_policies (id, tenant_id);

CREATE TABLE IF NOT EXISTS audit.producer_registrations (
  id uuid PRIMARY KEY,
  source_module text NOT NULL,
  event_type text NOT NULL,
  event_version_min integer NOT NULL CHECK (event_version_min >= 1),
  event_version_max integer NOT NULL CHECK (event_version_max >= event_version_min),
  status text NOT NULL DEFAULT 'active',
  notes text NOT NULL DEFAULT '',
  CONSTRAINT uq_audit_producer_registrations_legacy_key UNIQUE (source_module, event_type, event_version_min, event_version_max),
  CHECK (status IN ('active', 'disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_producer_registrations_source_module ON audit.producer_registrations (source_module, status);
CREATE INDEX IF NOT EXISTS idx_audit_producer_registrations_event_type ON audit.producer_registrations (event_type, status);
CREATE INDEX IF NOT EXISTS idx_audit_producer_registrations_created_cursor ON audit.producer_registrations (created_at, source_module, event_type);
CREATE INDEX IF NOT EXISTS idx_audit_producer_registrations_updated_cursor ON audit.producer_registrations (updated_at, source_module, event_type);

CREATE TABLE IF NOT EXISTS audit.ingestion_failures (
  id uuid PRIMARY KEY,
  event_id text NOT NULL,
  tenant_id uuid NOT NULL,
  source_module text NOT NULL,
  event_type text NOT NULL,
  event_version integer NOT NULL CHECK (event_version > 0),
  payload_hash text NOT NULL,
  error_code text NOT NULL,
  error_message text NOT NULL,
  envelope_json jsonb NOT NULL,
  attempts integer NOT NULL DEFAULT 1 CHECK (attempts > 0),
  first_seen_at timestamptz NOT NULL,
  last_seen_at timestamptz NOT NULL,
  inbox_status text NOT NULL DEFAULT 'quarantined',
  payload_preview text,
  CONSTRAINT uq_audit_ingestion_failures_event_id UNIQUE (event_id),
  CHECK (inbox_status IN ('quarantined', 'conflict', 'unauthorized')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_ingestion_failures_tenant_id ON audit.ingestion_failures (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_ingestion_failures_source_module ON audit.ingestion_failures (source_module, event_type, event_version);
CREATE INDEX IF NOT EXISTS idx_audit_ingestion_failures_last_seen ON audit.ingestion_failures (last_seen_at);
CREATE INDEX IF NOT EXISTS idx_audit_ingestion_failures_first_seen_cursor ON audit.ingestion_failures (first_seen_at, id);

CREATE TABLE IF NOT EXISTS audit.event_integrity (
  id uuid PRIMARY KEY,
  audit_event_id text NOT NULL,
  event_id text NOT NULL,
  tenant_id uuid NOT NULL,
  source_module text NOT NULL,
  event_type text NOT NULL,
  event_version integer NOT NULL CHECK (event_version > 0),
  payload_hash text NOT NULL,
  hash_algorithm text NOT NULL DEFAULT 'sha256',
  chain_hash text NOT NULL,
  previous_hash text NOT NULL DEFAULT '',
  chain_scope text NOT NULL DEFAULT 'global',
  chain_sequence bigint NOT NULL DEFAULT 0,
  computed_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_event_integrity_audit_event_id UNIQUE (audit_event_id),
  CONSTRAINT uq_audit_event_integrity_event_id UNIQUE (event_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_event_integrity_tenant_id ON audit.event_integrity (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_audit_event_integrity_event ON audit.event_integrity (event_type, event_version, source_module);
CREATE INDEX IF NOT EXISTS idx_audit_event_integrity_computed_cursor ON audit.event_integrity (computed_at, id);
CREATE INDEX IF NOT EXISTS idx_audit_event_integrity_created_cursor ON audit.event_integrity (created_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_audit_event_integrity_scope_sequence ON audit.event_integrity (chain_scope, chain_sequence) WHERE chain_sequence > 0;

CREATE TABLE IF NOT EXISTS audit.retention_policy_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  policy_id uuid NOT NULL,
  version integer NOT NULL CHECK (version > 0),
  retention_days integer NOT NULL CHECK (retention_days > 0),
  after_retention_disposition text NOT NULL CHECK (after_retention_disposition IN ('delete','anonymize')),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  content_hash text NOT NULL,
  status text NOT NULL CHECK (status IN ('draft','published','retired')),
  approved_by text NOT NULL,
  approved_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_retention_policy_versions_policy_id_tenant_id_version UNIQUE (tenant_id, policy_id, version),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policy_versions_active ON audit.retention_policy_versions (tenant_id, policy_id, effective_from, effective_to) WHERE status = 'published';
CREATE INDEX IF NOT EXISTS idx_audit_retention_policy_versions_policy_id ON audit.retention_policy_versions (policy_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policy_versions_tenant_id ON audit.retention_policy_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_policy_versions_created_at ON audit.retention_policy_versions (created_at);

CREATE TABLE IF NOT EXISTS audit.retention_policy_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  policy_version_id uuid NOT NULL,
  module_key text NOT NULL DEFAULT '',
  retention_class text NOT NULL DEFAULT '',
  table_name text NOT NULL DEFAULT '',
  priority integer NOT NULL DEFAULT 0,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  status text NOT NULL CHECK (status IN ('active','retired')),
  created_by text NOT NULL,
  assignment_version bigint NOT NULL DEFAULT 1 CHECK (assignment_version > 0),
  source_setting_version bigint NOT NULL DEFAULT 0 CHECK (source_setting_version >= 0),
  approval_ref text NOT NULL DEFAULT '',
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_retention_assignments_resolve ON audit.retention_policy_assignments (tenant_id, module_key, retention_class, table_name, priority) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_audit_retention_assignments_policy_version_id ON audit.retention_policy_assignments (policy_version_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_assignments_tenant_id ON audit.retention_policy_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_assignments_created_at ON audit.retention_policy_assignments (created_at);

CREATE TABLE IF NOT EXISTS audit.legal_holds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  hold_reference text NOT NULL,
  reason text NOT NULL,
  status text NOT NULL CHECK (status IN ('active','released')),
  effective_at timestamptz NOT NULL,
  released_at timestamptz,
  placed_by text NOT NULL,
  released_by text NOT NULL DEFAULT '',
  CONSTRAINT uq_audit_legal_holds_hold_reference_tenant_id UNIQUE (tenant_id, hold_reference),
  CHECK ((status = 'active' AND released_at IS NULL) OR (status = 'released' AND released_at IS NOT NULL)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_legal_holds_created_at ON audit.legal_holds (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_legal_holds_tenant_id ON audit.legal_holds (tenant_id);

CREATE TABLE IF NOT EXISTS audit.legal_hold_scopes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  legal_hold_id uuid NOT NULL,
  module_key text NOT NULL DEFAULT '',
  retention_class text NOT NULL DEFAULT '',
  table_name text NOT NULL DEFAULT '',
  CONSTRAINT uq_audit_legal_hold_scopes_legal_hold_id_module_key_retention_class_table_name UNIQUE (legal_hold_id, module_key, retention_class, table_name),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_legal_hold_scopes_resolve ON audit.legal_hold_scopes (tenant_id, module_key, retention_class, table_name);
CREATE INDEX IF NOT EXISTS idx_audit_legal_hold_scopes_legal_hold_id ON audit.legal_hold_scopes (legal_hold_id);
CREATE INDEX IF NOT EXISTS idx_audit_legal_hold_scopes_created_at ON audit.legal_hold_scopes (created_at);

CREATE TABLE IF NOT EXISTS audit.retention_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  job_id text NOT NULL,
  module_key text NOT NULL,
  manifest_version text NOT NULL,
  manifest_hash text NOT NULL,
  step_key text NOT NULL,
  table_name text NOT NULL,
  retention_class text NOT NULL,
  snapshot_anchor timestamptz NOT NULL,
  request_hash text NOT NULL,
  decision text NOT NULL CHECK (decision IN ('retain','dispose')),
  policy_version_id uuid,
  retain_until timestamptz NOT NULL,
  legal_hold_ids jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(legal_hold_ids) = 'array'),
  evidence_ref text NOT NULL,
  decision_digest text NOT NULL,
  decided_at timestamptz NOT NULL,
  disposition text NOT NULL DEFAULT 'delete' CHECK (disposition IN ('delete','anonymize')),
  policy_id uuid,
  policy_content_hash text NOT NULL DEFAULT '',
  assignment_id uuid,
  assignment_version bigint NOT NULL DEFAULT 0 CHECK (assignment_version >= 0),
  source_setting_version bigint NOT NULL DEFAULT 0 CHECK (source_setting_version >= 0),
  blocked_reason text NOT NULL DEFAULT '',
  CONSTRAINT uq_audit_retention_decisions_evidence_ref UNIQUE (evidence_ref),
  CONSTRAINT uq_audit_retention_decisions_job_id_manifest_hash_module_key_step_key_tenant_id UNIQUE (tenant_id, job_id, module_key, step_key, manifest_hash),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_retention_decisions_job ON audit.retention_decisions (tenant_id, job_id, module_key);
CREATE INDEX IF NOT EXISTS idx_audit_retention_decisions_policy_version_id ON audit.retention_decisions (policy_version_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_decisions_tenant_id ON audit.retention_decisions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_decisions_decided_at ON audit.retention_decisions (decided_at);
CREATE INDEX IF NOT EXISTS idx_audit_retention_decisions_created_at ON audit.retention_decisions (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_retention_decisions_assignment_id ON audit.retention_decisions (assignment_id);

CREATE TABLE IF NOT EXISTS audit.chain_heads (
  id uuid PRIMARY KEY,
  tenant_id uuid,
  chain_scope text NOT NULL,
  last_sequence bigint NOT NULL DEFAULT 0 CHECK (last_sequence >= 0),
  last_hash text NOT NULL DEFAULT '',
  last_event_id text NOT NULL DEFAULT '',
  CONSTRAINT uq_audit_chain_heads_chain_scope UNIQUE (chain_scope),
  CONSTRAINT uq_audit_chain_heads_legacy_key UNIQUE (tenant_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_chain_heads_tenant_id ON audit.chain_heads (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_chain_heads_updated_at ON audit.chain_heads (updated_at);

CREATE TABLE IF NOT EXISTS audit.source_checkpoints (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  source_module text NOT NULL,
  event_type text NOT NULL,
  last_event_id text NOT NULL,
  accepted_count bigint NOT NULL CHECK (accepted_count > 0),
  last_occurred_at timestamptz NOT NULL,
  last_received_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_source_checkpoints_accepted_count_event_type_source_module_tenant_id UNIQUE (tenant_id, source_module, event_type, accepted_count),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_source_checkpoints_latest ON audit.source_checkpoints (tenant_id, source_module, event_type, accepted_count);
CREATE INDEX IF NOT EXISTS idx_audit_source_checkpoints_tenant_id ON audit.source_checkpoints (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_source_checkpoints_created_at ON audit.source_checkpoints (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_source_checkpoints_occurred_at ON audit.source_checkpoints (last_occurred_at);
CREATE INDEX IF NOT EXISTS idx_audit_source_checkpoints_received_at ON audit.source_checkpoints (last_received_at);

CREATE TABLE IF NOT EXISTS audit.integrity_checkpoints (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  chain_scope text NOT NULL,
  first_sequence bigint NOT NULL CHECK (first_sequence > 0),
  last_sequence bigint NOT NULL CHECK (last_sequence >= first_sequence),
  event_count bigint NOT NULL CHECK (event_count = last_sequence - first_sequence + 1),
  root_hash text NOT NULL CHECK (length(root_hash) = 64),
  previous_checkpoint_hash text NOT NULL DEFAULT '',
  status text NOT NULL CHECK (status IN ('sealed','verified','failed')),
  sealed_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_integrity_checkpoints_chain_scope_last_sequence_tenant_id UNIQUE (tenant_id, chain_scope, last_sequence),
  checkpoint_hash text NOT NULL UNIQUE CHECK (length(checkpoint_hash) = 64),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_integrity_checkpoints_latest ON audit.integrity_checkpoints (tenant_id, chain_scope, last_sequence);
CREATE INDEX IF NOT EXISTS idx_audit_integrity_checkpoints_tenant_id ON audit.integrity_checkpoints (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_integrity_checkpoints_created_at ON audit.integrity_checkpoints (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_integrity_checkpoints_sealed_at ON audit.integrity_checkpoints (sealed_at);

CREATE TABLE IF NOT EXISTS audit.sensitive_access_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  access_event_id text NOT NULL,
  actor_type text NOT NULL,
  actor_id text NOT NULL,
  purpose text NOT NULL,
  action text NOT NULL CHECK (action IN ('search','view','export','download','retention_override','legal_hold')),
  resource_type text NOT NULL,
  resource_id text NOT NULL DEFAULT '',
  correlation_id text NOT NULL,
  outcome text NOT NULL CHECK (outcome IN ('success','denied','failure')),
  content_hash text NOT NULL CHECK (length(content_hash) = 64),
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_sensitive_access_events_access_event_id_tenant_id UNIQUE (tenant_id, access_event_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_sensitive_access_correlation ON audit.sensitive_access_events (tenant_id, correlation_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_audit_sensitive_access_tenant_id ON audit.sensitive_access_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_sensitive_access_created_at ON audit.sensitive_access_events (created_at);

CREATE TABLE IF NOT EXISTS audit.correlation_reconciliations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id text NOT NULL,
  provisioning_run_id uuid NOT NULL,
  correlation_id text NOT NULL,
  source_revision text NOT NULL,
  input_digest text NOT NULL CHECK (length(input_digest) = 64),
  expected_sources jsonb NOT NULL CHECK (jsonb_typeof(expected_sources) = 'array'),
  observed_sources jsonb NOT NULL CHECK (jsonb_typeof(observed_sources) = 'array'),
  missing_sources jsonb NOT NULL CHECK (jsonb_typeof(missing_sources) = 'array'),
  accepted_event_count bigint NOT NULL CHECK (accepted_event_count >= 0),
  status text NOT NULL CHECK (status IN ('complete','incomplete')),
  result_digest text NOT NULL CHECK (length(result_digest) = 64),
  reconciled_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_correlation_reconciliations_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_audit_correlation_reconciliations_input_digest_provisioning_run_id_source_revision_tenant_id UNIQUE (tenant_id, provisioning_run_id, source_revision, input_digest),
  CHECK (status IN ('reconciled', 'incomplete')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_correlation_reconciliations_lookup ON audit.correlation_reconciliations (tenant_id, correlation_id, reconciled_at);
CREATE INDEX IF NOT EXISTS idx_audit_correlation_reconciliations_tenant_id ON audit.correlation_reconciliations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_correlation_reconciliations_created_at ON audit.correlation_reconciliations (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_correlation_reconciliations_run ON audit.correlation_reconciliations (provisioning_run_id);

CREATE TABLE IF NOT EXISTS audit.retention_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_key text NOT NULL,
  policy_version_id uuid NOT NULL,
  cutoff_at timestamptz NOT NULL,
  status text NOT NULL CHECK (status IN ('running','completed','failed')),
  scanned_count bigint NOT NULL DEFAULT 0 CHECK (scanned_count >= 0),
  held_count bigint NOT NULL DEFAULT 0 CHECK (held_count >= 0),
  disposed_count bigint NOT NULL DEFAULT 0 CHECK (disposed_count >= 0),
  failure_code text NOT NULL DEFAULT '',
  started_at timestamptz NOT NULL,
  completed_at timestamptz,
  CONSTRAINT uq_audit_retention_runs_run_key_tenant_id UNIQUE (tenant_id, run_key),
  CHECK ((status = 'running' AND completed_at IS NULL) OR (status IN ('completed','failed') AND completed_at IS NOT NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_retention_runs_policy_version ON audit.retention_runs (policy_version_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_runs_tenant_id ON audit.retention_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_runs_cutoff_at ON audit.retention_runs (cutoff_at);
CREATE INDEX IF NOT EXISTS idx_audit_retention_runs_created_at ON audit.retention_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_retention_runs_started_at ON audit.retention_runs (started_at);
CREATE INDEX IF NOT EXISTS idx_audit_retention_runs_completed_at ON audit.retention_runs (completed_at);

CREATE TABLE IF NOT EXISTS audit.retention_run_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  retention_run_id uuid NOT NULL,
  batch_number integer NOT NULL CHECK (batch_number > 0),
  cursor_before text NOT NULL DEFAULT '',
  cursor_after text NOT NULL DEFAULT '',
  scanned_count bigint NOT NULL CHECK (scanned_count >= 0),
  held_count bigint NOT NULL CHECK (held_count >= 0),
  disposed_count bigint NOT NULL CHECK (disposed_count >= 0),
  result_digest text NOT NULL CHECK (length(result_digest) = 64),
  completed_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_retention_run_items_batch_number_retention_run_id UNIQUE (retention_run_id, batch_number),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_retention_run_items_run ON audit.retention_run_items (retention_run_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_run_items_tenant_id ON audit.retention_run_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_retention_run_items_created_at ON audit.retention_run_items (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_retention_run_items_completed_at ON audit.retention_run_items (completed_at);

CREATE TABLE IF NOT EXISTS audit.disposition_certificates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  retention_run_id uuid NOT NULL,
  policy_version_id uuid NOT NULL,
  cutoff_at timestamptz NOT NULL,
  disposed_count bigint NOT NULL CHECK (disposed_count >= 0),
  held_count bigint NOT NULL CHECK (held_count >= 0),
  evidence_digest text NOT NULL CHECK (length(evidence_digest) = 64),
  issued_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_disposition_certificates_retention_run_id UNIQUE (retention_run_id),
  CONSTRAINT uq_audit_disposition_certificates_evidence_digest UNIQUE (evidence_digest),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_disposition_certificates_run ON audit.disposition_certificates (retention_run_id);
CREATE INDEX IF NOT EXISTS idx_audit_disposition_certificates_policy ON audit.disposition_certificates (policy_version_id);
CREATE INDEX IF NOT EXISTS idx_audit_disposition_certificates_tenant_id ON audit.disposition_certificates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_disposition_certificates_created_at ON audit.disposition_certificates (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_disposition_certificates_issued_at ON audit.disposition_certificates (issued_at);
CREATE INDEX IF NOT EXISTS idx_audit_disposition_certificates_cutoff_at ON audit.disposition_certificates (cutoff_at);

CREATE TABLE IF NOT EXISTS audit.commerce_evidence (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('reconciliation','operator_action')),
  owner_module text NOT NULL CHECK (owner_module IN ('base','shopping','sales','payment','billing','accounting','inventory','tax','logistics','notification','document','workflow')),
  reason text NOT NULL CHECK (length(reason) BETWEEN 1 AND 500),
  correlation_id uuid NOT NULL,
  actor_ref text NOT NULL,
  version bigint NOT NULL CHECK (version > 0),
  source_evidence jsonb NOT NULL CHECK (jsonb_typeof(source_evidence) = 'array'),
  input_digest text NOT NULL CHECK (length(input_digest) = 64),
  evidence_digest text NOT NULL CHECK (length(evidence_digest) = 64),
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_audit_commerce_evidence_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_audit_commerce_evidence_correlation_id_owner_module_tenant_id_version UNIQUE (tenant_id, correlation_id, owner_module, version),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_commerce_evidence_timeline ON audit.commerce_evidence (tenant_id, correlation_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_audit_commerce_evidence_created_at ON audit.commerce_evidence (created_at);
