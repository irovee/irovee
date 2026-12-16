-- Pilot OSS DDL for school: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS school;

CREATE TABLE IF NOT EXISTS school.academic_audits (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(100) NOT NULL,
  actor_id uuid NOT NULL,
  metadata_json jsonb,
  resource_id uuid NOT NULL,
  resource_type varchar(100) NOT NULL,
  school_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_academic_audits_tenant ON school.academic_audits (tenant_id);

CREATE TABLE IF NOT EXISTS school.academic_terms (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_year_id uuid NOT NULL,
  attendance_end_date date,
  attendance_start_date date,
  code varchar(30) NOT NULL,
  end_date date NOT NULL,
  grading_end_date date,
  grading_start_date date,
  lock_status varchar(20) NOT NULL DEFAULT 'UNLOCKED',
  locked_at timestamptz,
  locked_by uuid,
  name varchar(120) NOT NULL,
  result_publication_date date,
  school_id uuid NOT NULL,
  start_date date NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  term_number integer NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_academic_terms_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_academic_terms UNIQUE (id, tenant_id, school_id, academic_year_id),
  CHECK (lock_status IN ('UNLOCKED', 'LOCKED')),
  CHECK (status IN ('PLANNED', 'ACTIVE', 'CLOSED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_academic_terms_tenant ON school.academic_terms (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_academic_term_code ON school.academic_terms (tenant_id, academic_year_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_academic_term_code_current ON school.academic_terms (tenant_id, academic_year_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.academic_years (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  admission_end_date date,
  admission_start_date date,
  attendance_end_date date,
  attendance_start_date date,
  code varchar(20) NOT NULL,
  end_date date NOT NULL,
  is_current boolean NOT NULL DEFAULT false,
  label varchar(80) NOT NULL,
  lock_status varchar(20) NOT NULL DEFAULT 'UNLOCKED',
  locked_at timestamptz,
  locked_by uuid,
  result_publication_date date,
  school_id uuid NOT NULL,
  sequence_number integer NOT NULL DEFAULT 0,
  start_date date NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'PLANNED',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_academic_years_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_academic_years UNIQUE (id, tenant_id, school_id),
  CHECK (lock_status IN ('UNLOCKED', 'LOCKED')),
  CHECK (status IN ('PLANNED', 'ACTIVE', 'CLOSED', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_academic_years_tenant ON school.academic_years (tenant_id);

CREATE TABLE IF NOT EXISTS school.academic_year_campuses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_year_id uuid NOT NULL,
  campus_id uuid NOT NULL,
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
CREATE INDEX IF NOT EXISTS idx_academic_year_campuses_tenant ON school.academic_year_campuses (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_academic_year_campus ON school.academic_year_campuses (tenant_id, academic_year_id, campus_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_academic_year_campus_current ON school.academic_year_campuses (tenant_id, academic_year_id, campus_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.assessment_components (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assessment_definition_id uuid NOT NULL,
  code varchar(60) NOT NULL,
  display_order integer NOT NULL DEFAULT 0,
  maximum_score numeric(10,4) NOT NULL,
  name varchar(180) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  weight_percentage numeric(7,4) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_assessment_components_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (maximum_score > 0 AND weight_percentage BETWEEN 0 AND 100 AND display_order >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_assessment_components_tenant ON school.assessment_components (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_assessment_components_definition_tenant ON school.assessment_components (assessment_definition_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.assessment_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_term_id uuid NOT NULL,
  academic_year_id uuid NOT NULL,
  assessment_type_id uuid,
  code varchar(60) NOT NULL,
  course_offering_id uuid NOT NULL,
  grading_scale_id uuid,
  maximum_score numeric(10,4) NOT NULL,
  name varchar(180) NOT NULL,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  weight_percentage numeric(7,4) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_assessment_definitions_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_assessment_definitions UNIQUE (id, tenant_id, school_id, academic_year_id, course_offering_id),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'CLOSED', 'CANCELLED')),
  CHECK (maximum_score > 0 AND weight_percentage BETWEEN 0 AND 100),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_assessment_definitions_tenant ON school.assessment_definitions (tenant_id);

CREATE TABLE IF NOT EXISTS school.assessment_results (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assessment_component_id uuid,
  assessment_schedule_id uuid NOT NULL,
  course_offering_id uuid NOT NULL,
  grade_code varchar(40),
  graded_at timestamptz NOT NULL,
  graded_by uuid NOT NULL,
  maximum_score numeric(10,4) NOT NULL,
  published_at timestamptz,
  remarks text,
  score numeric(10,4) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  student_enrollment_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'VERIFIED', 'PUBLISHED', 'VOID')),
  CHECK (maximum_score > 0 AND score BETWEEN 0 AND maximum_score),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_assessment_results_tenant ON school.assessment_results (tenant_id);

CREATE TABLE IF NOT EXISTS school.assessment_schedules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assessment_definition_id uuid NOT NULL,
  class_group_id uuid NOT NULL,
  ends_at timestamptz NOT NULL,
  room_id uuid,
  starts_at timestamptz NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'PLANNED',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_assessment_schedules_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('PLANNED', 'OPEN', 'COMPLETED', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_assessment_schedules_tenant ON school.assessment_schedules (tenant_id);

CREATE TABLE IF NOT EXISTS school.assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  course_offering_id uuid NOT NULL,
  description text,
  due_at timestamptz,
  maximum_score numeric(10,4) NOT NULL,
  published_at timestamptz,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  teacher_staff_id uuid NOT NULL,
  title varchar(200) NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_assignments_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('DRAFT', 'PUBLISHED', 'CLOSED', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_assignments_tenant ON school.assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_assignments_offering_tenant ON school.assignments (course_offering_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_assignments_teacher_tenant ON school.assignments (teacher_staff_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.attendance_corrections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attendance_record_id uuid NOT NULL,
  corrected_at timestamptz NOT NULL,
  corrected_by uuid NOT NULL,
  new_status varchar(20) NOT NULL,
  previous_status varchar(20) NOT NULL,
  reason text,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'APPLIED',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('PENDING', 'APPLIED', 'REJECTED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_corrections_tenant ON school.attendance_corrections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_attendance_corrections_record_tenant ON school.attendance_corrections (attendance_record_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.attendance_evidence (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attendance_record_id uuid NOT NULL,
  captured_at timestamptz NOT NULL,
  evidence_json jsonb NOT NULL,
  evidence_type varchar(20) NOT NULL,
  source_reference_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (evidence_type IN ('CAMERA', 'GPS', 'DEVICE', 'DOCUMENT', 'MANUAL_NOTE')),
  CHECK (status IN ('ACTIVE', 'INVALIDATED', 'REDACTED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_evidence_tenant ON school.attendance_evidence (tenant_id);

CREATE TABLE IF NOT EXISTS school.attendance_records (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attendance_date date NOT NULL,
  attendance_session_id uuid NOT NULL,
  class_group_id uuid NOT NULL,
  course_offering_id uuid,
  evidence_json jsonb,
  marked_at timestamptz NOT NULL,
  marked_by uuid NOT NULL,
  minutes_late integer NOT NULL DEFAULT 0,
  minutes_present integer NOT NULL DEFAULT 0,
  notes text,
  source varchar(20) NOT NULL DEFAULT 'MANUAL',
  status_code varchar(20) NOT NULL,
  student_enrollment_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_attendance_records_id_tenant UNIQUE (id, tenant_id),
  CHECK (source IN ('MANUAL', 'IMPORT', 'CAMERA', 'DEVICE', 'API')),
  CHECK (status_code IN ('PRESENT', 'ABSENT', 'LATE', 'LEAVE', 'EXCUSED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_records_tenant ON school.attendance_records (tenant_id);

CREATE TABLE IF NOT EXISTS school.attendance_sessions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_term_id uuid,
  academic_year_id uuid NOT NULL,
  class_group_id uuid NOT NULL,
  course_offering_id uuid,
  ends_at timestamptz,
  locked_at timestamptz,
  locked_by uuid,
  school_id uuid NOT NULL,
  session_date date NOT NULL,
  session_type varchar(20) NOT NULL,
  starts_at timestamptz NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'OPEN',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_attendance_sessions_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_attendance_sessions UNIQUE (id, tenant_id, school_id, academic_year_id, class_group_id),
  CHECK (session_type IN ('DAILY', 'PERIOD', 'EXAMINATION')),
  CHECK (status IN ('PLANNED', 'OPEN', 'LOCKED', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_attendance_sessions_tenant ON school.attendance_sessions (tenant_id);

CREATE TABLE IF NOT EXISTS school.cameras (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  campus_id uuid,
  location varchar(250),
  name varchar(180) NOT NULL,
  privacy_classification varchar(30) NOT NULL DEFAULT 'RESTRICTED_CHILD_DATA',
  provider_camera_reference varchar(180) NOT NULL,
  provider_id uuid,
  retention_days integer NOT NULL DEFAULT 30,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  stream_secret_reference varchar(500),
  vehicle_id uuid,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_school_scope_cameras_tenant UNIQUE (id, tenant_id),
  CHECK (privacy_classification IN ('INTERNAL', 'RESTRICTED', 'RESTRICTED_CHILD_DATA')),
  CHECK (status IN ('ACTIVE', 'OFFLINE', 'MAINTENANCE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_cameras_tenant ON school.cameras (tenant_id);

CREATE TABLE IF NOT EXISTS school.camera_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  camera_id uuid NOT NULL,
  captured_at timestamptz NOT NULL,
  confidence numeric(7,6),
  consent_basis varchar(120),
  event_type varchar(30) NOT NULL,
  media_file_id uuid,
  privacy_classification varchar(30) NOT NULL DEFAULT 'RESTRICTED_CHILD_DATA',
  redaction_status varchar(20) NOT NULL DEFAULT 'PENDING',
  retention_until timestamptz NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'NEW',
  student_id uuid,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_camera_events_id_tenant UNIQUE (id, tenant_id),
  CHECK (event_type IN ('MOTION', 'PERSON', 'FACE_MATCH', 'SAFETY', 'MANUAL')),
  CHECK (privacy_classification IN ('INTERNAL', 'RESTRICTED', 'RESTRICTED_CHILD_DATA')),
  CHECK (redaction_status IN ('PENDING', 'NOT_REQUIRED', 'REDACTED', 'FAILED')),
  CHECK (status IN ('NEW', 'REVIEWED', 'DISMISSED', 'RETAINED', 'DELETED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_camera_events_tenant ON school.camera_events (tenant_id);

CREATE TABLE IF NOT EXISTS school.camera_reviews (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  camera_event_id uuid NOT NULL,
  decision varchar(20) NOT NULL,
  notes text,
  reviewed_at timestamptz NOT NULL,
  reviewed_by uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (decision IN ('CONFIRMED', 'DISMISSED', 'ESCALATED', 'REDACT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_camera_reviews_tenant ON school.camera_reviews (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_camera_reviews_event_tenant ON school.camera_reviews (camera_event_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.campuses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address_id uuid,
  code varchar(64) NOT NULL,
  contact_email varchar(254),
  contact_phone varchar(40),
  effective_from date NOT NULL,
  effective_to date,
  geofence_radius_meters integer,
  is_main boolean NOT NULL DEFAULT false,
  latitude numeric(10,7),
  longitude numeric(10,7),
  name varchar(200) NOT NULL,
  principal_staff_id uuid,
  school_id uuid NOT NULL,
  short_name varchar(80),
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  timezone varchar(80) NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_campuses_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_campuses UNIQUE (id, tenant_id, school_id),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'CLOSED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_campuses_tenant ON school.campuses (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_campus_code ON school.campuses (tenant_id, school_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_school_campus_code_current ON school.campuses (tenant_id, school_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.class_groups (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_term_id uuid,
  academic_year_id uuid NOT NULL,
  campus_id uuid,
  capacity integer,
  code varchar(50) NOT NULL,
  curriculum_id uuid,
  default_room_id uuid,
  end_date date,
  grade_level_id uuid NOT NULL,
  homeroom_teacher_staff_id uuid,
  instruction_language_id uuid,
  name varchar(150) NOT NULL,
  school_id uuid NOT NULL,
  section_label varchar(20),
  shift_id uuid,
  start_date date NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_class_groups_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_class_groups UNIQUE (id, tenant_id, school_id, academic_year_id),
  CHECK (status IN ('PLANNED', 'ACTIVE', 'CLOSED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_class_groups_tenant ON school.class_groups (tenant_id);

CREATE TABLE IF NOT EXISTS school.class_group_staff_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  class_group_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  is_primary boolean NOT NULL DEFAULT false,
  role_type_id uuid,
  staff_profile_id uuid NOT NULL,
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
CREATE INDEX IF NOT EXISTS idx_class_group_staff_assignments_tenant ON school.class_group_staff_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_group_staff_group_tenant ON school.class_group_staff_assignments (class_group_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_group_staff_staff_tenant ON school.class_group_staff_assignments (staff_profile_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.course_offerings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_term_id uuid,
  academic_year_id uuid NOT NULL,
  attendance_policy_id uuid,
  campus_id uuid,
  capacity integer,
  class_group_id uuid,
  code varchar(60) NOT NULL,
  curriculum_subject_id uuid,
  delivery_mode varchar(20) NOT NULL DEFAULT 'IN_PERSON',
  end_date date,
  grading_scale_id uuid,
  instruction_language_id uuid,
  primary_teacher_staff_id uuid,
  school_id uuid NOT NULL,
  start_date date NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  subject_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_course_offerings_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_course_offerings UNIQUE (id, tenant_id, school_id, academic_year_id),
  CHECK (delivery_mode IN ('IN_PERSON', 'ONLINE', 'HYBRID')),
  CHECK (status IN ('PLANNED', 'ACTIVE', 'COMPLETED', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_course_offerings_tenant ON school.course_offerings (tenant_id);

CREATE TABLE IF NOT EXISTS school.course_offering_class_groups (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  class_group_id uuid NOT NULL,
  course_offering_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_course_offering_class_groups_tenant ON school.course_offering_class_groups (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_offering_class_group ON school.course_offering_class_groups (tenant_id, course_offering_id, class_group_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_offering_class_group_current ON school.course_offering_class_groups (tenant_id, course_offering_id, class_group_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.course_offering_teachers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  course_offering_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  is_primary boolean NOT NULL DEFAULT false,
  role_type_id uuid,
  staff_profile_id uuid NOT NULL,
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
CREATE INDEX IF NOT EXISTS idx_course_offering_teachers_tenant ON school.course_offering_teachers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_offering_teachers_offering_tenant ON school.course_offering_teachers (course_offering_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_offering_teachers_staff_tenant ON school.course_offering_teachers (staff_profile_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.curricula (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_year_id uuid NOT NULL,
  code varchar(60) NOT NULL,
  education_board_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  grade_level_id uuid NOT NULL,
  name varchar(180) NOT NULL,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  version_number integer NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_curricula_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_curricula UNIQUE (id, tenant_id, school_id),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'RETIRED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_curricula_tenant ON school.curricula (tenant_id);

CREATE TABLE IF NOT EXISTS school.curriculum_subjects (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  credits numeric(8,2),
  curriculum_id uuid NOT NULL,
  display_order integer NOT NULL DEFAULT 0,
  is_mandatory boolean NOT NULL DEFAULT true,
  minimum_passing_percentage numeric(7,4),
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  subject_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  weekly_periods integer,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_curriculum_subjects_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_curriculum_subjects_tenant ON school.curriculum_subjects (tenant_id);

CREATE TABLE IF NOT EXISTS school.gps_devices (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  last_seen_at timestamptz,
  provider_device_reference varchar(160) NOT NULL,
  provider_id uuid,
  school_id uuid NOT NULL,
  secret_reference varchar(500),
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_gps_devices_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('ACTIVE', 'OFFLINE', 'REVOKED', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_gps_devices_tenant ON school.gps_devices (tenant_id);

CREATE TABLE IF NOT EXISTS school.gps_positions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accuracy_meters numeric(8,3),
  captured_at timestamptz NOT NULL,
  gps_device_id uuid NOT NULL,
  heading_degrees numeric(8,3),
  latitude numeric(10,7) NOT NULL,
  longitude numeric(10,7) NOT NULL,
  provider_payload jsonb,
  quality_status varchar(20) NOT NULL DEFAULT 'ACCEPTED',
  speed_kph numeric(8,3),
  trip_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_gps_positions_id_tenant UNIQUE (id, tenant_id),
  CHECK (quality_status IN ('ACCEPTED', 'STALE', 'IMPOSSIBLE', 'REJECTED')),
  CHECK (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180 AND (accuracy_meters IS NULL OR accuracy_meters >= 0) AND (speed_kph IS NULL OR speed_kph >= 0)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_gps_positions_tenant ON school.gps_positions (tenant_id);

CREATE TABLE IF NOT EXISTS school.grade_levels (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  age_validation_mode varchar(20) NOT NULL DEFAULT 'ADVISORY',
  code varchar(40) NOT NULL,
  display_order integer NOT NULL DEFAULT 0,
  education_board_id uuid,
  education_stage_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  maximum_age_months integer,
  minimum_age_months integer,
  name varchar(120) NOT NULL,
  promotion_target_grade_level_id uuid,
  school_id uuid NOT NULL,
  sequence_number integer NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_grade_levels_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_grade_levels UNIQUE (id, tenant_id, school_id),
  CHECK (age_validation_mode IN ('DISABLED', 'ADVISORY', 'ENFORCED')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_grade_levels_tenant ON school.grade_levels (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_school_grade_level ON school.grade_levels (tenant_id, school_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_school_grade_level_current ON school.grade_levels (tenant_id, school_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.grading_scales (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(60) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  name varchar(180) NOT NULL,
  scale_type varchar(20) NOT NULL,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_grading_scales_id_tenant UNIQUE (id, tenant_id),
  CHECK (scale_type IN ('LETTER', 'PERCENTAGE', 'POINT', 'DESCRIPTOR')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_grading_scales_tenant ON school.grading_scales (tenant_id);

CREATE TABLE IF NOT EXISTS school.grading_scale_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  display_order integer NOT NULL DEFAULT 0,
  grade_code varchar(40) NOT NULL,
  grade_point numeric(10,4),
  grading_scale_id uuid NOT NULL,
  is_passing boolean NOT NULL DEFAULT true,
  label varchar(100) NOT NULL,
  maximum_score numeric(10,4) NOT NULL,
  minimum_score numeric(10,4) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (minimum_score >= 0 AND maximum_score >= minimum_score AND display_order >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_grading_scale_entries_tenant ON school.grading_scale_entries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_grading_entries_scale_tenant ON school.grading_scale_entries (grading_scale_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.guardians (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address_id uuid,
  auth_user_id uuid,
  date_of_birth date,
  email varchar(254),
  employer_name varchar(200),
  first_name varchar(100) NOT NULL,
  identity_verification_status varchar(20) NOT NULL DEFAULT 'PENDING',
  last_name varchar(100) NOT NULL,
  middle_name varchar(100),
  occupation varchar(120),
  phone varchar(32),
  preferred_communication_channel varchar(20) NOT NULL DEFAULT 'EMAIL',
  preferred_language_code varchar(16),
  profile_photo_file_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_guardians_id_tenant UNIQUE (id, tenant_id),
  CHECK (identity_verification_status IN ('PENDING', 'VERIFIED', 'REJECTED', 'EXPIRED')),
  CHECK (preferred_communication_channel IN ('EMAIL', 'SMS', 'PUSH', 'WHATSAPP', 'PHONE')),
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'BLOCKED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_guardians_tenant ON school.guardians (tenant_id);

CREATE TABLE IF NOT EXISTS school.incidents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  camera_event_id uuid,
  campus_id uuid,
  category_id uuid,
  description text,
  gps_position_id uuid,
  occurred_at timestamptz NOT NULL,
  school_id uuid NOT NULL,
  severity varchar(20) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'OPEN',
  student_id uuid,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_incidents_id_tenant UNIQUE (id, tenant_id),
  CHECK (severity IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL')),
  CHECK (status IN ('OPEN', 'INVESTIGATING', 'RESOLVED', 'CLOSED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_incidents_tenant ON school.incidents (tenant_id);

CREATE TABLE IF NOT EXISTS school.incident_timeline_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_id uuid,
  event_at timestamptz NOT NULL,
  event_type varchar(60) NOT NULL,
  incident_id uuid NOT NULL,
  metadata_json jsonb,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_incident_timeline_events_tenant ON school.incident_timeline_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_incident_events_incident_tenant ON school.incident_timeline_events (incident_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.period_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  campus_id uuid,
  code varchar(40) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  end_time time NOT NULL,
  name varchar(100) NOT NULL,
  period_index integer NOT NULL,
  period_type varchar(20) NOT NULL DEFAULT 'INSTRUCTION',
  school_id uuid NOT NULL,
  start_time time NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_period_definitions_id_tenant UNIQUE (id, tenant_id),
  CHECK (period_type IN ('INSTRUCTION', 'BREAK', 'ASSEMBLY', 'LUNCH', 'ACTIVITY')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_period_definitions_tenant ON school.period_definitions (tenant_id);

CREATE TABLE IF NOT EXISTS school.pickup_authorizations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  authorized_guardian_id uuid,
  authorized_name varchar(200) NOT NULL,
  authorized_phone varchar(32),
  expires_at timestamptz NOT NULL,
  granted_at timestamptz,
  granting_guardian_id uuid NOT NULL,
  relationship_type_id uuid,
  revoked_at timestamptz,
  school_id uuid NOT NULL,
  starts_at timestamptz NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'USED', 'EXPIRED', 'REVOKED')),
  CHECK (expires_at > starts_at AND (revoked_at IS NULL OR revoked_at >= granted_at)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_pickup_authorizations_tenant ON school.pickup_authorizations (tenant_id);

CREATE TABLE IF NOT EXISTS school.report_cards (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_term_id uuid NOT NULL,
  academic_year_id uuid NOT NULL,
  overall_grade_code varchar(40),
  overall_score numeric(10,4),
  published_at timestamptz,
  published_by uuid,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  student_enrollment_id uuid NOT NULL,
  summary text,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_report_cards_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('DRAFT', 'VERIFIED', 'PUBLISHED', 'REVOKED')),
  CHECK (overall_score IS NULL OR overall_score >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_report_cards_tenant ON school.report_cards (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_report_cards_enrollment_tenant ON school.report_cards (student_enrollment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_report_cards_year_tenant ON school.report_cards (academic_year_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_report_cards_term_tenant ON school.report_cards (academic_term_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.report_card_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  course_offering_id uuid NOT NULL,
  display_order integer NOT NULL DEFAULT 0,
  grade_code varchar(40),
  maximum_score numeric(10,4),
  report_card_id uuid NOT NULL,
  score numeric(10,4),
  teacher_remarks text,
  term_subject_result_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK ((score IS NULL OR (score >= 0 AND maximum_score IS NOT NULL AND score <= maximum_score)) AND display_order >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_report_card_lines_tenant ON school.report_card_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_report_lines_card_tenant ON school.report_card_lines (report_card_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_report_lines_offering_tenant ON school.report_card_lines (course_offering_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_report_lines_term_result_tenant ON school.report_card_lines (term_subject_result_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.rooms (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accessibility_features_json jsonb,
  building varchar(120),
  campus_id uuid NOT NULL,
  capacity integer NOT NULL DEFAULT 0,
  code varchar(64) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  floor varchar(40),
  latitude numeric(10,7),
  longitude numeric(10,7),
  name varchar(200) NOT NULL,
  room_type_id uuid,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_rooms_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_rooms UNIQUE (id, tenant_id, school_id),
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'MAINTENANCE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_rooms_tenant ON school.rooms (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_room_code ON school.rooms (tenant_id, campus_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_room_code_current ON school.rooms (tenant_id, campus_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.safety_audits (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(100) NOT NULL,
  actor_id uuid NOT NULL,
  metadata_json jsonb,
  resource_id uuid NOT NULL,
  resource_type varchar(100) NOT NULL,
  school_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_safety_audits_tenant ON school.safety_audits (tenant_id);

CREATE TABLE IF NOT EXISTS school.schools (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(64) NOT NULL,
  contact_email varchar(254),
  contact_phone varchar(40),
  default_currency_id uuid NOT NULL,
  default_language_code varchar(16) NOT NULL,
  default_timezone varchar(80) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  legal_name varchar(240),
  logo_file_id uuid,
  name varchar(200) NOT NULL,
  primary_address_id uuid,
  registration_number varchar(120),
  school_type_id uuid,
  short_name varchar(80),
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  website_url varchar(500),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_schools_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'CLOSED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_schools_tenant ON school.schools (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_school_code ON school.schools (tenant_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.board_affiliations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  affiliation_number varchar(120),
  education_board_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  grade_level_from_id uuid,
  grade_level_to_id uuid,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'SUSPENDED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_school_board_affiliations_tenant ON school.board_affiliations (tenant_id);

CREATE TABLE IF NOT EXISTS school.notification_deliveries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  attempt_count integer NOT NULL DEFAULT 0,
  channel varchar(20) NOT NULL,
  delivered_at timestamptz,
  intent_id uuid NOT NULL,
  last_error_code varchar(120),
  last_error_message text,
  next_attempt_at timestamptz,
  notification_id uuid,
  queued_at timestamptz,
  recipient_id uuid NOT NULL,
  school_id uuid NOT NULL,
  send_job_id uuid,
  status varchar(24) NOT NULL DEFAULT 'PENDING',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (channel IN ('EMAIL', 'SMS', 'PUSH', 'IN_APP')),
  CHECK (status IN ('PENDING', 'PROCESSING', 'QUEUED', 'DELIVERED', 'SKIPPED', 'RETRY', 'DEAD_LETTER')),
  CHECK (attempt_count >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_school_notification_deliveries_tenant ON school.notification_deliveries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_notification_deliveries_intent_tenant ON school.notification_deliveries (intent_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.notification_intents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  event_type varchar(100) NOT NULL,
  payload_json jsonb NOT NULL,
  recipient_id uuid NOT NULL,
  recipient_type varchar(40) NOT NULL,
  resource_id uuid NOT NULL,
  resource_type varchar(100) NOT NULL,
  school_id uuid NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'PENDING',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_school_notification_intents_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('PENDING', 'PROCESSING', 'DISPATCHED', 'PARTIAL_FAILURE', 'NO_RECIPIENTS', 'FAILED')),
  CHECK (jsonb_typeof(payload_json) = 'object'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_school_notification_intents_tenant ON school.notification_intents (tenant_id);

CREATE TABLE IF NOT EXISTS school.product_eligibility_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_year_id uuid,
  class_group_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  gender_id uuid,
  grade_level_id uuid,
  is_mandatory boolean NOT NULL DEFAULT false,
  maximum_quantity integer,
  minimum_quantity integer,
  priority integer NOT NULL DEFAULT 100,
  rule_type varchar(30) NOT NULL DEFAULT 'ALLOWED',
  school_id uuid NOT NULL,
  shopping_category_id varchar(36),
  shopping_product_id varchar(36) NOT NULL,
  shopping_store_id varchar(36) NOT NULL,
  shopping_variant_id varchar(36),
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (rule_type IN ('ALLOWED', 'REQUIRED', 'RESTRICTED')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK ((minimum_quantity IS NULL OR minimum_quantity >= 0) AND (maximum_quantity IS NULL OR maximum_quantity >= COALESCE(minimum_quantity, 0)) AND (effective_to IS NULL OR effective_to > effective_from) AND priority >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_school_product_eligibility_rules_tenant ON school.product_eligibility_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_product_rules_school_tenant ON school.product_eligibility_rules (school_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_product_rules_year_tenant ON school.product_eligibility_rules (academic_year_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_product_rules_grade_tenant ON school.product_eligibility_rules (grade_level_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_product_rules_group_tenant ON school.product_eligibility_rules (class_group_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.role_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  auth_user_id uuid NOT NULL,
  ends_at timestamptz,
  role_id uuid NOT NULL,
  school_id uuid NOT NULL,
  scope_id uuid NOT NULL,
  scope_type varchar(20) NOT NULL,
  staff_profile_id uuid,
  starts_at timestamptz NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (scope_type IN ('SCHOOL', 'CAMPUS', 'CLASS_GROUP', 'COURSE_OFFERING')),
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'REVOKED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_school_role_assignments_tenant ON school.role_assignments (tenant_id);

CREATE TABLE IF NOT EXISTS school.shopping_order_links (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount_minor_snapshot bigint NOT NULL DEFAULT 0,
  currency_code_snapshot varchar(3) NOT NULL,
  fulfillment_status_snapshot varchar(40) NOT NULL,
  guardian_auth_user_id uuid,
  payment_status_snapshot varchar(40) NOT NULL,
  school_id uuid NOT NULL,
  shopping_order_id varchar(36) NOT NULL,
  shopping_order_status_snapshot varchar(40) NOT NULL,
  source_event_id varchar(160) NOT NULL,
  source_event_version integer NOT NULL,
  source_order_version bigint NOT NULL,
  source_updated_at timestamptz NOT NULL,
  student_id uuid NOT NULL,
  synced_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (amount_minor_snapshot >= 0 AND source_event_version > 0 AND source_order_version >= 0 AND char_length(currency_code_snapshot) = 3),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_school_shopping_order_links_tenant ON school.shopping_order_links (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_order_links_school_tenant ON school.shopping_order_links (school_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_order_links_student_tenant ON school.shopping_order_links (student_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_school_shopping_order ON school.shopping_order_links (tenant_id, shopping_order_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_school_order_event ON school.shopping_order_links (tenant_id, source_event_id);

CREATE TABLE IF NOT EXISTS school.staff_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  auth_user_id uuid,
  display_name_snapshot varchar(250) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  email_snapshot varchar(254),
  employee_id uuid,
  phone_snapshot varchar(32),
  school_id uuid NOT NULL,
  staff_category_id uuid,
  staff_number varchar(80) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_staff_profiles_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_staff_profiles UNIQUE (id, tenant_id, school_id),
  CHECK (status IN ('ACTIVE', 'INACTIVE', 'SUSPENDED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_staff_profiles_tenant ON school.staff_profiles (tenant_id);

CREATE TABLE IF NOT EXISTS school.students (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  auth_user_id uuid,
  birth_country_id uuid,
  date_of_birth date,
  display_name varchar(250) NOT NULL,
  first_name varchar(100) NOT NULL,
  gender_id uuid,
  last_name varchar(100) NOT NULL,
  medical_alert_flag boolean NOT NULL DEFAULT false,
  middle_name varchar(100),
  nationality_country_id uuid,
  preferred_language_code varchar(16),
  preferred_name varchar(150),
  profile_photo_file_id uuid,
  profile_status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_record_number varchar(80) NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_students_id_tenant UNIQUE (id, tenant_id),
  CHECK (profile_status IN ('DRAFT', 'ACTIVE', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_students_tenant ON school.students (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_student_record_number ON school.students (tenant_id, student_record_number) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_student_record_number_current ON school.students (tenant_id, student_record_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.student_admissions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  admission_academic_year_id uuid NOT NULL,
  admission_application_id uuid,
  admission_date date NOT NULL,
  admission_number varchar(80) NOT NULL,
  admission_sequence integer,
  admission_source_id uuid,
  admission_type_id uuid,
  admitted_grade_level_id uuid NOT NULL,
  campus_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  fee_category_id uuid,
  previous_board_id uuid,
  previous_grade_level varchar(80),
  previous_school_name varchar(250),
  scholarship_category_id uuid,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_category_id uuid,
  student_id uuid NOT NULL,
  transfer_certificate_number varchar(120),
  version bigint NOT NULL DEFAULT 0,
  withdrawal_date date,
  withdrawal_reason_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_student_admissions_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_student_admissions UNIQUE (id, tenant_id, school_id, student_id),
  CHECK (status IN ('PENDING', 'ACTIVE', 'WITHDRAWN', 'REJECTED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_student_admissions_tenant ON school.student_admissions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_school_admission_number ON school.student_admissions (tenant_id, school_id, admission_number) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_school_admission_number_current ON school.student_admissions (tenant_id, school_id, admission_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.student_allergies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allergen varchar(200) NOT NULL,
  reaction text,
  response_plan text,
  severity varchar(20) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (severity IN ('MILD', 'MODERATE', 'SEVERE', 'LIFE_THREATENING')),
  CHECK (status IN ('ACTIVE', 'RESOLVED', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_student_allergies_tenant ON school.student_allergies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_student_allergies_student_tenant ON school.student_allergies (student_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.student_course_enrollments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  course_offering_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  enrollment_status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_enrollment_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (enrollment_status IN ('PLANNED', 'ACTIVE', 'COMPLETED', 'DROPPED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_student_course_enrollments_tenant ON school.student_course_enrollments (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_student_course_enrollment ON school.student_course_enrollments (tenant_id, student_enrollment_id, course_offering_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.student_enrollments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_year_id uuid NOT NULL,
  campus_id uuid,
  class_group_id uuid NOT NULL,
  class_roll_number varchar(40),
  curriculum_id uuid,
  end_date date,
  enrollment_date date NOT NULL,
  enrollment_number varchar(80) NOT NULL,
  enrollment_type varchar(24) NOT NULL DEFAULT 'REGULAR',
  exit_reason_id uuid,
  instruction_language_id uuid,
  promoted_to_enrollment_id uuid,
  promotion_from_enrollment_id uuid,
  promotion_status varchar(24),
  school_id uuid NOT NULL,
  start_date date NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_admission_id uuid NOT NULL,
  student_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_student_enrollments_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_student_enrollments UNIQUE (id, tenant_id, school_id, student_id, academic_year_id),
  CONSTRAINT uq_school_scope_student_enrollments_school UNIQUE (id, tenant_id, school_id),
  CONSTRAINT uq_school_scope_student_enrollments_school_year UNIQUE (id, tenant_id, school_id, academic_year_id),
  CHECK (enrollment_type IN ('REGULAR', 'TRANSFER', 'REPEAT', 'EXCHANGE')),
  CHECK (status IN ('PLANNED', 'ACTIVE', 'COMPLETED', 'WITHDRAWN', 'CANCELLED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_student_enrollments_tenant ON school.student_enrollments (tenant_id);

CREATE TABLE IF NOT EXISTS school.student_guardians (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  can_consent boolean NOT NULL DEFAULT false,
  can_pick_up boolean NOT NULL DEFAULT false,
  can_receive_notifications boolean NOT NULL DEFAULT true,
  can_view_academics boolean NOT NULL DEFAULT true,
  can_view_finance boolean NOT NULL DEFAULT false,
  effective_from date NOT NULL,
  effective_to date,
  emergency_priority integer,
  guardian_id uuid NOT NULL,
  has_legal_custody boolean NOT NULL DEFAULT false,
  is_emergency_contact boolean NOT NULL DEFAULT false,
  is_primary boolean NOT NULL DEFAULT false,
  relationship_type_id uuid NOT NULL,
  revoked_at timestamptz,
  student_id uuid NOT NULL,
  verification_status varchar(20) NOT NULL DEFAULT 'PENDING',
  verified_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (verification_status IN ('PENDING', 'VERIFIED', 'REJECTED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_student_guardians_tenant ON school.student_guardians (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_student_guardian ON school.student_guardians (tenant_id, student_id, guardian_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.student_health_conditions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  care_instructions text,
  condition_name varchar(200) NOT NULL,
  diagnosed_on date,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'MANAGED', 'RESOLVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_student_health_conditions_tenant ON school.student_health_conditions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_student_conditions_student_tenant ON school.student_health_conditions (student_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.student_medical_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  blood_group_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  emergency_notes text,
  primary_physician_name varchar(200),
  primary_physician_phone varchar(32),
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_student_medical_profiles_tenant ON school.student_medical_profiles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_student_medical_student_tenant ON school.student_medical_profiles (student_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.student_medications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  dosage varchar(120),
  ends_on date,
  instructions text,
  medication_name varchar(200) NOT NULL,
  starts_on date NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'COMPLETED', 'DISCONTINUED')),
  CHECK (ends_on IS NULL OR ends_on >= starts_on),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_student_medications_tenant ON school.student_medications (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_student_medications_student_tenant ON school.student_medications (student_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.subjects (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assessment_required boolean NOT NULL DEFAULT true,
  attendance_required boolean NOT NULL DEFAULT true,
  code varchar(50) NOT NULL,
  default_credit_value numeric(8,2),
  description text,
  effective_from date NOT NULL,
  effective_to date,
  grading_scale_id uuid,
  name varchar(150) NOT NULL,
  school_id uuid NOT NULL,
  short_name varchar(40),
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  subject_group_id uuid,
  subject_type_id uuid,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_subjects_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_subjects UNIQUE (id, tenant_id, school_id),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subjects_tenant ON school.subjects (tenant_id);

CREATE TABLE IF NOT EXISTS school.submissions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assignment_id uuid NOT NULL,
  content_json jsonb,
  file_id uuid,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  student_enrollment_id uuid NOT NULL,
  submitted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'SUBMITTED', 'LATE', 'RETURNED', 'GRADED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_submissions_tenant ON school.submissions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_submissions_assignment_tenant ON school.submissions (assignment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_submissions_enrollment_tenant ON school.submissions (student_enrollment_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.teacher_remarks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  body text,
  course_offering_id uuid,
  published_at timestamptz,
  remark_type_id uuid,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  student_enrollment_id uuid NOT NULL,
  teacher_staff_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  visibility varchar(20) NOT NULL DEFAULT 'STAFF',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('DRAFT', 'PUBLISHED', 'ARCHIVED')),
  CHECK (visibility IN ('PRIVATE', 'STAFF', 'GUARDIAN', 'STUDENT')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_teacher_remarks_tenant ON school.teacher_remarks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_teacher_remarks_enrollment_tenant ON school.teacher_remarks (student_enrollment_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.term_subject_results (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_term_id uuid NOT NULL,
  course_offering_id uuid NOT NULL,
  grade_code varchar(40),
  maximum_score numeric(10,4),
  remarks text,
  score numeric(10,4),
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  student_enrollment_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_term_subject_results_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('DRAFT', 'VERIFIED', 'PUBLISHED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_term_subject_results_tenant ON school.term_subject_results (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_term_results_enrollment_tenant ON school.term_subject_results (student_enrollment_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_term_results_offering_tenant ON school.term_subject_results (course_offering_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.timetable_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  class_group_id uuid NOT NULL,
  course_offering_id uuid NOT NULL,
  day_of_week integer NOT NULL,
  end_time time NOT NULL,
  period_definition_id uuid,
  recurrence_rule varchar(500),
  room_id uuid,
  start_time time NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  teacher_staff_id uuid,
  timetable_version_id uuid NOT NULL,
  valid_from date NOT NULL,
  valid_to date,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'CANCELLED', 'SUPERSEDED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_timetable_entries_tenant ON school.timetable_entries (tenant_id);

CREATE TABLE IF NOT EXISTS school.timetable_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  academic_term_id uuid,
  academic_year_id uuid NOT NULL,
  campus_id uuid,
  code varchar(60) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  published_at timestamptz,
  published_by uuid,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  version_number integer NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_timetable_versions_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('DRAFT', 'PUBLISHED', 'RETIRED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_timetable_versions_tenant ON school.timetable_versions (tenant_id);

CREATE TABLE IF NOT EXISTS school.transport_rider_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  default_vehicle_id uuid,
  drop_route_stop_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  notes text,
  pickup_route_stop_id uuid,
  rider_type varchar(20) NOT NULL,
  route_id uuid NOT NULL,
  school_id uuid NOT NULL,
  staff_profile_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  student_enrollment_id uuid,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (rider_type IN ('STUDENT', 'STAFF')),
  CHECK (status IN ('ACTIVE', 'SUSPENDED', 'ENDED')),
  CHECK (
    (rider_type = 'STUDENT' AND student_enrollment_id IS NOT NULL AND staff_profile_id IS NULL)
    OR (rider_type = 'STAFF' AND staff_profile_id IS NOT NULL AND student_enrollment_id IS NULL)
),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transport_rider_assignments_tenant ON school.transport_rider_assignments (tenant_id);

CREATE TABLE IF NOT EXISTS school.transport_routes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  campus_id uuid,
  code varchar(60) NOT NULL,
  name varchar(180) NOT NULL,
  route_type varchar(20) NOT NULL,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_transport_routes_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_transport_routes UNIQUE (id, tenant_id, school_id),
  CHECK (route_type IN ('PICKUP', 'DROPOFF', 'BIDIRECTIONAL')),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transport_routes_tenant ON school.transport_routes (tenant_id);

CREATE TABLE IF NOT EXISTS school.transport_route_stops (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  dwell_seconds integer NOT NULL DEFAULT 0,
  route_id uuid NOT NULL,
  scheduled_dropoff_time time,
  scheduled_pickup_time time,
  sequence integer NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  stop_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_transport_route_stops_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('ACTIVE', 'SKIPPED', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transport_route_stops_tenant ON school.transport_route_stops (tenant_id);

CREATE TABLE IF NOT EXISTS school.transport_stops (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address_id uuid,
  code varchar(60) NOT NULL,
  geofence_radius_meters integer NOT NULL DEFAULT 100,
  latitude numeric(10,7) NOT NULL,
  longitude numeric(10,7) NOT NULL,
  name varchar(180) NOT NULL,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_transport_stops_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_transport_stops UNIQUE (id, tenant_id, school_id),
  CHECK (status IN ('ACTIVE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transport_stops_tenant ON school.transport_stops (tenant_id);

CREATE TABLE IF NOT EXISTS school.transport_trips (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  direction varchar(20) NOT NULL,
  driver_staff_id uuid NOT NULL,
  ended_at timestamptz,
  route_id uuid NOT NULL,
  school_id uuid NOT NULL,
  started_at timestamptz,
  status varchar(20) NOT NULL DEFAULT 'PLANNED',
  trip_date date NOT NULL,
  vehicle_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_transport_trips_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_transport_trips UNIQUE (id, tenant_id, school_id),
  CHECK (direction IN ('PICKUP', 'DROPOFF')),
  CHECK (status IN ('PLANNED', 'BOARDING', 'IN_PROGRESS', 'COMPLETED', 'CANCELLED')),
  CHECK (ended_at IS NULL OR started_at IS NULL OR ended_at >= started_at),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transport_trips_tenant ON school.transport_trips (tenant_id);

CREATE TABLE IF NOT EXISTS school.trip_exceptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  details_json jsonb,
  event_at timestamptz NOT NULL,
  exception_type varchar(30) NOT NULL,
  resolved_at timestamptz,
  resolved_by uuid,
  route_stop_id uuid,
  status varchar(20) NOT NULL DEFAULT 'OPEN',
  trip_id uuid NOT NULL,
  trip_rider_id uuid,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (exception_type IN ('LATE', 'MISSED_STOP', 'NO_SHOW', 'ROUTE_DEVIATION', 'DEVICE_OFFLINE', 'SAFETY')),
  CHECK (status IN ('OPEN', 'ACKNOWLEDGED', 'RESOLVED', 'DISMISSED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trip_exceptions_tenant ON school.trip_exceptions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_trip_exceptions_trip_tenant ON school.trip_exceptions (trip_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.trip_riders (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  boarding_status varchar(20) NOT NULL DEFAULT 'PENDING',
  dropoff_status varchar(24) NOT NULL DEFAULT 'PENDING',
  dropped_at timestamptz,
  guardian_id uuid,
  picked_up_at timestamptz,
  rider_type varchar(20) NOT NULL,
  route_stop_id uuid NOT NULL,
  school_id uuid NOT NULL,
  staff_profile_id uuid,
  student_enrollment_id uuid,
  trip_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_trip_riders_id_tenant UNIQUE (id, tenant_id),
  CHECK (boarding_status IN ('PENDING', 'BOARDED', 'MISSED', 'CANCELLED')),
  CHECK (dropoff_status IN ('PENDING', 'DROPPED', 'RETAINED', 'RETURNED_TO_SCHOOL', 'CANCELLED')),
  CHECK (rider_type IN ('STUDENT', 'STAFF')),
  CHECK (
    (rider_type = 'STUDENT' AND student_enrollment_id IS NOT NULL AND staff_profile_id IS NULL)
    OR (rider_type = 'STAFF' AND staff_profile_id IS NOT NULL AND student_enrollment_id IS NULL)
),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trip_riders_tenant ON school.trip_riders (tenant_id);

CREATE TABLE IF NOT EXISTS school.trip_rider_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(30) NOT NULL,
  actor_id uuid NOT NULL,
  event_at timestamptz NOT NULL,
  gps_position_id uuid,
  notes text,
  route_stop_id uuid,
  school_id uuid NOT NULL,
  trip_id uuid NOT NULL,
  trip_rider_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (action IN ('PICKED_UP', 'DROPPED', 'SKIPPED', 'RETURNED_TO_SCHOOL', 'EXCEPTION')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trip_rider_events_tenant ON school.trip_rider_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_trip_rider_events_trip_tenant ON school.trip_rider_events (trip_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_trip_rider_events_rider_tenant ON school.trip_rider_events (trip_rider_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.trip_stop_progress (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  arrived_at timestamptz,
  departed_at timestamptz,
  position_id uuid,
  route_stop_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'PENDING',
  trip_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('PENDING', 'APPROACHING', 'ARRIVED', 'DEPARTED', 'SKIPPED')),
  CHECK (departed_at IS NULL OR arrived_at IS NULL OR departed_at >= arrived_at),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trip_stop_progress_tenant ON school.trip_stop_progress (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_trip_progress_trip_tenant ON school.trip_stop_progress (trip_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_trip_progress_stop_tenant ON school.trip_stop_progress (route_stop_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.trip_tracking_sessions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  driver_staff_id uuid NOT NULL,
  ended_at timestamptz,
  gps_device_id uuid NOT NULL,
  last_position_at timestamptz,
  started_at timestamptz NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  trip_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('ACTIVE', 'STALE', 'ENDED', 'REVOKED')),
  CHECK (ended_at IS NULL OR ended_at >= started_at),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trip_tracking_sessions_tenant ON school.trip_tracking_sessions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_tracking_sessions_trip_tenant ON school.trip_tracking_sessions (trip_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_tracking_sessions_device_tenant ON school.trip_tracking_sessions (gps_device_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.vehicles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  capacity integer NOT NULL,
  code varchar(60) NOT NULL,
  gps_device_id uuid,
  registration_number varchar(80) NOT NULL,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  vehicle_type_id uuid,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_vehicles_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_school_scope_vehicles UNIQUE (id, tenant_id, school_id),
  CHECK (status IN ('ACTIVE', 'MAINTENANCE', 'INACTIVE')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_vehicles_tenant ON school.vehicles (tenant_id);

CREATE TABLE IF NOT EXISTS school.visitors (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  campus_id uuid NOT NULL,
  checked_in_at timestamptz NOT NULL,
  checked_out_at timestamptz,
  full_name varchar(200) NOT NULL,
  host_staff_id uuid,
  identity_document_file_id uuid,
  phone varchar(32),
  purpose varchar(500) NOT NULL,
  retention_until timestamptz NOT NULL,
  school_id uuid NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'CHECKED_IN',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('EXPECTED', 'CHECKED_IN', 'CHECKED_OUT', 'DENIED')),
  CHECK (checked_out_at IS NULL OR checked_out_at >= checked_in_at),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_visitors_tenant ON school.visitors (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_visitors_campus_tenant ON school.visitors (campus_id, tenant_id);

CREATE TABLE IF NOT EXISTS school.partner_capability_installations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  capabilities jsonb NOT NULL DEFAULT '[]',
  idempotency_key varchar(180) NOT NULL,
  limits jsonb NOT NULL DEFAULT '{}',
  offer_version_ref uuid NOT NULL,
  partner_ref varchar(160) NOT NULL,
  snapshot_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  subscription_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  activated_at timestamptz,
  revision_id uuid,
  supersedes_id uuid,
  CHECK (status IN ('active', 'suspended')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_school_partner_capability_installations_tenant ON school.partner_capability_installations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_school_partner_capability_installation ON school.partner_capability_installations (tenant_id, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS school.first_run_setups (
  id uuid PRIMARY KEY,
  tenant_id uuid,
  idempotency_key varchar(200) NOT NULL,
  request_digest text NOT NULL,
  school_id uuid NOT NULL,
  campus_id uuid NOT NULL,
  academic_year_id uuid NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_school_first_run_setups_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_school_first_run_setups_legacy_key UNIQUE (tenant_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_school_first_run_setups_school ON school.first_run_setups (school_id);
CREATE INDEX IF NOT EXISTS idx_school_first_run_setups_campus ON school.first_run_setups (campus_id);
CREATE INDEX IF NOT EXISTS idx_school_first_run_setups_year ON school.first_run_setups (academic_year_id);
CREATE INDEX IF NOT EXISTS idx_school_first_run_setups_tenant ON school.first_run_setups (tenant_id);
CREATE INDEX IF NOT EXISTS idx_school_first_run_setups_created ON school.first_run_setups (created_at, tenant_id);
