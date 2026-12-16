-- Pilot OSS DDL for egovernance: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS egovernance;

CREATE TABLE IF NOT EXISTS egovernance.citizens (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  full_name varchar(200) NOT NULL,
  email varchar(200),
  phone varchar(40),
  national_id varchar(80),
  address varchar(400),
  verification varchar(40) NOT NULL DEFAULT 'pending',
  status varchar(40) NOT NULL DEFAULT 'active',
  CHECK (status IN ('active', 'inactive', 'blocked', 'archived')),
  CHECK (verification IN ('pending', 'verified', 'rejected', 'expired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_citizens_tenant_id ON egovernance.citizens (tenant_id);
CREATE INDEX IF NOT EXISTS idx_citizens_full_name ON egovernance.citizens (full_name);
CREATE INDEX IF NOT EXISTS idx_citizens_email ON egovernance.citizens (email);
CREATE INDEX IF NOT EXISTS idx_citizens_phone ON egovernance.citizens (phone);
CREATE INDEX IF NOT EXISTS idx_citizens_national_id ON egovernance.citizens (national_id);
CREATE INDEX IF NOT EXISTS idx_citizens_verification ON egovernance.citizens (verification);
CREATE INDEX IF NOT EXISTS idx_citizens_status ON egovernance.citizens (status);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_citizens_tenant_id_id ON egovernance.citizens (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_citizens_created_at ON egovernance.citizens (created_at);
CREATE INDEX IF NOT EXISTS idx_citizens_updated_at ON egovernance.citizens (updated_at);

CREATE TABLE IF NOT EXISTS egovernance.service_catalog (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  name varchar(200) NOT NULL,
  category varchar(120),
  description varchar(2000),
  department varchar(200),
  sla_hours bigint NOT NULL DEFAULT 0,
  fee_cents bigint NOT NULL DEFAULT 0,
  eligibility varchar(2000),
  status varchar(40) NOT NULL DEFAULT 'active',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_service_catalog_tenant_id ON egovernance.service_catalog (tenant_id);
CREATE INDEX IF NOT EXISTS idx_service_catalog_code ON egovernance.service_catalog (code);
CREATE INDEX IF NOT EXISTS idx_service_catalog_name ON egovernance.service_catalog (name);
CREATE INDEX IF NOT EXISTS idx_service_catalog_category ON egovernance.service_catalog (category);
CREATE INDEX IF NOT EXISTS idx_service_catalog_department ON egovernance.service_catalog (department);
CREATE INDEX IF NOT EXISTS idx_service_catalog_status ON egovernance.service_catalog (status);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_service_catalog_tenant_id_id ON egovernance.service_catalog (tenant_id, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_service_catalog_tenant_code ON egovernance.service_catalog (tenant_id, code);
CREATE INDEX IF NOT EXISTS idx_service_catalog_created_at ON egovernance.service_catalog (created_at);
CREATE INDEX IF NOT EXISTS idx_service_catalog_updated_at ON egovernance.service_catalog (updated_at);

CREATE TABLE IF NOT EXISTS egovernance.applications (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  citizen_id varchar(36) NOT NULL,
  service_id varchar(36) NOT NULL,
  reference_number varchar(80) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'submitted',
  priority varchar(40) NOT NULL DEFAULT 'normal',
  submitted_at varchar(40) NOT NULL,
  due_at varchar(40),
  payload text,
  notes varchar(2000),
  CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
  CHECK (status IN ('submitted', 'under_review', 'returned_for_correction', 'approved', 'rejected', 'withdrawn', 'expired', 'fulfilled', 'closed', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_applications_tenant_id ON egovernance.applications (tenant_id);
CREATE INDEX IF NOT EXISTS idx_applications_citizen_id ON egovernance.applications (citizen_id);
CREATE INDEX IF NOT EXISTS idx_applications_service_id ON egovernance.applications (service_id);
CREATE INDEX IF NOT EXISTS idx_applications_status ON egovernance.applications (status);
CREATE INDEX IF NOT EXISTS idx_applications_priority ON egovernance.applications (priority);
CREATE INDEX IF NOT EXISTS idx_applications_submitted_at ON egovernance.applications (submitted_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_applications_tenant_ref ON egovernance.applications (tenant_id, reference_number);
CREATE INDEX IF NOT EXISTS idx_applications_due_at ON egovernance.applications (due_at);
CREATE INDEX IF NOT EXISTS idx_applications_reference_number ON egovernance.applications (reference_number);
CREATE INDEX IF NOT EXISTS idx_applications_tenant_citizen ON egovernance.applications (tenant_id, citizen_id);
CREATE INDEX IF NOT EXISTS idx_applications_tenant_service ON egovernance.applications (tenant_id, service_id);
CREATE INDEX IF NOT EXISTS idx_applications_created_at ON egovernance.applications (created_at);
CREATE INDEX IF NOT EXISTS idx_applications_updated_at ON egovernance.applications (updated_at);

CREATE TABLE IF NOT EXISTS egovernance.grievances (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  citizen_id varchar(36),
  category varchar(120) NOT NULL,
  subject varchar(200) NOT NULL,
  description varchar(4000),
  status varchar(40) NOT NULL DEFAULT 'open',
  severity varchar(40) NOT NULL DEFAULT 'medium',
  channel varchar(40) NOT NULL DEFAULT 'web',
  assigned_to varchar(120),
  resolved_at varchar(40),
  reference_number varchar(80) NOT NULL,
  CHECK (channel IN ('web', 'mobile', 'kiosk', 'office', 'phone', 'email')),
  CHECK (severity IN ('low', 'medium', 'high', 'critical')),
  CHECK (status IN ('open', 'triaged', 'assigned', 'in_progress', 'resolved', 'closed', 'reopened', 'rejected', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_grievances_tenant_id ON egovernance.grievances (tenant_id);
CREATE INDEX IF NOT EXISTS idx_grievances_citizen_id ON egovernance.grievances (citizen_id);
CREATE INDEX IF NOT EXISTS idx_grievances_category ON egovernance.grievances (category);
CREATE INDEX IF NOT EXISTS idx_grievances_subject ON egovernance.grievances (subject);
CREATE INDEX IF NOT EXISTS idx_grievances_status ON egovernance.grievances (status);
CREATE INDEX IF NOT EXISTS idx_grievances_severity ON egovernance.grievances (severity);
CREATE INDEX IF NOT EXISTS idx_grievances_channel ON egovernance.grievances (channel);
CREATE INDEX IF NOT EXISTS idx_grievances_assigned_to ON egovernance.grievances (assigned_to);
CREATE INDEX IF NOT EXISTS idx_grievances_resolved_at ON egovernance.grievances (resolved_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_grievances_tenant_ref ON egovernance.grievances (tenant_id, reference_number);
CREATE INDEX IF NOT EXISTS idx_grievances_tenant_citizen ON egovernance.grievances (tenant_id, citizen_id);
CREATE INDEX IF NOT EXISTS idx_grievances_created_at ON egovernance.grievances (created_at);
CREATE INDEX IF NOT EXISTS idx_grievances_updated_at ON egovernance.grievances (updated_at);

CREATE TABLE IF NOT EXISTS egovernance.egov_capture_sessions (
  id uuid PRIMARY KEY,
  challenge_nonce_hash char(64) NOT NULL,
  challenge_expires_at timestamptz NOT NULL,
  device_attestation_ref text,
  capture_policy_snapshot jsonb NOT NULL,
  capture_policy_digest char(64) NOT NULL,
  resume_next_ordinal integer NOT NULL DEFAULT 0,
  status text NOT NULL,
  sealed_at timestamptz,
  quarantine_reason_code text,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_capture_sessions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_capture_sessions_challenge_nonce_hash_tenant_id UNIQUE (tenant_id, challenge_nonce_hash),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (challenge_nonce_hash ~ '^[0-9a-f]{64}$' AND capture_policy_digest ~ '^[0-9a-f]{64}$'),
  CHECK (jsonb_typeof(capture_policy_snapshot)='object'),
  CHECK (resume_next_ordinal>=0),
  CHECK (status IN ('ISSUED','CAPTURING','SEAL_PENDING','SEALED','EXPIRED','QUARANTINED')),
  CHECK (sealed_at IS NULL OR status='SEALED'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_capture_sessions_active ON egovernance.egov_capture_sessions (tenant_id, status, challenge_expires_at);
CREATE INDEX IF NOT EXISTS idx_egov_capture_sessions_tenant_purge ON egovernance.egov_capture_sessions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_ecs_created_at ON egovernance.egov_capture_sessions (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ecs_updated_at ON egovernance.egov_capture_sessions (updated_at, tenant_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_capture_segments (
  id uuid PRIMARY KEY,
  session_id uuid NOT NULL,
  ordinal integer NOT NULL,
  document_version_ref text NOT NULL,
  sha256 char(64) NOT NULL,
  byte_length bigint NOT NULL,
  captured_started_at timestamptz,
  captured_ended_at timestamptz,
  location_evidence jsonb NOT NULL DEFAULT '{}'::jsonb,
  sensor_evidence jsonb NOT NULL DEFAULT '{}'::jsonb,
  received_at timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_capture_segments_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_capture_segments_ordinal_session_id_tenant_id UNIQUE (tenant_id, session_id, ordinal),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (ordinal>=0),
  CHECK (sha256 ~ '^[0-9a-f]{64}$'),
  CHECK (byte_length>0),
  CHECK (jsonb_typeof(location_evidence)='object' AND jsonb_typeof(sensor_evidence)='object'),
  CHECK (captured_ended_at IS NULL OR captured_started_at IS NULL OR captured_ended_at>=captured_started_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_capture_segments_tenant_purge ON egovernance.egov_capture_segments (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_ecsg_created_at ON egovernance.egov_capture_segments (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ecsg_updated_at ON egovernance.egov_capture_segments (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ecsg_session ON egovernance.egov_capture_segments (tenant_id, session_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_evidence_manifests (
  id uuid PRIMARY KEY,
  session_id uuid NOT NULL,
  classification text NOT NULL,
  manifest_version integer NOT NULL,
  canonical_manifest jsonb NOT NULL,
  manifest_sha256 char(64) NOT NULL,
  segment_count integer NOT NULL,
  total_bytes bigint NOT NULL,
  document_package_ref text NOT NULL,
  worm_policy_ref text NOT NULL,
  sealed_at timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_evidence_manifests_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_evidence_manifests_manifest_version_session_id_tenant_id UNIQUE (tenant_id, session_id, manifest_version),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (classification IN ('IN_APP_CAPTURE','SUPPORTING_MEDIA')),
  CHECK (manifest_version>0 AND segment_count>0 AND total_bytes>0),
  CHECK (jsonb_typeof(canonical_manifest)='object'),
  CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_evidence_manifests_tenant_purge ON egovernance.egov_evidence_manifests (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_eem_created_at ON egovernance.egov_evidence_manifests (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_eem_updated_at ON egovernance.egov_evidence_manifests (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_eem_session ON egovernance.egov_evidence_manifests (tenant_id, session_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_evidence_attestations (
  id uuid PRIMARY KEY,
  session_id uuid NOT NULL,
  attestation_kind text NOT NULL,
  attestation_ref text,
  attestation_digest char(64),
  result text NOT NULL,
  reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  assessed_at timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_evidence_attestations_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (attestation_kind IN ('DEVICE','CAPTURE_APP','LOCATION','SENSOR','MANIFEST')),
  CHECK (result IN ('VERIFIED','DEGRADED','FAILED','UNAVAILABLE')),
  CHECK (attestation_digest IS NULL OR attestation_digest ~ '^[0-9a-f]{64}$'),
  CHECK (jsonb_typeof(reason_codes)='array'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_evidence_attestations_tenant_purge ON egovernance.egov_evidence_attestations (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_attestations_tenant_session ON egovernance.egov_evidence_attestations (tenant_id, session_id);
CREATE INDEX IF NOT EXISTS idx_eea_created_at ON egovernance.egov_evidence_attestations (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_eea_updated_at ON egovernance.egov_evidence_attestations (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_eea_session ON egovernance.egov_evidence_attestations (tenant_id, session_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_grievance_cases (
  id uuid PRIMARY KEY,
  case_number text NOT NULL,
  complainant_actor_ref text,
  privacy_mode text NOT NULL,
  category_code text NOT NULL,
  jurisdiction_ref text,
  jurisdiction_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
  summary text NOT NULL,
  urgency text NOT NULL,
  status text NOT NULL,
  submitted_at timestamptz NOT NULL,
  closed_at timestamptz,
  reopened_from_case_id uuid,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_grievance_cases_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_grievance_cases_case_number_tenant_id UNIQUE (tenant_id, case_number),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (privacy_mode IN ('PUBLIC_AFTER_APPROVAL','CONFIDENTIAL','RESTRICTED_REVIEWERS','ANONYMOUS')),
  CHECK ((privacy_mode='ANONYMOUS' AND complainant_actor_ref IS NULL) OR privacy_mode<>'ANONYMOUS'),
  CHECK (urgency IN ('ROUTINE','PRIORITY','URGENT','IMMEDIATE_SAFETY')),
  CHECK (status IN ('SUBMITTED','SAFETY_REVIEW','TRIAGE','VERIFYING','AWAITING_AGENCY','DISCLOSURE_REVIEW','PUBLISHED','REMEDIATION_REVIEW','RESOLVED','CLOSED','REOPENED','WITHDRAWN')),
  CHECK (jsonb_typeof(jurisdiction_snapshot)='object'),
  CHECK (closed_at IS NULL OR closed_at>=submitted_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_cases_queue ON egovernance.egov_grievance_cases (tenant_id, status, urgency, submitted_at);
CREATE INDEX IF NOT EXISTS idx_egov_grievance_cases_tenant_purge ON egovernance.egov_grievance_cases (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_cases_tenant_reopened ON egovernance.egov_grievance_cases (tenant_id, reopened_from_case_id);
CREATE INDEX IF NOT EXISTS idx_egc_created_at ON egovernance.egov_grievance_cases (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_egc_updated_at ON egovernance.egov_grievance_cases (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_egc_reopened_from_case ON egovernance.egov_grievance_cases (tenant_id, reopened_from_case_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_anonymous_recovery (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  verifier_digest char(64) NOT NULL,
  notification_contact_ref text,
  issued_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  rotated_at timestamptz,
  revoked_at timestamptz,
  status text NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_anonymous_recovery_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (verifier_digest ~ '^[0-9a-f]{64}$'),
  CHECK (status IN ('ACTIVE','ROTATED','REVOKED','EXPIRED')),
  CHECK (expires_at>issued_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_egov_anonymous_recovery_active ON egovernance.egov_anonymous_recovery (tenant_id, case_id) WHERE status='ACTIVE';
CREATE INDEX IF NOT EXISTS idx_egov_anonymous_recovery_tenant_purge ON egovernance.egov_anonymous_recovery (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_recovery_tenant_case ON egovernance.egov_anonymous_recovery (tenant_id, case_id);
CREATE INDEX IF NOT EXISTS idx_ear_created_at ON egovernance.egov_anonymous_recovery (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ear_updated_at ON egovernance.egov_anonymous_recovery (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ear_case ON egovernance.egov_anonymous_recovery (tenant_id, case_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_case_evidence (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  manifest_id uuid NOT NULL,
  evidence_role text NOT NULL,
  bound_at timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_case_evidence_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_case_evidence_case_id_evidence_role_manifest_id_tenant_id UNIQUE (tenant_id, case_id, manifest_id, evidence_role),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (evidence_role IN ('PRIMARY','SUPPORTING','AGENCY_RESPONSE','REMEDIATION','APPEAL')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_case_evidence_tenant_purge ON egovernance.egov_case_evidence (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_ece_created_at ON egovernance.egov_case_evidence (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ece_updated_at ON egovernance.egov_case_evidence (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ece_manifest ON egovernance.egov_case_evidence (tenant_id, manifest_id);
CREATE INDEX IF NOT EXISTS idx_ece_case ON egovernance.egov_case_evidence (tenant_id, case_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_triage_decisions (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  decision_version integer NOT NULL,
  safety_level text NOT NULL,
  urgency text NOT NULL,
  jurisdiction_status text NOT NULL,
  jurisdiction_ref text,
  duplicate_status text NOT NULL,
  duplicate_case_id uuid,
  reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  ai_run_ref text,
  reviewer_actor_ref text NOT NULL,
  decided_at timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_triage_decisions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_triage_decisions_case_id_decision_version_tenant_id UNIQUE (tenant_id, case_id, decision_version),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (decision_version>0),
  CHECK (safety_level IN ('NONE','SENSITIVE','HIGH_RISK','IMMINENT_HARM')),
  CHECK (urgency IN ('ROUTINE','PRIORITY','URGENT','IMMEDIATE_SAFETY')),
  CHECK (jurisdiction_status IN ('RESOLVED','UNRESOLVED','REFERRED','OUT_OF_SCOPE')),
  CHECK (duplicate_status IN ('NOT_CHECKED','NO_MATCH','CANDIDATE','LINKED','MERGED','REJECTED')),
  CHECK (jsonb_typeof(reason_codes)='array'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_triage_case ON egovernance.egov_triage_decisions (tenant_id, case_id, decision_version);
CREATE INDEX IF NOT EXISTS idx_egov_triage_decisions_tenant_purge ON egovernance.egov_triage_decisions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_etd_created_at ON egovernance.egov_triage_decisions (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_etd_updated_at ON egovernance.egov_triage_decisions (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_etd_duplicate_case ON egovernance.egov_triage_decisions (tenant_id, duplicate_case_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_verification_assessments (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  assessment_version integer NOT NULL,
  evidence_confidence text NOT NULL,
  claim_confidence text NOT NULL,
  evidence_reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  claim_reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  evidence_set_digest char(64) NOT NULL,
  ai_run_ref text,
  reviewer_actor_ref text NOT NULL,
  assessed_at timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_verification_assessments_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_verification_assessments_assessment_version_case_id_tenant_id UNIQUE (tenant_id, case_id, assessment_version),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (assessment_version>0),
  CHECK (evidence_confidence IN ('UNASSESSED','LOW','MEDIUM','HIGH','INCONCLUSIVE')),
  CHECK (claim_confidence IN ('UNASSESSED','LOW','MEDIUM','HIGH','INCONCLUSIVE')),
  CHECK (jsonb_typeof(evidence_reason_codes)='array' AND jsonb_typeof(claim_reason_codes)='array'),
  CHECK (evidence_set_digest ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_verification_case ON egovernance.egov_verification_assessments (tenant_id, case_id, assessment_version);
CREATE INDEX IF NOT EXISTS idx_egov_verification_assessments_tenant_purge ON egovernance.egov_verification_assessments (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_eva_created_at ON egovernance.egov_verification_assessments (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_eva_updated_at ON egovernance.egov_verification_assessments (updated_at, tenant_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_agency_notices (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  agency_ref text NOT NULL,
  agency_snapshot jsonb NOT NULL,
  notice_document_ref text NOT NULL,
  notice_version integer NOT NULL,
  sla_policy_snapshot jsonb NOT NULL,
  issued_at timestamptz NOT NULL,
  due_at timestamptz NOT NULL,
  acknowledged_at timestamptz,
  status text NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_agency_notices_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_agency_notices_case_id_notice_version_tenant_id UNIQUE (tenant_id, case_id, notice_version),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (notice_version>0 AND due_at>=issued_at),
  CHECK (jsonb_typeof(agency_snapshot)='object' AND jsonb_typeof(sla_policy_snapshot)='object'),
  CHECK (status IN ('ISSUED','DELIVERED','ACKNOWLEDGED','RESPONDED','BREACHED','CANCELLED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_notices_sla ON egovernance.egov_agency_notices (tenant_id, status, due_at);
CREATE INDEX IF NOT EXISTS idx_egov_agency_notices_tenant_purge ON egovernance.egov_agency_notices (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_ean_created_at ON egovernance.egov_agency_notices (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ean_updated_at ON egovernance.egov_agency_notices (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ean_case ON egovernance.egov_agency_notices (tenant_id, case_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_agency_responses (
  id uuid PRIMARY KEY,
  notice_id uuid NOT NULL,
  response_version integer NOT NULL,
  response_document_ref text NOT NULL,
  responder_actor_ref text NOT NULL,
  response_summary text NOT NULL,
  submitted_at timestamptz NOT NULL,
  timeliness text NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_agency_responses_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_agency_responses_notice_id_response_version_tenant_id UNIQUE (tenant_id, notice_id, response_version),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (response_version>0),
  CHECK (timeliness IN ('ON_TIME','LATE','DISPUTED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_agency_responses_tenant_purge ON egovernance.egov_agency_responses (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_earsp_created_at ON egovernance.egov_agency_responses (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_earsp_updated_at ON egovernance.egov_agency_responses (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_earsp_notice ON egovernance.egov_agency_responses (tenant_id, notice_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_consent_receipts (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  purpose_code text NOT NULL,
  notice_version text NOT NULL,
  decision text NOT NULL,
  scope_snapshot jsonb NOT NULL,
  subject_actor_ref text,
  evidence_digest char(64) NOT NULL,
  decided_at timestamptz NOT NULL,
  expires_at timestamptz,
  supersedes_id uuid,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_consent_receipts_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (decision IN ('GRANTED','DENIED','WITHDRAWN','NOT_REQUIRED')),
  CHECK (jsonb_typeof(scope_snapshot)='object'),
  CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_consent_receipts_tenant_purge ON egovernance.egov_consent_receipts (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_consent_tenant_case ON egovernance.egov_consent_receipts (tenant_id, case_id);
CREATE INDEX IF NOT EXISTS idx_egov_consent_tenant_supersedes ON egovernance.egov_consent_receipts (tenant_id, supersedes_id);
CREATE INDEX IF NOT EXISTS idx_ecr_created_at ON egovernance.egov_consent_receipts (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ecr_updated_at ON egovernance.egov_consent_receipts (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ecr_case ON egovernance.egov_consent_receipts (tenant_id, case_id);
CREATE INDEX IF NOT EXISTS idx_ecr_supersedes ON egovernance.egov_consent_receipts (tenant_id, supersedes_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_response_rights (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  offer_version integer NOT NULL,
  subject_ref text NOT NULL,
  notice_intent_ref text,
  offered_at timestamptz NOT NULL,
  due_at timestamptz NOT NULL,
  responded_at timestamptz,
  waived_at timestamptz,
  exception_code text,
  exception_review_ref text,
  status text NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_response_rights_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_response_rights_case_id_offer_version_tenant_id UNIQUE (tenant_id, case_id, offer_version),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (offer_version>0 AND due_at>=offered_at),
  CHECK (status IN ('OFFERED','RESPONDED','WAIVED','EXPIRED','EXCEPTION_APPROVED')),
  CHECK ((status='EXCEPTION_APPROVED')=(exception_code IS NOT NULL AND exception_review_ref IS NOT NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_response_rights_tenant_purge ON egovernance.egov_response_rights (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_err_created_at ON egovernance.egov_response_rights (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_err_updated_at ON egovernance.egov_response_rights (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_err_case ON egovernance.egov_response_rights (tenant_id, case_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_redaction_derivatives (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  source_manifest_id uuid NOT NULL,
  derivative_document_ref text NOT NULL,
  derivative_sha256 char(64) NOT NULL,
  operation_manifest jsonb NOT NULL,
  redaction_reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_redaction_derivatives_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_redaction_derivatives_derivative_document_ref_tenant_id UNIQUE (tenant_id, derivative_document_ref),
  CONSTRAINT uq_egov_redaction_derivatives_tenant_id_case UNIQUE (tenant_id, id, case_id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (derivative_sha256 ~ '^[0-9a-f]{64}$'),
  CHECK (jsonb_typeof(operation_manifest)='array' AND jsonb_typeof(redaction_reason_codes)='array'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_redaction_derivatives_tenant_purge ON egovernance.egov_redaction_derivatives (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_redactions_tenant_manifest ON egovernance.egov_redaction_derivatives (tenant_id, source_manifest_id);
CREATE INDEX IF NOT EXISTS idx_erd_created_at ON egovernance.egov_redaction_derivatives (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_erd_updated_at ON egovernance.egov_redaction_derivatives (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_erd_case ON egovernance.egov_redaction_derivatives (tenant_id, case_id);
CREATE INDEX IF NOT EXISTS idx_erd_source_manifest ON egovernance.egov_redaction_derivatives (tenant_id, source_manifest_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_disclosure_reviews (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  derivative_id uuid NOT NULL,
  review_version integer NOT NULL,
  review_kind text NOT NULL,
  decision text NOT NULL,
  reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  workflow_execution_ref text NOT NULL,
  reviewer_actor_ref text NOT NULL,
  decided_at timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_disclosure_reviews_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_disclosure_reviews_derivative_id_review_kind_review_version_tenant_id UNIQUE (tenant_id, derivative_id, review_version, review_kind),
  CONSTRAINT uq_egov_disclosure_reviews_tenant_id_case_derivative UNIQUE (tenant_id, id, case_id, derivative_id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (review_version>0),
  CHECK (review_kind IN ('LEGAL','POLICY')),
  CHECK (decision IN ('APPROVED','REJECTED','CHANGES_REQUIRED')),
  CHECK (jsonb_typeof(reason_codes)='array'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_disclosure_reviews_tenant_purge ON egovernance.egov_disclosure_reviews (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_disclosure_tenant_derivative_case ON egovernance.egov_disclosure_reviews (tenant_id, derivative_id, case_id);
CREATE INDEX IF NOT EXISTS idx_edr_created_at ON egovernance.egov_disclosure_reviews (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_edr_updated_at ON egovernance.egov_disclosure_reviews (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_edr_case ON egovernance.egov_disclosure_reviews (tenant_id, case_id);
CREATE INDEX IF NOT EXISTS idx_edr_derivative ON egovernance.egov_disclosure_reviews (tenant_id, derivative_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_publication_packages (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  derivative_id uuid NOT NULL,
  package_version integer NOT NULL,
  narrative jsonb NOT NULL,
  authenticity_label text NOT NULL,
  label_explanation text NOT NULL,
  agency_response_version integer,
  legal_review_id uuid NOT NULL,
  policy_review_id uuid NOT NULL,
  package_digest char(64) NOT NULL,
  approved_at timestamptz NOT NULL,
  supersedes_package_id uuid,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_publication_packages_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_publication_packages_case_id_package_version_tenant_id UNIQUE (tenant_id, case_id, package_version),
  CONSTRAINT uq_egov_publication_packages_tenant_id_case UNIQUE (tenant_id, id, case_id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (package_version>0),
  CHECK (jsonb_typeof(narrative)='object'),
  CHECK (authenticity_label IN ('CAPTURE_INTEGRITY_VERIFIED','EDITED_DERIVATIVE','SOURCE_UNVERIFIED','CLAIM_UNVERIFIED')),
  CHECK (legal_review_id<>policy_review_id),
  CHECK (package_digest ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_publication_packages_tenant_purge ON egovernance.egov_publication_packages (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_packages_tenant_derivative_case ON egovernance.egov_publication_packages (tenant_id, derivative_id, case_id);
CREATE INDEX IF NOT EXISTS idx_egov_packages_tenant_legal_case_derivative ON egovernance.egov_publication_packages (tenant_id, legal_review_id, case_id, derivative_id);
CREATE INDEX IF NOT EXISTS idx_egov_packages_tenant_policy_case_derivative ON egovernance.egov_publication_packages (tenant_id, policy_review_id, case_id, derivative_id);
CREATE INDEX IF NOT EXISTS idx_egov_packages_tenant_supersedes ON egovernance.egov_publication_packages (tenant_id, supersedes_package_id);
CREATE INDEX IF NOT EXISTS idx_epp_created_at ON egovernance.egov_publication_packages (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_epp_updated_at ON egovernance.egov_publication_packages (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_epp_derivative ON egovernance.egov_publication_packages (tenant_id, derivative_id);
CREATE INDEX IF NOT EXISTS idx_epp_legal_review ON egovernance.egov_publication_packages (tenant_id, legal_review_id);
CREATE INDEX IF NOT EXISTS idx_epp_policy_review ON egovernance.egov_publication_packages (tenant_id, policy_review_id);
CREATE INDEX IF NOT EXISTS idx_epp_supersedes ON egovernance.egov_publication_packages (tenant_id, supersedes_package_id);
CREATE INDEX IF NOT EXISTS idx_epp_case ON egovernance.egov_publication_packages (tenant_id, case_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_publication_channel_jobs (
  id uuid PRIMARY KEY,
  package_id uuid NOT NULL,
  channel_kind text NOT NULL,
  channel_ref text NOT NULL,
  base_job_ref text NOT NULL,
  owner_job_ref text,
  owner_post_ref text,
  requested_at timestamptz NOT NULL,
  last_observed_at timestamptz,
  completed_at timestamptz,
  observed_status text NOT NULL,
  last_error_code text,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_publication_channel_jobs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_publication_channel_jobs_channel_kind_channel_ref_package_id_tenant_id UNIQUE (tenant_id, package_id, channel_kind, channel_ref),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (channel_kind IN ('SITE','SOCIAL')),
  CHECK (observed_status IN ('REQUESTED','OWNER_ACCEPTED','PUBLISHED','FAILED','UNKNOWN','CORRECTED','TAKEN_DOWN')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_publication_reconcile ON egovernance.egov_publication_channel_jobs (tenant_id, observed_status, last_observed_at);
CREATE INDEX IF NOT EXISTS idx_egov_publication_channel_jobs_tenant_purge ON egovernance.egov_publication_channel_jobs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_epcj_created_at ON egovernance.egov_publication_channel_jobs (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_epcj_updated_at ON egovernance.egov_publication_channel_jobs (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_epcj_package ON egovernance.egov_publication_channel_jobs (tenant_id, package_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_case_challenges (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  package_id uuid,
  challenge_type text NOT NULL,
  challenger_actor_ref text,
  grounds_codes jsonb NOT NULL,
  supporting_document_ref text,
  workflow_execution_ref text,
  decision text NOT NULL,
  decision_reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  filed_at timestamptz NOT NULL,
  decided_at timestamptz,
  supersedes_challenge_id uuid,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_case_challenges_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (challenge_type IN ('CORRECTION','TAKEDOWN','APPEAL')),
  CHECK (decision IN ('PENDING','UPHELD','PARTIALLY_UPHELD','REJECTED','WITHDRAWN')),
  CHECK (jsonb_typeof(grounds_codes)='array' AND jsonb_typeof(decision_reason_codes)='array'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_case_challenges_tenant_purge ON egovernance.egov_case_challenges (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_challenges_tenant_package_case ON egovernance.egov_case_challenges (tenant_id, package_id, case_id);
CREATE INDEX IF NOT EXISTS idx_egov_challenges_tenant_supersedes ON egovernance.egov_case_challenges (tenant_id, supersedes_challenge_id);
CREATE INDEX IF NOT EXISTS idx_ecc_created_at ON egovernance.egov_case_challenges (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ecc_updated_at ON egovernance.egov_case_challenges (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ecc_case ON egovernance.egov_case_challenges (tenant_id, case_id);
CREATE INDEX IF NOT EXISTS idx_ecc_package ON egovernance.egov_case_challenges (tenant_id, package_id);
CREATE INDEX IF NOT EXISTS idx_ecc_supersedes ON egovernance.egov_case_challenges (tenant_id, supersedes_challenge_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_remediation_proofs (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  agency_response_id uuid,
  proof_version integer NOT NULL,
  proof_document_ref text NOT NULL,
  agency_claim_snapshot jsonb NOT NULL,
  verification_decision text NOT NULL,
  reviewer_actor_ref text,
  complainant_disposition text NOT NULL,
  verified_at timestamptz,
  disputed_at timestamptz,
  reopened_case_id uuid,
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_remediation_proofs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_egovernance_egov_remediation_proofs_case_id_proof_version_tenant_id UNIQUE (tenant_id, case_id, proof_version),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (proof_version>0),
  CHECK (jsonb_typeof(agency_claim_snapshot)='object'),
  CHECK (verification_decision IN ('PENDING','ADEQUATE','INADEQUATE','INCONCLUSIVE')),
  CHECK (complainant_disposition IN ('NOT_REQUESTED','ACCEPTED','DISPUTED','NO_RESPONSE')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_remediation_proofs_tenant_purge ON egovernance.egov_remediation_proofs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_egov_remediation_tenant_response ON egovernance.egov_remediation_proofs (tenant_id, agency_response_id);
CREATE INDEX IF NOT EXISTS idx_erp_created_at ON egovernance.egov_remediation_proofs (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_erp_updated_at ON egovernance.egov_remediation_proofs (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_erp_agency_response ON egovernance.egov_remediation_proofs (tenant_id, agency_response_id);
CREATE INDEX IF NOT EXISTS idx_erp_reopened_case ON egovernance.egov_remediation_proofs (tenant_id, reopened_case_id);
CREATE INDEX IF NOT EXISTS idx_erp_case ON egovernance.egov_remediation_proofs (tenant_id, case_id);

CREATE TABLE IF NOT EXISTS egovernance.egov_legal_holds_and_dispositions (
  id uuid PRIMARY KEY,
  case_id uuid NOT NULL,
  record_scope text NOT NULL,
  action text NOT NULL,
  policy_snapshot jsonb NOT NULL,
  document_hold_ref text,
  base_purge_run_ref text,
  audit_receipt_ref text NOT NULL,
  effective_at timestamptz NOT NULL,
  retain_until timestamptz,
  completed_at timestamptz,
  reason_code text NOT NULL,
  result_digest char(64),
  row_version bigint NOT NULL DEFAULT 1,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_egovernance_egov_legal_holds_and_dispositions_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (record_scope IN ('CASE','EVIDENCE','PUBLICATION','TENANT')),
  CHECK (action IN ('HOLD_APPLIED','HOLD_RELEASED','DISPOSITION_APPROVED','DISPOSED','RESTORED')),
  CHECK (jsonb_typeof(policy_snapshot)='object'),
  CHECK (result_digest IS NULL OR result_digest ~ '^[0-9a-f]{64}$'),
  CHECK (action<>'HOLD_APPLIED' OR document_hold_ref IS NOT NULL),
  CHECK (action<>'DISPOSED' OR (base_purge_run_ref IS NOT NULL AND completed_at IS NOT NULL AND result_digest IS NOT NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_egov_holds_case ON egovernance.egov_legal_holds_and_dispositions (tenant_id, case_id, effective_at);
CREATE INDEX IF NOT EXISTS idx_egov_legal_holds_tenant_purge ON egovernance.egov_legal_holds_and_dispositions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_elhd_created_at ON egovernance.egov_legal_holds_and_dispositions (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_elhd_updated_at ON egovernance.egov_legal_holds_and_dispositions (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_elhd_case ON egovernance.egov_legal_holds_and_dispositions (tenant_id, case_id);
