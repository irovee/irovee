-- Pilot OSS DDL for logistics: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS logistics;

CREATE TABLE IF NOT EXISTS logistics.carriers (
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
CREATE INDEX IF NOT EXISTS idx_logistics_carriers_code ON logistics.carriers (code);
CREATE INDEX IF NOT EXISTS idx_logistics_carriers_created_at ON logistics.carriers (created_at);
CREATE INDEX IF NOT EXISTS idx_logistics_carriers_deleted_at ON logistics.carriers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_logistics_carriers_status ON logistics.carriers (status);
CREATE INDEX IF NOT EXISTS idx_logistics_carriers_tenant ON logistics.carriers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_logistics_carriers_tenant_id ON logistics.carriers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_logistics_carriers_updated_at ON logistics.carriers (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_logistics_carriers_tenant_id ON logistics.carriers (id, tenant_id);

CREATE TABLE IF NOT EXISTS logistics.delivery_events (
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
CREATE INDEX IF NOT EXISTS idx_logistics_delivery_events_code ON logistics.delivery_events (code);
CREATE INDEX IF NOT EXISTS idx_logistics_delivery_events_created_at ON logistics.delivery_events (created_at);
CREATE INDEX IF NOT EXISTS idx_logistics_delivery_events_deleted_at ON logistics.delivery_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_logistics_delivery_events_effective_at ON logistics.delivery_events (effective_at);
CREATE INDEX IF NOT EXISTS idx_logistics_delivery_events_status ON logistics.delivery_events (status);
CREATE INDEX IF NOT EXISTS idx_logistics_delivery_events_tenant ON logistics.delivery_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_logistics_delivery_events_tenant_id ON logistics.delivery_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_logistics_delivery_events_updated_at ON logistics.delivery_events (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_logistics_delivery_events_tenant_id ON logistics.delivery_events (id, tenant_id);

CREATE TABLE IF NOT EXISTS logistics.shipments (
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
CREATE INDEX IF NOT EXISTS idx_logistics_shipments_code ON logistics.shipments (code);
CREATE INDEX IF NOT EXISTS idx_logistics_shipments_created_at ON logistics.shipments (created_at);
CREATE INDEX IF NOT EXISTS idx_logistics_shipments_deleted_at ON logistics.shipments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_logistics_shipments_effective_at ON logistics.shipments (effective_at);
CREATE INDEX IF NOT EXISTS idx_logistics_shipments_status ON logistics.shipments (status);
CREATE INDEX IF NOT EXISTS idx_logistics_shipments_tenant ON logistics.shipments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_logistics_shipments_tenant_id ON logistics.shipments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_logistics_shipments_updated_at ON logistics.shipments (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_logistics_shipments_tenant_id ON logistics.shipments (id, tenant_id);

CREATE TABLE IF NOT EXISTS logistics.fulfillments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  delivered_at timestamptz,
  location_id varchar(36),
  order_id varchar(36) NOT NULL,
  shipped_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'pending',
  store_id varchar(36) NOT NULL,
  tracking_company varchar(120),
  tracking_number varchar(120),
  tracking_url varchar(1000),
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fulfillments_created_at ON logistics.fulfillments (created_at);
CREATE INDEX IF NOT EXISTS idx_fulfillments_location_id ON logistics.fulfillments (location_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_order_id ON logistics.fulfillments (order_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_status ON logistics.fulfillments (status);
CREATE INDEX IF NOT EXISTS idx_fulfillments_store_id ON logistics.fulfillments (store_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_tenant_id ON logistics.fulfillments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_tracking_number ON logistics.fulfillments (tracking_number);
CREATE INDEX IF NOT EXISTS idx_fulfillments_updated_at ON logistics.fulfillments (updated_at);

CREATE TABLE IF NOT EXISTS logistics.fulfillment_orders (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  closed_at timestamptz,
  location_id varchar(36) NOT NULL,
  order_id varchar(36) NOT NULL,
  request_status varchar(40) NOT NULL DEFAULT 'unsubmitted',
  scheduled_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'open',
  store_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_created_at ON logistics.fulfillment_orders (created_at);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_location_id ON logistics.fulfillment_orders (location_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_order_id ON logistics.fulfillment_orders (order_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_request_status ON logistics.fulfillment_orders (request_status);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_status ON logistics.fulfillment_orders (status);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_store_id ON logistics.fulfillment_orders (store_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_tenant_id ON logistics.fulfillment_orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_updated_at ON logistics.fulfillment_orders (updated_at);

CREATE TABLE IF NOT EXISTS logistics.shipping_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  handle varchar(120) NOT NULL,
  is_default boolean NOT NULL DEFAULT false,
  name varchar(200) NOT NULL,
  store_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_active ON logistics.shipping_profiles (active);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_created_at ON logistics.shipping_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_is_default ON logistics.shipping_profiles (is_default);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_store_id ON logistics.shipping_profiles (store_id);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_tenant_id ON logistics.shipping_profiles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_updated_at ON logistics.shipping_profiles (updated_at);
  -- folded unique index uniq_shipping_profiles_handle into constraint uq_logistics_shipping_profiles_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_logistics_shipping_profiles_handle') THEN ALTER TABLE logistics.shipping_profiles ADD CONSTRAINT uq_logistics_shipping_profiles_handle UNIQUE (handle); END IF; END $$;

CREATE TABLE IF NOT EXISTS logistics.shipping_rates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  countries jsonb,
  handle varchar(120) NOT NULL,
  max_subtotal_cents bigint NOT NULL DEFAULT 0,
  min_subtotal_cents bigint NOT NULL DEFAULT 0,
  name varchar(160) NOT NULL,
  price_cents bigint NOT NULL DEFAULT 0,
  provinces jsonb,
  status varchar(40) NOT NULL DEFAULT 'active',
  store_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_created_at ON logistics.shipping_rates (created_at);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_status ON logistics.shipping_rates (status);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_store_id ON logistics.shipping_rates (store_id);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_tenant_id ON logistics.shipping_rates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_updated_at ON logistics.shipping_rates (updated_at);
  -- folded unique index uniq_shipping_rates_handle into constraint uq_logistics_shipping_rates_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_logistics_shipping_rates_handle') THEN ALTER TABLE logistics.shipping_rates ADD CONSTRAINT uq_logistics_shipping_rates_handle UNIQUE (handle); END IF; END $$;

CREATE TABLE IF NOT EXISTS logistics.shipping_zones (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  countries jsonb,
  name varchar(200) NOT NULL,
  provinces jsonb,
  store_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_active ON logistics.shipping_zones (active);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_created_at ON logistics.shipping_zones (created_at);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_store_id ON logistics.shipping_zones (store_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_tenant_id ON logistics.shipping_zones (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_updated_at ON logistics.shipping_zones (updated_at);

CREATE TABLE IF NOT EXISTS logistics.shipping_zone_rates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  handle varchar(120) NOT NULL,
  max_subtotal_cents bigint NOT NULL DEFAULT 0,
  min_subtotal_cents bigint NOT NULL DEFAULT 0,
  name varchar(200) NOT NULL,
  price_cents bigint NOT NULL DEFAULT 0,
  shipping_profile_id varchar(36),
  store_id varchar(36) NOT NULL,
  zone_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_active ON logistics.shipping_zone_rates (active);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_created_at ON logistics.shipping_zone_rates (created_at);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_shipping_profile_id ON logistics.shipping_zone_rates (shipping_profile_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_store_id ON logistics.shipping_zone_rates (store_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_tenant_id ON logistics.shipping_zone_rates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_updated_at ON logistics.shipping_zone_rates (updated_at);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_zone_id ON logistics.shipping_zone_rates (zone_id);
  -- folded unique index uniq_shipping_zone_rates_handle into constraint uq_logistics_shipping_zone_rates_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_logistics_shipping_zone_rates_handle') THEN ALTER TABLE logistics.shipping_zone_rates ADD CONSTRAINT uq_logistics_shipping_zone_rates_handle UNIQUE (handle); END IF; END $$;

CREATE TABLE IF NOT EXISTS logistics.provider_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  provider varchar(40) NOT NULL CHECK (provider IN ('shiprocket', 'delhivery')),
  base_url varchar(300) NOT NULL,
  auth_token_ref varchar(300) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
  CONSTRAINT uq_logistics_provider_accounts_code_tenant_id UNIQUE (tenant_id, code),
  CHECK (provider IN ('shiprocket','delhivery','deterministic')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_logistics_provider_accounts_tenant ON logistics.provider_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_logistics_provider_accounts_created_at ON logistics.provider_accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_logistics_provider_accounts_updated_at ON logistics.provider_accounts (updated_at);

CREATE TABLE IF NOT EXISTS logistics.provider_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  capability varchar(40) NOT NULL,
  provider_account_code varchar(80) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
  CONSTRAINT uq_logistics_provider_policies_capability_tenant_id UNIQUE (tenant_id, capability),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_logistics_provider_policies_tenant ON logistics.provider_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_logistics_provider_policies_provider_account ON logistics.provider_policies (tenant_id, provider_account_code);
CREATE INDEX IF NOT EXISTS idx_logistics_provider_policies_created_at ON logistics.provider_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_logistics_provider_policies_updated_at ON logistics.provider_policies (updated_at);

CREATE TABLE IF NOT EXISTS logistics.operations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  kind varchar(40) NOT NULL,
  subject_id varchar(36) NOT NULL DEFAULT '',
  request_hash varchar(64) NOT NULL,
  provider varchar(40) NOT NULL,
  status varchar(20) NOT NULL CHECK (status IN ('pending', 'succeeded', 'failed')),
  result jsonb,
  provider_response jsonb,
  last_error varchar(500) NOT NULL DEFAULT '',
  provider_operation_ref varchar(200),
  provider_result_digest char(64),
  CONSTRAINT uq_logistics_operations_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK(status IN ('pending','succeeded','failed','outcome_unknown')),
  CHECK(status IN ('pending','provider_succeeded','retry_ready','succeeded','failed','outcome_unknown')),
  CHECK (
  (status='provider_succeeded' AND provider_operation_ref IS NOT NULL AND provider_result_digest ~ '^[0-9a-f]{64}$' AND result IS NOT NULL AND provider_response IS NOT NULL)
  OR status<>'provider_succeeded'
),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_logistics_operations_tenant_status ON logistics.operations (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_logistics_operations_created_at ON logistics.operations (created_at);
CREATE INDEX IF NOT EXISTS idx_logistics_operations_updated_at ON logistics.operations (updated_at);

CREATE TABLE IF NOT EXISTS logistics.workflow_shipments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  external_order_id varchar(160) NOT NULL,
  provider varchar(40) NOT NULL,
  provider_account_code varchar(80) NOT NULL,
  provider_order_id varchar(160) NOT NULL,
  provider_shipment_id varchar(160) NOT NULL,
  awb varchar(160) NOT NULL DEFAULT '',
  status varchar(80) NOT NULL,
  tracking_status varchar(120) NOT NULL DEFAULT '',
  tracking_status_code integer NOT NULL DEFAULT 0,
  tracking_activities jsonb,
  fulfillment_demand_id uuid,
  sales_order_id uuid,
  sales_order_version bigint,
  shipment_number varchar(64),
  shipment_version bigint NOT NULL DEFAULT 1,
  carrier_service_ref varchar(128),
  rate_quote_ref uuid,
  destination jsonb,
  freight_amount_minor bigint,
  freight_currency_code char(3),
  freight_currency_exponent integer,
  capture_policy varchar(24),
  order_currency_code char(3),
  order_currency_exponent integer,
  proof_of_delivery_document_ref varchar(255),
  CONSTRAINT uq_logistics_workflow_shipments_external_order_id_tenant_id UNIQUE (tenant_id, external_order_id),
  CONSTRAINT uq_logistics_workflow_shipments_provider_provider_shipment_id_tenant_id UNIQUE (tenant_id, provider, provider_shipment_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_logistics_workflow_shipments_tenant_status ON logistics.workflow_shipments (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_logistics_workflow_shipments_tenant_awb ON logistics.workflow_shipments (tenant_id, awb);
CREATE INDEX IF NOT EXISTS idx_logistics_workflow_shipments_created_at ON logistics.workflow_shipments (created_at);
CREATE INDEX IF NOT EXISTS idx_logistics_workflow_shipments_updated_at ON logistics.workflow_shipments (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_logistics_workflow_shipments_demand ON logistics.workflow_shipments (tenant_id, fulfillment_demand_id) WHERE fulfillment_demand_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS logistics.carrier_services (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  carrier_account_code varchar(80) NOT NULL,
  code varchar(80) NOT NULL,
  provider_service_ref varchar(128) NOT NULL,
  currency_code char(3) NOT NULL,
  currency_exponent integer NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  base_amount_minor bigint NOT NULL CHECK (base_amount_minor>=0),
  per_kg_amount_minor bigint NOT NULL CHECK (per_kg_amount_minor>=0),
  default_length_mm bigint NOT NULL CHECK (default_length_mm>0),
  default_width_mm bigint NOT NULL CHECK (default_width_mm>0),
  default_height_mm bigint NOT NULL CHECK (default_height_mm>0),
  status varchar(24) NOT NULL CHECK (status IN ('draft','active','retired')),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  version bigint NOT NULL CHECK (version>0),
  CONSTRAINT uq_logistics_carrier_services_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_carrier_services_code_tenant_id_version UNIQUE (tenant_id, code, version),
  CHECK(effective_to IS NULL OR effective_to>effective_from),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_carrier_services_route ON logistics.carrier_services (tenant_id, status, effective_from, code);
CREATE INDEX IF NOT EXISTS idx_carrier_services_account ON logistics.carrier_services (tenant_id, carrier_account_code);
CREATE INDEX IF NOT EXISTS idx_carrier_services_created ON logistics.carrier_services (created_at);
CREATE INDEX IF NOT EXISTS idx_carrier_services_updated ON logistics.carrier_services (updated_at);

CREATE TABLE IF NOT EXISTS logistics.packaging_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  inventory_item_ref uuid NOT NULL CHECK (substring(inventory_item_ref::text from 15 for 1)='7'),
  length_mm bigint NOT NULL CHECK (length_mm>0),
  width_mm bigint NOT NULL CHECK (width_mm>0),
  height_mm bigint NOT NULL CHECK (height_mm>0),
  unit_weight_grams bigint NOT NULL CHECK (unit_weight_grams>0),
  status varchar(24) NOT NULL CHECK (status IN ('draft','active','retired')),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  version bigint NOT NULL CHECK (version>0),
  CONSTRAINT uq_logistics_packaging_rules_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_packaging_rules_inventory_item_ref_tenant_id_version UNIQUE (tenant_id, inventory_item_ref, version),
  CHECK(effective_to IS NULL OR effective_to>effective_from),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_packaging_rules_effective ON logistics.packaging_rules (tenant_id, inventory_item_ref, status, effective_from);
CREATE INDEX IF NOT EXISTS idx_packaging_rules_created ON logistics.packaging_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_packaging_rules_updated ON logistics.packaging_rules (updated_at);

CREATE TABLE IF NOT EXISTS logistics.fulfillment_demand_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  demand_id uuid NOT NULL CHECK (substring(demand_id::text from 15 for 1)='7'),
  source_event_id uuid NOT NULL CHECK (substring(source_event_id::text from 15 for 1)='7'),
  order_id uuid NOT NULL CHECK (substring(order_id::text from 15 for 1)='7'),
  order_version bigint NOT NULL CHECK (order_version>0),
  payload_digest char(64) NOT NULL CHECK (payload_digest ~ '^[0-9a-f]{64}$'),
  shipment_id uuid,
  status varchar(24) NOT NULL CHECK (status IN ('accepted','rejected')),
  failure_code varchar(64),
  decided_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_fulfillment_demand_decisions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_fulfillment_demand_decisions_demand_id_tenant_id UNIQUE (tenant_id, demand_id),
  CONSTRAINT uq_logistics_fulfillment_demand_decisions_source_event_id_tenant_id UNIQUE (tenant_id, source_event_id),
  CHECK((status='accepted' AND shipment_id IS NOT NULL AND failure_code IS NULL) OR(status='rejected' AND shipment_id IS NULL AND failure_code IS NOT NULL)),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fulfillment_demand_order ON logistics.fulfillment_demand_decisions (tenant_id, order_id, order_version);
CREATE INDEX IF NOT EXISTS idx_fulfillment_demand_created ON logistics.fulfillment_demand_decisions (created_at);

CREATE TABLE IF NOT EXISTS logistics.shipment_rate_quotes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  demand_id uuid NOT NULL,
  carrier_service_id uuid NOT NULL,
  amount_minor bigint NOT NULL CHECK (amount_minor>=0),
  currency_code char(3) NOT NULL,
  currency_exponent integer NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  quote_digest char(64) NOT NULL CHECK (quote_digest ~ '^[0-9a-f]{64}$'),
  status varchar(24) NOT NULL CHECK (status IN ('selected','expired','superseded')),
  quoted_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_rate_quotes_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_rate_quotes_demand_id_id_tenant_id UNIQUE (tenant_id, demand_id, id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_rate_quotes_demand ON logistics.shipment_rate_quotes (tenant_id, demand_id, status);
CREATE INDEX IF NOT EXISTS idx_shipment_rate_quotes_service ON logistics.shipment_rate_quotes (carrier_service_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipment_rate_quotes_created ON logistics.shipment_rate_quotes (created_at);

CREATE TABLE IF NOT EXISTS logistics.shipment_packages (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  sequence_no integer NOT NULL CHECK (sequence_no>0),
  length_mm bigint NOT NULL CHECK (length_mm>0),
  width_mm bigint NOT NULL CHECK (width_mm>0),
  height_mm bigint NOT NULL CHECK (height_mm>0),
  weight_grams bigint NOT NULL CHECK (weight_grams>0),
  status varchar(24) NOT NULL CHECK (status IN ('planned','booked','dispatched','delivered','returned','exception')),
  tracking_ref varchar(255),
  label_document_ref varchar(255),
  CONSTRAINT uq_logistics_shipment_packages_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_packages_sequence_no_shipment_id_tenant_id UNIQUE (tenant_id, shipment_id, sequence_no),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_packages_shipment ON logistics.shipment_packages (tenant_id, shipment_id, status);
CREATE INDEX IF NOT EXISTS idx_shipment_packages_created ON logistics.shipment_packages (created_at);
CREATE INDEX IF NOT EXISTS idx_shipment_packages_updated ON logistics.shipment_packages (updated_at);

CREATE TABLE IF NOT EXISTS logistics.shipment_package_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  package_id uuid NOT NULL,
  order_line_id uuid NOT NULL CHECK (substring(order_line_id::text from 15 for 1)='7'),
  inventory_item_ref uuid NOT NULL CHECK (substring(inventory_item_ref::text from 15 for 1)='7'),
  inventory_issue_ref varchar(255),
  quantity bigint NOT NULL CHECK (quantity>0),
  capture_total_minor bigint NOT NULL DEFAULT 0 CHECK (capture_total_minor>=0),
  CONSTRAINT uq_logistics_shipment_package_items_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_package_items_order_line_id_package_id_tenant_id UNIQUE (tenant_id, package_id, order_line_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_package_items_package ON logistics.shipment_package_items (package_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipment_package_items_tenant ON logistics.shipment_package_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipment_package_items_created ON logistics.shipment_package_items (created_at);

CREATE TABLE IF NOT EXISTS logistics.shipment_freight_evidence (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  evidence_type varchar(32) NOT NULL CHECK (evidence_type IN ('quote','provider_charge','adjustment','confirmed')),
  amount_minor bigint NOT NULL CHECK (amount_minor>=0),
  currency_code char(3) NOT NULL,
  currency_exponent integer NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  provider_reference varchar(255),
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_freight_evidence_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_freight_shipment ON logistics.shipment_freight_evidence (tenant_id, shipment_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_shipment_freight_created ON logistics.shipment_freight_evidence (created_at);

CREATE TABLE IF NOT EXISTS logistics.shipment_reconciliations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  provider_operation_ref varchar(255) NOT NULL,
  expected_status varchar(64) NOT NULL,
  observed_status varchar(64),
  attempt_count integer NOT NULL CHECK (attempt_count>0),
  status varchar(24) NOT NULL CHECK (status IN ('pending','matched','failed')),
  reason_code text,
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  checked_at timestamptz NOT NULL,
  command_id uuid,
  shipment_version bigint,
  source_evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(source_evidence_refs)='array'),
  recovery_request_digest char(64),
  result_digest char(64),
  recovery_event_id uuid,
  recovery_audit_event_id uuid,
  CONSTRAINT uq_logistics_shipment_reconciliations_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_reconciliations_attempt_count_provider_operation_ref_shipment_id_tenant_id UNIQUE (tenant_id, shipment_id, provider_operation_ref, attempt_count),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_reconciliations_pending ON logistics.shipment_reconciliations (tenant_id, status, checked_at);
CREATE INDEX IF NOT EXISTS idx_shipment_reconciliations_created ON logistics.shipment_reconciliations (created_at);
CREATE INDEX IF NOT EXISTS idx_shipment_reconciliations_updated ON logistics.shipment_reconciliations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_logistics_provider_recovery_command ON logistics.shipment_reconciliations (tenant_id, command_id) WHERE command_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS logistics.outbox_terminal_failures (
  id uuid PRIMARY KEY,
  module_name text NOT NULL,
  tenant_id uuid NOT NULL,
  outbox_id text NOT NULL,
  event_id text NOT NULL,
  event_type text NOT NULL,
  event_version integer NOT NULL CHECK (event_version > 0),
  aggregate_id text NOT NULL DEFAULT '',
  attempt integer NOT NULL CHECK (attempt > 0),
  error_digest char(64) NOT NULL CHECK (error_digest ~ '^[0-9a-f]{64}$'),
  failed_at timestamptz NOT NULL,
  reconciliation_event_id text NOT NULL,
  CONSTRAINT uq_logistics_outbox_terminal_failures_module_name_outbox_id UNIQUE (module_name, outbox_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_tenant ON logistics.outbox_terminal_failures (tenant_id, failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_failed_at ON logistics.outbox_terminal_failures (failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_created_at ON logistics.outbox_terminal_failures (created_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_capture_allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  fulfillment_demand_id uuid NOT NULL CHECK (substring(fulfillment_demand_id::text from 15 for 1)='7'),
  sales_order_id uuid NOT NULL CHECK (substring(sales_order_id::text from 15 for 1)='7'),
  sales_order_version bigint NOT NULL CHECK (sales_order_version>0),
  payment_intent_id uuid NOT NULL CHECK (substring(payment_intent_id::text from 15 for 1)='7'),
  authorization_id uuid NOT NULL CHECK (substring(authorization_id::text from 15 for 1)='7'),
  currency_code char(3) NOT NULL,
  currency_exponent integer NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  authorized_total_minor bigint NOT NULL CHECK (authorized_total_minor>0),
  allocation_digest varchar(128) NOT NULL,
  source_event_id uuid NOT NULL CHECK (substring(source_event_id::text from 15 for 1)='7'),
  published_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_capture_allocations_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_capture_allocations_fulfillment_demand_id_tenant_id UNIQUE (tenant_id, fulfillment_demand_id),
  CONSTRAINT uq_logistics_shipment_capture_allocations_source_event_id_tenant_id UNIQUE (tenant_id, source_event_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_capture_allocations_shipment ON logistics.shipment_capture_allocations (tenant_id, shipment_id);
CREATE INDEX IF NOT EXISTS idx_shipment_capture_allocations_published ON logistics.shipment_capture_allocations (tenant_id, published_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_capture_allocations_created ON logistics.shipment_capture_allocations (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_capture_allocations_created_cursor ON logistics.shipment_capture_allocations (created_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_capture_allocation_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  allocation_id uuid NOT NULL,
  order_line_id uuid NOT NULL CHECK (substring(order_line_id::text from 15 for 1)='7'),
  ordered_quantity bigint NOT NULL CHECK (ordered_quantity>0),
  authorized_capture_minor bigint NOT NULL CHECK (authorized_capture_minor>=0),
  CONSTRAINT uq_logistics_shipment_capture_allocation_lines_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_capture_allocation_lines_allocation_id_order_line_id_tenant_id UNIQUE (tenant_id, allocation_id, order_line_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_capture_lines_allocation ON logistics.shipment_capture_allocation_lines (tenant_id, allocation_id);
CREATE INDEX IF NOT EXISTS idx_shipment_capture_lines_fk ON logistics.shipment_capture_allocation_lines (allocation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipment_capture_lines_created ON logistics.shipment_capture_allocation_lines (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_capture_lines_created_cursor ON logistics.shipment_capture_allocation_lines (created_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_line_progress (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  order_line_id uuid NOT NULL CHECK (substring(order_line_id::text from 15 for 1)='7'),
  ordered_quantity bigint NOT NULL CHECK (ordered_quantity>0),
  capture_total_minor bigint NOT NULL CHECK (capture_total_minor>=0),
  dispatched_quantity bigint NOT NULL DEFAULT 0,
  delivered_quantity bigint NOT NULL DEFAULT 0,
  returned_quantity bigint NOT NULL DEFAULT 0,
  CONSTRAINT uq_logistics_shipment_line_progress_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_line_progress_order_line_id_shipment_id_tenant_id UNIQUE (tenant_id, shipment_id, order_line_id),
  CHECK(dispatched_quantity BETWEEN 0 AND ordered_quantity),
  CHECK(delivered_quantity BETWEEN 0 AND dispatched_quantity),
  CHECK(returned_quantity BETWEEN 0 AND delivered_quantity),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_line_progress_shipment ON logistics.shipment_line_progress (tenant_id, shipment_id, order_line_id);
CREATE INDEX IF NOT EXISTS idx_shipment_line_progress_created ON logistics.shipment_line_progress (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_line_progress_updated ON logistics.shipment_line_progress (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_line_progress_created_cursor ON logistics.shipment_line_progress (created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_line_progress_updated_cursor ON logistics.shipment_line_progress (updated_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_progress_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  shipment_version bigint NOT NULL CHECK (shipment_version>0),
  phase varchar(24) NOT NULL CHECK (phase IN ('dispatched','delivered')),
  source_kind varchar(24) NOT NULL CHECK (source_kind IN ('command','provider_callback')),
  source_ref varchar(255) NOT NULL,
  package_manifest_digest char(64) NOT NULL CHECK (package_manifest_digest~'^[0-9a-f]{64}$'),
  evidence_digest char(64) NOT NULL CHECK (evidence_digest~'^[0-9a-f]{64}$'),
  progress_payload jsonb NOT NULL,
  progressed_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_progress_events_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_progress_events_source_kind_source_ref_tenant_id UNIQUE (tenant_id, source_kind, source_ref),
  CONSTRAINT uq_logistics_shipment_progress_events_shipment_id_shipment_version_tenant_id UNIQUE (tenant_id, shipment_id, shipment_version),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_progress_events_shipment ON logistics.shipment_progress_events (tenant_id, shipment_id, progressed_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_progress_events_created ON logistics.shipment_progress_events (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_progress_events_created_cursor ON logistics.shipment_progress_events (created_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_provider_callbacks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  provider varchar(40) NOT NULL,
  provider_event_id varchar(255) NOT NULL,
  provider_shipment_ref varchar(255) NOT NULL,
  event_code varchar(32) NOT NULL CHECK (event_code IN ('dispatched','delivered','exception','returned')),
  evidence_digest char(64) NOT NULL CHECK (evidence_digest~'^[0-9a-f]{64}$'),
  occurred_at timestamptz NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('applied','rejected')),
  rejection_code varchar(64),
  CONSTRAINT uq_logistics_shipment_provider_callbacks_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_provider_callbacks_provider_provider_event_id_tenant_id UNIQUE (tenant_id, provider, provider_event_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_provider_callbacks_shipment ON logistics.shipment_provider_callbacks (tenant_id, shipment_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_provider_callbacks_created ON logistics.shipment_provider_callbacks (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_provider_callbacks_created_cursor ON logistics.shipment_provider_callbacks (created_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_exceptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  reason_code varchar(64) NOT NULL,
  evidence_document_ref varchar(255),
  source_ref varchar(255) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('open','resolved')),
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_exceptions_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_exceptions_source_ref_tenant_id UNIQUE (tenant_id, source_ref),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_exceptions_open ON logistics.shipment_exceptions (tenant_id, shipment_id, status, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_exceptions_created ON logistics.shipment_exceptions (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_exceptions_updated ON logistics.shipment_exceptions (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_exceptions_created_cursor ON logistics.shipment_exceptions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_exceptions_updated_cursor ON logistics.shipment_exceptions (updated_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_return_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL,
  reason_code varchar(64) NOT NULL,
  package_ids jsonb NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('requested','accepted','in_transit','received','rejected')),
  requested_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_return_requests_id_tenant_id UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_returns_status ON logistics.shipment_return_requests (tenant_id, shipment_id, status, requested_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_returns_created ON logistics.shipment_return_requests (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_returns_updated ON logistics.shipment_return_requests (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_returns_created_cursor ON logistics.shipment_return_requests (created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_returns_updated_cursor ON logistics.shipment_return_requests (updated_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_return_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  command_id uuid NOT NULL CHECK (substring(command_id::text from 15 for 1)='7'),
  return_request_id uuid NOT NULL CHECK (substring(return_request_id::text from 15 for 1)='7'),
  return_authorization_id uuid NOT NULL CHECK (substring(return_authorization_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL CHECK (substring(shipment_id::text from 15 for 1)='7'),
  quantity bigint NOT NULL CHECK (quantity>0),
  reason_code varchar(64) NOT NULL,
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  event_id uuid NOT NULL CHECK (substring(event_id::text from 15 for 1)='7'),
  audit_event_id uuid NOT NULL CHECK (substring(audit_event_id::text from 15 for 1)='7'),
  correlation_id varchar(255) NOT NULL,
  causation_id uuid NOT NULL CHECK (substring(causation_id::text from 15 for 1)='7'),
  received_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_return_receipts_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_logistics_shipment_return_receipts_event_id_tenant_id UNIQUE (tenant_id, event_id),
  CONSTRAINT uq_logistics_shipment_return_receipts_return_request_id_tenant_id UNIQUE (tenant_id, return_request_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_return_receipts_tenant_shipment ON logistics.shipment_return_receipts (tenant_id, shipment_id, received_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_return_receipts_created ON logistics.shipment_return_receipts (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_return_receipts_created_cursor ON logistics.shipment_return_receipts (created_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_exception_operations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL CHECK (substring(shipment_id::text from 15 for 1)='7'),
  operation varchar(40) NOT NULL CHECK (operation IN ('record_exception','request_cancellation','cancel_before_dispatch','request_replacement')),
  expected_version bigint NOT NULL CHECK (expected_version>0),
  result_version bigint NOT NULL CHECK (result_version>=expected_version),
  request_digest char(64) NOT NULL CHECK (request_digest~'^[0-9a-f]{64}$'),
  payload_json jsonb NOT NULL,
  event_id uuid NOT NULL CHECK (substring(event_id::text from 15 for 1)='7'),
  audit_event_id uuid NOT NULL CHECK (substring(audit_event_id::text from 15 for 1)='7'),
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_exception_operations_id_tenant_id UNIQUE (id, tenant_id),
  CONSTRAINT uq_logistics_shipment_exception_operations_event_id_tenant_id UNIQUE (tenant_id, event_id),
  CONSTRAINT uq_logistics_shipment_exception_operations_audit_event_id_tenant_id UNIQUE (tenant_id, audit_event_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_exception_operations_shipment ON logistics.shipment_exception_operations (tenant_id, shipment_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_exception_operations_created ON logistics.shipment_exception_operations (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_exception_operations_created_cursor ON logistics.shipment_exception_operations (created_at, id);

CREATE TABLE IF NOT EXISTS logistics.shipment_return_inspections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1)='7'),
  command_id uuid NOT NULL CHECK (substring(command_id::text from 15 for 1)='7'),
  inspection_id uuid NOT NULL CHECK (substring(inspection_id::text from 15 for 1)='7'),
  return_receipt_id uuid NOT NULL CHECK (substring(return_receipt_id::text from 15 for 1)='7'),
  return_request_id uuid NOT NULL CHECK (substring(return_request_id::text from 15 for 1)='7'),
  return_authorization_id uuid NOT NULL CHECK (substring(return_authorization_id::text from 15 for 1)='7'),
  shipment_id uuid NOT NULL CHECK (substring(shipment_id::text from 15 for 1)='7'),
  shipment_version bigint NOT NULL CHECK (shipment_version>0),
  outcome varchar(16) NOT NULL CHECK (outcome IN ('accepted','rejected')),
  condition_code varchar(64) NOT NULL,
  evidence_ref varchar(255) NOT NULL,
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  request_digest char(64) NOT NULL CHECK (request_digest ~ '^[0-9a-f]{64}$'),
  payload_json jsonb NOT NULL,
  event_id uuid NOT NULL CHECK (substring(event_id::text from 15 for 1)='7'),
  audit_event_id uuid NOT NULL CHECK (substring(audit_event_id::text from 15 for 1)='7'),
  actor_user_id uuid NOT NULL CHECK (substring(actor_user_id::text from 15 for 1)='7'),
  request_id uuid NOT NULL CHECK (substring(request_id::text from 15 for 1)='7'),
  correlation_id varchar(255) NOT NULL,
  causation_id uuid NOT NULL CHECK (substring(causation_id::text from 15 for 1)='7'),
  inspected_at timestamptz NOT NULL,
  CONSTRAINT uq_logistics_shipment_return_inspections_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_logistics_shipment_return_inspections_inspection_id_tenant_id UNIQUE (tenant_id, inspection_id),
  CONSTRAINT uq_logistics_shipment_return_inspections_return_receipt_id_tenant_id UNIQUE (tenant_id, return_receipt_id),
  CONSTRAINT uq_logistics_shipment_return_inspections_event_id_tenant_id UNIQUE (tenant_id, event_id),
  CHECK (substring(id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipment_return_inspections_shipment ON logistics.shipment_return_inspections (tenant_id, shipment_id, inspected_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_return_inspections_created ON logistics.shipment_return_inspections (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_shipment_return_inspections_created_cursor ON logistics.shipment_return_inspections (created_at, id);
