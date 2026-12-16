-- Pilot OSS DDL for attendance: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS attendance;

CREATE TABLE IF NOT EXISTS attendance.attendance_records (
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
  device_id varchar(36),
  event_type varchar(32) NOT NULL,
  evidence_json jsonb NOT NULL DEFAULT '{}',
  idempotency_key varchar(160) NOT NULL,
  occurred_at timestamptz NOT NULL,
  person_id varchar(80) NOT NULL,
  source varchar(32) NOT NULL,
  supersedes_record_id varchar(36),
  timezone_id varchar(64) NOT NULL,
  utc_offset_minutes integer NOT NULL,
  employee_id uuid NOT NULL,
  CHECK (event_type IN ('CHECK_IN', 'CHECK_OUT', 'BREAK_START', 'BREAK_END', 'PRESENCE', 'ABSENCE', 'MANUAL_ADJUSTMENT')),
  CHECK (source IN ('WEB', 'MOBILE', 'KIOSK', 'TERMINAL', 'INTEGRATION', 'MANUAL')),
  CHECK (status IN ('ACCEPTED', 'REJECTED', 'SUPERSEDED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_code ON attendance.attendance_records (code);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_created_at ON attendance.attendance_records (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_deleted_at ON attendance.attendance_records (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_effective_at ON attendance.attendance_records (effective_at);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_status ON attendance.attendance_records (status);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_tenant ON attendance.attendance_records (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_tenant_id ON attendance.attendance_records (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_updated_at ON attendance.attendance_records (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_attendance_records_tenant_id ON attendance.attendance_records (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_device_id ON attendance.attendance_records (device_id);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_event_type ON attendance.attendance_records (event_type);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_idempotency_key ON attendance.attendance_records (idempotency_key);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_occurred_at ON attendance.attendance_records (occurred_at);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_person_id ON attendance.attendance_records (person_id);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_source ON attendance.attendance_records (source);
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_supersedes_record_id ON attendance.attendance_records (supersedes_record_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_attendance_event_idempotency ON attendance.attendance_records (tenant_id, source, idempotency_key) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_attendance_attendance_records_employee_id ON attendance.attendance_records (employee_id);

CREATE TABLE IF NOT EXISTS attendance.leave_requests (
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
  decision_note text,
  ends_at timestamptz NOT NULL,
  leave_type_id varchar(36) NOT NULL,
  person_id varchar(80) NOT NULL,
  reason text,
  requested_minutes integer NOT NULL,
  starts_at timestamptz NOT NULL,
  workflow_instance_id varchar(80),
  CHECK (status IN ('requested', 'pending_approval', 'approved', 'rejected', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_code ON attendance.leave_requests (code);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_created_at ON attendance.leave_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_deleted_at ON attendance.leave_requests (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_effective_at ON attendance.leave_requests (effective_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_status ON attendance.leave_requests (status);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_tenant ON attendance.leave_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_tenant_id ON attendance.leave_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_updated_at ON attendance.leave_requests (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_requests_tenant_id ON attendance.leave_requests (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_ends_at ON attendance.leave_requests (ends_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_leave_type_id ON attendance.leave_requests (leave_type_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_person_id ON attendance.leave_requests (person_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_starts_at ON attendance.leave_requests (starts_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_requests_workflow_instance_id ON attendance.leave_requests (workflow_instance_id);

CREATE TABLE IF NOT EXISTS attendance.shifts (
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
  break_minutes integer NOT NULL DEFAULT 0,
  calculation_json jsonb NOT NULL DEFAULT '{}',
  cross_midnight boolean NOT NULL DEFAULT false,
  end_minute integer NOT NULL,
  start_minute integer NOT NULL,
  timezone_id varchar(64),
  timezone_mode varchar(24) NOT NULL DEFAULT 'inherit',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (timezone_mode IN ('inherit', 'fixed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_code ON attendance.shifts (code);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_created_at ON attendance.shifts (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_deleted_at ON attendance.shifts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_effective_at ON attendance.shifts (effective_at);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_status ON attendance.shifts (status);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_tenant ON attendance.shifts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_tenant_id ON attendance.shifts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_updated_at ON attendance.shifts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_shifts_tenant_id ON attendance.shifts (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_shifts_timezone_mode ON attendance.shifts (timezone_mode);

CREATE TABLE IF NOT EXISTS attendance.calendars (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calendar_type varchar(32) NOT NULL DEFAULT 'working',
  code varchar(80) NOT NULL,
  country_code varchar(2),
  holidays jsonb NOT NULL DEFAULT '[]',
  name varchar(200) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  weekend_days jsonb NOT NULL DEFAULT '[]',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  country_id uuid,
  CHECK (calendar_type IN ('working', 'holiday', 'rotating', 'academic', 'clinical', 'event')),
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_calendar_type ON attendance.calendars (calendar_type);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_code ON attendance.calendars (code);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_country_code ON attendance.calendars (country_code);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_created_at ON attendance.calendars (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_deleted_at ON attendance.calendars (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_status ON attendance.calendars (status);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_tenant ON attendance.calendars (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_tenant_id ON attendance.calendars (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_updated_at ON attendance.calendars (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_calendars_tenant_id ON attendance.calendars (id);
CREATE INDEX IF NOT EXISTS idx_attendance_calendars_country_id ON attendance.calendars (country_id);

CREATE TABLE IF NOT EXISTS attendance.days (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actual_minutes integer NOT NULL DEFAULT 0,
  calculation_json jsonb NOT NULL DEFAULT '{}',
  calculation_version integer NOT NULL DEFAULT 1,
  overtime_minutes integer NOT NULL DEFAULT 0,
  payable_minutes integer NOT NULL DEFAULT 0,
  person_id varchar(80) NOT NULL,
  policy_version_id varchar(36) NOT NULL,
  regional_snapshot jsonb NOT NULL DEFAULT '{}',
  scheduled_minutes integer NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'open',
  work_date date NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  absence_minutes integer NOT NULL DEFAULT 0,
  assignment_id uuid NOT NULL,
  break_minutes integer NOT NULL DEFAULT 0,
  calendar_id uuid,
  early_departure_minutes integer NOT NULL DEFAULT 0,
  employee_id uuid NOT NULL,
  employment_id uuid NOT NULL,
  finalized_at timestamptz,
  finalized_by uuid,
  first_in_at timestamptz,
  last_out_at timestamptz,
  late_minutes integer NOT NULL DEFAULT 0,
  shift_id uuid,
  work_schedule_id uuid,
  CHECK (status IN ('OPEN', 'CALCULATED', 'EXCEPTION', 'FINALIZED', 'REOPENED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_days_created_at ON attendance.days (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_days_deleted_at ON attendance.days (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_days_person_id ON attendance.days (person_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_policy_version_id ON attendance.days (policy_version_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_status ON attendance.days (status);
CREATE INDEX IF NOT EXISTS idx_attendance_days_tenant ON attendance.days (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_tenant_id ON attendance.days (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_updated_at ON attendance.days (updated_at);
CREATE INDEX IF NOT EXISTS idx_attendance_days_work_date ON attendance.days (work_date);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_days_tenant_id ON attendance.days (id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_assignment_id ON attendance.days (assignment_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_calendar_id ON attendance.days (calendar_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_employee_id ON attendance.days (employee_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_employment_id ON attendance.days (employment_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_shift_id ON attendance.days (shift_id);
CREATE INDEX IF NOT EXISTS idx_attendance_days_work_schedule_id ON attendance.days (work_schedule_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_attendance_day_employee_assignment_date ON attendance.days (tenant_id, employee_id, assignment_id, work_date) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS attendance.devices (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  capabilities jsonb NOT NULL DEFAULT '[]',
  code varchar(80) NOT NULL,
  device_type varchar(32) NOT NULL,
  external_ref varchar(160) NOT NULL,
  last_seen_at timestamptz,
  name varchar(200) NOT NULL,
  provider varchar(100) NOT NULL,
  scope_node_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'active',
  trust_status varchar(24) NOT NULL DEFAULT 'pending',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (device_type IN ('terminal', 'mobile', 'web', 'kiosk', 'integration')),
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (trust_status IN ('pending', 'trusted', 'suspended', 'revoked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_code ON attendance.devices (code);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_created_at ON attendance.devices (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_deleted_at ON attendance.devices (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_device_type ON attendance.devices (device_type);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_external_ref ON attendance.devices (external_ref);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_last_seen_at ON attendance.devices (last_seen_at);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_provider ON attendance.devices (provider);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_scope_node_id ON attendance.devices (scope_node_id);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_status ON attendance.devices (status);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_tenant ON attendance.devices (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_tenant_id ON attendance.devices (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_trust_status ON attendance.devices (trust_status);
CREATE INDEX IF NOT EXISTS idx_attendance_devices_updated_at ON attendance.devices (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_devices_tenant_id ON attendance.devices (id);

CREATE TABLE IF NOT EXISTS attendance.exceptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assigned_to varchar(80),
  attendance_day_id varchar(36) NOT NULL,
  details_json jsonb NOT NULL DEFAULT '{}',
  detected_at timestamptz NOT NULL,
  exception_type varchar(40) NOT NULL,
  person_id varchar(80) NOT NULL,
  resolution text,
  resolved_at timestamptz,
  severity varchar(16) NOT NULL DEFAULT 'warning',
  status varchar(24) NOT NULL DEFAULT 'open',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (exception_type IN ('missing_check_in', 'missing_check_out', 'late_arrival', 'early_departure', 'insufficient_hours', 'excessive_hours', 'duplicate_event', 'location_mismatch', 'untrusted_device', 'policy_conflict')),
  CHECK (severity IN ('info', 'warning', 'critical')),
  CHECK (status IN ('open', 'in_review', 'resolved', 'dismissed', 'expired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_assigned_to ON attendance.exceptions (assigned_to);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_attendance_day_id ON attendance.exceptions (attendance_day_id);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_created_at ON attendance.exceptions (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_deleted_at ON attendance.exceptions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_detected_at ON attendance.exceptions (detected_at);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_exception_type ON attendance.exceptions (exception_type);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_person_id ON attendance.exceptions (person_id);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_resolved_at ON attendance.exceptions (resolved_at);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_severity ON attendance.exceptions (severity);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_status ON attendance.exceptions (status);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_tenant ON attendance.exceptions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_tenant_id ON attendance.exceptions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_exceptions_updated_at ON attendance.exceptions (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_exceptions_tenant_id ON attendance.exceptions (id);

CREATE TABLE IF NOT EXISTS attendance.policy_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from timestamptz,
  effective_until timestamptz,
  policy_version_id varchar(36) NOT NULL,
  priority integer NOT NULL DEFAULT 100,
  status varchar(24) NOT NULL DEFAULT 'active',
  subject_id varchar(80) NOT NULL,
  subject_type varchar(32) NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (subject_type IN ('tenant', 'scope', 'person_group', 'person')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_created_at ON attendance.policy_assignments (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_deleted_at ON attendance.policy_assignments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_effective_from ON attendance.policy_assignments (effective_from);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_effective_until ON attendance.policy_assignments (effective_until);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_policy_version_id ON attendance.policy_assignments (policy_version_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_status ON attendance.policy_assignments (status);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_subject_id ON attendance.policy_assignments (subject_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_subject_type ON attendance.policy_assignments (subject_type);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_tenant ON attendance.policy_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_tenant_id ON attendance.policy_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_assignments_updated_at ON attendance.policy_assignments (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_policy_assignments_tenant_id ON attendance.policy_assignments (id);

CREATE TABLE IF NOT EXISTS attendance.policy_sets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  country_code varchar(2),
  description text,
  name varchar(200) NOT NULL,
  population_profile varchar(32) NOT NULL DEFAULT 'workforce',
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (population_profile IN ('workforce', 'student', 'patient', 'visitor', 'event', 'universal')),
  CHECK (status IN ('draft', 'active', 'retired', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_code ON attendance.policy_sets (code);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_country_code ON attendance.policy_sets (country_code);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_created_at ON attendance.policy_sets (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_deleted_at ON attendance.policy_sets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_population_profile ON attendance.policy_sets (population_profile);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_status ON attendance.policy_sets (status);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_tenant ON attendance.policy_sets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_tenant_id ON attendance.policy_sets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_sets_updated_at ON attendance.policy_sets (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_policy_sets_tenant_id ON attendance.policy_sets (id);

CREATE TABLE IF NOT EXISTS attendance.policy_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approval_workflow_key varchar(160),
  calculation_rules jsonb NOT NULL DEFAULT '{}',
  effective_from timestamptz,
  effective_until timestamptz,
  exception_rules jsonb NOT NULL DEFAULT '{}',
  leave_rules jsonb NOT NULL DEFAULT '{}',
  lifecycle varchar(32) NOT NULL DEFAULT 'draft',
  overtime_rules jsonb NOT NULL DEFAULT '{}',
  policy_set_id varchar(36) NOT NULL,
  published_at timestamptz,
  regional_snapshot jsonb NOT NULL DEFAULT '{}',
  version integer NOT NULL DEFAULT 1,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  approved_at timestamptz,
  approved_by uuid,
  ruleset_checksum varchar(128) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  validation_status varchar(24) NOT NULL DEFAULT 'PENDING',
  CHECK (lifecycle IN ('draft', 'testing', 'pending_approval', 'published', 'superseded', 'withdrawn')),
  CHECK (validation_status IN ('PENDING', 'VALID', 'INVALID')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_created_at ON attendance.policy_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_deleted_at ON attendance.policy_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_effective_from ON attendance.policy_versions (effective_from);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_effective_until ON attendance.policy_versions (effective_until);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_lifecycle ON attendance.policy_versions (lifecycle);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_policy_set_id ON attendance.policy_versions (policy_set_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_published_at ON attendance.policy_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_tenant ON attendance.policy_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_tenant_id ON attendance.policy_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_policy_versions_updated_at ON attendance.policy_versions (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_policy_versions_tenant_id ON attendance.policy_versions (id);

CREATE TABLE IF NOT EXISTS attendance.capture_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allow_offline boolean NOT NULL DEFAULT false,
  allowed_methods jsonb NOT NULL DEFAULT '[]',
  code varchar(80) NOT NULL,
  duplicate_window_seconds integer NOT NULL DEFAULT 30,
  max_distance_meters integer NOT NULL DEFAULT 0,
  name varchar(200) NOT NULL,
  require_device_trust boolean NOT NULL DEFAULT true,
  require_location boolean NOT NULL DEFAULT false,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_capture_policies_code ON attendance.capture_policies (code);
CREATE INDEX IF NOT EXISTS idx_attendance_capture_policies_created_at ON attendance.capture_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_capture_policies_deleted_at ON attendance.capture_policies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_capture_policies_status ON attendance.capture_policies (status);
CREATE INDEX IF NOT EXISTS idx_attendance_capture_policies_tenant ON attendance.capture_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_capture_policies_tenant_id ON attendance.capture_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_capture_policies_updated_at ON attendance.capture_policies (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_capture_policies_tenant_id ON attendance.capture_policies (id);

CREATE TABLE IF NOT EXISTS attendance.leave_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accrual_rules jsonb NOT NULL DEFAULT '{}',
  code varchar(80) NOT NULL,
  description text,
  name varchar(200) NOT NULL,
  paid boolean NOT NULL DEFAULT true,
  requires_approval boolean NOT NULL DEFAULT true,
  status varchar(24) NOT NULL DEFAULT 'active',
  unit varchar(16) NOT NULL DEFAULT 'day',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (unit IN ('day', 'hour', 'minute')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_types_code ON attendance.leave_types (code);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_types_created_at ON attendance.leave_types (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_types_deleted_at ON attendance.leave_types (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_types_status ON attendance.leave_types (status);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_types_tenant ON attendance.leave_types (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_types_tenant_id ON attendance.leave_types (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_types_unit ON attendance.leave_types (unit);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_types_updated_at ON attendance.leave_types (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_types_tenant_id ON attendance.leave_types (id);

CREATE TABLE IF NOT EXISTS attendance.leave_accrual_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  completed_at timestamptz,
  credited integer NOT NULL DEFAULT 0,
  effective_date date NOT NULL,
  error_summary text,
  failed integer NOT NULL DEFAULT 0,
  processed integer NOT NULL DEFAULT 0,
  skipped integer NOT NULL DEFAULT 0,
  started_at timestamptz NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'running',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('running', 'completed', 'completed_with_errors', 'failed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_accrual_runs_completed_at ON attendance.leave_accrual_runs (completed_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_accrual_runs_created_at ON attendance.leave_accrual_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_accrual_runs_deleted_at ON attendance.leave_accrual_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_accrual_runs_started_at ON attendance.leave_accrual_runs (started_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_accrual_runs_status ON attendance.leave_accrual_runs (status);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_accrual_runs_tenant ON attendance.leave_accrual_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_accrual_runs_tenant_id ON attendance.leave_accrual_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_accrual_runs_updated_at ON attendance.leave_accrual_runs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_accrual_runs_date ON attendance.leave_accrual_runs (tenant_id, effective_date);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_accrual_runs_tenant_id ON attendance.leave_accrual_runs (id);

CREATE TABLE IF NOT EXISTS attendance.leave_balances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accrued numeric(18,4) NOT NULL DEFAULT 0,
  balance numeric(18,4) NOT NULL DEFAULT 0,
  carried_over numeric(18,4) NOT NULL DEFAULT 0,
  consumed numeric(18,4) NOT NULL DEFAULT 0,
  last_effective_at date,
  leave_type_id varchar(36) NOT NULL,
  pending numeric(18,4) NOT NULL DEFAULT 0,
  person_id varchar(80) NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_balances_created_at ON attendance.leave_balances (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_balances_deleted_at ON attendance.leave_balances (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_balances_last_effective_at ON attendance.leave_balances (last_effective_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_balances_tenant ON attendance.leave_balances (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_balances_tenant_id ON attendance.leave_balances (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_balances_updated_at ON attendance.leave_balances (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_balances_scope ON attendance.leave_balances (tenant_id, leave_type_id, person_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_balances_tenant_id ON attendance.leave_balances (id);

CREATE TABLE IF NOT EXISTS attendance.leave_ledger_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,4) NOT NULL,
  calculation_json jsonb NOT NULL DEFAULT '{}',
  effective_date date NOT NULL,
  entry_type varchar(24) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  leave_type_id varchar(36) NOT NULL,
  person_id varchar(80) NOT NULL,
  policy_snapshot jsonb NOT NULL DEFAULT '{}',
  source_id varchar(80),
  source_type varchar(24) NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (entry_type IN ('accrual', 'carryover', 'consumption', 'adjustment', 'expiry', 'reversal')),
  CHECK (source_type IN ('accrual_run', 'leave_request', 'administrator', 'carryover_run', 'system')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_created_at ON attendance.leave_ledger_entries (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_deleted_at ON attendance.leave_ledger_entries (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_effective_date ON attendance.leave_ledger_entries (effective_date);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_entry_type ON attendance.leave_ledger_entries (entry_type);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_leave_type_id ON attendance.leave_ledger_entries (leave_type_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_person_id ON attendance.leave_ledger_entries (person_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_source_id ON attendance.leave_ledger_entries (source_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_source_type ON attendance.leave_ledger_entries (source_type);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_tenant ON attendance.leave_ledger_entries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_tenant_id ON attendance.leave_ledger_entries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_ledger_entries_updated_at ON attendance.leave_ledger_entries (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_ledger_entries_tenant_id ON attendance.leave_ledger_entries (id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_ledger_idempotency ON attendance.leave_ledger_entries (tenant_id, idempotency_key);

CREATE TABLE IF NOT EXISTS attendance.leave_policy_overrides (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_until date,
  leave_type_id varchar(36) NOT NULL,
  name varchar(160) NOT NULL,
  policy jsonb NOT NULL DEFAULT '{"schema_version":1,"mode":"none"}',
  priority integer NOT NULL DEFAULT 100,
  scope_id varchar(80),
  scope_type varchar(24) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (scope_type IN ('tenant', 'organization', 'legal_entity', 'department', 'group', 'person')),
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_created_at ON attendance.leave_policy_overrides (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_deleted_at ON attendance.leave_policy_overrides (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_effective_from ON attendance.leave_policy_overrides (effective_from);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_effective_until ON attendance.leave_policy_overrides (effective_until);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_leave_type_id ON attendance.leave_policy_overrides (leave_type_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_priority ON attendance.leave_policy_overrides (priority);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_scope_id ON attendance.leave_policy_overrides (scope_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_scope_type ON attendance.leave_policy_overrides (scope_type);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_status ON attendance.leave_policy_overrides (status);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_tenant ON attendance.leave_policy_overrides (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_tenant_id ON attendance.leave_policy_overrides (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_leave_policy_overrides_updated_at ON attendance.leave_policy_overrides (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_attendance_leave_policy_overrides_tenant_id ON attendance.leave_policy_overrides (id);

CREATE TABLE IF NOT EXISTS attendance.calendar_days (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calendar_date date NOT NULL,
  calendar_id uuid NOT NULL,
  day_type varchar(24) NOT NULL,
  holiday_name varchar(200),
  is_half_day boolean NOT NULL DEFAULT false,
  is_optional boolean NOT NULL DEFAULT false,
  shift_override_id uuid,
  working_minutes integer NOT NULL DEFAULT 0,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (day_type IN ('WORKING', 'WEEKEND', 'HOLIDAY', 'OPTIONAL_HOLIDAY', 'NON_WORKING')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_calendar_days_created_at ON attendance.calendar_days (created_at);
CREATE INDEX IF NOT EXISTS idx_attendance_calendar_days_deleted_at ON attendance.calendar_days (deleted_at);
CREATE INDEX IF NOT EXISTS idx_attendance_calendar_days_shift_override_id ON attendance.calendar_days (shift_override_id);
CREATE INDEX IF NOT EXISTS idx_attendance_calendar_days_tenant ON attendance.calendar_days (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_calendar_days_tenant_id ON attendance.calendar_days (tenant_id);
CREATE INDEX IF NOT EXISTS idx_attendance_calendar_days_updated_at ON attendance.calendar_days (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_attendance_calendar_day ON attendance.calendar_days (tenant_id, calendar_id, calendar_date);
