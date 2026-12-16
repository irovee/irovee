-- Pilot OSS DDL for inventory: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS inventory;

CREATE TABLE IF NOT EXISTS inventory.batchs (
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
CREATE INDEX IF NOT EXISTS idx_inventory_batchs_code ON inventory.batchs (code);
CREATE INDEX IF NOT EXISTS idx_inventory_batchs_created_at ON inventory.batchs (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_batchs_deleted_at ON inventory.batchs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_inventory_batchs_status ON inventory.batchs (status);
CREATE INDEX IF NOT EXISTS idx_inventory_batchs_tenant ON inventory.batchs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_batchs_tenant_id ON inventory.batchs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_batchs_updated_at ON inventory.batchs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_batchs_tenant_id ON inventory.batchs (id, tenant_id);

CREATE TABLE IF NOT EXISTS inventory.stock_items (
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
CREATE INDEX IF NOT EXISTS idx_inventory_stock_items_code ON inventory.stock_items (code);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_items_created_at ON inventory.stock_items (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_items_deleted_at ON inventory.stock_items (deleted_at);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_items_status ON inventory.stock_items (status);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_items_tenant ON inventory.stock_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_items_tenant_id ON inventory.stock_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_items_updated_at ON inventory.stock_items (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_stock_items_tenant_id ON inventory.stock_items (id, tenant_id);

CREATE TABLE IF NOT EXISTS inventory.stock_movements (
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
CREATE INDEX IF NOT EXISTS idx_inventory_stock_movements_code ON inventory.stock_movements (code);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_movements_created_at ON inventory.stock_movements (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_movements_deleted_at ON inventory.stock_movements (deleted_at);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_movements_status ON inventory.stock_movements (status);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_movements_tenant ON inventory.stock_movements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_movements_tenant_id ON inventory.stock_movements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_stock_movements_updated_at ON inventory.stock_movements (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_stock_movements_tenant_id ON inventory.stock_movements (id, tenant_id);

CREATE TABLE IF NOT EXISTS inventory.warehouses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  branch_id text,
  legal_entity_id text NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_code ON inventory.warehouses (code);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_created_at ON inventory.warehouses (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_deleted_at ON inventory.warehouses (deleted_at);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_status ON inventory.warehouses (status);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_tenant ON inventory.warehouses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_tenant_id ON inventory.warehouses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_updated_at ON inventory.warehouses (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_warehouses_tenant_id ON inventory.warehouses (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_branch_id ON inventory.warehouses (branch_id);
CREATE INDEX IF NOT EXISTS idx_inventory_warehouses_legal_entity_id ON inventory.warehouses (legal_entity_id);

CREATE TABLE IF NOT EXISTS inventory.adjustments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  delta bigint NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  location_id varchar(36) NOT NULL,
  note text,
  reason varchar(120) NOT NULL DEFAULT 'adjustment',
  reference_id varchar(36),
  reference_type varchar(80),
  store_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_created_at ON inventory.adjustments (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_inventory_item_id ON inventory.adjustments (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_location_id ON inventory.adjustments (location_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_reference_id ON inventory.adjustments (reference_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_reference_type ON inventory.adjustments (reference_type);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_store_id ON inventory.adjustments (store_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_tenant_id ON inventory.adjustments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_updated_at ON inventory.adjustments (updated_at);

CREATE TABLE IF NOT EXISTS inventory.items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  cost_cents bigint NOT NULL DEFAULT 0,
  country_code_of_origin varchar(8),
  harmonized_system_code varchar(40),
  requires_shipping boolean NOT NULL DEFAULT true,
  sku varchar(120),
  store_id varchar(36) NOT NULL,
  tracked boolean NOT NULL DEFAULT true,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_items_created_at ON inventory.items (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_items_sku ON inventory.items (sku);
CREATE INDEX IF NOT EXISTS idx_inventory_items_store_id ON inventory.items (store_id);
CREATE INDEX IF NOT EXISTS idx_inventory_items_tenant_id ON inventory.items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_items_updated_at ON inventory.items (updated_at);

CREATE TABLE IF NOT EXISTS inventory.levels (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  available bigint NOT NULL DEFAULT 0,
  committed bigint NOT NULL DEFAULT 0,
  incoming bigint NOT NULL DEFAULT 0,
  inventory_item_id varchar(36) NOT NULL,
  location_id varchar(36) NOT NULL,
  reserved bigint NOT NULL DEFAULT 0,
  store_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (
        available >= 0 AND reserved >= 0 AND committed >= 0 AND incoming >= 0
    ),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_created_at ON inventory.levels (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_inventory_item_id ON inventory.levels (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_location_id ON inventory.levels (location_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_store_id ON inventory.levels (store_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_tenant_id ON inventory.levels (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_updated_at ON inventory.levels (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_levels_stock_identity ON inventory.levels (tenant_id, store_id, location_id, inventory_item_id);

CREATE TABLE IF NOT EXISTS inventory.reservations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  channel_id varchar(36) NOT NULL,
  expires_at timestamptz,
  idempotency_key varchar(160) NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  location_id varchar(36) NOT NULL,
  owner_id varchar(80) NOT NULL,
  owner_type varchar(40) NOT NULL,
  payload_hash varchar(64) NOT NULL,
  quantity bigint NOT NULL,
  release_reason varchar(160),
  released_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'active',
  store_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (quantity > 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_channel_id ON inventory.reservations (channel_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_created_at ON inventory.reservations (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_idempotency_key ON inventory.reservations (idempotency_key);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_inventory_item_id ON inventory.reservations (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_location_id ON inventory.reservations (location_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_owner_id ON inventory.reservations (owner_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_owner_type ON inventory.reservations (owner_type);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_status ON inventory.reservations (status);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_store_id ON inventory.reservations (store_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_tenant_id ON inventory.reservations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_updated_at ON inventory.reservations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_reservations_idempotency ON inventory.reservations (tenant_id, idempotency_key);

CREATE TABLE IF NOT EXISTS inventory.locations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  address1 varchar(255),
  address2 varchar(255),
  city varchar(120),
  code varchar(80) NOT NULL,
  country varchar(120),
  name varchar(200) NOT NULL,
  phone varchar(40),
  province varchar(120),
  store_id varchar(36) NOT NULL,
  timezone varchar(64),
  zip varchar(40),
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_locations_active ON inventory.locations (active);
CREATE INDEX IF NOT EXISTS idx_locations_created_at ON inventory.locations (created_at);
CREATE INDEX IF NOT EXISTS idx_locations_store_id ON inventory.locations (store_id);
CREATE INDEX IF NOT EXISTS idx_locations_tenant_id ON inventory.locations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_locations_updated_at ON inventory.locations (updated_at);
  -- folded unique index uniq_locations_code into constraint uq_inventory_locations_code
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_inventory_locations_code') THEN ALTER TABLE inventory.locations ADD CONSTRAINT uq_inventory_locations_code UNIQUE (code); END IF; END $$;

CREATE TABLE IF NOT EXISTS inventory.transfers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  from_location_id varchar(36) NOT NULL,
  number varchar(40) NOT NULL,
  received_at timestamptz,
  requested_at timestamptz,
  shipped_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'draft',
  store_id varchar(36) NOT NULL,
  to_location_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transfers_created_at ON inventory.transfers (created_at);
CREATE INDEX IF NOT EXISTS idx_transfers_from_location_id ON inventory.transfers (from_location_id);
CREATE INDEX IF NOT EXISTS idx_transfers_status ON inventory.transfers (status);
CREATE INDEX IF NOT EXISTS idx_transfers_store_id ON inventory.transfers (store_id);
CREATE INDEX IF NOT EXISTS idx_transfers_tenant_id ON inventory.transfers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_transfers_to_location_id ON inventory.transfers (to_location_id);
CREATE INDEX IF NOT EXISTS idx_transfers_updated_at ON inventory.transfers (updated_at);
  -- folded unique index uniq_transfers_number into constraint uq_inventory_transfers_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_inventory_transfers_number') THEN ALTER TABLE inventory.transfers ADD CONSTRAINT uq_inventory_transfers_number UNIQUE (number); END IF; END $$;

CREATE TABLE IF NOT EXISTS inventory.transfer_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  quantity bigint NOT NULL DEFAULT 0,
  received_quantity bigint NOT NULL DEFAULT 0,
  store_id varchar(36) NOT NULL,
  transfer_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transfer_items_created_at ON inventory.transfer_items (created_at);
CREATE INDEX IF NOT EXISTS idx_transfer_items_inventory_item_id ON inventory.transfer_items (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_transfer_items_store_id ON inventory.transfer_items (store_id);
CREATE INDEX IF NOT EXISTS idx_transfer_items_tenant_id ON inventory.transfer_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_transfer_items_transfer_id ON inventory.transfer_items (transfer_id);
CREATE INDEX IF NOT EXISTS idx_transfer_items_updated_at ON inventory.transfer_items (updated_at);

CREATE TABLE IF NOT EXISTS inventory.command_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_type varchar(80) NOT NULL,
  command_key varchar(160) NOT NULL,
  payload_hash varchar(64) NOT NULL,
  resource_id varchar(80),
  response jsonb NOT NULL DEFAULT '{}'::jsonb,
  CHECK (jsonb_typeof(response) = 'object'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_command_receipts_tenant_key ON inventory.command_receipts (tenant_id, command_key);
CREATE INDEX IF NOT EXISTS idx_inventory_command_receipts_created_at ON inventory.command_receipts (created_at);

CREATE TABLE IF NOT EXISTS inventory.reservation_groups (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  payload_hash varchar(64) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('active','committed','released')),
  owner_type varchar(40),
  owner_id uuid,
  expires_at timestamptz,
  row_version bigint NOT NULL DEFAULT 1,
  recovery_status text NOT NULL DEFAULT 'none' CHECK (recovery_status IN('none','confirm','defer','compensation_required')),
  recovery_command_id uuid,
  recovery_reason text,
  recovery_source_evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(recovery_source_evidence_refs)='array'),
  recovery_request_digest char(64),
  recovery_result_digest char(64),
  recovery_event_id uuid,
  recovery_audit_event_id uuid,
  CONSTRAINT uq_inventory_reservation_groups_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK (status IN ('active','confirmed','released','expired','rejected')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_groups_tenant ON inventory.reservation_groups (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_groups_created ON inventory.reservation_groups (created_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_groups_updated ON inventory.reservation_groups (updated_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_reservation_groups_owner ON inventory.reservation_groups (tenant_id, owner_type, owner_id) WHERE owner_type IS NOT NULL AND owner_id IS NOT NULL AND status IN ('active','confirmed');
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_groups_expiry ON inventory.reservation_groups (expires_at, id) WHERE status = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS uq_inventory_reservation_recovery_command ON inventory.reservation_groups (tenant_id, recovery_command_id) WHERE recovery_command_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS inventory.reservation_group_items (
  id uuid PRIMARY KEY,
  group_id varchar(36) NOT NULL,
  reservation_id varchar(36) NOT NULL,
  position integer NOT NULL,
  CONSTRAINT uq_inventory_reservation_group_items_group_id_position UNIQUE (group_id, position),
  CONSTRAINT uq_inventory_reservation_group_items_legacy_key UNIQUE (group_id, reservation_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_group_items_group ON inventory.reservation_group_items (group_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_group_items_reservation ON inventory.reservation_group_items (reservation_id);

CREATE TABLE IF NOT EXISTS inventory.item_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_item_id uuid NOT NULL,
  catalog_variant_id uuid NOT NULL,
  stock_code varchar(120) NOT NULL,
  base_uom_id uuid NOT NULL,
  tracking_mode text NOT NULL DEFAULT 'none',
  fractional_allowed boolean NOT NULL DEFAULT false,
  inventory_enabled boolean NOT NULL DEFAULT true,
  negative_stock_policy text NOT NULL DEFAULT 'disallow',
  shelf_life_days integer,
  minimum_receipt_life_days integer,
  minimum_ship_life_days integer,
  default_condition_code varchar(80),
  status text NOT NULL DEFAULT 'active',
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  created_by uuid,
  updated_by uuid,
  row_version bigint NOT NULL DEFAULT 1,
  CHECK (tracking_mode IN ('none', 'lot', 'serial', 'lot_serial')),
  CHECK (status IN ('active', 'inactive', 'archived', 'draft')),
  CHECK (negative_stock_policy IN ('disallow', 'allow', 'warn_only')),
  CHECK (shelf_life_days IS NULL OR shelf_life_days >= 0),
  CHECK (minimum_receipt_life_days IS NULL OR minimum_receipt_life_days >= 0),
  CHECK (minimum_ship_life_days IS NULL OR minimum_ship_life_days >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_item_bindings_active ON inventory.item_bindings (tenant_id, catalog_variant_id) WHERE status = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_item_bindings_tenant_code ON inventory.item_bindings (tenant_id, stock_code);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_item_bindings_tenant_id ON inventory.item_bindings (tenant_id, id);

CREATE TABLE IF NOT EXISTS inventory.item_uoms (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  catalog_uom_id uuid NOT NULL,
  conversion_numerator numeric(28, 9) NOT NULL DEFAULT 1,
  conversion_denominator numeric(28, 9) NOT NULL DEFAULT 1,
  rounding_mode text NOT NULL DEFAULT 'round_half_up',
  quantity_scale integer NOT NULL DEFAULT 9,
  is_stock_uom boolean NOT NULL DEFAULT false,
  is_issue_uom boolean NOT NULL DEFAULT false,
  is_receipt_uom boolean NOT NULL DEFAULT false,
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  status text NOT NULL DEFAULT 'active',
  CHECK (conversion_numerator > 0 AND conversion_denominator > 0),
  CHECK (quantity_scale >= 0 AND quantity_scale <= 18),
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_item_uoms ON inventory.item_uoms (tenant_id, item_binding_id, catalog_uom_id) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS inventory.networks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  name varchar(160) NOT NULL,
  legal_entity_id uuid,
  purpose varchar(120),
  timezone text NOT NULL DEFAULT 'UTC',
  status text NOT NULL DEFAULT 'active',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_networks_tenant_code ON inventory.networks (tenant_id, code);

CREATE TABLE IF NOT EXISTS inventory.nodes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  network_id uuid NOT NULL,
  facility_id uuid,
  warehouse_location_id uuid,
  code varchar(120) NOT NULL,
  name varchar(200) NOT NULL,
  node_type text NOT NULL DEFAULT 'node',
  parent_node_id uuid,
  timezone text NOT NULL DEFAULT 'UTC',
  inventory_managed boolean NOT NULL DEFAULT true,
  virtual_node boolean NOT NULL DEFAULT false,
  transit_node boolean NOT NULL DEFAULT false,
  status text NOT NULL DEFAULT 'active',
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  created_by uuid,
  updated_by uuid,
  CHECK (node_type IN ('node', 'facility', 'warehouse', 'zone', 'bin', 'virtual')),
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_nodes_tenant_network_code ON inventory.nodes (tenant_id, network_id, code);
CREATE INDEX IF NOT EXISTS idx_inventory_nodes_parent_node_id ON inventory.nodes (parent_node_id);

CREATE TABLE IF NOT EXISTS inventory.stock_statuses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  name varchar(200) NOT NULL,
  on_hand boolean NOT NULL DEFAULT true,
  available boolean NOT NULL DEFAULT true,
  reservable boolean NOT NULL DEFAULT true,
  promiseable boolean NOT NULL DEFAULT true,
  transferable boolean NOT NULL DEFAULT true,
  countable boolean NOT NULL DEFAULT true,
  valuation_treatment varchar(120) DEFAULT 'fifo',
  sort_order integer NOT NULL DEFAULT 0,
  status text NOT NULL DEFAULT 'active',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_stock_statuses_tenant_code ON inventory.stock_statuses (tenant_id, code);

CREATE TABLE IF NOT EXISTS inventory.conditions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  name varchar(200) NOT NULL,
  sellable boolean NOT NULL DEFAULT true,
  recoverable boolean NOT NULL DEFAULT true,
  valuation_factor numeric(9,4) NOT NULL DEFAULT 1,
  status text NOT NULL DEFAULT 'active',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (valuation_factor >= 0 AND valuation_factor <= 2),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_conditions_tenant_code ON inventory.conditions (tenant_id, code);

CREATE TABLE IF NOT EXISTS inventory.ownership_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  name varchar(200) NOT NULL,
  title_holder_type varchar(120),
  accounting_treatment varchar(120),
  status text NOT NULL DEFAULT 'active',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_ownership_types_tenant_code ON inventory.ownership_types (tenant_id, code);

CREATE TABLE IF NOT EXISTS inventory.lots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  lot_number varchar(160) NOT NULL,
  vendor_lot_number varchar(160),
  manufactured_at timestamptz,
  received_first_at timestamptz,
  expiry_at timestamptz,
  retest_at timestamptz,
  country_of_origin_code char(3),
  manufacturer_party_id uuid,
  status text NOT NULL DEFAULT 'active',
  attributes_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_by uuid,
  updated_by uuid,
  row_version bigint NOT NULL DEFAULT 1,
  CHECK (status IN ('active', 'quarantine', 'expired', 'released', 'recalled')),
  CHECK (expiry_at IS NULL OR expiry_at >= manufactured_at OR manufactured_at IS NULL),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_lots_tenant_item_lot ON inventory.lots (tenant_id, item_binding_id, lot_number);
CREATE INDEX IF NOT EXISTS idx_inventory_lots_tenant_expiry ON inventory.lots (tenant_id, item_binding_id, expiry_at);

CREATE TABLE IF NOT EXISTS inventory.lot_status_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  lot_id uuid NOT NULL,
  from_status text,
  to_status text NOT NULL,
  reason_code varchar(120),
  effective_at timestamptz NOT NULL DEFAULT NOW(),
  workflow_ref uuid,
  changed_by uuid,
  CHECK (to_status IN ('active', 'quarantine', 'expired', 'released', 'recalled')),
  CHECK (from_status IS NULL OR from_status IN ('active', 'quarantine', 'expired', 'released', 'recalled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_lot_status_history_lot ON inventory.lot_status_history (tenant_id, lot_id, effective_at);

CREATE TABLE IF NOT EXISTS inventory.serials (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  serial_number varchar(200) NOT NULL,
  manufacturer_serial varchar(200),
  lot_id uuid,
  current_stock_identity_id uuid,
  lifecycle_status text NOT NULL DEFAULT 'new',
  commissioned_at timestamptz,
  expiry_at timestamptz,
  warranty_ref text,
  created_by uuid,
  updated_by uuid,
  row_version bigint NOT NULL DEFAULT 1,
  CHECK (lifecycle_status IN ('new', 'active', 'sold', 'damaged', 'disposed', 'scrapped', 'expired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_serials_tenant_item_serial ON inventory.serials (tenant_id, item_binding_id, serial_number);
CREATE INDEX IF NOT EXISTS idx_inventory_serials_lot ON inventory.serials (tenant_id, lot_id);

CREATE TABLE IF NOT EXISTS inventory.stock_identities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  node_id uuid NOT NULL,
  stocking_position_id uuid,
  lot_id uuid,
  serial_id uuid,
  stock_status_id uuid NOT NULL,
  condition_id uuid,
  ownership_type_id uuid,
  owner_party_id uuid,
  project_id uuid,
  cost_group_id uuid,
  dimensional_hash char(64) NOT NULL,
  created_by uuid,
  updated_by uuid,
  CONSTRAINT uq_inventory_stock_identities_dimensional_hash UNIQUE (tenant_id, dimensional_hash),
  CHECK (dimensional_hash ~ '^[0-9a-f]{64}$') NOT VALID,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_stock_identities_node_item ON inventory.stock_identities (tenant_id, node_id, item_binding_id);

CREATE TABLE IF NOT EXISTS inventory.stock_identity_aliases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  stock_identity_id uuid NOT NULL,
  source_system varchar(120) NOT NULL,
  external_identity varchar(200) NOT NULL,
  valid_from timestamptz NOT NULL DEFAULT NOW(),
  valid_to timestamptz,
  status text NOT NULL DEFAULT 'active',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_stock_identity_aliases ON inventory.stock_identity_aliases (tenant_id, source_system, external_identity);

CREATE TABLE IF NOT EXISTS inventory.buckets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  name varchar(200) NOT NULL,
  bucket_class text NOT NULL DEFAULT 'on_hand',
  physical boolean NOT NULL DEFAULT true,
  available_effect boolean NOT NULL DEFAULT true,
  promise_effect boolean NOT NULL DEFAULT true,
  valuation_effect boolean NOT NULL DEFAULT true,
  status text NOT NULL DEFAULT 'active',
  created_by uuid,
  updated_by uuid,
  CHECK (bucket_class IN ('on_hand', 'reserved', 'in_transit', 'incoming', 'damaged', 'quarantine')),
  CHECK (status IN ('active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_buckets_tenant_code ON inventory.buckets (tenant_id, code);

CREATE TABLE IF NOT EXISTS inventory.transactions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transaction_number varchar(120) NOT NULL,
  transaction_type varchar(120) NOT NULL,
  legal_entity_id uuid,
  occurred_at timestamptz NOT NULL,
  recorded_at timestamptz NOT NULL DEFAULT NOW(),
  effective_at timestamptz,
  source_module varchar(80),
  source_type varchar(120),
  source_id uuid,
  source_line_id uuid,
  idempotency_key varchar(160),
  correlation_id uuid,
  causation_id uuid,
  reversal_of_transaction_id uuid,
  posting_status varchar(40) NOT NULL DEFAULT 'posted',
  posted_at timestamptz,
  posted_by uuid,
  description text,
  created_by uuid,
  command_payload_hash char(64),
  movement_status varchar(40),
  evidence_digest char(64),
  row_version bigint NOT NULL DEFAULT 1,
  CHECK (posting_status IN ('draft', 'posted', 'reversed', 'rejected')),
  CHECK ((source_module IS NULL AND source_type IS NULL AND source_id IS NULL)
            OR (source_module IS NOT NULL AND source_type IS NOT NULL AND source_id IS NOT NULL)),
  CHECK (command_payload_hash IS NULL OR command_payload_hash ~ '^[0-9a-f]{64}$'),
  CHECK (evidence_digest IS NULL OR evidence_digest ~ '^[0-9a-f]{64}$'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_transactions_tenant_number ON inventory.transactions (tenant_id, transaction_number);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_transactions_tenant_idempotency ON inventory.transactions (tenant_id, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_inventory_transactions_tenant_source ON inventory.transactions (tenant_id, source_module, source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_inventory_transactions_occurred ON inventory.transactions (tenant_id, occurred_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_transactions_tenant_id ON inventory.transactions (tenant_id, id);

CREATE TABLE IF NOT EXISTS inventory.transaction_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transaction_id uuid NOT NULL,
  entry_sequence integer NOT NULL,
  stock_identity_id uuid NOT NULL,
  bucket_id uuid NOT NULL,
  quantity_delta numeric(28, 9) NOT NULL,
  base_uom_id uuid NOT NULL,
  secondary_quantity_delta numeric(28, 9) NOT NULL DEFAULT 0,
  secondary_uom_id uuid,
  unit_cost numeric(28, 8),
  value_delta numeric(28, 8),
  currency_code char(3),
  valuation_layer_id uuid,
  entry_role text NOT NULL DEFAULT 'debit',
  CHECK (entry_sequence > 0),
  CHECK (entry_role IN ('debit', 'credit')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_transaction_entries_txn_seq ON inventory.transaction_entries (tenant_id, transaction_id, entry_sequence);
CREATE INDEX IF NOT EXISTS idx_inventory_transaction_entries_identity ON inventory.transaction_entries (tenant_id, stock_identity_id, transaction_id);
CREATE INDEX IF NOT EXISTS idx_inventory_transaction_entries_bucket ON inventory.transaction_entries (tenant_id, bucket_id);

CREATE TABLE IF NOT EXISTS inventory.transaction_links (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transaction_id uuid NOT NULL,
  linked_transaction_id uuid NOT NULL,
  link_type varchar(120) NOT NULL,
  linked_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  created_by uuid,
  CHECK (linked_quantity >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_transaction_links_tenant ON inventory.transaction_links (tenant_id, transaction_id, link_type, linked_transaction_id);
CREATE INDEX IF NOT EXISTS idx_inventory_transaction_links_linked ON inventory.transaction_links (tenant_id, linked_transaction_id, link_type);

CREATE TABLE IF NOT EXISTS inventory.transaction_reversals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  original_transaction_id uuid NOT NULL,
  reversal_transaction_id uuid NOT NULL,
  reason_code varchar(160) NOT NULL,
  authorized_by uuid,
  reversed_at timestamptz NOT NULL DEFAULT NOW(),
  CHECK (original_transaction_id <> reversal_transaction_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_transaction_reversals_original ON inventory.transaction_reversals (tenant_id, original_transaction_id);

CREATE TABLE IF NOT EXISTS inventory.balances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  stock_identity_id uuid NOT NULL,
  bucket_id uuid NOT NULL,
  quantity numeric(28, 9) NOT NULL DEFAULT 0,
  secondary_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  last_entry_id uuid,
  last_occurred_at timestamptz,
  projection_version bigint NOT NULL DEFAULT 0,
  CONSTRAINT uq_inventory_balances_legacy_key UNIQUE (tenant_id, stock_identity_id, bucket_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS inventory.item_node_balances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  node_id uuid NOT NULL,
  on_hand_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  reserved_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  allocated_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  unavailable_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  in_transit_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  incoming_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  available_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  promiseable_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  projection_version bigint NOT NULL DEFAULT 0,
  CONSTRAINT uq_inventory_item_node_balances_legacy_key UNIQUE (tenant_id, item_binding_id, node_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS inventory.projection_offsets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  projection_name varchar(120) NOT NULL,
  partition_key varchar(120) NOT NULL DEFAULT 'default',
  last_entry_id uuid,
  last_recorded_at timestamptz,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_inventory_projection_offsets_legacy_key UNIQUE (tenant_id, projection_name, partition_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS inventory.reservation_demands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  group_id uuid NOT NULL,
  owner_line_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  requested_quantity numeric(28, 9) NOT NULL,
  uom_id uuid NOT NULL,
  required_by_at timestamptz,
  ship_to_service_area_id uuid,
  substitution_policy text DEFAULT 'none',
  split_policy text DEFAULT 'no_split',
  priority integer NOT NULL DEFAULT 0,
  status text NOT NULL DEFAULT 'open',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('open', 'partially_fulfilled', 'fulfilled', 'cancelled')),
  CHECK (requested_quantity > 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_demands_open ON inventory.reservation_demands (tenant_id, status, required_by_at) WHERE status IN ('open', 'partially_fulfilled');

CREATE TABLE IF NOT EXISTS inventory.reservation_status_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  reservation_id uuid NOT NULL,
  from_status text,
  to_status text NOT NULL,
  quantity numeric(28, 9) NOT NULL DEFAULT 0,
  reason_code varchar(120),
  effective_at timestamptz NOT NULL DEFAULT NOW(),
  actor_id uuid,
  transaction_id uuid,
  CHECK (from_status IS NULL OR from_status IN ('pending', 'active', 'committed', 'released', 'rejected')),
  CHECK (to_status IN ('pending', 'active', 'committed', 'released', 'rejected')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_status_history_reservation ON inventory.reservation_status_history (tenant_id, reservation_id, effective_at);

CREATE TABLE IF NOT EXISTS inventory.expected_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  receipt_number varchar(120) NOT NULL,
  node_id uuid NOT NULL,
  source_module varchar(120),
  source_type varchar(120),
  source_id uuid,
  supplier_party_id uuid,
  expected_from timestamptz,
  expected_to timestamptz,
  receipt_type varchar(80),
  status text NOT NULL DEFAULT 'planned',
  closed_at timestamptz,
  created_by uuid,
  updated_by uuid,
  row_version bigint NOT NULL DEFAULT 1,
  CHECK (status IN ('planned', 'open', 'closed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_expected_receipts_tenant_number ON inventory.expected_receipts (tenant_id, receipt_number);

CREATE TABLE IF NOT EXISTS inventory.expected_receipt_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  expected_receipt_id uuid NOT NULL,
  source_line_id uuid,
  item_binding_id uuid NOT NULL,
  expected_quantity numeric(28, 9) NOT NULL,
  received_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  rejected_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  uom_id uuid NOT NULL,
  expected_lot_id uuid,
  over_under_tolerance numeric(9, 4),
  status text NOT NULL DEFAULT 'open',
  created_by uuid,
  updated_by uuid,
  CHECK (
        expected_quantity >= 0 AND received_quantity >= 0 AND rejected_quantity >= 0
    ),
  CHECK (status IN ('open', 'partial', 'received', 'closed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_expected_receipt_lines_receipt ON inventory.expected_receipt_lines (tenant_id, expected_receipt_id);

CREATE TABLE IF NOT EXISTS inventory.receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  receipt_number varchar(120) NOT NULL,
  node_id uuid NOT NULL,
  expected_receipt_id uuid,
  receipt_type varchar(80),
  source_module varchar(120),
  source_type varchar(120),
  source_id uuid,
  arrived_at timestamptz,
  receiving_started_at timestamptz,
  completed_at timestamptz,
  received_by uuid,
  status text NOT NULL DEFAULT 'open',
  row_version bigint NOT NULL DEFAULT 1,
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('open', 'in_progress', 'completed', 'closed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_receipts_tenant_number ON inventory.receipts (tenant_id, receipt_number);

CREATE TABLE IF NOT EXISTS inventory.receipt_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  receipt_id uuid NOT NULL,
  expected_receipt_line_id uuid,
  item_binding_id uuid NOT NULL,
  received_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  accepted_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  rejected_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  uom_id uuid NOT NULL,
  lot_id uuid,
  serial_capture_required boolean NOT NULL DEFAULT false,
  condition_id uuid,
  ownership_type_id uuid,
  owner_party_id uuid,
  status text NOT NULL DEFAULT 'open',
  transaction_id uuid,
  created_by uuid,
  updated_by uuid,
  CHECK (
        received_quantity >= 0 AND accepted_quantity >= 0 AND rejected_quantity >= 0
    ),
  CHECK (status IN ('open', 'partially_accepted', 'accepted', 'dispositioned', 'closed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_receipt_lines_receipt ON inventory.receipt_lines (tenant_id, receipt_id);

CREATE TABLE IF NOT EXISTS inventory.issue_orders (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  issue_number varchar(120) NOT NULL,
  node_id uuid NOT NULL,
  source_module varchar(120),
  source_type varchar(120),
  source_id uuid,
  issue_type varchar(120) NOT NULL DEFAULT 'pick',
  required_at timestamptz,
  priority integer NOT NULL DEFAULT 0,
  status text NOT NULL DEFAULT 'open',
  completed_at timestamptz,
  row_version bigint NOT NULL DEFAULT 1,
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('open', 'in_progress', 'completed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_issue_orders_tenant_number ON inventory.issue_orders (tenant_id, issue_number);

CREATE TABLE IF NOT EXISTS inventory.issue_order_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  issue_order_id uuid NOT NULL,
  source_line_id uuid,
  item_binding_id uuid NOT NULL,
  requested_quantity numeric(28, 9) NOT NULL,
  allocated_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  issued_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  uom_id uuid NOT NULL,
  reservation_demand_id uuid,
  lot_policy text,
  substitution_policy text,
  status text NOT NULL DEFAULT 'open',
  created_by uuid,
  updated_by uuid,
  CHECK (
        requested_quantity >= 0 AND allocated_quantity >= 0 AND issued_quantity >= 0
    ),
  CHECK (status IN ('open', 'allocated', 'issued', 'closed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_issue_order_lines_order ON inventory.issue_order_lines (tenant_id, issue_order_id, status);

CREATE TABLE IF NOT EXISTS inventory.issue_confirmations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  issue_line_id uuid NOT NULL,
  stock_identity_id uuid NOT NULL,
  quantity numeric(28, 9) NOT NULL,
  uom_id uuid NOT NULL,
  confirmed_at timestamptz NOT NULL DEFAULT NOW(),
  confirmed_by uuid NOT NULL,
  shipment_id uuid,
  package_id uuid,
  transaction_id uuid,
  CHECK (quantity > 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_issue_confirmations_line ON inventory.issue_confirmations (tenant_id, issue_line_id);

CREATE TABLE IF NOT EXISTS inventory.inventory_transfers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transfer_number varchar(120) NOT NULL,
  from_node_id uuid NOT NULL,
  to_node_id uuid NOT NULL,
  route_id uuid,
  transfer_type varchar(120) NOT NULL DEFAULT 'internal',
  requested_at timestamptz NOT NULL DEFAULT NOW(),
  planned_ship_at timestamptz,
  planned_receive_at timestamptz,
  priority integer NOT NULL DEFAULT 0,
  status text NOT NULL DEFAULT 'open',
  source_ref uuid,
  row_version bigint NOT NULL DEFAULT 1,
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('open', 'in_transit', 'received', 'disputed', 'cancelled')),
  CHECK (from_node_id <> to_node_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_transfers_tenant_number ON inventory.inventory_transfers (tenant_id, transfer_number);
CREATE INDEX IF NOT EXISTS idx_inventory_transfers_status ON inventory.inventory_transfers (tenant_id, status);

CREATE TABLE IF NOT EXISTS inventory.transfer_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transfer_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  requested_quantity numeric(28, 9) NOT NULL,
  approved_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  shipped_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  received_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  rejected_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  uom_id uuid NOT NULL,
  stock_status_policy varchar(120),
  lot_policy varchar(120),
  status text NOT NULL DEFAULT 'open',
  created_by uuid,
  updated_by uuid,
  CHECK (
        requested_quantity >= 0
        AND approved_quantity >= 0
        AND shipped_quantity >= 0
        AND received_quantity >= 0
        AND rejected_quantity >= 0
    ),
  CHECK (status IN ('open', 'allocated', 'shipped', 'received', 'closed', 'disputed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_transfer_lines_transfer ON inventory.transfer_lines (tenant_id, transfer_id);

CREATE TABLE IF NOT EXISTS inventory.transfer_shipments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transfer_id uuid NOT NULL,
  shipping_shipment_id uuid,
  shipped_at timestamptz,
  from_node_id uuid NOT NULL,
  in_transit_node_id uuid,
  status text NOT NULL DEFAULT 'open',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('open', 'in_transit', 'delivered', 'disputed', 'closed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_transfer_shipments_transfer ON inventory.transfer_shipments (tenant_id, transfer_id, status);

CREATE TABLE IF NOT EXISTS inventory.transfer_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transfer_id uuid NOT NULL,
  transfer_shipment_id uuid NOT NULL,
  receipt_id uuid,
  received_at timestamptz,
  status text NOT NULL DEFAULT 'open',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('open', 'partial', 'completed', 'disputed', 'closed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS inventory.transfer_receipt_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transfer_receipt_id uuid NOT NULL,
  transfer_line_id uuid NOT NULL,
  shipped_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  received_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  damaged_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  missing_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  receipt_transaction_id uuid,
  created_by uuid,
  updated_by uuid,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS inventory.adjustment_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  adjustment_number varchar(120) NOT NULL,
  node_id uuid NOT NULL,
  adjustment_type varchar(120) NOT NULL,
  reason_code varchar(160) NOT NULL,
  source_type varchar(120),
  source_id uuid,
  requested_at timestamptz NOT NULL DEFAULT NOW(),
  requested_by uuid,
  justification text,
  total_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  estimated_value numeric(28, 8),
  currency_code char(3),
  workflow_ref uuid,
  status text NOT NULL DEFAULT 'open',
  row_version bigint NOT NULL DEFAULT 1,
  CHECK (status IN ('open', 'approved', 'posted', 'rejected', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_adjustment_requests_tenant_number ON inventory.adjustment_requests (tenant_id, adjustment_number);

CREATE TABLE IF NOT EXISTS inventory.adjustment_request_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  request_id uuid NOT NULL,
  stock_identity_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  expected_quantity numeric(28, 9) NOT NULL,
  counted_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  delta_quantity numeric(28, 9) NOT NULL DEFAULT 0,
  uom_id uuid NOT NULL,
  unit_cost_snapshot numeric(28, 8),
  value_delta numeric(28, 8),
  note text,
  status text NOT NULL DEFAULT 'open',
  created_by uuid,
  updated_by uuid,
  CHECK (status IN ('open', 'validated', 'posted', 'rejected')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustment_request_lines_request ON inventory.adjustment_request_lines (tenant_id, request_id, status);

CREATE TABLE IF NOT EXISTS inventory.adjustment_postings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  request_id uuid NOT NULL,
  transaction_id uuid NOT NULL,
  accounting_posting_ref uuid,
  posted_at timestamptz NOT NULL DEFAULT NOW(),
  posted_by uuid,
  reversal_posting_id uuid,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS inventory.reservation_allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  group_id uuid NOT NULL,
  demand_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  node_id uuid NOT NULL,
  lot_id uuid,
  serial_id uuid,
  quantity numeric(28,9) NOT NULL CHECK (quantity > 0),
  uom_id uuid NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('reserved','confirmed','released','expired','rejected')),
  expires_at timestamptz NOT NULL,
  release_reason varchar(240),
  CONSTRAINT uq_inventory_reservation_allocations_demand_id_group_id_lot_id_node_id_serial_id_tenant_id UNIQUE (tenant_id, group_id, demand_id, node_id, lot_id, serial_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_allocations_group ON inventory.reservation_allocations (tenant_id, group_id, id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_allocations_expiry ON inventory.reservation_allocations (expires_at, id) WHERE status = 'reserved';
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_allocations_tenant_cursor ON inventory.reservation_allocations (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_allocations_created_cursor ON inventory.reservation_allocations (created_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservation_allocations_updated_cursor ON inventory.reservation_allocations (updated_at, id);

CREATE TABLE IF NOT EXISTS inventory.reconciliation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  node_id uuid NOT NULL,
  projected_on_hand numeric(28,9) NOT NULL,
  ledger_on_hand numeric(28,9) NOT NULL,
  projected_reserved numeric(28,9) NOT NULL,
  reservation_reserved numeric(28,9) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('matched','failed')),
  evidence_digest char(64) NOT NULL,
  checked_at TIMESTAMPTZ NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reconciliation_runs_identity ON inventory.reconciliation_runs (tenant_id, item_binding_id, node_id, checked_at);
CREATE INDEX IF NOT EXISTS idx_inventory_reconciliation_runs_tenant_cursor ON inventory.reconciliation_runs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_inventory_reconciliation_runs_checked_cursor ON inventory.reconciliation_runs (checked_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_reconciliation_runs_created_cursor ON inventory.reconciliation_runs (created_at, id);

CREATE TABLE IF NOT EXISTS inventory.valuation_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  cost_group_id uuid,
  method varchar(32) NOT NULL CHECK (method IN ('standard_cost','weighted_average')),
  currency_code char(3) NOT NULL CHECK (currency_code ~ '^[A-Z]{3}$'),
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  standard_unit_cost_minor bigint NOT NULL DEFAULT 0,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  approval_reference varchar(255) NOT NULL,
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  published_at timestamptz NOT NULL,
  idempotency_key varchar(255) NOT NULL,
  command_payload_hash char(64) NOT NULL CHECK (command_payload_hash ~ '^[0-9a-f]{64}$'),
  CONSTRAINT uq_inventory_valuation_policies_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_inventory_valuation_policies_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK ((method='standard_cost' AND standard_unit_cost_minor>0) OR (method='weighted_average' AND standard_unit_cost_minor=0)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_policy_effective ON inventory.valuation_policies (tenant_id, item_binding_id, cost_group_id, effective_from);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_policy_published ON inventory.valuation_policies (tenant_id, published_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_policy_created ON inventory.valuation_policies (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_policy_created_cursor ON inventory.valuation_policies (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS inventory.source_costs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  movement_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  source_type varchar(64) NOT NULL,
  source_id uuid NOT NULL,
  source_version bigint NOT NULL CHECK (source_version > 0),
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  currency_code char(3) NOT NULL CHECK (currency_code ~ '^[A-Z]{3}$'),
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  CONSTRAINT uq_inventory_source_costs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_inventory_source_costs_movement_id_tenant_id UNIQUE (tenant_id, movement_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_source_cost_created ON inventory.source_costs (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_source_cost_created_cursor ON inventory.source_costs (created_at, tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_inventory_source_cost_movement_fk ON inventory.source_costs (tenant_id, movement_id);

CREATE TABLE IF NOT EXISTS inventory.weighted_cost_balances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  cost_group_id uuid,
  currency_code char(3) NOT NULL CHECK (currency_code ~ '^[A-Z]{3}$'),
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  quantity numeric(30,9) NOT NULL DEFAULT 0 CHECK (quantity >= 0),
  carrying_amount_minor bigint NOT NULL DEFAULT 0 CHECK (carrying_amount_minor >= 0),
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  CONSTRAINT uq_inventory_weighted_cost_balances_id_tenant_id UNIQUE (tenant_id, id),
  CHECK ((quantity=0 AND carrying_amount_minor=0) OR quantity>0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_weighted_cost_updated ON inventory.weighted_cost_balances (tenant_id, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_weighted_cost_updated_cursor ON inventory.weighted_cost_balances (updated_at, tenant_id, id);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_weighted_cost_dimension ON inventory.weighted_cost_balances (tenant_id, item_binding_id, currency_code, COALESCE(cost_group_id, '00000000-0000-0000-0000-000000000000'::uuid));

CREATE TABLE IF NOT EXISTS inventory.valuation_movements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  movement_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  cost_group_id uuid,
  policy_id uuid NOT NULL,
  policy_version bigint NOT NULL CHECK (policy_version > 0),
  method varchar(32) NOT NULL CHECK (method IN ('standard_cost','weighted_average')),
  quantity numeric(30,9) NOT NULL CHECK (quantity > 0),
  amount_minor bigint NOT NULL CHECK (amount_minor > 0),
  currency_code char(3) NOT NULL CHECK (currency_code ~ '^[A-Z]{3}$'),
  currency_exponent smallint NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  source_cost_id uuid,
  related_valuation_id uuid,
  reversal_of_valuation_id uuid,
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  effective_at timestamptz NOT NULL,
  recorded_at timestamptz NOT NULL,
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  reversal_reason varchar(255),
  idempotency_key varchar(255),
  command_payload_hash char(64),
  CONSTRAINT uq_inventory_valuation_movements_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_inventory_valuation_movements_movement_id_tenant_id UNIQUE (tenant_id, movement_id),
  CHECK (
        (reversal_of_valuation_id IS NULL AND reversal_reason IS NULL AND idempotency_key IS NULL AND command_payload_hash IS NULL)
        OR
        (reversal_of_valuation_id IS NOT NULL AND reversal_reason IS NOT NULL AND idempotency_key IS NOT NULL AND command_payload_hash ~ '^[0-9a-f]{64}$')
    ),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_item_time ON inventory.valuation_movements (tenant_id, item_binding_id, effective_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_policy_fk ON inventory.valuation_movements (tenant_id, policy_id);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_source_cost_fk ON inventory.valuation_movements (tenant_id, source_cost_id);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_related_fk ON inventory.valuation_movements (tenant_id, related_valuation_id);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_reversal_fk ON inventory.valuation_movements (tenant_id, reversal_of_valuation_id);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_recorded ON inventory.valuation_movements (tenant_id, recorded_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_valuation_movement_fk ON inventory.valuation_movements (tenant_id, movement_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_valuation_reversal_original ON inventory.valuation_movements (tenant_id, reversal_of_valuation_id) WHERE reversal_of_valuation_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_valuation_reversal_idempotency ON inventory.valuation_movements (tenant_id, idempotency_key) WHERE idempotency_key IS NOT NULL;

CREATE TABLE IF NOT EXISTS inventory.movement_projection_deltas (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  transaction_id uuid NOT NULL,
  item_binding_id uuid NOT NULL,
  node_id uuid NOT NULL,
  on_hand_delta numeric(30,9) NOT NULL DEFAULT 0,
  available_delta numeric(30,9) NOT NULL DEFAULT 0,
  promiseable_delta numeric(30,9) NOT NULL DEFAULT 0,
  allocated_delta numeric(30,9) NOT NULL DEFAULT 0,
  in_transit_delta numeric(30,9) NOT NULL DEFAULT 0,
  unavailable_delta numeric(30,9) NOT NULL DEFAULT 0,
  CONSTRAINT uq_inventory_movement_projection_deltas_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_inventory_movement_projection_deltas_item_binding_id_node_id_tenant_id_transaction_id UNIQUE (tenant_id, transaction_id, item_binding_id, node_id),
  CHECK (
        on_hand_delta<>0 OR available_delta<>0 OR promiseable_delta<>0 OR allocated_delta<>0 OR in_transit_delta<>0 OR unavailable_delta<>0
    ),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_projection_delta_transaction ON inventory.movement_projection_deltas (tenant_id, transaction_id);
CREATE INDEX IF NOT EXISTS idx_inventory_projection_delta_created ON inventory.movement_projection_deltas (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_projection_delta_created_cursor ON inventory.movement_projection_deltas (created_at, tenant_id, id);

CREATE TABLE IF NOT EXISTS inventory.cancellation_release_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idempotency_key text NOT NULL,
  request_digest char(64) NOT NULL,
  cancellation_id uuid NOT NULL,
  reservation_id uuid NOT NULL,
  terminal_event_id uuid NOT NULL,
  result_json jsonb NOT NULL,
  CONSTRAINT uq_inventory_cancellation_receipt_key UNIQUE (tenant_id, idempotency_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_cancellation_receipt_reservation ON inventory.cancellation_release_receipts (tenant_id, reservation_id, created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_cancellation_receipt_purge ON inventory.cancellation_release_receipts (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_inventory_cancellation_receipt_created_cursor ON inventory.cancellation_release_receipts (created_at, id);
