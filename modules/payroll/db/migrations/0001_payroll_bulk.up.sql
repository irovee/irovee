-- Pilot OSS DDL for payroll: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS payroll;

CREATE TABLE IF NOT EXISTS payroll.payroll_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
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
CREATE INDEX IF NOT EXISTS idx_payroll_payroll_runs_code ON payroll.payroll_runs (code);
CREATE INDEX IF NOT EXISTS idx_payroll_payroll_runs_created_at ON payroll.payroll_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_payroll_runs_deleted_at ON payroll.payroll_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_payroll_runs_effective_at ON payroll.payroll_runs (effective_at);
CREATE INDEX IF NOT EXISTS idx_payroll_payroll_runs_status ON payroll.payroll_runs (status);
CREATE INDEX IF NOT EXISTS idx_payroll_payroll_runs_tenant ON payroll.payroll_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_payroll_runs_tenant_id ON payroll.payroll_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_payroll_runs_updated_at ON payroll.payroll_runs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payroll_payroll_runs_tenant_id ON payroll.payroll_runs (id, tenant_id);

CREATE TABLE IF NOT EXISTS payroll.payslips (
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
CREATE INDEX IF NOT EXISTS idx_payroll_payslips_code ON payroll.payslips (code);
CREATE INDEX IF NOT EXISTS idx_payroll_payslips_created_at ON payroll.payslips (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_payslips_deleted_at ON payroll.payslips (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_payslips_status ON payroll.payslips (status);
CREATE INDEX IF NOT EXISTS idx_payroll_payslips_tenant ON payroll.payslips (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_payslips_tenant_id ON payroll.payslips (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_payslips_updated_at ON payroll.payslips (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payroll_payslips_tenant_id ON payroll.payslips (id, tenant_id);

CREATE TABLE IF NOT EXISTS payroll.salary_structures (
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
  currency_id text NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  grade_id text,
  legal_entity_id text NOT NULL,
  pay_group_id text NOT NULL,
  CHECK (status IN ('draft', 'active', 'inactive')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_code ON payroll.salary_structures (code);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_created_at ON payroll.salary_structures (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_deleted_at ON payroll.salary_structures (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_status ON payroll.salary_structures (status);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_tenant ON payroll.salary_structures (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_tenant_id ON payroll.salary_structures (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_updated_at ON payroll.salary_structures (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payroll_salary_structures_tenant_id ON payroll.salary_structures (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_currency_id ON payroll.salary_structures (currency_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_effective_from ON payroll.salary_structures (effective_from);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_effective_to ON payroll.salary_structures (effective_to);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_grade_id ON payroll.salary_structures (grade_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_legal_entity_id ON payroll.salary_structures (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structures_pay_group_id ON payroll.salary_structures (pay_group_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_salary_structure_code ON payroll.salary_structures (tenant_id, code);

CREATE TABLE IF NOT EXISTS payroll.pay_groups (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(50) NOT NULL,
  country_code varchar(2) NOT NULL,
  currency_id text NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  legal_entity_id text NOT NULL,
  name varchar(150) NOT NULL,
  pay_frequency_id text NOT NULL,
  payment_day integer NOT NULL,
  payroll_cutoff_day integer NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'draft',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'inactive')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_country_code ON payroll.pay_groups (country_code);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_created_at ON payroll.pay_groups (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_currency_id ON payroll.pay_groups (currency_id);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_deleted_at ON payroll.pay_groups (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_effective_from ON payroll.pay_groups (effective_from);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_effective_to ON payroll.pay_groups (effective_to);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_legal_entity_id ON payroll.pay_groups (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_pay_frequency_id ON payroll.pay_groups (pay_frequency_id);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_status ON payroll.pay_groups (status);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_tenant ON payroll.pay_groups (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_tenant_id ON payroll.pay_groups (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_pay_groups_updated_at ON payroll.pay_groups (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_pay_group_code ON payroll.pay_groups (tenant_id, code);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payroll_pay_groups_tenant_id ON payroll.pay_groups (id);

CREATE TABLE IF NOT EXISTS payroll.salary_components (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calculation_type_id text NOT NULL,
  code varchar(50) NOT NULL,
  component_type_id text NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  formula_expression text,
  is_prorated boolean NOT NULL DEFAULT true,
  is_recurring boolean NOT NULL DEFAULT true,
  is_statutory boolean NOT NULL DEFAULT false,
  name varchar(150) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'draft',
  taxability_type_id text,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'inactive')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_calculation_type_id ON payroll.salary_components (calculation_type_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_component_type_id ON payroll.salary_components (component_type_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_created_at ON payroll.salary_components (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_deleted_at ON payroll.salary_components (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_effective_from ON payroll.salary_components (effective_from);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_effective_to ON payroll.salary_components (effective_to);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_status ON payroll.salary_components (status);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_taxability_type_id ON payroll.salary_components (taxability_type_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_tenant ON payroll.salary_components (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_tenant_id ON payroll.salary_components (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_components_updated_at ON payroll.salary_components (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payroll_salary_components_tenant_id ON payroll.salary_components (id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_salary_component_code ON payroll.salary_components (tenant_id, code);

CREATE TABLE IF NOT EXISTS payroll.salary_structure_components (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calculation_order integer NOT NULL,
  default_amount numeric(18,2),
  default_percentage numeric(7,4),
  formula_expression text,
  maximum_amount numeric(18,2),
  minimum_amount numeric(18,2),
  salary_component_id text NOT NULL,
  salary_structure_id text NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structure_components_calculation_order ON payroll.salary_structure_components (calculation_order);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structure_components_created_at ON payroll.salary_structure_components (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structure_components_deleted_at ON payroll.salary_structure_components (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structure_components_salary_component_id ON payroll.salary_structure_components (salary_component_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structure_components_salary_structure_id ON payroll.salary_structure_components (salary_structure_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structure_components_tenant ON payroll.salary_structure_components (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structure_components_tenant_id ON payroll.salary_structure_components (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_structure_components_updated_at ON payroll.salary_structure_components (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payroll_salary_structure_components_tenant_id ON payroll.salary_structure_components (id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_structure_component ON payroll.salary_structure_components (tenant_id, salary_structure_id, salary_component_id);

CREATE TABLE IF NOT EXISTS payroll.compensation_change_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approval_transaction_id uuid,
  change_reason_id uuid,
  employee_assignment_id uuid NOT NULL,
  employment_id uuid NOT NULL,
  proposed_compensation_json jsonb NOT NULL,
  proposed_effective_date date NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'PENDING_APPROVAL', 'APPROVED', 'REJECTED', 'APPLIED', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_approval_transaction_id ON payroll.compensation_change_requests (approval_transaction_id);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_change_reason_id ON payroll.compensation_change_requests (change_reason_id);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_created_at ON payroll.compensation_change_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_deleted_at ON payroll.compensation_change_requests (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_employee_assignment_id ON payroll.compensation_change_requests (employee_assignment_id);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_employment_id ON payroll.compensation_change_requests (employment_id);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_tenant ON payroll.compensation_change_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_tenant_id ON payroll.compensation_change_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_compensation_change_requests_updated_at ON payroll.compensation_change_requests (updated_at);

CREATE TABLE IF NOT EXISTS payroll.salary_ranges (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  currency_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  frequency_id uuid NOT NULL,
  grade_id uuid NOT NULL,
  legal_entity_id uuid NOT NULL,
  maximum_amount numeric(18,2) NOT NULL,
  midpoint_amount numeric(18,2) NOT NULL,
  minimum_amount numeric(18,2) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_ranges_created_at ON payroll.salary_ranges (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_ranges_currency_id ON payroll.salary_ranges (currency_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_ranges_deleted_at ON payroll.salary_ranges (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_ranges_grade_id ON payroll.salary_ranges (grade_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_ranges_legal_entity_id ON payroll.salary_ranges (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_ranges_tenant ON payroll.salary_ranges (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_ranges_tenant_id ON payroll.salary_ranges (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_salary_ranges_updated_at ON payroll.salary_ranges (updated_at);

CREATE TABLE IF NOT EXISTS payroll.variable_pay_plans (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calculation_rules_json jsonb NOT NULL DEFAULT '{}',
  code varchar(50) NOT NULL,
  currency_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  name varchar(150) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  target_percentage numeric(7,4),
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payroll_variable_pay_plans_created_at ON payroll.variable_pay_plans (created_at);
CREATE INDEX IF NOT EXISTS idx_payroll_variable_pay_plans_currency_id ON payroll.variable_pay_plans (currency_id);
CREATE INDEX IF NOT EXISTS idx_payroll_variable_pay_plans_deleted_at ON payroll.variable_pay_plans (deleted_at);
CREATE INDEX IF NOT EXISTS idx_payroll_variable_pay_plans_tenant ON payroll.variable_pay_plans (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_variable_pay_plans_tenant_id ON payroll.variable_pay_plans (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payroll_variable_pay_plans_updated_at ON payroll.variable_pay_plans (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_variable_pay_plan ON payroll.variable_pay_plans (tenant_id, code);
