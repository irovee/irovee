-- Pilot OSS DDL for education: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS education;

CREATE TABLE IF NOT EXISTS education.classes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  cohort_id varchar(36),
  description text,
  metadata_json jsonb,
  name varchar(180) NOT NULL,
  slug varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_classes_cohort_id ON education.classes (cohort_id);
CREATE INDEX IF NOT EXISTS idx_education_classes_deleted_at ON education.classes (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_classes_status ON education.classes (status);
CREATE INDEX IF NOT EXISTS idx_education_classes_tenant ON education.classes (tenant_id);
  -- folded unique index uniq_education_classes_tenant_cohort_slug into constraint uq_education_classes_cohort_id_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_classes_cohort_id_slug') THEN ALTER TABLE education.classes ADD CONSTRAINT uq_education_classes_cohort_id_slug UNIQUE (cohort_id, slug); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_classes_tenant_id ON education.classes (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_classes_created_at ON education.classes (created_at);
CREATE INDEX IF NOT EXISTS idx_education_classes_updated_at ON education.classes (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_classes_tenant_id ON education.classes (tenant_id);

CREATE TABLE IF NOT EXISTS education.class_instructors (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  class_id varchar(36) NOT NULL,
  instructor_id varchar(64) NOT NULL,
  metadata_json jsonb,
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_class_instructors_class_id ON education.class_instructors (class_id);
CREATE INDEX IF NOT EXISTS idx_education_class_instructors_deleted_at ON education.class_instructors (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_class_instructors_instructor_id ON education.class_instructors (instructor_id);
CREATE INDEX IF NOT EXISTS idx_education_class_instructors_status ON education.class_instructors (status);
CREATE INDEX IF NOT EXISTS idx_education_class_instructors_tenant ON education.class_instructors (tenant_id);
  -- folded unique index uniq_education_class_instructors_tenant_class_instructor into constraint uq_education_class_instructors_class_id_instructor_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_class_instructors_class_id_instructor_id') THEN ALTER TABLE education.class_instructors ADD CONSTRAINT uq_education_class_instructors_class_id_instructor_id UNIQUE (class_id, instructor_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_class_instructors_tenant_id ON education.class_instructors (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_class_instructors_created_at ON education.class_instructors (created_at);
CREATE INDEX IF NOT EXISTS idx_education_class_instructors_updated_at ON education.class_instructors (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_class_instructors_tenant_id ON education.class_instructors (tenant_id);

CREATE TABLE IF NOT EXISTS education.class_learners (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  class_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  metadata_json jsonb,
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_class_learners_class_id ON education.class_learners (class_id);
CREATE INDEX IF NOT EXISTS idx_education_class_learners_deleted_at ON education.class_learners (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_class_learners_learner_id ON education.class_learners (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_class_learners_status ON education.class_learners (status);
CREATE INDEX IF NOT EXISTS idx_education_class_learners_tenant ON education.class_learners (tenant_id);
  -- folded unique index uniq_education_class_learners_tenant_class_learner into constraint uq_education_class_learners_class_id_learner_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_class_learners_class_id_learner_id') THEN ALTER TABLE education.class_learners ADD CONSTRAINT uq_education_class_learners_class_id_learner_id UNIQUE (class_id, learner_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_class_learners_tenant_id ON education.class_learners (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_class_learners_created_at ON education.class_learners (created_at);
CREATE INDEX IF NOT EXISTS idx_education_class_learners_updated_at ON education.class_learners (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_class_learners_tenant_id ON education.class_learners (tenant_id);

CREATE TABLE IF NOT EXISTS education.cohorts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  description text,
  ends_at timestamptz,
  metadata_json jsonb,
  name varchar(180) NOT NULL,
  slug varchar(200) NOT NULL,
  starts_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_cohorts_deleted_at ON education.cohorts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_cohorts_ends_at ON education.cohorts (ends_at);
CREATE INDEX IF NOT EXISTS idx_education_cohorts_starts_at ON education.cohorts (starts_at);
CREATE INDEX IF NOT EXISTS idx_education_cohorts_status ON education.cohorts (status);
CREATE INDEX IF NOT EXISTS idx_education_cohorts_tenant ON education.cohorts (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_cohorts_tenant_id ON education.cohorts (id, tenant_id);
  -- folded unique index uniq_education_cohorts_tenant_slug into constraint uq_education_cohorts_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_cohorts_slug') THEN ALTER TABLE education.cohorts ADD CONSTRAINT uq_education_cohorts_slug UNIQUE (slug); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_cohorts_created_at ON education.cohorts (created_at);
CREATE INDEX IF NOT EXISTS idx_education_cohorts_updated_at ON education.cohorts (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_cohorts_tenant_id ON education.cohorts (tenant_id);

CREATE TABLE IF NOT EXISTS education.companies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  metadata_json jsonb,
  name varchar(180) NOT NULL,
  slug varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  website_url varchar(1000),
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_companies_deleted_at ON education.companies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_companies_status ON education.companies (status);
CREATE INDEX IF NOT EXISTS idx_education_companies_tenant ON education.companies (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_companies_tenant_id ON education.companies (id, tenant_id);
  -- folded unique index uniq_education_companies_tenant_slug into constraint uq_education_companies_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_companies_slug') THEN ALTER TABLE education.companies ADD CONSTRAINT uq_education_companies_slug UNIQUE (slug); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_companies_created_at ON education.companies (created_at);
CREATE INDEX IF NOT EXISTS idx_education_companies_updated_at ON education.companies (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_companies_tenant_id ON education.companies (tenant_id);

CREATE TABLE IF NOT EXISTS education.roles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  family varchar(120),
  level varchar(80),
  metadata_json jsonb,
  name varchar(180) NOT NULL,
  slug varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_roles_deleted_at ON education.roles (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_roles_family ON education.roles (family);
CREATE INDEX IF NOT EXISTS idx_education_roles_level ON education.roles (level);
CREATE INDEX IF NOT EXISTS idx_education_roles_status ON education.roles (status);
CREATE INDEX IF NOT EXISTS idx_education_roles_tenant ON education.roles (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_roles_tenant_id ON education.roles (id, tenant_id);
  -- folded unique index uniq_education_roles_tenant_slug into constraint uq_education_roles_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_roles_slug') THEN ALTER TABLE education.roles ADD CONSTRAINT uq_education_roles_slug UNIQUE (slug); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_roles_created_at ON education.roles (created_at);
CREATE INDEX IF NOT EXISTS idx_education_roles_updated_at ON education.roles (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_roles_tenant_id ON education.roles (tenant_id);

CREATE TABLE IF NOT EXISTS education.subjects (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  category_id varchar(36),
  description text,
  difficulty_max varchar(40),
  difficulty_min varchar(40),
  display_order integer NOT NULL DEFAULT 0,
  metadata_json jsonb,
  name varchar(180) NOT NULL,
  published_at timestamptz,
  slug varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  target_audience varchar(120),
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  created_by varchar(64),
  updated_by varchar(64),
  deleted_at timestamptz,
  is_free boolean NOT NULL DEFAULT false,
  CHECK (difficulty_max IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (difficulty_min IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_subjects_category_id ON education.subjects (category_id);
CREATE INDEX IF NOT EXISTS idx_education_subjects_created_by ON education.subjects (created_by);
CREATE INDEX IF NOT EXISTS idx_education_subjects_deleted_at ON education.subjects (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_subjects_difficulty_max ON education.subjects (difficulty_max);
CREATE INDEX IF NOT EXISTS idx_education_subjects_difficulty_min ON education.subjects (difficulty_min);
CREATE INDEX IF NOT EXISTS idx_education_subjects_display_order ON education.subjects (display_order);
CREATE INDEX IF NOT EXISTS idx_education_subjects_published_at ON education.subjects (published_at);
CREATE INDEX IF NOT EXISTS idx_education_subjects_status ON education.subjects (status);
CREATE INDEX IF NOT EXISTS idx_education_subjects_target_audience ON education.subjects (target_audience);
CREATE INDEX IF NOT EXISTS idx_education_subjects_tenant ON education.subjects (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_subjects_updated_by ON education.subjects (updated_by);
CREATE INDEX IF NOT EXISTS idx_education_subjects_visibility ON education.subjects (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_subjects_tenant_id ON education.subjects (id, tenant_id);
  -- folded unique index uniq_education_subjects_tenant_slug into constraint uq_education_subjects_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_subjects_slug') THEN ALTER TABLE education.subjects ADD CONSTRAINT uq_education_subjects_slug UNIQUE (slug); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_subjects_created_at ON education.subjects (created_at);
CREATE INDEX IF NOT EXISTS idx_education_subjects_updated_at ON education.subjects (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_subjects_tenant_id ON education.subjects (tenant_id);

CREATE TABLE IF NOT EXISTS education.subject_categories (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  metadata_json jsonb,
  name varchar(160) NOT NULL,
  slug varchar(180) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_subject_categories_deleted_at ON education.subject_categories (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_subject_categories_display_order ON education.subject_categories (display_order);
CREATE INDEX IF NOT EXISTS idx_education_subject_categories_status ON education.subject_categories (status);
CREATE INDEX IF NOT EXISTS idx_education_subject_categories_tenant ON education.subject_categories (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_subject_categories_tenant_id ON education.subject_categories (id, tenant_id);
  -- folded unique index uniq_education_subject_categories_tenant_slug into constraint uq_education_subject_categories_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_subject_categories_slug') THEN ALTER TABLE education.subject_categories ADD CONSTRAINT uq_education_subject_categories_slug UNIQUE (slug); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_subject_categories_created_at ON education.subject_categories (created_at);
CREATE INDEX IF NOT EXISTS idx_education_subject_categories_updated_at ON education.subject_categories (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_subject_categories_tenant_id ON education.subject_categories (tenant_id);

CREATE TABLE IF NOT EXISTS education.tags (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  metadata_json jsonb,
  name varchar(160) NOT NULL,
  slug varchar(180) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  tag_type varchar(80) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_tags_deleted_at ON education.tags (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_tags_status ON education.tags (status);
CREATE INDEX IF NOT EXISTS idx_education_tags_tag_type ON education.tags (tag_type);
CREATE INDEX IF NOT EXISTS idx_education_tags_tenant ON education.tags (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_tags_tenant_id ON education.tags (id, tenant_id);
  -- folded unique index uniq_education_tags_tenant_slug into constraint uq_education_tags_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_tags_slug') THEN ALTER TABLE education.tags ADD CONSTRAINT uq_education_tags_slug UNIQUE (slug); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_tags_created_at ON education.tags (created_at);
CREATE INDEX IF NOT EXISTS idx_education_tags_updated_at ON education.tags (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_tags_tenant_id ON education.tags (tenant_id);

CREATE TABLE IF NOT EXISTS education.topics (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  difficulty varchar(40),
  display_order integer NOT NULL DEFAULT 0,
  estimated_minutes integer NOT NULL DEFAULT 0,
  has_published_content boolean NOT NULL DEFAULT false,
  learning_objectives jsonb,
  metadata_json jsonb,
  name varchar(180) NOT NULL,
  parent_topic_id varchar(36),
  prerequisite_topic_ids jsonb,
  slug varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  subject_id varchar(36) NOT NULL,
  summary text,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  access_tier varchar(40) NOT NULL DEFAULT 'locked',
  CHECK (difficulty IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_topics_deleted_at ON education.topics (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_topics_difficulty ON education.topics (difficulty);
CREATE INDEX IF NOT EXISTS idx_education_topics_display_order ON education.topics (display_order);
CREATE INDEX IF NOT EXISTS idx_education_topics_has_published_content ON education.topics (has_published_content);
CREATE INDEX IF NOT EXISTS idx_education_topics_parent_topic_id ON education.topics (parent_topic_id);
CREATE INDEX IF NOT EXISTS idx_education_topics_status ON education.topics (status);
CREATE INDEX IF NOT EXISTS idx_education_topics_subject_id ON education.topics (subject_id);
CREATE INDEX IF NOT EXISTS idx_education_topics_tenant ON education.topics (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_topics_visibility ON education.topics (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_topics_tenant_id ON education.topics (id, tenant_id);
  -- folded unique index uniq_education_topics_tenant_subject_parent_slug into constraint uq_education_topics_parent_topic_id_slug_subject_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_topics_parent_topic_id_slug_subject_id') THEN ALTER TABLE education.topics ADD CONSTRAINT uq_education_topics_parent_topic_id_slug_subject_id UNIQUE (subject_id, parent_topic_id, slug); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_topics_created_at ON education.topics (created_at);
CREATE INDEX IF NOT EXISTS idx_education_topics_updated_at ON education.topics (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_topics_tenant_id ON education.topics (tenant_id);

CREATE TABLE IF NOT EXISTS education.content_audits (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(40) NOT NULL,
  actor_id varchar(64) NOT NULL,
  content_id varchar(36) NOT NULL,
  content_type varchar(40) NOT NULL,
  from_status varchar(40),
  metadata_json jsonb,
  reason text,
  to_status varchar(40) NOT NULL,
  version_id varchar(36),
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (action IN ('submit-review', 'request-changes', 'approve', 'reject', 'publish', 'archive', 'retire')),
  -- stale 2-value content_type CHECK removed: legacy 000281 dropped chk_*_content_type and re-added the 6-value ANY CHECK carried below
  CHECK (from_status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (to_status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK ((content_type)::text = ANY ((ARRAY['tutorial'::character varying, 'question'::character varying, 'test'::character varying, 'interview_pack'::character varying, 'mock_interview'::character varying, 'learning_path'::character varying])::text[])),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_action ON education.content_audits (action);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_actor_id ON education.content_audits (actor_id);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_content_id ON education.content_audits (content_id);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_content_type ON education.content_audits (content_type);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_deleted_at ON education.content_audits (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_from_status ON education.content_audits (from_status);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_tenant ON education.content_audits (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_to_status ON education.content_audits (to_status);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_version_id ON education.content_audits (version_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_content_audits_tenant_id ON education.content_audits (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_created_at ON education.content_audits (created_at);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_updated_at ON education.content_audits (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_content_audits_tenant_id ON education.content_audits (tenant_id);

CREATE TABLE IF NOT EXISTS education.content_subjects (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_id varchar(36) NOT NULL,
  content_type varchar(40) NOT NULL,
  metadata_json jsonb,
  subject_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  -- stale 2-value content_type CHECK removed: legacy 000281 dropped chk_*_content_type and re-added the 6-value ANY CHECK carried below
  CHECK ((content_type)::text = ANY ((ARRAY['tutorial'::character varying, 'question'::character varying, 'test'::character varying, 'interview_pack'::character varying, 'mock_interview'::character varying, 'learning_path'::character varying])::text[])),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_content_subjects_content_id ON education.content_subjects (content_id);
CREATE INDEX IF NOT EXISTS idx_education_content_subjects_content_type ON education.content_subjects (content_type);
CREATE INDEX IF NOT EXISTS idx_education_content_subjects_deleted_at ON education.content_subjects (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_content_subjects_subject_id ON education.content_subjects (subject_id);
CREATE INDEX IF NOT EXISTS idx_education_content_subjects_tenant ON education.content_subjects (tenant_id);
  -- folded unique index uniq_education_content_subjects_tenant_content_subject into constraint uq_education_content_subjects_content_id_content_type_subject_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_content_subjects_content_id_content_type_subject_id') THEN ALTER TABLE education.content_subjects ADD CONSTRAINT uq_education_content_subjects_content_id_content_type_subject_id UNIQUE (content_type, content_id, subject_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_content_subjects_tenant_id ON education.content_subjects (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_content_subjects_created_at ON education.content_subjects (created_at);
CREATE INDEX IF NOT EXISTS idx_education_content_subjects_updated_at ON education.content_subjects (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_content_subjects_tenant_id ON education.content_subjects (tenant_id);

CREATE TABLE IF NOT EXISTS education.content_tags (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_id varchar(36) NOT NULL,
  content_type varchar(40) NOT NULL,
  metadata_json jsonb,
  tag_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  -- stale 2-value content_type CHECK removed: legacy 000281 dropped chk_*_content_type and re-added the 6-value ANY CHECK carried below
  CHECK ((content_type)::text = ANY ((ARRAY['tutorial'::character varying, 'question'::character varying, 'test'::character varying, 'interview_pack'::character varying, 'mock_interview'::character varying, 'learning_path'::character varying])::text[])),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_content_tags_content_id ON education.content_tags (content_id);
CREATE INDEX IF NOT EXISTS idx_education_content_tags_content_type ON education.content_tags (content_type);
CREATE INDEX IF NOT EXISTS idx_education_content_tags_deleted_at ON education.content_tags (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_content_tags_tag_id ON education.content_tags (tag_id);
CREATE INDEX IF NOT EXISTS idx_education_content_tags_tenant ON education.content_tags (tenant_id);
  -- folded unique index uniq_education_content_tags_tenant_content_tag into constraint uq_education_content_tags_content_id_content_type_tag_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_content_tags_content_id_content_type_tag_id') THEN ALTER TABLE education.content_tags ADD CONSTRAINT uq_education_content_tags_content_id_content_type_tag_id UNIQUE (content_type, content_id, tag_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_content_tags_tenant_id ON education.content_tags (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_content_tags_created_at ON education.content_tags (created_at);
CREATE INDEX IF NOT EXISTS idx_education_content_tags_updated_at ON education.content_tags (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_content_tags_tenant_id ON education.content_tags (tenant_id);

CREATE TABLE IF NOT EXISTS education.content_topics (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_id varchar(36) NOT NULL,
  content_type varchar(40) NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  metadata_json jsonb,
  topic_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  -- stale 2-value content_type CHECK removed: legacy 000281 dropped chk_*_content_type and re-added the 6-value ANY CHECK carried below
  CHECK ((content_type)::text = ANY ((ARRAY['tutorial'::character varying, 'question'::character varying, 'test'::character varying, 'interview_pack'::character varying, 'mock_interview'::character varying, 'learning_path'::character varying])::text[])),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_content_id ON education.content_topics (content_id);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_content_type ON education.content_topics (content_type);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_deleted_at ON education.content_topics (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_is_primary ON education.content_topics (is_primary);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_tenant ON education.content_topics (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_topic_id ON education.content_topics (topic_id);
  -- folded unique index uniq_education_content_topics_tenant_content_topic into constraint uq_education_content_topics_content_id_content_type_topic_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_content_topics_content_id_content_type_topic_id') THEN ALTER TABLE education.content_topics ADD CONSTRAINT uq_education_content_topics_content_id_content_type_topic_id UNIQUE (content_type, content_id, topic_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_content_topics_tenant_id ON education.content_topics (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_created_at ON education.content_topics (created_at);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_updated_at ON education.content_topics (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_content_topics_tenant_id ON education.content_topics (tenant_id);

CREATE TABLE IF NOT EXISTS education.questions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  answer_key jsonb,
  author_id varchar(64),
  company_ids jsonb,
  current_version_id varchar(36),
  difficulty varchar(40),
  estimated_seconds integer NOT NULL DEFAULT 0,
  experience_level varchar(80),
  hints jsonb,
  learner_answer_view jsonb,
  metadata_json jsonb,
  primary_topic_id varchar(36),
  prompt text,
  published_at timestamptz,
  question_type varchar(40) NOT NULL,
  reviewer_id varchar(64),
  role_ids jsonb,
  rubric jsonb,
  solution jsonb,
  status varchar(40) NOT NULL DEFAULT 'draft',
  subject_ids jsonb,
  tag_ids jsonb,
  topic_ids jsonb,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  repository_id varchar(36),
  source_branch varchar(120),
  source_commit_sha varchar(80),
  source_content_key varchar(180),
  source_content_sha varchar(64),
  source_file_path varchar(512),
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  access_tier varchar(40) NOT NULL DEFAULT 'locked',
  CHECK (difficulty IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (question_type IN ('mcq', 'multiple_select', 'true_false', 'short_answer', 'long_answer', 'coding', 'debugging', 'fill_in_blank', 'system_design', 'behavioral', 'hr', 'aptitude', 'reasoning', 'case_study')),
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_questions_author_id ON education.questions (author_id);
CREATE INDEX IF NOT EXISTS idx_education_questions_current_version_id ON education.questions (current_version_id);
CREATE INDEX IF NOT EXISTS idx_education_questions_deleted_at ON education.questions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_questions_difficulty ON education.questions (difficulty);
CREATE INDEX IF NOT EXISTS idx_education_questions_experience_level ON education.questions (experience_level);
CREATE INDEX IF NOT EXISTS idx_education_questions_primary_topic_id ON education.questions (primary_topic_id);
CREATE INDEX IF NOT EXISTS idx_education_questions_published_at ON education.questions (published_at);
CREATE INDEX IF NOT EXISTS idx_education_questions_question_type ON education.questions (question_type);
CREATE INDEX IF NOT EXISTS idx_education_questions_reviewer_id ON education.questions (reviewer_id);
CREATE INDEX IF NOT EXISTS idx_education_questions_status ON education.questions (status);
CREATE INDEX IF NOT EXISTS idx_education_questions_tenant ON education.questions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_questions_visibility ON education.questions (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_questions_tenant_id ON education.questions (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_questions_created_at ON education.questions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_questions_updated_at ON education.questions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_questions_repository_id ON education.questions (repository_id);
CREATE INDEX IF NOT EXISTS idx_education_questions_source_branch ON education.questions (source_branch);
CREATE INDEX IF NOT EXISTS idx_education_questions_source_commit_sha ON education.questions (source_commit_sha);
CREATE INDEX IF NOT EXISTS idx_education_questions_source_content_key ON education.questions (source_content_key);
CREATE INDEX IF NOT EXISTS idx_education_questions_source_content_sha ON education.questions (source_content_sha);
CREATE INDEX IF NOT EXISTS idx_education_questions_source_file_path ON education.questions (source_file_path);
  -- folded unique index uniq_education_questions_repository_content_key into constraint uq_education_questions_repository_id_source_branch_source_content_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_questions_repository_id_source_branch_source_content_key') THEN ALTER TABLE education.questions ADD CONSTRAINT uq_education_questions_repository_id_source_branch_source_content_key UNIQUE (repository_id, source_branch, source_content_key); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_questions_tenant_id ON education.questions (tenant_id);

CREATE TABLE IF NOT EXISTS education.question_companies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  company_id varchar(36) NOT NULL,
  metadata_json jsonb,
  question_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_question_companies_company_id ON education.question_companies (company_id);
CREATE INDEX IF NOT EXISTS idx_education_question_companies_deleted_at ON education.question_companies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_question_companies_question_id ON education.question_companies (question_id);
CREATE INDEX IF NOT EXISTS idx_education_question_companies_tenant ON education.question_companies (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_question_companies_tenant_id ON education.question_companies (id, tenant_id);
  -- folded unique index uniq_education_question_companies_tenant_question_company into constraint uq_education_question_companies_company_id_question_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_question_companies_company_id_question_id') THEN ALTER TABLE education.question_companies ADD CONSTRAINT uq_education_question_companies_company_id_question_id UNIQUE (question_id, company_id); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_question_companies_created_at ON education.question_companies (created_at);
CREATE INDEX IF NOT EXISTS idx_education_question_companies_updated_at ON education.question_companies (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_question_companies_tenant_id ON education.question_companies (tenant_id);

CREATE TABLE IF NOT EXISTS education.question_options (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  body text,
  display_order integer NOT NULL DEFAULT 0,
  metadata_json jsonb,
  option_key varchar(40) NOT NULL,
  question_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_question_options_deleted_at ON education.question_options (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_question_options_display_order ON education.question_options (display_order);
CREATE INDEX IF NOT EXISTS idx_education_question_options_question_id ON education.question_options (question_id);
CREATE INDEX IF NOT EXISTS idx_education_question_options_tenant ON education.question_options (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_question_options_tenant_id ON education.question_options (id, tenant_id);
  -- folded unique index uniq_education_question_options_tenant_question_key into constraint uq_education_question_options_option_key_question_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_question_options_option_key_question_id') THEN ALTER TABLE education.question_options ADD CONSTRAINT uq_education_question_options_option_key_question_id UNIQUE (question_id, option_key); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_question_options_created_at ON education.question_options (created_at);
CREATE INDEX IF NOT EXISTS idx_education_question_options_updated_at ON education.question_options (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_question_options_tenant_id ON education.question_options (tenant_id);

CREATE TABLE IF NOT EXISTS education.question_roles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  metadata_json jsonb,
  question_id varchar(36) NOT NULL,
  role_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_question_roles_deleted_at ON education.question_roles (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_question_roles_question_id ON education.question_roles (question_id);
CREATE INDEX IF NOT EXISTS idx_education_question_roles_role_id ON education.question_roles (role_id);
CREATE INDEX IF NOT EXISTS idx_education_question_roles_tenant ON education.question_roles (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_question_roles_tenant_id ON education.question_roles (id, tenant_id);
  -- folded unique index uniq_education_question_roles_tenant_question_role into constraint uq_education_question_roles_question_id_role_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_question_roles_question_id_role_id') THEN ALTER TABLE education.question_roles ADD CONSTRAINT uq_education_question_roles_question_id_role_id UNIQUE (question_id, role_id); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_question_roles_created_at ON education.question_roles (created_at);
CREATE INDEX IF NOT EXISTS idx_education_question_roles_updated_at ON education.question_roles (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_question_roles_tenant_id ON education.question_roles (tenant_id);

CREATE TABLE IF NOT EXISTS education.question_solutions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approach text,
  code text,
  code_language varchar(80),
  explanation text,
  metadata_json jsonb,
  question_id varchar(36) NOT NULL,
  "references" jsonb,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_question_solutions_code_language ON education.question_solutions (code_language);
CREATE INDEX IF NOT EXISTS idx_education_question_solutions_deleted_at ON education.question_solutions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_question_solutions_question_id ON education.question_solutions (question_id);
CREATE INDEX IF NOT EXISTS idx_education_question_solutions_tenant ON education.question_solutions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_question_solutions_tenant_id ON education.question_solutions (id, tenant_id);
  -- folded unique index uniq_education_question_solutions_tenant_question into constraint uq_education_question_solutions_question_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_question_solutions_question_id') THEN ALTER TABLE education.question_solutions ADD CONSTRAINT uq_education_question_solutions_question_id UNIQUE (question_id); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_question_solutions_created_at ON education.question_solutions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_question_solutions_updated_at ON education.question_solutions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_question_solutions_tenant_id ON education.question_solutions (tenant_id);

CREATE TABLE IF NOT EXISTS education.question_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  answer_key_sha256 varchar(64),
  content_sha256 varchar(64) NOT NULL,
  difficulty varchar(40),
  experience_level varchar(80),
  primary_topic_id varchar(36),
  prompt text,
  published_at timestamptz,
  published_by varchar(64),
  question_id varchar(36) NOT NULL,
  question_type varchar(40) NOT NULL,
  redacted_json jsonb,
  snapshot_json jsonb,
  version_number integer NOT NULL,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (difficulty IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (question_type IN ('mcq', 'multiple_select', 'true_false', 'short_answer', 'long_answer', 'coding', 'debugging', 'fill_in_blank', 'system_design', 'behavioral', 'hr', 'aptitude', 'reasoning', 'case_study')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_answer_key_sha256 ON education.question_versions (answer_key_sha256);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_content_sha256 ON education.question_versions (content_sha256);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_deleted_at ON education.question_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_difficulty ON education.question_versions (difficulty);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_experience_level ON education.question_versions (experience_level);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_primary_topic_id ON education.question_versions (primary_topic_id);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_published_at ON education.question_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_published_by ON education.question_versions (published_by);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_question_id ON education.question_versions (question_id);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_question_type ON education.question_versions (question_type);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_tenant ON education.question_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_visibility ON education.question_versions (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_question_versions_tenant_id ON education.question_versions (id, tenant_id);
  -- folded unique index uniq_education_question_versions_tenant_question_version into constraint uq_education_question_versions_question_id_version_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_question_versions_question_id_version_number') THEN ALTER TABLE education.question_versions ADD CONSTRAINT uq_education_question_versions_question_id_version_number UNIQUE (question_id, version_number); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_question_versions_created_at ON education.question_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_updated_at ON education.question_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_question_versions_tenant_id ON education.question_versions (tenant_id);

CREATE TABLE IF NOT EXISTS education.tutorials (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  author_id varchar(64),
  current_version_id varchar(36),
  difficulty varchar(40),
  estimated_minutes integer NOT NULL DEFAULT 0,
  metadata_json jsonb,
  prerequisite_tutorial_ids jsonb,
  primary_topic_id varchar(36),
  published_at timestamptz,
  recommended_next_tutorial_ids jsonb,
  reviewer_id varchar(64),
  slug varchar(220) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  subject_ids jsonb,
  summary text,
  tag_ids jsonb,
  title varchar(220) NOT NULL,
  topic_ids jsonb,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  repository_id varchar(36),
  source_branch varchar(120),
  source_commit_sha varchar(80),
  source_content_key varchar(180),
  source_content_sha varchar(64),
  source_file_path varchar(512),
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  access_tier varchar(40) NOT NULL DEFAULT 'locked',
  CHECK (difficulty IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_author_id ON education.tutorials (author_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_current_version_id ON education.tutorials (current_version_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_deleted_at ON education.tutorials (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_difficulty ON education.tutorials (difficulty);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_primary_topic_id ON education.tutorials (primary_topic_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_published_at ON education.tutorials (published_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_reviewer_id ON education.tutorials (reviewer_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_status ON education.tutorials (status);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_tenant ON education.tutorials (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_visibility ON education.tutorials (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_tutorials_tenant_id ON education.tutorials (id, tenant_id);
  -- folded unique index uniq_education_tutorials_tenant_slug into constraint uq_education_tutorials_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_tutorials_slug') THEN ALTER TABLE education.tutorials ADD CONSTRAINT uq_education_tutorials_slug UNIQUE (slug); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_tutorials_created_at ON education.tutorials (created_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_updated_at ON education.tutorials (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_repository_id ON education.tutorials (repository_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_source_branch ON education.tutorials (source_branch);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_source_commit_sha ON education.tutorials (source_commit_sha);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_source_content_key ON education.tutorials (source_content_key);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_source_content_sha ON education.tutorials (source_content_sha);
CREATE INDEX IF NOT EXISTS idx_education_tutorials_source_file_path ON education.tutorials (source_file_path);
  -- folded unique index uniq_education_tutorials_repository_content_key into constraint uq_education_tutorials_repository_id_source_branch_source_content_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_tutorials_repository_id_source_branch_source_content_key') THEN ALTER TABLE education.tutorials ADD CONSTRAINT uq_education_tutorials_repository_id_source_branch_source_content_key UNIQUE (repository_id, source_branch, source_content_key); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_tutorials_tenant_id ON education.tutorials (tenant_id);

CREATE TABLE IF NOT EXISTS education.tutorial_sections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  body text,
  code_language varchar(80),
  content_sha256 varchar(64),
  display_order integer NOT NULL DEFAULT 0,
  metadata_json jsonb,
  search_text text,
  section_type varchar(40) NOT NULL,
  title varchar(220),
  tutorial_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (section_type IN ('text', 'markdown', 'code', 'diagram', 'example', 'summary', 'reference', 'callout')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_code_language ON education.tutorial_sections (code_language);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_content_sha256 ON education.tutorial_sections (content_sha256);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_deleted_at ON education.tutorial_sections (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_section_type ON education.tutorial_sections (section_type);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_tenant ON education.tutorial_sections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_tutorial_id ON education.tutorial_sections (tutorial_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_tutorial_sections_tenant_id ON education.tutorial_sections (id, tenant_id);
  -- folded unique index uniq_education_tutorial_sections_tenant_tutorial_order into constraint uq_education_tutorial_sections_display_order_tutorial_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_tutorial_sections_display_order_tutorial_id') THEN ALTER TABLE education.tutorial_sections ADD CONSTRAINT uq_education_tutorial_sections_display_order_tutorial_id UNIQUE (tutorial_id, display_order); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_created_at ON education.tutorial_sections (created_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_updated_at ON education.tutorial_sections (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_sections_tenant_id ON education.tutorial_sections (tenant_id);

CREATE TABLE IF NOT EXISTS education.tutorial_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_sha256 varchar(64) NOT NULL,
  difficulty varchar(40),
  primary_topic_id varchar(36),
  published_at timestamptz,
  published_by varchar(64),
  slug varchar(220) NOT NULL,
  snapshot_json jsonb,
  summary text,
  title varchar(220) NOT NULL,
  tutorial_id varchar(36) NOT NULL,
  version_number integer NOT NULL,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (difficulty IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_content_sha256 ON education.tutorial_versions (content_sha256);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_deleted_at ON education.tutorial_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_difficulty ON education.tutorial_versions (difficulty);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_primary_topic_id ON education.tutorial_versions (primary_topic_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_published_at ON education.tutorial_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_published_by ON education.tutorial_versions (published_by);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_slug ON education.tutorial_versions (slug);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_tenant ON education.tutorial_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_tutorial_id ON education.tutorial_versions (tutorial_id);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_visibility ON education.tutorial_versions (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_tutorial_versions_tenant_id ON education.tutorial_versions (id, tenant_id);
  -- folded unique index uniq_education_tutorial_versions_tenant_tutorial_version into constraint uq_education_tutorial_versions_tutorial_id_version_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_tutorial_versions_tutorial_id_version_number') THEN ALTER TABLE education.tutorial_versions ADD CONSTRAINT uq_education_tutorial_versions_tutorial_id_version_number UNIQUE (tutorial_id, version_number); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_created_at ON education.tutorial_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_updated_at ON education.tutorial_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_tutorial_versions_tenant_id ON education.tutorial_versions (tenant_id);

CREATE TABLE IF NOT EXISTS education.books (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  body text,
  branch varchar(120),
  commit_sha varchar(80),
  content_key varchar(180),
  content_sha varchar(64),
  file_path varchar(512),
  metadata_json jsonb,
  repository_id varchar(36),
  slug varchar(220) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  subject_id varchar(36) NOT NULL,
  summary text,
  tag_ids jsonb,
  title varchar(220) NOT NULL,
  topic_ids jsonb,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  access_tier varchar(40) NOT NULL DEFAULT 'locked',
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_books_branch ON education.books (branch);
CREATE INDEX IF NOT EXISTS idx_education_books_commit_sha ON education.books (commit_sha);
CREATE INDEX IF NOT EXISTS idx_education_books_content_key ON education.books (content_key);
CREATE INDEX IF NOT EXISTS idx_education_books_content_sha ON education.books (content_sha);
CREATE INDEX IF NOT EXISTS idx_education_books_deleted_at ON education.books (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_books_file_path ON education.books (file_path);
CREATE INDEX IF NOT EXISTS idx_education_books_repository_id ON education.books (repository_id);
CREATE INDEX IF NOT EXISTS idx_education_books_slug ON education.books (slug);
CREATE INDEX IF NOT EXISTS idx_education_books_status ON education.books (status);
CREATE INDEX IF NOT EXISTS idx_education_books_subject_id ON education.books (subject_id);
CREATE INDEX IF NOT EXISTS idx_education_books_tenant ON education.books (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_books_visibility ON education.books (visibility);
  -- folded unique index uniq_education_books_repository_content_key into constraint uq_education_books_branch_content_key_repository_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_books_branch_content_key_repository_id') THEN ALTER TABLE education.books ADD CONSTRAINT uq_education_books_branch_content_key_repository_id UNIQUE (repository_id, branch, content_key); END IF; END $$;
  -- folded unique index uniq_education_books_subject_slug into constraint uq_education_books_slug_subject_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_books_slug_subject_id') THEN ALTER TABLE education.books ADD CONSTRAINT uq_education_books_slug_subject_id UNIQUE (subject_id, slug); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_books_tenant_id ON education.books (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_books_created_at ON education.books (created_at);
CREATE INDEX IF NOT EXISTS idx_education_books_updated_at ON education.books (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_books_tenant_id ON education.books (tenant_id);

CREATE TABLE IF NOT EXISTS education.book_chapters (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  body text,
  book_id varchar(36) NOT NULL,
  branch varchar(120),
  chapter_key varchar(180),
  commit_sha varchar(80),
  content_key varchar(180),
  content_sha varchar(64),
  file_path varchar(512),
  includes_json jsonb,
  metadata_json jsonb,
  "order" integer NOT NULL,
  repository_id varchar(36),
  slug varchar(220) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  title varchar(220) NOT NULL,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  access_tier varchar(40) NOT NULL DEFAULT 'locked',
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_book_id ON education.book_chapters (book_id);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_branch ON education.book_chapters (branch);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_chapter_key ON education.book_chapters (chapter_key);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_commit_sha ON education.book_chapters (commit_sha);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_content_key ON education.book_chapters (content_key);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_content_sha ON education.book_chapters (content_sha);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_deleted_at ON education.book_chapters (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_file_path ON education.book_chapters (file_path);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_repository_id ON education.book_chapters (repository_id);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_slug ON education.book_chapters (slug);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_status ON education.book_chapters (status);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_tenant ON education.book_chapters (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_visibility ON education.book_chapters (visibility);
  -- folded unique index uniq_education_book_chapters_book_chapter_key into constraint uq_education_book_chapters_chapter_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_book_chapters_chapter_key') THEN ALTER TABLE education.book_chapters ADD CONSTRAINT uq_education_book_chapters_chapter_key UNIQUE (chapter_key); END IF; END $$;
  -- folded unique index uniq_education_book_chapters_book_order into constraint uq_education_book_chapters_book_id_order
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_book_chapters_book_id_order') THEN ALTER TABLE education.book_chapters ADD CONSTRAINT uq_education_book_chapters_book_id_order UNIQUE (book_id, "order"); END IF; END $$;
  -- folded unique index uniq_education_book_chapters_book_slug into constraint uq_education_book_chapters_book_id_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_book_chapters_book_id_slug') THEN ALTER TABLE education.book_chapters ADD CONSTRAINT uq_education_book_chapters_book_id_slug UNIQUE (book_id, slug); END IF; END $$;
  -- folded unique index uniq_education_book_chapters_repository_content_key into constraint uq_education_book_chapters_branch_content_key_repository_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_book_chapters_branch_content_key_repository_id') THEN ALTER TABLE education.book_chapters ADD CONSTRAINT uq_education_book_chapters_branch_content_key_repository_id UNIQUE (repository_id, branch, content_key); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_book_chapters_tenant_id ON education.book_chapters (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_created_at ON education.book_chapters (created_at);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_updated_at ON education.book_chapters (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_book_chapters_tenant_id ON education.book_chapters (tenant_id);

CREATE TABLE IF NOT EXISTS education.repository_documents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  branch varchar(120) NOT NULL,
  commit_sha varchar(80) NOT NULL,
  content_key varchar(180) NOT NULL,
  content_sha varchar(64) NOT NULL,
  document_type varchar(40) NOT NULL,
  file_path varchar(512) NOT NULL,
  metadata_json jsonb,
  parse_status varchar(40) NOT NULL,
  produced_resource_id varchar(36),
  produced_resource_type varchar(40),
  repository_id varchar(36) NOT NULL,
  sync_run_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (document_type IN ('book', 'chapter', 'tutorial', 'question')),
  CHECK (parse_status IN ('parsed', 'skipped', 'failed', 'upserted')),
  CHECK (produced_resource_type IN ('book', 'chapter', 'tutorial', 'question')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_branch ON education.repository_documents (branch);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_commit_sha ON education.repository_documents (commit_sha);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_content_key ON education.repository_documents (content_key);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_content_sha ON education.repository_documents (content_sha);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_deleted_at ON education.repository_documents (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_document_type ON education.repository_documents (document_type);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_file_path ON education.repository_documents (file_path);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_parse_status ON education.repository_documents (parse_status);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_produced_resource_id ON education.repository_documents (produced_resource_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_produced_resource_type ON education.repository_documents (produced_resource_type);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_repository_id ON education.repository_documents (repository_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_sync_run_id ON education.repository_documents (sync_run_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_tenant ON education.repository_documents (tenant_id);
  -- folded unique index uniq_education_repository_documents_content_key into constraint uq_education_repository_documents_branch_content_key_repository_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_repository_documents_branch_content_key_repository_id') THEN ALTER TABLE education.repository_documents ADD CONSTRAINT uq_education_repository_documents_branch_content_key_repository_id UNIQUE (repository_id, branch, content_key); END IF; END $$;
  -- folded unique index uniq_education_repository_documents_file_commit into constraint uq_education_repository_documents_branch_commit_sha_file_path_repository_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_repository_documents_branch_commit_sha_file_path_repository_id') THEN ALTER TABLE education.repository_documents ADD CONSTRAINT uq_education_repository_documents_branch_commit_sha_file_path_repository_id UNIQUE (repository_id, branch, file_path, commit_sha); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_repository_documents_tenant_id ON education.repository_documents (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_created_at ON education.repository_documents (created_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_updated_at ON education.repository_documents (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_documents_tenant_id ON education.repository_documents (tenant_id);

CREATE TABLE IF NOT EXISTS education.repository_sync_issues (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  "column" integer NOT NULL DEFAULT 0,
  file_path varchar(512),
  line integer NOT NULL DEFAULT 0,
  message text,
  metadata_json jsonb,
  repository_id varchar(36) NOT NULL,
  severity varchar(40) NOT NULL,
  sync_run_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (severity IN ('warning', 'error')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_code ON education.repository_sync_issues (code);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_deleted_at ON education.repository_sync_issues (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_file_path ON education.repository_sync_issues (file_path);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_repository_id ON education.repository_sync_issues (repository_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_severity ON education.repository_sync_issues (severity);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_sync_run_id ON education.repository_sync_issues (sync_run_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_tenant ON education.repository_sync_issues (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_repository_sync_issues_tenant_id ON education.repository_sync_issues (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_created_at ON education.repository_sync_issues (created_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_updated_at ON education.repository_sync_issues (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_issues_tenant_id ON education.repository_sync_issues (tenant_id);

CREATE TABLE IF NOT EXISTS education.repository_sync_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  branch varchar(120) NOT NULL,
  commit_sha varchar(80),
  completed_at timestamptz,
  created_count integer NOT NULL DEFAULT 0,
  failed_count integer NOT NULL DEFAULT 0,
  file_count integer NOT NULL DEFAULT 0,
  idempotency_hash varchar(64),
  idempotency_key varchar(160),
  metadata_json jsonb,
  parsed_count integer NOT NULL DEFAULT 0,
  published_count integer NOT NULL DEFAULT 0,
  repository_id varchar(36) NOT NULL,
  requested_by varchar(64),
  root_path varchar(512) NOT NULL DEFAULT '',
  skipped_count integer NOT NULL DEFAULT 0,
  started_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'queued',
  updated_count integer NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('queued', 'running', 'completed', 'completed_with_issues', 'failed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_branch ON education.repository_sync_runs (branch);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_commit_sha ON education.repository_sync_runs (commit_sha);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_completed_at ON education.repository_sync_runs (completed_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_deleted_at ON education.repository_sync_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_idempotency_hash ON education.repository_sync_runs (idempotency_hash);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_idempotency_key ON education.repository_sync_runs (idempotency_key);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_repository_id ON education.repository_sync_runs (repository_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_requested_by ON education.repository_sync_runs (requested_by);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_root_path ON education.repository_sync_runs (root_path);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_started_at ON education.repository_sync_runs (started_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_status ON education.repository_sync_runs (status);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_tenant ON education.repository_sync_runs (tenant_id);
  -- folded unique index uniq_education_repository_sync_runs_idempotency into constraint uq_education_repository_sync_runs_branch_commit_sha_idempotency_key_root_path
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_repository_sync_runs_branch_commit_sha_idempotency_key_root_path') THEN ALTER TABLE education.repository_sync_runs ADD CONSTRAINT uq_education_repository_sync_runs_branch_commit_sha_idempotency_key_root_path UNIQUE (branch, root_path, commit_sha, idempotency_key); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_repository_sync_runs_tenant_id ON education.repository_sync_runs (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_created_at ON education.repository_sync_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_updated_at ON education.repository_sync_runs (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_repository_sync_runs_tenant_id ON education.repository_sync_runs (tenant_id);

CREATE TABLE IF NOT EXISTS education.subject_repositories (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  auto_publish boolean NOT NULL DEFAULT false,
  credential_ref varchar(256),
  default_branch varchar(120) NOT NULL DEFAULT 'main',
  is_private boolean NOT NULL DEFAULT false,
  last_sync_run_id varchar(36),
  last_synced_at timestamptz,
  metadata_json jsonb,
  provider varchar(40) NOT NULL,
  repository_url varchar(512) NOT NULL,
  root_path varchar(512) NOT NULL DEFAULT '',
  status varchar(40) NOT NULL DEFAULT 'active',
  subject_id varchar(36) NOT NULL,
  sync_mode varchar(40) NOT NULL DEFAULT 'manual',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (provider IN ('github', 'generic_git_https')),
  CHECK (status IN ('active', 'archived')),
  CHECK (sync_mode IN ('manual', 'scheduled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_deleted_at ON education.subject_repositories (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_last_sync_run_id ON education.subject_repositories (last_sync_run_id);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_last_synced_at ON education.subject_repositories (last_synced_at);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_provider ON education.subject_repositories (provider);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_status ON education.subject_repositories (status);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_subject_id ON education.subject_repositories (subject_id);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_sync_mode ON education.subject_repositories (sync_mode);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_tenant ON education.subject_repositories (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_subject_repositories_tenant_id ON education.subject_repositories (id, tenant_id);
  -- folded unique index uniq_education_subject_repositories_unique into constraint uq_education_subject_repositories_default_branch_repository_url_root_path_subject_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_subject_repositories_default_branch_repository_url_root_path_subject_id') THEN ALTER TABLE education.subject_repositories ADD CONSTRAINT uq_education_subject_repositories_default_branch_repository_url_root_path_subject_id UNIQUE (subject_id, repository_url, default_branch, root_path); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_created_at ON education.subject_repositories (created_at);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_updated_at ON education.subject_repositories (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_subject_repositories_tenant_id ON education.subject_repositories (tenant_id);

CREATE TABLE IF NOT EXISTS education.practice_sessions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  learner_id varchar(64) NOT NULL,
  source_type varchar(64) NOT NULL,
  filters_json jsonb,
  question_version_ids jsonb NOT NULL DEFAULT '[]'::jsonb,
  review_policy varchar(64) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'active',
  current_index integer NOT NULL DEFAULT 0,
  question_count integer NOT NULL DEFAULT 0,
  answered_count integer NOT NULL DEFAULT 0,
  skipped_count integer NOT NULL DEFAULT 0,
  auto_graded_count integer NOT NULL DEFAULT 0,
  manual_review_count integer NOT NULL DEFAULT 0,
  correct_count integer NOT NULL DEFAULT 0,
  score_earned float8 NOT NULL DEFAULT 0,
  started_at timestamptz NOT NULL DEFAULT NOW(),
  completed_at timestamptz,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_tenant ON education.practice_sessions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_learner ON education.practice_sessions (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_status ON education.practice_sessions (status);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_review_policy ON education.practice_sessions (review_policy);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_started_at ON education.practice_sessions (started_at);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_completed_at ON education.practice_sessions (completed_at);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_created_at ON education.practice_sessions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_updated_at ON education.practice_sessions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_practice_sessions_deleted_at ON education.practice_sessions (deleted_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_practice_sessions_tenant_id ON education.practice_sessions (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.practice_answers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  practice_session_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  question_version_id varchar(36) NOT NULL,
  question_index integer NOT NULL,
  question_type varchar(40),
  answer_json jsonb,
  idempotency_key varchar(160),
  idempotency_hash varchar(64),
  status varchar(32) NOT NULL,
  score_raw float8,
  is_correct boolean,
  manual_review_pending boolean NOT NULL DEFAULT FALSE,
  submitted_at timestamptz NOT NULL DEFAULT NOW(),
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_tenant ON education.practice_answers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_practice_session_id ON education.practice_answers (practice_session_id);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_question_version_id ON education.practice_answers (question_version_id);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_question_index ON education.practice_answers (question_index);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_status ON education.practice_answers (status);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_manual_review_pending ON education.practice_answers (manual_review_pending);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_submitted_at ON education.practice_answers (submitted_at);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_created_at ON education.practice_answers (created_at);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_updated_at ON education.practice_answers (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_practice_answers_deleted_at ON education.practice_answers (deleted_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_practice_answers_tenant_id ON education.practice_answers (id, tenant_id);
  -- folded unique index uniq_education_practice_answers_session_question into constraint uq_education_practice_answers_practice_session_id_question_version_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_practice_answers_practice_session_id_question_version_id') THEN ALTER TABLE education.practice_answers ADD CONSTRAINT uq_education_practice_answers_practice_session_id_question_version_id UNIQUE (practice_session_id, question_version_id); END IF; END $$;
  -- folded unique index uniq_education_practice_answers_session_idempotency into constraint uq_education_practice_answers_idempotency_key_practice_session_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_practice_answers_idempotency_key_practice_session_id') THEN ALTER TABLE education.practice_answers ADD CONSTRAINT uq_education_practice_answers_idempotency_key_practice_session_id UNIQUE (practice_session_id, idempotency_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS education.tests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  author_id varchar(64),
  autosubmit_enabled boolean NOT NULL DEFAULT false,
  current_version_id varchar(36),
  description text,
  difficulty varchar(40),
  duration_seconds integer NOT NULL DEFAULT 0,
  grace_seconds integer NOT NULL DEFAULT 0,
  metadata_json jsonb,
  negative_marking_enabled boolean NOT NULL DEFAULT false,
  negative_marking_value float8 NOT NULL DEFAULT 0,
  published_at timestamptz,
  retake_limit integer NOT NULL DEFAULT 0,
  review_policy varchar(40) NOT NULL DEFAULT 'after_completion',
  reviewer_id varchar(64),
  selection_mode varchar(40) NOT NULL DEFAULT 'fixed',
  slug varchar(220) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  subject_ids jsonb,
  test_type varchar(40) NOT NULL,
  title varchar(220) NOT NULL,
  topic_ids jsonb,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  access_tier varchar(40) NOT NULL DEFAULT 'locked',
  CHECK (difficulty IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (review_policy IN ('after_each_answer', 'after_completion', 'hidden')),
  CHECK (selection_mode IN ('fixed', 'dynamic')),
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (test_type IN ('mock', 'assessment', 'quiz', 'exam')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_tests_author_id ON education.tests (author_id);
CREATE INDEX IF NOT EXISTS idx_education_tests_created_at ON education.tests (created_at);
CREATE INDEX IF NOT EXISTS idx_education_tests_current_version_id ON education.tests (current_version_id);
CREATE INDEX IF NOT EXISTS idx_education_tests_deleted_at ON education.tests (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_tests_difficulty ON education.tests (difficulty);
CREATE INDEX IF NOT EXISTS idx_education_tests_published_at ON education.tests (published_at);
CREATE INDEX IF NOT EXISTS idx_education_tests_review_policy ON education.tests (review_policy);
CREATE INDEX IF NOT EXISTS idx_education_tests_reviewer_id ON education.tests (reviewer_id);
CREATE INDEX IF NOT EXISTS idx_education_tests_selection_mode ON education.tests (selection_mode);
CREATE INDEX IF NOT EXISTS idx_education_tests_status ON education.tests (status);
CREATE INDEX IF NOT EXISTS idx_education_tests_tenant ON education.tests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_tests_tenant_id ON education.tests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_tests_test_type ON education.tests (test_type);
CREATE INDEX IF NOT EXISTS idx_education_tests_updated_at ON education.tests (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_tests_visibility ON education.tests (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_tests_tenant_id ON education.tests (id, tenant_id);
  -- folded unique index uniq_education_tests_tenant_slug into constraint uq_education_tests_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_tests_slug') THEN ALTER TABLE education.tests ADD CONSTRAINT uq_education_tests_slug UNIQUE (slug); END IF; END $$;

CREATE TABLE IF NOT EXISTS education.test_sections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  duration_seconds integer NOT NULL DEFAULT 0,
  question_count integer NOT NULL DEFAULT 0,
  question_ids jsonb,
  score_weight float8 NOT NULL DEFAULT 1,
  selection_rules jsonb,
  test_id varchar(36) NOT NULL,
  title varchar(220) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_test_sections_created_at ON education.test_sections (created_at);
CREATE INDEX IF NOT EXISTS idx_education_test_sections_deleted_at ON education.test_sections (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_test_sections_tenant ON education.test_sections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_test_sections_tenant_id ON education.test_sections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_test_sections_test_id ON education.test_sections (test_id);
CREATE INDEX IF NOT EXISTS idx_education_test_sections_updated_at ON education.test_sections (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_test_sections_tenant_id ON education.test_sections (id, tenant_id);
  -- folded unique index uniq_education_test_sections_tenant_test_order into constraint uq_education_test_sections_display_order_test_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_test_sections_display_order_test_id') THEN ALTER TABLE education.test_sections ADD CONSTRAINT uq_education_test_sections_display_order_test_id UNIQUE (test_id, display_order); END IF; END $$;

CREATE TABLE IF NOT EXISTS education.test_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  test_id varchar(36) NOT NULL,
  version_number integer NOT NULL,
  title varchar(220) NOT NULL,
  slug varchar(220) NOT NULL,
  test_type varchar(40) NOT NULL,
  difficulty varchar(40),
  duration_seconds integer NOT NULL DEFAULT 0,
  grace_seconds integer NOT NULL DEFAULT 0,
  autosubmit_enabled boolean NOT NULL DEFAULT false,
  negative_marking_enabled boolean NOT NULL DEFAULT false,
  negative_marking_value numeric(5,4) NOT NULL DEFAULT 0,
  retake_limit integer NOT NULL DEFAULT 0,
  review_policy varchar(40) NOT NULL,
  selection_mode varchar(40) NOT NULL,
  visibility varchar(40) NOT NULL,
  published_at timestamptz,
  published_by varchar(64),
  snapshot_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  content_sha256 varchar(64) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CONSTRAINT uq_education_test_versions_tenant_test_version UNIQUE (tenant_id, test_id, version_number),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_test_versions_deleted_at ON education.test_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_test_versions_updated_at ON education.test_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_test_versions_created_at ON education.test_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_test_versions_tenant ON education.test_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_test_versions_published_at ON education.test_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_education_test_versions_content_sha ON education.test_versions (content_sha256);
CREATE INDEX IF NOT EXISTS idx_education_test_versions_created_by ON education.test_versions (created_by);
CREATE INDEX IF NOT EXISTS idx_education_test_versions_updated_by ON education.test_versions (updated_by);

CREATE TABLE IF NOT EXISTS education.test_attempts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  test_id varchar(36) NOT NULL,
  test_version_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  review_policy varchar(40) NOT NULL,
  status varchar(32) NOT NULL,
  duration_seconds integer NOT NULL DEFAULT 0,
  grace_seconds integer NOT NULL DEFAULT 0,
  sections_json jsonb NOT NULL DEFAULT '[]'::jsonb,
  question_version_ids jsonb NOT NULL DEFAULT '[]'::jsonb,
  started_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  submitted_at timestamptz,
  provisional_score numeric(7,2),
  final_score numeric(7,2),
  manual_review_pending boolean NOT NULL DEFAULT false,
  result_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  submission_token varchar(64),
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_test_attempts_deleted_at ON education.test_attempts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_test_attempts_updated_at ON education.test_attempts (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_test_attempts_created_at ON education.test_attempts (created_at);
CREATE INDEX IF NOT EXISTS idx_education_test_attempts_tenant ON education.test_attempts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_test_attempts_learner ON education.test_attempts (tenant_id, learner_id, created_at);
CREATE INDEX IF NOT EXISTS idx_education_test_attempts_expiry ON education.test_attempts (tenant_id, expires_at);
CREATE INDEX IF NOT EXISTS idx_education_test_attempts_version ON education.test_attempts (tenant_id, test_version_id, learner_id);

CREATE TABLE IF NOT EXISTS education.test_answers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  test_attempt_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  test_version_id varchar(36) NOT NULL,
  question_version_id varchar(36) NOT NULL,
  section_key varchar(120) NOT NULL,
  question_index integer NOT NULL DEFAULT 0,
  question_type varchar(40) NOT NULL,
  answer_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  idempotency_key varchar(120),
  idempotency_hash varchar(64),
  status varchar(32) NOT NULL,
  score_raw numeric(5,4),
  is_correct boolean,
  manual_review_pending boolean NOT NULL DEFAULT false,
  submitted_at timestamptz NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_education_test_answers_attempt_question UNIQUE (tenant_id, test_attempt_id, question_version_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_test_answers_deleted_at ON education.test_answers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_test_answers_updated_at ON education.test_answers (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_test_answers_created_at ON education.test_answers (created_at);
CREATE INDEX IF NOT EXISTS idx_education_test_answers_tenant ON education.test_answers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_test_answers_attempt ON education.test_answers (tenant_id, test_attempt_id);
CREATE INDEX IF NOT EXISTS idx_education_test_answers_idempotency ON education.test_answers (tenant_id, test_attempt_id, idempotency_key);

CREATE TABLE IF NOT EXISTS education.manual_scores (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  target_type varchar(40) NOT NULL,
  target_id varchar(36) NOT NULL,
  attempt_id varchar(36) NOT NULL,
  question_version_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  scorer_id varchar(64) NOT NULL,
  score numeric(5,4),
  status varchar(32) NOT NULL,
  feedback text,
  rubric_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  idempotency_key varchar(120),
  voided_at timestamptz,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_manual_scores_deleted_at ON education.manual_scores (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_manual_scores_updated_at ON education.manual_scores (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_manual_scores_created_at ON education.manual_scores (created_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_manual_scores_active_target ON education.manual_scores (tenant_id, target_type, target_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_education_manual_scores_tenant ON education.manual_scores (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_manual_scores_attempt ON education.manual_scores (tenant_id, attempt_id);

CREATE TABLE IF NOT EXISTS education.interview_packs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  author_id varchar(64),
  company_ids jsonb,
  current_version_id varchar(36),
  description text,
  difficulty varchar(40),
  experience_level varchar(80),
  metadata_json jsonb,
  published_at timestamptz,
  reviewer_id varchar(64),
  role_ids jsonb,
  round_definitions jsonb,
  slug varchar(220) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  subject_ids jsonb,
  title varchar(220) NOT NULL,
  topic_ids jsonb,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (difficulty IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_author_id ON education.interview_packs (author_id);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_created_at ON education.interview_packs (created_at);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_current_version_id ON education.interview_packs (current_version_id);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_deleted_at ON education.interview_packs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_difficulty ON education.interview_packs (difficulty);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_experience_level ON education.interview_packs (experience_level);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_published_at ON education.interview_packs (published_at);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_reviewer_id ON education.interview_packs (reviewer_id);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_status ON education.interview_packs (status);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_tenant ON education.interview_packs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_tenant_id ON education.interview_packs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_updated_at ON education.interview_packs (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_interview_packs_visibility ON education.interview_packs (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_interview_packs_tenant_id ON education.interview_packs (id, tenant_id);
  -- folded unique index uniq_education_interview_packs_tenant_slug into constraint uq_education_interview_packs_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_interview_packs_slug') THEN ALTER TABLE education.interview_packs ADD CONSTRAINT uq_education_interview_packs_slug UNIQUE (slug); END IF; END $$;

CREATE TABLE IF NOT EXISTS education.mock_interviews (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  author_id varchar(64),
  company_ids jsonb,
  current_version_id varchar(36),
  description text,
  instructions_json jsonb,
  interview_pack_id varchar(36),
  metadata_json jsonb,
  published_at timestamptz,
  review_policy varchar(40) NOT NULL DEFAULT 'after_completion',
  reviewer_id varchar(64),
  role_ids jsonb,
  slug varchar(220) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  subject_ids jsonb,
  title varchar(220) NOT NULL,
  topic_ids jsonb,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (review_policy IN ('after_each_answer', 'after_completion', 'hidden')),
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_author_id ON education.mock_interviews (author_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_created_at ON education.mock_interviews (created_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_current_version_id ON education.mock_interviews (current_version_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_deleted_at ON education.mock_interviews (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_interview_pack_id ON education.mock_interviews (interview_pack_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_published_at ON education.mock_interviews (published_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_review_policy ON education.mock_interviews (review_policy);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_reviewer_id ON education.mock_interviews (reviewer_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_status ON education.mock_interviews (status);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_tenant ON education.mock_interviews (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_tenant_id ON education.mock_interviews (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_updated_at ON education.mock_interviews (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interviews_visibility ON education.mock_interviews (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_mock_interviews_tenant_id ON education.mock_interviews (id, tenant_id);
  -- folded unique index uniq_education_mock_interviews_tenant_slug into constraint uq_education_mock_interviews_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_mock_interviews_slug') THEN ALTER TABLE education.mock_interviews ADD CONSTRAINT uq_education_mock_interviews_slug UNIQUE (slug); END IF; END $$;

CREATE TABLE IF NOT EXISTS education.interview_pack_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  interview_pack_id varchar(36) NOT NULL,
  version_number integer NOT NULL,
  title varchar(220) NOT NULL,
  slug varchar(220) NOT NULL,
  difficulty varchar(40),
  experience_level varchar(80),
  visibility varchar(40) NOT NULL,
  published_at timestamptz,
  published_by varchar(64),
  snapshot_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  content_sha256 varchar(64) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CONSTRAINT uq_education_interview_pack_versions_tenant_pack_version UNIQUE (tenant_id, interview_pack_id, version_number),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_interview_pack_versions_deleted_at ON education.interview_pack_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_interview_pack_versions_updated_at ON education.interview_pack_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_interview_pack_versions_created_at ON education.interview_pack_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_interview_pack_versions_tenant ON education.interview_pack_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_interview_pack_versions_published_at ON education.interview_pack_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_education_interview_pack_versions_content_sha ON education.interview_pack_versions (content_sha256);
CREATE INDEX IF NOT EXISTS idx_education_interview_pack_versions_created_by ON education.interview_pack_versions (created_by);
CREATE INDEX IF NOT EXISTS idx_education_interview_pack_versions_updated_by ON education.interview_pack_versions (updated_by);

CREATE TABLE IF NOT EXISTS education.mock_interview_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  mock_interview_id varchar(36) NOT NULL,
  version_number integer NOT NULL,
  interview_pack_id varchar(36) NOT NULL,
  interview_pack_version_id varchar(36) NOT NULL,
  title varchar(220) NOT NULL,
  slug varchar(220) NOT NULL,
  review_policy varchar(40) NOT NULL,
  visibility varchar(40) NOT NULL,
  published_at timestamptz,
  published_by varchar(64),
  snapshot_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  content_sha256 varchar(64) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CONSTRAINT uq_education_mock_interview_versions_tenant_mock_version UNIQUE (tenant_id, mock_interview_id, version_number),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_versions_deleted_at ON education.mock_interview_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_versions_updated_at ON education.mock_interview_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_versions_created_at ON education.mock_interview_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_versions_tenant ON education.mock_interview_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_versions_published_at ON education.mock_interview_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_versions_content_sha ON education.mock_interview_versions (content_sha256);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_versions_created_by ON education.mock_interview_versions (created_by);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_versions_updated_by ON education.mock_interview_versions (updated_by);

CREATE TABLE IF NOT EXISTS education.mock_interview_attempts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  mock_interview_id varchar(36) NOT NULL,
  mock_interview_version_id varchar(36) NOT NULL,
  interview_pack_version_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  interviewer_id varchar(64),
  review_policy varchar(40) NOT NULL,
  status varchar(40) NOT NULL,
  question_version_ids jsonb NOT NULL DEFAULT '[]'::jsonb,
  rounds_json jsonb NOT NULL DEFAULT '[]'::jsonb,
  started_at timestamptz NOT NULL,
  submitted_at timestamptz,
  feedback_submitted_at timestamptz,
  result_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_attempts_deleted_at ON education.mock_interview_attempts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_attempts_updated_at ON education.mock_interview_attempts (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_attempts_created_at ON education.mock_interview_attempts (created_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_attempts_tenant ON education.mock_interview_attempts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_attempts_learner ON education.mock_interview_attempts (tenant_id, learner_id, created_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_attempts_interviewer ON education.mock_interview_attempts (tenant_id, interviewer_id, created_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_attempts_status ON education.mock_interview_attempts (tenant_id, status);

CREATE TABLE IF NOT EXISTS education.mock_interview_answers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempt_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  question_version_id varchar(36) NOT NULL,
  round_key varchar(120) NOT NULL,
  question_index integer NOT NULL DEFAULT 0,
  answer_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  notes_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  idempotency_key varchar(120),
  idempotency_hash varchar(64),
  submitted_at timestamptz NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_education_mock_interview_answers_attempt_question UNIQUE (tenant_id, attempt_id, question_version_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_answers_deleted_at ON education.mock_interview_answers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_answers_updated_at ON education.mock_interview_answers (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_answers_created_at ON education.mock_interview_answers (created_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_answers_tenant ON education.mock_interview_answers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_answers_attempt ON education.mock_interview_answers (tenant_id, attempt_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_answers_idempotency ON education.mock_interview_answers (tenant_id, attempt_id, idempotency_key);

CREATE TABLE IF NOT EXISTS education.mock_interview_feedback (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempt_id varchar(36) NOT NULL,
  scorer_id varchar(64) NOT NULL,
  overall_score numeric(7,2) NOT NULL DEFAULT 0,
  feedback text,
  feedback_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  submitted_at timestamptz NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_education_mock_interview_feedback_attempt UNIQUE (tenant_id, attempt_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_feedback_deleted_at ON education.mock_interview_feedback (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_feedback_updated_at ON education.mock_interview_feedback (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_feedback_created_at ON education.mock_interview_feedback (created_at);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_feedback_tenant ON education.mock_interview_feedback (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_feedback_attempt ON education.mock_interview_feedback (tenant_id, attempt_id);
CREATE INDEX IF NOT EXISTS idx_education_mock_interview_feedback_scorer ON education.mock_interview_feedback (tenant_id, scorer_id, created_at);

CREATE TABLE IF NOT EXISTS education.learning_paths (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  author_id varchar(64),
  current_version_id varchar(36),
  description text,
  difficulty varchar(40),
  item_definitions jsonb,
  metadata_json jsonb,
  published_at timestamptz,
  reviewer_id varchar(64),
  slug varchar(220) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  subject_ids jsonb,
  title varchar(220) NOT NULL,
  topic_ids jsonb,
  visibility varchar(40) NOT NULL DEFAULT 'tenant',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  access_tier varchar(40) NOT NULL DEFAULT 'locked',
  CHECK (difficulty IN ('beginner', 'easy', 'medium', 'hard', 'expert')),
  CHECK (status IN ('draft', 'in_review', 'changes_requested', 'approved', 'published', 'rejected', 'archived', 'retired')),
  CHECK (visibility IN ('private', 'tenant', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_author_id ON education.learning_paths (author_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_created_at ON education.learning_paths (created_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_current_version_id ON education.learning_paths (current_version_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_deleted_at ON education.learning_paths (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_difficulty ON education.learning_paths (difficulty);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_published_at ON education.learning_paths (published_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_reviewer_id ON education.learning_paths (reviewer_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_status ON education.learning_paths (status);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_tenant ON education.learning_paths (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_tenant_id ON education.learning_paths (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_updated_at ON education.learning_paths (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_paths_visibility ON education.learning_paths (visibility);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_education_learning_paths_tenant_id ON education.learning_paths (id, tenant_id);
  -- folded unique index uniq_education_learning_paths_tenant_slug into constraint uq_education_learning_paths_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_learning_paths_slug') THEN ALTER TABLE education.learning_paths ADD CONSTRAINT uq_education_learning_paths_slug UNIQUE (slug); END IF; END $$;

CREATE TABLE IF NOT EXISTS education.learning_path_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  learning_path_id varchar(36) NOT NULL,
  version_number integer NOT NULL,
  title varchar(220) NOT NULL,
  slug varchar(220) NOT NULL,
  description text,
  difficulty varchar(40),
  visibility varchar(40) NOT NULL,
  published_at timestamptz,
  published_by varchar(64),
  snapshot_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  content_sha256 varchar(64) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CONSTRAINT uq_education_learning_path_versions_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_education_learning_path_versions_tenant_path_version UNIQUE (tenant_id, learning_path_id, version_number),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_versions_tenant ON education.learning_path_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_versions_learning_path_id ON education.learning_path_versions (learning_path_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_versions_published_at ON education.learning_path_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_versions_created_at ON education.learning_path_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_versions_updated_at ON education.learning_path_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_versions_deleted_at ON education.learning_path_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_versions_created_by ON education.learning_path_versions (created_by);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_versions_updated_by ON education.learning_path_versions (updated_by);

CREATE TABLE IF NOT EXISTS education.learning_path_enrollments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  learning_path_id varchar(36) NOT NULL,
  learning_path_version_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  status varchar(40) NOT NULL,
  progress_percent numeric(6,2) NOT NULL DEFAULT 0,
  completed_count integer NOT NULL DEFAULT 0,
  total_count integer NOT NULL DEFAULT 0,
  last_item_id varchar(120),
  started_at timestamptz NOT NULL,
  last_activity_at timestamptz,
  completed_at timestamptz,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  CONSTRAINT uq_education_learning_path_enrollments_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_education_learning_path_enrollments_tenant_version_learner UNIQUE (tenant_id, learning_path_version_id, learner_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_tenant ON education.learning_path_enrollments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_learning_path_id ON education.learning_path_enrollments (learning_path_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_learner_id ON education.learning_path_enrollments (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_status ON education.learning_path_enrollments (status);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_started_at ON education.learning_path_enrollments (started_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_last_activity_at ON education.learning_path_enrollments (last_activity_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_created_at ON education.learning_path_enrollments (created_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_updated_at ON education.learning_path_enrollments (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_enrollments_deleted_at ON education.learning_path_enrollments (deleted_at);

CREATE TABLE IF NOT EXISTS education.learning_path_progress (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  enrollment_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  item_id varchar(120) NOT NULL,
  item_index integer NOT NULL DEFAULT 0,
  content_type varchar(40) NOT NULL,
  content_id varchar(36) NOT NULL,
  subject_ids jsonb NOT NULL DEFAULT '[]'::jsonb,
  topic_ids jsonb NOT NULL DEFAULT '[]'::jsonb,
  prerequisite_item_ids jsonb NOT NULL DEFAULT '[]'::jsonb,
  status varchar(40) NOT NULL,
  completion_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  last_activity_at timestamptz,
  completed_at timestamptz,
  deleted_at timestamptz,
  CONSTRAINT uq_education_learning_path_progress_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_education_learning_path_progress_tenant_enrollment_item UNIQUE (tenant_id, enrollment_id, item_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_tenant ON education.learning_path_progress (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_enrollment_id ON education.learning_path_progress (enrollment_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_learner_id ON education.learning_path_progress (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_status ON education.learning_path_progress (status);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_item_index ON education.learning_path_progress (item_index);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_last_activity_at ON education.learning_path_progress (last_activity_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_created_at ON education.learning_path_progress (created_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_updated_at ON education.learning_path_progress (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_learning_path_progress_deleted_at ON education.learning_path_progress (deleted_at);

CREATE TABLE IF NOT EXISTS education.notes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  learner_id varchar(64) NOT NULL,
  content_type varchar(40) NOT NULL,
  content_id varchar(36) NOT NULL,
  title varchar(220),
  body text NOT NULL,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  CONSTRAINT uq_education_notes_tenant_id UNIQUE (tenant_id, id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_notes_tenant ON education.notes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_notes_learner_id ON education.notes (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_notes_content ON education.notes (content_type, content_id);
CREATE INDEX IF NOT EXISTS idx_education_notes_created_at ON education.notes (created_at);
CREATE INDEX IF NOT EXISTS idx_education_notes_updated_at ON education.notes (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_notes_deleted_at ON education.notes (deleted_at);

CREATE TABLE IF NOT EXISTS education.bookmarks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  learner_id varchar(64) NOT NULL,
  content_type varchar(40) NOT NULL,
  content_id varchar(36) NOT NULL,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  CONSTRAINT uq_education_bookmarks_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_education_bookmarks_tenant_learner_content UNIQUE (tenant_id, learner_id, content_type, content_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_bookmarks_tenant ON education.bookmarks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_bookmarks_learner_id ON education.bookmarks (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_bookmarks_created_at ON education.bookmarks (created_at);
CREATE INDEX IF NOT EXISTS idx_education_bookmarks_updated_at ON education.bookmarks (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_bookmarks_deleted_at ON education.bookmarks (deleted_at);

CREATE TABLE IF NOT EXISTS education.saved_lists (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  learner_id varchar(64) NOT NULL,
  name varchar(220) NOT NULL,
  description text,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  CONSTRAINT uq_education_saved_lists_tenant_id UNIQUE (tenant_id, id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_saved_lists_tenant ON education.saved_lists (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_saved_lists_learner_id ON education.saved_lists (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_saved_lists_created_at ON education.saved_lists (created_at);
CREATE INDEX IF NOT EXISTS idx_education_saved_lists_updated_at ON education.saved_lists (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_saved_lists_deleted_at ON education.saved_lists (deleted_at);

CREATE TABLE IF NOT EXISTS education.saved_list_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  saved_list_id varchar(36) NOT NULL,
  learner_id varchar(64) NOT NULL,
  content_type varchar(40) NOT NULL,
  content_id varchar(36) NOT NULL,
  display_order integer NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  CONSTRAINT uq_education_saved_list_items_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_education_saved_list_items_tenant_list_content UNIQUE (tenant_id, saved_list_id, content_type, content_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_saved_list_items_tenant ON education.saved_list_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_saved_list_items_saved_list_id ON education.saved_list_items (saved_list_id);
CREATE INDEX IF NOT EXISTS idx_education_saved_list_items_learner_id ON education.saved_list_items (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_saved_list_items_display_order ON education.saved_list_items (display_order);
CREATE INDEX IF NOT EXISTS idx_education_saved_list_items_created_at ON education.saved_list_items (created_at);
CREATE INDEX IF NOT EXISTS idx_education_saved_list_items_updated_at ON education.saved_list_items (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_saved_list_items_deleted_at ON education.saved_list_items (deleted_at);

CREATE TABLE IF NOT EXISTS education.revision_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  learner_id varchar(64) NOT NULL,
  content_type varchar(40) NOT NULL,
  content_id varchar(36) NOT NULL,
  topic_id varchar(36),
  source_type varchar(40),
  source_id varchar(36),
  status varchar(40) NOT NULL,
  due_at timestamptz,
  snoozed_until timestamptz,
  completed_at timestamptz,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  CONSTRAINT uq_education_revision_items_tenant_id UNIQUE (tenant_id, id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_revision_items_tenant ON education.revision_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_revision_items_learner_id ON education.revision_items (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_revision_items_status ON education.revision_items (status);
CREATE INDEX IF NOT EXISTS idx_education_revision_items_due_at ON education.revision_items (due_at);
CREATE INDEX IF NOT EXISTS idx_education_revision_items_created_at ON education.revision_items (created_at);
CREATE INDEX IF NOT EXISTS idx_education_revision_items_updated_at ON education.revision_items (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_revision_items_deleted_at ON education.revision_items (deleted_at);

CREATE TABLE IF NOT EXISTS education.readiness_metrics (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  learner_id varchar(64) NOT NULL,
  completion_score numeric(6,2) NOT NULL DEFAULT 0,
  accuracy_score numeric(6,2) NOT NULL DEFAULT 0,
  recency_score numeric(6,2) NOT NULL DEFAULT 0,
  coverage_score numeric(6,2) NOT NULL DEFAULT 0,
  score numeric(6,2) NOT NULL DEFAULT 0,
  insufficient_data boolean NOT NULL DEFAULT false,
  calculated_at timestamptz NOT NULL,
  snapshot_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  CONSTRAINT uq_education_readiness_metrics_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_education_readiness_metrics_tenant_learner UNIQUE (tenant_id, learner_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_readiness_metrics_tenant ON education.readiness_metrics (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_readiness_metrics_learner_id ON education.readiness_metrics (learner_id);
CREATE INDEX IF NOT EXISTS idx_education_readiness_metrics_calculated_at ON education.readiness_metrics (calculated_at);
CREATE INDEX IF NOT EXISTS idx_education_readiness_metrics_created_at ON education.readiness_metrics (created_at);
CREATE INDEX IF NOT EXISTS idx_education_readiness_metrics_updated_at ON education.readiness_metrics (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_readiness_metrics_deleted_at ON education.readiness_metrics (deleted_at);

CREATE TABLE IF NOT EXISTS education.audit_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_id varchar(64),
  request_id varchar(64),
  action varchar(80) NOT NULL,
  target_type varchar(80) NOT NULL,
  target_id varchar(36) NOT NULL,
  from_status varchar(40),
  to_status varchar(40),
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CONSTRAINT uq_education_audit_events_tenant_id UNIQUE (tenant_id, id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_tenant ON education.audit_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_actor_id ON education.audit_events (actor_id);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_request_id ON education.audit_events (request_id);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_action ON education.audit_events (action);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_target_type ON education.audit_events (target_type);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_target_id ON education.audit_events (target_id);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_created_at ON education.audit_events (created_at);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_updated_at ON education.audit_events (updated_at);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_deleted_at ON education.audit_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_created_by ON education.audit_events (created_by);
CREATE INDEX IF NOT EXISTS idx_education_audit_events_updated_by ON education.audit_events (updated_by);

CREATE TABLE IF NOT EXISTS education.codekriti_exams (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  classification varchar(40) NOT NULL DEFAULT 'standard',
  current_version_id varchar(36),
  default_language varchar(20) NOT NULL DEFAULT 'en',
  delivery_mode varchar(40) NOT NULL,
  description text,
  exam_type varchar(40) NOT NULL,
  "key" varchar(160) NOT NULL,
  name varchar(220) NOT NULL,
  owner_id varchar(64) NOT NULL,
  settings jsonb,
  status varchar(40) NOT NULL DEFAULT 'draft',
  supported_languages jsonb,
  deleted_at timestamptz,
  blueprint_id varchar(36),
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (classification IN ('practice', 'standard', 'high_stakes', 'regulated')),
  CHECK (delivery_mode IN ('online', 'offline', 'hybrid', 'paper', 'test_center')),
  CHECK (exam_type IN ('quiz', 'practice', 'assessment', 'mock', 'academic', 'competitive', 'certification', 'recruitment', 'training', 'survey', 'practical')),
  CHECK (status IN ('draft', 'in_review', 'approved', 'published', 'scheduled', 'live', 'paused', 'closed', 'grading', 'finalized', 'results_published', 'cancelled', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_classification ON education.codekriti_exams (classification);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_created_at ON education.codekriti_exams (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_current_version_id ON education.codekriti_exams (current_version_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_deleted_at ON education.codekriti_exams (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_delivery_mode ON education.codekriti_exams (delivery_mode);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_exam_type ON education.codekriti_exams (exam_type);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_owner_id ON education.codekriti_exams (owner_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_status ON education.codekriti_exams (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_tenant ON education.codekriti_exams (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_tenant_id ON education.codekriti_exams (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_updated_at ON education.codekriti_exams (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exams_tenant_id ON education.codekriti_exams (id, tenant_id);
  -- folded unique index uniq_codekriti_exams_tenant_key into constraint uq_education_codekriti_exams_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_codekriti_exams_key') THEN ALTER TABLE education.codekriti_exams ADD CONSTRAINT uq_education_codekriti_exams_key UNIQUE ("key"); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_codekriti_exams_blueprint_id ON education.codekriti_exams (blueprint_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_accommodations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approved_by varchar(64),
  candidate_id varchar(36) NOT NULL,
  delivery_adjustments jsonb,
  extra_time_percent float8 NOT NULL DEFAULT 0,
  rest_break_seconds integer NOT NULL DEFAULT 0,
  valid_until timestamptz,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_accommodations_approved_by ON education.codekriti_exam_accommodations (approved_by);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_accommodations_candidate_id ON education.codekriti_exam_accommodations (candidate_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_accommodations_created_at ON education.codekriti_exam_accommodations (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_accommodations_deleted_at ON education.codekriti_exam_accommodations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_accommodations_tenant ON education.codekriti_exam_accommodations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_accommodations_tenant_id ON education.codekriti_exam_accommodations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_accommodations_updated_at ON education.codekriti_exam_accommodations (updated_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_accommodations_valid_until ON education.codekriti_exam_accommodations (valid_until);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_accommodations_tenant_id ON education.codekriti_exam_accommodations (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_appeals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  evidence_refs jsonb,
  reason text,
  resolution text,
  resolved_at timestamptz,
  resolved_by varchar(64),
  result_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'submitted',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('submitted', 'under_review', 'evidence_requested', 'upheld', 'rejected', 'withdrawn')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_created_at ON education.codekriti_exam_appeals (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_deleted_at ON education.codekriti_exam_appeals (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_resolved_at ON education.codekriti_exam_appeals (resolved_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_resolved_by ON education.codekriti_exam_appeals (resolved_by);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_result_id ON education.codekriti_exam_appeals (result_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_status ON education.codekriti_exam_appeals (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_tenant ON education.codekriti_exam_appeals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_tenant_id ON education.codekriti_exam_appeals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_appeals_updated_at ON education.codekriti_exam_appeals (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_appeals_tenant_id ON education.codekriti_exam_appeals (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  eligibility_policy jsonb,
  exam_id varchar(36) NOT NULL,
  result_callback jsonb,
  source_module varchar(80),
  source_reference varchar(160),
  status varchar(40) NOT NULL DEFAULT 'active',
  window_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'suspended', 'completed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_created_at ON education.codekriti_exam_assignments (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_deleted_at ON education.codekriti_exam_assignments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_exam_id ON education.codekriti_exam_assignments (exam_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_source_module ON education.codekriti_exam_assignments (source_module);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_source_reference ON education.codekriti_exam_assignments (source_reference);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_status ON education.codekriti_exam_assignments (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_tenant ON education.codekriti_exam_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_tenant_id ON education.codekriti_exam_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_updated_at ON education.codekriti_exam_assignments (updated_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_assignments_window_id ON education.codekriti_exam_assignments (window_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_assignments_tenant_id ON education.codekriti_exam_assignments (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_attempts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempt_number integer NOT NULL DEFAULT 1,
  delivery_state jsonb,
  last_sequence bigint NOT NULL DEFAULT 0,
  session_id varchar(36) NOT NULL,
  started_at timestamptz NOT NULL,
  status varchar(40) NOT NULL,
  submitted_at timestamptz,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'paused', 'submitted', 'autosubmitted', 'grading', 'scored', 'voided')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_created_at ON education.codekriti_exam_attempts (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_deleted_at ON education.codekriti_exam_attempts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_session_id ON education.codekriti_exam_attempts (session_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_started_at ON education.codekriti_exam_attempts (started_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_status ON education.codekriti_exam_attempts (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_submitted_at ON education.codekriti_exam_attempts (submitted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_tenant ON education.codekriti_exam_attempts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_tenant_id ON education.codekriti_exam_attempts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_attempts_updated_at ON education.codekriti_exam_attempts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_attempts_tenant_id ON education.codekriti_exam_attempts (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_blueprints (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  form_count integer NOT NULL DEFAULT 1,
  "key" varchar(160) NOT NULL,
  name varchar(220) NOT NULL,
  rules jsonb,
  selection_mode varchar(40) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (selection_mode IN ('fixed', 'random', 'stratified', 'adaptive', 'multi_form')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_blueprints_active ON education.codekriti_exam_blueprints (active);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_blueprints_created_at ON education.codekriti_exam_blueprints (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_blueprints_deleted_at ON education.codekriti_exam_blueprints (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_blueprints_selection_mode ON education.codekriti_exam_blueprints (selection_mode);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_blueprints_tenant ON education.codekriti_exam_blueprints (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_blueprints_tenant_id ON education.codekriti_exam_blueprints (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_blueprints_updated_at ON education.codekriti_exam_blueprints (updated_at);
  -- folded unique index uniq_codekriti_exam_blueprints_key into constraint uq_education_codekriti_exam_blueprints_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_codekriti_exam_blueprints_key') THEN ALTER TABLE education.codekriti_exam_blueprints ADD CONSTRAINT uq_education_codekriti_exam_blueprints_key UNIQUE ("key"); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_blueprints_tenant_id ON education.codekriti_exam_blueprints (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_candidates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  access_mode varchar(40) NOT NULL,
  assignment_id varchar(36) NOT NULL,
  external_reference varchar(160),
  identity_policy jsonb,
  metadata_json jsonb,
  status varchar(40) NOT NULL DEFAULT 'eligible',
  subject_id varchar(64) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (access_mode IN ('auth_user', 'invite', 'access_code', 'external_identity', 'lti', 'test_center')),
  CHECK (status IN ('invited', 'eligible', 'checked_in', 'started', 'submitted', 'disqualified', 'absent', 'completed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_access_mode ON education.codekriti_exam_candidates (access_mode);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_assignment_id ON education.codekriti_exam_candidates (assignment_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_created_at ON education.codekriti_exam_candidates (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_deleted_at ON education.codekriti_exam_candidates (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_external_reference ON education.codekriti_exam_candidates (external_reference);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_status ON education.codekriti_exam_candidates (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_subject_id ON education.codekriti_exam_candidates (subject_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_tenant ON education.codekriti_exam_candidates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_tenant_id ON education.codekriti_exam_candidates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_candidates_updated_at ON education.codekriti_exam_candidates (updated_at);
  -- folded unique index uniq_codekriti_exam_candidates_assignment_subject into constraint uq_education_codekriti_exam_candidates_assignment_id_subject_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_codekriti_exam_candidates_assignment_id_subject_id') THEN ALTER TABLE education.codekriti_exam_candidates ADD CONSTRAINT uq_education_codekriti_exam_candidates_assignment_id_subject_id UNIQUE (assignment_id, subject_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_candidates_tenant_id ON education.codekriti_exam_candidates (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_incidents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  details jsonb,
  evidence_refs jsonb,
  incident_type varchar(80) NOT NULL,
  occurred_at timestamptz NOT NULL,
  session_id varchar(36) NOT NULL,
  severity varchar(40) NOT NULL,
  status varchar(40) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (severity IN ('info', 'low', 'medium', 'high', 'critical')),
  CHECK (status IN ('open', 'acknowledged', 'investigating', 'resolved', 'dismissed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_created_at ON education.codekriti_exam_incidents (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_deleted_at ON education.codekriti_exam_incidents (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_incident_type ON education.codekriti_exam_incidents (incident_type);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_occurred_at ON education.codekriti_exam_incidents (occurred_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_session_id ON education.codekriti_exam_incidents (session_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_severity ON education.codekriti_exam_incidents (severity);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_status ON education.codekriti_exam_incidents (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_tenant ON education.codekriti_exam_incidents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_tenant_id ON education.codekriti_exam_incidents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_incidents_updated_at ON education.codekriti_exam_incidents (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_incidents_tenant_id ON education.codekriti_exam_incidents (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_responses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempt_id varchar(36) NOT NULL,
  grading_details jsonb,
  item_version_id varchar(36) NOT NULL,
  response jsonb,
  saved_at timestamptz NOT NULL,
  score float8,
  sequence bigint NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'saved', 'submitted', 'invalidated', 'graded')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_attempt_id ON education.codekriti_exam_responses (attempt_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_created_at ON education.codekriti_exam_responses (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_deleted_at ON education.codekriti_exam_responses (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_item_version_id ON education.codekriti_exam_responses (item_version_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_saved_at ON education.codekriti_exam_responses (saved_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_sequence ON education.codekriti_exam_responses (sequence);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_status ON education.codekriti_exam_responses (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_tenant ON education.codekriti_exam_responses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_tenant_id ON education.codekriti_exam_responses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_responses_updated_at ON education.codekriti_exam_responses (updated_at);
  -- folded unique index uniq_codekriti_exam_responses_attempt_item into constraint uq_education_codekriti_exam_responses_attempt_id_item_version_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_codekriti_exam_responses_attempt_id_item_version_id') THEN ALTER TABLE education.codekriti_exam_responses ADD CONSTRAINT uq_education_codekriti_exam_responses_attempt_id_item_version_id UNIQUE (attempt_id, item_version_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_responses_tenant_id ON education.codekriti_exam_responses (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_results (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempt_id varchar(36) NOT NULL,
  candidate_id varchar(36) NOT NULL,
  grade varchar(40),
  passed boolean NOT NULL DEFAULT false,
  percentage float8,
  published_at timestamptz,
  raw_score float8,
  result_details jsonb,
  scaled_score float8,
  status varchar(40) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('provisional', 'moderation', 'finalized', 'published', 'withheld', 'voided')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_candidate_id ON education.codekriti_exam_results (candidate_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_created_at ON education.codekriti_exam_results (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_deleted_at ON education.codekriti_exam_results (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_grade ON education.codekriti_exam_results (grade);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_passed ON education.codekriti_exam_results (passed);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_published_at ON education.codekriti_exam_results (published_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_status ON education.codekriti_exam_results (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_tenant ON education.codekriti_exam_results (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_tenant_id ON education.codekriti_exam_results (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_results_updated_at ON education.codekriti_exam_results (updated_at);
  -- folded unique index uniq_codekriti_exam_results_attempt into constraint uq_education_codekriti_exam_results_attempt_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_codekriti_exam_results_attempt_id') THEN ALTER TABLE education.codekriti_exam_results ADD CONSTRAINT uq_education_codekriti_exam_results_attempt_id UNIQUE (attempt_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_results_tenant_id ON education.codekriti_exam_results (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_sections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  display_order integer NOT NULL,
  duration_seconds integer NOT NULL DEFAULT 0,
  exam_id varchar(36) NOT NULL,
  instructions jsonb,
  name varchar(220) NOT NULL,
  navigation_policy jsonb,
  scoring_policy jsonb,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sections_created_at ON education.codekriti_exam_sections (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sections_deleted_at ON education.codekriti_exam_sections (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sections_exam_id ON education.codekriti_exam_sections (exam_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sections_tenant ON education.codekriti_exam_sections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sections_tenant_id ON education.codekriti_exam_sections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sections_updated_at ON education.codekriti_exam_sections (updated_at);
  -- folded unique index uniq_codekriti_exam_sections_order into constraint uq_education_codekriti_exam_sections_display_order_exam_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_codekriti_exam_sections_display_order_exam_id') THEN ALTER TABLE education.codekriti_exam_sections ADD CONSTRAINT uq_education_codekriti_exam_sections_display_order_exam_id UNIQUE (exam_id, display_order); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_sections_tenant_id ON education.codekriti_exam_sections (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_sessions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  candidate_id varchar(36) NOT NULL,
  device_fingerprint varchar(128),
  exam_version_id varchar(36) NOT NULL,
  expires_at timestamptz,
  risk_score float8 NOT NULL DEFAULT 0,
  session_manifest jsonb,
  started_at timestamptz,
  status varchar(40) NOT NULL,
  submitted_at timestamptz,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('created', 'system_check', 'identity_pending', 'ready', 'active', 'paused', 'submitted', 'expired', 'terminated')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_candidate_id ON education.codekriti_exam_sessions (candidate_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_created_at ON education.codekriti_exam_sessions (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_deleted_at ON education.codekriti_exam_sessions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_device_fingerprint ON education.codekriti_exam_sessions (device_fingerprint);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_exam_version_id ON education.codekriti_exam_sessions (exam_version_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_expires_at ON education.codekriti_exam_sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_started_at ON education.codekriti_exam_sessions (started_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_status ON education.codekriti_exam_sessions (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_submitted_at ON education.codekriti_exam_sessions (submitted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_tenant ON education.codekriti_exam_sessions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_tenant_id ON education.codekriti_exam_sessions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_sessions_updated_at ON education.codekriti_exam_sessions (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_sessions_tenant_id ON education.codekriti_exam_sessions (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_sha256 varchar(64) NOT NULL,
  exam_id varchar(36) NOT NULL,
  manifest jsonb,
  published_at timestamptz,
  published_by varchar(64),
  status varchar(40) NOT NULL,
  version_number integer NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'in_review', 'approved', 'published', 'superseded', 'withdrawn')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_content_sha256 ON education.codekriti_exam_versions (content_sha256);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_created_at ON education.codekriti_exam_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_deleted_at ON education.codekriti_exam_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_exam_id ON education.codekriti_exam_versions (exam_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_published_at ON education.codekriti_exam_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_published_by ON education.codekriti_exam_versions (published_by);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_status ON education.codekriti_exam_versions (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_tenant ON education.codekriti_exam_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_tenant_id ON education.codekriti_exam_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_versions_updated_at ON education.codekriti_exam_versions (updated_at);
  -- folded unique index uniq_codekriti_exam_versions_number into constraint uq_education_codekriti_exam_versions_exam_id_version_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_education_codekriti_exam_versions_exam_id_version_number') THEN ALTER TABLE education.codekriti_exam_versions ADD CONSTRAINT uq_education_codekriti_exam_versions_exam_id_version_number UNIQUE (exam_id, version_number); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_versions_tenant_id ON education.codekriti_exam_versions (id, tenant_id);

CREATE TABLE IF NOT EXISTS education.codekriti_exam_windows (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  access_policy jsonb,
  capacity integer NOT NULL DEFAULT 0,
  closes_at timestamptz NOT NULL,
  exam_id varchar(36) NOT NULL,
  name varchar(220) NOT NULL,
  opens_at timestamptz NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  timezone varchar(80) NOT NULL DEFAULT 'UTC',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'scheduled', 'open', 'paused', 'closed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_closes_at ON education.codekriti_exam_windows (closes_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_created_at ON education.codekriti_exam_windows (created_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_deleted_at ON education.codekriti_exam_windows (deleted_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_exam_id ON education.codekriti_exam_windows (exam_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_opens_at ON education.codekriti_exam_windows (opens_at);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_status ON education.codekriti_exam_windows (status);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_tenant ON education.codekriti_exam_windows (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_tenant_id ON education.codekriti_exam_windows (tenant_id);
CREATE INDEX IF NOT EXISTS idx_codekriti_exam_windows_updated_at ON education.codekriti_exam_windows (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_codekriti_exam_windows_tenant_id ON education.codekriti_exam_windows (id, tenant_id);
