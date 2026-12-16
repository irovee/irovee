-- Pilot OSS DDL for loyalty: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS loyalty;

CREATE TABLE IF NOT EXISTS loyalty.activity_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  event_type varchar(100) NOT NULL,
  member_id uuid NOT NULL,
  occurred_at timestamptz NOT NULL,
  payload_json jsonb,
  quantity integer NOT NULL DEFAULT 1,
  source_ref varchar(180) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_loyalty_activity_events_member_id_tenant_id ON loyalty.activity_events (member_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_activity_events_tenant ON loyalty.activity_events (tenant_id);

CREATE TABLE IF NOT EXISTS loyalty.members (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  joined_at timestamptz NOT NULL,
  metadata_json jsonb,
  program_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'active',
  subject_ref varchar(160) NOT NULL,
  subject_type varchar(50) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'suspended', 'closed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_loyalty_members_program_id_tenant_id ON loyalty.members (program_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_members_tenant ON loyalty.members (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_loyalty_members_id_tenant ON loyalty.members (id, tenant_id);

CREATE TABLE IF NOT EXISTS loyalty.programs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'paused', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_loyalty_programs_code ON loyalty.programs (code);
CREATE INDEX IF NOT EXISTS idx_loyalty_programs_tenant ON loyalty.programs (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_loyalty_programs_id_tenant ON loyalty.programs (id, tenant_id);

CREATE TABLE IF NOT EXISTS loyalty.reward_grants (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  entitlement_ref varchar(180),
  expires_at timestamptz,
  member_id uuid NOT NULL,
  metadata_json jsonb,
  reward_code varchar(100) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'available',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('available', 'reserved', 'redeemed', 'expired', 'revoked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_loyalty_reward_grants_member_id_tenant_id ON loyalty.reward_grants (member_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_reward_grants_tenant ON loyalty.reward_grants (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_loyalty_reward_grants_id_tenant ON loyalty.reward_grants (id, tenant_id);

CREATE TABLE IF NOT EXISTS loyalty.member_threshold_states (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  member_id uuid NOT NULL,
  threshold integer NOT NULL DEFAULT 7,
  progress integer NOT NULL DEFAULT 0,
  cycle_number bigint NOT NULL DEFAULT 1,
  outstanding_grant_id uuid,
  row_version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_loyalty_member_threshold_states_member_id_tenant_id UNIQUE (tenant_id, member_id),
  CHECK (threshold > 0),
  CHECK (progress >= 0 AND progress < threshold),
  CHECK (cycle_number > 0),
  CHECK (row_version > 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_loyalty_threshold_states_tenant ON loyalty.member_threshold_states (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_threshold_states_member_fk ON loyalty.member_threshold_states (member_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_threshold_states_created_at ON loyalty.member_threshold_states (created_at);
CREATE INDEX IF NOT EXISTS idx_loyalty_threshold_states_updated_at ON loyalty.member_threshold_states (updated_at);

CREATE TABLE IF NOT EXISTS loyalty.qualification_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idempotency_key varchar(255) NOT NULL,
  request_digest varchar(64) NOT NULL,
  member_id uuid NOT NULL,
  order_ref varchar(180) NOT NULL,
  command_type varchar(32) NOT NULL,
  eligible boolean NOT NULL,
  caused_grant boolean NOT NULL DEFAULT FALSE,
  grant_id uuid,
  result_json jsonb NOT NULL,
  completed_at timestamptz,
  CONSTRAINT uq_loyalty_qualification_receipts_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_loyalty_qualification_receipts_command_type_order_ref_tenant_id UNIQUE (tenant_id, order_ref, command_type),
  CHECK (command_type IN ('completed', 'reversed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_loyalty_qualification_order ON loyalty.qualification_receipts (tenant_id, order_ref);
CREATE INDEX IF NOT EXISTS idx_loyalty_qualification_member_fk ON loyalty.qualification_receipts (member_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_qualification_created_at ON loyalty.qualification_receipts (created_at);

CREATE TABLE IF NOT EXISTS loyalty.reward_redemptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  grant_id uuid NOT NULL,
  member_id uuid NOT NULL,
  order_ref varchar(180) NOT NULL,
  reward_line_ref varchar(180) NOT NULL,
  idempotency_key varchar(255) NOT NULL,
  request_digest varchar(64) NOT NULL,
  status varchar(32) NOT NULL,
  CONSTRAINT uq_loyalty_reward_redemptions_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_loyalty_reward_redemptions_grant_id_tenant_id UNIQUE (tenant_id, grant_id),
  CHECK (status IN ('redeemed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_loyalty_redemptions_order ON loyalty.reward_redemptions (tenant_id, order_ref);
CREATE INDEX IF NOT EXISTS idx_loyalty_redemptions_member_fk ON loyalty.reward_redemptions (member_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_redemptions_grant_fk ON loyalty.reward_redemptions (grant_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_redemptions_created_at ON loyalty.reward_redemptions (created_at);
CREATE INDEX IF NOT EXISTS idx_loyalty_redemptions_updated_at ON loyalty.reward_redemptions (updated_at);

CREATE TABLE IF NOT EXISTS loyalty.outbox_terminal_failures (
  id uuid PRIMARY KEY,
  module_name text NOT NULL,
  tenant_id uuid NOT NULL,
  outbox_id text NOT NULL,
  event_id text NOT NULL,
  event_type text NOT NULL,
  event_version integer NOT NULL CHECK (event_version > 0),
  aggregate_id text NOT NULL DEFAULT '',
  attempt integer NOT NULL CHECK (attempt > 0),
  error_digest char(64) NOT NULL CHECK (error_digest ~ '^[0-9a-f]{64}$'),
  failed_at timestamptz NOT NULL,
  reconciliation_event_id text NOT NULL,
  CONSTRAINT uq_loyalty_outbox_terminal_failures_module_name_outbox_id UNIQUE (module_name, outbox_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_tenant ON loyalty.outbox_terminal_failures (tenant_id, failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_failed_at ON loyalty.outbox_terminal_failures (failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_created_at ON loyalty.outbox_terminal_failures (created_at, id);

CREATE TABLE IF NOT EXISTS loyalty.retention_rule_manifests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL CHECK (module_name ~ '^[a-z][a-z0-9_]{0,62}$'),
  manifest_version text NOT NULL CHECK (manifest_version = 'base.retention.manifest/v1'),
  manifest_digest char(64) NOT NULL CHECK (manifest_digest ~ '^[0-9a-f]{64}$'),
  manifest_json jsonb NOT NULL CHECK (jsonb_typeof(manifest_json) = 'object'),
  execution_enabled boolean NOT NULL DEFAULT false CHECK (execution_enabled = false),
  CONSTRAINT uq_loyalty_retention_rule_manifests_legacy_key UNIQUE (tenant_id, module_name, manifest_digest),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_manifests_tenant ON loyalty.retention_rule_manifests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_manifests_created_at ON loyalty.retention_rule_manifests (created_at);

CREATE TABLE IF NOT EXISTS loyalty.retention_event_contract_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  selector_key text NOT NULL CHECK (selector_key ~ '^[a-z][a-z0-9_]{0,62}$'),
  selector_digest char(64) NOT NULL CHECK (selector_digest ~ '^[0-9a-f]{64}$'),
  table_name text NOT NULL CHECK (table_name IN('event_outbox','event_inbox')),
  event_type text NOT NULL CHECK (event_type ~ '^[a-z][a-z0-9_.-]{0,126}$'),
  event_version integer NOT NULL CHECK (event_version>0),
  retention_class text NOT NULL CHECK (retention_class ~ '^[a-z][a-z0-9_]{0,62}$'),
  CONSTRAINT uq_loyalty_retention_event_contract_rules_event_type_event_version_manifest_digest_module_name_table_name_tenant_id UNIQUE (tenant_id, module_name, manifest_digest, table_name, event_type, event_version),
  CONSTRAINT uq_loyalty_retention_event_contract_rules_legacy_key UNIQUE (tenant_id, module_name, manifest_digest, selector_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant_contract ON loyalty.retention_event_contract_rules (tenant_id, table_name, event_type, event_version, selector_key);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant_manifest ON loyalty.retention_event_contract_rules (tenant_id, module_name, manifest_digest);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant ON loyalty.retention_event_contract_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_rules_created_at ON loyalty.retention_event_contract_rules (created_at);

CREATE TABLE IF NOT EXISTS loyalty.retention_legal_holds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  evidence_id text NOT NULL,
  mode text NOT NULL CHECK (mode='RETAIN_WHOLE_BATCH'),
  active boolean NOT NULL DEFAULT true CHECK (active=true),
  CONSTRAINT uq_loyalty_retention_legal_holds_legacy_key UNIQUE (tenant_id, module_name, manifest_digest, evidence_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_holds_tenant_manifest ON loyalty.retention_legal_holds (tenant_id, module_name, manifest_digest, created_at);
CREATE INDEX IF NOT EXISTS idx_retention_holds_tenant ON loyalty.retention_legal_holds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_holds_created_at ON loyalty.retention_legal_holds (created_at);

CREATE TABLE IF NOT EXISTS loyalty.retention_dry_run_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  plan_id text NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  command_digest char(64) NOT NULL CHECK (command_digest ~ '^[0-9a-f]{64}$'),
  cutoff timestamptz NOT NULL,
  legal_hold_mode text NOT NULL CHECK (legal_hold_mode IN('NONE','RETAIN_WHOLE_BATCH')),
  legal_hold_evidence_id text NOT NULL DEFAULT '',
  selector_counts_json jsonb NOT NULL CHECK (jsonb_typeof(selector_counts_json)='array'),
  total_matching_rows bigint NOT NULL CHECK (total_matching_rows>=0),
  status text NOT NULL CHECK (status='DRY_RUN_ONLY_DESTRUCTIVE_EXECUTION_DISABLED'),
  execution_enabled boolean NOT NULL DEFAULT false CHECK (execution_enabled=false),
  receipt_digest char(64) NOT NULL CHECK (receipt_digest ~ '^[0-9a-f]{64}$'),
  planned_at timestamptz NOT NULL,
  CONSTRAINT uq_loyalty_retention_dry_run_receipts_receipt_digest_tenant_id UNIQUE (tenant_id, receipt_digest),
  CONSTRAINT uq_loyalty_retention_dry_run_receipts_legacy_key UNIQUE (tenant_id, plan_id),
  CHECK((legal_hold_mode='NONE' AND legal_hold_evidence_id='') OR (legal_hold_mode='RETAIN_WHOLE_BATCH' AND legal_hold_evidence_id<>'')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_receipts_tenant_manifest ON loyalty.retention_dry_run_receipts (tenant_id, module_name, manifest_digest, planned_at, plan_id);
CREATE INDEX IF NOT EXISTS idx_retention_receipts_tenant ON loyalty.retention_dry_run_receipts (tenant_id);
