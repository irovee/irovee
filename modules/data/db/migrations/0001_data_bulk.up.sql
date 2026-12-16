-- Pilot OSS DDL for data: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS data;

CREATE TABLE IF NOT EXISTS data.object_definitions (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  object_key varchar(120) NOT NULL,
  display_name varchar(200) NOT NULL,
  storage_strategy varchar(24) NOT NULL,
  current_version integer NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'draft',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_data_object_tenant_app_key UNIQUE (tenant_id, app_id, object_key),
  CHECK (storage_strategy IN ('MODULE','DOCUMENT','EXTERNAL','VIRTUAL','RELATIONAL')),
  CHECK (status IN ('draft','published','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_object_definitions_tenant_created_updated ON data.object_definitions (tenant_id, created_at, updated_at);
CREATE INDEX IF NOT EXISTS idx_data_object_definitions_created ON data.object_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_data_object_definitions_updated ON data.object_definitions (updated_at);

CREATE TABLE IF NOT EXISTS data.object_versions (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  object_definition_id varchar(36) NOT NULL,
  definition_version integer NOT NULL,
  definition_json jsonb NOT NULL,
  definition_digest varchar(64) NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'draft',
  published_at timestamptz,
  CONSTRAINT uq_data_object_version UNIQUE (tenant_id, object_definition_id, definition_version),
  CHECK (state IN ('draft','published','superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_object_versions_definition_created ON data.object_versions (object_definition_id, tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_object_versions_tenant ON data.object_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_data_object_versions_created ON data.object_versions (created_at);

CREATE TABLE IF NOT EXISTS data.records (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  object_key varchar(120) NOT NULL,
  definition_version integer NOT NULL,
  values_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_by varchar(160) NOT NULL,
  updated_by varchar(160) NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 1,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_records_scope ON data.records (tenant_id, app_id, object_key, id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_data_records_values ON data.records (values_json) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_data_records_tenant_created_updated_deleted ON data.records (tenant_id, created_at, updated_at, deleted_at);
CREATE INDEX IF NOT EXISTS idx_data_records_created ON data.records (created_at);
CREATE INDEX IF NOT EXISTS idx_data_records_updated ON data.records (updated_at);
CREATE INDEX IF NOT EXISTS idx_data_records_deleted ON data.records (deleted_at);
CREATE INDEX IF NOT EXISTS idx_data_records_environment ON data.records (tenant_id, app_id, environment_key, updated_at);

CREATE TABLE IF NOT EXISTS data.record_links (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  relationship_key varchar(120) NOT NULL,
  source_object_key varchar(120) NOT NULL,
  source_record_id varchar(36) NOT NULL,
  target_object_key varchar(120) NOT NULL,
  target_record_id varchar(36) NOT NULL,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  CONSTRAINT uq_data_record_link UNIQUE (tenant_id, app_id, environment_key, relationship_key, source_record_id, target_record_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_record_links_target ON data.record_links (tenant_id, app_id, target_object_key, target_record_id);
CREATE INDEX IF NOT EXISTS idx_data_record_links_tenant_created ON data.record_links (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_record_links_created ON data.record_links (created_at);

CREATE TABLE IF NOT EXISTS data.automation_definitions (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  automation_key varchar(120) NOT NULL,
  trigger_object_key varchar(120) NOT NULL,
  trigger_event varchar(32) NOT NULL,
  priority integer NOT NULL DEFAULT 100,
  condition_json jsonb NOT NULL,
  actions_json jsonb NOT NULL,
  enabled boolean NOT NULL DEFAULT false,
  version bigint NOT NULL DEFAULT 1,
  current_version integer NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'draft',
  CONSTRAINT uq_data_automation_key UNIQUE (tenant_id, app_id, automation_key),
  CHECK (trigger_event IN ('before_create','after_create','before_update','after_update','before_delete','after_delete')),
  CHECK (status IN ('draft','published','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_automations_tenant_created_updated ON data.automation_definitions (tenant_id, created_at, updated_at);
CREATE INDEX IF NOT EXISTS idx_data_automations_created ON data.automation_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_data_automations_updated ON data.automation_definitions (updated_at);

CREATE TABLE IF NOT EXISTS data.operations (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  operation_type varchar(80) NOT NULL,
  record_id varchar(36),
  state varchar(24) NOT NULL DEFAULT 'pending',
  request_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  result_json jsonb,
  error_code varchar(120),
  attempts integer NOT NULL DEFAULT 0,
  resource_type varchar(80),
  resource_id varchar(120),
  correlation_id varchar(120),
  idempotency_key varchar(160),
  progress integer NOT NULL DEFAULT 0,
  retryable boolean NOT NULL DEFAULT true,
  max_attempts integer NOT NULL DEFAULT 5,
  next_retry_at timestamptz,
  job_id varchar(120),
  retry_of varchar(36),
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  lease_owner varchar(160),
  lease_until timestamptz,
  heartbeat_at timestamptz,
  checkpoint_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  cancel_requested_at timestamptz,
  error_message varchar(1000),
  CHECK (state IN ('pending','running','succeeded','failed','cancelled')),
  CHECK (progress BETWEEN 0 AND 100),
  CHECK (attempts >= 0 AND max_attempts >= 1 AND attempts <= max_attempts),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_operations_work ON data.operations (state, created_at);
CREATE INDEX IF NOT EXISTS idx_data_operations_tenant_updated ON data.operations (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_data_operations_tenant ON data.operations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_data_operations_created ON data.operations (created_at);
CREATE INDEX IF NOT EXISTS idx_data_operations_updated ON data.operations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_data_operations_idempotency ON data.operations (tenant_id, app_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_data_operations_retry_work ON data.operations (state, next_retry_at, created_at) WHERE state IN ('pending','failed');
CREATE INDEX IF NOT EXISTS idx_data_operations_resource ON data.operations (tenant_id, app_id, resource_type, resource_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_operations_environment ON data.operations (tenant_id, app_id, environment_key, updated_at);
CREATE INDEX IF NOT EXISTS idx_data_operations_claim ON data.operations (state, next_retry_at, lease_until, created_at) WHERE state IN ('pending','running','failed');

CREATE TABLE IF NOT EXISTS data.rule_executions (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  automation_key varchar(120) NOT NULL,
  record_id varchar(36),
  matched boolean NOT NULL,
  mutation_count integer NOT NULL DEFAULT 0,
  outcome varchar(24) NOT NULL,
  error_code varchar(120),
  duration_ms integer NOT NULL DEFAULT 0,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_rule_executions_scope ON data.rule_executions (tenant_id, app_id, automation_key, created_at);
CREATE INDEX IF NOT EXISTS idx_data_rule_executions_created ON data.rule_executions (created_at);

CREATE TABLE IF NOT EXISTS data.automation_versions (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  automation_definition_id varchar(36) NOT NULL,
  automation_version integer NOT NULL,
  definition_json jsonb NOT NULL,
  definition_digest varchar(64) NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'draft',
  published_at timestamptz,
  CONSTRAINT uq_data_automation_version UNIQUE (tenant_id, automation_definition_id, automation_version),
  CHECK (state IN ('draft','published','superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_automation_versions_tenant ON data.automation_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_data_automation_versions_definition ON data.automation_versions (automation_definition_id);
CREATE INDEX IF NOT EXISTS idx_data_automation_versions_created ON data.automation_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_data_automation_versions_scope ON data.automation_versions (tenant_id, app_id, created_at);

CREATE TABLE IF NOT EXISTS data.portable_functions (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  function_key varchar(120) NOT NULL,
  current_version integer NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'draft',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_data_portable_function_key UNIQUE (tenant_id, app_id, function_key),
  CHECK (status IN ('draft','in_review','published','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_portable_functions_tenant ON data.portable_functions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_data_portable_functions_created ON data.portable_functions (created_at);
CREATE INDEX IF NOT EXISTS idx_data_portable_functions_updated ON data.portable_functions (updated_at);

CREATE TABLE IF NOT EXISTS data.portable_function_versions (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  portable_function_id varchar(36) NOT NULL,
  function_version integer NOT NULL,
  source_text text NOT NULL,
  canonical_ir_json jsonb NOT NULL,
  source_digest varchar(64) NOT NULL,
  compiler_version varchar(80) NOT NULL,
  wasm_artifact_ref varchar(500),
  state varchar(24) NOT NULL DEFAULT 'draft',
  reviewed_by varchar(160),
  reviewed_at timestamptz,
  published_at timestamptz,
  wasm_artifact_digest varchar(64),
  compiler_image_digest varchar(160),
  compile_state varchar(24) NOT NULL DEFAULT 'pending',
  compile_error_code varchar(120),
  compile_error_message varchar(1000),
  compiled_at timestamptz,
  CONSTRAINT uq_data_portable_function_version UNIQUE (tenant_id, portable_function_id, function_version),
  CHECK (state IN ('draft','in_review','approved','published','superseded','rejected')),
  CHECK (compile_state IN ('pending','queued','compiling','succeeded','failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_portable_function_versions_tenant ON data.portable_function_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_data_portable_function_versions_function ON data.portable_function_versions (portable_function_id);
CREATE INDEX IF NOT EXISTS idx_data_portable_function_versions_created ON data.portable_function_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_data_portable_function_compile_state ON data.portable_function_versions (tenant_id, compile_state, created_at);

CREATE TABLE IF NOT EXISTS data.provider_bindings (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  binding_key varchar(120) NOT NULL,
  integration_connection_id varchar(36) NOT NULL,
  operation_key varchar(160) NOT NULL,
  request_mapping_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  response_mapping_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  enabled boolean NOT NULL DEFAULT false,
  version bigint NOT NULL DEFAULT 1,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  CONSTRAINT uq_data_provider_binding_key UNIQUE (tenant_id, app_id, environment_key, binding_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_provider_bindings_tenant ON data.provider_bindings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_data_provider_bindings_created ON data.provider_bindings (created_at);
CREATE INDEX IF NOT EXISTS idx_data_provider_bindings_updated ON data.provider_bindings (updated_at);

CREATE TABLE IF NOT EXISTS data.relational_projections (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  object_key varchar(120) NOT NULL,
  definition_version integer NOT NULL,
  physical_table_name varchar(63) NOT NULL,
  column_mapping_json jsonb NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'planned',
  source_record_count bigint NOT NULL DEFAULT 0,
  projected_record_count bigint NOT NULL DEFAULT 0,
  source_digest varchar(64),
  projection_digest varchar(64),
  version bigint NOT NULL DEFAULT 1,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  CONSTRAINT uq_data_relational_projections_physical_table_name UNIQUE (physical_table_name),
  CONSTRAINT uq_data_relational_projection_object UNIQUE (tenant_id, app_id, environment_key, object_key, definition_version),
  CHECK (state IN ('planned','building','verifying','active','failed','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_relational_projections_tenant ON data.relational_projections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_data_relational_projections_created ON data.relational_projections (created_at);
CREATE INDEX IF NOT EXISTS idx_data_relational_projections_updated ON data.relational_projections (updated_at);

CREATE TABLE IF NOT EXISTS data.database_connections (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  provider varchar(24) NOT NULL DEFAULT 'POSTGRESQL',
  database_url varchar(1000) NOT NULL,
  username varchar(200) NOT NULL,
  credential_envelope text NOT NULL,
  tls_mode varchar(24) NOT NULL DEFAULT 'verify-full',
  status varchar(24) NOT NULL DEFAULT 'inactive',
  last_tested_at timestamptz,
  last_error_code varchar(120),
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_data_database_connection_name UNIQUE (tenant_id, name),
  CHECK (provider = 'POSTGRESQL'),
  CHECK (tls_mode = 'verify-full'),
  CHECK (status IN ('inactive','active','degraded','disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_database_connections_tenant ON data.database_connections (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_database_connections_created ON data.database_connections (created_at);
CREATE INDEX IF NOT EXISTS idx_data_database_connections_updated ON data.database_connections (updated_at);

CREATE TABLE IF NOT EXISTS data.database_bindings (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  connection_id varchar(36) NOT NULL,
  provider varchar(24) NOT NULL DEFAULT 'POSTGRESQL',
  schema_name varchar(63) NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'pending',
  active_schema_release_id varchar(36),
  version bigint NOT NULL DEFAULT 1,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  CONSTRAINT uq_data_database_binding_schema UNIQUE (tenant_id, connection_id, schema_name),
  CONSTRAINT uq_data_database_binding_app UNIQUE (tenant_id, app_id, environment_key),
  CHECK (provider = 'POSTGRESQL'),
  CHECK (state IN ('pending','ready','degraded','disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_database_bindings_tenant ON data.database_bindings (tenant_id, app_id);
CREATE INDEX IF NOT EXISTS idx_data_database_bindings_connection ON data.database_bindings (connection_id);
CREATE INDEX IF NOT EXISTS idx_data_database_bindings_created ON data.database_bindings (created_at);
CREATE INDEX IF NOT EXISTS idx_data_database_bindings_updated ON data.database_bindings (updated_at);
CREATE INDEX IF NOT EXISTS idx_data_bindings_environment ON data.database_bindings (tenant_id, app_id, environment_key);

CREATE TABLE IF NOT EXISTS data.schema_releases (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  binding_id varchar(36) NOT NULL,
  release_version bigint NOT NULL,
  definition_digest varchar(64) NOT NULL,
  migration_digest varchar(64) NOT NULL,
  plan_json jsonb NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'planned',
  error_code varchar(120),
  error_message varchar(1000),
  started_at timestamptz,
  completed_at timestamptz,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  CONSTRAINT uq_data_schema_release_version UNIQUE (tenant_id, binding_id, release_version),
  CHECK (state IN ('planned','applying','verifying','active','failed','superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_schema_releases_digest ON data.schema_releases (tenant_id, binding_id, migration_digest);
CREATE INDEX IF NOT EXISTS idx_data_schema_releases_scope ON data.schema_releases (tenant_id, app_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_schema_releases_binding ON data.schema_releases (binding_id);
CREATE INDEX IF NOT EXISTS idx_data_schema_releases_created ON data.schema_releases (created_at);

CREATE TABLE IF NOT EXISTS data.schema_steps (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  schema_release_id varchar(36) NOT NULL,
  sequence integer NOT NULL,
  operation varchar(80) NOT NULL,
  object_key varchar(120),
  sql_digest varchar(64) NOT NULL,
  reversible boolean NOT NULL DEFAULT true,
  state varchar(24) NOT NULL DEFAULT 'pending',
  error_code varchar(120),
  completed_at timestamptz,
  CONSTRAINT uq_data_schema_step_sequence UNIQUE (tenant_id, schema_release_id, sequence),
  CHECK (state IN ('pending','running','succeeded','failed','skipped')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_schema_steps_release ON data.schema_steps (schema_release_id, sequence);
CREATE INDEX IF NOT EXISTS idx_data_schema_steps_tenant ON data.schema_steps (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_schema_steps_created ON data.schema_steps (created_at);

CREATE TABLE IF NOT EXISTS data.schema_drift_observations (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  binding_id varchar(36) NOT NULL,
  expected_digest varchar(64) NOT NULL,
  observed_digest varchar(64) NOT NULL,
  classification varchar(24) NOT NULL,
  details_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  observed_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  CHECK (classification IN ('none','additive','conflicting','destructive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_schema_drift_scope ON data.schema_drift_observations (tenant_id, app_id, observed_at);
CREATE INDEX IF NOT EXISTS idx_data_schema_drift_binding ON data.schema_drift_observations (binding_id);
CREATE INDEX IF NOT EXISTS idx_data_schema_drift_observed ON data.schema_drift_observations (observed_at);

CREATE TABLE IF NOT EXISTS data.storage_cutovers (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  binding_id varchar(36) NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'planned',
  source_record_count bigint NOT NULL DEFAULT 0,
  target_record_count bigint NOT NULL DEFAULT 0,
  source_digest varchar(64),
  target_digest varchar(64),
  rollback_until timestamptz,
  environment_key varchar(40) NOT NULL DEFAULT 'production',
  definition_bundle_digest varchar(64),
  source_watermark bigint NOT NULL DEFAULT 0,
  replayed_watermark bigint NOT NULL DEFAULT 0,
  activated_at timestamptz,
  rolled_back_at timestamptz,
  error_code varchar(120),
  error_message varchar(1000),
  CHECK (state IN ('planned','provisioning','copying','verifying','cutting_over','active','rolled_back','failed')),
  CHECK (state IN ('planned','provisioning','copying','catching_up','verifying','verified','activating','active','rolling_back','rolled_back','failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_storage_cutovers_scope ON data.storage_cutovers (tenant_id, app_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_storage_cutovers_binding ON data.storage_cutovers (binding_id);
CREATE INDEX IF NOT EXISTS idx_data_storage_cutovers_created ON data.storage_cutovers (created_at);
CREATE INDEX IF NOT EXISTS idx_data_storage_cutovers_updated ON data.storage_cutovers (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_data_storage_cutover_open ON data.storage_cutovers (tenant_id, app_id, environment_key) WHERE state IN ('planned','provisioning','copying','catching_up','verifying','verified','activating','active','rolling_back');
CREATE INDEX IF NOT EXISTS idx_data_storage_cutover_environment ON data.storage_cutovers (tenant_id, app_id, environment_key, updated_at);

CREATE TABLE IF NOT EXISTS data.fixture_packs (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  pack_key varchar(120) NOT NULL,
  name varchar(200) NOT NULL,
  current_version integer NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'draft',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_data_fixture_pack_key UNIQUE (tenant_id, app_id, pack_key),
  CHECK (status IN ('draft','published','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_fixture_packs_scope ON data.fixture_packs (tenant_id, app_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_fixture_packs_created ON data.fixture_packs (created_at);
CREATE INDEX IF NOT EXISTS idx_data_fixture_packs_updated ON data.fixture_packs (updated_at);

CREATE TABLE IF NOT EXISTS data.fixture_pack_versions (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  fixture_pack_id varchar(36) NOT NULL,
  pack_version integer NOT NULL,
  definition_json jsonb NOT NULL,
  definition_digest varchar(64) NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'draft',
  artifact_ref varchar(500),
  artifact_digest varchar(64),
  published_at timestamptz,
  CONSTRAINT uq_data_fixture_pack_version UNIQUE (tenant_id, fixture_pack_id, pack_version),
  CHECK (state IN ('draft','published','superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_fixture_pack_versions_scope ON data.fixture_pack_versions (tenant_id, app_id, created_at);
CREATE INDEX IF NOT EXISTS idx_data_fixture_pack_versions_pack ON data.fixture_pack_versions (fixture_pack_id);
CREATE INDEX IF NOT EXISTS idx_data_fixture_pack_versions_created ON data.fixture_pack_versions (created_at);

CREATE TABLE IF NOT EXISTS data.fixture_applications (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  environment_key varchar(40) NOT NULL,
  fixture_pack_version_id varchar(36) NOT NULL,
  operation_id varchar(36) NOT NULL,
  source_environment_key varchar(40) NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'pending',
  record_count bigint NOT NULL DEFAULT 0,
  result_digest varchar(64),
  completed_at timestamptz,
  CONSTRAINT uq_data_fixture_application_operation UNIQUE (tenant_id, operation_id),
  CHECK (state IN ('pending','running','succeeded','failed','cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_fixture_applications_scope ON data.fixture_applications (tenant_id, app_id, environment_key, created_at);
CREATE INDEX IF NOT EXISTS idx_data_fixture_applications_version ON data.fixture_applications (fixture_pack_version_id);
CREATE INDEX IF NOT EXISTS idx_data_fixture_applications_operation ON data.fixture_applications (operation_id);
CREATE INDEX IF NOT EXISTS idx_data_fixture_applications_created ON data.fixture_applications (created_at);

CREATE TABLE IF NOT EXISTS data.environment_storage_routes (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  environment_key varchar(40) NOT NULL,
  mode varchar(24) NOT NULL DEFAULT 'hosted',
  active_cutover_id varchar(36),
  write_fenced boolean NOT NULL DEFAULT false,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_data_environment_storage_route UNIQUE (tenant_id, app_id, environment_key),
  CHECK (mode IN ('hosted','customer_postgres')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_environment_storage_routes_scope ON data.environment_storage_routes (tenant_id, app_id, environment_key);
CREATE INDEX IF NOT EXISTS idx_data_environment_storage_routes_created ON data.environment_storage_routes (created_at);
CREATE INDEX IF NOT EXISTS idx_data_environment_storage_routes_updated ON data.environment_storage_routes (updated_at);

CREATE TABLE IF NOT EXISTS data.record_change_journal (
  id uuid PRIMARY KEY,
  sequence_id bigserial,
  legacy_id varchar(36) NOT NULL,
  tenant_id varchar(36) NOT NULL,
  app_id varchar(36) NOT NULL,
  environment_key varchar(40) NOT NULL,
  cutover_id varchar(36) NOT NULL,
  object_key varchar(120) NOT NULL,
  record_id varchar(36) NOT NULL,
  operation varchar(16) NOT NULL,
  definition_version integer NOT NULL,
  record_version bigint NOT NULL,
  values_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  actor_ref varchar(160) NOT NULL,
  record_created_at timestamptz NOT NULL,
  record_updated_at timestamptz NOT NULL,
  occurred_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uq_data_record_change_journal_legacy_id UNIQUE (legacy_id),
  CONSTRAINT uq_data_record_change_version UNIQUE (tenant_id, app_id, environment_key, cutover_id, object_key, record_id, record_version),
  CONSTRAINT uq_data_record_change_journal_legacy_key UNIQUE (sequence_id),
  CHECK (operation IN ('create','update','delete')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_record_change_replay ON data.record_change_journal (tenant_id, app_id, environment_key, cutover_id, sequence_id);
CREATE INDEX IF NOT EXISTS idx_data_record_change_created ON data.record_change_journal (record_created_at);
CREATE INDEX IF NOT EXISTS idx_data_record_change_updated ON data.record_change_journal (record_updated_at);
CREATE INDEX IF NOT EXISTS idx_data_record_change_deleted ON data.record_change_journal (deleted_at);
CREATE INDEX IF NOT EXISTS idx_data_record_change_occurred ON data.record_change_journal (occurred_at);

CREATE TABLE IF NOT EXISTS data.tenant_purge_evidence (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  operation_id varchar(36) NOT NULL,
  target_id varchar(36) NOT NULL,
  schema_name varchar(63) NOT NULL,
  manifest_digest varchar(64) NOT NULL,
  rows_deleted bigint NOT NULL DEFAULT 0,
  result_digest varchar(64) NOT NULL,
  completed_at timestamptz NOT NULL,
  CONSTRAINT uq_data_tenant_purge_target UNIQUE (tenant_id, operation_id, target_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_data_tenant_purge_evidence_tenant ON data.tenant_purge_evidence (tenant_id, completed_at);
CREATE INDEX IF NOT EXISTS idx_data_tenant_purge_evidence_operation ON data.tenant_purge_evidence (operation_id, target_id);
CREATE INDEX IF NOT EXISTS idx_data_tenant_purge_evidence_completed ON data.tenant_purge_evidence (completed_at);
CREATE INDEX IF NOT EXISTS idx_data_tenant_purge_evidence_created ON data.tenant_purge_evidence (created_at);
CREATE INDEX IF NOT EXISTS idx_data_tenant_purge_evidence_target ON data.tenant_purge_evidence (target_id);
