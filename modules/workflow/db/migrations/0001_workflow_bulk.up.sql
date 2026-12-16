-- Pilot OSS DDL for workflow: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS workflow;

CREATE TABLE IF NOT EXISTS workflow.definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  workflow_key varchar(140) NOT NULL,
  name varchar(220) NOT NULL,
  description text,
  status varchar(32) NOT NULL DEFAULT 'active',
  active_version_id varchar(36),
  created_by varchar(80) NOT NULL,
  updated_by varchar(80) NOT NULL,
  metadata_json jsonb,
  CONSTRAINT uq_workflow_definitions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_definitions_tenant_id_workflow_key UNIQUE (tenant_id, workflow_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_definitions_tenant_status ON workflow.definitions (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_workflow_definitions_active_version_fk ON workflow.definitions (active_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_definitions_tenant_created ON workflow.definitions (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_definitions_created_cursor ON workflow.definitions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_definitions_updated_cursor ON workflow.definitions (updated_at, id);

CREATE TABLE IF NOT EXISTS workflow.versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  definition_id varchar(36) NOT NULL,
  version integer NOT NULL,
  revision integer NOT NULL DEFAULT 1,
  status varchar(32) NOT NULL DEFAULT 'draft',
  bpmn_xml text NOT NULL,
  compiled_spec jsonb NOT NULL DEFAULT '{}'::jsonb,
  validation_report jsonb NOT NULL DEFAULT '[]'::jsonb,
  checksum varchar(64) NOT NULL DEFAULT '',
  change_note text,
  published_by varchar(80),
  published_at timestamptz,
  created_by varchar(80) NOT NULL,
  updated_by varchar(80) NOT NULL,
  CONSTRAINT uq_workflow_versions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_versions_definition_id_tenant_id_version UNIQUE (tenant_id, definition_id, version),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_workflow_versions_draft ON workflow.versions (tenant_id, definition_id) WHERE status = 'draft';
CREATE INDEX IF NOT EXISTS idx_workflow_versions_definition ON workflow.versions (tenant_id, definition_id, version);
CREATE INDEX IF NOT EXISTS idx_workflow_versions_definition_fk ON workflow.versions (definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_versions_tenant_created ON workflow.versions (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_versions_created_cursor ON workflow.versions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_versions_updated_cursor ON workflow.versions (updated_at, id);

CREATE TABLE IF NOT EXISTS workflow.instances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  definition_id varchar(36) NOT NULL,
  version_id varchar(36) NOT NULL,
  business_key varchar(180) NOT NULL,
  subject_module varchar(80) NOT NULL,
  subject_resource varchar(120) NOT NULL,
  subject_id varchar(120) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'running',
  variables jsonb NOT NULL DEFAULT '{}'::jsonb,
  result jsonb NOT NULL DEFAULT '{}'::jsonb,
  started_by varchar(80) NOT NULL,
  idempotency_key varchar(180) NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  started_at timestamptz NOT NULL DEFAULT NOW(),
  completed_at timestamptz,
  cancelled_at timestamptz,
  subject_version varchar(120) NOT NULL DEFAULT '',
  approval_input_digest varchar(128) NOT NULL DEFAULT '',
  fencing_token bigint NOT NULL DEFAULT 1 CHECK (fencing_token > 0),
  last_event_sequence bigint NOT NULL DEFAULT 0 CHECK (last_event_sequence >= 0),
  last_checkpoint_sequence bigint NOT NULL DEFAULT 0 CHECK (last_checkpoint_sequence >= 0),
  cancellation_reason varchar(120),
  compensation_status varchar(24),
  compensation_ref varchar(240),
  CONSTRAINT uq_workflow_instances_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_instances_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_workflow_instances_business_key_definition_id_tenant_id UNIQUE (tenant_id, definition_id, business_key),
  CHECK (last_checkpoint_sequence <= last_event_sequence),
  CHECK (compensation_status IS NULL OR compensation_status IN ('pending', 'running', 'completed', 'failed', 'reconciliation_required')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_subject ON workflow.instances (tenant_id, subject_module, subject_resource, subject_id);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_status ON workflow.instances (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_definition_fk ON workflow.instances (definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_version_fk ON workflow.instances (version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_tenant_created ON workflow.instances (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_created_cursor ON workflow.instances (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_updated_cursor ON workflow.instances (updated_at, id);

CREATE TABLE IF NOT EXISTS workflow.tokens (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  parent_token_id varchar(36),
  node_id varchar(180) NOT NULL,
  state varchar(32) NOT NULL,
  scope_key varchar(180) NOT NULL DEFAULT '',
  iteration integer NOT NULL DEFAULT 0,
  expected_tokens integer NOT NULL DEFAULT 0,
  CONSTRAINT uq_workflow_tokens_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_tokens_active ON workflow.tokens (tenant_id, instance_id, state);
CREATE INDEX IF NOT EXISTS idx_workflow_tokens_instance_fk ON workflow.tokens (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_tokens_tenant_created ON workflow.tokens (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_tokens_created_cursor ON workflow.tokens (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_tokens_updated_cursor ON workflow.tokens (updated_at, id);

CREATE TABLE IF NOT EXISTS workflow.tasks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  token_id varchar(36) NOT NULL,
  node_id varchar(180) NOT NULL,
  name varchar(240) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'ready',
  assignment_mode varchar(32) NOT NULL DEFAULT 'candidate',
  assignee_user_id varchar(80),
  claimed_by varchar(80),
  claimed_at timestamptz,
  due_at timestamptz,
  escalation_at timestamptz,
  priority integer NOT NULL DEFAULT 50,
  approval_policy jsonb NOT NULL DEFAULT '{}'::jsonb,
  form_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
  output_data jsonb NOT NULL DEFAULT '{}'::jsonb,
  revision bigint NOT NULL DEFAULT 1,
  completed_at timestamptz,
  CONSTRAINT uq_workflow_tasks_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_tasks_node_id_tenant_id_token_id UNIQUE (tenant_id, token_id, node_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_tasks_inbox ON workflow.tasks (tenant_id, status, assignee_user_id, due_at);
CREATE INDEX IF NOT EXISTS idx_workflow_tasks_instance_fk ON workflow.tasks (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_tasks_token_fk ON workflow.tasks (token_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_tasks_tenant_created ON workflow.tasks (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_tasks_created_cursor ON workflow.tasks (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_tasks_updated_cursor ON workflow.tasks (updated_at, id);

CREATE TABLE IF NOT EXISTS workflow.task_candidates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  task_id varchar(36) NOT NULL,
  candidate_type varchar(32) NOT NULL,
  candidate_key varchar(240) NOT NULL,
  resolved_user_id varchar(80),
  selector_version integer,
  resolver_provider varchar(80),
  resolver_contract_version integer,
  resolution_evidence jsonb NOT NULL DEFAULT '{}'::jsonb,
  resolution_hash varchar(128),
  resolved_at timestamptz,
  CONSTRAINT uq_workflow_task_candidates_candidate_key_candidate_type_task_id_tenant_id UNIQUE (tenant_id, task_id, candidate_type, candidate_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_candidates_lookup ON workflow.task_candidates (tenant_id, candidate_type, candidate_key, task_id);
CREATE INDEX IF NOT EXISTS idx_workflow_candidates_task_fk ON workflow.task_candidates (task_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_candidates_tenant_created ON workflow.task_candidates (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_candidates_created_cursor ON workflow.task_candidates (created_at, id);

CREATE TABLE IF NOT EXISTS workflow.votes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  task_id varchar(36) NOT NULL,
  actor_user_id varchar(80) NOT NULL,
  outcome varchar(80) NOT NULL,
  comment text,
  form_data jsonb NOT NULL DEFAULT '{}'::jsonb,
  json jsonb NOT NULL DEFAULT '{}'::jsonb,
  idempotency_key varchar(180) NOT NULL,
  CONSTRAINT uq_workflow_votes_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_workflow_votes_actor_user_id_task_id_tenant_id UNIQUE (tenant_id, task_id, actor_user_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_votes_instance_fk ON workflow.votes (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_votes_task_fk ON workflow.votes (task_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_votes_tenant_created ON workflow.votes (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_votes_created_cursor ON workflow.votes (created_at, id);

CREATE TABLE IF NOT EXISTS workflow.jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  token_id varchar(36),
  node_id varchar(180) NOT NULL,
  job_type varchar(40) NOT NULL,
  connector_key varchar(140),
  status varchar(32) NOT NULL DEFAULT 'queued',
  payload jsonb NOT NULL DEFAULT '{}'::jsonb,
  result jsonb NOT NULL DEFAULT '{}'::jsonb,
  attempt integer NOT NULL DEFAULT 0,
  max_attempts integer NOT NULL DEFAULT 5,
  available_at timestamptz NOT NULL DEFAULT NOW(),
  lease_owner varchar(120),
  lease_until timestamptz,
  last_error text,
  idempotency_key varchar(180) NOT NULL,
  completed_at timestamptz,
  CONSTRAINT uq_workflow_jobs_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_jobs_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_jobs_claim ON workflow.jobs (status, available_at, lease_until);
CREATE INDEX IF NOT EXISTS idx_workflow_jobs_instance_fk ON workflow.jobs (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_jobs_tenant_created ON workflow.jobs (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_jobs_created_cursor ON workflow.jobs (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_jobs_updated_cursor ON workflow.jobs (updated_at, id);

CREATE TABLE IF NOT EXISTS workflow.subscriptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36),
  token_id varchar(36),
  subscription_type varchar(32) NOT NULL,
  event_type varchar(180),
  correlation_key varchar(240),
  due_at timestamptz,
  status varchar(32) NOT NULL DEFAULT 'waiting',
  consumed_at timestamptz,
  CONSTRAINT uq_workflow_subscriptions_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_subscriptions_event ON workflow.subscriptions (tenant_id, status, event_type, correlation_key);
CREATE INDEX IF NOT EXISTS idx_workflow_subscriptions_timer ON workflow.subscriptions (status, due_at) WHERE subscription_type = 'timer';
CREATE INDEX IF NOT EXISTS idx_workflow_subscriptions_instance_fk ON workflow.subscriptions (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_subscriptions_tenant_created ON workflow.subscriptions (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_subscriptions_created_cursor ON workflow.subscriptions (created_at, id);

CREATE TABLE IF NOT EXISTS workflow.delegations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  delegator_user_id varchar(80) NOT NULL,
  delegatee_user_id varchar(80) NOT NULL,
  workflow_key varchar(140),
  starts_at timestamptz NOT NULL,
  ends_at timestamptz NOT NULL,
  reason text,
  status varchar(32) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL,
  CONSTRAINT uq_workflow_delegations_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (ends_at > starts_at),
  CHECK (delegator_user_id <> delegatee_user_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_delegations_active ON workflow.delegations (tenant_id, delegator_user_id, starts_at, ends_at) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_workflow_delegations_tenant_created ON workflow.delegations (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_delegations_created_cursor ON workflow.delegations (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_delegations_updated_cursor ON workflow.delegations (updated_at, id);

CREATE TABLE IF NOT EXISTS workflow.connectors (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  connector_key varchar(140) NOT NULL,
  connector_type varchar(40) NOT NULL,
  name varchar(220) NOT NULL,
  config jsonb NOT NULL DEFAULT '{}'::jsonb,
  secret_ref varchar(240),
  enabled boolean NOT NULL DEFAULT true,
  created_by varchar(80) NOT NULL,
  updated_by varchar(80) NOT NULL,
  CONSTRAINT uq_workflow_connectors_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_connectors_connector_key_tenant_id UNIQUE (tenant_id, connector_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_connectors_tenant_created ON workflow.connectors (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_connectors_created_cursor ON workflow.connectors (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_connectors_updated_cursor ON workflow.connectors (updated_at, id);

CREATE TABLE IF NOT EXISTS workflow.history (
  id uuid PRIMARY KEY,
  sequence_id bigserial,
  event_id varchar(36) NOT NULL,
  tenant_id uuid NOT NULL,
  instance_id varchar(36),
  task_id varchar(36),
  event_type varchar(180) NOT NULL,
  actor_user_id varchar(80),
  data jsonb NOT NULL DEFAULT '{}'::jsonb,
  occurred_at timestamptz NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_workflow_history_event_id_tenant_id UNIQUE (tenant_id, event_id),
  CONSTRAINT uq_workflow_history_legacy_key UNIQUE (sequence_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_history_instance ON workflow.history (tenant_id, instance_id, sequence_id);
CREATE INDEX IF NOT EXISTS idx_workflow_history_tenant_sequence ON workflow.history (tenant_id, sequence_id);

CREATE TABLE IF NOT EXISTS workflow.approval_policy_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  workflow_version_id varchar(36) NOT NULL,
  node_id varchar(180) NOT NULL,
  round_mode varchar(24) NOT NULL,
  aggregation_mode varchar(24) NOT NULL,
  quorum integer,
  percentage numeric(7,4),
  required_weight numeric(20,6),
  reject_mode varchar(24) NOT NULL,
  reject_threshold integer,
  allow_self_approval boolean NOT NULL DEFAULT FALSE,
  require_comment boolean NOT NULL DEFAULT FALSE,
  require_evidence boolean NOT NULL DEFAULT FALSE,
  exclude_prior_approvers boolean NOT NULL DEFAULT FALSE,
  subject_change_policy varchar(24) NOT NULL DEFAULT 'restart',
  policy_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  checksum varchar(64) NOT NULL,
  published_at timestamptz NOT NULL,
  CONSTRAINT uq_workflow_approval_policy_versions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_approval_policy_versions_node_id_tenant_id_workflow_version_id UNIQUE (tenant_id, workflow_version_id, node_id),
  CHECK (round_mode IN ('sequential', 'parallel', 'mixed')),
  CHECK (aggregation_mode IN ('any', 'all', 'quorum', 'percentage', 'weighted')),
  CHECK (reject_mode IN ('immediate', 'threshold', 'after_all')),
  CHECK (subject_change_policy IN ('restart', 'reapprove', 'block')),
  CHECK (quorum IS NULL OR quorum > 0),
  CHECK (percentage IS NULL OR (percentage > 0 AND percentage <= 100)),
  CHECK (required_weight IS NULL OR required_weight > 0),
  CHECK (reject_threshold IS NULL OR reject_threshold > 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_policy_version_fk ON workflow.approval_policy_versions (workflow_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_policy_version_tenant_created ON workflow.approval_policy_versions (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_policy_version_created_cursor ON workflow.approval_policy_versions (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.approval_rounds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  task_id varchar(36),
  policy_version_id varchar(36) NOT NULL,
  round_key varchar(180) NOT NULL,
  round_number integer NOT NULL,
  status varchar(32) NOT NULL,
  subject_version varchar(120) NOT NULL,
  approval_input_digest varchar(128) NOT NULL,
  opened_at timestamptz NOT NULL,
  decided_at timestamptz,
  CONSTRAINT uq_workflow_approval_rounds_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_approval_rounds_instance_id_round_number_tenant_id UNIQUE (tenant_id, instance_id, round_number),
  CHECK (round_number > 0),
  CHECK (status IN ('opening', 'open', 'assignment_blocked', 'decided', 'stale', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_rounds_open ON workflow.approval_rounds (tenant_id, status, opened_at);
CREATE INDEX IF NOT EXISTS idx_workflow_round_instance_fk ON workflow.approval_rounds (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_round_task_fk ON workflow.approval_rounds (task_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_round_policy_fk ON workflow.approval_rounds (policy_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_round_tenant_created ON workflow.approval_rounds (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_round_tenant_updated ON workflow.approval_rounds (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_round_created_cursor ON workflow.approval_rounds (created_at, tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_workflow_round_updated_cursor ON workflow.approval_rounds (updated_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.assignment_resolutions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  round_id varchar(36) NOT NULL,
  selector_key varchar(120) NOT NULL,
  selector_version integer NOT NULL,
  provider_module varchar(80) NOT NULL,
  provider_contract_version integer,
  effective_at timestamptz NOT NULL,
  status varchar(32) NOT NULL,
  request_hash varchar(64) NOT NULL,
  evidence_hash varchar(128),
  evidence_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  failure_code varchar(80),
  failure_message text,
  retryable boolean NOT NULL DEFAULT FALSE,
  attempt integer NOT NULL DEFAULT 1,
  resolved_at timestamptz,
  CONSTRAINT uq_workflow_assignment_resolutions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_assignment_resolutions_attempt_round_id_selector_key_tenant_id UNIQUE (tenant_id, round_id, selector_key, attempt),
  CHECK (selector_version > 0),
  CHECK (attempt > 0),
  CHECK (status IN ('pending', 'resolved', 'blocked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_resolution_round_fk ON workflow.assignment_resolutions (round_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_resolution_tenant_created ON workflow.assignment_resolutions (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_resolution_created_cursor ON workflow.assignment_resolutions (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.approval_eligibility (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  round_id varchar(36) NOT NULL,
  resolution_id varchar(36) NOT NULL,
  principal_id varchar(80) NOT NULL,
  weight numeric(20,6) NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'eligible',
  exclusion_code varchar(80),
  snapshot_hash varchar(128) NOT NULL,
  CONSTRAINT uq_workflow_approval_eligibility_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_approval_eligibility_principal_id_round_id_tenant_id UNIQUE (tenant_id, round_id, principal_id),
  CHECK (weight > 0),
  CHECK (status IN ('eligible', 'excluded', 'delegated', 'superseded')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_eligibility_inbox ON workflow.approval_eligibility (tenant_id, principal_id, status, round_id);
CREATE INDEX IF NOT EXISTS idx_workflow_eligibility_round_fk ON workflow.approval_eligibility (round_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_eligibility_resolution_fk ON workflow.approval_eligibility (resolution_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_eligibility_tenant_created ON workflow.approval_eligibility (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_eligibility_created_cursor ON workflow.approval_eligibility (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.approval_votes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  round_id varchar(36) NOT NULL,
  eligibility_id varchar(36) NOT NULL,
  actor_principal_id varchar(80) NOT NULL,
  on_behalf_of_principal_id varchar(80),
  outcome varchar(24) NOT NULL,
  weight numeric(20,6) NOT NULL,
  comment text,
  evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb,
  form_data jsonb NOT NULL DEFAULT '{}'::jsonb,
  idempotency_key varchar(180) NOT NULL,
  supersedes_vote_id varchar(36),
  is_current boolean NOT NULL DEFAULT TRUE,
  CONSTRAINT uq_workflow_approval_votes_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_approval_votes_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK (outcome IN ('approve', 'reject', 'abstain', 'request_changes')),
  CHECK (weight > 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_workflow_active_approval_vote ON workflow.approval_votes (tenant_id, round_id, eligibility_id) WHERE is_current;
CREATE INDEX IF NOT EXISTS idx_workflow_approval_vote_round_fk ON workflow.approval_votes (round_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_vote_eligibility_fk ON workflow.approval_votes (eligibility_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_vote_supersedes_fk ON workflow.approval_votes (supersedes_vote_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_vote_tenant_created ON workflow.approval_votes (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_vote_created_cursor ON workflow.approval_votes (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.approval_aggregations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  round_id varchar(36) NOT NULL,
  sequence integer NOT NULL,
  eligible_count integer NOT NULL,
  approve_count integer NOT NULL,
  reject_count integer NOT NULL,
  abstain_count integer NOT NULL,
  approve_weight numeric(20,6) NOT NULL,
  reject_weight numeric(20,6) NOT NULL,
  result varchar(24) NOT NULL,
  input_hash varchar(128) NOT NULL,
  calculated_at timestamptz NOT NULL,
  CONSTRAINT uq_workflow_approval_aggregations_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_approval_aggregations_round_id_sequence_tenant_id UNIQUE (tenant_id, round_id, sequence),
  CHECK (sequence > 0),
  CHECK (eligible_count >= 0 AND approve_count >= 0 AND reject_count >= 0 AND abstain_count >= 0),
  CHECK (result IN ('pending', 'approved', 'rejected', 'changes_requested')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_aggregation_round_fk ON workflow.approval_aggregations (round_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_aggregation_tenant_created ON workflow.approval_aggregations (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_aggregation_created_cursor ON workflow.approval_aggregations (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.approval_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  round_id varchar(36) NOT NULL,
  aggregation_id varchar(36) NOT NULL,
  outcome varchar(24) NOT NULL,
  subject_version varchar(120) NOT NULL,
  approval_input_digest varchar(128) NOT NULL,
  evidence_hash varchar(128) NOT NULL,
  supersedes_decision_id varchar(36),
  is_current boolean NOT NULL DEFAULT TRUE,
  decided_at timestamptz NOT NULL,
  CONSTRAINT uq_workflow_approval_decisions_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (outcome IN ('approved', 'rejected', 'changes_requested', 'cancelled', 'stale')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_workflow_active_approval_decision ON workflow.approval_decisions (tenant_id, instance_id) WHERE is_current;
CREATE INDEX IF NOT EXISTS idx_workflow_decision_instance_fk ON workflow.approval_decisions (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_decision_round_fk ON workflow.approval_decisions (round_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_decision_aggregation_fk ON workflow.approval_decisions (aggregation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_decision_supersedes_fk ON workflow.approval_decisions (supersedes_decision_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_decision_tenant_created ON workflow.approval_decisions (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_decision_created_cursor ON workflow.approval_decisions (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.approval_incidents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  round_id varchar(36),
  task_id varchar(36),
  incident_type varchar(48) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'open',
  error_code varchar(80) NOT NULL,
  message text NOT NULL,
  retryable boolean NOT NULL DEFAULT FALSE,
  assigned_role_key varchar(120),
  resolution_action varchar(80),
  resolution_reason text,
  resolved_by varchar(80),
  opened_at timestamptz NOT NULL,
  resolved_at timestamptz,
  CONSTRAINT uq_workflow_approval_incidents_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (status IN ('open', 'retrying', 'resolved', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_incidents_open ON workflow.approval_incidents (tenant_id, status, assigned_role_key, opened_at);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_incident_instance_fk ON workflow.approval_incidents (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_incident_round_fk ON workflow.approval_incidents (round_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_incident_task_fk ON workflow.approval_incidents (task_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_incident_tenant_created ON workflow.approval_incidents (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_incident_tenant_updated ON workflow.approval_incidents (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_incident_created_cursor ON workflow.approval_incidents (created_at, tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_workflow_approval_incident_updated_cursor ON workflow.approval_incidents (updated_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.instance_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  sequence bigint NOT NULL CHECK (sequence > 0),
  event_name varchar(180) NOT NULL CHECK (event_name LIKE 'workflow.%'),
  schema_version integer NOT NULL CHECK (schema_version > 0),
  aggregate_version bigint NOT NULL CHECK (aggregate_version > 0),
  correlation_id uuid NOT NULL,
  causation_id uuid NOT NULL,
  actor_ref varchar(240) NOT NULL,
  payload_json jsonb NOT NULL,
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_workflow_instance_events_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_instance_events_instance_id_sequence_tenant_id UNIQUE (tenant_id, instance_id, sequence),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_instance_events_fk ON workflow.instance_events (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_instance_events_cursor ON workflow.instance_events (tenant_id, instance_id, sequence);
CREATE INDEX IF NOT EXISTS idx_workflow_instance_events_correlation ON workflow.instance_events (tenant_id, correlation_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_instance_events_created_cursor ON workflow.instance_events (occurred_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.instance_checkpoints (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  event_sequence bigint NOT NULL CHECK (event_sequence > 0),
  instance_revision bigint NOT NULL CHECK (instance_revision > 0),
  fencing_token bigint NOT NULL CHECK (fencing_token > 0),
  state_json jsonb NOT NULL,
  state_digest varchar(128) NOT NULL,
  CONSTRAINT uq_workflow_instance_checkpoints_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_instance_checkpoints_event_sequence_instance_id_tenant_id UNIQUE (tenant_id, instance_id, event_sequence),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_instance_checkpoints_fk ON workflow.instance_checkpoints (instance_id, tenant_id, event_sequence);
CREATE INDEX IF NOT EXISTS idx_workflow_instance_checkpoints_latest ON workflow.instance_checkpoints (tenant_id, instance_id, event_sequence);
CREATE INDEX IF NOT EXISTS idx_workflow_instance_checkpoints_created_cursor ON workflow.instance_checkpoints (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.activity_attempts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  activity_id uuid NOT NULL,
  activation_number integer NOT NULL CHECK (activation_number > 0),
  attempt_number integer NOT NULL CHECK (attempt_number > 0),
  fencing_token bigint NOT NULL CHECK (fencing_token > 0),
  status varchar(24) NOT NULL CHECK (status IN ('started', 'succeeded', 'failed', 'cancelled')),
  input_digest varchar(128) NOT NULL,
  result_digest varchar(128),
  error_code varchar(120),
  error_message text,
  recorded_at timestamptz NOT NULL,
  CONSTRAINT uq_workflow_activity_attempts_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_activity_attempts_activation_number_activity_id_attempt_number_instance_id_status_tenant_id UNIQUE (tenant_id, instance_id, activity_id, activation_number, attempt_number, status),
  CHECK (status <> 'succeeded' OR result_digest IS NOT NULL),
  CHECK (status <> 'failed' OR error_code IS NOT NULL),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_activity_attempts_fk ON workflow.activity_attempts (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_activity_attempts_recovery ON workflow.activity_attempts (tenant_id, instance_id, activity_id, activation_number, attempt_number);
CREATE INDEX IF NOT EXISTS idx_workflow_activity_attempts_created_cursor ON workflow.activity_attempts (recorded_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.timer_attempts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id varchar(36) NOT NULL,
  subscription_id uuid NOT NULL,
  firing_id uuid NOT NULL,
  attempt_number integer NOT NULL CHECK (attempt_number > 0),
  fencing_token bigint NOT NULL CHECK (fencing_token > 0),
  scheduled_for timestamptz NOT NULL,
  fired_at timestamptz NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('started', 'succeeded', 'failed', 'cancelled')),
  error_code varchar(120),
  CONSTRAINT uq_workflow_timer_attempts_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_timer_attempts_attempt_number_firing_id_status_tenant_id UNIQUE (tenant_id, firing_id, attempt_number, status),
  CHECK (fired_at >= scheduled_for),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_timer_attempts_fk ON workflow.timer_attempts (instance_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_timer_attempts_recovery ON workflow.timer_attempts (tenant_id, instance_id, subscription_id, scheduled_for, attempt_number);
CREATE INDEX IF NOT EXISTS idx_workflow_timer_attempts_created_cursor ON workflow.timer_attempts (fired_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS workflow.tenant_policy_provisioning_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  provisioning_run_id uuid NOT NULL,
  source_revision varchar(200) NOT NULL,
  input_digest char(64) NOT NULL,
  status varchar(32) NOT NULL CHECK (status = 'completed'),
  result_digest char(64) NOT NULL,
  result_version bigint NOT NULL CHECK (result_version > 0),
  resource_refs_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  actor_ref varchar(240) NOT NULL CHECK (btrim(actor_ref) <> ''),
  CONSTRAINT uq_workflow_tenant_policy_provisioning_receipts_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_workflow_tenant_policy_provisioning_receipts_source_revision_tenant_id UNIQUE (tenant_id, source_revision),
  CONSTRAINT uq_workflow_tenant_policy_provisioning_receipts_result_version_tenant_id UNIQUE (tenant_id, result_version),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (substring(command_id::text from 15 for 1) = '7'),
  CHECK (substring(provisioning_run_id::text from 15 for 1) = '7'),
  CHECK (input_digest ~ '^[0-9a-f]{64}$'),
  CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  CHECK (jsonb_typeof(resource_refs_json) = 'object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_policy_receipts_tenant ON workflow.tenant_policy_provisioning_receipts (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_workflow_policy_receipts_created_cursor ON workflow.tenant_policy_provisioning_receipts (created_at, id);

CREATE TABLE IF NOT EXISTS workflow.onboarding_flow_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  owner_module varchar(80) NOT NULL,
  flow_key varchar(80) NOT NULL,
  version varchar(80) NOT NULL,
  title varchar(220) NOT NULL,
  manifest jsonb NOT NULL,
  checksum varchar(64) NOT NULL,
  status varchar(24) NOT NULL,
  created_by varchar(80) NOT NULL,
  activated_at timestamptz NOT NULL,
  CONSTRAINT uq_workflow_onboarding_flow_versions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_onboarding_flow_versions_flow_key_owner_module_tenant_id_version UNIQUE (tenant_id, owner_module, flow_key, version),
  CONSTRAINT uq_workflow_onboarding_flow_versions_checksum_flow_key_owner_module_tenant_id UNIQUE (tenant_id, owner_module, flow_key, checksum),
  CHECK (status IN ('active', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_workflow_onboarding_active_flow ON workflow.onboarding_flow_versions (tenant_id, owner_module, flow_key) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_flow_created ON workflow.onboarding_flow_versions (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_flow_created_cursor ON workflow.onboarding_flow_versions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_flow_activated ON workflow.onboarding_flow_versions (tenant_id, activated_at, id);

CREATE TABLE IF NOT EXISTS workflow.onboarding_journeys (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  flow_version_id varchar(36) NOT NULL,
  owner_module varchar(80) NOT NULL,
  flow_key varchar(80) NOT NULL,
  subject_module varchar(80) NOT NULL,
  subject_resource varchar(120) NOT NULL,
  subject_id varchar(120) NOT NULL,
  subject_version varchar(120) NOT NULL,
  occurrence_key varchar(120) NOT NULL,
  status varchar(32) NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  started_by varchar(80) NOT NULL,
  idempotency_key varchar(180) NOT NULL,
  completed_at timestamptz,
  CONSTRAINT uq_workflow_onboarding_journeys_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_onboarding_journeys_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_workflow_onboarding_journeys_flow_key_occurrence_key_owner_module_subject_id_subject_module_subject_resource_tenant_id UNIQUE (tenant_id, owner_module, flow_key, subject_module, subject_resource, subject_id, occurrence_key),
  CHECK (status IN ('running', 'completed', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_journey_subject ON workflow.onboarding_journeys (tenant_id, subject_module, subject_resource, subject_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_journey_flow_version ON workflow.onboarding_journeys (flow_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_journey_created ON workflow.onboarding_journeys (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_journey_created_cursor ON workflow.onboarding_journeys (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_journey_updated ON workflow.onboarding_journeys (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_journey_updated_cursor ON workflow.onboarding_journeys (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_journey_completed ON workflow.onboarding_journeys (tenant_id, completed_at, id);

CREATE TABLE IF NOT EXISTS workflow.onboarding_step_states (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  journey_id varchar(36) NOT NULL,
  step_key varchar(80) NOT NULL,
  status varchar(32) NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  actor_id varchar(80) NOT NULL DEFAULT '',
  evidence_ref varchar(240) NOT NULL DEFAULT '',
  evidence_digest varchar(128) NOT NULL DEFAULT '',
  invalidated_reason varchar(240) NOT NULL DEFAULT '',
  started_at timestamptz,
  completed_at timestamptz,
  payload jsonb NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT uq_workflow_onboarding_step_states_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_workflow_onboarding_step_states_journey_id_step_key_tenant_id UNIQUE (tenant_id, journey_id, step_key),
  CHECK (status IN ('locked', 'available', 'in_progress', 'waiting_approval', 'needs_changes', 'completed', 'skipped', 'rejected', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_step_journey ON workflow.onboarding_step_states (journey_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_step_updated ON workflow.onboarding_step_states (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_step_updated_cursor ON workflow.onboarding_step_states (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_step_created ON workflow.onboarding_step_states (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_step_created_cursor ON workflow.onboarding_step_states (created_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_step_started ON workflow.onboarding_step_states (tenant_id, started_at, id);
CREATE INDEX IF NOT EXISTS idx_workflow_onboarding_step_completed ON workflow.onboarding_step_states (tenant_id, completed_at, id);
