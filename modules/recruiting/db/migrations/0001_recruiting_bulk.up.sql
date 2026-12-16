-- Pilot OSS DDL for recruiting: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS recruiting;

CREATE TABLE IF NOT EXISTS recruiting.candidates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  candidate_number varchar(80) NOT NULL,
  email varchar(255) NOT NULL,
  metadata_json jsonb,
  name varchar(220) NOT NULL,
  phone varchar(60),
  profile_json jsonb,
  resume_url varchar(500),
  source varchar(40) NOT NULL DEFAULT 'direct',
  status varchar(40) NOT NULL DEFAULT 'new',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (source IN ('direct', 'referral', 'agency', 'job_board', 'internal', 'other')),
  CHECK (status IN ('new', 'active', 'hired', 'rejected', 'withdrawn', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_created_at ON recruiting.candidates (created_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_deleted_at ON recruiting.candidates (deleted_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_email ON recruiting.candidates (email);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_name ON recruiting.candidates (name);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_number ON recruiting.candidates (candidate_number);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_phone ON recruiting.candidates (phone);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_source ON recruiting.candidates (source);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_status ON recruiting.candidates (status);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_tenant ON recruiting.candidates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_tenant_id ON recruiting.candidates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_candidates_updated_at ON recruiting.candidates (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_recruiting_candidates_tenant_id ON recruiting.candidates (id, tenant_id);

CREATE TABLE IF NOT EXISTS recruiting.interviews (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_id varchar(36) NOT NULL,
  completed_at timestamptz,
  feedback text,
  interview_type varchar(40) NOT NULL DEFAULT 'technical',
  interviewer varchar(220),
  metadata_json jsonb,
  round varchar(120) NOT NULL,
  scheduled_at timestamptz,
  score integer,
  status varchar(40) NOT NULL DEFAULT 'scheduled',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (interview_type IN ('screening', 'technical', 'managerial', 'hr', 'panel', 'other')),
  CHECK (status IN ('scheduled', 'completed', 'cancelled', 'no_show', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_application_id ON recruiting.interviews (application_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_completed_at ON recruiting.interviews (completed_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_created_at ON recruiting.interviews (created_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_deleted_at ON recruiting.interviews (deleted_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_interview_type ON recruiting.interviews (interview_type);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_interviewer ON recruiting.interviews (interviewer);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_round ON recruiting.interviews (round);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_scheduled_at ON recruiting.interviews (scheduled_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_status ON recruiting.interviews (status);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_tenant ON recruiting.interviews (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_tenant_id ON recruiting.interviews (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_interviews_updated_at ON recruiting.interviews (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_recruiting_interviews_tenant_id ON recruiting.interviews (id, tenant_id);

CREATE TABLE IF NOT EXISTS recruiting.job_applications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_number varchar(80) NOT NULL,
  applied_at timestamptz,
  candidate_id varchar(36) NOT NULL,
  metadata_json jsonb,
  notes text,
  posting_id varchar(36),
  rating integer,
  requisition_id varchar(36) NOT NULL,
  stage varchar(40) NOT NULL DEFAULT 'applied',
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (stage IN ('applied', 'screening', 'interview', 'offer', 'hired', 'rejected', 'withdrawn')),
  CHECK (status IN ('active', 'on_hold', 'closed', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_recruiting_applications_number ON recruiting.job_applications (application_number);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_applied_at ON recruiting.job_applications (applied_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_candidate_id ON recruiting.job_applications (candidate_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_created_at ON recruiting.job_applications (created_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_deleted_at ON recruiting.job_applications (deleted_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_posting_id ON recruiting.job_applications (posting_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_requisition_id ON recruiting.job_applications (requisition_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_stage ON recruiting.job_applications (stage);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_status ON recruiting.job_applications (status);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_tenant ON recruiting.job_applications (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_tenant_id ON recruiting.job_applications (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_applications_updated_at ON recruiting.job_applications (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_recruiting_job_applications_tenant_id ON recruiting.job_applications (id, tenant_id);

CREATE TABLE IF NOT EXISTS recruiting.job_postings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  channel varchar(40) NOT NULL DEFAULT 'career_site',
  description text,
  expires_at timestamptz,
  metadata_json jsonb,
  published_at timestamptz,
  requisition_id varchar(36) NOT NULL,
  slug varchar(180) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  title varchar(220) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (channel IN ('career_site', 'referral', 'agency', 'job_board', 'internal')),
  CHECK (status IN ('draft', 'published', 'paused', 'closed', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_channel ON recruiting.job_postings (channel);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_created_at ON recruiting.job_postings (created_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_deleted_at ON recruiting.job_postings (deleted_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_expires_at ON recruiting.job_postings (expires_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_published_at ON recruiting.job_postings (published_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_requisition_id ON recruiting.job_postings (requisition_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_status ON recruiting.job_postings (status);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_tenant ON recruiting.job_postings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_tenant_id ON recruiting.job_postings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_title ON recruiting.job_postings (title);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_postings_updated_at ON recruiting.job_postings (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_recruiting_job_postings_tenant_id ON recruiting.job_postings (id, tenant_id);
  -- folded unique index uniq_recruiting_job_postings_tenant_slug into constraint uq_recruiting_job_postings_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_recruiting_job_postings_slug') THEN ALTER TABLE recruiting.job_postings ADD CONSTRAINT uq_recruiting_job_postings_slug UNIQUE (slug); END IF; END $$;

CREATE TABLE IF NOT EXISTS recruiting.job_requisitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  department_id varchar(36),
  description text,
  designation_id varchar(36),
  employment_type varchar(40) NOT NULL DEFAULT 'full_time',
  headcount integer NOT NULL DEFAULT 1,
  location varchar(160),
  metadata_json jsonb,
  priority varchar(40) NOT NULL DEFAULT 'normal',
  status varchar(40) NOT NULL DEFAULT 'draft',
  title varchar(220) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (employment_type IN ('full_time', 'part_time', 'contract', 'internship', 'temporary')),
  CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
  CHECK (status IN ('draft', 'open', 'on_hold', 'filled', 'cancelled', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_code ON recruiting.job_requisitions (code);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_created_at ON recruiting.job_requisitions (created_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_deleted_at ON recruiting.job_requisitions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_department_id ON recruiting.job_requisitions (department_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_designation_id ON recruiting.job_requisitions (designation_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_employment_type ON recruiting.job_requisitions (employment_type);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_location ON recruiting.job_requisitions (location);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_priority ON recruiting.job_requisitions (priority);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_status ON recruiting.job_requisitions (status);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_tenant ON recruiting.job_requisitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_tenant_id ON recruiting.job_requisitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_title ON recruiting.job_requisitions (title);
CREATE INDEX IF NOT EXISTS idx_recruiting_job_requisitions_updated_at ON recruiting.job_requisitions (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_recruiting_job_requisitions_tenant_id ON recruiting.job_requisitions (id, tenant_id);

CREATE TABLE IF NOT EXISTS recruiting.offers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_id varchar(36) NOT NULL,
  currency varchar(3) NOT NULL DEFAULT 'INR',
  joining_date timestamptz,
  metadata_json jsonb,
  offer_number varchar(80) NOT NULL,
  responded_at timestamptz,
  salary_amount integer,
  sent_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'draft',
  terms text,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'sent', 'accepted', 'declined', 'expired', 'withdrawn', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_application_id ON recruiting.offers (application_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_created_at ON recruiting.offers (created_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_deleted_at ON recruiting.offers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_joining_date ON recruiting.offers (joining_date);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_number ON recruiting.offers (offer_number);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_responded_at ON recruiting.offers (responded_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_sent_at ON recruiting.offers (sent_at);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_status ON recruiting.offers (status);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_tenant ON recruiting.offers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_tenant_id ON recruiting.offers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_recruiting_offers_updated_at ON recruiting.offers (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_recruiting_offers_tenant_id ON recruiting.offers (id, tenant_id);
