-- Pilot OSS DDL for crm: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS crm;

CREATE TABLE IF NOT EXISTS crm.accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_type varchar(32) NOT NULL DEFAULT 'prospect',
  annual_revenue_minor bigint,
  billing_address jsonb,
  code varchar(80) NOT NULL,
  currency_code varchar(3) NOT NULL DEFAULT 'USD',
  description text,
  domain varchar(253),
  employee_count integer,
  industry varchar(120),
  name varchar(240) NOT NULL,
  owner_id uuid,
  parent_account_id varchar(36),
  revision bigint NOT NULL DEFAULT 1,
  shipping_address jsonb,
  status varchar(32) NOT NULL DEFAULT 'active',
  website varchar(500),
  deleted_at timestamptz,
  organization_id text NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  party_entity_id uuid,
  CHECK (account_type IN ('prospect', 'customer', 'partner', 'vendor', 'other')),
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_account_type ON crm.accounts (account_type);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_code ON crm.accounts (code);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_created_at ON crm.accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_deleted_at ON crm.accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_domain ON crm.accounts (domain);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_industry ON crm.accounts (industry);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_name ON crm.accounts (name);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_owner_id ON crm.accounts (owner_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_parent_account_id ON crm.accounts (parent_account_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_status ON crm.accounts (status);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_tenant ON crm.accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_tenant_id ON crm.accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_updated_at ON crm.accounts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_accounts_tenant_id ON crm.accounts (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_organization_id ON crm.accounts (organization_id);

CREATE TABLE IF NOT EXISTS crm.accounts_number_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value float8 NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_number_values_tenant_id ON crm.accounts_number_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_number_values_entity_id ON crm.accounts_number_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_number_values_attribute_code ON crm.accounts_number_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_number_values_created_at ON crm.accounts_number_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_number_values_updated_at ON crm.accounts_number_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_accounts_number_values_entity_attr ON crm.accounts_number_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.accounts_string_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value varchar(4000) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_string_values_tenant_id ON crm.accounts_string_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_string_values_entity_id ON crm.accounts_string_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_string_values_attribute_code ON crm.accounts_string_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_string_values_created_at ON crm.accounts_string_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_string_values_updated_at ON crm.accounts_string_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_accounts_string_values_entity_attr ON crm.accounts_string_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.accounts_date_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value varchar(80) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_date_values_tenant_id ON crm.accounts_date_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_date_values_entity_id ON crm.accounts_date_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_date_values_attribute_code ON crm.accounts_date_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_date_values_created_at ON crm.accounts_date_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_date_values_updated_at ON crm.accounts_date_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_accounts_date_values_entity_attr ON crm.accounts_date_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.accounts_boolean_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value boolean NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_boolean_values_tenant_id ON crm.accounts_boolean_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_boolean_values_entity_id ON crm.accounts_boolean_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_boolean_values_attribute_code ON crm.accounts_boolean_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_boolean_values_created_at ON crm.accounts_boolean_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_boolean_values_updated_at ON crm.accounts_boolean_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_accounts_boolean_values_entity_attr ON crm.accounts_boolean_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.accounts_json_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value jsonb NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_json_values_tenant_id ON crm.accounts_json_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_json_values_entity_id ON crm.accounts_json_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_json_values_attribute_code ON crm.accounts_json_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_json_values_created_at ON crm.accounts_json_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_accounts_json_values_updated_at ON crm.accounts_json_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_accounts_json_values_entity_attr ON crm.accounts_json_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.account_contacts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id varchar(36) NOT NULL,
  contact_id varchar(36) NOT NULL,
  ended_at timestamptz,
  is_primary boolean NOT NULL DEFAULT false,
  role varchar(120),
  started_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_account_id ON crm.account_contacts (account_id);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_contact_id ON crm.account_contacts (contact_id);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_created_at ON crm.account_contacts (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_deleted_at ON crm.account_contacts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_is_primary ON crm.account_contacts (is_primary);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_role ON crm.account_contacts (role);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_status ON crm.account_contacts (status);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_tenant ON crm.account_contacts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_tenant_id ON crm.account_contacts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_account_contacts_updated_at ON crm.account_contacts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_account_contacts_tenant_id ON crm.account_contacts (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.activities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  activity_type varchar(32) NOT NULL,
  details text,
  direction varchar(16) NOT NULL DEFAULT 'outbound',
  duration_minutes integer NOT NULL DEFAULT 0,
  external_ref varchar(240),
  metadata_json jsonb,
  occurred_at timestamptz NOT NULL,
  outcome varchar(160),
  owner_id uuid,
  subject varchar(240) NOT NULL,
  subject_id varchar(36) NOT NULL,
  subject_type varchar(32) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (activity_type IN ('call', 'email', 'meeting', 'message', 'demo', 'other')),
  CHECK (direction IN ('inbound', 'outbound', 'internal')),
  CHECK (subject_type IN ('account', 'contact', 'lead', 'opportunity')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_activities_activity_type ON crm.activities (activity_type);
CREATE INDEX IF NOT EXISTS idx_crm_activities_created_at ON crm.activities (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_activities_deleted_at ON crm.activities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_activities_direction ON crm.activities (direction);
CREATE INDEX IF NOT EXISTS idx_crm_activities_external_ref ON crm.activities (external_ref);
CREATE INDEX IF NOT EXISTS idx_crm_activities_occurred_at ON crm.activities (occurred_at);
CREATE INDEX IF NOT EXISTS idx_crm_activities_outcome ON crm.activities (outcome);
CREATE INDEX IF NOT EXISTS idx_crm_activities_owner_id ON crm.activities (owner_id);
CREATE INDEX IF NOT EXISTS idx_crm_activities_subject_id ON crm.activities (subject_id);
CREATE INDEX IF NOT EXISTS idx_crm_activities_subject_type ON crm.activities (subject_type);
CREATE INDEX IF NOT EXISTS idx_crm_activities_tenant ON crm.activities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_activities_tenant_id ON crm.activities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_activities_updated_at ON crm.activities (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_activities_tenant_id ON crm.activities (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.assignment_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assignee_ids jsonb NOT NULL DEFAULT '[]',
  code varchar(100) NOT NULL,
  condition_json jsonb NOT NULL DEFAULT '{}',
  name varchar(200) NOT NULL,
  priority integer NOT NULL DEFAULT 100,
  revision bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'active',
  strategy varchar(24) NOT NULL,
  subject_resource varchar(32) NOT NULL,
  trigger varchar(24) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (strategy IN ('fixed', 'round_robin', 'least_loaded')),
  CHECK (subject_resource IN ('account', 'contact', 'lead', 'opportunity')),
  CHECK (trigger IN ('create', 'update', 'manual')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_code ON crm.assignment_rules (code);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_created_at ON crm.assignment_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_deleted_at ON crm.assignment_rules (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_priority ON crm.assignment_rules (priority);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_status ON crm.assignment_rules (status);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_strategy ON crm.assignment_rules (strategy);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_subject_resource ON crm.assignment_rules (subject_resource);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_tenant ON crm.assignment_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_tenant_id ON crm.assignment_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_trigger ON crm.assignment_rules (trigger);
CREATE INDEX IF NOT EXISTS idx_crm_assignment_rules_updated_at ON crm.assignment_rules (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_assignment_rules_tenant_id ON crm.assignment_rules (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.audit_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_id uuid NOT NULL,
  changes_json jsonb NOT NULL DEFAULT '{}',
  event_type varchar(120) NOT NULL,
  metadata_json jsonb NOT NULL DEFAULT '{}',
  occurred_at timestamptz NOT NULL,
  request_id varchar(120),
  subject_id varchar(36) NOT NULL,
  subject_type varchar(40) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_actor_id ON crm.audit_events (actor_id);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_created_at ON crm.audit_events (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_deleted_at ON crm.audit_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_event_type ON crm.audit_events (event_type);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_occurred_at ON crm.audit_events (occurred_at);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_request_id ON crm.audit_events (request_id);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_subject_id ON crm.audit_events (subject_id);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_subject_type ON crm.audit_events (subject_type);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_tenant ON crm.audit_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_tenant_id ON crm.audit_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_audit_events_updated_at ON crm.audit_events (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_audit_events_tenant_id ON crm.audit_events (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.automation_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actions_json jsonb NOT NULL DEFAULT '[]',
  code varchar(100) NOT NULL,
  condition_json jsonb NOT NULL DEFAULT '{}',
  max_depth integer NOT NULL DEFAULT 3,
  name varchar(200) NOT NULL,
  priority integer NOT NULL DEFAULT 100,
  revision bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'active',
  subject_resource varchar(32) NOT NULL,
  trigger varchar(24) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (subject_resource IN ('account', 'contact', 'lead', 'opportunity', 'activity', 'task')),
  CHECK (trigger IN ('create', 'update', 'stage_change', 'scheduled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_code ON crm.automation_rules (code);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_created_at ON crm.automation_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_deleted_at ON crm.automation_rules (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_priority ON crm.automation_rules (priority);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_status ON crm.automation_rules (status);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_subject_resource ON crm.automation_rules (subject_resource);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_tenant ON crm.automation_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_tenant_id ON crm.automation_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_trigger ON crm.automation_rules (trigger);
CREATE INDEX IF NOT EXISTS idx_crm_automation_rules_updated_at ON crm.automation_rules (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_automation_rules_tenant_id ON crm.automation_rules (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.consent_records (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  channel varchar(24) NOT NULL,
  contact_id varchar(36) NOT NULL,
  effective_at timestamptz NOT NULL,
  evidence_ref varchar(500),
  expires_at timestamptz,
  metadata_json jsonb,
  purpose varchar(120) NOT NULL,
  recorded_by uuid NOT NULL,
  source varchar(120) NOT NULL,
  status varchar(24) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (channel IN ('email', 'phone', 'sms', 'whatsapp', 'push', 'all')),
  CHECK (status IN ('granted', 'denied', 'withdrawn', 'expired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_channel ON crm.consent_records (channel);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_contact_id ON crm.consent_records (contact_id);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_created_at ON crm.consent_records (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_deleted_at ON crm.consent_records (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_effective_at ON crm.consent_records (effective_at);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_expires_at ON crm.consent_records (expires_at);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_purpose ON crm.consent_records (purpose);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_recorded_by ON crm.consent_records (recorded_by);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_source ON crm.consent_records (source);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_status ON crm.consent_records (status);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_tenant ON crm.consent_records (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_tenant_id ON crm.consent_records (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_consent_records_updated_at ON crm.consent_records (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_consent_records_tenant_id ON crm.consent_records (id, tenant_id);


CREATE TABLE IF NOT EXISTS crm.contacts_number_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value float8 NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_number_values_tenant_id ON crm.contacts_number_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_number_values_entity_id ON crm.contacts_number_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_number_values_attribute_code ON crm.contacts_number_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_number_values_created_at ON crm.contacts_number_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_number_values_updated_at ON crm.contacts_number_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_contacts_number_values_entity_attr ON crm.contacts_number_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.contacts_string_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value varchar(4000) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_string_values_tenant_id ON crm.contacts_string_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_string_values_entity_id ON crm.contacts_string_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_string_values_attribute_code ON crm.contacts_string_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_string_values_created_at ON crm.contacts_string_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_string_values_updated_at ON crm.contacts_string_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_contacts_string_values_entity_attr ON crm.contacts_string_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.contacts_date_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value varchar(80) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_date_values_tenant_id ON crm.contacts_date_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_date_values_entity_id ON crm.contacts_date_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_date_values_attribute_code ON crm.contacts_date_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_date_values_created_at ON crm.contacts_date_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_date_values_updated_at ON crm.contacts_date_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_contacts_date_values_entity_attr ON crm.contacts_date_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.contacts_boolean_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value boolean NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_boolean_values_tenant_id ON crm.contacts_boolean_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_boolean_values_entity_id ON crm.contacts_boolean_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_boolean_values_attribute_code ON crm.contacts_boolean_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_boolean_values_created_at ON crm.contacts_boolean_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_boolean_values_updated_at ON crm.contacts_boolean_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_contacts_boolean_values_entity_attr ON crm.contacts_boolean_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.contacts_json_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value jsonb NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_json_values_tenant_id ON crm.contacts_json_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_json_values_entity_id ON crm.contacts_json_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_json_values_attribute_code ON crm.contacts_json_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_json_values_created_at ON crm.contacts_json_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_json_values_updated_at ON crm.contacts_json_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_contacts_json_values_entity_attr ON crm.contacts_json_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.import_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  checksum_sha256 varchar(64) NOT NULL,
  completed_at timestamptz,
  content_type varchar(120) NOT NULL,
  created_records bigint NOT NULL DEFAULT 0,
  error_code varchar(120),
  error_message text,
  expires_at timestamptz NOT NULL,
  file_name varchar(300) NOT NULL,
  invalid_rows bigint NOT NULL DEFAULT 0,
  mapping_json jsonb NOT NULL DEFAULT '{}',
  object_key varchar(700) NOT NULL,
  options_json jsonb NOT NULL DEFAULT '{}',
  processed_rows bigint NOT NULL DEFAULT 0,
  requested_by uuid NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  started_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'uploading',
  target_resource varchar(32) NOT NULL,
  total_rows bigint NOT NULL DEFAULT 0,
  updated_records bigint NOT NULL DEFAULT 0,
  valid_rows bigint NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('uploading', 'queued', 'validating', 'validated', 'committing', 'completed', 'failed', 'cancelled')),
  CHECK (target_resource IN ('account', 'contact', 'lead', 'opportunity')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_completed_at ON crm.import_jobs (completed_at);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_created_at ON crm.import_jobs (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_deleted_at ON crm.import_jobs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_expires_at ON crm.import_jobs (expires_at);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_requested_by ON crm.import_jobs (requested_by);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_started_at ON crm.import_jobs (started_at);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_status ON crm.import_jobs (status);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_target_resource ON crm.import_jobs (target_resource);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_tenant ON crm.import_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_tenant_id ON crm.import_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_import_jobs_updated_at ON crm.import_jobs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_import_jobs_tenant_id ON crm.import_jobs (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.import_row_errors (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  field varchar(180),
  import_job_id varchar(36) NOT NULL,
  message text,
  row_data jsonb,
  row_number bigint NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_code ON crm.import_row_errors (code);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_created_at ON crm.import_row_errors (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_deleted_at ON crm.import_row_errors (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_field ON crm.import_row_errors (field);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_import_job_id ON crm.import_row_errors (import_job_id);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_row_number ON crm.import_row_errors (row_number);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_tenant ON crm.import_row_errors (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_tenant_id ON crm.import_row_errors (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_import_row_errors_updated_at ON crm.import_row_errors (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_import_row_errors_tenant_id ON crm.import_row_errors (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.leads (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  company_name varchar(240),
  converted_account_id varchar(36),
  converted_at timestamptz,
  converted_contact_id varchar(36),
  converted_opportunity_id varchar(36),
  currency_code varchar(3) NOT NULL DEFAULT 'USD',
  description text,
  email varchar(320),
  email_hash varchar(64),
  estimated_value_minor bigint,
  expected_close_date timestamptz,
  first_name varchar(120) NOT NULL,
  last_name varchar(120),
  owner_id uuid,
  phone varchar(40),
  phone_hash varchar(64),
  rating varchar(20) NOT NULL DEFAULT 'warm',
  revision bigint NOT NULL DEFAULT 1,
  score integer NOT NULL DEFAULT 0,
  source varchar(120) NOT NULL DEFAULT 'manual',
  status varchar(32) NOT NULL DEFAULT 'new',
  unqualified_reason varchar(300),
  deleted_at timestamptz,
  legal_entity_id text NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (rating IN ('cold', 'warm', 'hot')),
  CHECK (status IN ('new', 'working', 'qualified', 'unqualified', 'converted', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_leads_code ON crm.leads (code);
CREATE INDEX IF NOT EXISTS idx_crm_leads_company_name ON crm.leads (company_name);
CREATE INDEX IF NOT EXISTS idx_crm_leads_converted_account_id ON crm.leads (converted_account_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_converted_at ON crm.leads (converted_at);
CREATE INDEX IF NOT EXISTS idx_crm_leads_converted_contact_id ON crm.leads (converted_contact_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_converted_opportunity_id ON crm.leads (converted_opportunity_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_created_at ON crm.leads (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_leads_deleted_at ON crm.leads (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_leads_email ON crm.leads (email);
CREATE INDEX IF NOT EXISTS idx_crm_leads_email_hash ON crm.leads (email_hash);
CREATE INDEX IF NOT EXISTS idx_crm_leads_expected_close_date ON crm.leads (expected_close_date);
CREATE INDEX IF NOT EXISTS idx_crm_leads_first_name ON crm.leads (first_name);
CREATE INDEX IF NOT EXISTS idx_crm_leads_last_name ON crm.leads (last_name);
CREATE INDEX IF NOT EXISTS idx_crm_leads_owner_id ON crm.leads (owner_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_phone ON crm.leads (phone);
CREATE INDEX IF NOT EXISTS idx_crm_leads_phone_hash ON crm.leads (phone_hash);
CREATE INDEX IF NOT EXISTS idx_crm_leads_rating ON crm.leads (rating);
CREATE INDEX IF NOT EXISTS idx_crm_leads_score ON crm.leads (score);
CREATE INDEX IF NOT EXISTS idx_crm_leads_source ON crm.leads (source);
CREATE INDEX IF NOT EXISTS idx_crm_leads_status ON crm.leads (status);
CREATE INDEX IF NOT EXISTS idx_crm_leads_tenant ON crm.leads (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_tenant_id ON crm.leads (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_updated_at ON crm.leads (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_leads_tenant_id ON crm.leads (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_legal_entity_id ON crm.leads (legal_entity_id);

CREATE TABLE IF NOT EXISTS crm.leads_number_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value float8 NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_leads_number_values_tenant_id ON crm.leads_number_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_number_values_entity_id ON crm.leads_number_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_number_values_attribute_code ON crm.leads_number_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_leads_number_values_created_at ON crm.leads_number_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_leads_number_values_updated_at ON crm.leads_number_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_leads_number_values_entity_attr ON crm.leads_number_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.leads_string_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value varchar(4000) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_leads_string_values_tenant_id ON crm.leads_string_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_string_values_entity_id ON crm.leads_string_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_string_values_attribute_code ON crm.leads_string_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_leads_string_values_created_at ON crm.leads_string_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_leads_string_values_updated_at ON crm.leads_string_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_leads_string_values_entity_attr ON crm.leads_string_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.leads_date_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value varchar(80) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_leads_date_values_tenant_id ON crm.leads_date_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_date_values_entity_id ON crm.leads_date_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_date_values_attribute_code ON crm.leads_date_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_leads_date_values_created_at ON crm.leads_date_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_leads_date_values_updated_at ON crm.leads_date_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_leads_date_values_entity_attr ON crm.leads_date_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.leads_boolean_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value boolean NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_leads_boolean_values_tenant_id ON crm.leads_boolean_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_boolean_values_entity_id ON crm.leads_boolean_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_boolean_values_attribute_code ON crm.leads_boolean_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_leads_boolean_values_created_at ON crm.leads_boolean_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_leads_boolean_values_updated_at ON crm.leads_boolean_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_leads_boolean_values_entity_attr ON crm.leads_boolean_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.leads_json_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value jsonb NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_leads_json_values_tenant_id ON crm.leads_json_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_json_values_entity_id ON crm.leads_json_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_leads_json_values_attribute_code ON crm.leads_json_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_leads_json_values_created_at ON crm.leads_json_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_leads_json_values_updated_at ON crm.leads_json_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_leads_json_values_entity_attr ON crm.leads_json_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.notes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  body text,
  is_pinned boolean NOT NULL DEFAULT false,
  owner_id uuid NOT NULL,
  subject_id varchar(36) NOT NULL,
  subject_type varchar(32) NOT NULL,
  title varchar(240),
  visibility varchar(24) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (subject_type IN ('account', 'contact', 'lead', 'opportunity')),
  CHECK (visibility IN ('private', 'team', 'tenant')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_notes_created_at ON crm.notes (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_notes_deleted_at ON crm.notes (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_notes_is_pinned ON crm.notes (is_pinned);
CREATE INDEX IF NOT EXISTS idx_crm_notes_owner_id ON crm.notes (owner_id);
CREATE INDEX IF NOT EXISTS idx_crm_notes_subject_id ON crm.notes (subject_id);
CREATE INDEX IF NOT EXISTS idx_crm_notes_subject_type ON crm.notes (subject_type);
CREATE INDEX IF NOT EXISTS idx_crm_notes_tenant ON crm.notes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_notes_tenant_id ON crm.notes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_notes_updated_at ON crm.notes (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_notes_visibility ON crm.notes (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_notes_tenant_id ON crm.notes (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.opportunities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id varchar(36) NOT NULL,
  amount_minor bigint NOT NULL DEFAULT 0,
  closed_at timestamptz,
  code varchar(80) NOT NULL,
  currency_code varchar(3) NOT NULL DEFAULT 'USD',
  description text,
  expected_close_date timestamptz,
  lost_reason varchar(300),
  name varchar(240) NOT NULL,
  owner_id uuid,
  pipeline_id varchar(36) NOT NULL,
  probability numeric(5,4) NOT NULL DEFAULT 0,
  revision bigint NOT NULL DEFAULT 1,
  source_lead_id varchar(36),
  stage_id varchar(36) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'open',
  deleted_at timestamptz,
  legal_entity_id text NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('open', 'won', 'lost', 'cancelled', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_account_id ON crm.opportunities (account_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_closed_at ON crm.opportunities (closed_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_code ON crm.opportunities (code);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_created_at ON crm.opportunities (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_deleted_at ON crm.opportunities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_expected_close_date ON crm.opportunities (expected_close_date);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_name ON crm.opportunities (name);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_owner_id ON crm.opportunities (owner_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_pipeline_id ON crm.opportunities (pipeline_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_source_lead_id ON crm.opportunities (source_lead_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_stage_id ON crm.opportunities (stage_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_status ON crm.opportunities (status);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_tenant ON crm.opportunities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_tenant_id ON crm.opportunities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_updated_at ON crm.opportunities (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_opportunities_tenant_id ON crm.opportunities (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_legal_entity_id ON crm.opportunities (legal_entity_id);

CREATE TABLE IF NOT EXISTS crm.opportunities_number_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value float8 NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_number_values_tenant_id ON crm.opportunities_number_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_number_values_entity_id ON crm.opportunities_number_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_number_values_attribute_code ON crm.opportunities_number_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_number_values_created_at ON crm.opportunities_number_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_number_values_updated_at ON crm.opportunities_number_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_opportunities_number_values_entity_attr ON crm.opportunities_number_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.opportunities_string_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value varchar(4000) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_string_values_tenant_id ON crm.opportunities_string_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_string_values_entity_id ON crm.opportunities_string_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_string_values_attribute_code ON crm.opportunities_string_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_string_values_created_at ON crm.opportunities_string_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_string_values_updated_at ON crm.opportunities_string_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_opportunities_string_values_entity_attr ON crm.opportunities_string_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.opportunities_date_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value varchar(80) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_date_values_tenant_id ON crm.opportunities_date_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_date_values_entity_id ON crm.opportunities_date_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_date_values_attribute_code ON crm.opportunities_date_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_date_values_created_at ON crm.opportunities_date_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_date_values_updated_at ON crm.opportunities_date_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_opportunities_date_values_entity_attr ON crm.opportunities_date_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.opportunities_boolean_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value boolean NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_boolean_values_tenant_id ON crm.opportunities_boolean_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_boolean_values_entity_id ON crm.opportunities_boolean_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_boolean_values_attribute_code ON crm.opportunities_boolean_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_boolean_values_created_at ON crm.opportunities_boolean_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_boolean_values_updated_at ON crm.opportunities_boolean_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_opportunities_boolean_values_entity_attr ON crm.opportunities_boolean_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.opportunities_json_values (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  entity_id varchar(36) NOT NULL,
  attribute_code varchar(120) NOT NULL,
  value jsonb NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_json_values_tenant_id ON crm.opportunities_json_values (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_json_values_entity_id ON crm.opportunities_json_values (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_json_values_attribute_code ON crm.opportunities_json_values (attribute_code);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_json_values_created_at ON crm.opportunities_json_values (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunities_json_values_updated_at ON crm.opportunities_json_values (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_opportunities_json_values_entity_attr ON crm.opportunities_json_values (tenant_id, entity_id, attribute_code);

CREATE TABLE IF NOT EXISTS crm.opportunity_contact_roles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  contact_id varchar(36) NOT NULL,
  influence varchar(24) NOT NULL DEFAULT 'neutral',
  is_primary boolean NOT NULL DEFAULT false,
  opportunity_id varchar(36) NOT NULL,
  role varchar(120) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (influence IN ('champion', 'positive', 'neutral', 'negative', 'blocker')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_contact_id ON crm.opportunity_contact_roles (contact_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_created_at ON crm.opportunity_contact_roles (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_deleted_at ON crm.opportunity_contact_roles (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_influence ON crm.opportunity_contact_roles (influence);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_is_primary ON crm.opportunity_contact_roles (is_primary);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_opportunity_id ON crm.opportunity_contact_roles (opportunity_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_role ON crm.opportunity_contact_roles (role);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_tenant ON crm.opportunity_contact_roles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_tenant_id ON crm.opportunity_contact_roles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_contact_roles_updated_at ON crm.opportunity_contact_roles (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_opportunity_contact_roles_tenant_id ON crm.opportunity_contact_roles (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.opportunity_products (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_product_id varchar(120),
  currency_code varchar(3) NOT NULL DEFAULT 'USD',
  description text,
  discount_rate numeric(5,4) NOT NULL DEFAULT 0,
  name varchar(240) NOT NULL,
  opportunity_id varchar(36) NOT NULL,
  quantity numeric(18,4) NOT NULL DEFAULT 1,
  sku varchar(120),
  unit_price_minor bigint NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_products_catalog_product_id ON crm.opportunity_products (catalog_product_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_products_created_at ON crm.opportunity_products (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_products_deleted_at ON crm.opportunity_products (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_products_opportunity_id ON crm.opportunity_products (opportunity_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_products_sku ON crm.opportunity_products (sku);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_products_tenant ON crm.opportunity_products (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_products_tenant_id ON crm.opportunity_products (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_opportunity_products_updated_at ON crm.opportunity_products (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_opportunity_products_tenant_id ON crm.opportunity_products (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.outbox_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempts integer NOT NULL DEFAULT 0,
  available_at timestamptz NOT NULL,
  causation_id varchar(80),
  correlation_id varchar(80),
  dedupe_key varchar(180) NOT NULL,
  event_type varchar(120) NOT NULL,
  last_error text,
  payload_json jsonb NOT NULL,
  published_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'pending',
  subject_id varchar(36) NOT NULL,
  subject_type varchar(40) NOT NULL,
  deleted_at timestamptz,
  automation_attempts integer NOT NULL DEFAULT 0,
  automation_error text,
  automation_processed_at timestamptz,
  automation_status varchar(24) NOT NULL DEFAULT 'pending',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (automation_status IN ('pending', 'processing', 'completed', 'failed', 'dead_letter')),
  CHECK (status IN ('pending', 'processing', 'published', 'failed', 'dead_letter')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_available_at ON crm.outbox_events (available_at);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_causation_id ON crm.outbox_events (causation_id);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_correlation_id ON crm.outbox_events (correlation_id);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_created_at ON crm.outbox_events (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_dedupe_key ON crm.outbox_events (dedupe_key);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_deleted_at ON crm.outbox_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_event_type ON crm.outbox_events (event_type);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_published_at ON crm.outbox_events (published_at);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_status ON crm.outbox_events (status);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_subject_id ON crm.outbox_events (subject_id);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_subject_type ON crm.outbox_events (subject_type);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_tenant ON crm.outbox_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_tenant_id ON crm.outbox_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_updated_at ON crm.outbox_events (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_outbox_events_tenant_id ON crm.outbox_events (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_automation_processed_at ON crm.outbox_events (automation_processed_at);
CREATE INDEX IF NOT EXISTS idx_crm_outbox_events_automation_status ON crm.outbox_events (automation_status);

CREATE TABLE IF NOT EXISTS crm.pending_actions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(80) NOT NULL,
  applied_at timestamptz,
  idempotency_key varchar(180) NOT NULL,
  payload_json jsonb NOT NULL DEFAULT '{}',
  requested_by uuid NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'pending',
  subject_id varchar(36) NOT NULL,
  subject_resource varchar(32) NOT NULL,
  workflow_instance_id varchar(36),
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('pending', 'approved', 'rejected', 'applying', 'applied', 'failed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_action ON crm.pending_actions (action);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_applied_at ON crm.pending_actions (applied_at);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_created_at ON crm.pending_actions (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_deleted_at ON crm.pending_actions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_idempotency_key ON crm.pending_actions (idempotency_key);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_requested_by ON crm.pending_actions (requested_by);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_status ON crm.pending_actions (status);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_subject_id ON crm.pending_actions (subject_id);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_subject_resource ON crm.pending_actions (subject_resource);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_tenant ON crm.pending_actions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_tenant_id ON crm.pending_actions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_updated_at ON crm.pending_actions (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_pending_actions_workflow_instance_id ON crm.pending_actions (workflow_instance_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_pending_actions_tenant_id ON crm.pending_actions (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.pipelines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  is_default boolean NOT NULL DEFAULT false,
  name varchar(200) NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_code ON crm.pipelines (code);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_created_at ON crm.pipelines (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_deleted_at ON crm.pipelines (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_is_default ON crm.pipelines (is_default);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_name ON crm.pipelines (name);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_status ON crm.pipelines (status);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_tenant ON crm.pipelines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_tenant_id ON crm.pipelines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_updated_at ON crm.pipelines (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_pipelines_tenant_id ON crm.pipelines (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.pipeline_stages (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  entry_workflow_key varchar(140),
  exit_workflow_key varchar(140),
  name varchar(160) NOT NULL,
  pipeline_id varchar(36) NOT NULL,
  probability numeric(5,4) NOT NULL DEFAULT 0,
  requires_close_reason boolean NOT NULL DEFAULT false,
  sort_order integer NOT NULL DEFAULT 0,
  stage_type varchar(24) NOT NULL DEFAULT 'open',
  stale_after_days integer NOT NULL DEFAULT 30,
  status varchar(24) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (stage_type IN ('open', 'won', 'lost')),
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_code ON crm.pipeline_stages (code);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_created_at ON crm.pipeline_stages (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_deleted_at ON crm.pipeline_stages (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_pipeline_id ON crm.pipeline_stages (pipeline_id);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_sort_order ON crm.pipeline_stages (sort_order);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_stage_type ON crm.pipeline_stages (stage_type);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_status ON crm.pipeline_stages (status);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_tenant ON crm.pipeline_stages (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_tenant_id ON crm.pipeline_stages (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_pipeline_stages_updated_at ON crm.pipeline_stages (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_pipeline_stages_tenant_id ON crm.pipeline_stages (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.privacy_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  completed_at timestamptz,
  contact_id varchar(36) NOT NULL,
  legal_hold boolean NOT NULL DEFAULT false,
  reason text,
  request_type varchar(24) NOT NULL,
  requested_at timestamptz NOT NULL,
  requested_by uuid NOT NULL,
  result_json jsonb NOT NULL DEFAULT '{}',
  revision bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'pending',
  workflow_instance_id varchar(36),
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (request_type IN ('access', 'export', 'correct', 'erase', 'restrict')),
  CHECK (status IN ('pending', 'approval_pending', 'approved', 'processing', 'completed', 'rejected', 'failed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_completed_at ON crm.privacy_requests (completed_at);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_contact_id ON crm.privacy_requests (contact_id);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_created_at ON crm.privacy_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_deleted_at ON crm.privacy_requests (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_legal_hold ON crm.privacy_requests (legal_hold);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_request_type ON crm.privacy_requests (request_type);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_requested_at ON crm.privacy_requests (requested_at);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_requested_by ON crm.privacy_requests (requested_by);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_status ON crm.privacy_requests (status);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_tenant ON crm.privacy_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_tenant_id ON crm.privacy_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_updated_at ON crm.privacy_requests (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_privacy_requests_workflow_instance_id ON crm.privacy_requests (workflow_instance_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_privacy_requests_tenant_id ON crm.privacy_requests (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.tags (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  color varchar(20),
  description text,
  name varchar(120) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_tags_code ON crm.tags (code);
CREATE INDEX IF NOT EXISTS idx_crm_tags_created_at ON crm.tags (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_tags_deleted_at ON crm.tags (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_tags_name ON crm.tags (name);
CREATE INDEX IF NOT EXISTS idx_crm_tags_status ON crm.tags (status);
CREATE INDEX IF NOT EXISTS idx_crm_tags_tenant ON crm.tags (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_tags_tenant_id ON crm.tags (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_tags_updated_at ON crm.tags (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_tags_tenant_id ON crm.tags (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.tag_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  subject_id varchar(36) NOT NULL,
  subject_type varchar(32) NOT NULL,
  tag_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (subject_type IN ('account', 'contact', 'lead', 'opportunity')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_tag_assignments_created_at ON crm.tag_assignments (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_tag_assignments_deleted_at ON crm.tag_assignments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_tag_assignments_subject_id ON crm.tag_assignments (subject_id);
CREATE INDEX IF NOT EXISTS idx_crm_tag_assignments_subject_type ON crm.tag_assignments (subject_type);
CREATE INDEX IF NOT EXISTS idx_crm_tag_assignments_tag_id ON crm.tag_assignments (tag_id);
CREATE INDEX IF NOT EXISTS idx_crm_tag_assignments_tenant ON crm.tag_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_tag_assignments_tenant_id ON crm.tag_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_tag_assignments_updated_at ON crm.tag_assignments (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_tag_assignments_tenant_id ON crm.tag_assignments (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.tasks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  automation_rule_id varchar(36),
  completed_at timestamptz,
  description text,
  due_at timestamptz,
  owner_id uuid NOT NULL,
  priority varchar(16) NOT NULL DEFAULT 'normal',
  revision bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'open',
  subject_id varchar(36) NOT NULL,
  subject_type varchar(32) NOT NULL,
  title varchar(240) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
  CHECK (status IN ('open', 'in_progress', 'completed', 'cancelled', 'archived')),
  CHECK (subject_type IN ('account', 'contact', 'lead', 'opportunity')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_automation_rule_id ON crm.tasks (automation_rule_id);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_completed_at ON crm.tasks (completed_at);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_created_at ON crm.tasks (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_deleted_at ON crm.tasks (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_due_at ON crm.tasks (due_at);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_owner_id ON crm.tasks (owner_id);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_priority ON crm.tasks (priority);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_status ON crm.tasks (status);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_subject_id ON crm.tasks (subject_id);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_subject_type ON crm.tasks (subject_type);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_tenant ON crm.tasks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_tenant_id ON crm.tasks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_tasks_updated_at ON crm.tasks (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_tasks_tenant_id ON crm.tasks (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.workflow_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(80) NOT NULL,
  code varchar(100) NOT NULL,
  condition_json jsonb NOT NULL DEFAULT '{}',
  name varchar(200) NOT NULL,
  priority integer NOT NULL DEFAULT 100,
  revision bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'active',
  subject_resource varchar(32) NOT NULL,
  workflow_key varchar(140) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  organization_id uuid NOT NULL,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (subject_resource IN ('account', 'contact', 'lead', 'opportunity', 'privacy_request')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_action ON crm.workflow_bindings (action);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_code ON crm.workflow_bindings (code);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_created_at ON crm.workflow_bindings (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_deleted_at ON crm.workflow_bindings (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_priority ON crm.workflow_bindings (priority);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_status ON crm.workflow_bindings (status);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_subject_resource ON crm.workflow_bindings (subject_resource);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_tenant ON crm.workflow_bindings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_tenant_id ON crm.workflow_bindings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_updated_at ON crm.workflow_bindings (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_workflow_bindings_workflow_key ON crm.workflow_bindings (workflow_key);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_workflow_bindings_tenant_id ON crm.workflow_bindings (id, tenant_id);

CREATE TABLE IF NOT EXISTS crm.idempotency_keys (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idempotency_key varchar(180) NOT NULL,
  operation varchar(120) NOT NULL,
  request_hash varchar(64) NOT NULL,
  response_json jsonb NOT NULL DEFAULT '{}',
  subject_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_idempotency_keys_created_at ON crm.idempotency_keys (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_idempotency_keys_deleted_at ON crm.idempotency_keys (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_idempotency_keys_idempotency_key ON crm.idempotency_keys (idempotency_key);
CREATE INDEX IF NOT EXISTS idx_crm_idempotency_keys_operation ON crm.idempotency_keys (operation);
CREATE INDEX IF NOT EXISTS idx_crm_idempotency_keys_subject_id ON crm.idempotency_keys (subject_id);
CREATE INDEX IF NOT EXISTS idx_crm_idempotency_keys_tenant ON crm.idempotency_keys (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_idempotency_keys_tenant_id ON crm.idempotency_keys (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_idempotency_keys_updated_at ON crm.idempotency_keys (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_idempotency_keys_tenant_id ON crm.idempotency_keys (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_idempotency_keys_tenant_operation_key ON crm.idempotency_keys (tenant_id, operation, idempotency_key);

CREATE TABLE IF NOT EXISTS crm.entities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  entity_type varchar(64) NOT NULL,
  entity_id varchar(36) NOT NULL,
  display_label varchar(240),
  record_status varchar(24) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (record_status IN ('ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_entities_tenant_type_entity_id ON crm.entities (tenant_id, entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_entities_entity_id ON crm.entities (entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_entities_entity_type ON crm.entities (entity_type);
CREATE INDEX IF NOT EXISTS idx_crm_entities_record_status ON crm.entities (record_status);
CREATE INDEX IF NOT EXISTS idx_crm_entities_tenant_id ON crm.entities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_entities_updated_at ON crm.entities (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_entities_deleted_at ON crm.entities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_entities_display_label ON crm.entities (display_label);
CREATE INDEX IF NOT EXISTS idx_crm_entities_tenant ON crm.entities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_entities_created_at ON crm.entities (created_at);

CREATE TABLE IF NOT EXISTS crm.external_identities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  crm_entity_id varchar(36) NOT NULL,
  provider varchar(80) NOT NULL,
  external_object_type varchar(80) NOT NULL,
  external_id varchar(255) NOT NULL,
  external_url varchar(500),
  first_seen_at timestamptz NOT NULL,
  last_seen_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'STALE', 'DELETED', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_external_identities_provider_object_ref ON crm.external_identities (tenant_id, provider, external_object_type, external_id);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_crm_entity_id ON crm.external_identities (crm_entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_tenant_id ON crm.external_identities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_status ON crm.external_identities (status);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_last_seen_at ON crm.external_identities (last_seen_at);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_deleted_at ON crm.external_identities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_external_id ON crm.external_identities (external_id);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_external_object_type ON crm.external_identities (external_object_type);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_provider ON crm.external_identities (provider);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_tenant ON crm.external_identities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_created_at ON crm.external_identities (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_external_identities_updated_at ON crm.external_identities (updated_at);

CREATE TABLE IF NOT EXISTS crm.record_aliases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  crm_entity_id varchar(36) NOT NULL,
  alias_type varchar(80) NOT NULL,
  alias_value varchar(255) NOT NULL,
  normalized_value varchar(255) NOT NULL,
  source varchar(120),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  is_primary boolean NOT NULL DEFAULT false,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_record_aliases_entity_alias_key ON crm.record_aliases (tenant_id, crm_entity_id, alias_type, alias_value);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_crm_entity_id ON crm.record_aliases (crm_entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_effective_from_to ON crm.record_aliases (effective_from, effective_to);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_tenant_id ON crm.record_aliases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_alias_type ON crm.record_aliases (alias_type);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_alias_value ON crm.record_aliases (alias_value);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_deleted_at ON crm.record_aliases (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_normalized_value ON crm.record_aliases (normalized_value);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_tenant ON crm.record_aliases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_created_at ON crm.record_aliases (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_record_aliases_updated_at ON crm.record_aliases (updated_at);

CREATE TABLE IF NOT EXISTS crm.record_ownership_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  crm_entity_id varchar(36) NOT NULL,
  owner_type varchar(64) NOT NULL,
  owner_ref_id varchar(80) NOT NULL,
  assignment_rule_version_id varchar(36),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  change_reason varchar(300),
  changed_by varchar(80),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_crm_entity_id ON crm.record_ownership_history (crm_entity_id);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_effective_from_to ON crm.record_ownership_history (tenant_id, crm_entity_id, effective_from, effective_to);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_owner_ref ON crm.record_ownership_history (tenant_id, owner_type, owner_ref_id);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_assignment_rule_version_id ON crm.record_ownership_history (assignment_rule_version_id);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_deleted_at ON crm.record_ownership_history (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_owner_ref_id ON crm.record_ownership_history (owner_ref_id);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_owner_type ON crm.record_ownership_history (owner_type);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_tenant ON crm.record_ownership_history (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_created_at ON crm.record_ownership_history (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_record_ownership_history_updated_at ON crm.record_ownership_history (updated_at);

CREATE TABLE IF NOT EXISTS crm.customer_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  organization_id text NOT NULL,
  code varchar(80) NOT NULL,
  name varchar(240) NOT NULL,
  legal_name varchar(240) NOT NULL,
  account_type varchar(32) NOT NULL DEFAULT 'customer' CHECK (account_type IN ('prospect','customer','partner','vendor','other')),
  customer_classification varchar(8) NOT NULL CHECK (customer_classification IN ('b2b','b2c')),
  status varchar(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive','archived')),
  owner_id uuid,
  parent_account_id uuid,
  website varchar(500),
  domain varchar(253),
  industry varchar(120),
  employee_count integer,
  annual_revenue_minor bigint,
  currency_code varchar(3) NOT NULL,
  billing_address jsonb,
  shipping_address jsonb,
  description text,
  revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
  deleted_at timestamptz,
  CONSTRAINT uq_crm_customer_accounts_code_tenant_id UNIQUE (tenant_id, code),
  CONSTRAINT uq_crm_customer_accounts_id_tenant_id UNIQUE (tenant_id, id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_phase1b_crm_accounts_tenant_status ON crm.customer_accounts (tenant_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_phase1b_crm_accounts_domain ON crm.customer_accounts (tenant_id, lower(domain)) WHERE domain IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_crm_customer_accounts_created_at ON crm.customer_accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_accounts_updated_at ON crm.customer_accounts (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_accounts_deleted_at ON crm.customer_accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_accounts_parent ON crm.customer_accounts (tenant_id, parent_account_id);

CREATE TABLE IF NOT EXISTS crm.customer_contacts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  organization_id text NOT NULL,
  code varchar(80) NOT NULL,
  first_name varchar(120) NOT NULL,
  last_name varchar(120),
  display_name varchar(240) NOT NULL,
  email varchar(320),
  phone varchar(40),
  email_hash varchar(64),
  phone_hash varchar(64),
  job_title varchar(180),
  department varchar(160),
  owner_id uuid,
  status varchar(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive','anonymized','archived')),
  preferred_language varchar(20),
  timezone varchar(80),
  do_not_contact boolean NOT NULL DEFAULT false,
  address jsonb,
  description text,
  revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
  deleted_at timestamptz,
  CONSTRAINT uq_crm_customer_contacts_code_tenant_id UNIQUE (tenant_id, code),
  CONSTRAINT uq_crm_customer_contacts_id_tenant_id UNIQUE (tenant_id, id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_phase1b_crm_contacts_tenant_status ON crm.customer_contacts (tenant_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_contacts_created_at ON crm.customer_contacts (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_contacts_updated_at ON crm.customer_contacts (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_contacts_deleted_at ON crm.customer_contacts (deleted_at);

CREATE TABLE IF NOT EXISTS crm.customer_account_contacts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id uuid NOT NULL,
  contact_id uuid NOT NULL,
  role varchar(120),
  is_primary boolean NOT NULL DEFAULT false,
  started_at timestamptz,
  ended_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive','archived')),
  deleted_at timestamptz,
  CONSTRAINT uq_crm_customer_account_contacts_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_crm_customer_account_contacts_account_id_contact_id_tenant_id UNIQUE (tenant_id, account_id, contact_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_customer_account_contacts_tenant ON crm.customer_account_contacts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_customer_account_contacts_created_at ON crm.customer_account_contacts (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_account_contacts_updated_at ON crm.customer_account_contacts (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_account_contacts_deleted_at ON crm.customer_account_contacts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_crm_customer_account_contacts_account ON crm.customer_account_contacts (tenant_id, account_id);
CREATE INDEX IF NOT EXISTS idx_crm_customer_account_contacts_contact ON crm.customer_account_contacts (tenant_id, contact_id);

CREATE TABLE IF NOT EXISTS crm.contact_points (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  contact_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('email','phone','address')),
  usage text NOT NULL,
  value_ciphertext text NOT NULL,
  value_hash varchar(64) NOT NULL,
  masked_value text NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  communication_ref text NOT NULL,
  lifecycle text NOT NULL DEFAULT 'active',
  locale varchar(20) NOT NULL DEFAULT 'en-US',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_crm_contact_points_contact_id_tenant_id_usage UNIQUE (tenant_id, contact_id, usage),
  CONSTRAINT uq_crm_contact_points_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (lifecycle IN ('active','suspended','revoked')),
  CHECK (version > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_contact_points_dedupe ON crm.contact_points (tenant_id, kind, value_hash);
CREATE INDEX IF NOT EXISTS idx_crm_contact_points_created_at ON crm.contact_points (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_contact_points_updated_at ON crm.contact_points (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_contact_points_contact ON crm.contact_points (tenant_id, contact_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_crm_contact_points_communication_ref ON crm.contact_points (tenant_id, communication_ref);

CREATE TABLE IF NOT EXISTS crm.contact_point_verifications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  contact_point_id uuid NOT NULL,
  ref text NOT NULL,
  source_version text NOT NULL,
  evidence_digest varchar(64) NOT NULL,
  expires_at timestamptz,
  revoked_at timestamptz,
  CONSTRAINT uq_crm_contact_point_verifications_contact_point_id_ref_source_version_tenant_id UNIQUE (tenant_id, contact_point_id, ref, source_version),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_contact_point_verifications_tenant ON crm.contact_point_verifications (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_contact_point_verifications_created_at ON crm.contact_point_verifications (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_contact_point_verifications_point ON crm.contact_point_verifications (tenant_id, contact_point_id);

CREATE TABLE IF NOT EXISTS crm.consent_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  contact_point_id uuid NOT NULL,
  ref text NOT NULL,
  source_version text NOT NULL,
  evidence_digest varchar(64) NOT NULL,
  purpose text NOT NULL DEFAULT 'commerce_transactional',
  service_audience text NOT NULL DEFAULT 'notification-api',
  channel text NOT NULL DEFAULT 'email',
  status text NOT NULL DEFAULT 'granted',
  effective_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz,
  CONSTRAINT uq_crm_consent_refs_contact_point_id_ref_source_version_tenant_id UNIQUE (tenant_id, contact_point_id, ref, source_version),
  CHECK (status IN ('granted','withdrawn','expired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_consent_refs_tenant ON crm.consent_refs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_consent_refs_created_at ON crm.consent_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_consent_refs_point ON crm.consent_refs (tenant_id, contact_point_id);
CREATE INDEX IF NOT EXISTS idx_crm_consent_resolution ON crm.consent_refs (tenant_id, contact_point_id, purpose, service_audience, channel, status, effective_at);

CREATE TABLE IF NOT EXISTS crm.customers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id uuid NOT NULL,
  primary_contact_id uuid NOT NULL,
  classification varchar(8) NOT NULL CHECK (classification IN ('b2b','b2c')),
  status text NOT NULL CHECK (status IN ('active','pending_duplicate_review','suspended','closed','merged')),
  billing_contact_point_id uuid NOT NULL,
  shipping_contact_point_id uuid NOT NULL,
  credit_profile_ref text NOT NULL DEFAULT '',
  credit_profile_version text NOT NULL DEFAULT '',
  credit_profile_digest varchar(64) NOT NULL DEFAULT '',
  merged_into_customer_id uuid,
  aggregate_version bigint NOT NULL DEFAULT 1 CHECK (aggregate_version > 0),
  billing_account_ref uuid,
  billing_account_version varchar(64) NOT NULL DEFAULT '',
  billing_account_digest varchar(128) NOT NULL DEFAULT '',
  CONSTRAINT uq_crm_customers_account_id_tenant_id UNIQUE (tenant_id, account_id),
  CONSTRAINT uq_crm_customers_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (
    (billing_account_ref IS NULL AND billing_account_version = '' AND billing_account_digest = '') OR
    (billing_account_ref IS NOT NULL AND substring(billing_account_ref::text from 15 for 1) = '7' AND billing_account_version <> '' AND billing_account_digest <> '')
  ),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_customers_commerce ON crm.customers (tenant_id, status, classification, created_at);
CREATE INDEX IF NOT EXISTS idx_crm_customers_created_at ON crm.customers (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_customers_updated_at ON crm.customers (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_customers_account ON crm.customers (tenant_id, account_id);
CREATE INDEX IF NOT EXISTS idx_crm_customers_primary_contact ON crm.customers (tenant_id, primary_contact_id);
CREATE INDEX IF NOT EXISTS idx_crm_customers_billing_point ON crm.customers (tenant_id, billing_contact_point_id);
CREATE INDEX IF NOT EXISTS idx_crm_customers_shipping_point ON crm.customers (tenant_id, shipping_contact_point_id);
CREATE INDEX IF NOT EXISTS idx_crm_customers_merged_into ON crm.customers (tenant_id, merged_into_customer_id);
CREATE INDEX IF NOT EXISTS idx_crm_customers_billing_account ON crm.customers (tenant_id, billing_account_ref) WHERE billing_account_ref IS NOT NULL;

CREATE TABLE IF NOT EXISTS crm.customer_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  customer_id uuid NOT NULL,
  aggregate_version bigint NOT NULL,
  digest varchar(64) NOT NULL,
  payload jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
  published_at timestamptz NOT NULL,
  CONSTRAINT uq_crm_customer_snapshots_aggregate_version_customer_id_tenant_id UNIQUE (tenant_id, customer_id, aggregate_version),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_customer_snapshots_tenant ON crm.customer_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_customer_snapshots_customer ON crm.customer_snapshots (tenant_id, customer_id);

CREATE TABLE IF NOT EXISTS crm.duplicate_candidates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  candidate_customer_id uuid NOT NULL,
  existing_customer_id uuid NOT NULL,
  match_type text NOT NULL,
  confidence integer NOT NULL CHECK (confidence BETWEEN 0 AND 100),
  evidence_digest varchar(64) NOT NULL,
  status text NOT NULL CHECK (status IN ('pending','decided')),
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  CONSTRAINT uq_crm_duplicate_candidates_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_crm_duplicate_candidates_candidate_customer_id_existing_customer_id_match_type_tenant_id UNIQUE (tenant_id, candidate_customer_id, existing_customer_id, match_type),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_candidates_tenant ON crm.duplicate_candidates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_candidates_created_at ON crm.duplicate_candidates (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_candidates_updated_at ON crm.duplicate_candidates (updated_at);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_candidates_candidate ON crm.duplicate_candidates (tenant_id, candidate_customer_id);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_candidates_existing ON crm.duplicate_candidates (tenant_id, existing_customer_id);

CREATE TABLE IF NOT EXISTS crm.duplicate_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  candidate_id uuid NOT NULL,
  decision text NOT NULL CHECK (decision IN ('distinct','merge')),
  winner_customer_id uuid,
  reason_code text NOT NULL,
  workflow_decision_ref text NOT NULL,
  workflow_decision_version text NOT NULL,
  workflow_decision_digest varchar(64) NOT NULL,
  human_reviewer_ref text NOT NULL,
  decided_by text NOT NULL,
  CONSTRAINT uq_crm_duplicate_decisions_candidate_id_tenant_id UNIQUE (tenant_id, candidate_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_decisions_tenant ON crm.duplicate_decisions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_decisions_created_at ON crm.duplicate_decisions (created_at);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_decisions_candidate ON crm.duplicate_decisions (tenant_id, candidate_id);
CREATE INDEX IF NOT EXISTS idx_crm_duplicate_decisions_winner ON crm.duplicate_decisions (tenant_id, winner_customer_id);

CREATE TABLE IF NOT EXISTS crm.merge_records (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  winner_customer_id uuid NOT NULL,
  loser_customer_id uuid NOT NULL,
  decision_id uuid NOT NULL,
  evidence_digest varchar(64) NOT NULL,
  merged_by text NOT NULL,
  merged_at timestamptz NOT NULL,
  CONSTRAINT uq_crm_merge_records_loser_customer_id_tenant_id UNIQUE (tenant_id, loser_customer_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_merge_records_tenant ON crm.merge_records (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_merge_records_winner ON crm.merge_records (tenant_id, winner_customer_id);
CREATE INDEX IF NOT EXISTS idx_crm_merge_records_loser ON crm.merge_records (tenant_id, loser_customer_id);
CREATE INDEX IF NOT EXISTS idx_crm_merge_records_decision ON crm.merge_records (decision_id);

CREATE TABLE IF NOT EXISTS crm.customer_import_reviews (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  document_ref text NOT NULL,
  document_version text NOT NULL,
  document_digest varchar(64) NOT NULL,
  ai_proposal_ref text NOT NULL,
  ai_proposal_version text NOT NULL,
  ai_proposal_digest varchar(64) NOT NULL,
  workflow_decision_ref text NOT NULL,
  workflow_decision_version text NOT NULL,
  workflow_decision_digest varchar(64) NOT NULL,
  model_version text NOT NULL,
  prompt_version text NOT NULL,
  safety_policy_version text NOT NULL,
  human_reviewer_ref text NOT NULL,
  accepted_by text NOT NULL,
  accepted_at timestamptz NOT NULL,
  customer_count integer NOT NULL CHECK (customer_count > 0),
  pending_duplicate_count integer NOT NULL CHECK (pending_duplicate_count >= 0),
  CONSTRAINT uq_crm_customer_import_reviews_ai_proposal_ref_ai_proposal_version_tenant_id UNIQUE (tenant_id, ai_proposal_ref, ai_proposal_version),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crm_customer_import_reviews_tenant ON crm.customer_import_reviews (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_customer_import_reviews_created_at ON crm.customer_import_reviews (created_at);
