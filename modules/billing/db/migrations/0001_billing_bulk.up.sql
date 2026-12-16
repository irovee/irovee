-- Pilot OSS DDL for billing: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS billing;

CREATE TABLE IF NOT EXISTS billing.account_holds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_account_holds_tenant ON billing.account_holds (tenant_id);

CREATE TABLE IF NOT EXISTS billing.accounting_mappings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_accounting_mappings_tenant ON billing.accounting_mappings (tenant_id);

CREATE TABLE IF NOT EXISTS billing.account_relationships (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_account_relationships_tenant ON billing.account_relationships (tenant_id);

CREATE TABLE IF NOT EXISTS billing.accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_accounts_tenant ON billing.accounts (tenant_id);

CREATE TABLE IF NOT EXISTS billing.account_status_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_account_status_history_tenant ON billing.account_status_history (tenant_id);

CREATE TABLE IF NOT EXISTS billing.aging_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  billing_account_ref varchar(255),
  currency_code char(3),
  as_of_date date,
  current_minor bigint,
  days_1_30_minor bigint,
  days_31_60_minor bigint,
  days_61_90_minor bigint,
  days_over_90_minor bigint,
  total_due_minor bigint,
  source_digest char(64),
  status varchar(32),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_aging_snapshots_tenant ON billing.aging_snapshots (tenant_id);

CREATE TABLE IF NOT EXISTS billing.allocation_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_allocation_rules_tenant ON billing.allocation_rules (tenant_id);

CREATE TABLE IF NOT EXISTS billing.amount_rounding_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_amount_rounding_policies_tenant ON billing.amount_rounding_policies (tenant_id);

CREATE TABLE IF NOT EXISTS billing.arrangements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_arrangements_tenant ON billing.arrangements (tenant_id);

CREATE TABLE IF NOT EXISTS billing.arrangement_scopes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_arrangement_scopes_tenant ON billing.arrangement_scopes (tenant_id);

CREATE TABLE IF NOT EXISTS billing.customers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  billing_country varchar(2) NOT NULL,
  customer_key varchar(120) NOT NULL,
  customer_type varchar(32) NOT NULL DEFAULT 'organization',
  display_name varchar(200) NOT NULL,
  email varchar(320),
  external_refs jsonb NOT NULL DEFAULT '{}',
  status varchar(32) NOT NULL DEFAULT 'active',
  tax_identifier varchar(120),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  auth_subject_id uuid,
  CHECK (customer_type IN ('individual', 'organization')),
  CHECK (status IN ('active', 'delinquent', 'suspended', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_customers_tenant ON billing.customers (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_customers_id_tenant ON billing.customers (id, tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  consumed_quantity numeric(20,6) NOT NULL DEFAULT 0,
  effective_from timestamptz,
  effective_until timestamptz,
  entitlement_key varchar(180) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'active',
  subscription_id uuid NOT NULL,
  value_json jsonb NOT NULL DEFAULT '{}',
  value_type varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'suspended', 'expired', 'revoked')),
  CHECK (value_type IN ('boolean', 'quantity', 'text', 'json')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_entitlements_tenant ON billing.entitlements (tenant_id);

CREATE TABLE IF NOT EXISTS billing.plans (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_product_id uuid NOT NULL,
  description text,
  name varchar(200) NOT NULL,
  plan_key varchar(120) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plans_tenant ON billing.plans (tenant_id);

CREATE TABLE IF NOT EXISTS billing.plan_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  billing_interval varchar(32) NOT NULL,
  effective_from timestamptz,
  effective_until timestamptz,
  entitlement_template jsonb NOT NULL DEFAULT '{}',
  interval_count integer NOT NULL DEFAULT 1,
  plan_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  trial_days integer NOT NULL DEFAULT 0,
  version integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (billing_interval IN ('one_time', 'day', 'week', 'month', 'year', 'custom')),
  CHECK (status IN ('draft', 'published', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_plan_versions_id_tenant ON billing.plan_versions (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_plan_versions_tenant ON billing.plan_versions (tenant_id);

CREATE TABLE IF NOT EXISTS billing.prices (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from timestamptz,
  effective_until timestamptz,
  package_size integer NOT NULL DEFAULT 1,
  plan_version_id uuid NOT NULL,
  price_book_id uuid NOT NULL,
  price_key varchar(120) NOT NULL,
  pricing_model varchar(32) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  tiers jsonb NOT NULL DEFAULT '[]',
  unit_amount_minor bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (pricing_model IN ('flat', 'per_unit', 'package', 'volume', 'graduated')),
  CHECK (status IN ('draft', 'published', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_prices_tenant ON billing.prices (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscriptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  beneficiary_ref varchar(160),
  billing_customer_id uuid NOT NULL,
  cancel_at_period_end boolean NOT NULL DEFAULT false,
  currency varchar(3) NOT NULL,
  current_period_end timestamptz,
  current_period_start timestamptz,
  merchant_account_ref varchar(160) NOT NULL,
  merchant_mode varchar(32) NOT NULL DEFAULT 'tenant_direct',
  status varchar(32) NOT NULL DEFAULT 'trialing',
  subscription_key varchar(120) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  commercial_snapshot jsonb NOT NULL DEFAULT '{}',
  entitlement_snapshot jsonb NOT NULL DEFAULT '{}',
  offer_version_ref uuid,
  CHECK (merchant_mode IN ('tenant_direct', 'platform_merchant')),
  CHECK (status IN ('trialing', 'active', 'past_due', 'paused', 'canceled', 'expired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_subscriptions_tenant ON billing.subscriptions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_subscriptions_id_tenant ON billing.subscriptions (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_subscriptions_offer_version_ref_tenant_id ON billing.subscriptions (offer_version_ref, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_subscription_key ON billing.subscriptions (tenant_id, subscription_key);

CREATE TABLE IF NOT EXISTS billing.subscription_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  included_quantity numeric(20,6) NOT NULL DEFAULT 0,
  metadata_json jsonb NOT NULL DEFAULT '{}',
  plan_version_id uuid NOT NULL,
  price_id uuid NOT NULL,
  quantity numeric(20,6) NOT NULL DEFAULT 1,
  subscription_id uuid NOT NULL,
  usage_meter_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_subscription_items_tenant ON billing.subscription_items (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_subscription_items_id_tenant ON billing.subscription_items (id, tenant_id);

CREATE TABLE IF NOT EXISTS billing.usage_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  dimensions jsonb NOT NULL DEFAULT '{}',
  idempotency_key varchar(160) NOT NULL,
  meter_id uuid NOT NULL,
  occurred_at timestamptz NOT NULL,
  quantity numeric(20,6) NOT NULL,
  source_module varchar(80) NOT NULL,
  source_reference varchar(160) NOT NULL,
  subscription_item_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  customer_ref varchar(160) NOT NULL,
  license_period_key varchar(80) NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_usage_events_tenant ON billing.usage_events (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_licensed_usage_period ON billing.usage_events (tenant_id, customer_ref, license_period_key, meter_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_usage_events_id_tenant ON billing.usage_events (id, tenant_id);

CREATE TABLE IF NOT EXISTS billing.usage_meters (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  aggregation varchar(32) NOT NULL,
  event_type varchar(160) NOT NULL,
  meter_key varchar(120) NOT NULL,
  name varchar(200) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'active',
  unit varchar(80) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (aggregation IN ('sum', 'count', 'maximum', 'last')),
  CHECK (status IN ('active', 'disabled', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_usage_meters_tenant ON billing.usage_meters (tenant_id);

CREATE TABLE IF NOT EXISTS billing.business_units (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_business_units_tenant ON billing.business_units (tenant_id);

CREATE TABLE IF NOT EXISTS billing.calendar_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_calendar_bindings_tenant ON billing.calendar_bindings (tenant_id);

CREATE TABLE IF NOT EXISTS billing.collection_cases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_collection_cases_tenant ON billing.collection_cases (tenant_id);

CREATE TABLE IF NOT EXISTS billing.collection_case_status_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_collection_case_status_history_tenant ON billing.collection_case_status_history (tenant_id);

CREATE TABLE IF NOT EXISTS billing.credit_notes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_credit_notes_code ON billing.credit_notes (code);
CREATE INDEX IF NOT EXISTS idx_credit_notes_tenant ON billing.credit_notes (tenant_id);

CREATE TABLE IF NOT EXISTS billing.credit_note_applications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_credit_note_applications_tenant ON billing.credit_note_applications (tenant_id);

CREATE TABLE IF NOT EXISTS billing.credit_note_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_credit_note_lines_tenant ON billing.credit_note_lines (tenant_id);

CREATE TABLE IF NOT EXISTS billing.customer_balance_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_customer_balance_snapshots_tenant ON billing.customer_balance_snapshots (tenant_id);

CREATE TABLE IF NOT EXISTS billing.customer_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_customer_snapshots_tenant ON billing.customer_snapshots (tenant_id);

CREATE TABLE IF NOT EXISTS billing.customer_statements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  billing_account_ref varchar(255),
  agreement_version_id uuid,
  charges_minor integer NOT NULL DEFAULT 0,
  closing_minor integer NOT NULL DEFAULT 0,
  credits_minor integer NOT NULL DEFAULT 0,
  currency_code varchar(3) NOT NULL,
  document_ref varchar(240),
  generated_at timestamptz NOT NULL,
  invoice_ref varchar(160),
  opening_minor integer NOT NULL DEFAULT 0,
  partner_ref varchar(160),
  payments_minor integer NOT NULL DEFAULT 0,
  period_end timestamptz NOT NULL,
  period_start timestamptz NOT NULL,
  retail_reconciliation_digest varchar(64),
  source_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'generated',
  wholesale_reconciliation_digest varchar(64),
  command_id uuid,
  CHECK (status IN ('generated', 'issued', 'superseded')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_customer_statements_tenant ON billing.customer_statements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_customer_statements_agreement_version_id_tenant_id ON billing.customer_statements (agreement_version_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_wholesale_statement_command ON billing.customer_statements (tenant_id, command_id);

CREATE TABLE IF NOT EXISTS billing.customer_tax_registration_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_customer_tax_registration_refs_tenant ON billing.customer_tax_registration_refs (tenant_id);

CREATE TABLE IF NOT EXISTS billing.cycle_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_cycle_assignments_tenant ON billing.cycle_assignments (tenant_id);

CREATE TABLE IF NOT EXISTS billing.cycles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_cycles_tenant ON billing.cycles (tenant_id);

CREATE TABLE IF NOT EXISTS billing.data_quality_issues (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_data_quality_issues_tenant ON billing.data_quality_issues (tenant_id);

CREATE TABLE IF NOT EXISTS billing.data_quality_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_data_quality_rules_tenant ON billing.data_quality_rules (tenant_id);

CREATE TABLE IF NOT EXISTS billing.data_quality_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_data_quality_runs_tenant ON billing.data_quality_runs (tenant_id);

CREATE TABLE IF NOT EXISTS billing.debit_notes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_debit_notes_code ON billing.debit_notes (code);
CREATE INDEX IF NOT EXISTS idx_debit_notes_tenant ON billing.debit_notes (tenant_id);

CREATE TABLE IF NOT EXISTS billing.debit_note_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_debit_note_lines_tenant ON billing.debit_note_lines (tenant_id);

CREATE TABLE IF NOT EXISTS billing.document_voids (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_voids_tenant ON billing.document_voids (tenant_id);

CREATE TABLE IF NOT EXISTS billing.dunning_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  code varchar(64),
  status varchar(32),
  active_version_id uuid,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_dunning_policies_tenant ON billing.dunning_policies (tenant_id);

CREATE TABLE IF NOT EXISTS billing.dunning_policy_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  policy_id uuid,
  version bigint,
  effective_from timestamptz,
  effective_to timestamptz,
  grace_days integer,
  minimum_due_minor bigint,
  workflow_definition_ref varchar(255),
  notification_template_ref varchar(255),
  status varchar(32),
  policy_digest char(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_dunning_policy_versions_tenant ON billing.dunning_policy_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_dunning_policy_version ON billing.dunning_policy_versions (tenant_id, policy_id, version);
CREATE INDEX IF NOT EXISTS idx_dunning_policy_effective_lookup ON billing.dunning_policy_versions (tenant_id, status, effective_from, version);

CREATE TABLE IF NOT EXISTS billing.dunning_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  policy_version_id uuid,
  as_of_date date,
  status varchar(32),
  source_digest char(64),
  started_at timestamptz,
  completed_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_dunning_runs_tenant ON billing.dunning_runs (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_dunning_run_replay ON billing.dunning_runs (tenant_id, policy_version_id, as_of_date);

CREATE TABLE IF NOT EXISTS billing.entitlement_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_definitions_tenant ON billing.entitlement_definitions (tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_definition_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_definition_versions_tenant ON billing.entitlement_definition_versions (tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_expiry_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_expiry_items_tenant ON billing.entitlement_expiry_items (tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_expiry_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_expiry_runs_tenant ON billing.entitlement_expiry_runs (tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_reservations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_reservations_tenant ON billing.entitlement_reservations (tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_rollover_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_rollover_events_tenant ON billing.entitlement_rollover_events (tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_set_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_set_items_tenant ON billing.entitlement_set_items (tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_sets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_sets_tenant ON billing.entitlement_sets (tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_set_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_entitlement_set_versions_tenant ON billing.entitlement_set_versions (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoices (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  discount_cents bigint NOT NULL DEFAULT 0,
  due_at timestamptz,
  external_ref varchar(255),
  issued_at timestamptz,
  number varchar(40) NOT NULL,
  order_id uuid,
  paid_at timestamptz,
  row_version integer NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'draft',
  store_id uuid,
  subtotal_cents bigint NOT NULL DEFAULT 0,
  tax_cents bigint NOT NULL DEFAULT 0,
  total_cents bigint NOT NULL DEFAULT 0,
  created_by text,
  updated_by text,
  invoice_demand_id uuid,
  source_version bigint,
  source_digest char(64),
  customer_snapshot jsonb,
  billing_address_snapshot jsonb,
  billing_account_ref varchar(255),
  currency_exponent smallint NOT NULL DEFAULT 2,
  split_sequence integer NOT NULL DEFAULT 1,
  split_count integer NOT NULL DEFAULT 1,
  amount_due_minor bigint NOT NULL DEFAULT 0,
  amount_paid_minor bigint NOT NULL DEFAULT 0,
  source_event_id uuid,
  CHECK (split_sequence > 0 AND split_count >= split_sequence),
  CHECK (currency_exponent BETWEEN 0 AND 4),
  CHECK (amount_due_minor >= 0 AND amount_paid_minor >= 0 AND amount_due_minor + amount_paid_minor <= total_cents),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoices_external_ref ON billing.invoices (external_ref);
CREATE INDEX IF NOT EXISTS idx_invoices_order_id ON billing.invoices (order_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status ON billing.invoices (status);
CREATE INDEX IF NOT EXISTS idx_invoices_store_id ON billing.invoices (store_id);
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_id ON billing.invoices (tenant_id);
  -- folded unique index uniq_invoices_number into constraint uq_billing_invoices_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_billing_invoices_number') THEN ALTER TABLE billing.invoices ADD CONSTRAINT uq_billing_invoices_number UNIQUE (number); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_invoices_sales_demand_split ON billing.invoices (tenant_id, invoice_demand_id, split_sequence) WHERE invoice_demand_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_invoices_sales_order_version_split ON billing.invoices (tenant_id, order_id, source_version, split_sequence) WHERE order_id IS NOT NULL AND source_version IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_invoices_tenant_number ON billing.invoices (tenant_id, number);
CREATE INDEX IF NOT EXISTS idx_invoices_dunning_scan ON billing.invoices (tenant_id, billing_account_ref, currency_code, due_at, id) WHERE status = 'issued' AND amount_due_minor > 0 AND billing_account_ref IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_source_event ON billing.invoices (tenant_id, source_event_id) WHERE source_event_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS billing.invoice_candidate_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_candidate_lines_tenant ON billing.invoice_candidate_lines (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_candidates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_candidates_tenant ON billing.invoice_candidates (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_consolidation_groups (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_consolidation_groups_tenant ON billing.invoice_consolidation_groups (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_delivery_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_delivery_requests_tenant ON billing.invoice_delivery_requests (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_dispute_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_dispute_lines_tenant ON billing.invoice_dispute_lines (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_disputes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_disputes_tenant ON billing.invoice_disputes (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_documents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_documents_tenant ON billing.invoice_documents (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_invoice_lines_code ON billing.invoice_lines (code);
CREATE INDEX IF NOT EXISTS idx_invoice_lines_tenant ON billing.invoice_lines (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_line_adjustments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_line_adjustments_tenant ON billing.invoice_line_adjustments (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_line_taxes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_line_taxes_tenant ON billing.invoice_line_taxes (tenant_id);

CREATE TABLE IF NOT EXISTS billing.invoice_status_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoice_status_history_tenant ON billing.invoice_status_history (tenant_id);

CREATE TABLE IF NOT EXISTS billing.issued_invoice_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calculation_id uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000'::uuid,
  checksum char(64) NOT NULL DEFAULT repeat('0',64),
  invoice_id uuid NOT NULL,
  line_no integer NOT NULL DEFAULT 1,
  line_snapshot jsonb NOT NULL,
  source_hash char(64) NOT NULL DEFAULT repeat('0',64),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  position integer,
  product_id varchar(255),
  sku varchar(255),
  description text,
  quantity bigint,
  unit_price_cents bigint,
  tax_cents bigint,
  discount_cents bigint,
  line_total_cents bigint,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_issued_invoice_lines_tenant ON billing.issued_invoice_lines (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_issued_invoice_line ON billing.issued_invoice_lines (invoice_id, line_no) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.legal_entity_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_legal_entity_bindings_tenant ON billing.legal_entity_bindings (tenant_id);

CREATE TABLE IF NOT EXISTS billing.payment_allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allocation_status varchar(32) NOT NULL,
  amount numeric(24,8) NOT NULL,
  billing_account_id uuid NOT NULL,
  currency_code varchar(3) NOT NULL,
  installment_id uuid,
  invoice_id uuid,
  payment_event_receipt_id uuid NOT NULL,
  source_event_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  payment_receipt_id uuid,
  target_document_type varchar(32),
  target_document_id uuid,
  amount_minor bigint,
  allocated_at timestamptz,
  status varchar(32),
  recovery_status text NOT NULL DEFAULT 'none' CHECK (recovery_status IN('none','confirm','defer','compensation_required')),
  recovery_command_id uuid,
  recovery_reason text,
  recovery_source_evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(recovery_source_evidence_refs)='array'),
  recovery_request_digest char(64),
  recovery_result_digest char(64),
  recovery_event_id uuid,
  recovery_audit_event_id uuid,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CHECK (allocation_status IN ('pending', 'applied', 'reversed', 'reconciliation_required')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_payment_allocations_tenant ON billing.payment_allocations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_billing_allocation_recovery_command ON billing.payment_allocations (tenant_id, recovery_command_id) WHERE recovery_command_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS billing.payment_event_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount_minor integer NOT NULL DEFAULT 0,
  attempt_count integer NOT NULL DEFAULT 1,
  billing_account_id uuid,
  currency_code varchar(3),
  currency_exponent integer NOT NULL,
  event_type varchar(160) NOT NULL,
  event_version integer NOT NULL,
  failure_code varchar(120),
  occurred_at timestamptz NOT NULL,
  operation_id uuid,
  operation_type varchar(24) NOT NULL,
  payload_json jsonb NOT NULL,
  payload_sha256 varchar(64) NOT NULL,
  payment_id uuid,
  processing_status varchar(24) NOT NULL,
  source_contract_id uuid,
  source_event_id uuid NOT NULL,
  source_milestone_id uuid,
  source_module varchar(64) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  source_correlation_id text NOT NULL DEFAULT '',
  source_causation_id text NOT NULL DEFAULT '',
  CHECK (operation_type IN ('capture', 'refund', 'delivery_failure')),
  CHECK (processing_status IN ('received', 'applied', 'failed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_payment_event_receipts_tenant ON billing.payment_event_receipts (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_payment_event_receipts_source_event_id ON billing.payment_event_receipts (source_event_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.payment_plan_adjustments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  adjustment_type varchar(32) NOT NULL,
  amount numeric(24,8) NOT NULL,
  occurred_at timestamptz NOT NULL,
  payment_plan_id uuid NOT NULL,
  plan_version_id uuid NOT NULL,
  reason_code varchar(64) NOT NULL,
  source_event_id uuid NOT NULL,
  workflow_decision_ref varchar(255),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (adjustment_type IN ('reschedule', 'prepayment', 'waiver', 'tax_change', 'delay_charge', 'cancellation', 'transfer', 'refund', 'correction')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_plan_adjustments_tenant ON billing.payment_plan_adjustments (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_plan_adjustments_source_event_id ON billing.payment_plan_adjustments (source_event_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.payment_plan_clearance_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  balance_digest varchar(64) NOT NULL,
  clearance_type varchar(32) NOT NULL,
  decided_at timestamptz NOT NULL,
  decision varchar(16) NOT NULL,
  outstanding_amount numeric(24,8) NOT NULL,
  overdue_amount numeric(24,8) NOT NULL,
  payment_plan_id uuid NOT NULL,
  reason_code varchar(64) NOT NULL,
  request_event_id uuid NOT NULL,
  unresolved_amount numeric(24,8) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (decision IN ('approved', 'blocked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_plan_clearance_decisions_tenant ON billing.payment_plan_clearance_decisions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_plan_clearance_decisions_request_event_id ON billing.payment_plan_clearance_decisions (request_event_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.payment_plan_installments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allocated_amount numeric(24,8) NOT NULL DEFAULT 0,
  due_amount numeric(24,8) NOT NULL,
  due_at timestamptz,
  invoice_id uuid,
  outstanding_amount numeric(24,8) NOT NULL,
  payment_plan_id uuid NOT NULL,
  plan_version_id uuid NOT NULL,
  sequence_no integer NOT NULL,
  source_milestone_id uuid NOT NULL,
  status varchar(32) NOT NULL,
  trigger_type varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('pending_trigger', 'due', 'partially_paid', 'paid', 'overdue', 'waived', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_plan_installments_tenant ON billing.payment_plan_installments (tenant_id);

CREATE TABLE IF NOT EXISTS billing.payment_plans (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allocated_amount numeric(24,8) NOT NULL DEFAULT 0,
  currency_code varchar(3) NOT NULL,
  current_version integer NOT NULL DEFAULT 1,
  customer_ref varchar(255) NOT NULL,
  outstanding_amount numeric(24,8) NOT NULL,
  principal_amount numeric(24,8) NOT NULL,
  source_contract_id uuid NOT NULL,
  source_module varchar(64) NOT NULL,
  status varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'completed', 'delinquent', 'cancelled', 'reconciliation_required')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_plans_tenant ON billing.payment_plans (tenant_id);

CREATE TABLE IF NOT EXISTS billing.payment_plan_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allocation_policy varchar(64) NOT NULL,
  currency_code varchar(3) NOT NULL,
  effective_from timestamptz NOT NULL,
  payment_plan_id uuid NOT NULL,
  plan_type varchar(32) NOT NULL,
  source_contract_version integer NOT NULL,
  source_event_id uuid NOT NULL,
  status varchar(32) NOT NULL,
  total_amount numeric(24,8) NOT NULL,
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'superseded', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_plan_versions_tenant ON billing.payment_plan_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_plan_versions_source_event_id ON billing.payment_plan_versions (source_event_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.payment_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(24,8) NOT NULL,
  capture_id uuid NOT NULL,
  currency_code varchar(3) NOT NULL,
  payment_event_receipt_id uuid NOT NULL,
  payment_id uuid NOT NULL,
  received_at timestamptz NOT NULL,
  status varchar(24) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  payment_event_id uuid,
  billing_account_id uuid,
  amount_minor bigint,
  provider_status varchar(64),
  payload_hash char(64),
  CHECK (status IN ('received', 'partially_applied', 'applied', 'reconciliation_required')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_payment_receipts_tenant ON billing.payment_receipts (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_payment_receipts_payment_event_receipt_id ON billing.payment_receipts (payment_event_receipt_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.payment_terms (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_terms_tenant ON billing.payment_terms (tenant_id);

CREATE TABLE IF NOT EXISTS billing.period_locks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_period_locks_tenant ON billing.period_locks (tenant_id);

CREATE TABLE IF NOT EXISTS billing.periods (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_periods_tenant ON billing.periods (tenant_id);

CREATE TABLE IF NOT EXISTS billing.plan_addon_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plan_addon_bindings_tenant ON billing.plan_addon_bindings (tenant_id);

CREATE TABLE IF NOT EXISTS billing.plan_bundle_components (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plan_bundle_components_tenant ON billing.plan_bundle_components (tenant_id);

CREATE TABLE IF NOT EXISTS billing.plan_channel_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plan_channel_assignments_tenant ON billing.plan_channel_assignments (tenant_id);

CREATE TABLE IF NOT EXISTS billing.plan_component_dependencies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plan_component_dependencies_tenant ON billing.plan_component_dependencies (tenant_id);

CREATE TABLE IF NOT EXISTS billing.plan_components (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plan_components_tenant ON billing.plan_components (tenant_id);

CREATE TABLE IF NOT EXISTS billing.plan_eligibility_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plan_eligibility_rules_tenant ON billing.plan_eligibility_rules (tenant_id);

CREATE TABLE IF NOT EXISTS billing.posting_batches (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  source_fact_id uuid,
  source_event_id uuid,
  fact_digest char(64),
  result_digest char(64),
  status varchar(32),
  reason_code varchar(120),
  decided_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_posting_batches_tenant ON billing.posting_batches (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_posting_batch_fact ON billing.posting_batches (tenant_id, source_fact_id) WHERE source_fact_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_billing_posting_batch_result ON billing.posting_batches (tenant_id, status, decided_at, id) WHERE source_fact_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS billing.price_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  billing_interval varchar(32) NOT NULL,
  checksum varchar(64) NOT NULL,
  currency varchar(3) NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_until timestamptz,
  idempotency_key varchar(160) NOT NULL,
  interval_count integer NOT NULL DEFAULT 1,
  price_key varchar(160) NOT NULL,
  pricing_model varchar(32) NOT NULL,
  published_at timestamptz NOT NULL,
  published_by varchar(36) NOT NULL,
  request_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'published',
  unit_amount_minor bigint NOT NULL DEFAULT 0,
  version integer NOT NULL,
  CHECK (billing_interval IN ('one_time', 'day', 'week', 'month', 'year', 'custom')),
  CHECK (pricing_model IN ('flat', 'per_unit', 'package', 'volume', 'graduated')),
  CHECK (status IN ('published', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_price_versions_tenant ON billing.price_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_price_version ON billing.price_versions (tenant_id, price_key, version) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_price_version_command ON billing.price_versions (tenant_id, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.proration_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_proration_policies_tenant ON billing.proration_policies (tenant_id);

CREATE TABLE IF NOT EXISTS billing.quantity_rounding_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_quantity_rounding_policies_tenant ON billing.quantity_rounding_policies (tenant_id);

CREATE TABLE IF NOT EXISTS billing.rating_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_rating_rules_tenant ON billing.rating_rules (tenant_id);

CREATE TABLE IF NOT EXISTS billing.rating_rule_sets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_rating_rule_sets_tenant ON billing.rating_rule_sets (tenant_id);

CREATE TABLE IF NOT EXISTS billing.rating_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_rating_runs_tenant ON billing.rating_runs (tenant_id);

CREATE TABLE IF NOT EXISTS billing.receivable_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_receivable_accounts_tenant ON billing.receivable_accounts (tenant_id);

CREATE TABLE IF NOT EXISTS billing.receivable_ledger (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  credit_amount numeric(24,8) NOT NULL DEFAULT 0,
  currency_ref varchar(64) NOT NULL,
  debit_amount numeric(24,8) NOT NULL DEFAULT 0,
  entry_key varchar(160) NOT NULL,
  entry_type varchar(32) NOT NULL,
  receivable_account_id uuid NOT NULL,
  reversal_of uuid,
  source_ref varchar(160) NOT NULL,
  source_type varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (entry_type IN ('payment_applied', 'unapplied_credit', 'refund_reversal')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_receivable_ledger_tenant ON billing.receivable_ledger (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_receivable_ledger_entry_key ON billing.receivable_ledger (entry_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.renewal_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_renewal_policies_tenant ON billing.renewal_policies (tenant_id);

CREATE TABLE IF NOT EXISTS billing.runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_runs_tenant ON billing.runs (tenant_id);

CREATE TABLE IF NOT EXISTS billing.settings_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_settings_bindings_tenant ON billing.settings_bindings (tenant_id);

CREATE TABLE IF NOT EXISTS billing.statement_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  statement_id uuid,
  source_type varchar(64),
  source_id uuid,
  occurred_at timestamptz,
  debit_minor bigint,
  credit_minor bigint,
  running_balance_minor bigint,
  description text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_statement_items_tenant ON billing.statement_items (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_agreement_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  agreement_ref varchar(160) NOT NULL,
  currency_code varchar(3) NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_until timestamptz,
  partner_ref varchar(160) NOT NULL,
  pricing_snapshot jsonb NOT NULL DEFAULT '{}',
  status varchar(24) NOT NULL DEFAULT 'draft',
  version integer NOT NULL,
  draft_command_ref varchar(36),
  draft_request_digest varchar(64) NOT NULL DEFAULT '',
  terms_digest varchar(64) NOT NULL DEFAULT '',
  terms_snapshot jsonb NOT NULL DEFAULT '{}',
  submission_actor_ref varchar(36) NOT NULL DEFAULT '',
  submission_command_ref varchar(36),
  workflow_instance_ref varchar(36) NOT NULL DEFAULT '',
  workflow_version_ref varchar(36) NOT NULL DEFAULT '',
  approval_policy jsonb NOT NULL DEFAULT '{}',
  decision_digest varchar(64) NOT NULL DEFAULT '',
  decision_event_ref varchar(36) NOT NULL DEFAULT '',
  decision_evidence jsonb NOT NULL DEFAULT '{}',
  acceptance_command_ref varchar(36),
  acceptance_ref varchar(36) NOT NULL DEFAULT '',
  accepted_at timestamptz,
  accepted_by varchar(36) NOT NULL DEFAULT '',
  activated_at timestamptz,
  activated_by varchar(36) NOT NULL DEFAULT '',
  activation_command_ref varchar(36),
  activation_ref varchar(36) NOT NULL DEFAULT '',
  publication_command_ref varchar(36),
  published_at timestamptz,
  published_by varchar(36) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'retired')),
  CHECK (version > 0),
  CHECK (status IN ('draft', 'submitted', 'active', 'retired')),
  CHECK (status IN ('draft', 'submitted', 'approved', 'rejected', 'active', 'retired')),
  CHECK (status IN ('draft', 'submitted', 'approved', 'rejected', 'published', 'accepted', 'active', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_agreement_versions_tenant ON billing.subscription_agreement_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_subscription_agreement_versions_id_tenant ON billing.subscription_agreement_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_subscription_agreement_version ON billing.subscription_agreement_versions (tenant_id, agreement_ref, version);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_agreement_draft_command ON billing.subscription_agreement_versions (tenant_id, draft_command_ref) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_agreement_submit_command ON billing.subscription_agreement_versions (tenant_id, submission_command_ref) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_agreement_accept_command ON billing.subscription_agreement_versions (tenant_id, acceptance_command_ref) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_agreement_activate_command ON billing.subscription_agreement_versions (tenant_id, activation_command_ref) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_agreement_publish_command ON billing.subscription_agreement_versions (tenant_id, publication_command_ref) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.subscription_amendment_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_amendment_items_tenant ON billing.subscription_amendment_items (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_amendments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  change_type varchar(24) NOT NULL,
  command_id uuid NOT NULL,
  effective_at timestamptz NOT NULL,
  preserve_excess_data boolean NOT NULL DEFAULT true,
  prior_entitlement_snapshot jsonb NOT NULL DEFAULT '{}',
  prior_offer_version_ref uuid NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'scheduled',
  subscription_id uuid NOT NULL,
  target_entitlement_snapshot jsonb NOT NULL DEFAULT '{}',
  target_offer_version_ref uuid NOT NULL,
  CHECK (change_type IN ('renewal', 'upgrade', 'downgrade')),
  CHECK (status IN ('scheduled', 'applied', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_amendments_tenant ON billing.subscription_amendments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_subscription_amendments_prior_offer_version_ref_tenant_id ON billing.subscription_amendments (prior_offer_version_ref, tenant_id);
CREATE INDEX IF NOT EXISTS idx_subscription_amendments_subscription_id_tenant_id ON billing.subscription_amendments (subscription_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_subscription_amendments_target_offer_version_ref_tenant_id ON billing.subscription_amendments (target_offer_version_ref, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_subscription_amendment_command ON billing.subscription_amendments (tenant_id, command_id);

CREATE TABLE IF NOT EXISTS billing.subscription_beneficiaries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_beneficiaries_tenant ON billing.subscription_beneficiaries (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_cancellations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  command_id uuid NOT NULL,
  effective_at timestamptz NOT NULL,
  reason varchar(240) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'scheduled',
  subscription_id uuid NOT NULL,
  CHECK (status IN ('scheduled', 'applied', 'revoked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_cancellations_tenant ON billing.subscription_cancellations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_subscription_cancellations_subscription_id_tenant_id ON billing.subscription_cancellations (subscription_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_subscription_cancellation_command ON billing.subscription_cancellations (tenant_id, command_id);

CREATE TABLE IF NOT EXISTS billing.subscription_change_quotes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_change_quotes_tenant ON billing.subscription_change_quotes (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_dependencies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_dependencies_tenant ON billing.subscription_dependencies (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_external_identities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_external_identities_tenant ON billing.subscription_external_identities (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_item_change_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_item_change_history_tenant ON billing.subscription_item_change_history (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_item_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_item_versions_tenant ON billing.subscription_item_versions (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_participants (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_participants_tenant ON billing.subscription_participants (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_pause_periods (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_pause_periods_tenant ON billing.subscription_pause_periods (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_periods (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_periods_tenant ON billing.subscription_periods (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_reactivations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_reactivations_tenant ON billing.subscription_reactivations (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_schedule_phase_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_schedule_phase_items_tenant ON billing.subscription_schedule_phase_items (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_schedule_phases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_schedule_phases_tenant ON billing.subscription_schedule_phases (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_schedules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_schedules_tenant ON billing.subscription_schedules (tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_suspensions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  applied_status varchar(32) NOT NULL DEFAULT 'paused',
  event_id uuid NOT NULL,
  occurred_at timestamptz NOT NULL,
  payment_id uuid NOT NULL,
  prior_status varchar(32) NOT NULL,
  reason varchar(32) NOT NULL,
  subscription_id uuid NOT NULL,
  CHECK (reason IN ('refunded', 'disputed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_suspensions_tenant ON billing.subscription_suspensions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_subscription_suspensions_subscription_id_tenant_id ON billing.subscription_suspensions (subscription_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_subscription_suspension_event ON billing.subscription_suspensions (tenant_id, event_id);

CREATE TABLE IF NOT EXISTS billing.subscription_terms (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subscription_terms_tenant ON billing.subscription_terms (tenant_id);

CREATE TABLE IF NOT EXISTS billing.usage_corrections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  command_id uuid NOT NULL,
  corrected_at timestamptz NOT NULL,
  corrected_quantity numeric(20,6) NOT NULL,
  customer_ref varchar(160) NOT NULL,
  license_period_key varchar(80) NOT NULL,
  prior_quantity numeric(20,6) NOT NULL,
  reason varchar(240) NOT NULL,
  usage_event_id uuid NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_usage_corrections_tenant ON billing.usage_corrections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_usage_corrections_usage_event_id_tenant_id ON billing.usage_corrections (usage_event_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_usage_correction_command ON billing.usage_corrections (tenant_id, command_id);

CREATE TABLE IF NOT EXISTS billing.usage_event_conflicts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_usage_event_conflicts_tenant ON billing.usage_event_conflicts (tenant_id);

CREATE TABLE IF NOT EXISTS billing.usage_event_validation_failures (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_usage_event_validation_failures_tenant ON billing.usage_event_validation_failures (tenant_id);

CREATE TABLE IF NOT EXISTS billing.usage_late_event_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_usage_late_event_policies_tenant ON billing.usage_late_event_policies (tenant_id);

CREATE TABLE IF NOT EXISTS billing.usage_meter_dimensions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_usage_meter_dimensions_tenant ON billing.usage_meter_dimensions (tenant_id);

CREATE TABLE IF NOT EXISTS billing.usage_meter_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_usage_meter_versions_tenant ON billing.usage_meter_versions (tenant_id);

CREATE TABLE IF NOT EXISTS billing.usage_source_registrations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_usage_source_registrations_tenant ON billing.usage_source_registrations (tenant_id);

CREATE TABLE IF NOT EXISTS billing.number_sequences (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  kind varchar(40) NOT NULL,
  next_value bigint NOT NULL CHECK (next_value > 0),
  CONSTRAINT uq_billing_number_sequences_legacy_key UNIQUE (tenant_id, kind),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_number_sequences_tenant ON billing.number_sequences (tenant_id);

CREATE TABLE IF NOT EXISTS billing.financial_facts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  source_type varchar(64) NOT NULL,
  source_id uuid NOT NULL,
  source_version bigint NOT NULL CHECK (source_version > 0),
  source_digest varchar(255) NOT NULL,
  fact_digest char(64) NOT NULL CHECK (fact_digest ~ '^[0-9a-f]{64}$'),
  payload_json jsonb NOT NULL,
  effective_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  source_correlation_id text,
  source_causation_id text,
  original_payment_id uuid,
  original_capture_id uuid,
  original_receivable_type varchar(32),
  original_receivable_id uuid,
  CONSTRAINT uq_billing_financial_facts_source_id_source_type_source_version_tenant_id UNIQUE (tenant_id, source_type, source_id, source_version),
  CHECK (
    (original_receivable_type IS NULL AND original_receivable_id IS NULL)
    OR
    (original_receivable_type IN ('invoice', 'installment', 'payment_plan_installment', 'credit_note') AND original_receivable_id IS NOT NULL)
  ),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_financial_facts_tenant_effective ON billing.financial_facts (tenant_id, effective_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_financial_facts_purge ON billing.financial_facts (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_billing_financial_facts_created_at ON billing.financial_facts (created_at);

CREATE TABLE IF NOT EXISTS billing.dunning_run_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_id uuid NOT NULL,
  billing_account_ref varchar(255) NOT NULL,
  invoice_id uuid NOT NULL,
  overdue_days integer NOT NULL,
  amount_due_minor bigint NOT NULL,
  action_status varchar(32) NOT NULL,
  workflow_request_ref varchar(255),
  notification_request_ref varchar(255),
  action_digest char(64) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_billing_dunning_run_items_invoice_id_run_id_tenant_id UNIQUE (tenant_id, run_id, invoice_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_dunning_run_items_action ON billing.dunning_run_items (tenant_id, action_status, run_id);
CREATE INDEX IF NOT EXISTS idx_dunning_run_items_purge ON billing.dunning_run_items (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_dunning_run_items_created ON billing.dunning_run_items (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_dunning_run_items_created_at ON billing.dunning_run_items (created_at);
CREATE INDEX IF NOT EXISTS idx_dunning_run_items_updated_at ON billing.dunning_run_items (updated_at);

CREATE TABLE IF NOT EXISTS billing.posting_batch_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  batch_id uuid NOT NULL,
  source_document_type varchar(64) NOT NULL,
  source_document_id uuid NOT NULL,
  accounting_journal_entry_id uuid,
  journal_version bigint,
  status varchar(32) NOT NULL CHECK (status IN('posted','rejected','reconciliation_failed')),
  error_code varchar(120),
  processed_at timestamptz NOT NULL,
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  created_by uuid NOT NULL,
  CONSTRAINT uq_billing_posting_batch_items_batch_id_tenant_id UNIQUE (tenant_id, batch_id),
  CHECK((status='posted' AND accounting_journal_entry_id IS NOT NULL AND journal_version>0 AND error_code IS NULL) OR (status IN('rejected','reconciliation_failed') AND error_code IS NOT NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_posting_batch_items_tenant ON billing.posting_batch_items (tenant_id, processed_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_posting_batch_items_created_at ON billing.posting_batch_items (created_at);

CREATE TABLE IF NOT EXISTS billing.command_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  idempotency_key varchar(255) NOT NULL,
  command varchar(64) NOT NULL,
  resource_id uuid NOT NULL CHECK (substring(resource_id::text from 15 for 1)='7'),
  request_hash char(64) NOT NULL CHECK (request_hash ~ '^[0-9a-f]{64}$'),
  response jsonb NOT NULL CHECK (jsonb_typeof(response)='object'),
  CONSTRAINT uq_billing_command_receipts_command_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key, command),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_command_receipts_resource ON billing.command_receipts (tenant_id, resource_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_command_receipts_tenant_created ON billing.command_receipts (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_command_receipts_created_cursor ON billing.command_receipts (created_at, id);

CREATE TABLE IF NOT EXISTS billing.unapplied_cash_balances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  billing_account_id uuid NOT NULL,
  currency_code varchar(3) NOT NULL CHECK (currency_code=upper(currency_code)),
  available_minor bigint NOT NULL DEFAULT 0 CHECK (available_minor>=0),
  reserved_minor bigint NOT NULL DEFAULT 0 CHECK (reserved_minor>=0),
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  last_activity_at timestamptz,
  CONSTRAINT uq_billing_unapplied_cash_balances_billing_account_id_currency_code_tenant_id UNIQUE (tenant_id, billing_account_id, currency_code),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_unapplied_balances_tenant_created ON billing.unapplied_cash_balances (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_unapplied_balances_created_cursor ON billing.unapplied_cash_balances (created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_unapplied_balances_updated_cursor ON billing.unapplied_cash_balances (updated_at, id);

CREATE TABLE IF NOT EXISTS billing.unapplied_cash_ledger (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  unapplied_cash_balance_id uuid NOT NULL,
  entry_type varchar(64) NOT NULL,
  source_type varchar(64) NOT NULL,
  source_id uuid NOT NULL,
  payment_receipt_id uuid NOT NULL,
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  reversal_of_entry_id uuid,
  effective_at timestamptz NOT NULL,
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_unapplied_ledger_tenant_created ON billing.unapplied_cash_ledger (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_unapplied_ledger_created_cursor ON billing.unapplied_cash_ledger (created_at, id);

CREATE TABLE IF NOT EXISTS billing.allocation_reversals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  command_id uuid NOT NULL CHECK (substring(command_id::text from 15 for 1)='7'),
  original_allocation_id uuid NOT NULL CHECK (substring(original_allocation_id::text from 15 for 1)='7'),
  refund_event_id uuid NOT NULL CHECK (substring(refund_event_id::text from 15 for 1)='7'),
  refund_id uuid NOT NULL CHECK (substring(refund_id::text from 15 for 1)='7'),
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  currency_code varchar(3) NOT NULL CHECK (currency_code=upper(currency_code)),
  original_financial_fact_id uuid NOT NULL CHECK (substring(original_financial_fact_id::text from 15 for 1)='7'),
  financial_fact_id uuid NOT NULL CHECK (substring(financial_fact_id::text from 15 for 1)='7'),
  fact_digest char(64) NOT NULL CHECK (fact_digest ~ '^[0-9a-f]{64}$'),
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  event_id uuid NOT NULL CHECK (substring(event_id::text from 15 for 1)='7'),
  audit_event_id uuid NOT NULL CHECK (substring(audit_event_id::text from 15 for 1)='7'),
  correlation_id varchar(255) NOT NULL,
  causation_id uuid NOT NULL CHECK (substring(causation_id::text from 15 for 1)='7'),
  reversed_at timestamptz NOT NULL,
  CONSTRAINT uq_billing_allocation_reversals_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_billing_allocation_reversals_event_id_tenant_id UNIQUE (tenant_id, event_id),
  CONSTRAINT uq_billing_allocation_reversals_financial_fact_id_tenant_id UNIQUE (tenant_id, financial_fact_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_allocation_reversals_lineage ON billing.allocation_reversals (tenant_id, original_allocation_id, reversed_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_allocation_reversals_tenant_created ON billing.allocation_reversals (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_allocation_reversals_created_cursor ON billing.allocation_reversals (created_at, id);

CREATE TABLE IF NOT EXISTS billing.credit_allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  invoice_id uuid NOT NULL CHECK (substring(invoice_id::text from 15 for 1)='7'),
  number varchar(64) NOT NULL,
  amount_cents bigint NOT NULL CHECK (amount_cents>0),
  currency_code varchar(3) NOT NULL CHECK (currency_code=upper(currency_code)),
  status varchar(32) NOT NULL CHECK (status IN ('issued')),
  reason text NOT NULL CHECK (length(trim(reason))>0),
  original_fact_id uuid NOT NULL CHECK (substring(original_fact_id::text from 15 for 1)='7'),
  original_allocation_fact_id uuid CHECK (original_allocation_fact_id IS NULL OR substring(original_allocation_fact_id::text from 15 for 1)='7'),
  financial_fact_id uuid NOT NULL CHECK (substring(financial_fact_id::text from 15 for 1)='7'),
  fact_digest char(64) NOT NULL CHECK (fact_digest ~ '^[0-9a-f]{64}$'),
  event_id uuid NOT NULL CHECK (substring(event_id::text from 15 for 1)='7'),
  audit_event_id uuid NOT NULL CHECK (substring(audit_event_id::text from 15 for 1)='7'),
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  CONSTRAINT uq_billing_credit_allocations_number_tenant_id UNIQUE (tenant_id, number),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_credit_financial_fact ON billing.credit_allocations (tenant_id, financial_fact_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_credit_event ON billing.credit_allocations (tenant_id, event_id);
CREATE INDEX IF NOT EXISTS idx_billing_credit_original_fact ON billing.credit_allocations (tenant_id, original_fact_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_credit_allocations_tenant_created ON billing.credit_allocations (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_credit_allocations_created_cursor ON billing.credit_allocations (created_at, id);

CREATE TABLE IF NOT EXISTS billing.credit_fact_applications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  credit_note_id uuid NOT NULL CHECK (substring(credit_note_id::text from 15 for 1)='7'),
  original_fact_id uuid NOT NULL CHECK (substring(original_fact_id::text from 15 for 1)='7'),
  original_line_id uuid NOT NULL CHECK (substring(original_line_id::text from 15 for 1)='7'),
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  CONSTRAINT uq_billing_credit_fact_applications_credit_note_id_original_line_id_tenant_id UNIQUE (tenant_id, credit_note_id, original_line_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_credit_fact_applications_tenant_created ON billing.credit_fact_applications (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_credit_fact_applications_created_cursor ON billing.credit_fact_applications (created_at, id);

CREATE TABLE IF NOT EXISTS billing.wallet_credit_activations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount_minor bigint NOT NULL,
  billing_customer_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  event_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  period_end timestamptz NOT NULL,
  period_start timestamptz NOT NULL,
  request_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'activated',
  subject_ref uuid NOT NULL,
  subscription_id uuid NOT NULL,
  subscription_item_id uuid NOT NULL,
  term_id uuid NOT NULL,
  wallet_program_ref uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('activated', 'reversed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_wallet_credit_activations_billing_customer_id_tenant_id ON billing.wallet_credit_activations (billing_customer_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_wallet_credit_activations_subscription_id_tenant_id ON billing.wallet_credit_activations (subscription_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_wallet_credit_activations_subscription_item_id_tenant_id ON billing.wallet_credit_activations (subscription_item_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_wallet_credit_activations_tenant ON billing.wallet_credit_activations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_wallet_credit_activations_term_id_tenant_id ON billing.wallet_credit_activations (term_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_wallet_credit_activation_item ON billing.wallet_credit_activations (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_wallet_credit_activations_event_id ON billing.wallet_credit_activations (event_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_wallet_credit_activation_key ON billing.wallet_credit_activations (tenant_id, idempotency_key);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_wallet_credit_activation_term ON billing.wallet_credit_activations (tenant_id, subscription_item_id, period_start);

CREATE TABLE IF NOT EXISTS billing.wallet_credit_terms (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  credit_minor bigint NOT NULL,
  currency varchar(3) NOT NULL,
  plan_version_id uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'draft',
  term_kind varchar(24) NOT NULL,
  wallet_program_ref uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'published', 'retired')),
  CHECK (term_kind IN ('monthly', 'daily')),
  CHECK (term_kind IN ('monthly', 'weekly', 'daily')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_wallet_credit_terms_id_tenant ON billing.wallet_credit_terms (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_wallet_credit_terms_plan_version_id_tenant_id ON billing.wallet_credit_terms (plan_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_wallet_credit_terms_tenant ON billing.wallet_credit_terms (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_wallet_credit_terms_identity ON billing.wallet_credit_terms (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_wallet_credit_term_plan_kind ON billing.wallet_credit_terms (tenant_id, plan_version_id, term_kind);

CREATE TABLE IF NOT EXISTS billing.partner_offers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  current_version integer NOT NULL DEFAULT 0,
  description text,
  display_name varchar(200) NOT NULL,
  offer_key varchar(120) NOT NULL,
  product_key varchar(40) NOT NULL,
  sales_authorization_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  public_package_name varchar(200) NOT NULL,
  public_product_name varchar(200) NOT NULL,
  CHECK (product_key IN ('school', 'real_estate')),
  CHECK (status IN ('draft', 'published', 'retired')),
  CHECK (product_key IN ('school', 'real_estate', 'erp', 'shopping', 'site')),
  CHECK (product_key IN ('school', 'real_estate', 'erp', 'shopping', 'site', 'pebbleauth')),
  CHECK (product_key IN ('school', 'realestate', 'erp', 'shopping', 'site', 'pebbleauth')),
  CHECK (product_key IN ('school', 'realestate', 'erp', 'shopping', 'site', 'pebbleauth', 'algotrade')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_partner_offers_sales_authorization_id_tenant_id ON billing.partner_offers (sales_authorization_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_partner_offers_tenant ON billing.partner_offers (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_offers_id_tenant ON billing.partner_offers (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_offer_key ON billing.partner_offers (tenant_id, offer_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.partner_offer_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  billing_interval varchar(32) NOT NULL,
  capability_bundle jsonb NOT NULL DEFAULT '[]',
  commercial_snapshot jsonb NOT NULL DEFAULT '{}',
  discount_terms jsonb NOT NULL DEFAULT '{}',
  effective_from timestamptz NOT NULL,
  effective_until timestamptz,
  entitlement_snapshot jsonb NOT NULL DEFAULT '{}',
  interval_count integer NOT NULL DEFAULT 1,
  offer_id uuid NOT NULL,
  public_slug varchar(160) NOT NULL,
  published_at timestamptz NOT NULL,
  retail_amount_minor bigint NOT NULL DEFAULT 0,
  retail_currency varchar(3) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'published',
  trial_days integer NOT NULL DEFAULT 0,
  version integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  idempotency_key varchar(160) NOT NULL,
  request_digest varchar(64) NOT NULL,
  public_package_name varchar(200) NOT NULL,
  public_product_name varchar(200) NOT NULL,
  commercial_model varchar(32) NOT NULL DEFAULT 'recurring',
  CHECK (billing_interval IN ('one_time', 'day', 'week', 'month', 'year', 'custom')),
  CHECK (status IN ('published', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_partner_offer_versions_offer_id_tenant_id ON billing.partner_offer_versions (offer_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_offer_versions_id_tenant ON billing.partner_offer_versions (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_partner_offer_versions_tenant ON billing.partner_offer_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_offer_version ON billing.partner_offer_versions (tenant_id, offer_id, version) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_offer_publication_key ON billing.partner_offer_versions (tenant_id, idempotency_key);

CREATE TABLE IF NOT EXISTS billing.partner_sales_authorizations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allowed_capabilities jsonb NOT NULL DEFAULT '[]',
  authorization_key varchar(160) NOT NULL,
  currency varchar(3) NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_until timestamptz,
  limit_ceilings jsonb NOT NULL DEFAULT '{}',
  partner_ref varchar(160) NOT NULL,
  product_key varchar(40) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'active',
  wholesale_agreement_ref varchar(160) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (product_key IN ('school', 'real_estate')),
  CHECK (status IN ('active', 'suspended', 'expired', 'revoked')),
  CHECK (product_key IN ('school', 'real_estate', 'erp', 'shopping', 'site')),
  CHECK (product_key IN ('school', 'real_estate', 'erp', 'shopping', 'site', 'pebbleauth')),
  CHECK (product_key IN ('school', 'realestate', 'erp', 'shopping', 'site', 'pebbleauth')),
  CHECK (product_key IN ('school', 'realestate', 'erp', 'shopping', 'site', 'pebbleauth', 'algotrade')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_partner_sales_authorizations_tenant ON billing.partner_sales_authorizations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_sales_authorizations_id_tenant ON billing.partner_sales_authorizations (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_sales_authorization_key ON billing.partner_sales_authorizations (tenant_id, authorization_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS billing.partner_provisioning_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  admin_email varchar(320) NOT NULL,
  admin_name varchar(200) NOT NULL,
  brand_snapshot jsonb NOT NULL DEFAULT '{}',
  checkout_id uuid NOT NULL,
  customer_name varchar(200) NOT NULL,
  customer_slug varchar(160) NOT NULL,
  entitlement_snapshot jsonb NOT NULL DEFAULT '{}',
  last_payment_event_id uuid,
  offer_version_ref uuid NOT NULL,
  partner_ref varchar(160) NOT NULL,
  payment_intent_id uuid NOT NULL,
  product_key varchar(40) NOT NULL,
  requested_domain varchar(253),
  saga_run_id uuid,
  status varchar(32) NOT NULL DEFAULT 'pending_payment',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  subscription_id uuid,
  payment_id uuid,
  request_digest varchar(64) NOT NULL,
  projection_digest varchar(64),
  application_id uuid,
  application_slug varchar(160),
  CHECK (product_key IN ('school', 'real_estate')),
  CHECK (status IN ('pending_payment', 'payment_unknown', 'payment_failed', 'provisioning', 'provisioned', 'suspended', 'failed')),
  CHECK (product_key IN ('school', 'real_estate', 'erp', 'shopping', 'site')),
  CHECK (product_key IN ('school', 'real_estate', 'erp', 'shopping', 'site', 'pebbleauth')),
  CHECK (product_key IN ('school', 'realestate', 'erp', 'shopping', 'site', 'pebbleauth')),
  CHECK (product_key IN ('school', 'realestate', 'erp', 'shopping', 'site', 'pebbleauth', 'algotrade')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_partner_provisioning_requests_offer_version_ref_tenant_id ON billing.partner_provisioning_requests (offer_version_ref, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_partner_provisioning_requests_tenant ON billing.partner_provisioning_requests (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_provisioning_checkout ON billing.partner_provisioning_requests (tenant_id, checkout_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_partner_provisioning_intent ON billing.partner_provisioning_requests (tenant_id, payment_intent_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_billing_partner_provisioning_requests_subscription_id_tenant_id ON billing.partner_provisioning_requests (subscription_id, tenant_id);

CREATE TABLE IF NOT EXISTS billing.subscription_entitlement_revisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  subscription_id uuid NOT NULL,
  amendment_id uuid NOT NULL,
  offer_version_ref uuid NOT NULL,
  entitlement_snapshot jsonb NOT NULL,
  activated_at timestamptz NOT NULL,
  CONSTRAINT uq_billing_subscription_entitlement_revisions_amendment_id_tenant_id UNIQUE (tenant_id, amendment_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revisions_subscription ON billing.subscription_entitlement_revisions (tenant_id, subscription_id, activated_at);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revisions_amendment ON billing.subscription_entitlement_revisions (amendment_id);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revisions_offer ON billing.subscription_entitlement_revisions (offer_version_ref);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revisions_tenant ON billing.subscription_entitlement_revisions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revisions_created ON billing.subscription_entitlement_revisions (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revisions_subscription_id ON billing.subscription_entitlement_revisions (subscription_id);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revisions_subscription_tenant ON billing.subscription_entitlement_revisions (subscription_id, tenant_id);

CREATE TABLE IF NOT EXISTS billing.entitlement_revision_deliveries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  revision_id uuid NOT NULL,
  subscription_id uuid NOT NULL,
  partner_ref varchar(160) NOT NULL DEFAULT '',
  product_key varchar(32) NOT NULL DEFAULT '',
  prior_snapshot jsonb NOT NULL,
  target_snapshot jsonb NOT NULL,
  offer_version_ref uuid NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'pending',
  attempts integer NOT NULL DEFAULT 0,
  lease_owner varchar(200),
  lease_until timestamptz,
  receipt_json jsonb,
  error_message varchar(1000),
  CONSTRAINT uq_billing_entitlement_revision_delivery UNIQUE (tenant_id, revision_id),
  CHECK (state IN ('pending','running','delivered','failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revision_deliveries_tenant ON billing.entitlement_revision_deliveries (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revision_deliveries_state ON billing.entitlement_revision_deliveries (state, lease_until, created_at);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revision_deliveries_subscription ON billing.entitlement_revision_deliveries (subscription_id);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revision_deliveries_created ON billing.entitlement_revision_deliveries (created_at);
CREATE INDEX IF NOT EXISTS idx_billing_entitlement_revision_deliveries_updated ON billing.entitlement_revision_deliveries (updated_at);

CREATE TABLE IF NOT EXISTS billing.partner_continuity_evidence (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  evidence_ref varchar(80) NOT NULL,
  customer_ref uuid NOT NULL,
  action varchar(40) NOT NULL,
  source_partner_ref varchar(128) NOT NULL,
  target_partner_ref varchar(128) NOT NULL,
  status varchar(32) NOT NULL,
  data_preserved boolean NOT NULL,
  brand_digest char(64) NOT NULL,
  domain_digest char(64) NOT NULL,
  evidence_digest char(64) NOT NULL,
  committed_at timestamptz NOT NULL,
  created_by varchar(128) NOT NULL,
  CONSTRAINT uq_billing_partner_continuity_evidence_tenant_command UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_billing_partner_continuity_evidence_ref UNIQUE (tenant_id, evidence_ref),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_partner_continuity_evidence_customer ON billing.partner_continuity_evidence (tenant_id, customer_ref, committed_at);
CREATE INDEX IF NOT EXISTS idx_billing_partner_continuity_evidence_cursor ON billing.partner_continuity_evidence (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_partner_continuity_evidence_created ON billing.partner_continuity_evidence (created_at);

CREATE TABLE IF NOT EXISTS billing.saga_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  definition_name varchar(160) NOT NULL,
  definition_version integer NOT NULL,
  business_key varchar(200) NOT NULL,
  idempotency_key varchar(200) NOT NULL,
  actor_id varchar(120) NOT NULL DEFAULT '',
  status varchar(40) NOT NULL,
  input jsonb NOT NULL DEFAULT '{}'::jsonb,
  output jsonb NOT NULL DEFAULT '{}'::jsonb,
  error_code varchar(160) NOT NULL DEFAULT '',
  error_message varchar(2000) NOT NULL DEFAULT '',
  revision bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_billing_saga_runs_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK (uuid_extract_version(id) = 7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_saga_runs_status ON billing.saga_runs (status, updated_at);
CREATE INDEX IF NOT EXISTS idx_billing_saga_runs_tenant ON billing.saga_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_saga_runs_created ON billing.saga_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_billing_saga_runs_updated ON billing.saga_runs (updated_at);

CREATE TABLE IF NOT EXISTS billing.saga_steps (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  run_id uuid NOT NULL,
  step_index integer NOT NULL,
  step_key varchar(160) NOT NULL,
  handler varchar(160) NOT NULL,
  compensates boolean NOT NULL DEFAULT false,
  max_attempts integer NOT NULL DEFAULT 8,
  timeout_nanos bigint NOT NULL DEFAULT 0,
  retry_backoff jsonb NOT NULL DEFAULT '[]'::jsonb,
  status varchar(40) NOT NULL,
  work_kind varchar(24) NOT NULL,
  attempt integer NOT NULL DEFAULT 0,
  output jsonb NOT NULL DEFAULT '{}'::jsonb,
  signal jsonb NOT NULL DEFAULT '{}'::jsonb,
  wait_key varchar(320) NOT NULL DEFAULT '',
  wait_correlation_key varchar(320) NOT NULL DEFAULT '',
  wait_event_type varchar(200) NOT NULL DEFAULT '',
  wait_event_version integer NOT NULL DEFAULT 0,
  wait_expected_digest varchar(128) NOT NULL DEFAULT '',
  wait_deadline timestamptz,
  wait_checkpoint jsonb NOT NULL DEFAULT '{}'::jsonb,
  lease_owner varchar(160) NOT NULL DEFAULT '',
  lease_until timestamptz,
  available_at timestamptz NOT NULL,
  error_code varchar(160) NOT NULL DEFAULT '',
  error_message varchar(2000) NOT NULL DEFAULT '',
  CONSTRAINT uq_billing_saga_steps_run_id_step_key_tenant_id UNIQUE (tenant_id, run_id, step_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_saga_steps_claim ON billing.saga_steps (status, available_at, lease_until);
CREATE INDEX IF NOT EXISTS idx_billing_saga_steps_wait ON billing.saga_steps (tenant_id, wait_key) WHERE status = 'waiting_event';
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_saga_steps_external_wait ON billing.saga_steps (tenant_id, run_id, step_key) WHERE status = 'waiting_external';
CREATE INDEX IF NOT EXISTS idx_billing_saga_steps_tenant ON billing.saga_steps (tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_saga_steps_run_id ON billing.saga_steps (run_id);
CREATE INDEX IF NOT EXISTS idx_billing_saga_steps_created ON billing.saga_steps (created_at);
CREATE INDEX IF NOT EXISTS idx_billing_saga_steps_updated ON billing.saga_steps (updated_at);

CREATE TABLE IF NOT EXISTS billing.saga_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  event_id varchar(160) NOT NULL,
  run_id uuid NOT NULL,
  command_type varchar(40) NOT NULL,
  command_digest varchar(64) NOT NULL DEFAULT '',
  CONSTRAINT uq_billing_saga_commands_event_id_tenant_id UNIQUE (tenant_id, event_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_saga_commands_tenant ON billing.saga_commands (tenant_id);
CREATE INDEX IF NOT EXISTS idx_billing_saga_commands_run_id ON billing.saga_commands (run_id);
CREATE INDEX IF NOT EXISTS idx_billing_saga_commands_created ON billing.saga_commands (created_at);

CREATE TABLE IF NOT EXISTS billing.saga_history (
  id uuid PRIMARY KEY,
  sequence_id bigserial,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  run_id uuid NOT NULL,
  step_key varchar(160) NOT NULL DEFAULT '',
  event_type varchar(120) NOT NULL,
  data jsonb NOT NULL DEFAULT '{}'::jsonb,
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_billing_saga_history_legacy_key UNIQUE (sequence_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_saga_history_run ON billing.saga_history (tenant_id, run_id, sequence_id);
CREATE INDEX IF NOT EXISTS idx_billing_saga_history_run_id ON billing.saga_history (run_id);

CREATE TABLE IF NOT EXISTS billing.membership_purchases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  purchase_ref varchar(128) NOT NULL,
  idempotency_key varchar(128) NOT NULL,
  request_digest varchar(128) NOT NULL,
  customer_ref varchar(128) NOT NULL,
  subject_ref varchar(128) NOT NULL,
  plan_ref varchar(120) NOT NULL,
  price_minor bigint NOT NULL,
  currency char(3) NOT NULL DEFAULT 'INR',
  payment_ref varchar(128) NOT NULL DEFAULT '',
  outcome varchar(32) NOT NULL DEFAULT 'pending',
  term_ref varchar(128) NOT NULL DEFAULT '',
  subscription_id uuid,
  entitlement_id uuid,
  reconciliation_required boolean NOT NULL DEFAULT FALSE,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  term_kind varchar(32) NOT NULL DEFAULT 'lifetime',
  credit_minor bigint NOT NULL DEFAULT 0,
  timezone varchar(64) NOT NULL DEFAULT 'Asia/Kolkata',
  CHECK (outcome IN ('pending','paid','failed','unknown','revoked')),
  CHECK (term_kind IN ('monthly', 'weekly', 'daily', 'lifetime')),
  CHECK (credit_minor >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_membership_purchases_tenant_key ON billing.membership_purchases (tenant_id, idempotency_key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_membership_purchases_tenant_ref ON billing.membership_purchases (tenant_id, purchase_ref) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_billing_membership_purchases_tenant_deleted ON billing.membership_purchases (tenant_id, deleted_at);
CREATE INDEX IF NOT EXISTS idx_billing_membership_purchases_tenant_created ON billing.membership_purchases (tenant_id, created_at, updated_at);
CREATE INDEX IF NOT EXISTS idx_billing_membership_purchases_deleted ON billing.membership_purchases (deleted_at);
CREATE INDEX IF NOT EXISTS idx_billing_membership_purchases_created ON billing.membership_purchases (created_at);
CREATE INDEX IF NOT EXISTS idx_billing_membership_purchases_updated ON billing.membership_purchases (updated_at);
