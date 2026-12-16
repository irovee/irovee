-- Pilot OSS DDL for hr: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS hr;

CREATE TABLE IF NOT EXISTS hr.certification_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(255) NOT NULL,
  issuing_organization varchar(255),
  name varchar(255) NOT NULL,
  renewal_period_months integer,
  requires_expiry boolean NOT NULL DEFAULT false,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'DRAFT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_certification_types_tenant ON hr.certification_types (tenant_id);

CREATE TABLE IF NOT EXISTS hr.clearance_templates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(50) NOT NULL,
  country_id uuid,
  description text,
  effective_from date NOT NULL,
  effective_to date,
  employment_type_id uuid,
  establishment_id uuid,
  legal_entity_id uuid,
  name varchar(150) NOT NULL,
  priority integer NOT NULL DEFAULT 100,
  separation_type_id uuid,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  worker_type_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_template_separation_type_support ON hr.clearance_templates (separation_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_template_establishment_support ON hr.clearance_templates (establishment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_template_worker_type_support ON hr.clearance_templates (worker_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_template_employment_type_support ON hr.clearance_templates (employment_type_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_clearance_template ON hr.clearance_templates (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_clearance_templates_tenant ON hr.clearance_templates (tenant_id);

CREATE TABLE IF NOT EXISTS hr.clearance_template_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  clearance_template_id uuid NOT NULL,
  clearance_type_id uuid NOT NULL,
  completion_source varchar(30) NOT NULL DEFAULT 'MANUAL',
  condition_expression text,
  due_offset_days integer NOT NULL DEFAULT 0,
  is_blocking boolean NOT NULL DEFAULT true,
  is_mandatory boolean NOT NULL DEFAULT true,
  owner_employee_id uuid,
  owner_organization_unit_id uuid,
  owner_role_id uuid,
  owner_type varchar(30) NOT NULL DEFAULT 'ORGANIZATION_UNIT',
  requires_approval boolean NOT NULL DEFAULT false,
  sort_order integer NOT NULL DEFAULT 0,
  source_entity_type varchar(120),
  source_module varchar(80),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (completion_source IN ('MANUAL', 'ASSET_MODULE', 'IAM_MODULE', 'FINANCE_MODULE', 'PAYROLL_MODULE', 'EXPENSE_MODULE', 'EXTERNAL_INTEGRATION')),
  CHECK (owner_type IN ('ROLE', 'ORGANIZATION_UNIT', 'EMPLOYEE_MANAGER', 'NAMED_EMPLOYEE', 'SOURCE_MODULE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_template_item_template_support ON hr.clearance_template_items (clearance_template_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_template_item_type_support ON hr.clearance_template_items (clearance_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_template_item_owner_support ON hr.clearance_template_items (owner_employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_clearance_template_items_tenant ON hr.clearance_template_items (tenant_id);

CREATE TABLE IF NOT EXISTS hr.clearance_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allows_manual_completion boolean NOT NULL DEFAULT true,
  allows_waiver boolean NOT NULL DEFAULT false,
  auto_complete_on_source_event boolean NOT NULL DEFAULT false,
  code varchar(50) NOT NULL,
  completion_source varchar(30) NOT NULL DEFAULT 'MANUAL',
  default_due_offset_days integer,
  default_owner_organization_unit_id uuid,
  default_owner_role_id uuid,
  default_owner_type varchar(30) NOT NULL,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  external_entity_type varchar(100),
  is_blocking_by_default boolean NOT NULL DEFAULT true,
  is_mandatory_by_default boolean NOT NULL DEFAULT true,
  name varchar(150) NOT NULL,
  owner_module varchar(30) NOT NULL,
  requires_approval boolean NOT NULL DEFAULT false,
  requires_attachment boolean NOT NULL DEFAULT false,
  requires_comments boolean NOT NULL DEFAULT false,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (completion_source IN ('MANUAL', 'ASSET_MODULE', 'IAM_MODULE', 'FINANCE_MODULE', 'PAYROLL_MODULE', 'EXPENSE_MODULE', 'EXTERNAL_INTEGRATION')),
  CHECK (default_owner_type IN ('ROLE', 'ORGANIZATION_UNIT', 'EMPLOYEE_MANAGER', 'NAMED_EMPLOYEE', 'SOURCE_MODULE')),
  CHECK (owner_module IN ('HR', 'MANAGER', 'IT', 'IAM', 'ASSET', 'FINANCE', 'PAYROLL', 'EXPENSE', 'FACILITIES', 'LEGAL', 'SECURITY', 'ADMIN')),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_clearance_type_code ON hr.clearance_types (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_clearance_types_tenant ON hr.clearance_types (tenant_id);

CREATE TABLE IF NOT EXISTS hr.designations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  effective_from date NOT NULL,
  effective_to date,
  grade_id uuid,
  job_id uuid,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_designation_job_support ON hr.designations (job_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_designation_grade_support ON hr.designations (grade_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_hr_designations_code ON hr.designations (code);
CREATE INDEX IF NOT EXISTS idx_hr_designations_tenant ON hr.designations (tenant_id);

CREATE TABLE IF NOT EXISTS hr.document_categories (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(255) NOT NULL,
  description text,
  name varchar(255) NOT NULL,
  sort_order integer,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'DRAFT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_categories_tenant ON hr.document_categories (tenant_id);

CREATE TABLE IF NOT EXISTS hr.document_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(255) NOT NULL,
  description text,
  document_category_id uuid,
  effective_from date,
  effective_to date,
  entity_type varchar(255),
  is_sensitive boolean NOT NULL DEFAULT false,
  name varchar(255) NOT NULL,
  requires_identifier boolean NOT NULL DEFAULT false,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'DRAFT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_types_tenant ON hr.document_types (tenant_id);

CREATE TABLE IF NOT EXISTS hr.document_type_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allow_auto_approval boolean NOT NULL DEFAULT false,
  allowed_mime_types_json jsonb NOT NULL DEFAULT '[]',
  approval_workflow_key varchar(160),
  checksum varchar(64) NOT NULL,
  country_code varchar(2),
  document_type_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  employment_type_id uuid,
  expiry_reminder_days_json jsonb,
  is_mandatory boolean NOT NULL DEFAULT false,
  legal_entity_id uuid,
  maximum_document_count integer,
  maximum_file_size_bytes bigint,
  minimum_approvers integer NOT NULL DEFAULT 1,
  minimum_document_count integer NOT NULL DEFAULT 0,
  policy_version integer NOT NULL DEFAULT 1,
  prevent_self_approval boolean NOT NULL DEFAULT true,
  priority integer NOT NULL DEFAULT 100,
  requires_approval boolean NOT NULL DEFAULT false,
  requires_document_number boolean NOT NULL DEFAULT false,
  requires_expiry_date boolean NOT NULL DEFAULT false,
  requires_start_date boolean NOT NULL DEFAULT false,
  requires_verification boolean NOT NULL DEFAULT false,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  uploader_type varchar(24) NOT NULL,
  verification_method varchar(80),
  version bigint NOT NULL DEFAULT 0,
  worker_type_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  employee_can_download boolean NOT NULL DEFAULT true,
  employee_can_view boolean NOT NULL DEFAULT true,
  retention_period_days integer,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (minimum_document_count >= 0 AND (maximum_document_count IS NULL OR maximum_document_count >= minimum_document_count) AND minimum_approvers >= 1 AND priority >= 0 AND policy_version >= 1),
  CHECK (NOT requires_approval OR approval_workflow_key IS NOT NULL),
  CHECK (jsonb_typeof(allowed_mime_types_json)='array'),
  CHECK (expiry_reminder_days_json IS NULL OR jsonb_typeof(expiry_reminder_days_json)='array'),
  CHECK (maximum_file_size_bytes IS NULL OR maximum_file_size_bytes>0),
  CHECK (retention_period_days IS NULL OR retention_period_days>=0),
  CHECK (effective_to IS NULL OR effective_to >= effective_from),
  CHECK (
    NOT requires_approval OR NULLIF(BTRIM(approval_workflow_key), '') IS NOT NULL
  ),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (uploader_type IN ('EMPLOYEE', 'MANAGER', 'HR', 'ADMIN', 'SYSTEM', 'INTEGRATION')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_policy_document_type_support ON hr.document_type_policies (document_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_policy_employment_type_support ON hr.document_type_policies (employment_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_policy_worker_type_support ON hr.document_type_policies (worker_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_document_policy_resolution ON hr.document_type_policies (tenant_id, document_type_id, uploader_type, status, effective_from, priority) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_document_type_policies_tenant ON hr.document_type_policies (tenant_id);

CREATE TABLE IF NOT EXISTS hr.education_institutions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  city_id uuid,
  code varchar(255) NOT NULL,
  country_code varchar(255),
  institution_type_id uuid,
  name varchar(255) NOT NULL,
  state_province_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'DRAFT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_institutions_tenant ON hr.education_institutions (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employees (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  birth_country_id uuid,
  birth_place varchar(200),
  blood_group_id uuid,
  date_of_birth date,
  deceased_date date,
  display_name varchar(250) NOT NULL,
  employee_record_number varchar(80) NOT NULL,
  first_name varchar(100) NOT NULL,
  gender_id uuid,
  is_deceased boolean NOT NULL DEFAULT false,
  last_name varchar(100),
  marital_status_id uuid,
  middle_name varchar(100),
  preferred_language_code varchar(16),
  preferred_name varchar(150),
  previous_name varchar(250),
  profile_photo_file_id uuid,
  profile_status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  timezone varchar(80),
  title_id uuid,
  user_id uuid,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (
  (NOT is_deceased AND deceased_date IS NULL) OR
  (is_deceased AND deceased_date IS NOT NULL AND (date_of_birth IS NULL OR deceased_date >= date_of_birth))
),
  CHECK (date_of_birth IS NULL OR date_of_birth <= CURRENT_DATE),
  CHECK (profile_status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED', 'DECEASED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employees_id_tenant ON hr.employees (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_user ON hr.employees (tenant_id, user_id) WHERE user_id IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_record_number ON hr.employees (tenant_id, employee_record_number) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_employees_tenant ON hr.employees (tenant_id);

CREATE TABLE IF NOT EXISTS hr.custom_field_registry_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  entity_type varchar(120) NOT NULL,
  code varchar(180) NOT NULL,
  active_version_id uuid,
  status varchar(20) NOT NULL,
  source_event_id uuid NOT NULL,
  source_updated_at timestamptz NOT NULL,
  synced_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uq_custom_field_registry_definition_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_custom_field_registry_code UNIQUE (tenant_id, entity_type, code),
  CHECK (status IN ('DRAFT','ACTIVE','INACTIVE','ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hr.custom_field_registry_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  version_number integer NOT NULL,
  data_type varchar(40) NOT NULL,
  lookup_id uuid,
  entity_reference_type varchar(160),
  value_scope varchar(30) NOT NULL,
  is_multivalued boolean NOT NULL,
  is_sensitive boolean NOT NULL,
  is_encrypted boolean NOT NULL,
  is_searchable boolean NOT NULL,
  is_filterable boolean NOT NULL,
  is_sortable boolean NOT NULL,
  is_unique boolean NOT NULL,
  status varchar(20) NOT NULL,
  checksum varchar(64) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  source_event_id uuid NOT NULL,
  source_updated_at timestamptz NOT NULL,
  synced_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uq_custom_field_registry_version_identity UNIQUE (id, field_definition_id, tenant_id),
  CONSTRAINT uq_custom_field_registry_version_number UNIQUE (tenant_id, field_definition_id, version_number),
  CHECK (status IN ('PUBLISHED','ARCHIVED')),
  CHECK (value_scope IN ('ENTITY','SUBMISSION','SECTION_INSTANCE')),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_custom_field_registry_versions_active ON hr.custom_field_registry_versions (tenant_id, field_definition_id, status, effective_from);
CREATE INDEX IF NOT EXISTS idx_custom_field_registry_versions_definition_fk ON hr.custom_field_registry_versions (field_definition_id, tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_custom_text_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  employee_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  value text NOT NULL,
  is_encrypted boolean NOT NULL DEFAULT FALSE,
  value_hash varchar(128),
  masked_value text,
  encryption_key_reference varchar(240),
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_custom_text_values_current_index ON hr.employee_custom_text_values (tenant_id, employee_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_employee_custom_text_values_entity_field ON hr.employee_custom_text_values (tenant_id, employee_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_employee_custom_text_values_field_version_fk ON hr.employee_custom_text_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_custom_text_values_field_fk ON hr.employee_custom_text_values (field_definition_id, tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_custom_number_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  employee_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  value_type varchar(20) NOT NULL,
  value numeric(30,10) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (value_type IN ('INTEGER','DECIMAL','MONEY','PERCENTAGE','BOOLEAN')),
  CHECK (value_type <> 'BOOLEAN' OR value IN (0,1)),
  CHECK (value_type <> 'INTEGER' OR value = trunc(value)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_custom_number_values_current_index ON hr.employee_custom_number_values (tenant_id, employee_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_employee_custom_number_values_entity_field ON hr.employee_custom_number_values (tenant_id, employee_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_employee_custom_number_values_field_version_fk ON hr.employee_custom_number_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_custom_number_values_field_fk ON hr.employee_custom_number_values (field_definition_id, tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_custom_temporal_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  employee_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  temporal_type varchar(20) NOT NULL,
  date_value date,
  time_value time,
  datetime_value timestamptz,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK ((temporal_type = 'DATE' AND date_value IS NOT NULL AND time_value IS NULL AND datetime_value IS NULL) OR (temporal_type = 'TIME' AND date_value IS NULL AND time_value IS NOT NULL AND datetime_value IS NULL) OR (temporal_type = 'DATETIME' AND date_value IS NULL AND time_value IS NULL AND datetime_value IS NOT NULL)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_custom_temporal_values_current_index ON hr.employee_custom_temporal_values (tenant_id, employee_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_employee_custom_temporal_values_entity_field ON hr.employee_custom_temporal_values (tenant_id, employee_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_employee_custom_temporal_values_field_version_fk ON hr.employee_custom_temporal_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_custom_temporal_values_field_fk ON hr.employee_custom_temporal_values (field_definition_id, tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_custom_reference_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  employee_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  reference_type varchar(20) NOT NULL,
  option_id uuid,
  file_id uuid,
  referenced_entity_type varchar(120),
  referenced_entity_id uuid,
  display_value_snapshot text,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK ((reference_type = 'LOOKUP_OPTION' AND option_id IS NOT NULL AND file_id IS NULL AND referenced_entity_type IS NULL AND referenced_entity_id IS NULL) OR (reference_type = 'FILE' AND option_id IS NULL AND file_id IS NOT NULL AND referenced_entity_type IS NULL AND referenced_entity_id IS NULL) OR (reference_type = 'ENTITY' AND option_id IS NULL AND file_id IS NULL AND referenced_entity_type IS NOT NULL AND referenced_entity_id IS NOT NULL)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_custom_reference_values_current_index ON hr.employee_custom_reference_values (tenant_id, employee_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_employee_custom_reference_values_entity_field ON hr.employee_custom_reference_values (tenant_id, employee_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_employee_custom_reference_values_field_version_fk ON hr.employee_custom_reference_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_custom_reference_values_field_fk ON hr.employee_custom_reference_values (field_definition_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_custom_reference_values_current_option ON hr.employee_custom_reference_values (tenant_id, employee_id, field_definition_id, option_id) WHERE option_id IS NOT NULL AND deleted_at IS NULL AND effective_to IS NULL;

CREATE TABLE IF NOT EXISTS hr.employee_addresses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address_id uuid NOT NULL,
  address_type_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  employee_id uuid NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_address_employee_support ON hr.employee_addresses (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_addresses_tenant ON hr.employee_addresses (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assignment_number varchar(80) NOT NULL,
  assignment_type varchar(30) NOT NULL,
  change_reason_id uuid,
  designation_id uuid,
  dotted_line_manager_assignment_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  employment_id uuid NOT NULL,
  establishment_id uuid,
  fte numeric(5,4) NOT NULL DEFAULT 1,
  grade_id uuid,
  grade_level_id uuid,
  holiday_calendar_id uuid,
  is_primary boolean NOT NULL DEFAULT true,
  job_id uuid,
  legal_entity_id uuid NOT NULL,
  manager_assignment_id uuid,
  position_id uuid,
  remote_work_type_id uuid,
  shift_id uuid,
  source_transaction_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  work_location_id uuid,
  work_schedule_id uuid,
  working_hours_per_week numeric(6,2),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_assignment_employment_projection UNIQUE (id, employment_id, tenant_id),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (fte > 0 AND fte <= 1),
  CHECK (working_hours_per_week IS NULL OR working_hours_per_week BETWEEN 0 AND 168),
  CHECK (manager_assignment_id IS DISTINCT FROM id AND dotted_line_manager_assignment_id IS DISTINCT FROM id),
  CHECK (assignment_type IN ('REGULAR', 'TEMPORARY', 'SECONDMENT', 'PROJECT', 'ACTING', 'ADDITIONAL')),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'CLOSED', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_assignment_number ON hr.employee_assignments (tenant_id, assignment_number) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_assignment_employment_support ON hr.employee_assignments (employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_position_support ON hr.employee_assignments (position_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_job_support ON hr.employee_assignments (job_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_designation_support ON hr.employee_assignments (designation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_grade_support ON hr.employee_assignments (grade_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_grade_level_support ON hr.employee_assignments (grade_level_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_establishment_support ON hr.employee_assignments (establishment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_work_location_support ON hr.employee_assignments (work_location_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_manager_support ON hr.employee_assignments (manager_assignment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_assignment_dotted_manager_support ON hr.employee_assignments (dotted_line_manager_assignment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_assignments_tenant ON hr.employee_assignments (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_assignment_units (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  employee_assignment_id uuid NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  organization_unit_id uuid NOT NULL,
  relationship_type varchar(40) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  unit_category varchar(40) NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (relationship_type IN ('PRIMARY', 'ADDITIONAL', 'MATRIX', 'SERVES', 'OPERATES_AT', 'SUPPORTED_BY')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (unit_category IN ('BUSINESS_UNIT', 'DIVISION', 'DEPARTMENT', 'BRANCH', 'COST_CENTER', 'PROJECT', 'WAREHOUSE', 'SHARED_SERVICE', 'OTHER')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_assignment_unit_current_primary ON hr.employee_assignment_units (tenant_id, employee_assignment_id, unit_category) WHERE is_primary AND status='ACTIVE' AND effective_to IS NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_assignment_unit_assignment_support ON hr.employee_assignment_units (employee_assignment_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_assignment_unit ON hr.employee_assignment_units (tenant_id, employee_assignment_id, organization_unit_id, relationship_type, effective_from) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_employee_assignment_units_tenant ON hr.employee_assignment_units (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_bank_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_holder_name varchar(200) NOT NULL,
  account_number_encrypted text NOT NULL,
  account_number_hash varchar(128),
  account_type_id uuid,
  bank_branch_id uuid,
  bank_code varchar(80),
  bank_id uuid,
  bank_name varchar(200),
  branch_code varchar(80),
  branch_name varchar(200),
  country_id uuid NOT NULL,
  currency_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  employment_id uuid NOT NULL,
  encryption_key_reference varchar(240) NOT NULL,
  iban_encrypted text,
  iban_hash varchar(128),
  is_primary boolean NOT NULL DEFAULT true,
  masked_account_number varchar(50) NOT NULL,
  masked_iban varchar(100),
  payment_percentage numeric(5,2) NOT NULL DEFAULT 100,
  routing_code varchar(100),
  routing_code_type varchar(30),
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  swift_bic varchar(20),
  verification_method varchar(30),
  verification_reference varchar(160),
  verification_status varchar(30) NOT NULL DEFAULT 'NOT_VERIFIED',
  verified_at timestamptz,
  verified_by uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (payment_percentage>0 AND payment_percentage<=100),
  CHECK (verification_status<>'VERIFIED' OR verified_at IS NOT NULL),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (verification_status IN ('NOT_VERIFIED', 'PENDING', 'VERIFIED', 'FAILED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_bank_account_hash ON hr.employee_bank_accounts (tenant_id, account_number_hash) WHERE account_number_hash IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_bank_account_employment_support ON hr.employee_bank_accounts (employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_bank_accounts_tenant ON hr.employee_bank_accounts (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_certifications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  certificate_number varchar(255),
  certification_name varchar(255),
  certification_type_id uuid,
  document_id uuid,
  employee_id uuid,
  expiry_date date,
  issued_date date,
  issuing_organization varchar(255),
  verification_status_id uuid,
  verification_url varchar(255),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (expiry_date IS NULL OR issued_date IS NULL OR expiry_date>=issued_date),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_certification_employee_support ON hr.employee_certifications (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_certification_type_support ON hr.employee_certifications (certification_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_certification_document_support ON hr.employee_certifications (document_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_certifications_tenant ON hr.employee_certifications (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_compensations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  annual_ctc numeric(18,2) NOT NULL,
  annual_fixed numeric(18,2) NOT NULL,
  annual_variable_target numeric(18,2) NOT NULL DEFAULT 0,
  approval_transaction_id uuid,
  change_reason_id uuid,
  currency_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  employee_assignment_id uuid NOT NULL,
  employment_id uuid NOT NULL,
  pay_frequency_id uuid NOT NULL,
  pay_group_id uuid NOT NULL,
  salary_structure_id uuid NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (annual_ctc>=0 AND annual_fixed>=0 AND annual_variable_target>=0 AND annual_fixed+annual_variable_target<=annual_ctc),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT', 'PENDING_APPROVAL', 'APPROVED', 'ACTIVE', 'SUPERSEDED', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_compensation_employment_support ON hr.employee_compensations (employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_compensation_assignment_support ON hr.employee_compensations (employee_assignment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_compensations_tenant ON hr.employee_compensations (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_compensation_components (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2),
  amount_frequency varchar(20) NOT NULL,
  annualized_amount numeric(18,2) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  employee_compensation_id uuid NOT NULL,
  formula_expression text,
  percentage numeric(7,4),
  salary_component_id uuid NOT NULL,
  value_mode varchar(24) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK ((amount IS NULL OR amount>=0) AND annualized_amount>=0 AND (percentage IS NULL OR percentage BETWEEN 0 AND 100) AND ((value_mode='FIXED_AMOUNT' AND amount IS NOT NULL AND percentage IS NULL AND formula_expression IS NULL) OR (value_mode='PERCENTAGE' AND percentage IS NOT NULL AND formula_expression IS NULL) OR (value_mode='FORMULA' AND formula_expression IS NOT NULL))),
  CHECK (amount_frequency IN ('ANNUAL', 'MONTHLY', 'WEEKLY', 'DAILY', 'PAY_PERIOD')),
  CHECK (value_mode IN ('FIXED_AMOUNT', 'PERCENTAGE', 'FORMULA')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_compensation_component_parent_support ON hr.employee_compensation_components (employee_compensation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_compensation_components_tenant ON hr.employee_compensation_components (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_contacts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  contact_type varchar(10) NOT NULL,
  country_phone_code varchar(8),
  effective_from date NOT NULL,
  effective_to date,
  email_address varchar(254),
  employee_id uuid NOT NULL,
  extension varchar(15),
  is_primary boolean NOT NULL DEFAULT false,
  is_verified boolean NOT NULL DEFAULT false,
  phone_number varchar(40),
  usage_type_id uuid,
  verified_at timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (contact_type IN ('phone', 'email')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_contact_employee_support ON hr.employee_contacts (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_contacts_tenant ON hr.employee_contacts (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_dependents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  date_of_birth date,
  dependent_employee_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  employee_id uuid NOT NULL,
  gender_id uuid,
  is_disabled boolean NOT NULL DEFAULT false,
  is_financially_dependent boolean NOT NULL DEFAULT true,
  is_student boolean NOT NULL DEFAULT false,
  name varchar(200) NOT NULL,
  nationality_country_code varchar(2),
  relationship_type_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_dependent_employee_support ON hr.employee_dependents (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_dependent_person_support ON hr.employee_dependents (dependent_employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_dependents_tenant ON hr.employee_dependents (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_documents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approval_decision varchar(32),
  approval_status varchar(24) NOT NULL DEFAULT 'NOT_REQUIRED',
  approval_workflow_instance_id uuid,
  approved_at timestamptz,
  approved_by uuid,
  comments text,
  current_version_id uuid,
  document_number_encrypted text,
  document_number_hash varchar(128),
  document_status varchar(24) NOT NULL DEFAULT 'DRAFT',
  document_type_id uuid NOT NULL,
  document_type_policy_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  employee_id uuid,
  employment_id uuid,
  expiry_date date,
  issued_date date,
  issuing_country_code varchar(2),
  masked_document_number varchar(255),
  policy_snapshot_json jsonb NOT NULL,
  policy_version integer NOT NULL,
  start_date date,
  submitted_at timestamptz,
  submitted_by uuid,
  verification_status varchar(24) NOT NULL DEFAULT 'NOT_REQUIRED',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (employee_id IS NOT NULL),
  CHECK ((expiry_date IS NULL OR issued_date IS NULL OR expiry_date >= issued_date) AND (effective_to IS NULL OR effective_to > effective_from)),
  CHECK (issuing_country_code IS NULL OR issuing_country_code=upper(issuing_country_code)),
  CHECK (document_status <> 'ACTIVE' OR current_version_id IS NOT NULL),
  CHECK (verification_status <> 'VERIFIED' OR document_status IN ('ACTIVE','EXPIRED','REVOKED','ARCHIVED')),
  CHECK (document_status NOT IN ('PENDING_VERIFICATION','VERIFICATION_FAILED') OR current_version_id IS NULL),
  CHECK (approval_status IN ('NOT_REQUIRED', 'SUBMITTED', 'PENDING_APPROVAL', 'APPROVED', 'REJECTED', 'WITHDRAWN')),
  CHECK (document_status IN ('DRAFT', 'PENDING_VERIFICATION', 'VERIFICATION_FAILED', 'ACTIVE', 'EXPIRED', 'REVOKED', 'ARCHIVED')),
  CHECK (verification_status IN ('NOT_REQUIRED', 'PENDING', 'VERIFIED', 'FAILED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_document_employee_support ON hr.employee_documents (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_document_employment_support ON hr.employee_documents (employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_document_type_support ON hr.employee_documents (document_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_document_policy_support ON hr.employee_documents (document_type_policy_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_document_current_version_support ON hr.employee_documents (current_version_id, id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_documents_tenant ON hr.employee_documents (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_document_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  checksum varchar(128) NOT NULL,
  comments text,
  employee_document_id uuid NOT NULL,
  file_id uuid NOT NULL,
  file_size_bytes bigint NOT NULL,
  malware_scan_status varchar(24) NOT NULL DEFAULT 'PENDING',
  mime_type varchar(160) NOT NULL,
  original_filename varchar(255) NOT NULL,
  uploaded_at timestamptz NOT NULL,
  uploaded_by uuid NOT NULL,
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (version_number >= 1),
  CHECK (file_size_bytes >= 0),
  CHECK (malware_scan_status IN ('PENDING', 'CLEAN', 'INFECTED', 'FAILED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_document_version_number ON hr.employee_document_versions (tenant_id, employee_document_id, version_number) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_document_version_identity ON hr.employee_document_versions (id, employee_document_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_document_version_document_support ON hr.employee_document_versions (employee_document_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_document_versions_tenant ON hr.employee_document_versions (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_educations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  completion_date date,
  country_code varchar(255),
  document_id uuid,
  education_status_id uuid,
  employee_id uuid,
  end_date date,
  field_of_study_id uuid,
  grade_text varchar(255),
  institution_id uuid,
  is_verified boolean NOT NULL DEFAULT false,
  maximum_score numeric(18,4),
  qualification_id uuid,
  result_type_id uuid,
  score numeric(18,4),
  start_date date,
  verified_at timestamptz,
  verified_by uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (end_date IS NULL OR start_date IS NULL OR end_date>=start_date),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_education_employee_support ON hr.employee_educations (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_education_institution_support ON hr.employee_educations (institution_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_education_qualification_support ON hr.employee_educations (qualification_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_education_field_support ON hr.employee_educations (field_of_study_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_education_document_support ON hr.employee_educations (document_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_educations_tenant ON hr.employee_educations (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_emergency_contacts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address_id uuid,
  alternate_phone_number varchar(40),
  contact_person_name varchar(200) NOT NULL,
  country_phone_code varchar(8),
  email_address varchar(254),
  employee_id uuid NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  phone_number varchar(40) NOT NULL,
  relationship_type_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_emergency_contact_employee_support ON hr.employee_emergency_contacts (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_emergency_contacts_tenant ON hr.employee_emergency_contacts (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_identifiers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  employee_id uuid NOT NULL,
  expiry_date date,
  identifier_number_encrypted text NOT NULL,
  identifier_number_hash varchar(128),
  identifier_type_id uuid NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  issued_date date,
  issuing_country_code varchar(2),
  masked_identifier varchar(100) NOT NULL,
  verification_status_id uuid,
  verified_at timestamptz,
  verified_by uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK ((effective_to IS NULL OR effective_to>effective_from) AND (expiry_date IS NULL OR issued_date IS NULL OR expiry_date>=issued_date)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_identifier_employee_support ON hr.employee_identifiers (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_identifiers_tenant ON hr.employee_identifiers (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_nationalities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  country_code varchar(2) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  employee_id uuid NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_nationality_employee_support ON hr.employee_nationalities (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_nationalities_tenant ON hr.employee_nationalities (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_nominees (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allocation_percentage numeric(5,2) NOT NULL,
  date_of_birth date,
  dependent_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  employee_id uuid NOT NULL,
  nomination_type_id uuid NOT NULL,
  nominee_name varchar(200) NOT NULL,
  relationship_type_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (allocation_percentage>0 AND allocation_percentage<=100),
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_nominee_employee_support ON hr.employee_nominees (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_nominee_dependent_support ON hr.employee_nominees (dependent_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_nominees_tenant ON hr.employee_nominees (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_project_allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allocation_percentage numeric(18,4),
  billing_type_id uuid,
  effective_from date,
  effective_to date,
  employee_assignment_id uuid,
  is_primary boolean NOT NULL DEFAULT false,
  project_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (allocation_percentage>0 AND allocation_percentage<=100),
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_project_allocation_assignment_support ON hr.employee_project_allocations (employee_assignment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_project_allocations_tenant ON hr.employee_project_allocations (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_separations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actual_last_working_date date,
  approved_at timestamptz,
  approved_by uuid,
  approved_last_working_date date,
  cancellation_reason text,
  comments text,
  eligible_for_rehire_after date,
  employee_reported_reason_id uuid,
  employment_id uuid NOT NULL,
  hr_confirmed_reason_id uuid,
  initiated_by uuid,
  notice_calculation_snapshot jsonb NOT NULL DEFAULT '{}',
  notice_period_days integer,
  notice_period_waived_days integer,
  notice_recovery_days integer,
  rehire_eligibility_id uuid,
  requested_last_working_date date,
  resignation_submitted_date date,
  separation_policy_snapshot jsonb NOT NULL DEFAULT '{}',
  separation_type_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  withdrawn_at timestamptz,
  withdrawn_by uuid,
  workflow_instance_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (coalesce(notice_period_days,0)>=0 AND coalesce(notice_period_waived_days,0)>=0 AND coalesce(notice_recovery_days,0)>=0 AND coalesce(notice_period_waived_days,0)<=coalesce(notice_period_days,0)),
  CHECK ((requested_last_working_date IS NULL OR resignation_submitted_date IS NULL OR requested_last_working_date>=resignation_submitted_date) AND (approved_last_working_date IS NULL OR requested_last_working_date IS NULL OR approved_last_working_date>=requested_last_working_date) AND (actual_last_working_date IS NULL OR approved_last_working_date IS NULL OR actual_last_working_date>=approved_last_working_date)),
  CHECK (notice_period_days >= 0 AND notice_period_waived_days >= 0 AND notice_recovery_days >= 0 AND notice_period_waived_days <= notice_period_days),
  CHECK (status IN ('DRAFT', 'PENDING_APPROVAL', 'APPROVED', 'REJECTED', 'CLEARANCE_IN_PROGRESS', 'COMPLETED', 'WITHDRAWN', 'CANCELLED', 'WORKFLOW_FAILED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_current_separation ON hr.employee_separations (tenant_id, employment_id) WHERE status NOT IN ('REJECTED','WITHDRAWN','CANCELLED','COMPLETED') AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_separation_employment_support ON hr.employee_separations (employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_separation_type_support ON hr.employee_separations (separation_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_separation_employee_reason_support ON hr.employee_separations (employee_reported_reason_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_separation_hr_reason_support ON hr.employee_separations (hr_confirmed_reason_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_separations_rehire_fk ON hr.employee_separations (rehire_eligibility_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_separations_tenant ON hr.employee_separations (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_skills (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from date,
  effective_to date,
  employee_id uuid,
  is_primary boolean NOT NULL DEFAULT false,
  last_used_date date,
  proficiency_level_id uuid,
  skill_id uuid,
  verification_status_id uuid,
  verified_at timestamptz,
  verified_by uuid,
  years_of_experience numeric(18,4),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_employee_skill_employee_support ON hr.employee_skills (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_skill_skill_support ON hr.employee_skills (skill_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employee_skill_level_support ON hr.employee_skills (proficiency_level_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_skills_tenant ON hr.employee_skills (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_work_experiences (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  city_name varchar(255),
  country_code varchar(255),
  currency_id uuid,
  department_name varchar(255),
  document_id uuid,
  employee_id uuid,
  employer_name varchar(255),
  end_date date,
  is_verified boolean NOT NULL DEFAULT false,
  job_title varchar(255),
  last_drawn_salary numeric(18,4),
  reason_for_leaving text,
  start_date date,
  verification_status_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (end_date IS NULL OR end_date>=start_date),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_work_experience_employee_support ON hr.employee_work_experiences (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_work_experience_document_support ON hr.employee_work_experiences (document_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_work_experiences_tenant ON hr.employee_work_experiences (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employee_work_relationships (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  employee_id uuid NOT NULL,
  end_date date,
  legal_entity_id uuid NOT NULL,
  relationship_type_id uuid NOT NULL,
  start_date date NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_work_relationship_projection UNIQUE (id, employee_id, legal_entity_id, tenant_id),
  CHECK (end_date IS NULL OR end_date >= start_date),
  CHECK ((status = 'ENDED' AND end_date IS NOT NULL) OR status <> 'ENDED'),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'SUSPENDED', 'ENDED', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_work_relationship_employee_support ON hr.employee_work_relationships (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_work_relationship_type_support ON hr.employee_work_relationships (relationship_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employee_work_relationships_tenant ON hr.employee_work_relationships (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  confirmation_date date,
  contract_end_date date,
  contract_start_date date,
  effective_from date NOT NULL,
  effective_to date,
  employee_id uuid NOT NULL,
  employee_number varchar(80) NOT NULL,
  employment_status_id uuid NOT NULL,
  employment_type_id uuid,
  hire_date date NOT NULL,
  is_rehire boolean NOT NULL DEFAULT false,
  joining_date date NOT NULL,
  legal_entity_id uuid NOT NULL,
  notice_period_unit varchar(16),
  notice_period_value integer,
  original_hire_date date,
  previous_employment_id uuid,
  retirement_date date,
  seniority_date date,
  service_start_date date,
  source_reference varchar(120),
  source_system varchar(80),
  termination_action varchar(80),
  termination_date date,
  termination_reason_id uuid,
  version bigint NOT NULL DEFAULT 0,
  work_relationship_id uuid NOT NULL,
  worker_type_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_employment_employee_projection UNIQUE (id, employee_id, tenant_id),
  CHECK (
    joining_date >= hire_date AND
    (confirmation_date IS NULL OR confirmation_date >= joining_date) AND
    (termination_date IS NULL OR termination_date >= joining_date) AND
    (retirement_date IS NULL OR retirement_date >= joining_date) AND
    (service_start_date IS NULL OR termination_date IS NULL OR service_start_date <= termination_date) AND
    (contract_end_date IS NULL OR contract_start_date IS NULL OR contract_end_date >= contract_start_date) AND
    (effective_to IS NULL OR effective_to > effective_from)
  ),
  CHECK (notice_period_value IS NULL OR notice_period_value >= 0),
  CHECK (notice_period_unit IS NULL OR notice_period_unit IN ('DAYS','WEEKS','MONTHS')),
  CHECK (notice_period_unit IN ('DAYS', 'WEEKS', 'MONTHS')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_employment_employee_number ON hr.employments (tenant_id, legal_entity_id, employee_number) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_employment_relationship_support ON hr.employments (work_relationship_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employment_employee_support ON hr.employments (employee_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employment_type_support ON hr.employments (employment_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employment_status_support ON hr.employments (employment_status_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employment_worker_type_support ON hr.employments (worker_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_employment_previous_support ON hr.employments (previous_employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employments_tenant ON hr.employments (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employment_actions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempt_count integer NOT NULL DEFAULT 0,
  batch_id uuid NOT NULL,
  completed_at timestamptz,
  employee_assignment_id uuid NOT NULL,
  employment_id uuid NOT NULL,
  error_code varchar(100),
  error_message text,
  result_assignment_id uuid,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'APPROVED', 'PROCESSING', 'COMPLETED', 'FAILED', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_action_batch_support ON hr.employment_actions (batch_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_action_employment_support ON hr.employment_actions (employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_action_assignment_support ON hr.employment_actions (employee_assignment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_action_result_assignment_support ON hr.employment_actions (result_assignment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employment_actions_tenant ON hr.employment_actions (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employment_action_batches (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action_type_id uuid NOT NULL,
  approved_at timestamptz,
  approved_by uuid,
  comments text,
  completed_at timestamptz,
  effective_date date NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  reason_id uuid,
  requested_at timestamptz NOT NULL,
  requested_by uuid NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  workflow_instance_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'PENDING_APPROVAL', 'APPROVED', 'REJECTED', 'PROCESSING', 'COMPLETED', 'PARTIALLY_FAILED', 'CANCELLED', 'FAILED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_action_batch_idempotency ON hr.employment_action_batches (tenant_id, idempotency_key) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_action_batch_type_support ON hr.employment_action_batches (action_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employment_action_batches_tenant ON hr.employment_action_batches (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employment_action_changes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  change_sequence integer NOT NULL,
  effective_date date NOT NULL,
  employment_action_id uuid NOT NULL,
  field_code varchar(160) NOT NULL,
  field_definition_id uuid,
  field_definition_version_id uuid,
  new_value_json jsonb NOT NULL,
  old_value_json jsonb,
  target_type varchar(40) NOT NULL,
  unit_category varchar(40),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK ((target_type='EMPLOYEE_CUSTOM_FIELD' AND field_definition_id IS NOT NULL AND field_definition_version_id IS NOT NULL) OR (target_type<>'EMPLOYEE_CUSTOM_FIELD' AND field_definition_id IS NULL AND field_definition_version_id IS NULL)),
  CHECK (
  (target_type='EMPLOYEE_CUSTOM_FIELD' AND field_definition_id IS NOT NULL AND field_definition_version_id IS NOT NULL AND unit_category IS NULL)
  OR (target_type='ORGANIZATION_UNIT' AND unit_category IS NOT NULL AND field_definition_id IS NULL AND field_definition_version_id IS NULL)
  OR (target_type IN ('EMPLOYMENT_FIELD','ASSIGNMENT_FIELD') AND field_definition_id IS NULL AND field_definition_version_id IS NULL AND unit_category IS NULL)
),
  CHECK (target_type IN ('EMPLOYMENT_FIELD', 'ASSIGNMENT_FIELD', 'ORGANIZATION_UNIT', 'EMPLOYEE_CUSTOM_FIELD')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_action_change_sequence ON hr.employment_action_changes (tenant_id, employment_action_id, change_sequence) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_action_change_action_support ON hr.employment_action_changes (employment_action_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employment_action_changes_tenant ON hr.employment_action_changes (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employment_action_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allowed_field_changes_json jsonb NOT NULL DEFAULT '[]',
  closes_previous_slice boolean NOT NULL DEFAULT true,
  code varchar(80) NOT NULL,
  creates_new_assignment_slice boolean NOT NULL DEFAULT true,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  name varchar(180) NOT NULL,
  requires_approval boolean NOT NULL DEFAULT true,
  requires_comments boolean NOT NULL DEFAULT false,
  requires_reason boolean NOT NULL DEFAULT true,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  system_category varchar(40) NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  workflow_key varchar(160),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (jsonb_typeof(allowed_field_changes_json)='array'),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (system_category IN ('TRANSFER', 'LEGAL_ENTITY_TRANSFER', 'PROMOTION', 'DEMOTION', 'ORGANIZATION_CHANGE', 'LOCATION_CHANGE', 'MANAGER_CHANGE', 'POSITION_CHANGE', 'JOB_CHANGE', 'GRADE_CHANGE', 'EMPLOYMENT_TYPE_CHANGE', 'WORKER_TYPE_CHANGE', 'SECONDMENT', 'CORRECTION')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_action_type_code ON hr.employment_action_types (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_employment_action_types_tenant ON hr.employment_action_types (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employment_statuses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allows_assignment_change boolean NOT NULL DEFAULT false,
  allows_compensation_change boolean NOT NULL DEFAULT false,
  allows_profile_update boolean NOT NULL DEFAULT false,
  code varchar(50) NOT NULL,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  employee_can_login boolean NOT NULL DEFAULT false,
  included_in_attendance boolean NOT NULL DEFAULT false,
  included_in_benefits boolean NOT NULL DEFAULT false,
  included_in_headcount boolean NOT NULL DEFAULT false,
  included_in_leave boolean NOT NULL DEFAULT false,
  included_in_payroll boolean NOT NULL DEFAULT false,
  is_active_employment boolean NOT NULL DEFAULT false,
  is_initial_status boolean NOT NULL DEFAULT false,
  is_terminal_status boolean NOT NULL DEFAULT false,
  name varchar(150) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  system_category varchar(30) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (system_category IN ('pre_hire', 'active', 'temporarily_inactive', 'notice_period', 'suspended', 'terminated', 'retired', 'deceased')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_employment_status_code ON hr.employment_statuses (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_employment_statuses_tenant ON hr.employment_statuses (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employment_status_histories (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  comments text,
  effective_from date NOT NULL,
  effective_to date,
  employment_id uuid NOT NULL,
  reason_id uuid,
  status_id uuid NOT NULL,
  transaction_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_status_history_current ON hr.employment_status_histories (tenant_id, employment_id) WHERE effective_to IS NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_status_history_employment_support ON hr.employment_status_histories (employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_status_history_status_support ON hr.employment_status_histories (status_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_employment_status_histories_tenant ON hr.employment_status_histories (tenant_id);

CREATE TABLE IF NOT EXISTS hr.employment_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allow_indefinite_employment boolean NOT NULL DEFAULT true,
  allow_multiple_employments boolean NOT NULL DEFAULT false,
  code varchar(50) NOT NULL,
  default_notice_period_unit varchar(16),
  default_notice_period_value integer,
  default_probation_days integer,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  eligible_for_benefits boolean NOT NULL DEFAULT true,
  eligible_for_bonus boolean NOT NULL DEFAULT true,
  eligible_for_leave boolean NOT NULL DEFAULT true,
  eligible_for_overtime boolean NOT NULL DEFAULT false,
  eligible_for_payroll boolean NOT NULL DEFAULT true,
  name varchar(150) NOT NULL,
  requires_contract boolean NOT NULL DEFAULT false,
  requires_contract_end_date boolean NOT NULL DEFAULT false,
  requires_probation boolean NOT NULL DEFAULT false,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  system_category varchar(30) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (default_notice_period_unit IS NULL OR default_notice_period_unit IN ('DAYS','WEEKS','MONTHS')),
  CHECK (default_notice_period_unit IN ('DAYS', 'WEEKS', 'MONTHS')),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (system_category IN ('permanent', 'fixed_term', 'temporary', 'probationary', 'intern', 'trainee', 'apprentice', 'part_time', 'other')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_employment_type_code ON hr.employment_types (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_employment_types_tenant ON hr.employment_types (tenant_id);

CREATE TABLE IF NOT EXISTS hr.establishments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address_id uuid,
  code varchar(50) NOT NULL,
  country_code varchar(2) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  establishment_type_id uuid NOT NULL,
  legal_entity_id uuid NOT NULL,
  name varchar(150) NOT NULL,
  registration_number varchar(120),
  state_province_id uuid,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  tax_registration_number varchar(120),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_establishment_code ON hr.establishments (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_establishments_tenant ON hr.establishments (tenant_id);

CREATE TABLE IF NOT EXISTS hr.fields_of_study (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(255) NOT NULL,
  description text,
  name varchar(255) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'DRAFT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fields_of_study_tenant ON hr.fields_of_study (tenant_id);

CREATE TABLE IF NOT EXISTS hr.grades (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(50) NOT NULL,
  description text,
  effective_from date NOT NULL,
  effective_to date,
  grade_order integer NOT NULL,
  name varchar(150) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_grade_code ON hr.grades (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_grades_tenant ON hr.grades (tenant_id);

CREATE TABLE IF NOT EXISTS hr.grade_levels (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(50) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  grade_id uuid NOT NULL,
  level_order integer NOT NULL,
  name varchar(150) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_grade_level_grade_support ON hr.grade_levels (grade_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_grade_level_code ON hr.grade_levels (tenant_id, grade_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_grade_levels_tenant ON hr.grade_levels (tenant_id);

CREATE TABLE IF NOT EXISTS hr.jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  career_level_id uuid,
  code varchar(50) NOT NULL,
  default_employment_type_id uuid,
  default_grade_id uuid,
  default_worker_type_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  is_critical boolean NOT NULL DEFAULT false,
  is_executive boolean NOT NULL DEFAULT false,
  is_managerial boolean NOT NULL DEFAULT false,
  is_people_manager boolean NOT NULL DEFAULT false,
  job_family_id uuid,
  job_function_id uuid,
  management_level_id uuid,
  name varchar(150) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_job_family_support ON hr.jobs (job_family_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_job_function_support ON hr.jobs (job_function_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_job_default_employment_type_support ON hr.jobs (default_employment_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_job_default_worker_type_support ON hr.jobs (default_worker_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_job_default_grade_support ON hr.jobs (default_grade_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_job_code ON hr.jobs (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_jobs_tenant ON hr.jobs (tenant_id);

CREATE TABLE IF NOT EXISTS hr.job_families (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(50) NOT NULL,
  description text,
  effective_from date NOT NULL,
  effective_to date,
  family_level integer NOT NULL DEFAULT 0,
  name varchar(150) NOT NULL,
  parent_job_family_id uuid,
  path varchar(1000),
  sort_order integer NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_job_family_parent_support ON hr.job_families (parent_job_family_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_job_family_code ON hr.job_families (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_job_families_tenant ON hr.job_families (tenant_id);

CREATE TABLE IF NOT EXISTS hr.job_functions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(50) NOT NULL,
  description text,
  effective_from date NOT NULL,
  effective_to date,
  name varchar(150) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_job_function ON hr.job_functions (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_job_functions_tenant ON hr.job_functions (tenant_id);

CREATE TABLE IF NOT EXISTS hr.job_profile_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  checksum varchar(64),
  education_requirements text,
  effective_from date NOT NULL,
  effective_to date,
  experience_requirements text,
  job_id uuid NOT NULL,
  published_at timestamptz,
  published_by uuid,
  qualification_requirements text,
  responsibilities text,
  revision_number integer NOT NULL DEFAULT 1,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  summary text,
  version bigint NOT NULL DEFAULT 0,
  version_number integer NOT NULL,
  working_conditions text,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT', 'PUBLISHED', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_job_profile_version ON hr.job_profile_versions (tenant_id, job_id, version_number) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_job_profile_draft ON hr.job_profile_versions (tenant_id, job_id) WHERE status='DRAFT' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_job_profile_job_support ON hr.job_profile_versions (job_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_job_profile_versions_tenant ON hr.job_profile_versions (tenant_id);

CREATE TABLE IF NOT EXISTS hr.job_skill_requirements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  job_id uuid NOT NULL,
  minimum_experience_months integer,
  minimum_proficiency_level_id uuid,
  requirement_type varchar(20) NOT NULL,
  skill_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  weight numeric(5,2),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (requirement_type IN ('required', 'preferred')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_job_skill_job_support ON hr.job_skill_requirements (job_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_job_skill_skill_support ON hr.job_skill_requirements (skill_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_job_skill_level_support ON hr.job_skill_requirements (minimum_proficiency_level_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_job_skill ON hr.job_skill_requirements (tenant_id, job_id, skill_id, effective_from) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_job_skill_requirements_tenant ON hr.job_skill_requirements (tenant_id);

CREATE TABLE IF NOT EXISTS hr.positions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allows_job_sharing boolean NOT NULL DEFAULT false,
  available_from date,
  available_to date,
  budget_reference_id uuid,
  budgeted_headcount integer NOT NULL DEFAULT 1,
  description text,
  designation_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  freeze_reason text,
  fte numeric(5,4) NOT NULL DEFAULT 1,
  grade_id uuid,
  grade_level_id uuid,
  headcount_type varchar(24) NOT NULL DEFAULT 'FIXED',
  hiring_status varchar(24) NOT NULL DEFAULT 'CLOSED',
  incumbent_limit integer NOT NULL DEFAULT 1,
  job_id uuid NOT NULL,
  legal_entity_id uuid NOT NULL,
  name varchar(150) NOT NULL,
  position_category varchar(40),
  position_code varchar(50) NOT NULL,
  position_status varchar(24) NOT NULL DEFAULT 'DRAFT',
  reports_to_position_id uuid,
  vacancy_date date,
  version bigint NOT NULL DEFAULT 0,
  work_location_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (budgeted_headcount >= 0 AND incumbent_limit >= 1 AND (allows_job_sharing OR incumbent_limit <= budgeted_headcount)),
  CHECK (fte > 0 AND fte <= 1),
  CHECK ((effective_to IS NULL OR effective_to > effective_from) AND (available_to IS NULL OR available_from IS NULL OR available_to > available_from)),
  CHECK (reports_to_position_id IS DISTINCT FROM id),
  CHECK (headcount_type IN ('FIXED', 'POOLED')),
  CHECK (hiring_status IN ('OPEN', 'CLOSED', 'ON_HOLD')),
  CHECK (position_status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'FROZEN', 'CLOSED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_position_code ON hr.positions (tenant_id, position_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_position_job_support ON hr.positions (job_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_position_designation_support ON hr.positions (designation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_position_grade_support ON hr.positions (grade_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_position_grade_level_support ON hr.positions (grade_level_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_position_parent_support ON hr.positions (reports_to_position_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_positions_tenant ON hr.positions (tenant_id);

CREATE TABLE IF NOT EXISTS hr.position_organization_units (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  is_primary boolean NOT NULL DEFAULT false,
  organization_unit_id uuid NOT NULL,
  position_id uuid NOT NULL,
  relationship_type varchar(40) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  unit_category varchar(40) NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (relationship_type IN ('PRIMARY', 'ADDITIONAL', 'MATRIX', 'SERVES', 'OPERATES_AT', 'SUPPORTED_BY')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (unit_category IN ('BUSINESS_UNIT', 'DIVISION', 'DEPARTMENT', 'BRANCH', 'COST_CENTER', 'PROJECT', 'WAREHOUSE', 'SHARED_SERVICE', 'OTHER')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_position_unit_current_primary ON hr.position_organization_units (tenant_id, position_id, unit_category) WHERE is_primary AND status='ACTIVE' AND effective_to IS NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fk_position_unit_position_support ON hr.position_organization_units (position_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_position_organization_units_tenant ON hr.position_organization_units (tenant_id);

CREATE TABLE IF NOT EXISTS hr.probations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actual_end_date date,
  comments text,
  confirmation_date date,
  employment_id uuid NOT NULL,
  extension_count integer NOT NULL DEFAULT 0,
  planned_end_date date NOT NULL,
  probation_status_id uuid NOT NULL,
  start_date date NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (planned_end_date>=start_date AND (actual_end_date IS NULL OR actual_end_date>=start_date) AND (confirmation_date IS NULL OR confirmation_date>=start_date) AND extension_count>=0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_probation_employment_support ON hr.probations (employment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_probations_tenant ON hr.probations (tenant_id);

CREATE TABLE IF NOT EXISTS hr.probation_extensions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approved_at timestamptz,
  approved_by uuid,
  previous_end_date date NOT NULL,
  probation_id uuid NOT NULL,
  reason text,
  revised_end_date date NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (revised_end_date>previous_end_date),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_probation_extension_parent_support ON hr.probation_extensions (probation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_probation_extensions_tenant ON hr.probation_extensions (tenant_id);

CREATE TABLE IF NOT EXISTS hr.qualifications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(255) NOT NULL,
  description text,
  name varchar(255) NOT NULL,
  qualification_level_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'DRAFT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_qualifications_tenant ON hr.qualifications (tenant_id);

CREATE TABLE IF NOT EXISTS hr.separation_clearance_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  clearance_type_id uuid NOT NULL,
  comments text,
  completed_at timestamptz,
  completed_by uuid,
  due_date date,
  employee_separation_id uuid NOT NULL,
  is_blocking boolean NOT NULL DEFAULT true,
  is_mandatory boolean NOT NULL DEFAULT true,
  owner_employee_id uuid,
  owner_organization_unit_id uuid,
  policy_snapshot jsonb NOT NULL DEFAULT '{}',
  source_entity_id uuid,
  source_entity_type varchar(120),
  source_module varchar(80),
  status varchar(24) NOT NULL DEFAULT 'PENDING',
  validation_reference varchar(160),
  validation_status varchar(24) NOT NULL DEFAULT 'NOT_REQUIRED',
  waived_at timestamptz,
  waived_by uuid,
  waiver_reason text,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK ((status<>'WAIVED' OR (waived_at IS NOT NULL AND waived_by IS NOT NULL AND waiver_reason IS NOT NULL)) AND (status<>'COMPLETED' OR completed_at IS NOT NULL)),
  CHECK (status IN ('PENDING', 'IN_PROGRESS', 'BLOCKED', 'COMPLETED', 'WAIVED')),
  CHECK (validation_status IN ('NOT_REQUIRED', 'PENDING', 'VALID', 'INVALID')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_separation_support ON hr.separation_clearance_items (employee_separation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_clearance_type_support ON hr.separation_clearance_items (clearance_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_separation_clearance_items_tenant ON hr.separation_clearance_items (tenant_id);

CREATE TABLE IF NOT EXISTS hr.separation_reasons (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allow_rehire_override boolean NOT NULL DEFAULT true,
  code varchar(50) NOT NULL,
  default_rehire_eligibility_id uuid,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  employee_selectable boolean NOT NULL DEFAULT false,
  hr_only boolean NOT NULL DEFAULT false,
  hr_selectable boolean NOT NULL DEFAULT true,
  is_sensitive boolean NOT NULL DEFAULT false,
  manager_selectable boolean NOT NULL DEFAULT false,
  name varchar(150) NOT NULL,
  parent_reason_id uuid,
  reporting_category varchar(50),
  requires_comments boolean NOT NULL DEFAULT false,
  requires_document boolean NOT NULL DEFAULT false,
  requires_investigation boolean NOT NULL DEFAULT false,
  separation_type_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_separation_reason_type_projection UNIQUE (id, separation_type_id, tenant_id),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fk_separation_reason_type_support ON hr.separation_reasons (separation_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fk_separation_reason_parent_support ON hr.separation_reasons (parent_reason_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_separation_reasons_rehire_fk ON hr.separation_reasons (default_rehire_eligibility_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_separation_reason_code ON hr.separation_reasons (tenant_id, separation_type_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_separation_reasons_tenant ON hr.separation_reasons (tenant_id);

CREATE TABLE IF NOT EXISTS hr.separation_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allow_notice_period_recovery boolean NOT NULL DEFAULT false,
  allow_notice_period_waiver boolean NOT NULL DEFAULT false,
  allow_rehire_decision boolean NOT NULL DEFAULT true,
  allow_withdrawal boolean NOT NULL DEFAULT true,
  category varchar(30) NOT NULL,
  code varchar(50) NOT NULL,
  default_rehire_eligibility_id uuid,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  initiator_type varchar(30) NOT NULL,
  name varchar(150) NOT NULL,
  requires_approval boolean NOT NULL DEFAULT true,
  requires_clearance boolean NOT NULL DEFAULT true,
  requires_comments boolean NOT NULL DEFAULT false,
  requires_document boolean NOT NULL DEFAULT false,
  requires_exit_interview boolean NOT NULL DEFAULT false,
  requires_final_settlement boolean NOT NULL DEFAULT true,
  requires_last_working_date boolean NOT NULL DEFAULT true,
  requires_notice_period boolean NOT NULL DEFAULT true,
  requires_reason boolean NOT NULL DEFAULT true,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  workflow_key varchar(140),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (category IN ('voluntary', 'involuntary', 'natural_end', 'internal_transfer', 'other')),
  CHECK (initiator_type IN ('employee', 'manager', 'hr', 'system', 'multiple')),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_separation_types_rehire_fk ON hr.separation_types (default_rehire_eligibility_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_separation_type_code ON hr.separation_types (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_separation_types_tenant ON hr.separation_types (tenant_id);

CREATE TABLE IF NOT EXISTS hr.skills (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(255) NOT NULL,
  description text,
  name varchar(255) NOT NULL,
  skill_category_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'DRAFT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_skills_tenant ON hr.skills (tenant_id);

CREATE TABLE IF NOT EXISTS hr.skill_proficiency_levels (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(255) NOT NULL,
  description text,
  level_order integer,
  name varchar(255) NOT NULL,
  skill_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'DRAFT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_skill_proficiency_levels_tenant ON hr.skill_proficiency_levels (tenant_id);

CREATE TABLE IF NOT EXISTS hr.worker_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allow_manager_assignment boolean NOT NULL DEFAULT true,
  allow_multiple_active_relationships boolean NOT NULL DEFAULT false,
  allow_position_assignment boolean NOT NULL DEFAULT true,
  code varchar(50) NOT NULL,
  creates_employment_record boolean NOT NULL DEFAULT true,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  eligible_for_attendance boolean NOT NULL DEFAULT true,
  eligible_for_benefits boolean NOT NULL DEFAULT true,
  eligible_for_learning boolean NOT NULL DEFAULT true,
  eligible_for_leave boolean NOT NULL DEFAULT true,
  eligible_for_payroll boolean NOT NULL DEFAULT true,
  eligible_for_performance boolean NOT NULL DEFAULT true,
  name varchar(150) NOT NULL,
  requires_contract boolean NOT NULL DEFAULT false,
  requires_employee_number boolean NOT NULL DEFAULT true,
  requires_end_date boolean NOT NULL DEFAULT false,
  requires_legal_entity boolean NOT NULL DEFAULT true,
  requires_vendor boolean NOT NULL DEFAULT false,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  system_category varchar(30) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (system_category IN ('employee', 'contingent_worker', 'contractor', 'consultant', 'agency_worker', 'volunteer', 'non_employee', 'other')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_worker_type_code ON hr.worker_types (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_worker_types_tenant ON hr.worker_types (tenant_id);

CREATE TABLE IF NOT EXISTS hr.work_locations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address_id uuid,
  city_id uuid,
  code varchar(50) NOT NULL,
  country_code varchar(2) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  establishment_id uuid,
  geofence_radius_meters integer,
  holiday_calendar_id uuid,
  latitude numeric(10,7),
  legal_entity_id uuid NOT NULL,
  location_type_id uuid NOT NULL,
  longitude numeric(10,7),
  name varchar(150) NOT NULL,
  state_province_id uuid,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  timezone varchar(80) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_work_location_code ON hr.work_locations (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_work_locations_tenant ON hr.work_locations (tenant_id);

CREATE TABLE IF NOT EXISTS hr.work_relationship_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allow_multiple_active boolean NOT NULL DEFAULT false,
  code varchar(60) NOT NULL,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  eligible_for_rehire boolean NOT NULL DEFAULT true,
  name varchar(160) NOT NULL,
  requires_employment boolean NOT NULL DEFAULT true,
  requires_end_date boolean NOT NULL DEFAULT false,
  requires_legal_entity boolean NOT NULL DEFAULT true,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  system_category varchar(40) NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (display_order >= 0),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (system_category IN ('EMPLOYEE', 'CONTINGENT_WORKER', 'CONTRACTOR', 'INTERN', 'CONSULTANT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_work_relationship_type_code ON hr.work_relationship_types (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_work_relationship_types_tenant ON hr.work_relationship_types (tenant_id);

CREATE TABLE IF NOT EXISTS hr.workflow_webhook_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  instance_id uuid NOT NULL,
  processed_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workflow_webhook_receipts_instance ON hr.workflow_webhook_receipts (tenant_id, instance_id);

CREATE TABLE IF NOT EXISTS hr.rehire_eligibilities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allow_override boolean NOT NULL DEFAULT false,
  code varchar(50) NOT NULL,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  effective_from date NOT NULL,
  effective_to date,
  name varchar(150) NOT NULL,
  permits_rehire boolean NOT NULL,
  requires_approval_on_override boolean NOT NULL DEFAULT true,
  requires_comments boolean NOT NULL DEFAULT false,
  requires_review boolean NOT NULL DEFAULT false,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  waiting_period_days integer,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_rehire_eligibility_id_tenant UNIQUE (id, tenant_id),
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  CHECK (waiting_period_days IS NULL OR waiting_period_days>=0),
  CHECK (display_order>=0),
  CHECK (NOT requires_approval_on_override OR allow_override),
  CHECK (permits_rehire OR waiting_period_days IS NULL),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_rehire_eligibility_code ON hr.rehire_eligibilities (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_rehire_eligibilities_tenant ON hr.rehire_eligibilities (tenant_id);
