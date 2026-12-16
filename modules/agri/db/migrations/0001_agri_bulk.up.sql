-- Pilot OSS DDL for agri: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS agri;

CREATE TABLE IF NOT EXISTS agri.farms (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  location varchar(300),
  soil_type varchar(120),
  size_acres float8 NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'active',
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_farms_tenant_id ON agri.farms (tenant_id);
CREATE INDEX IF NOT EXISTS idx_farms_name ON agri.farms (name);
CREATE INDEX IF NOT EXISTS idx_farms_status ON agri.farms (status);
CREATE INDEX IF NOT EXISTS idx_farms_created_at ON agri.farms (created_at);
CREATE INDEX IF NOT EXISTS idx_farms_updated_at ON agri.farms (updated_at);

CREATE TABLE IF NOT EXISTS agri.fields (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  farm_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  area_acres float8 NOT NULL DEFAULT 0,
  crop_type varchar(120),
  irrigation_type varchar(120),
  soil_health varchar(120),
  status varchar(40) NOT NULL DEFAULT 'active',
  CHECK (status IN ('active', 'fallow', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fields_tenant_id ON agri.fields (tenant_id);
CREATE INDEX IF NOT EXISTS idx_fields_farm_id ON agri.fields (farm_id);
CREATE INDEX IF NOT EXISTS idx_fields_name ON agri.fields (name);
CREATE INDEX IF NOT EXISTS idx_fields_crop_type ON agri.fields (crop_type);
CREATE INDEX IF NOT EXISTS idx_fields_status ON agri.fields (status);
CREATE INDEX IF NOT EXISTS idx_fields_created_at ON agri.fields (created_at);
CREATE INDEX IF NOT EXISTS idx_fields_updated_at ON agri.fields (updated_at);

CREATE TABLE IF NOT EXISTS agri.livestock (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  farm_id varchar(36) NOT NULL,
  kind varchar(80) NOT NULL,
  breed varchar(120),
  head_count bigint NOT NULL DEFAULT 0,
  production varchar(120),
  health_state varchar(80) NOT NULL DEFAULT 'healthy',
  status varchar(40) NOT NULL DEFAULT 'active',
  CHECK (health_state IN ('healthy', 'watch', 'sick', 'quarantine', 'recovered', 'deceased')),
  CHECK (status IN ('active', 'inactive', 'sold', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_livestock_tenant_id ON agri.livestock (tenant_id);
CREATE INDEX IF NOT EXISTS idx_livestock_farm_id ON agri.livestock (farm_id);
CREATE INDEX IF NOT EXISTS idx_livestock_kind ON agri.livestock (kind);
CREATE INDEX IF NOT EXISTS idx_livestock_breed ON agri.livestock (breed);
CREATE INDEX IF NOT EXISTS idx_livestock_health_state ON agri.livestock (health_state);
CREATE INDEX IF NOT EXISTS idx_livestock_status ON agri.livestock (status);
CREATE INDEX IF NOT EXISTS idx_livestock_created_at ON agri.livestock (created_at);
CREATE INDEX IF NOT EXISTS idx_livestock_updated_at ON agri.livestock (updated_at);

CREATE TABLE IF NOT EXISTS agri.crop_plans (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  field_id varchar(36) NOT NULL,
  season_id varchar(36) NOT NULL,
  crop_type varchar(120) NOT NULL,
  planned_area_acres float8 NOT NULL DEFAULT 0,
  planned_start_date timestamptz,
  planned_end_date timestamptz,
  budget_amount float8 NOT NULL DEFAULT 0,
  expected_yield_amount float8 NOT NULL DEFAULT 0,
  actual_yield_amount float8 NOT NULL DEFAULT 0,
  missing_yield_reason varchar(240),
  status varchar(40) NOT NULL DEFAULT 'draft',
  CHECK (status IN ('draft', 'approved', 'in_progress', 'completed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crop_plans_crop_type ON agri.crop_plans (crop_type);
CREATE INDEX IF NOT EXISTS idx_crop_plans_field_id ON agri.crop_plans (field_id);
CREATE INDEX IF NOT EXISTS idx_crop_plans_season_id ON agri.crop_plans (season_id);
CREATE INDEX IF NOT EXISTS idx_crop_plans_status ON agri.crop_plans (status);
CREATE INDEX IF NOT EXISTS idx_crop_plans_tenant_id ON agri.crop_plans (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crop_plans_created_at ON agri.crop_plans (created_at);
CREATE INDEX IF NOT EXISTS idx_crop_plans_updated_at ON agri.crop_plans (updated_at);

CREATE TABLE IF NOT EXISTS agri.crop_seasons (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  farm_id varchar(36),
  name varchar(200) NOT NULL,
  start_date timestamptz NOT NULL,
  end_date timestamptz NOT NULL,
  purpose varchar(240),
  status varchar(40) NOT NULL DEFAULT 'planned',
  CHECK (status IN ('planned', 'active', 'completed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_crop_seasons_end_date ON agri.crop_seasons (end_date);
CREATE INDEX IF NOT EXISTS idx_crop_seasons_farm_id ON agri.crop_seasons (farm_id);
CREATE INDEX IF NOT EXISTS idx_crop_seasons_name ON agri.crop_seasons (name);
CREATE INDEX IF NOT EXISTS idx_crop_seasons_start_date ON agri.crop_seasons (start_date);
CREATE INDEX IF NOT EXISTS idx_crop_seasons_status ON agri.crop_seasons (status);
CREATE INDEX IF NOT EXISTS idx_crop_seasons_tenant_id ON agri.crop_seasons (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crop_seasons_created_at ON agri.crop_seasons (created_at);
CREATE INDEX IF NOT EXISTS idx_crop_seasons_updated_at ON agri.crop_seasons (updated_at);

CREATE TABLE IF NOT EXISTS agri.farm_tasks (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  farm_id varchar(36),
  field_id varchar(36),
  livestock_id varchar(36),
  crop_plan_id varchar(36),
  advisory_id varchar(36),
  title varchar(200) NOT NULL,
  task_type varchar(80) NOT NULL,
  assignee_user_id varchar(36),
  due_at timestamptz NOT NULL,
  completed_at timestamptz,
  completed_by varchar(36),
  blocked_reason varchar(300),
  notes text,
  status varchar(40) NOT NULL DEFAULT 'open',
  CHECK (status IN ('open', 'assigned', 'in_progress', 'completed', 'blocked', 'cancelled', 'overdue')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_advisory_id ON agri.farm_tasks (advisory_id);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_assignee_user_id ON agri.farm_tasks (assignee_user_id);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_completed_at ON agri.farm_tasks (completed_at);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_completed_by ON agri.farm_tasks (completed_by);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_crop_plan_id ON agri.farm_tasks (crop_plan_id);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_due_at ON agri.farm_tasks (due_at);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_farm_id ON agri.farm_tasks (farm_id);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_field_id ON agri.farm_tasks (field_id);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_livestock_id ON agri.farm_tasks (livestock_id);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_status ON agri.farm_tasks (status);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_task_type ON agri.farm_tasks (task_type);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_tenant_id ON agri.farm_tasks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_title ON agri.farm_tasks (title);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_created_at ON agri.farm_tasks (created_at);
CREATE INDEX IF NOT EXISTS idx_farm_tasks_updated_at ON agri.farm_tasks (updated_at);

CREATE TABLE IF NOT EXISTS agri.input_usages (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  farm_id varchar(36) NOT NULL,
  field_id varchar(36),
  task_id varchar(36),
  crop_plan_id varchar(36),
  livestock_id varchar(36),
  input_type varchar(80) NOT NULL,
  quantity float8 NOT NULL,
  unit varchar(40) NOT NULL,
  cost_amount float8 NOT NULL DEFAULT 0,
  currency_code varchar(3),
  usage_date timestamptz NOT NULL,
  shopping_product_id varchar(36),
  shopping_order_id varchar(36),
  notes text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_input_usages_crop_plan_id ON agri.input_usages (crop_plan_id);
CREATE INDEX IF NOT EXISTS idx_input_usages_farm_id ON agri.input_usages (farm_id);
CREATE INDEX IF NOT EXISTS idx_input_usages_field_id ON agri.input_usages (field_id);
CREATE INDEX IF NOT EXISTS idx_input_usages_input_type ON agri.input_usages (input_type);
CREATE INDEX IF NOT EXISTS idx_input_usages_livestock_id ON agri.input_usages (livestock_id);
CREATE INDEX IF NOT EXISTS idx_input_usages_shopping_order_id ON agri.input_usages (shopping_order_id);
CREATE INDEX IF NOT EXISTS idx_input_usages_shopping_product_id ON agri.input_usages (shopping_product_id);
CREATE INDEX IF NOT EXISTS idx_input_usages_task_id ON agri.input_usages (task_id);
CREATE INDEX IF NOT EXISTS idx_input_usages_tenant_id ON agri.input_usages (tenant_id);
CREATE INDEX IF NOT EXISTS idx_input_usages_unit ON agri.input_usages (unit);
CREATE INDEX IF NOT EXISTS idx_input_usages_usage_date ON agri.input_usages (usage_date);
CREATE INDEX IF NOT EXISTS idx_input_usages_created_at ON agri.input_usages (created_at);
CREATE INDEX IF NOT EXISTS idx_input_usages_updated_at ON agri.input_usages (updated_at);

CREATE TABLE IF NOT EXISTS agri.activity_events (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  resource_type varchar(80) NOT NULL,
  resource_id varchar(36) NOT NULL,
  event_type varchar(120) NOT NULL,
  actor_id varchar(36),
  occurred_at timestamptz NOT NULL,
  details_json jsonb,
  event_key varchar(180),
  action varchar(120),
  source_entity_type varchar(80),
  source_entity_id varchar(36),
  payload_json jsonb,
  diagnostics_json jsonb,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_agri_activity_events_tenant_id ON agri.activity_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_agri_activity_events_resource ON agri.activity_events (tenant_id, resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_agri_activity_events_event_type ON agri.activity_events (event_type);
CREATE INDEX IF NOT EXISTS idx_agri_activity_events_occurred_at ON agri.activity_events (occurred_at);
CREATE INDEX IF NOT EXISTS idx_agri_activity_events_created_at ON agri.activity_events (created_at);
CREATE INDEX IF NOT EXISTS idx_agri_activity_events_updated_at ON agri.activity_events (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_agri_activity_events_tenant_event_key ON agri.activity_events (tenant_id, event_key) WHERE event_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_agri_activity_events_source ON agri.activity_events (tenant_id, source_entity_type, source_entity_id);

CREATE TABLE IF NOT EXISTS agri.livestock_health_events (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  livestock_id varchar(36) NOT NULL,
  event_type varchar(80) NOT NULL,
  event_date timestamptz NOT NULL,
  treatment_name varchar(120),
  head_count_impact integer NOT NULL DEFAULT 0,
  notes text,
  CHECK (event_type IN ('observation', 'treatment', 'vaccination', 'quarantine', 'mortality', 'recovery')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_livestock_health_events_tenant_id ON agri.livestock_health_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_livestock_health_events_livestock_id ON agri.livestock_health_events (livestock_id);
CREATE INDEX IF NOT EXISTS idx_livestock_health_events_event_type ON agri.livestock_health_events (event_type);
CREATE INDEX IF NOT EXISTS idx_livestock_health_events_event_date ON agri.livestock_health_events (event_date);
CREATE INDEX IF NOT EXISTS idx_livestock_health_events_created_at ON agri.livestock_health_events (created_at);
CREATE INDEX IF NOT EXISTS idx_livestock_health_events_updated_at ON agri.livestock_health_events (updated_at);

CREATE TABLE IF NOT EXISTS agri.livestock_production_logs (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  livestock_id varchar(36) NOT NULL,
  production_type varchar(120) NOT NULL,
  quantity float8 NOT NULL,
  unit varchar(40) NOT NULL,
  production_date timestamptz NOT NULL,
  notes text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_livestock_production_logs_tenant_id ON agri.livestock_production_logs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_livestock_production_logs_livestock_id ON agri.livestock_production_logs (livestock_id);
CREATE INDEX IF NOT EXISTS idx_livestock_production_logs_production_type ON agri.livestock_production_logs (production_type);
CREATE INDEX IF NOT EXISTS idx_livestock_production_logs_production_date ON agri.livestock_production_logs (production_date);
CREATE INDEX IF NOT EXISTS idx_livestock_production_logs_created_at ON agri.livestock_production_logs (created_at);
CREATE INDEX IF NOT EXISTS idx_livestock_production_logs_updated_at ON agri.livestock_production_logs (updated_at);
CREATE INDEX IF NOT EXISTS idx_livestock_production_logs_unit ON agri.livestock_production_logs (unit);

CREATE TABLE IF NOT EXISTS agri.harvest_inventory_lots (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  farm_id varchar(36) NOT NULL,
  field_id varchar(36),
  crop_plan_id varchar(36),
  crop_type varchar(120) NOT NULL,
  harvested_quantity float8 NOT NULL,
  reserved_quantity float8 NOT NULL DEFAULT 0,
  sold_quantity float8 NOT NULL DEFAULT 0,
  discarded_quantity float8 NOT NULL DEFAULT 0,
  available_quantity float8 NOT NULL DEFAULT 0,
  unit varchar(40) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  quality varchar(80),
  notes text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_tenant_id ON agri.harvest_inventory_lots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_farm_id ON agri.harvest_inventory_lots (farm_id);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_field_id ON agri.harvest_inventory_lots (field_id);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_crop_plan_id ON agri.harvest_inventory_lots (crop_plan_id);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_crop_type ON agri.harvest_inventory_lots (crop_type);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_status ON agri.harvest_inventory_lots (status);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_created_at ON agri.harvest_inventory_lots (created_at);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_updated_at ON agri.harvest_inventory_lots (updated_at);
CREATE INDEX IF NOT EXISTS idx_harvest_inventory_lots_unit ON agri.harvest_inventory_lots (unit);

CREATE TABLE IF NOT EXISTS agri.advisory_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  answer text,
  confidence float8 NOT NULL DEFAULT 0,
  crop_plan_id varchar(36),
  disclaimer text,
  farm_id varchar(36),
  field_id varchar(36),
  needs_review boolean NOT NULL DEFAULT false,
  provider_request_id varchar(80),
  question text,
  recommendation text,
  review_decision varchar(40),
  review_notes text,
  reviewed_at timestamptz,
  reviewed_by varchar(80),
  source_count integer NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'answered',
  created_by text,
  updated_by text,
  CHECK (status IN ('answered', 'needs_review', 'approved', 'rejected')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_created_at ON agri.advisory_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_crop_plan_id ON agri.advisory_requests (crop_plan_id);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_farm_id ON agri.advisory_requests (farm_id);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_field_id ON agri.advisory_requests (field_id);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_needs_review ON agri.advisory_requests (needs_review);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_reviewed_at ON agri.advisory_requests (reviewed_at);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_reviewed_by ON agri.advisory_requests (reviewed_by);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_status ON agri.advisory_requests (status);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_tenant_id ON agri.advisory_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_advisory_requests_updated_at ON agri.advisory_requests (updated_at);
  -- folded unique index uniq_advisory_requests_provider_request_id into constraint uq_agri_advisory_requests_provider_request_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_agri_advisory_requests_provider_request_id') THEN ALTER TABLE agri.advisory_requests ADD CONSTRAINT uq_agri_advisory_requests_provider_request_id UNIQUE (provider_request_id); END IF; END $$;

CREATE TABLE IF NOT EXISTS agri.vision_scans (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  confidence float8 NOT NULL DEFAULT 0,
  crop_plan_id varchar(36),
  farm_id varchar(36),
  field_id varchar(36),
  image_mime_type varchar(80) NOT NULL,
  image_reference varchar(200) NOT NULL,
  image_size_bytes integer NOT NULL,
  needs_review boolean NOT NULL DEFAULT false,
  primary_label varchar(160),
  provider_scan_id varchar(80),
  recommendation text,
  review_decision varchar(40),
  review_notes text,
  reviewed_at timestamptz,
  reviewed_by varchar(80),
  severity varchar(40) NOT NULL DEFAULT 'unknown',
  status varchar(40) NOT NULL DEFAULT 'processed',
  created_by text,
  updated_by text,
  CHECK (severity IN ('unknown', 'low', 'medium', 'high', 'critical')),
  CHECK (status IN ('processed', 'needs_review', 'confirmed', 'rejected')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_vision_scans_created_at ON agri.vision_scans (created_at);
CREATE INDEX IF NOT EXISTS idx_vision_scans_crop_plan_id ON agri.vision_scans (crop_plan_id);
CREATE INDEX IF NOT EXISTS idx_vision_scans_farm_id ON agri.vision_scans (farm_id);
CREATE INDEX IF NOT EXISTS idx_vision_scans_field_id ON agri.vision_scans (field_id);
CREATE INDEX IF NOT EXISTS idx_vision_scans_needs_review ON agri.vision_scans (needs_review);
CREATE INDEX IF NOT EXISTS idx_vision_scans_primary_label ON agri.vision_scans (primary_label);
CREATE INDEX IF NOT EXISTS idx_vision_scans_reviewed_at ON agri.vision_scans (reviewed_at);
CREATE INDEX IF NOT EXISTS idx_vision_scans_reviewed_by ON agri.vision_scans (reviewed_by);
CREATE INDEX IF NOT EXISTS idx_vision_scans_severity ON agri.vision_scans (severity);
CREATE INDEX IF NOT EXISTS idx_vision_scans_status ON agri.vision_scans (status);
CREATE INDEX IF NOT EXISTS idx_vision_scans_tenant_id ON agri.vision_scans (tenant_id);
CREATE INDEX IF NOT EXISTS idx_vision_scans_updated_at ON agri.vision_scans (updated_at);
  -- folded unique index uniq_vision_scans_provider_scan_id into constraint uq_agri_vision_scans_provider_scan_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_agri_vision_scans_provider_scan_id') THEN ALTER TABLE agri.vision_scans ADD CONSTRAINT uq_agri_vision_scans_provider_scan_id UNIQUE (provider_scan_id); END IF; END $$;

CREATE TABLE IF NOT EXISTS agri.listings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  currency_code varchar(3) NOT NULL DEFAULT 'INR',
  description text,
  farm_id varchar(36) NOT NULL,
  field_id varchar(36),
  inventory_lot_id varchar(36),
  last_callback_event_id varchar(120),
  listing_type varchar(40) NOT NULL,
  livestock_id varchar(36),
  ownership_expires_at timestamptz,
  ownership_status varchar(40),
  ownership_verification_id varchar(80),
  price_amount float8 NOT NULL DEFAULT 0,
  quantity float8 NOT NULL DEFAULT 0,
  shopping_listing_id varchar(80),
  shopping_order_id varchar(80),
  shopping_sync_status varchar(40) NOT NULL DEFAULT 'not_synced',
  shopping_synced_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'draft',
  title varchar(200) NOT NULL,
  unit varchar(40) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (listing_type IN ('land', 'produce', 'livestock')),
  CHECK (status IN ('draft', 'reserved', 'published', 'sold', 'cancelled', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_agri_listings_created_at ON agri.listings (created_at);
CREATE INDEX IF NOT EXISTS idx_agri_listings_farm_id ON agri.listings (farm_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_field_id ON agri.listings (field_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_inventory_lot_id ON agri.listings (inventory_lot_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_last_callback_event_id ON agri.listings (last_callback_event_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_listing_type ON agri.listings (listing_type);
CREATE INDEX IF NOT EXISTS idx_agri_listings_livestock_id ON agri.listings (livestock_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_ownership_expires_at ON agri.listings (ownership_expires_at);
CREATE INDEX IF NOT EXISTS idx_agri_listings_ownership_status ON agri.listings (ownership_status);
CREATE INDEX IF NOT EXISTS idx_agri_listings_ownership_verification_id ON agri.listings (ownership_verification_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_shopping_listing_id ON agri.listings (shopping_listing_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_shopping_order_id ON agri.listings (shopping_order_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_shopping_sync_status ON agri.listings (shopping_sync_status);
CREATE INDEX IF NOT EXISTS idx_agri_listings_shopping_synced_at ON agri.listings (shopping_synced_at);
CREATE INDEX IF NOT EXISTS idx_agri_listings_status ON agri.listings (status);
CREATE INDEX IF NOT EXISTS idx_agri_listings_tenant_id ON agri.listings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_agri_listings_title ON agri.listings (title);
CREATE INDEX IF NOT EXISTS idx_agri_listings_unit ON agri.listings (unit);
CREATE INDEX IF NOT EXISTS idx_agri_listings_updated_at ON agri.listings (updated_at);

CREATE TABLE IF NOT EXISTS agri.catalog_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  blocks_global boolean NOT NULL DEFAULT false,
  catalog_type varchar(80) NOT NULL,
  code varchar(80) NOT NULL,
  label varchar(160) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by text,
  updated_by text,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_agri_catalog_items_catalog_type ON agri.catalog_items (catalog_type);
CREATE INDEX IF NOT EXISTS idx_agri_catalog_items_code ON agri.catalog_items (code);
CREATE INDEX IF NOT EXISTS idx_agri_catalog_items_created_at ON agri.catalog_items (created_at);
CREATE INDEX IF NOT EXISTS idx_agri_catalog_items_status ON agri.catalog_items (status);
CREATE INDEX IF NOT EXISTS idx_agri_catalog_items_tenant_id ON agri.catalog_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_agri_catalog_items_updated_at ON agri.catalog_items (updated_at);

CREATE TABLE IF NOT EXISTS agri.equipment (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  equipment_type varchar(80) NOT NULL,
  farm_id varchar(36),
  name varchar(160) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by text,
  updated_by text,
  CHECK (status IN ('active', 'maintenance', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_created_at ON agri.equipment (created_at);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_equipment_type ON agri.equipment (equipment_type);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_farm_id ON agri.equipment (farm_id);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_name ON agri.equipment (name);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_status ON agri.equipment (status);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_tenant_id ON agri.equipment (tenant_id);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_updated_at ON agri.equipment (updated_at);

CREATE TABLE IF NOT EXISTS agri.equipment_reservations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  end_at timestamptz NOT NULL,
  equipment_id varchar(36) NOT NULL,
  rental_id varchar(36) NOT NULL,
  start_at timestamptz NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'reserved',
  created_by text,
  updated_by text,
  CHECK (status IN ('reserved', 'cancelled', 'completed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_reservations_created_at ON agri.equipment_reservations (created_at);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_reservations_end_at ON agri.equipment_reservations (end_at);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_reservations_equipment_id ON agri.equipment_reservations (equipment_id);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_reservations_rental_id ON agri.equipment_reservations (rental_id);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_reservations_start_at ON agri.equipment_reservations (start_at);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_reservations_status ON agri.equipment_reservations (status);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_reservations_tenant_id ON agri.equipment_reservations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_agri_equipment_reservations_updated_at ON agri.equipment_reservations (updated_at);

CREATE TABLE IF NOT EXISTS agri.machinery_rental_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  end_at timestamptz NOT NULL,
  equipment_type varchar(80) NOT NULL,
  farm_id varchar(36) NOT NULL,
  field_id varchar(36),
  notes text,
  provider_booking_id varchar(100),
  quantity integer NOT NULL DEFAULT 1,
  start_at timestamptz NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  CHECK (status IN ('draft', 'requested', 'reserved', 'cancelled', 'completed', 'failed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_created_at ON agri.machinery_rental_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_end_at ON agri.machinery_rental_requests (end_at);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_equipment_type ON agri.machinery_rental_requests (equipment_type);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_farm_id ON agri.machinery_rental_requests (farm_id);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_field_id ON agri.machinery_rental_requests (field_id);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_provider_booking_id ON agri.machinery_rental_requests (provider_booking_id);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_start_at ON agri.machinery_rental_requests (start_at);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_status ON agri.machinery_rental_requests (status);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_tenant_id ON agri.machinery_rental_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_machinery_rental_requests_updated_at ON agri.machinery_rental_requests (updated_at);

CREATE TABLE IF NOT EXISTS agri.integration_reconciliations (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  workflow varchar(80) NOT NULL,
  local_entity_type varchar(80) NOT NULL,
  local_entity_id varchar(36) NOT NULL,
  idempotency_key varchar(180) NOT NULL,
  external_owner varchar(80) NOT NULL,
  external_reference varchar(160),
  status varchar(40) NOT NULL,
  failure_code varchar(120) NOT NULL,
  attempt_count integer NOT NULL DEFAULT 0,
  next_attempt_at timestamptz,
  last_attempt_at timestamptz,
  payload_json jsonb,
  diagnostics_json jsonb,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_agri_reconciliations_action ON agri.integration_reconciliations (tenant_id, workflow, local_entity_id, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_agri_reconciliations_due ON agri.integration_reconciliations (tenant_id, status, next_attempt_at);
CREATE INDEX IF NOT EXISTS idx_agri_reconciliations_entity ON agri.integration_reconciliations (tenant_id, local_entity_type, local_entity_id);
CREATE INDEX IF NOT EXISTS idx_agri_reconciliations_created_at ON agri.integration_reconciliations (created_at);
CREATE INDEX IF NOT EXISTS idx_agri_reconciliations_updated_at ON agri.integration_reconciliations (updated_at);
