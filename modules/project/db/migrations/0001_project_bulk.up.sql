-- Pilot OSS DDL for project: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS project;

CREATE TABLE IF NOT EXISTS project.milestones (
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
  certification_version integer NOT NULL DEFAULT 0,
  current_certification_event_id uuid,
  project_id uuid NOT NULL,
  -- NOTE (translator gap, fixed in-module): legacy 000027 dropped the
  -- 4-value status CHECK and replaced it with the 6-value one below.
  -- The translator does not replay DROP CONSTRAINT, so the stale CHECK
  -- was removed here to match the final legacy shape exactly.
  CHECK (status IN ('draft', 'active', 'certified', 'reversed', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_project_milestones_code ON project.milestones (code);
CREATE INDEX IF NOT EXISTS idx_project_milestones_created_at ON project.milestones (created_at);
CREATE INDEX IF NOT EXISTS idx_project_milestones_deleted_at ON project.milestones (deleted_at);
CREATE INDEX IF NOT EXISTS idx_project_milestones_effective_at ON project.milestones (effective_at);
CREATE INDEX IF NOT EXISTS idx_project_milestones_status ON project.milestones (status);
CREATE INDEX IF NOT EXISTS idx_project_milestones_tenant ON project.milestones (tenant_id);
CREATE INDEX IF NOT EXISTS idx_project_milestones_tenant_id ON project.milestones (tenant_id);
CREATE INDEX IF NOT EXISTS idx_project_milestones_updated_at ON project.milestones (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_project_milestones_tenant_id ON project.milestones (id, tenant_id);

CREATE TABLE IF NOT EXISTS project.projects (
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
CREATE INDEX IF NOT EXISTS idx_project_projects_code ON project.projects (code);
CREATE INDEX IF NOT EXISTS idx_project_projects_created_at ON project.projects (created_at);
CREATE INDEX IF NOT EXISTS idx_project_projects_deleted_at ON project.projects (deleted_at);
CREATE INDEX IF NOT EXISTS idx_project_projects_status ON project.projects (status);
CREATE INDEX IF NOT EXISTS idx_project_projects_tenant ON project.projects (tenant_id);
CREATE INDEX IF NOT EXISTS idx_project_projects_tenant_id ON project.projects (tenant_id);
CREATE INDEX IF NOT EXISTS idx_project_projects_updated_at ON project.projects (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_project_projects_tenant_id ON project.projects (id, tenant_id);

CREATE TABLE IF NOT EXISTS project.tasks (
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
CREATE INDEX IF NOT EXISTS idx_project_tasks_code ON project.tasks (code);
CREATE INDEX IF NOT EXISTS idx_project_tasks_created_at ON project.tasks (created_at);
CREATE INDEX IF NOT EXISTS idx_project_tasks_deleted_at ON project.tasks (deleted_at);
CREATE INDEX IF NOT EXISTS idx_project_tasks_status ON project.tasks (status);
CREATE INDEX IF NOT EXISTS idx_project_tasks_tenant ON project.tasks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_project_tasks_tenant_id ON project.tasks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_project_tasks_updated_at ON project.tasks (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_project_tasks_tenant_id ON project.tasks (id, tenant_id);

CREATE TABLE IF NOT EXISTS project.timesheets (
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
CREATE INDEX IF NOT EXISTS idx_project_timesheets_code ON project.timesheets (code);
CREATE INDEX IF NOT EXISTS idx_project_timesheets_created_at ON project.timesheets (created_at);
CREATE INDEX IF NOT EXISTS idx_project_timesheets_deleted_at ON project.timesheets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_project_timesheets_effective_at ON project.timesheets (effective_at);
CREATE INDEX IF NOT EXISTS idx_project_timesheets_status ON project.timesheets (status);
CREATE INDEX IF NOT EXISTS idx_project_timesheets_tenant ON project.timesheets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_project_timesheets_tenant_id ON project.timesheets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_project_timesheets_updated_at ON project.timesheets (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_project_timesheets_tenant_id ON project.timesheets (id, tenant_id);

CREATE TABLE IF NOT EXISTS project.milestone_certification_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  certification_version integer NOT NULL,
  decided_at timestamptz NOT NULL,
  event_kind varchar(24) NOT NULL,
  evidence_ref varchar(512) NOT NULL,
  evidence_sha256 varchar(64) NOT NULL,
  milestone_id uuid NOT NULL,
  reason_code varchar(80),
  reverses_event_id uuid,
  workflow_event_id uuid NOT NULL,
  workflow_instance_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (event_kind IN ('certified', 'reversed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_project_milestone_certification_events_tenant ON project.milestone_certification_events (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_project_milestone_certification_events_workflow_event_id ON project.milestone_certification_events (workflow_event_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_project_milestone_certification_events_created_at ON project.milestone_certification_events (created_at, id);
CREATE INDEX IF NOT EXISTS idx_project_milestone_certification_events_deleted_at ON project.milestone_certification_events (deleted_at, id);
CREATE INDEX IF NOT EXISTS idx_project_milestone_certification_events_updated_at ON project.milestone_certification_events (updated_at, id);
