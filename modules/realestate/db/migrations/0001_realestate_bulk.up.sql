-- Pilot OSS DDL for realestate: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS realestate;

CREATE TABLE IF NOT EXISTS realestate.buildings (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  project_id varchar(36) NOT NULL,
  code varchar(80) NOT NULL,
  name varchar(200) NOT NULL,
  building_type varchar(80) NOT NULL DEFAULT 'tower',
  floor_count integer NOT NULL DEFAULT 0,
  unit_count integer NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'draft',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_buildings_building_type ON realestate.buildings (building_type);
CREATE INDEX IF NOT EXISTS idx_realestate_buildings_code ON realestate.buildings (code);
CREATE INDEX IF NOT EXISTS idx_realestate_buildings_project_id ON realestate.buildings (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_buildings_status ON realestate.buildings (status);
CREATE INDEX IF NOT EXISTS idx_realestate_buildings_tenant_id ON realestate.buildings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_buildings_created_at ON realestate.buildings (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_buildings_updated_at ON realestate.buildings (updated_at);

CREATE TABLE IF NOT EXISTS realestate.buyers (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  lead_id varchar(36),
  full_name varchar(200) NOT NULL,
  email varchar(255),
  phone varchar(40) NOT NULL,
  kyc_status varchar(40) NOT NULL DEFAULT 'not_started',
  pan varchar(20),
  address varchar(1000),
  status varchar(40) NOT NULL DEFAULT 'active',
  normalized_email varchar(255),
  normalized_phone varchar(40),
  public_pending boolean NOT NULL DEFAULT false,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_email ON realestate.buyers (email);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_kyc_status ON realestate.buyers (kyc_status);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_lead_id ON realestate.buyers (lead_id);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_phone ON realestate.buyers (phone);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_status ON realestate.buyers (status);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_tenant_id ON realestate.buyers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_created_at ON realestate.buyers (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_updated_at ON realestate.buyers (updated_at);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_normalized_email ON realestate.buyers (normalized_email);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_normalized_phone ON realestate.buyers (normalized_phone);
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_public_pending ON realestate.buyers (public_pending);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_buyers_public_pending_phone ON realestate.buyers (tenant_id, normalized_phone) WHERE public_pending = true AND status = 'inactive' AND normalized_phone <> '';
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_active_normalized_phone ON realestate.buyers (tenant_id, normalized_phone) WHERE status = 'active' AND normalized_phone <> '';
CREATE INDEX IF NOT EXISTS idx_realestate_buyers_active_normalized_email ON realestate.buyers (tenant_id, normalized_email) WHERE status = 'active' AND normalized_email <> '';
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_buyers_active_normalized_email ON realestate.buyers (tenant_id, normalized_email) WHERE status = 'active' AND normalized_email <> '';
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_buyers_active_normalized_phone ON realestate.buyers (tenant_id, normalized_phone) WHERE status = 'active' AND normalized_phone <> '';

CREATE TABLE IF NOT EXISTS realestate.floors (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  project_id varchar(36) NOT NULL,
  building_id varchar(36) NOT NULL,
  code varchar(80) NOT NULL,
  name varchar(160) NOT NULL,
  level_no integer NOT NULL DEFAULT 0,
  unit_count integer NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'active',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_floors_building_id ON realestate.floors (building_id);
CREATE INDEX IF NOT EXISTS idx_realestate_floors_code ON realestate.floors (code);
CREATE INDEX IF NOT EXISTS idx_realestate_floors_level_no ON realestate.floors (level_no);
CREATE INDEX IF NOT EXISTS idx_realestate_floors_project_id ON realestate.floors (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_floors_status ON realestate.floors (status);
CREATE INDEX IF NOT EXISTS idx_realestate_floors_tenant_id ON realestate.floors (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_floors_created_at ON realestate.floors (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_floors_updated_at ON realestate.floors (updated_at);

CREATE TABLE IF NOT EXISTS realestate.leads (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  website_id varchar(36),
  project_id varchar(36),
  listing_id varchar(36),
  name varchar(200) NOT NULL,
  email varchar(255),
  phone varchar(40) NOT NULL,
  source varchar(80) NOT NULL DEFAULT 'website',
  intent varchar(80),
  budget_cents bigint NOT NULL DEFAULT 0,
  currency_code varchar(8) NOT NULL DEFAULT 'INR',
  status varchar(40) NOT NULL DEFAULT 'new',
  notes text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_intent ON realestate.leads (intent);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_listing_id ON realestate.leads (listing_id);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_phone ON realestate.leads (phone);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_project_id ON realestate.leads (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_source ON realestate.leads (source);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_status ON realestate.leads (status);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_tenant_id ON realestate.leads (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_website_id ON realestate.leads (website_id);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_created_at ON realestate.leads (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_leads_updated_at ON realestate.leads (updated_at);

CREATE TABLE IF NOT EXISTS realestate.listings (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  website_id varchar(36) NOT NULL,
  project_id varchar(36) NOT NULL,
  unit_id varchar(36) NOT NULL,
  slug varchar(180) NOT NULL,
  title varchar(255) NOT NULL,
  summary varchar(500),
  description text,
  display_price_cents bigint NOT NULL DEFAULT 0,
  currency_code varchar(8) NOT NULL DEFAULT 'INR',
  is_featured boolean NOT NULL DEFAULT false,
  status varchar(40) NOT NULL DEFAULT 'draft',
  published_at varchar(40),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_is_featured ON realestate.listings (is_featured);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_project_id ON realestate.listings (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_slug ON realestate.listings (slug);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_status ON realestate.listings (status);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_tenant_id ON realestate.listings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_unit_id ON realestate.listings (unit_id);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_website_id ON realestate.listings (website_id);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_created_at ON realestate.listings (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_listings_updated_at ON realestate.listings (updated_at);

CREATE TABLE IF NOT EXISTS realestate.projects (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  website_id varchar(36),
  code varchar(80) NOT NULL,
  name varchar(255) NOT NULL,
  developer_name varchar(200),
  project_type varchar(80) NOT NULL DEFAULT 'residential',
  country varchar(80),
  state varchar(120),
  city varchar(120),
  locality varchar(160),
  address_line1 varchar(255),
  latitude varchar(40),
  longitude varchar(40),
  rera_number varchar(120),
  launch_date varchar(40),
  possession_date varchar(40),
  status varchar(40) NOT NULL DEFAULT 'draft',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_city ON realestate.projects (city);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_code ON realestate.projects (code);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_locality ON realestate.projects (locality);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_project_type ON realestate.projects (project_type);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_rera_number ON realestate.projects (rera_number);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_status ON realestate.projects (status);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_tenant_id ON realestate.projects (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_website_id ON realestate.projects (website_id);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_created_at ON realestate.projects (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_projects_updated_at ON realestate.projects (updated_at);

CREATE TABLE IF NOT EXISTS realestate.property_media (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  owner_type varchar(40) NOT NULL,
  owner_id varchar(36) NOT NULL,
  media_type varchar(40) NOT NULL,
  url varchar(1000) NOT NULL,
  alt_text varchar(255),
  sort_order integer NOT NULL DEFAULT 0,
  is_primary boolean NOT NULL DEFAULT false,
  status varchar(40) NOT NULL DEFAULT 'active',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_is_primary ON realestate.property_media (is_primary);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_media_type ON realestate.property_media (media_type);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_owner_id ON realestate.property_media (owner_id);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_owner_type ON realestate.property_media (owner_type);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_sort_order ON realestate.property_media (sort_order);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_status ON realestate.property_media (status);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_tenant_id ON realestate.property_media (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_created_at ON realestate.property_media (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_property_media_updated_at ON realestate.property_media (updated_at);

CREATE TABLE IF NOT EXISTS realestate.reservations (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  project_id varchar(36) NOT NULL,
  unit_id varchar(36) NOT NULL,
  buyer_id varchar(36) NOT NULL,
  reference_number varchar(80) NOT NULL,
  reservation_amount_cents bigint NOT NULL DEFAULT 0,
  currency_code varchar(8) NOT NULL DEFAULT 'INR',
  reserved_at varchar(40),
  expires_at varchar(40),
  payment_status varchar(40) NOT NULL DEFAULT 'pending',
  status varchar(40) NOT NULL DEFAULT 'pending',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_buyer_id ON realestate.reservations (buyer_id);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_expires_at ON realestate.reservations (expires_at);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_payment_status ON realestate.reservations (payment_status);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_project_id ON realestate.reservations (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_reference_number ON realestate.reservations (reference_number);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_reserved_at ON realestate.reservations (reserved_at);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_status ON realestate.reservations (status);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_tenant_id ON realestate.reservations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_unit_id ON realestate.reservations (unit_id);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_created_at ON realestate.reservations (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_reservations_updated_at ON realestate.reservations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_reservations_active_unit ON realestate.reservations (tenant_id, unit_id) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS realestate.units (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  project_id varchar(36) NOT NULL,
  building_id varchar(36) NOT NULL,
  floor_id varchar(36) NOT NULL,
  unit_no varchar(80) NOT NULL,
  unit_type varchar(80) NOT NULL DEFAULT 'apartment',
  bhk_type varchar(40),
  carpet_area_sqft integer NOT NULL DEFAULT 0,
  builtup_area_sqft integer NOT NULL DEFAULT 0,
  super_builtup_area_sqft integer NOT NULL DEFAULT 0,
  base_price_cents bigint NOT NULL DEFAULT 0,
  currency_code varchar(8) NOT NULL DEFAULT 'INR',
  facing varchar(40),
  status varchar(40) NOT NULL DEFAULT 'draft',
  reservation_amount_cents bigint NOT NULL DEFAULT 0,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_units_bhk_type ON realestate.units (bhk_type);
CREATE INDEX IF NOT EXISTS idx_realestate_units_building_id ON realestate.units (building_id);
CREATE INDEX IF NOT EXISTS idx_realestate_units_floor_id ON realestate.units (floor_id);
CREATE INDEX IF NOT EXISTS idx_realestate_units_project_id ON realestate.units (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_units_status ON realestate.units (status);
CREATE INDEX IF NOT EXISTS idx_realestate_units_tenant_id ON realestate.units (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_units_unit_no ON realestate.units (unit_no);
CREATE INDEX IF NOT EXISTS idx_realestate_units_unit_type ON realestate.units (unit_type);
CREATE INDEX IF NOT EXISTS idx_realestate_units_created_at ON realestate.units (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_units_updated_at ON realestate.units (updated_at);

CREATE TABLE IF NOT EXISTS realestate.websites (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  handle varchar(120) NOT NULL,
  domain varchar(255),
  theme varchar(80),
  primary_color varchar(40),
  contact_email varchar(255),
  contact_phone varchar(40),
  seo_description varchar(500),
  status varchar(40) NOT NULL DEFAULT 'draft',
  published_at varchar(40),
  lead_capture_enabled boolean NOT NULL DEFAULT FALSE,
  site_id varchar(36),
  site_sync_status varchar(32) NOT NULL DEFAULT 'unlinked',
  scope varchar(20) NOT NULL DEFAULT 'company',
  project_id varchar(36),
  CHECK (site_sync_status IN ('unlinked', 'provisioning', 'linked', 'failed')),
  CHECK (scope IN ('company', 'project')),
  CHECK ((scope = 'project' AND project_id IS NOT NULL) OR (scope = 'company' AND project_id IS NULL)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_websites_handle ON realestate.websites (handle);
CREATE INDEX IF NOT EXISTS idx_realestate_websites_status ON realestate.websites (status);
CREATE INDEX IF NOT EXISTS idx_realestate_websites_tenant_id ON realestate.websites (tenant_id);
  -- folded unique index uniq_realestate_websites_domain into constraint uq_realestate_websites_domain
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_realestate_websites_domain') THEN ALTER TABLE realestate.websites ADD CONSTRAINT uq_realestate_websites_domain UNIQUE (domain); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_realestate_websites_created_at ON realestate.websites (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_websites_updated_at ON realestate.websites (updated_at);
CREATE INDEX IF NOT EXISTS idx_realestate_websites_site_id ON realestate.websites (site_id);
CREATE INDEX IF NOT EXISTS idx_realestate_websites_site_sync_status ON realestate.websites (site_sync_status);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_websites_site_id ON realestate.websites (site_id) WHERE NULLIF(site_id, '') IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_realestate_websites_scope ON realestate.websites (scope);
CREATE INDEX IF NOT EXISTS idx_realestate_websites_project_id ON realestate.websites (project_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_websites_project_id ON realestate.websites (project_id) WHERE project_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS realestate.public_rate_limits (
  id uuid PRIMARY KEY,
  legacy_id bigserial,
  website_id varchar(36) NOT NULL,
  ip_address varchar(64) NOT NULL,
  operation varchar(80) NOT NULL,
  window_start timestamptz NOT NULL,
  count integer NOT NULL DEFAULT 0,
  CONSTRAINT uq_realestate_public_rate_limits_legacy_key UNIQUE (legacy_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
  -- folded unique index uniq_realestate_public_rate_limits_window into constraint uq_realestate_public_rate_limits_ip_address_operation_website_id_window_start
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_realestate_public_rate_limits_ip_address_operation_website_id_window_start') THEN ALTER TABLE realestate.public_rate_limits ADD CONSTRAINT uq_realestate_public_rate_limits_ip_address_operation_website_id_window_start UNIQUE (website_id, ip_address, operation, window_start); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_realestate_public_rate_limits_website ON realestate.public_rate_limits (website_id);
CREATE INDEX IF NOT EXISTS idx_realestate_public_rate_limits_created_at ON realestate.public_rate_limits (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_public_rate_limits_updated_at ON realestate.public_rate_limits (updated_at);

CREATE TABLE IF NOT EXISTS realestate.idempotency_keys (
  id uuid PRIMARY KEY,
  legacy_id bigserial,
  operation varchar(120) NOT NULL,
  owner_type varchar(80) NOT NULL,
  owner_id varchar(36) NOT NULL,
  idempotency_key varchar(255) NOT NULL,
  request_hash varchar(128) NOT NULL,
  status varchar(40) NOT NULL,
  response_status integer NOT NULL DEFAULT 0,
  response_body jsonb,
  expires_at timestamptz NOT NULL,
  CONSTRAINT uq_realestate_idempotency_keys_legacy_key UNIQUE (legacy_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
  -- folded unique index uniq_realestate_idempotency_keys_owner into constraint uq_realestate_idempotency_keys_idempotency_key_operation_owner_id_owner_type
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_realestate_idempotency_keys_idempotency_key_operation_owner_id_owner_type') THEN ALTER TABLE realestate.idempotency_keys ADD CONSTRAINT uq_realestate_idempotency_keys_idempotency_key_operation_owner_id_owner_type UNIQUE (operation, owner_type, owner_id, idempotency_key); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_realestate_idempotency_keys_expires_at ON realestate.idempotency_keys (expires_at);
CREATE INDEX IF NOT EXISTS idx_realestate_idempotency_keys_created_at ON realestate.idempotency_keys (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_idempotency_keys_updated_at ON realestate.idempotency_keys (updated_at);

CREATE TABLE IF NOT EXISTS realestate.workflow_events (
  id uuid PRIMARY KEY,
  legacy_id bigserial,
  tenant_id uuid NOT NULL,
  resource_type varchar(80) NOT NULL,
  resource_id varchar(36) NOT NULL,
  event_type varchar(120) NOT NULL,
  previous_status varchar(40),
  new_status varchar(40),
  actor_id varchar(36),
  owner_event_id varchar(36),
  request_id varchar(128),
  request_digest varchar(64),
  idempotency_key_digest varchar(64),
  owner_fact_digest varchar(64),
  payload_digest varchar(64),
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(metadata_json) = 'object'),
  CONSTRAINT uq_realestate_workflow_events_legacy_key UNIQUE (legacy_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_workflow_events_resource ON realestate.workflow_events (tenant_id, resource_type, resource_id, created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_workflow_events_type ON realestate.workflow_events (tenant_id, event_type, created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_workflow_events_created_at ON realestate.workflow_events (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_workflow_events_updated_at ON realestate.workflow_events (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_workflow_events_owner_event ON realestate.workflow_events (tenant_id, owner_event_id) WHERE owner_event_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS realestate.lead_conversions (
  id uuid PRIMARY KEY,
  legacy_id bigserial,
  tenant_id uuid NOT NULL,
  lead_id varchar(36) NOT NULL,
  buyer_id varchar(36) NOT NULL,
  conversion_reference varchar(120) NOT NULL,
  response_body jsonb NOT NULL,
  CONSTRAINT uq_realestate_lead_conversions_legacy_key UNIQUE (legacy_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_lead_conversions_reference ON realestate.lead_conversions (tenant_id, lead_id, conversion_reference);
CREATE INDEX IF NOT EXISTS idx_realestate_lead_conversions_buyer_id ON realestate.lead_conversions (tenant_id, buyer_id);
CREATE INDEX IF NOT EXISTS idx_realestate_lead_conversions_created_at ON realestate.lead_conversions (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_lead_conversions_updated_at ON realestate.lead_conversions (updated_at);

CREATE TABLE IF NOT EXISTS realestate.sale_payment_terms (
  id uuid PRIMARY KEY,
  row_version bigint NOT NULL DEFAULT 1,
  tenant_id uuid NOT NULL,
  booking_amount numeric(24,8) NOT NULL DEFAULT 0,
  code varchar(64) NOT NULL,
  currency_code varchar(3) NOT NULL,
  current_version integer NOT NULL DEFAULT 0,
  name varchar(255) NOT NULL,
  plan_type varchar(32) NOT NULL,
  project_id uuid NOT NULL,
  reservation_id uuid,
  sale_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  total_amount numeric(24,8) NOT NULL,
  unit_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  customer_ref varchar(255) NOT NULL,
  CONSTRAINT uq_realestate_sale_payment_terms_code_sale_id_tenant_id UNIQUE (tenant_id, sale_id, code),
  CHECK (plan_type IN ('time_bound', 'construction_linked', 'hybrid')),
  CHECK (status IN ('draft', 'published', 'superseded', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sale_payment_terms_work ON realestate.sale_payment_terms (tenant_id, status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_sale_payment_terms_tenant ON realestate.sale_payment_terms (tenant_id);

CREATE TABLE IF NOT EXISTS realestate.sale_payment_term_versions (
  id uuid PRIMARY KEY,
  row_version bigint NOT NULL DEFAULT 1,
  tenant_id uuid NOT NULL,
  booking_amount numeric(24,8) NOT NULL DEFAULT 0,
  cancellation_policy varchar(64) NOT NULL,
  currency_code varchar(3) NOT NULL,
  delay_policy varchar(64) NOT NULL,
  effective_from timestamptz NOT NULL,
  grace_days integer NOT NULL DEFAULT 0,
  payment_term_id uuid NOT NULL,
  prepayment_policy varchar(64) NOT NULL,
  published_at timestamptz NOT NULL,
  rounding_policy varchar(64) NOT NULL,
  tax_adjustment_policy varchar(64) NOT NULL,
  total_amount numeric(24,8) NOT NULL,
  transfer_policy varchar(64) NOT NULL,
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_realestate_sale_payment_term_versions_payment_term_id_tenant_id_version_number UNIQUE (tenant_id, payment_term_id, version_number),
  CHECK (rounding_policy IN ('currency_exponent_last_installment')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sale_payment_term_versions_tenant ON realestate.sale_payment_term_versions (tenant_id);

CREATE TABLE IF NOT EXISTS realestate.sale_payment_milestones (
  id uuid PRIMARY KEY,
  row_version bigint NOT NULL DEFAULT 1,
  tenant_id uuid NOT NULL,
  activation_mode varchar(16) NOT NULL DEFAULT 'auto',
  amount numeric(24,8),
  amount_type varchar(16) NOT NULL,
  due_at timestamptz,
  grace_days integer NOT NULL DEFAULT 0,
  name varchar(255) NOT NULL,
  percentage numeric(18,10),
  project_milestone_id uuid,
  sequence_no integer NOT NULL,
  term_version_id uuid NOT NULL,
  trigger_type varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  trigger_certification_id uuid,
  trigger_evidence_sha256 varchar(64),
  trigger_source_event_id uuid,
  trigger_state varchar(32) NOT NULL DEFAULT 'pending',
  triggered_at timestamptz,
  CONSTRAINT uq_realestate_sale_payment_milestones_sequence_no_tenant_id_term_version_id UNIQUE (tenant_id, term_version_id, sequence_no),
  CHECK ((amount_type='fixed' AND amount IS NOT NULL AND amount>=0 AND percentage IS NULL) OR (amount_type='percentage' AND percentage>0 AND percentage<=1 AND amount IS NULL)),
  CHECK ((trigger_type='fixed_date' AND due_at IS NOT NULL) OR (trigger_type='construction_certified' AND project_milestone_id IS NOT NULL) OR trigger_type IN ('booking','possession','registration')),
  CHECK (activation_mode IN ('auto', 'workflow')),
  CHECK (amount_type IN ('fixed', 'percentage')),
  CHECK (trigger_type IN ('booking', 'fixed_date', 'construction_certified', 'possession', 'registration')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sale_payment_milestones_project ON realestate.sale_payment_milestones (tenant_id, project_milestone_id) WHERE project_milestone_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_sale_payment_milestones_tenant ON realestate.sale_payment_milestones (tenant_id);

CREATE TABLE IF NOT EXISTS realestate.billing_plan_links (
  id uuid PRIMARY KEY,
  row_version bigint NOT NULL DEFAULT 1,
  tenant_id uuid NOT NULL,
  billing_plan_id uuid,
  failure_code varchar(64),
  reconciled_at timestamptz,
  result_digest varchar(64),
  source_event_id uuid NOT NULL,
  state varchar(32) NOT NULL,
  term_version_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_realestate_billing_plan_links_tenant_id_term_version_id UNIQUE (tenant_id, term_version_id),
  CONSTRAINT uq_realestate_billing_plan_links_source_event_id_tenant_id UNIQUE (tenant_id, source_event_id),
  CHECK (state IN ('pending', 'materialized', 'amended', 'failed', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plan_links_tenant ON realestate.billing_plan_links (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_billing_plan_links_term_version_id ON realestate.billing_plan_links (term_version_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS realestate.sale_payment_clearances (
  id uuid PRIMARY KEY,
  row_version bigint NOT NULL DEFAULT 1,
  tenant_id uuid NOT NULL,
  balance_digest varchar(64),
  billing_plan_id uuid NOT NULL,
  clearance_type varchar(32) NOT NULL,
  decided_at timestamptz,
  decision_id uuid,
  request_event_id uuid NOT NULL,
  sale_id uuid NOT NULL,
  status varchar(16) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_realestate_sale_payment_clearances_request_event_id_tenant_id UNIQUE (tenant_id, request_event_id),
  CHECK (clearance_type IN ('handover', 'registration', 'transfer', 'cancellation')),
  CHECK (status IN ('requested', 'approved', 'blocked')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sale_payment_clearances_work ON realestate.sale_payment_clearances (tenant_id, sale_id, status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_sale_payment_clearances_tenant ON realestate.sale_payment_clearances (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_sale_payment_clearances_request_event_id ON realestate.sale_payment_clearances (request_event_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS realestate.billing_plan_outcome_evidence (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  source_event_id uuid NOT NULL,
  event_type varchar(96) NOT NULL,
  billing_plan_id uuid,
  source_contract_id uuid NOT NULL,
  installment_id uuid,
  source_milestone_id uuid,
  outcome_status varchar(40) NOT NULL,
  result_digest char(64) NOT NULL,
  occurred_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_billing_plan_outcome_evidence_event UNIQUE (tenant_id, source_event_id),
  CHECK (outcome_status IN ('materialized','amended','cancelled','due','cleared','applied','compensated','reconciliation_required','failed')),
  CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_billing_plan_outcome_evidence_contract ON realestate.billing_plan_outcome_evidence (tenant_id, source_contract_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_billing_plan_outcome_evidence_installment ON realestate.billing_plan_outcome_evidence (tenant_id, installment_id) WHERE installment_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_billing_plan_outcome_evidence_purge ON realestate.billing_plan_outcome_evidence (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_billing_plan_outcome_evidence_created_at ON realestate.billing_plan_outcome_evidence (created_at, id);

CREATE TABLE IF NOT EXISTS realestate.partner_capability_installations (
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
CREATE INDEX IF NOT EXISTS idx_realestate_partner_capability_installations_tenant ON realestate.partner_capability_installations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_partner_capability_installation ON realestate.partner_capability_installations (tenant_id, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS realestate.first_run_setups (
  id uuid PRIMARY KEY,
  tenant_id varchar(36),
  idempotency_key varchar(200) NOT NULL,
  request_digest char(64) NOT NULL,
  website_id varchar(36) NOT NULL,
  project_id varchar(36),
  created_by varchar(64) NOT NULL,
  CONSTRAINT uq_realestate_first_run_setups_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_realestate_first_run_setups_legacy_key UNIQUE (tenant_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_first_run_setups_website ON realestate.first_run_setups (website_id);
CREATE INDEX IF NOT EXISTS idx_realestate_first_run_setups_project ON realestate.first_run_setups (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_first_run_setups_tenant ON realestate.first_run_setups (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_first_run_setups_created ON realestate.first_run_setups (created_at, tenant_id);

CREATE TABLE IF NOT EXISTS realestate.unit_holds (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id varchar(36) NOT NULL,
  unit_id varchar(36) NOT NULL,
  project_id varchar(36) NOT NULL,
  buyer_id varchar(36),
  lead_id varchar(36),
  status varchar(32) NOT NULL DEFAULT 'active',
  expires_at varchar(40) NOT NULL,
  converted_reservation_id varchar(36),
  CHECK (status IN ('active', 'expired', 'released', 'converted')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_created_at ON realestate.unit_holds (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_updated_at ON realestate.unit_holds (updated_at);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_tenant_unit ON realestate.unit_holds (tenant_id, unit_id);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_expires_at ON realestate.unit_holds (expires_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_unit_holds_active ON realestate.unit_holds (tenant_id, unit_id) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_buyer_id ON realestate.unit_holds (buyer_id);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_converted_reservation_id ON realestate.unit_holds (converted_reservation_id);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_lead_id ON realestate.unit_holds (lead_id);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_project_id ON realestate.unit_holds (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_status ON realestate.unit_holds (status);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_tenant_id ON realestate.unit_holds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_holds_unit_id ON realestate.unit_holds (unit_id);

CREATE TABLE IF NOT EXISTS realestate.unit_hold_events (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id varchar(36) NOT NULL,
  hold_id varchar(36) NOT NULL,
  previous_status varchar(32),
  new_status varchar(32) NOT NULL,
  reason varchar(500),
  CHECK (new_status IN ('active', 'expired', 'released', 'converted')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_hold_events_created_at ON realestate.unit_hold_events (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_hold_events_updated_at ON realestate.unit_hold_events (updated_at);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_hold_events_hold ON realestate.unit_hold_events (tenant_id, hold_id, created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_hold_events_hold_id ON realestate.unit_hold_events (hold_id);
CREATE INDEX IF NOT EXISTS idx_realestate_unit_hold_events_tenant_id ON realestate.unit_hold_events (tenant_id);

CREATE TABLE IF NOT EXISTS realestate.listing_versions (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id varchar(36) NOT NULL,
  listing_id varchar(36) NOT NULL,
  website_id varchar(36),
  project_id varchar(36),
  unit_id varchar(36),
  version_no int NOT NULL DEFAULT 1,
  title varchar(300),
  slug varchar(200),
  summary varchar(500),
  display_price_cents bigint NOT NULL DEFAULT 0,
  currency_code varchar(8),
  status varchar(32),
  published_at varchar(40),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_realestate_listing_versions_created_at ON realestate.listing_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_realestate_listing_versions_updated_at ON realestate.listing_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_realestate_listing_versions_listing ON realestate.listing_versions (tenant_id, listing_id, version_no);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_realestate_listing_versions_no ON realestate.listing_versions (tenant_id, listing_id, version_no);
CREATE INDEX IF NOT EXISTS idx_realestate_listing_versions_listing_id ON realestate.listing_versions (listing_id);
CREATE INDEX IF NOT EXISTS idx_realestate_listing_versions_project_id ON realestate.listing_versions (project_id);
CREATE INDEX IF NOT EXISTS idx_realestate_listing_versions_tenant_id ON realestate.listing_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_realestate_listing_versions_unit_id ON realestate.listing_versions (unit_id);
CREATE INDEX IF NOT EXISTS idx_realestate_listing_versions_website_id ON realestate.listing_versions (website_id);
