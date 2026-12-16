-- Pilot OSS DDL for erpvendor: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS erpvendor;

CREATE TABLE IF NOT EXISTS erpvendor.vendor_vendors (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_vendor_vendors_code ON erpvendor.vendor_vendors (code);
CREATE INDEX IF NOT EXISTS idx_vendor_vendors_created_at ON erpvendor.vendor_vendors (created_at);
CREATE INDEX IF NOT EXISTS idx_vendor_vendors_deleted_at ON erpvendor.vendor_vendors (deleted_at);
CREATE INDEX IF NOT EXISTS idx_vendor_vendors_status ON erpvendor.vendor_vendors (status);
CREATE INDEX IF NOT EXISTS idx_vendor_vendors_tenant ON erpvendor.vendor_vendors (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vendor_vendors_tenant_id ON erpvendor.vendor_vendors (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vendor_vendors_updated_at ON erpvendor.vendor_vendors (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_vendor_vendors_tenant_id ON erpvendor.vendor_vendors (id, tenant_id);

CREATE TABLE IF NOT EXISTS erpvendor.vendor_vendor_contacts (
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
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_contacts_code ON erpvendor.vendor_vendor_contacts (code);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_contacts_created_at ON erpvendor.vendor_vendor_contacts (created_at);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_contacts_deleted_at ON erpvendor.vendor_vendor_contacts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_contacts_status ON erpvendor.vendor_vendor_contacts (status);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_contacts_tenant ON erpvendor.vendor_vendor_contacts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_contacts_tenant_id ON erpvendor.vendor_vendor_contacts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_contacts_updated_at ON erpvendor.vendor_vendor_contacts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_vendor_vendor_contacts_tenant_id ON erpvendor.vendor_vendor_contacts (id, tenant_id);

CREATE TABLE IF NOT EXISTS erpvendor.vendor_vendor_documents (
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
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_documents_code ON erpvendor.vendor_vendor_documents (code);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_documents_created_at ON erpvendor.vendor_vendor_documents (created_at);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_documents_deleted_at ON erpvendor.vendor_vendor_documents (deleted_at);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_documents_status ON erpvendor.vendor_vendor_documents (status);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_documents_tenant ON erpvendor.vendor_vendor_documents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_documents_tenant_id ON erpvendor.vendor_vendor_documents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vendor_vendor_documents_updated_at ON erpvendor.vendor_vendor_documents (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_vendor_vendor_documents_tenant_id ON erpvendor.vendor_vendor_documents (id, tenant_id);

CREATE TABLE IF NOT EXISTS erpvendor.vendor_suppliers (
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
CREATE INDEX IF NOT EXISTS idx_vendor_suppliers_code ON erpvendor.vendor_suppliers (code);
CREATE INDEX IF NOT EXISTS idx_vendor_suppliers_created_at ON erpvendor.vendor_suppliers (created_at);
CREATE INDEX IF NOT EXISTS idx_vendor_suppliers_deleted_at ON erpvendor.vendor_suppliers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_vendor_suppliers_status ON erpvendor.vendor_suppliers (status);
CREATE INDEX IF NOT EXISTS idx_vendor_suppliers_tenant ON erpvendor.vendor_suppliers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vendor_suppliers_tenant_id ON erpvendor.vendor_suppliers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vendor_suppliers_updated_at ON erpvendor.vendor_suppliers (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_vendor_suppliers_tenant_id ON erpvendor.vendor_suppliers (id, tenant_id);

CREATE TABLE IF NOT EXISTS erpvendor.suppliers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_number varchar(80) NOT NULL,
  party_ref varchar(160) NOT NULL,
  supplier_type varchar(40) NOT NULL,
  legal_name_snapshot varchar(300) NOT NULL,
  onboarding_status varchar(32) NOT NULL DEFAULT 'not_started',
  risk_tier varchar(32),
  activated_at timestamptz,
  suspended_at timestamptz,
  closed_at timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_suppliers_tenant_id_id ON erpvendor.suppliers (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_suppliers_tenant_status ON erpvendor.suppliers (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_suppliers_created_at ON erpvendor.suppliers (created_at);
CREATE INDEX IF NOT EXISTS idx_suppliers_updated_at ON erpvendor.suppliers (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_suppliers_tenant_number ON erpvendor.suppliers (tenant_id, supplier_number);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_sites (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  site_number varchar(80) NOT NULL,
  site_name varchar(300) NOT NULL,
  address_ref varchar(160) NOT NULL,
  country_ref varchar(160) NOT NULL,
  site_type varchar(40) NOT NULL,
  effective_from timestamptz NOT NULL DEFAULT now(),
  effective_to timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_sites_tenant_id_id ON erpvendor.supplier_sites (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_sites_tenant_status ON erpvendor.supplier_sites (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_sites_created_at ON erpvendor.supplier_sites (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_sites_updated_at ON erpvendor.supplier_sites (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_sites_supplier_id ON erpvendor.supplier_sites (tenant_id, supplier_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_sites_tenant_supplier_number ON erpvendor.supplier_sites (tenant_id, supplier_id, site_number);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_contact_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  supplier_site_id uuid,
  crm_contact_ref varchar(160) NOT NULL,
  contact_role varchar(80) NOT NULL,
  primary_flag boolean NOT NULL DEFAULT false,
  effective_from timestamptz NOT NULL DEFAULT now(),
  effective_to timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_contact_refs_tenant_id_id ON erpvendor.supplier_contact_refs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_contact_refs_tenant_status ON erpvendor.supplier_contact_refs (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_contact_refs_created_at ON erpvendor.supplier_contact_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_contact_refs_updated_at ON erpvendor.supplier_contact_refs (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_contact_refs_supplier_id ON erpvendor.supplier_contact_refs (tenant_id, supplier_id);
CREATE INDEX IF NOT EXISTS idx_supplier_contact_refs_supplier_site_id ON erpvendor.supplier_contact_refs (tenant_id, supplier_site_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_contacts_active_primary ON erpvendor.supplier_contact_refs (tenant_id, supplier_id, COALESCE(supplier_site_id, '00000000-0000-0000-0000-000000000000'::uuid), contact_role) WHERE primary_flag AND effective_to IS NULL;

CREATE TABLE IF NOT EXISTS erpvendor.supplier_onboarding_cases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  case_number varchar(80) NOT NULL,
  onboarding_type varchar(40) NOT NULL,
  policy_version_ref varchar(160) NOT NULL,
  workflow_ref varchar(160) NOT NULL,
  submitted_at timestamptz,
  decision varchar(32),
  decision_ref varchar(160),
  decided_at timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_onboarding_cases_tenant_id_id ON erpvendor.supplier_onboarding_cases (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_onboarding_cases_tenant_status ON erpvendor.supplier_onboarding_cases (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_onboarding_cases_created_at ON erpvendor.supplier_onboarding_cases (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_onboarding_cases_updated_at ON erpvendor.supplier_onboarding_cases (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_onboarding_cases_supplier_id ON erpvendor.supplier_onboarding_cases (tenant_id, supplier_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_onboarding_cases_tenant_number ON erpvendor.supplier_onboarding_cases (tenant_id, case_number);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_evidence_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  onboarding_case_id uuid,
  evidence_type varchar(80) NOT NULL,
  document_version_ref varchar(160) NOT NULL,
  document_checksum varchar(128) NOT NULL,
  issued_at date,
  expires_at date,
  verification_status varchar(32) NOT NULL DEFAULT 'pending',
  verification_ref varchar(160),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_evidence_refs_tenant_id_id ON erpvendor.supplier_evidence_refs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_evidence_refs_tenant_status ON erpvendor.supplier_evidence_refs (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_evidence_refs_created_at ON erpvendor.supplier_evidence_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_evidence_refs_updated_at ON erpvendor.supplier_evidence_refs (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_evidence_refs_supplier_id ON erpvendor.supplier_evidence_refs (tenant_id, supplier_id);
CREATE INDEX IF NOT EXISTS idx_supplier_evidence_refs_onboarding_case_id ON erpvendor.supplier_evidence_refs (tenant_id, onboarding_case_id);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_screening_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  run_key varchar(160) NOT NULL,
  policy_version_ref varchar(160) NOT NULL,
  provider_ref varchar(160) NOT NULL,
  input_digest varchar(128) NOT NULL,
  finding_count integer NOT NULL DEFAULT 0,
  risk_tier varchar(32),
  completed_at timestamptz,
  failure_code varchar(80),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_screening_runs_tenant_id_id ON erpvendor.supplier_screening_runs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_screening_runs_tenant_status ON erpvendor.supplier_screening_runs (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_screening_runs_created_at ON erpvendor.supplier_screening_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_screening_runs_updated_at ON erpvendor.supplier_screening_runs (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_screening_runs_supplier_id ON erpvendor.supplier_screening_runs (tenant_id, supplier_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_screening_runs_tenant_key ON erpvendor.supplier_screening_runs (tenant_id, run_key);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_screening_findings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  screening_run_id uuid NOT NULL,
  finding_type varchar(80) NOT NULL,
  severity varchar(24) NOT NULL,
  subject_digest varchar(128) NOT NULL,
  provider_finding_ref varchar(160),
  disposition varchar(32),
  decision_ref varchar(160),
  resolved_at timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_screening_findings_tenant_id_id ON erpvendor.supplier_screening_findings (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_screening_findings_tenant_status ON erpvendor.supplier_screening_findings (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_screening_findings_created_at ON erpvendor.supplier_screening_findings (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_screening_findings_updated_at ON erpvendor.supplier_screening_findings (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_screening_findings_screening_run_id ON erpvendor.supplier_screening_findings (tenant_id, screening_run_id);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_qualification_assessments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  supplier_site_id uuid,
  scheme_version_ref varchar(160) NOT NULL,
  assessment_number varchar(80) NOT NULL,
  evidence_digest varchar(128) NOT NULL,
  score numeric(18,6),
  decision varchar(32),
  restriction_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  valid_until timestamptz,
  decision_ref varchar(160),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_qualification_assessments_tenant_id_id ON erpvendor.supplier_qualification_assessments (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_qualification_assessments_tenant_status ON erpvendor.supplier_qualification_assessments (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_qualification_assessments_created_at ON erpvendor.supplier_qualification_assessments (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_qualification_assessments_updated_at ON erpvendor.supplier_qualification_assessments (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_qualification_assessments_supplier_id ON erpvendor.supplier_qualification_assessments (tenant_id, supplier_id);
CREATE INDEX IF NOT EXISTS idx_supplier_qualification_assessments_supplier_site_id ON erpvendor.supplier_qualification_assessments (tenant_id, supplier_site_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_qualification_assessments_tenant_number ON erpvendor.supplier_qualification_assessments (tenant_id, assessment_number);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_commercial_eligibilities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  business_unit_ref varchar(160),
  category_ref varchar(160) NOT NULL,
  qualification_assessment_id uuid NOT NULL,
  contract_version_ref varchar(160),
  catalog_version_ref varchar(160),
  eligibility varchar(24) NOT NULL,
  restriction_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  effective_from timestamptz NOT NULL DEFAULT now(),
  effective_to timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_commercial_eligibilities_tenant_id_id ON erpvendor.supplier_commercial_eligibilities (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_commercial_eligibilities_tenant_status ON erpvendor.supplier_commercial_eligibilities (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_commercial_eligibilities_created_at ON erpvendor.supplier_commercial_eligibilities (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_commercial_eligibilities_updated_at ON erpvendor.supplier_commercial_eligibilities (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_commercial_eligibilities_supplier_id ON erpvendor.supplier_commercial_eligibilities (tenant_id, supplier_id);
CREATE INDEX IF NOT EXISTS idx_supplier_commercial_eligibilities_qualification_assessment_id ON erpvendor.supplier_commercial_eligibilities (tenant_id, qualification_assessment_id);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_payee_destination_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  destination_ref varchar(160) NOT NULL,
  destination_version varchar(80) NOT NULL,
  masked_label varchar(160) NOT NULL,
  verification_ref varchar(160) NOT NULL,
  workflow_decision_ref varchar(160) NOT NULL,
  effective_from timestamptz NOT NULL DEFAULT now(),
  effective_to timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_payee_destination_refs_tenant_id_id ON erpvendor.supplier_payee_destination_refs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_payee_destination_refs_tenant_status ON erpvendor.supplier_payee_destination_refs (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_payee_destination_refs_created_at ON erpvendor.supplier_payee_destination_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_payee_destination_refs_updated_at ON erpvendor.supplier_payee_destination_refs (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_payee_destination_refs_supplier_id ON erpvendor.supplier_payee_destination_refs (tenant_id, supplier_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_payee_active ON erpvendor.supplier_payee_destination_refs (tenant_id, supplier_id) WHERE effective_to IS NULL;

CREATE TABLE IF NOT EXISTS erpvendor.supplier_performance_reviews (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  review_period_start date NOT NULL,
  review_period_end date NOT NULL,
  source_watermark varchar(160) NOT NULL,
  metric_values jsonb NOT NULL DEFAULT '{}'::jsonb,
  overall_score numeric(18,6),
  rating varchar(32),
  workflow_decision_ref varchar(160),
  published_at timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_performance_reviews_tenant_id_id ON erpvendor.supplier_performance_reviews (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_performance_reviews_tenant_status ON erpvendor.supplier_performance_reviews (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_performance_reviews_created_at ON erpvendor.supplier_performance_reviews (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_performance_reviews_updated_at ON erpvendor.supplier_performance_reviews (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_performance_reviews_supplier_id ON erpvendor.supplier_performance_reviews (tenant_id, supplier_id);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_lifecycle_actions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  action_type varchar(40) NOT NULL,
  reason_code varchar(80) NOT NULL,
  reason_text text,
  workflow_ref varchar(160) NOT NULL,
  impact_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
  decision varchar(32),
  decision_ref varchar(160),
  effective_at timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_lifecycle_actions_tenant_id_id ON erpvendor.supplier_lifecycle_actions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_lifecycle_actions_tenant_status ON erpvendor.supplier_lifecycle_actions (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_lifecycle_actions_created_at ON erpvendor.supplier_lifecycle_actions (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_lifecycle_actions_updated_at ON erpvendor.supplier_lifecycle_actions (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_lifecycle_actions_supplier_id ON erpvendor.supplier_lifecycle_actions (tenant_id, supplier_id);

CREATE TABLE IF NOT EXISTS erpvendor.supplier_portal_memberships (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  supplier_id uuid NOT NULL,
  principal_ref varchar(160) NOT NULL,
  role_ref varchar(160) NOT NULL,
  scope_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  valid_from timestamptz NOT NULL DEFAULT now(),
  valid_until timestamptz,
  auth_grant_ref varchar(160) NOT NULL,
  revoked_at timestamptz,
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_portal_memberships_tenant_id_id ON erpvendor.supplier_portal_memberships (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_portal_memberships_tenant_status ON erpvendor.supplier_portal_memberships (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_portal_memberships_created_at ON erpvendor.supplier_portal_memberships (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_portal_memberships_updated_at ON erpvendor.supplier_portal_memberships (updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_portal_memberships_supplier_id ON erpvendor.supplier_portal_memberships (tenant_id, supplier_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_portal_active_principal ON erpvendor.supplier_portal_memberships (tenant_id, supplier_id, principal_ref) WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS erpvendor.supplier_reconciliation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by_ref varchar(160) NOT NULL,
  updated_by_ref varchar(160) NOT NULL,
  run_key varchar(160) NOT NULL,
  reconciliation_type varchar(80) NOT NULL,
  source_watermark varchar(160) NOT NULL,
  cursor_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  checked_count bigint NOT NULL DEFAULT 0,
  mismatch_count bigint NOT NULL DEFAULT 0,
  repaired_count bigint NOT NULL DEFAULT 0,
  result_digest varchar(128),
  completed_at timestamptz,
  failure_code varchar(80),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (row_version > 0),
  CHECK (updated_at >= created_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_reconciliation_runs_tenant_id_id ON erpvendor.supplier_reconciliation_runs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_supplier_reconciliation_runs_tenant_status ON erpvendor.supplier_reconciliation_runs (tenant_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_supplier_reconciliation_runs_created_at ON erpvendor.supplier_reconciliation_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_supplier_reconciliation_runs_updated_at ON erpvendor.supplier_reconciliation_runs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_supplier_reconciliation_runs_tenant_key ON erpvendor.supplier_reconciliation_runs (tenant_id, run_key);
