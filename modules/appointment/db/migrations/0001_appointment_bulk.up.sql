-- Pilot OSS DDL for appointment: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS appointment;

CREATE TABLE IF NOT EXISTS appointment.appointments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  appointment_number varchar(80) NOT NULL,
  capacity integer NOT NULL DEFAULT 1,
  ends_at timestamptz,
  metadata_json jsonb,
  notes text,
  payment_reference varchar(160),
  payment_required boolean NOT NULL DEFAULT false,
  series_id varchar(36),
  service_id varchar(36) NOT NULL,
  source varchar(40) NOT NULL DEFAULT 'admin',
  starts_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'pending',
  timezone varchar(80) NOT NULL DEFAULT 'UTC',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (source IN ('admin', 'public', 'portal', 'import')),
  CHECK (status IN ('pending', 'confirmed', 'checked_in', 'completed', 'cancelled', 'no_show')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointments_created_at ON appointment.appointments (created_at);
CREATE INDEX IF NOT EXISTS idx_appointments_deleted_at ON appointment.appointments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointments_ends_at ON appointment.appointments (ends_at);
CREATE INDEX IF NOT EXISTS idx_appointments_number ON appointment.appointments (appointment_number);
CREATE INDEX IF NOT EXISTS idx_appointments_payment_reference ON appointment.appointments (payment_reference);
CREATE INDEX IF NOT EXISTS idx_appointments_series_id ON appointment.appointments (series_id);
CREATE INDEX IF NOT EXISTS idx_appointments_service_id ON appointment.appointments (service_id);
CREATE INDEX IF NOT EXISTS idx_appointments_source ON appointment.appointments (source);
CREATE INDEX IF NOT EXISTS idx_appointments_starts_at ON appointment.appointments (starts_at);
CREATE INDEX IF NOT EXISTS idx_appointments_status ON appointment.appointments (status);
CREATE INDEX IF NOT EXISTS idx_appointments_tenant ON appointment.appointments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointments_tenant_id ON appointment.appointments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointments_updated_at ON appointment.appointments (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointments_tenant_id ON appointment.appointments (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  appointment_id varchar(36) NOT NULL,
  ends_at timestamptz,
  resource_id varchar(36) NOT NULL,
  starts_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'reserved',
  units integer NOT NULL DEFAULT 1,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('reserved', 'released')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_appointment_id ON appointment.allocations (appointment_id);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_created_at ON appointment.allocations (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_deleted_at ON appointment.allocations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_ends_at ON appointment.allocations (ends_at);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_resource_id ON appointment.allocations (resource_id);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_starts_at ON appointment.allocations (starts_at);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_status ON appointment.allocations (status);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_tenant ON appointment.allocations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_tenant_id ON appointment.allocations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_allocations_updated_at ON appointment.allocations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_allocations_tenant_id ON appointment.allocations (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.attendees (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  appointment_id varchar(36) NOT NULL,
  attendee_type varchar(40) NOT NULL DEFAULT 'customer',
  auth_user_id varchar(36),
  contact_snapshot jsonb NOT NULL,
  crm_contact_id varchar(36),
  email varchar(320),
  name varchar(200) NOT NULL,
  phone varchar(40),
  status varchar(40) NOT NULL DEFAULT 'booked',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (attendee_type IN ('customer', 'guest', 'staff')),
  CHECK (status IN ('booked', 'confirmed', 'checked_in', 'cancelled', 'no_show')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_appointment_id ON appointment.attendees (appointment_id);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_attendee_type ON appointment.attendees (attendee_type);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_auth_user_id ON appointment.attendees (auth_user_id);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_created_at ON appointment.attendees (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_crm_contact_id ON appointment.attendees (crm_contact_id);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_deleted_at ON appointment.attendees (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_email ON appointment.attendees (email);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_phone ON appointment.attendees (phone);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_status ON appointment.attendees (status);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_tenant ON appointment.attendees (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_tenant_id ON appointment.attendees (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_attendees_updated_at ON appointment.attendees (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_attendees_tenant_id ON appointment.attendees (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.series (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  ends_at timestamptz,
  occurrence_limit integer NOT NULL DEFAULT 1,
  recurrence_rule varchar(500) NOT NULL,
  service_id varchar(36) NOT NULL,
  starts_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'active',
  timezone varchar(80) NOT NULL DEFAULT 'UTC',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'completed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_series_created_at ON appointment.series (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_series_deleted_at ON appointment.series (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_series_ends_at ON appointment.series (ends_at);
CREATE INDEX IF NOT EXISTS idx_appointment_series_service_id ON appointment.series (service_id);
CREATE INDEX IF NOT EXISTS idx_appointment_series_starts_at ON appointment.series (starts_at);
CREATE INDEX IF NOT EXISTS idx_appointment_series_status ON appointment.series (status);
CREATE INDEX IF NOT EXISTS idx_appointment_series_tenant ON appointment.series (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_series_tenant_id ON appointment.series (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_series_updated_at ON appointment.series (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_series_tenant_id ON appointment.series (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.services (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  booking_mode varchar(40) NOT NULL DEFAULT 'auto_confirm',
  buffer_after_minutes integer NOT NULL DEFAULT 0,
  buffer_before_minutes integer NOT NULL DEFAULT 0,
  capacity integer NOT NULL DEFAULT 1,
  code varchar(80) NOT NULL,
  currency_code varchar(3) NOT NULL DEFAULT 'INR',
  description text,
  duration_minutes integer NOT NULL DEFAULT 30,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  payment_required boolean NOT NULL DEFAULT false,
  price_minor integer NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (booking_mode IN ('auto_confirm', 'approval_required')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_services_active ON appointment.services (active);
CREATE INDEX IF NOT EXISTS idx_appointment_services_booking_mode ON appointment.services (booking_mode);
CREATE INDEX IF NOT EXISTS idx_appointment_services_code ON appointment.services (code);
CREATE INDEX IF NOT EXISTS idx_appointment_services_created_at ON appointment.services (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_services_deleted_at ON appointment.services (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_services_tenant ON appointment.services (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_services_tenant_id ON appointment.services (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_services_updated_at ON appointment.services (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_services_tenant_id ON appointment.services (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.availability_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  effective_from timestamptz,
  effective_until timestamptz,
  end_time varchar(5) NOT NULL,
  resource_id varchar(36) NOT NULL,
  slot_interval_minutes integer NOT NULL DEFAULT 15,
  start_time varchar(5) NOT NULL,
  timezone varchar(80) NOT NULL DEFAULT 'UTC',
  weekday integer NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_active ON appointment.availability_rules (active);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_created_at ON appointment.availability_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_deleted_at ON appointment.availability_rules (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_effective_from ON appointment.availability_rules (effective_from);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_effective_until ON appointment.availability_rules (effective_until);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_resource_id ON appointment.availability_rules (resource_id);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_tenant ON appointment.availability_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_tenant_id ON appointment.availability_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_updated_at ON appointment.availability_rules (updated_at);
CREATE INDEX IF NOT EXISTS idx_appointment_availability_rules_weekday ON appointment.availability_rules (weekday);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_availability_rules_tenant_id ON appointment.availability_rules (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.blackout_periods (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  ends_at timestamptz,
  reason varchar(240),
  resource_id varchar(36) NOT NULL,
  starts_at timestamptz,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_blackout_periods_created_at ON appointment.blackout_periods (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_blackout_periods_deleted_at ON appointment.blackout_periods (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_blackout_periods_ends_at ON appointment.blackout_periods (ends_at);
CREATE INDEX IF NOT EXISTS idx_appointment_blackout_periods_resource_id ON appointment.blackout_periods (resource_id);
CREATE INDEX IF NOT EXISTS idx_appointment_blackout_periods_starts_at ON appointment.blackout_periods (starts_at);
CREATE INDEX IF NOT EXISTS idx_appointment_blackout_periods_tenant ON appointment.blackout_periods (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_blackout_periods_tenant_id ON appointment.blackout_periods (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_blackout_periods_updated_at ON appointment.blackout_periods (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_blackout_periods_tenant_id ON appointment.blackout_periods (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.reminder_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  channel varchar(40) NOT NULL DEFAULT 'email',
  minutes_before integer NOT NULL DEFAULT 60,
  name varchar(200) NOT NULL,
  service_id varchar(36),
  template_key varchar(160) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (channel IN ('email', 'sms', 'push', 'whatsapp')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_reminder_policies_active ON appointment.reminder_policies (active);
CREATE INDEX IF NOT EXISTS idx_appointment_reminder_policies_channel ON appointment.reminder_policies (channel);
CREATE INDEX IF NOT EXISTS idx_appointment_reminder_policies_created_at ON appointment.reminder_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_reminder_policies_deleted_at ON appointment.reminder_policies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_reminder_policies_service_id ON appointment.reminder_policies (service_id);
CREATE INDEX IF NOT EXISTS idx_appointment_reminder_policies_tenant ON appointment.reminder_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_reminder_policies_tenant_id ON appointment.reminder_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_reminder_policies_updated_at ON appointment.reminder_policies (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_reminder_policies_tenant_id ON appointment.reminder_policies (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.scheduling_resources (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  auth_user_id varchar(36),
  capacity integer NOT NULL DEFAULT 1,
  code varchar(80) NOT NULL,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  resource_type varchar(40) NOT NULL DEFAULT 'staff',
  timezone varchar(80) NOT NULL DEFAULT 'UTC',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (resource_type IN ('staff', 'room', 'equipment', 'virtual')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_resources_code ON appointment.scheduling_resources (code);
CREATE INDEX IF NOT EXISTS idx_appointment_scheduling_resources_active ON appointment.scheduling_resources (active);
CREATE INDEX IF NOT EXISTS idx_appointment_scheduling_resources_auth_user_id ON appointment.scheduling_resources (auth_user_id);
CREATE INDEX IF NOT EXISTS idx_appointment_scheduling_resources_created_at ON appointment.scheduling_resources (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_scheduling_resources_deleted_at ON appointment.scheduling_resources (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_scheduling_resources_resource_type ON appointment.scheduling_resources (resource_type);
CREATE INDEX IF NOT EXISTS idx_appointment_scheduling_resources_tenant ON appointment.scheduling_resources (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_scheduling_resources_tenant_id ON appointment.scheduling_resources (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_scheduling_resources_updated_at ON appointment.scheduling_resources (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_scheduling_resources_tenant_id ON appointment.scheduling_resources (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.service_resources (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  priority integer NOT NULL DEFAULT 0,
  required boolean NOT NULL DEFAULT true,
  resource_id varchar(36) NOT NULL,
  service_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_service_resources_created_at ON appointment.service_resources (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_service_resources_deleted_at ON appointment.service_resources (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_service_resources_resource_id ON appointment.service_resources (resource_id);
CREATE INDEX IF NOT EXISTS idx_appointment_service_resources_service_id ON appointment.service_resources (service_id);
CREATE INDEX IF NOT EXISTS idx_appointment_service_resources_tenant ON appointment.service_resources (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_service_resources_tenant_id ON appointment.service_resources (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_service_resources_updated_at ON appointment.service_resources (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_service_resources_tenant_id ON appointment.service_resources (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.slot_holds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  ends_at timestamptz,
  expires_at timestamptz,
  hold_token_hash varchar(128) NOT NULL,
  resource_id varchar(36) NOT NULL,
  service_id varchar(36) NOT NULL,
  starts_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'consumed', 'released', 'expired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_created_at ON appointment.slot_holds (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_deleted_at ON appointment.slot_holds (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_ends_at ON appointment.slot_holds (ends_at);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_expires_at ON appointment.slot_holds (expires_at);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_resource_id ON appointment.slot_holds (resource_id);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_service_id ON appointment.slot_holds (service_id);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_starts_at ON appointment.slot_holds (starts_at);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_status ON appointment.slot_holds (status);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_tenant ON appointment.slot_holds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_tenant_id ON appointment.slot_holds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_slot_holds_updated_at ON appointment.slot_holds (updated_at);
  -- folded unique index uniq_appointment_slot_holds_hold_token_hash into constraint uq_appointment_slot_holds_hold_token_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_appointment_slot_holds_hold_token_hash') THEN ALTER TABLE appointment.slot_holds ADD CONSTRAINT uq_appointment_slot_holds_hold_token_hash UNIQUE (hold_token_hash); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_slot_holds_tenant_id ON appointment.slot_holds (id, tenant_id);

CREATE TABLE IF NOT EXISTS appointment.waitlist_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  email varchar(320),
  name varchar(200) NOT NULL,
  offer_expires_at timestamptz,
  phone varchar(40),
  preferred_from timestamptz,
  preferred_until timestamptz,
  priority integer NOT NULL DEFAULT 0,
  resource_id varchar(36),
  service_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'waiting',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('waiting', 'offered', 'booked', 'expired', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_created_at ON appointment.waitlist_entries (created_at);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_deleted_at ON appointment.waitlist_entries (deleted_at);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_email ON appointment.waitlist_entries (email);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_offer_expires_at ON appointment.waitlist_entries (offer_expires_at);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_phone ON appointment.waitlist_entries (phone);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_preferred_from ON appointment.waitlist_entries (preferred_from);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_preferred_until ON appointment.waitlist_entries (preferred_until);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_priority ON appointment.waitlist_entries (priority);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_resource_id ON appointment.waitlist_entries (resource_id);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_service_id ON appointment.waitlist_entries (service_id);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_status ON appointment.waitlist_entries (status);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_tenant ON appointment.waitlist_entries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_tenant_id ON appointment.waitlist_entries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointment_waitlist_entries_updated_at ON appointment.waitlist_entries (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_appointment_waitlist_entries_tenant_id ON appointment.waitlist_entries (id, tenant_id);
