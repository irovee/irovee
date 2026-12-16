-- Pilot OSS DDL for asset: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS asset;

CREATE TABLE IF NOT EXISTS asset.depreciation_schedules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  effective_at timestamptz,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_depreciation_schedules_code ON asset.depreciation_schedules (code);
CREATE INDEX IF NOT EXISTS idx_asset_depreciation_schedules_created_at ON asset.depreciation_schedules (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_depreciation_schedules_deleted_at ON asset.depreciation_schedules (deleted_at);
CREATE INDEX IF NOT EXISTS idx_asset_depreciation_schedules_effective_at ON asset.depreciation_schedules (effective_at);
CREATE INDEX IF NOT EXISTS idx_asset_depreciation_schedules_status ON asset.depreciation_schedules (status);
CREATE INDEX IF NOT EXISTS idx_asset_depreciation_schedules_tenant ON asset.depreciation_schedules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_asset_depreciation_schedules_tenant_id ON asset.depreciation_schedules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_asset_depreciation_schedules_updated_at ON asset.depreciation_schedules (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_asset_depreciation_schedules_tenant_id ON asset.depreciation_schedules (id, tenant_id);

CREATE TABLE IF NOT EXISTS asset.fixed_assets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_fixed_assets_code ON asset.fixed_assets (code);
CREATE INDEX IF NOT EXISTS idx_asset_fixed_assets_created_at ON asset.fixed_assets (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_fixed_assets_deleted_at ON asset.fixed_assets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_asset_fixed_assets_status ON asset.fixed_assets (status);
CREATE INDEX IF NOT EXISTS idx_asset_fixed_assets_tenant ON asset.fixed_assets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_asset_fixed_assets_tenant_id ON asset.fixed_assets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_asset_fixed_assets_updated_at ON asset.fixed_assets (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_asset_fixed_assets_tenant_id ON asset.fixed_assets (id, tenant_id);

CREATE TABLE IF NOT EXISTS asset.maintenance_records (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_records_code ON asset.maintenance_records (code);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_records_created_at ON asset.maintenance_records (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_records_deleted_at ON asset.maintenance_records (deleted_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_records_status ON asset.maintenance_records (status);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_records_tenant ON asset.maintenance_records (tenant_id);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_records_tenant_id ON asset.maintenance_records (tenant_id);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_records_updated_at ON asset.maintenance_records (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_asset_maintenance_records_tenant_id ON asset.maintenance_records (id, tenant_id);

CREATE TABLE IF NOT EXISTS asset.classes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  class_code varchar(64) NOT NULL,
  name varchar(200) NOT NULL,
  description text,
  capitalization_policy_ref varchar(160),
  maintenance_policy_required boolean NOT NULL DEFAULT false,
  status varchar(24) NOT NULL DEFAULT 'draft',
  CONSTRAINT uq_asset_classes_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (status IN ('draft','active','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_classes_tenant_updated ON asset.classes (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_classes_created_at ON asset.classes (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_classes_updated_at ON asset.classes (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_classes_status ON asset.classes (tenant_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_classes_business ON asset.classes (tenant_id, class_code);

CREATE TABLE IF NOT EXISTS asset.models (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  class_id uuid NOT NULL,
  model_code varchar(80) NOT NULL,
  manufacturer_party_ref uuid,
  name varchar(200) NOT NULL,
  expected_life_months integer,
  status varchar(24) NOT NULL DEFAULT 'draft',
  CONSTRAINT uq_asset_models_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (status IN ('draft','active','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_models_tenant_updated ON asset.models (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_models_created_at ON asset.models (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_models_updated_at ON asset.models (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_models_class_id ON asset.models (tenant_id, class_id);
CREATE INDEX IF NOT EXISTS idx_asset_models_status ON asset.models (tenant_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_models_business ON asset.models (tenant_id, model_code);

CREATE TABLE IF NOT EXISTS asset.assets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_code varchar(80) NOT NULL,
  class_id uuid NOT NULL,
  model_id uuid,
  name varchar(240) NOT NULL,
  description text,
  lifecycle_status varchar(32) NOT NULL DEFAULT 'registered',
  ready_for_use_at timestamptz,
  owning_org_ref uuid,
  current_location_ref uuid,
  current_custodian_ref uuid,
  CONSTRAINT uq_assets_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (lifecycle_status IN ('registered','commissioned','in_service','suspended','decommissioned','disposed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_assets_tenant_updated ON asset.assets (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_assets_created_at ON asset.assets (created_at);
CREATE INDEX IF NOT EXISTS idx_assets_updated_at ON asset.assets (updated_at);
CREATE INDEX IF NOT EXISTS idx_assets_class_id ON asset.assets (tenant_id, class_id);
CREATE INDEX IF NOT EXISTS idx_assets_model_id ON asset.assets (tenant_id, model_id);
CREATE INDEX IF NOT EXISTS idx_assets_lifecycle_status ON asset.assets (tenant_id, lifecycle_status);
CREATE INDEX IF NOT EXISTS idx_assets_ready_for_use_at ON asset.assets (tenant_id, ready_for_use_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_assets_business ON asset.assets (tenant_id, asset_code);

CREATE TABLE IF NOT EXISTS asset.identifiers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  identifier_type varchar(32) NOT NULL,
  normalized_value varchar(200) NOT NULL,
  issuer_ref varchar(160),
  is_primary boolean NOT NULL DEFAULT false,
  retired_at timestamptz,
  CONSTRAINT uq_asset_identifiers_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (identifier_type IN ('serial','tag','barcode','rfid','external')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_identifiers_tenant_updated ON asset.identifiers (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_identifiers_created_at ON asset.identifiers (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_identifiers_updated_at ON asset.identifiers (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_identifiers_asset_id ON asset.identifiers (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_identifiers_retired_at ON asset.identifiers (tenant_id, retired_at);

CREATE TABLE IF NOT EXISTS asset.acquisition_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  purchase_order_ref uuid,
  receipt_ref uuid,
  supplier_ref uuid,
  acquired_at timestamptz NOT NULL,
  evidence_document_ref varchar(160),
  CONSTRAINT uq_asset_acquisition_refs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_acquisition_refs_tenant_updated ON asset.acquisition_refs (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_acquisition_refs_created_at ON asset.acquisition_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_acquisition_refs_updated_at ON asset.acquisition_refs (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_acquisition_refs_asset_id ON asset.acquisition_refs (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_acquisition_refs_acquired_at ON asset.acquisition_refs (tenant_id, acquired_at);

CREATE TABLE IF NOT EXISTS asset.capitalization_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  accounting_asset_ref uuid NOT NULL,
  decision_ref varchar(160) NOT NULL,
  capitalized_at timestamptz NOT NULL,
  amount numeric(20,4) NOT NULL,
  currency_code char(3) NOT NULL,
  CONSTRAINT uq_asset_capitalization_refs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (amount >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_capitalization_refs_tenant_updated ON asset.capitalization_refs (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_capitalization_refs_created_at ON asset.capitalization_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_capitalization_refs_updated_at ON asset.capitalization_refs (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_capitalization_refs_asset_id ON asset.capitalization_refs (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_capitalization_refs_capitalized_at ON asset.capitalization_refs (tenant_id, capitalized_at);

CREATE TABLE IF NOT EXISTS asset.commissioning_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  commissioned_at timestamptz NOT NULL,
  workflow_decision_ref varchar(160),
  evidence_document_ref varchar(160),
  result varchar(24) NOT NULL,
  reason_code varchar(64),
  CONSTRAINT uq_asset_commissioning_events_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (result IN ('accepted','rejected')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_commissioning_events_tenant_updated ON asset.commissioning_events (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_commissioning_events_created_at ON asset.commissioning_events (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_commissioning_events_updated_at ON asset.commissioning_events (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_commissioning_events_asset_id ON asset.commissioning_events (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_commissioning_events_commissioned_at ON asset.commissioning_events (tenant_id, commissioned_at);

CREATE TABLE IF NOT EXISTS asset.custody_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  worker_ref uuid NOT NULL,
  assigned_at timestamptz NOT NULL,
  released_at timestamptz,
  acknowledgement_ref varchar(160),
  reason_code varchar(64) NOT NULL,
  CONSTRAINT uq_asset_custody_assignments_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (released_at IS NULL OR released_at > assigned_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_custody_assignments_tenant_updated ON asset.custody_assignments (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_custody_assignments_created_at ON asset.custody_assignments (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_custody_assignments_updated_at ON asset.custody_assignments (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_custody_assignments_asset_id ON asset.custody_assignments (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_custody_assignments_assigned_at ON asset.custody_assignments (tenant_id, assigned_at);
CREATE INDEX IF NOT EXISTS idx_asset_custody_assignments_released_at ON asset.custody_assignments (tenant_id, released_at);

CREATE TABLE IF NOT EXISTS asset.location_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  location_ref uuid NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  movement_reason varchar(64) NOT NULL,
  workflow_decision_ref varchar(160),
  CONSTRAINT uq_asset_location_history_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_location_history_tenant_updated ON asset.location_history (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_location_history_created_at ON asset.location_history (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_location_history_updated_at ON asset.location_history (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_location_history_asset_id ON asset.location_history (tenant_id, asset_id);

CREATE TABLE IF NOT EXISTS asset.condition_assessments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  assessed_at timestamptz NOT NULL,
  condition_code varchar(32) NOT NULL,
  assessor_ref uuid NOT NULL,
  notes text,
  evidence_document_ref varchar(160),
  CONSTRAINT uq_asset_condition_assessments_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (condition_code IN ('excellent','good','fair','poor','unsafe')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_condition_assessments_tenant_updated ON asset.condition_assessments (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_condition_assessments_created_at ON asset.condition_assessments (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_condition_assessments_updated_at ON asset.condition_assessments (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_condition_assessments_asset_id ON asset.condition_assessments (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_condition_assessments_assessed_at ON asset.condition_assessments (tenant_id, assessed_at);

CREATE TABLE IF NOT EXISTS asset.meter_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  meter_code varchar(64) NOT NULL,
  uom_ref uuid NOT NULL,
  reading_kind varchar(24) NOT NULL,
  rollover_value numeric(24,8),
  status varchar(24) NOT NULL DEFAULT 'active',
  CONSTRAINT uq_asset_meter_definitions_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (reading_kind IN ('cumulative','interval')),
  CHECK (status IN ('active','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_meter_definitions_tenant_updated ON asset.meter_definitions (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_meter_definitions_created_at ON asset.meter_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_meter_definitions_updated_at ON asset.meter_definitions (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_meter_definitions_asset_id ON asset.meter_definitions (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_meter_definitions_status ON asset.meter_definitions (tenant_id, status);

CREATE TABLE IF NOT EXISTS asset.meter_readings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  meter_id uuid NOT NULL,
  reading_at timestamptz NOT NULL,
  reading_value numeric(24,8) NOT NULL,
  source_type varchar(24) NOT NULL,
  source_ref varchar(160),
  corrects_reading_id uuid,
  CONSTRAINT uq_asset_meter_readings_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (reading_value >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_meter_readings_tenant_updated ON asset.meter_readings (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_meter_readings_created_at ON asset.meter_readings (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_meter_readings_updated_at ON asset.meter_readings (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_meter_readings_meter_id ON asset.meter_readings (tenant_id, meter_id);
CREATE INDEX IF NOT EXISTS idx_asset_meter_readings_reading_at ON asset.meter_readings (tenant_id, reading_at);
CREATE INDEX IF NOT EXISTS idx_asset_meter_readings_corrects_reading_id ON asset.meter_readings (tenant_id, corrects_reading_id);

CREATE TABLE IF NOT EXISTS asset.maintenance_policy_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  policy_ref varchar(160) NOT NULL,
  policy_version bigint NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  CONSTRAINT uq_asset_maintenance_policy_refs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_policy_refs_tenant_updated ON asset.maintenance_policy_refs (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_policy_refs_created_at ON asset.maintenance_policy_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_policy_refs_updated_at ON asset.maintenance_policy_refs (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_policy_refs_asset_id ON asset.maintenance_policy_refs (tenant_id, asset_id);

CREATE TABLE IF NOT EXISTS asset.maintenance_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  request_code varchar(80) NOT NULL,
  request_type varchar(24) NOT NULL,
  priority varchar(16) NOT NULL,
  requested_at timestamptz NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'open',
  CONSTRAINT uq_asset_maintenance_requests_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (request_type IN ('preventive','corrective','inspection')),
  CHECK (priority IN ('low','normal','high','critical')),
  CHECK (status IN ('open','accepted','completed','cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_requests_tenant_updated ON asset.maintenance_requests (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_requests_created_at ON asset.maintenance_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_requests_updated_at ON asset.maintenance_requests (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_requests_asset_id ON asset.maintenance_requests (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_requests_requested_at ON asset.maintenance_requests (tenant_id, requested_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_requests_status ON asset.maintenance_requests (tenant_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_maintenance_requests_business ON asset.maintenance_requests (tenant_id, request_code);

CREATE TABLE IF NOT EXISTS asset.maintenance_work_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  request_id uuid NOT NULL,
  work_order_ref varchar(160) NOT NULL,
  work_status varchar(24) NOT NULL,
  started_at timestamptz,
  completed_at timestamptz,
  completion_evidence_ref varchar(160),
  CONSTRAINT uq_asset_maintenance_work_refs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (work_status IN ('accepted','in_progress','completed','failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_work_refs_tenant_updated ON asset.maintenance_work_refs (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_work_refs_created_at ON asset.maintenance_work_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_work_refs_updated_at ON asset.maintenance_work_refs (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_work_refs_request_id ON asset.maintenance_work_refs (tenant_id, request_id);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_work_refs_started_at ON asset.maintenance_work_refs (tenant_id, started_at);
CREATE INDEX IF NOT EXISTS idx_asset_maintenance_work_refs_completed_at ON asset.maintenance_work_refs (tenant_id, completed_at);

CREATE TABLE IF NOT EXISTS asset.inspection_plans (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  class_id uuid,
  asset_id uuid,
  plan_code varchar(80) NOT NULL,
  interval_days integer NOT NULL,
  workflow_definition_ref varchar(160),
  status varchar(24) NOT NULL DEFAULT 'active',
  CONSTRAINT uq_asset_inspection_plans_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (interval_days > 0),
  CHECK (status IN ('active','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_inspection_plans_tenant_updated ON asset.inspection_plans (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_inspection_plans_created_at ON asset.inspection_plans (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_inspection_plans_updated_at ON asset.inspection_plans (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_inspection_plans_class_id ON asset.inspection_plans (tenant_id, class_id);
CREATE INDEX IF NOT EXISTS idx_asset_inspection_plans_asset_id ON asset.inspection_plans (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_inspection_plans_status ON asset.inspection_plans (tenant_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uq_asset_inspection_plans_business ON asset.inspection_plans (tenant_id, plan_code);

CREATE TABLE IF NOT EXISTS asset.inspections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  plan_id uuid,
  inspected_at timestamptz NOT NULL,
  inspector_ref uuid NOT NULL,
  result varchar(24) NOT NULL,
  evidence_document_ref varchar(160),
  CONSTRAINT uq_asset_inspections_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (result IN ('passed','conditional','failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_inspections_tenant_updated ON asset.inspections (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_inspections_created_at ON asset.inspections (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_inspections_updated_at ON asset.inspections (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_inspections_asset_id ON asset.inspections (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_inspections_plan_id ON asset.inspections (tenant_id, plan_id);
CREATE INDEX IF NOT EXISTS idx_asset_inspections_inspected_at ON asset.inspections (tenant_id, inspected_at);

CREATE TABLE IF NOT EXISTS asset.warranties (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  provider_ref uuid NOT NULL,
  contract_ref varchar(160) NOT NULL,
  coverage_from date NOT NULL,
  coverage_to date NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  CONSTRAINT uq_asset_warranties_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (coverage_to >= coverage_from),
  CHECK (status IN ('active','expired','cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_warranties_tenant_updated ON asset.warranties (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_warranties_created_at ON asset.warranties (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_warranties_updated_at ON asset.warranties (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_warranties_asset_id ON asset.warranties (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_warranties_status ON asset.warranties (tenant_id, status);

CREATE TABLE IF NOT EXISTS asset.valuation_inputs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  input_type varchar(32) NOT NULL,
  numeric_value numeric(20,4),
  currency_code char(3),
  effective_at timestamptz NOT NULL,
  evidence_ref varchar(160) NOT NULL,
  CONSTRAINT uq_asset_valuation_inputs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_valuation_inputs_tenant_updated ON asset.valuation_inputs (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_valuation_inputs_created_at ON asset.valuation_inputs (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_valuation_inputs_updated_at ON asset.valuation_inputs (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_valuation_inputs_asset_id ON asset.valuation_inputs (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_valuation_inputs_effective_at ON asset.valuation_inputs (tenant_id, effective_at);

CREATE TABLE IF NOT EXISTS asset.impairment_inputs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  indicator_code varchar(64) NOT NULL,
  observed_at timestamptz NOT NULL,
  severity varchar(16) NOT NULL,
  estimated_recoverable_amount numeric(20,4),
  currency_code char(3),
  evidence_ref varchar(160) NOT NULL,
  CONSTRAINT uq_asset_impairment_inputs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (severity IN ('low','medium','high','critical')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_impairment_inputs_tenant_updated ON asset.impairment_inputs (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_impairment_inputs_created_at ON asset.impairment_inputs (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_impairment_inputs_updated_at ON asset.impairment_inputs (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_impairment_inputs_asset_id ON asset.impairment_inputs (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_impairment_inputs_observed_at ON asset.impairment_inputs (tenant_id, observed_at);

CREATE TABLE IF NOT EXISTS asset.disposal_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  asset_id uuid NOT NULL,
  disposal_type varchar(24) NOT NULL,
  disposed_at timestamptz NOT NULL,
  workflow_decision_ref varchar(160) NOT NULL,
  proceeds_ref varchar(160),
  evidence_document_ref varchar(160),
  CONSTRAINT uq_asset_disposal_events_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (disposal_type IN ('sale','scrap','donation','return','loss')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_disposal_events_tenant_updated ON asset.disposal_events (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_disposal_events_created_at ON asset.disposal_events (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_disposal_events_updated_at ON asset.disposal_events (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_disposal_events_asset_id ON asset.disposal_events (tenant_id, asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_disposal_events_disposed_at ON asset.disposal_events (tenant_id, disposed_at);

CREATE TABLE IF NOT EXISTS asset.reconciliation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  reconciliation_type varchar(32) NOT NULL,
  source_watermark varchar(160) NOT NULL,
  started_at timestamptz NOT NULL,
  completed_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'running',
  result_digest varchar(128),
  CONSTRAINT uq_asset_reconciliation_runs_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (status IN ('running','matched','exceptions','failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_runs_tenant_updated ON asset.reconciliation_runs (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_runs_created_at ON asset.reconciliation_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_runs_updated_at ON asset.reconciliation_runs (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_runs_started_at ON asset.reconciliation_runs (tenant_id, started_at);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_runs_completed_at ON asset.reconciliation_runs (tenant_id, completed_at);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_runs_status ON asset.reconciliation_runs (tenant_id, status);

CREATE TABLE IF NOT EXISTS asset.reconciliation_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_no bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  run_id uuid NOT NULL,
  asset_id uuid,
  external_ref varchar(160),
  difference_type varchar(48) NOT NULL,
  details_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  resolution_status varchar(24) NOT NULL DEFAULT 'open',
  resolution_evidence_ref varchar(160),
  CONSTRAINT uq_asset_reconciliation_items_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (version_no > 0),
  CHECK (resolution_status IN ('open','accepted','corrected','waived')),
  CHECK (jsonb_typeof(details_json) = 'object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_items_tenant_updated ON asset.reconciliation_items (tenant_id, updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_items_created_at ON asset.reconciliation_items (created_at);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_items_updated_at ON asset.reconciliation_items (updated_at);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_items_run_id ON asset.reconciliation_items (tenant_id, run_id);
CREATE INDEX IF NOT EXISTS idx_asset_reconciliation_items_asset_id ON asset.reconciliation_items (tenant_id, asset_id);
