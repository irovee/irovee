-- Pilot OSS DDL for shopping: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS shopping;

CREATE TABLE IF NOT EXISTS shopping.carts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  customer_id varchar(36),
  email varchar(320),
  status varchar(40) NOT NULL DEFAULT 'open',
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  subtotal_cents bigint NOT NULL DEFAULT 0,
  discount_cents bigint NOT NULL DEFAULT 0,
  tax_cents bigint NOT NULL DEFAULT 0,
  shipping_cents bigint NOT NULL DEFAULT 0,
  total_cents bigint NOT NULL DEFAULT 0,
  created_by varchar(64),
  updated_by varchar(64),
  source_channel_id varchar(36),
  CONSTRAINT uq_carts_tenant_id_id UNIQUE (tenant_id, id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_carts_customer_id ON shopping.carts (customer_id);
CREATE INDEX IF NOT EXISTS idx_carts_email ON shopping.carts (email);
CREATE INDEX IF NOT EXISTS idx_carts_status ON shopping.carts (status);
CREATE INDEX IF NOT EXISTS idx_carts_store_id ON shopping.carts (store_id);
CREATE INDEX IF NOT EXISTS idx_carts_tenant_id ON shopping.carts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_carts_tenant_source_channel ON shopping.carts (tenant_id, source_channel_id);
CREATE INDEX IF NOT EXISTS idx_carts_source_channel_id ON shopping.carts (source_channel_id);
CREATE INDEX IF NOT EXISTS idx_carts_created_at ON shopping.carts (created_at);
CREATE INDEX IF NOT EXISTS idx_carts_updated_at ON shopping.carts (updated_at);

CREATE TABLE IF NOT EXISTS shopping.cart_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  cart_id varchar(36) NOT NULL,
  product_id varchar(36) NOT NULL,
  variant_id varchar(36),
  title varchar(255) NOT NULL,
  sku varchar(120),
  price_cents bigint NOT NULL DEFAULT 0,
  quantity bigint NOT NULL DEFAULT 1,
  requires_shipping boolean NOT NULL DEFAULT true,
  taxable boolean NOT NULL DEFAULT true,
  line_total_cents bigint NOT NULL DEFAULT 0,
  created_by varchar(64),
  updated_by varchar(64),
  inventory_item_id varchar(36),
  metadata jsonb NOT NULL DEFAULT '{}',
  CONSTRAINT uq_cart_items_tenant_id_id UNIQUE (tenant_id, id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_cart_items_cart_id ON shopping.cart_items (cart_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_product_id ON shopping.cart_items (product_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_sku ON shopping.cart_items (sku);
CREATE INDEX IF NOT EXISTS idx_cart_items_store_id ON shopping.cart_items (store_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_tenant_id ON shopping.cart_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_variant_id ON shopping.cart_items (variant_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_tenant_inventory_item ON shopping.cart_items (tenant_id, inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_inventory_item_id ON shopping.cart_items (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_created_at ON shopping.cart_items (created_at);
CREATE INDEX IF NOT EXISTS idx_cart_items_updated_at ON shopping.cart_items (updated_at);

CREATE TABLE IF NOT EXISTS shopping.customers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  email varchar(320) NOT NULL,
  first_name varchar(120),
  last_name varchar(120),
  phone varchar(40),
  accepts_marketing boolean NOT NULL DEFAULT false,
  state varchar(40) NOT NULL DEFAULT 'enabled',
  tags text,
  note text,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_customers_email ON shopping.customers (email);
CREATE INDEX IF NOT EXISTS idx_customers_phone ON shopping.customers (phone);
CREATE INDEX IF NOT EXISTS idx_customers_state ON shopping.customers (state);
CREATE INDEX IF NOT EXISTS idx_customers_store_id ON shopping.customers (store_id);
CREATE INDEX IF NOT EXISTS idx_customers_tenant_id ON shopping.customers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_customers_created_at ON shopping.customers (created_at);
CREATE INDEX IF NOT EXISTS idx_customers_updated_at ON shopping.customers (updated_at);

CREATE TABLE IF NOT EXISTS shopping.customer_addresses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  customer_id varchar(36) NOT NULL,
  first_name varchar(120),
  last_name varchar(120),
  company varchar(160),
  address1 varchar(255) NOT NULL,
  address2 varchar(255),
  city varchar(120) NOT NULL,
  province varchar(120),
  country varchar(120) NOT NULL,
  zip varchar(40),
  phone varchar(40),
  is_default boolean NOT NULL DEFAULT false,
  address_type varchar(40) NOT NULL DEFAULT 'shipping',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_customer_id ON shopping.customer_addresses (customer_id);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_store_id ON shopping.customer_addresses (store_id);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_tenant_id ON shopping.customer_addresses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_created_at ON shopping.customer_addresses (created_at);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_updated_at ON shopping.customer_addresses (updated_at);

CREATE TABLE IF NOT EXISTS shopping.fulfillments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  order_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'pending',
  tracking_company varchar(120),
  tracking_number varchar(120),
  tracking_url varchar(1000),
  location_id varchar(36),
  created_by varchar(64),
  updated_by varchar(64),
  shipped_at timestamptz,
  delivered_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fulfillments_location_id ON shopping.fulfillments (location_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_order_id ON shopping.fulfillments (order_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_status ON shopping.fulfillments (status);
CREATE INDEX IF NOT EXISTS idx_fulfillments_store_id ON shopping.fulfillments (store_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_tenant_id ON shopping.fulfillments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_tracking_number ON shopping.fulfillments (tracking_number);
CREATE INDEX IF NOT EXISTS idx_fulfillments_created_at ON shopping.fulfillments (created_at);
CREATE INDEX IF NOT EXISTS idx_fulfillments_updated_at ON shopping.fulfillments (updated_at);

CREATE TABLE IF NOT EXISTS shopping.fulfillment_orders (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  order_id varchar(36) NOT NULL,
  location_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'open',
  request_status varchar(40) NOT NULL DEFAULT 'unsubmitted',
  created_by varchar(64),
  updated_by varchar(64),
  scheduled_at timestamptz,
  closed_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_location_id ON shopping.fulfillment_orders (location_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_order_id ON shopping.fulfillment_orders (order_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_request_status ON shopping.fulfillment_orders (request_status);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_status ON shopping.fulfillment_orders (status);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_store_id ON shopping.fulfillment_orders (store_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_tenant_id ON shopping.fulfillment_orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_created_at ON shopping.fulfillment_orders (created_at);
CREATE INDEX IF NOT EXISTS idx_fulfillment_orders_updated_at ON shopping.fulfillment_orders (updated_at);

CREATE TABLE IF NOT EXISTS shopping.inventory_adjustments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  location_id varchar(36) NOT NULL,
  delta bigint NOT NULL,
  reason varchar(120) NOT NULL DEFAULT 'adjustment',
  reference_type varchar(80),
  reference_id varchar(36),
  note text,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_inventory_item_id ON shopping.inventory_adjustments (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_location_id ON shopping.inventory_adjustments (location_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_reference_id ON shopping.inventory_adjustments (reference_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_reference_type ON shopping.inventory_adjustments (reference_type);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_store_id ON shopping.inventory_adjustments (store_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_tenant_id ON shopping.inventory_adjustments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_created_at ON shopping.inventory_adjustments (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_adjustments_updated_at ON shopping.inventory_adjustments (updated_at);

CREATE TABLE IF NOT EXISTS shopping.inventory_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  sku varchar(120),
  tracked boolean NOT NULL DEFAULT true,
  cost_cents bigint NOT NULL DEFAULT 0,
  country_code_of_origin varchar(8),
  harmonized_system_code varchar(40),
  requires_shipping boolean NOT NULL DEFAULT true,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_items_sku ON shopping.inventory_items (sku);
CREATE INDEX IF NOT EXISTS idx_inventory_items_store_id ON shopping.inventory_items (store_id);
CREATE INDEX IF NOT EXISTS idx_inventory_items_tenant_id ON shopping.inventory_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_items_created_at ON shopping.inventory_items (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_items_updated_at ON shopping.inventory_items (updated_at);

CREATE TABLE IF NOT EXISTS shopping.inventory_levels (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  location_id varchar(36) NOT NULL,
  available bigint NOT NULL DEFAULT 0,
  committed bigint NOT NULL DEFAULT 0,
  incoming bigint NOT NULL DEFAULT 0,
  created_by varchar(64),
  updated_by varchar(64),
  reserved bigint NOT NULL DEFAULT 0,
  CHECK (available >= 0),
  CHECK (reserved >= 0),
  CHECK (committed >= 0),
  CHECK (incoming >= 0),
  CHECK ((available - reserved - committed) >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_inventory_item_id ON shopping.inventory_levels (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_location_id ON shopping.inventory_levels (location_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_store_id ON shopping.inventory_levels (store_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_tenant_id ON shopping.inventory_levels (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_tenant_item_location ON shopping.inventory_levels (tenant_id, inventory_item_id, location_id);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_created_at ON shopping.inventory_levels (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_levels_updated_at ON shopping.inventory_levels (updated_at);

CREATE TABLE IF NOT EXISTS shopping.invoices (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  order_id varchar(36),
  number varchar(40) NOT NULL,
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  subtotal_cents bigint NOT NULL DEFAULT 0,
  tax_cents bigint NOT NULL DEFAULT 0,
  discount_cents bigint NOT NULL DEFAULT 0,
  total_cents bigint NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'draft',
  external_ref varchar(255),
  created_by varchar(64),
  updated_by varchar(64),
  issued_at timestamptz,
  due_at timestamptz,
  paid_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_invoices_external_ref ON shopping.invoices (external_ref);
CREATE INDEX IF NOT EXISTS idx_invoices_order_id ON shopping.invoices (order_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status ON shopping.invoices (status);
CREATE INDEX IF NOT EXISTS idx_invoices_store_id ON shopping.invoices (store_id);
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_id ON shopping.invoices (tenant_id);
  -- folded unique index uniq_invoices_number into constraint uq_shopping_invoices_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_invoices_number') THEN ALTER TABLE shopping.invoices ADD CONSTRAINT uq_shopping_invoices_number UNIQUE (number); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_invoices_created_at ON shopping.invoices (created_at);
CREATE INDEX IF NOT EXISTS idx_invoices_updated_at ON shopping.invoices (updated_at);

CREATE TABLE IF NOT EXISTS shopping.locations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  code varchar(80) NOT NULL,
  active boolean NOT NULL DEFAULT true,
  address1 varchar(255),
  address2 varchar(255),
  city varchar(120),
  province varchar(120),
  country varchar(120),
  zip varchar(40),
  phone varchar(40),
  timezone varchar(64),
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_locations_active ON shopping.locations (active);
CREATE INDEX IF NOT EXISTS idx_locations_store_id ON shopping.locations (store_id);
CREATE INDEX IF NOT EXISTS idx_locations_tenant_id ON shopping.locations (tenant_id);
  -- folded unique index uniq_locations_code into constraint uq_shopping_locations_code
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_locations_code') THEN ALTER TABLE shopping.locations ADD CONSTRAINT uq_shopping_locations_code UNIQUE (code); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_locations_created_at ON shopping.locations (created_at);
CREATE INDEX IF NOT EXISTS idx_locations_updated_at ON shopping.locations (updated_at);

CREATE TABLE IF NOT EXISTS shopping.order_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  order_id varchar(36) NOT NULL,
  product_id varchar(36) NOT NULL,
  variant_id varchar(36),
  title varchar(255) NOT NULL,
  sku varchar(120),
  price_cents bigint NOT NULL DEFAULT 0,
  quantity bigint NOT NULL DEFAULT 1,
  discount_cents bigint NOT NULL DEFAULT 0,
  tax_cents bigint NOT NULL DEFAULT 0,
  line_total_cents bigint NOT NULL DEFAULT 0,
  fulfillment_state varchar(40) NOT NULL DEFAULT 'unfulfilled',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_order_items_fulfillment_state ON shopping.order_items (fulfillment_state);
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON shopping.order_items (order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON shopping.order_items (product_id);
CREATE INDEX IF NOT EXISTS idx_order_items_sku ON shopping.order_items (sku);
CREATE INDEX IF NOT EXISTS idx_order_items_store_id ON shopping.order_items (store_id);
CREATE INDEX IF NOT EXISTS idx_order_items_tenant_id ON shopping.order_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_items_variant_id ON shopping.order_items (variant_id);
CREATE INDEX IF NOT EXISTS idx_order_items_created_at ON shopping.order_items (created_at);
CREATE INDEX IF NOT EXISTS idx_order_items_updated_at ON shopping.order_items (updated_at);

CREATE TABLE IF NOT EXISTS shopping.payments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  order_id varchar(36) NOT NULL,
  gateway varchar(80) NOT NULL,
  transaction_id varchar(120),
  amount_cents bigint NOT NULL DEFAULT 0,
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  status varchar(40) NOT NULL DEFAULT 'pending',
  failure_reason text,
  created_by varchar(64),
  updated_by varchar(64),
  authorized_at timestamptz,
  captured_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payments_gateway ON shopping.payments (gateway);
CREATE INDEX IF NOT EXISTS idx_payments_order_id ON shopping.payments (order_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON shopping.payments (status);
CREATE INDEX IF NOT EXISTS idx_payments_store_id ON shopping.payments (store_id);
CREATE INDEX IF NOT EXISTS idx_payments_tenant_id ON shopping.payments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payments_transaction_id ON shopping.payments (transaction_id);
CREATE INDEX IF NOT EXISTS idx_payments_created_at ON shopping.payments (created_at);
CREATE INDEX IF NOT EXISTS idx_payments_updated_at ON shopping.payments (updated_at);

CREATE TABLE IF NOT EXISTS shopping.payment_methods (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  customer_id varchar(36),
  type varchar(80) NOT NULL,
  provider varchar(120) NOT NULL,
  last4 varchar(4),
  exp_month integer DEFAULT 0,
  exp_year integer DEFAULT 0,
  fingerprint varchar(255),
  external_ref varchar(255),
  is_default boolean NOT NULL DEFAULT false,
  active boolean NOT NULL DEFAULT true,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_methods_active ON shopping.payment_methods (active);
CREATE INDEX IF NOT EXISTS idx_payment_methods_customer_id ON shopping.payment_methods (customer_id);
CREATE INDEX IF NOT EXISTS idx_payment_methods_external_ref ON shopping.payment_methods (external_ref);
CREATE INDEX IF NOT EXISTS idx_payment_methods_fingerprint ON shopping.payment_methods (fingerprint);
CREATE INDEX IF NOT EXISTS idx_payment_methods_is_default ON shopping.payment_methods (is_default);
CREATE INDEX IF NOT EXISTS idx_payment_methods_provider ON shopping.payment_methods (provider);
CREATE INDEX IF NOT EXISTS idx_payment_methods_store_id ON shopping.payment_methods (store_id);
CREATE INDEX IF NOT EXISTS idx_payment_methods_tenant_id ON shopping.payment_methods (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_methods_type ON shopping.payment_methods (type);
CREATE INDEX IF NOT EXISTS idx_payment_methods_created_at ON shopping.payment_methods (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_methods_updated_at ON shopping.payment_methods (updated_at);

CREATE TABLE IF NOT EXISTS shopping.payouts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  provider varchar(120) NOT NULL,
  external_ref varchar(255),
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  amount_cents bigint NOT NULL DEFAULT 0,
  fee_cents bigint NOT NULL DEFAULT 0,
  net_cents bigint NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'pending',
  created_by varchar(64),
  updated_by varchar(64),
  paid_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payouts_external_ref ON shopping.payouts (external_ref);
CREATE INDEX IF NOT EXISTS idx_payouts_provider ON shopping.payouts (provider);
CREATE INDEX IF NOT EXISTS idx_payouts_status ON shopping.payouts (status);
CREATE INDEX IF NOT EXISTS idx_payouts_store_id ON shopping.payouts (store_id);
CREATE INDEX IF NOT EXISTS idx_payouts_tenant_id ON shopping.payouts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payouts_created_at ON shopping.payouts (created_at);
CREATE INDEX IF NOT EXISTS idx_payouts_updated_at ON shopping.payouts (updated_at);

CREATE TABLE IF NOT EXISTS shopping.payout_transactions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  payout_id varchar(36) NOT NULL,
  transaction_id varchar(36) NOT NULL,
  type varchar(80) NOT NULL DEFAULT 'charge',
  amount_cents bigint NOT NULL DEFAULT 0,
  fee_cents bigint NOT NULL DEFAULT 0,
  net_cents bigint NOT NULL DEFAULT 0,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payout_transactions_payout_id ON shopping.payout_transactions (payout_id);
CREATE INDEX IF NOT EXISTS idx_payout_transactions_store_id ON shopping.payout_transactions (store_id);
CREATE INDEX IF NOT EXISTS idx_payout_transactions_tenant_id ON shopping.payout_transactions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payout_transactions_transaction_id ON shopping.payout_transactions (transaction_id);
CREATE INDEX IF NOT EXISTS idx_payout_transactions_type ON shopping.payout_transactions (type);
CREATE INDEX IF NOT EXISTS idx_payout_transactions_created_at ON shopping.payout_transactions (created_at);
CREATE INDEX IF NOT EXISTS idx_payout_transactions_updated_at ON shopping.payout_transactions (updated_at);

CREATE TABLE IF NOT EXISTS shopping.shipping_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  handle varchar(120) NOT NULL,
  is_default boolean NOT NULL DEFAULT false,
  active boolean NOT NULL DEFAULT true,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_active ON shopping.shipping_profiles (active);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_is_default ON shopping.shipping_profiles (is_default);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_store_id ON shopping.shipping_profiles (store_id);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_tenant_id ON shopping.shipping_profiles (tenant_id);
  -- folded unique index uniq_shipping_profiles_handle into constraint uq_shopping_shipping_profiles_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_shipping_profiles_handle') THEN ALTER TABLE shopping.shipping_profiles ADD CONSTRAINT uq_shopping_shipping_profiles_handle UNIQUE (handle); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_created_at ON shopping.shipping_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_shipping_profiles_updated_at ON shopping.shipping_profiles (updated_at);

CREATE TABLE IF NOT EXISTS shopping.shipping_rates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  name varchar(160) NOT NULL,
  handle varchar(120) NOT NULL,
  price_cents bigint NOT NULL DEFAULT 0,
  min_subtotal_cents bigint NOT NULL DEFAULT 0,
  max_subtotal_cents bigint NOT NULL DEFAULT 0,
  countries jsonb,
  provinces jsonb,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_status ON shopping.shipping_rates (status);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_store_id ON shopping.shipping_rates (store_id);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_tenant_id ON shopping.shipping_rates (tenant_id);
  -- folded unique index uniq_shipping_rates_handle into constraint uq_shopping_shipping_rates_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_shipping_rates_handle') THEN ALTER TABLE shopping.shipping_rates ADD CONSTRAINT uq_shopping_shipping_rates_handle UNIQUE (handle); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_shipping_rates_created_at ON shopping.shipping_rates (created_at);
CREATE INDEX IF NOT EXISTS idx_shipping_rates_updated_at ON shopping.shipping_rates (updated_at);

CREATE TABLE IF NOT EXISTS shopping.shipping_zones (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  countries jsonb,
  provinces jsonb,
  active boolean NOT NULL DEFAULT true,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_active ON shopping.shipping_zones (active);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_store_id ON shopping.shipping_zones (store_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_tenant_id ON shopping.shipping_zones (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_created_at ON shopping.shipping_zones (created_at);
CREATE INDEX IF NOT EXISTS idx_shipping_zones_updated_at ON shopping.shipping_zones (updated_at);

CREATE TABLE IF NOT EXISTS shopping.shipping_zone_rates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  zone_id varchar(36) NOT NULL,
  shipping_profile_id varchar(36),
  name varchar(200) NOT NULL,
  handle varchar(120) NOT NULL,
  price_cents bigint NOT NULL DEFAULT 0,
  min_subtotal_cents bigint NOT NULL DEFAULT 0,
  max_subtotal_cents bigint NOT NULL DEFAULT 0,
  active boolean NOT NULL DEFAULT true,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_active ON shopping.shipping_zone_rates (active);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_shipping_profile_id ON shopping.shipping_zone_rates (shipping_profile_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_store_id ON shopping.shipping_zone_rates (store_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_tenant_id ON shopping.shipping_zone_rates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_zone_id ON shopping.shipping_zone_rates (zone_id);
  -- folded unique index uniq_shipping_zone_rates_handle into constraint uq_shopping_shipping_zone_rates_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_shipping_zone_rates_handle') THEN ALTER TABLE shopping.shipping_zone_rates ADD CONSTRAINT uq_shopping_shipping_zone_rates_handle UNIQUE (handle); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_created_at ON shopping.shipping_zone_rates (created_at);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_rates_updated_at ON shopping.shipping_zone_rates (updated_at);

CREATE TABLE IF NOT EXISTS shopping.stores (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  handle varchar(120) NOT NULL,
  domain varchar(255),
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  timezone varchar(64),
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CONSTRAINT uq_stores_tenant_id_id UNIQUE (tenant_id, id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_stores_status ON shopping.stores (status);
CREATE INDEX IF NOT EXISTS idx_stores_tenant_id ON shopping.stores (tenant_id);
  -- folded unique index uniq_stores_domain into constraint uq_shopping_stores_domain
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_stores_domain') THEN ALTER TABLE shopping.stores ADD CONSTRAINT uq_shopping_stores_domain UNIQUE (domain); END IF; END $$;
  -- folded unique index uniq_stores_handle into constraint uq_shopping_stores_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_stores_handle') THEN ALTER TABLE shopping.stores ADD CONSTRAINT uq_shopping_stores_handle UNIQUE (handle); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_stores_created_at ON shopping.stores (created_at);
CREATE INDEX IF NOT EXISTS idx_stores_updated_at ON shopping.stores (updated_at);

CREATE TABLE IF NOT EXISTS shopping.tax_overrides (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  tax_profile_id varchar(36),
  target_type varchar(80) NOT NULL DEFAULT 'product',
  target_id varchar(36) NOT NULL,
  taxable boolean NOT NULL DEFAULT true,
  rate_percent float8 NOT NULL DEFAULT 0,
  inclusive boolean NOT NULL DEFAULT false,
  active boolean NOT NULL DEFAULT true,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_overrides_active ON shopping.tax_overrides (active);
CREATE INDEX IF NOT EXISTS idx_tax_overrides_store_id ON shopping.tax_overrides (store_id);
CREATE INDEX IF NOT EXISTS idx_tax_overrides_target_id ON shopping.tax_overrides (target_id);
CREATE INDEX IF NOT EXISTS idx_tax_overrides_target_type ON shopping.tax_overrides (target_type);
CREATE INDEX IF NOT EXISTS idx_tax_overrides_tax_profile_id ON shopping.tax_overrides (tax_profile_id);
CREATE INDEX IF NOT EXISTS idx_tax_overrides_tenant_id ON shopping.tax_overrides (tenant_id);
CREATE INDEX IF NOT EXISTS idx_tax_overrides_created_at ON shopping.tax_overrides (created_at);
CREATE INDEX IF NOT EXISTS idx_tax_overrides_updated_at ON shopping.tax_overrides (updated_at);

CREATE TABLE IF NOT EXISTS shopping.tax_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  handle varchar(120) NOT NULL,
  description text,
  active boolean NOT NULL DEFAULT true,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_profiles_active ON shopping.tax_profiles (active);
CREATE INDEX IF NOT EXISTS idx_tax_profiles_store_id ON shopping.tax_profiles (store_id);
CREATE INDEX IF NOT EXISTS idx_tax_profiles_tenant_id ON shopping.tax_profiles (tenant_id);
  -- folded unique index uniq_tax_profiles_handle into constraint uq_shopping_tax_profiles_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_tax_profiles_handle') THEN ALTER TABLE shopping.tax_profiles ADD CONSTRAINT uq_shopping_tax_profiles_handle UNIQUE (handle); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_tax_profiles_created_at ON shopping.tax_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_tax_profiles_updated_at ON shopping.tax_profiles (updated_at);

CREATE TABLE IF NOT EXISTS shopping.tax_rates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  tax_profile_id varchar(36),
  country varchar(120) NOT NULL,
  province varchar(120),
  city varchar(120),
  name varchar(200) NOT NULL,
  rate_percent float8 NOT NULL DEFAULT 0,
  inclusive boolean NOT NULL DEFAULT false,
  priority integer NOT NULL DEFAULT 1,
  active boolean NOT NULL DEFAULT true,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tax_rates_active ON shopping.tax_rates (active);
CREATE INDEX IF NOT EXISTS idx_tax_rates_city ON shopping.tax_rates (city);
CREATE INDEX IF NOT EXISTS idx_tax_rates_country ON shopping.tax_rates (country);
CREATE INDEX IF NOT EXISTS idx_tax_rates_province ON shopping.tax_rates (province);
CREATE INDEX IF NOT EXISTS idx_tax_rates_store_id ON shopping.tax_rates (store_id);
CREATE INDEX IF NOT EXISTS idx_tax_rates_tax_profile_id ON shopping.tax_rates (tax_profile_id);
CREATE INDEX IF NOT EXISTS idx_tax_rates_tenant_id ON shopping.tax_rates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_tax_rates_created_at ON shopping.tax_rates (created_at);
CREATE INDEX IF NOT EXISTS idx_tax_rates_updated_at ON shopping.tax_rates (updated_at);

CREATE TABLE IF NOT EXISTS shopping.transfers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  number varchar(40) NOT NULL,
  from_location_id varchar(36) NOT NULL,
  to_location_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  created_by varchar(64),
  updated_by varchar(64),
  requested_at timestamptz,
  shipped_at timestamptz,
  received_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transfers_from_location_id ON shopping.transfers (from_location_id);
CREATE INDEX IF NOT EXISTS idx_transfers_status ON shopping.transfers (status);
CREATE INDEX IF NOT EXISTS idx_transfers_store_id ON shopping.transfers (store_id);
CREATE INDEX IF NOT EXISTS idx_transfers_tenant_id ON shopping.transfers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_transfers_to_location_id ON shopping.transfers (to_location_id);
  -- folded unique index uniq_transfers_number into constraint uq_shopping_transfers_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_transfers_number') THEN ALTER TABLE shopping.transfers ADD CONSTRAINT uq_shopping_transfers_number UNIQUE (number); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_transfers_created_at ON shopping.transfers (created_at);
CREATE INDEX IF NOT EXISTS idx_transfers_updated_at ON shopping.transfers (updated_at);

CREATE TABLE IF NOT EXISTS shopping.transfer_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  transfer_id varchar(36) NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  quantity bigint NOT NULL DEFAULT 0,
  received_quantity bigint NOT NULL DEFAULT 0,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transfer_items_inventory_item_id ON shopping.transfer_items (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_transfer_items_store_id ON shopping.transfer_items (store_id);
CREATE INDEX IF NOT EXISTS idx_transfer_items_tenant_id ON shopping.transfer_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_transfer_items_transfer_id ON shopping.transfer_items (transfer_id);
CREATE INDEX IF NOT EXISTS idx_transfer_items_created_at ON shopping.transfer_items (created_at);
CREATE INDEX IF NOT EXISTS idx_transfer_items_updated_at ON shopping.transfer_items (updated_at);

CREATE TABLE IF NOT EXISTS shopping.orders (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  number varchar(40) NOT NULL,
  cart_id varchar(36),
  customer_id varchar(36),
  email varchar(320),
  status varchar(40) NOT NULL DEFAULT 'open',
  financial_status varchar(40) NOT NULL DEFAULT 'pending',
  fulfillment_status varchar(40) NOT NULL DEFAULT 'unfulfilled',
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  subtotal_cents bigint NOT NULL DEFAULT 0,
  discount_cents bigint NOT NULL DEFAULT 0,
  tax_cents bigint NOT NULL DEFAULT 0,
  shipping_cents bigint NOT NULL DEFAULT 0,
  total_cents bigint NOT NULL DEFAULT 0,
  placed_at timestamptz,
  canceled_at timestamptz,
  source_channel_id varchar(36),
  payment_reference_id varchar(36),
  snapshot_version bigint NOT NULL DEFAULT 1,
  checkout_idempotency_key varchar(160),
  checkout_payload_hash varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_orders_cart_id ON shopping.orders (cart_id);
CREATE INDEX IF NOT EXISTS idx_orders_customer_id ON shopping.orders (customer_id);
CREATE INDEX IF NOT EXISTS idx_orders_email ON shopping.orders (email);
CREATE INDEX IF NOT EXISTS idx_orders_financial_status ON shopping.orders (financial_status);
CREATE INDEX IF NOT EXISTS idx_orders_fulfillment_status ON shopping.orders (fulfillment_status);
CREATE INDEX IF NOT EXISTS idx_orders_status ON shopping.orders (status);
CREATE INDEX IF NOT EXISTS idx_orders_store_id ON shopping.orders (store_id);
CREATE INDEX IF NOT EXISTS idx_orders_tenant_id ON shopping.orders (tenant_id);
  -- folded unique index uniq_orders_number into constraint uq_shopping_orders_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_shopping_orders_number') THEN ALTER TABLE shopping.orders ADD CONSTRAINT uq_shopping_orders_number UNIQUE (number); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_orders_tenant_source_channel ON shopping.orders (tenant_id, source_channel_id);
CREATE INDEX IF NOT EXISTS idx_orders_tenant_payment_reference ON shopping.orders (tenant_id, payment_reference_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_orders_tenant_cart ON shopping.orders (tenant_id, cart_id) WHERE cart_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_orders_tenant_checkout_idempotency ON shopping.orders (tenant_id, checkout_idempotency_key) WHERE checkout_idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_orders_checkout_idempotency_key ON shopping.orders (checkout_idempotency_key);
CREATE INDEX IF NOT EXISTS idx_orders_payment_reference_id ON shopping.orders (payment_reference_id);
CREATE INDEX IF NOT EXISTS idx_orders_source_channel_id ON shopping.orders (source_channel_id);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON shopping.orders (created_at);
CREATE INDEX IF NOT EXISTS idx_orders_updated_at ON shopping.orders (updated_at);

CREATE TABLE IF NOT EXISTS shopping.transactions (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  order_id varchar(36),
  payment_id varchar(36),
  payment_method_id varchar(36),
  gateway varchar(120) NOT NULL,
  type varchar(80) NOT NULL,
  amount_cents bigint NOT NULL DEFAULT 0,
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  status varchar(40) NOT NULL DEFAULT 'pending',
  external_ref varchar(255),
  processed_at timestamptz,
  failure_reason text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transactions_external_ref ON shopping.transactions (external_ref);
CREATE INDEX IF NOT EXISTS idx_transactions_gateway ON shopping.transactions (gateway);
CREATE INDEX IF NOT EXISTS idx_transactions_order_id ON shopping.transactions (order_id);
CREATE INDEX IF NOT EXISTS idx_transactions_payment_id ON shopping.transactions (payment_id);
CREATE INDEX IF NOT EXISTS idx_transactions_payment_method_id ON shopping.transactions (payment_method_id);
CREATE INDEX IF NOT EXISTS idx_transactions_status ON shopping.transactions (status);
CREATE INDEX IF NOT EXISTS idx_transactions_store_id ON shopping.transactions (store_id);
CREATE INDEX IF NOT EXISTS idx_transactions_tenant_id ON shopping.transactions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_transactions_type ON shopping.transactions (type);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON shopping.transactions (created_at);
CREATE INDEX IF NOT EXISTS idx_transactions_updated_at ON shopping.transactions (updated_at);

CREATE TABLE IF NOT EXISTS shopping.sales_channels (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  name varchar(160) NOT NULL,
  type varchar(40) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  currency_code varchar(8) NOT NULL,
  locale varchar(32),
  default_location_id varchar(36),
  capabilities jsonb NOT NULL DEFAULT '{}',
  deleted_at timestamptz,
  CHECK (type IN ('storefront', 'pos', 'amazon', 'flipkart', 'marketplace', 'custom_site', 'api')),
  CHECK (status IN ('draft', 'active', 'paused', 'error', 'archived')),
  CHECK (jsonb_typeof(capabilities) = 'object'),
  CHECK (
        capabilities ? 'publish_catalog'
        AND jsonb_typeof(capabilities->'publish_catalog') = 'boolean'
        AND capabilities ? 'receive_inventory'
        AND jsonb_typeof(capabilities->'receive_inventory') = 'boolean'
        AND capabilities ? 'import_orders'
        AND jsonb_typeof(capabilities->'import_orders') = 'boolean'
        AND capabilities ? 'accept_returns'
        AND jsonb_typeof(capabilities->'accept_returns') = 'boolean'
        AND capabilities ? 'process_payments'
        AND jsonb_typeof(capabilities->'process_payments') = 'boolean'
        AND capabilities ? 'allow_unpaid_orders'
        AND jsonb_typeof(capabilities->'allow_unpaid_orders') = 'boolean'
    ),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sales_channels_default_location_id ON shopping.sales_channels (default_location_id);
CREATE INDEX IF NOT EXISTS idx_sales_channels_status ON shopping.sales_channels (status);
CREATE INDEX IF NOT EXISTS idx_sales_channels_store_id ON shopping.sales_channels (store_id);
CREATE INDEX IF NOT EXISTS idx_sales_channels_tenant_id ON shopping.sales_channels (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_channels_type ON shopping.sales_channels (type);
CREATE INDEX IF NOT EXISTS idx_sales_channels_tenant_store ON shopping.sales_channels (tenant_id, store_id);
CREATE INDEX IF NOT EXISTS idx_sales_channels_tenant_type ON shopping.sales_channels (tenant_id, type);
CREATE INDEX IF NOT EXISTS idx_sales_channels_tenant_status ON shopping.sales_channels (tenant_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_sales_channels_tenant_store_type_name_active ON shopping.sales_channels (tenant_id, store_id, type, name) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_sales_channels_created_at ON shopping.sales_channels (created_at);
CREATE INDEX IF NOT EXISTS idx_sales_channels_deleted_at ON shopping.sales_channels (deleted_at);
CREATE INDEX IF NOT EXISTS idx_sales_channels_updated_at ON shopping.sales_channels (updated_at);

CREATE TABLE IF NOT EXISTS shopping.channel_listings (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  channel_id varchar(36) NOT NULL,
  product_id varchar(36) NOT NULL,
  product_variant_id varchar(36) NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  external_listing_id varchar(160) NOT NULL,
  external_sku varchar(160) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  currency_code varchar(8) NOT NULL,
  price_cents bigint NOT NULL DEFAULT 0,
  metadata jsonb NOT NULL DEFAULT '{}',
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'published', 'inactive', 'blocked', 'error', 'archived')),
  CHECK (price_cents >= 0),
  CHECK (jsonb_typeof(metadata) = 'object'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_channel_listings_channel_id ON shopping.channel_listings (channel_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_inventory_item_id ON shopping.channel_listings (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_product_id ON shopping.channel_listings (product_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_product_variant_id ON shopping.channel_listings (product_variant_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_status ON shopping.channel_listings (status);
CREATE INDEX IF NOT EXISTS idx_channel_listings_store_id ON shopping.channel_listings (store_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_tenant_id ON shopping.channel_listings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_tenant_channel ON shopping.channel_listings (tenant_id, channel_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_tenant_inventory_item ON shopping.channel_listings (tenant_id, inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_tenant_product_variant ON shopping.channel_listings (tenant_id, product_variant_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_tenant_status ON shopping.channel_listings (tenant_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_channel_listings_tenant_channel_external_listing_active ON shopping.channel_listings (tenant_id, channel_id, external_listing_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_channel_listings_tenant_channel_external_sku_active ON shopping.channel_listings (tenant_id, channel_id, external_sku) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_channel_listings_created_at ON shopping.channel_listings (created_at);
CREATE INDEX IF NOT EXISTS idx_channel_listings_deleted_at ON shopping.channel_listings (deleted_at);
CREATE INDEX IF NOT EXISTS idx_channel_listings_updated_at ON shopping.channel_listings (updated_at);

CREATE TABLE IF NOT EXISTS shopping.inventory_reservations (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  location_id varchar(36) NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  channel_id varchar(36) NOT NULL,
  quantity bigint NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  owner_type varchar(40) NOT NULL,
  owner_id varchar(80) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  payload_hash varchar(64) NOT NULL,
  expires_at timestamptz,
  released_at timestamptz,
  release_reason varchar(160),
  CHECK (quantity > 0),
  CHECK (status IN ('active', 'committed', 'released', 'expired', 'canceled')),
  CHECK (owner_type IN ('cart', 'checkout', 'order', 'pos_sale', 'marketplace_order', 'manual')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_tenant_item_location_status ON shopping.inventory_reservations (tenant_id, inventory_item_id, location_id, status);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_tenant_owner_status ON shopping.inventory_reservations (tenant_id, owner_type, owner_id, status);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_tenant_channel_status ON shopping.inventory_reservations (tenant_id, channel_id, status);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_expires_at ON shopping.inventory_reservations (expires_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_reservations_tenant_idempotency_key ON shopping.inventory_reservations (tenant_id, idempotency_key);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_inventory_reservations_active_owner_line ON shopping.inventory_reservations (tenant_id, owner_type, owner_id, inventory_item_id, location_id) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_channel_id ON shopping.inventory_reservations (channel_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_idempotency_key ON shopping.inventory_reservations (idempotency_key);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_inventory_item_id ON shopping.inventory_reservations (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_location_id ON shopping.inventory_reservations (location_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_owner_id ON shopping.inventory_reservations (owner_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_owner_type ON shopping.inventory_reservations (owner_type);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_status ON shopping.inventory_reservations (status);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_store_id ON shopping.inventory_reservations (store_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_tenant_id ON shopping.inventory_reservations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_created_at ON shopping.inventory_reservations (created_at);
CREATE INDEX IF NOT EXISTS idx_inventory_reservations_updated_at ON shopping.inventory_reservations (updated_at);

CREATE TABLE IF NOT EXISTS shopping.payment_references (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  payment_intent_id varchar(160) NOT NULL,
  payment_provider varchar(80) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'pending',
  amount_cents bigint NOT NULL,
  currency_code varchar(8) NOT NULL,
  authorized_at timestamptz,
  paid_at timestamptz,
  refunded_at timestamptz,
  last_event_id varchar(160),
  last_provider_sequence bigint NOT NULL DEFAULT 0,
  metadata jsonb NOT NULL DEFAULT '{}',
  CHECK (status IN ('pending', 'authorized', 'paid', 'failed', 'voided', 'partially_refunded', 'refunded')),
  CHECK (amount_cents >= 0),
  CHECK (jsonb_typeof(metadata) = 'object'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_references_tenant_store ON shopping.payment_references (tenant_id, store_id);
CREATE INDEX IF NOT EXISTS idx_payment_references_tenant_status ON shopping.payment_references (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_payment_references_tenant_payment_intent ON shopping.payment_references (tenant_id, payment_intent_id);
CREATE INDEX IF NOT EXISTS idx_payment_references_tenant_provider_last_event ON shopping.payment_references (tenant_id, payment_provider, last_event_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_references_tenant_payment_intent ON shopping.payment_references (tenant_id, payment_intent_id);
CREATE INDEX IF NOT EXISTS idx_payment_references_last_event_id ON shopping.payment_references (last_event_id);
CREATE INDEX IF NOT EXISTS idx_payment_references_payment_intent_id ON shopping.payment_references (payment_intent_id);
CREATE INDEX IF NOT EXISTS idx_payment_references_payment_provider ON shopping.payment_references (payment_provider);
CREATE INDEX IF NOT EXISTS idx_payment_references_status ON shopping.payment_references (status);
CREATE INDEX IF NOT EXISTS idx_payment_references_store_id ON shopping.payment_references (store_id);
CREATE INDEX IF NOT EXISTS idx_payment_references_tenant_id ON shopping.payment_references (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_references_created_at ON shopping.payment_references (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_references_updated_at ON shopping.payment_references (updated_at);

CREATE TABLE IF NOT EXISTS shopping.payment_reference_events (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  payment_reference_id varchar(36) NOT NULL,
  payment_provider varchar(80) NOT NULL,
  payment_intent_id varchar(160) NOT NULL,
  event_id varchar(160) NOT NULL,
  provider_sequence bigint NOT NULL DEFAULT 0,
  event_type varchar(80) NOT NULL,
  status varchar(40) NOT NULL,
  amount_cents bigint NOT NULL,
  currency_code varchar(8) NOT NULL,
  occurred_at timestamptz NOT NULL,
  processing_status varchar(60) NOT NULL,
  ignored_reason varchar(200),
  CHECK (processing_status IN ('applied', 'duplicate', 'ignored_stale', 'rejected_invalid_transition', 'rejected_mismatch')),
  CHECK (status IN ('pending', 'authorized', 'paid', 'failed', 'voided', 'partially_refunded', 'refunded')),
  CHECK (amount_cents >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_tenant_reference_occurred ON shopping.payment_reference_events (tenant_id, payment_reference_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_tenant_provider_event ON shopping.payment_reference_events (tenant_id, payment_provider, event_id);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_tenant_payment_intent ON shopping.payment_reference_events (tenant_id, payment_intent_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_payment_reference_events_tenant_provider_event ON shopping.payment_reference_events (tenant_id, payment_provider, event_id);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_event_id ON shopping.payment_reference_events (event_id);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_event_type ON shopping.payment_reference_events (event_type);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_payment_intent_id ON shopping.payment_reference_events (payment_intent_id);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_payment_provider ON shopping.payment_reference_events (payment_provider);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_payment_reference_id ON shopping.payment_reference_events (payment_reference_id);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_processing_status ON shopping.payment_reference_events (processing_status);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_tenant_id ON shopping.payment_reference_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_created_at ON shopping.payment_reference_events (created_at);
CREATE INDEX IF NOT EXISTS idx_payment_reference_events_updated_at ON shopping.payment_reference_events (updated_at);

CREATE TABLE IF NOT EXISTS shopping.cart_mutation_idempotencies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  operation varchar(40) NOT NULL,
  cart_id varchar(36) NOT NULL,
  item_id varchar(36),
  order_id varchar(36),
  payload_hash varchar(64) NOT NULL,
  CHECK (operation IN ('add_item', 'patch_item', 'delete_item', 'checkout')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_cart_mutation_idempotencies_tenant_key ON shopping.cart_mutation_idempotencies (tenant_id, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_cart_mutation_idempotencies_tenant_created_id ON shopping.cart_mutation_idempotencies (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_cart_mutation_idempotencies_created_at ON shopping.cart_mutation_idempotencies (created_at);

CREATE TABLE IF NOT EXISTS shopping.checkout_sagas (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  cart_id varchar(36) NOT NULL,
  order_id varchar(36) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  payload_hash varchar(64) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('running','compensating','completed','failed')),
  current_step varchar(48) NOT NULL CHECK (current_step IN ('awaiting_inventory','awaiting_payment','awaiting_order_draft','awaiting_order_confirmation','awaiting_inventory_commit','awaiting_invoice','compensating_inventory','completed','failed')),
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
  request jsonb NOT NULL CHECK (jsonb_typeof(request) = 'object'),
  last_error varchar(500) NOT NULL DEFAULT '',
  CONSTRAINT uq_shopping_checkout_sagas_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CONSTRAINT uq_shopping_checkout_sagas_order_id_tenant_id UNIQUE (tenant_id, order_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_checkout_sagas_tenant ON shopping.checkout_sagas (tenant_id);
CREATE INDEX IF NOT EXISTS idx_checkout_sagas_store ON shopping.checkout_sagas (store_id);
CREATE INDEX IF NOT EXISTS idx_checkout_sagas_cart ON shopping.checkout_sagas (cart_id);
CREATE INDEX IF NOT EXISTS idx_checkout_sagas_order ON shopping.checkout_sagas (order_id);
CREATE INDEX IF NOT EXISTS idx_checkout_sagas_status_step ON shopping.checkout_sagas (status, current_step, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_checkout_sagas_created_at ON shopping.checkout_sagas (created_at);
CREATE INDEX IF NOT EXISTS idx_checkout_sagas_updated_at ON shopping.checkout_sagas (updated_at);

CREATE TABLE IF NOT EXISTS shopping.checkout_saga_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  saga_id varchar(36) NOT NULL,
  provider_event_id varchar(160) NOT NULL,
  event_type varchar(120) NOT NULL,
  payload jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
  CONSTRAINT uq_shopping_checkout_saga_events_provider_event_id_tenant_id UNIQUE (tenant_id, provider_event_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_checkout_saga_events_tenant ON shopping.checkout_saga_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_checkout_saga_events_saga ON shopping.checkout_saga_events (saga_id);
CREATE INDEX IF NOT EXISTS idx_checkout_saga_events_created_at ON shopping.checkout_saga_events (created_at);

CREATE TABLE IF NOT EXISTS shopping.commerce_checkouts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  cart_id varchar(36) NOT NULL,
  saga_run_id uuid,
  actor_ref varchar(160) NOT NULL DEFAULT '',
  idempotency_key varchar(200) NOT NULL,
  request_digest varchar(64) NOT NULL,
  status varchar(40) NOT NULL,
  failure_code varchar(160) NOT NULL DEFAULT '',
  version bigint NOT NULL CHECK (version > 0),
  input jsonb NOT NULL CHECK (jsonb_typeof(input) = 'object'),
  expires_at timestamptz NOT NULL,
  CONSTRAINT uq_shopping_commerce_checkouts_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_shopping_commerce_checkouts_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK (uuid_extract_version(id) = 7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_commerce_checkouts_tenant ON shopping.commerce_checkouts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_commerce_checkouts_cart ON shopping.commerce_checkouts (tenant_id, cart_id);
CREATE INDEX IF NOT EXISTS idx_shopping_commerce_checkouts_saga ON shopping.commerce_checkouts (saga_run_id);
CREATE INDEX IF NOT EXISTS idx_shopping_commerce_checkouts_status ON shopping.commerce_checkouts (status, expires_at);
CREATE INDEX IF NOT EXISTS idx_shopping_commerce_checkouts_created ON shopping.commerce_checkouts (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_commerce_checkouts_updated ON shopping.commerce_checkouts (updated_at);

CREATE TABLE IF NOT EXISTS shopping.checkout_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  checkout_id uuid NOT NULL,
  version bigint NOT NULL CHECK (version > 0),
  digest varchar(64) NOT NULL,
  payload jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
  CONSTRAINT uq_shopping_checkout_snapshots_checkout_id_tenant_id_version UNIQUE (tenant_id, checkout_id, version),
  CHECK (uuid_extract_version(id) = 7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_checkout_snapshots_tenant ON shopping.checkout_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_checkout_snapshots_checkout ON shopping.checkout_snapshots (tenant_id, checkout_id);
CREATE INDEX IF NOT EXISTS idx_shopping_checkout_snapshots_created ON shopping.checkout_snapshots (created_at);

CREATE TABLE IF NOT EXISTS shopping.promotion_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  policy_version_ref varchar(200) NOT NULL,
  discount_type varchar(24) NOT NULL CHECK (discount_type IN ('fixed','percentage')),
  discount_value bigint NOT NULL CHECK (discount_value>0),
  currency_code varchar(3) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('draft','active','retired')),
  starts_at timestamptz NOT NULL,
  ends_at timestamptz,
  CONSTRAINT uq_shopping_promotion_policies_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_shopping_promotion_policies_policy_version_ref_tenant_id UNIQUE (tenant_id, policy_version_ref),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_policies_tenant ON shopping.promotion_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_policies_created ON shopping.promotion_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_policies_updated ON shopping.promotion_policies (updated_at);

CREATE TABLE IF NOT EXISTS shopping.coupons (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  policy_id uuid NOT NULL,
  code_hash varchar(64) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('active','disabled','exhausted')),
  maximum_redemptions bigint,
  redemption_count bigint NOT NULL DEFAULT 0,
  starts_at timestamptz NOT NULL,
  ends_at timestamptz,
  CONSTRAINT uq_shopping_coupons_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_shopping_coupons_code_hash_tenant_id UNIQUE (tenant_id, code_hash),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_coupons_tenant ON shopping.coupons (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_coupons_policy ON shopping.coupons (tenant_id, policy_id);
CREATE INDEX IF NOT EXISTS idx_shopping_coupons_created ON shopping.coupons (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_coupons_updated ON shopping.coupons (updated_at);

CREATE TABLE IF NOT EXISTS shopping.promotion_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  cart_id varchar(36) NOT NULL,
  coupon_id uuid,
  cart_version bigint NOT NULL,
  policy_version_ref varchar(200) NOT NULL,
  coupon_code_hash varchar(64) NOT NULL DEFAULT '',
  currency_code varchar(3) NOT NULL,
  discount_minor bigint NOT NULL CHECK (discount_minor>=0),
  decision_digest varchar(64) NOT NULL,
  idempotency_key varchar(200) NOT NULL,
  decided_at timestamptz NOT NULL,
  CONSTRAINT uq_shopping_promotion_decisions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_shopping_promotion_decisions_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_decisions_tenant ON shopping.promotion_decisions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_decisions_cart ON shopping.promotion_decisions (tenant_id, cart_id);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_decisions_coupon ON shopping.promotion_decisions (tenant_id, coupon_id);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_decisions_created ON shopping.promotion_decisions (created_at);

CREATE TABLE IF NOT EXISTS shopping.promotion_adjustments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  decision_id uuid NOT NULL,
  cart_line_id varchar(36) NOT NULL,
  amount_minor bigint NOT NULL CHECK (amount_minor>0),
  reason_code varchar(80) NOT NULL,
  CONSTRAINT uq_shopping_promotion_adjustments_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_shopping_promotion_adjustments_cart_line_id_decision_id_tenant_id UNIQUE (tenant_id, decision_id, cart_line_id),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_adjustments_tenant ON shopping.promotion_adjustments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_adjustments_decision ON shopping.promotion_adjustments (tenant_id, decision_id);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_adjustments_line ON shopping.promotion_adjustments (tenant_id, cart_line_id);
CREATE INDEX IF NOT EXISTS idx_shopping_promotion_adjustments_created ON shopping.promotion_adjustments (created_at);

CREATE TABLE IF NOT EXISTS shopping.saga_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  definition_name varchar(160) NOT NULL,
  definition_version integer NOT NULL,
  business_key varchar(200) NOT NULL,
  idempotency_key varchar(200) NOT NULL,
  actor_id varchar(120) NOT NULL DEFAULT '',
  status varchar(40) NOT NULL,
  input jsonb NOT NULL DEFAULT '{}'::jsonb,
  output jsonb NOT NULL DEFAULT '{}'::jsonb,
  error_code varchar(160) NOT NULL DEFAULT '',
  error_message varchar(2000) NOT NULL DEFAULT '',
  revision bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_shopping_saga_runs_idempotency_key_tenant_id UNIQUE (tenant_id, idempotency_key),
  CHECK (uuid_extract_version(id) = 7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_runs_status ON shopping.saga_runs (status, updated_at);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_runs_tenant ON shopping.saga_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_runs_created ON shopping.saga_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_runs_updated ON shopping.saga_runs (updated_at);

CREATE TABLE IF NOT EXISTS shopping.saga_steps (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  run_id uuid NOT NULL,
  step_index integer NOT NULL,
  step_key varchar(160) NOT NULL,
  handler varchar(160) NOT NULL,
  compensates boolean NOT NULL DEFAULT false,
  max_attempts integer NOT NULL DEFAULT 8,
  timeout_nanos bigint NOT NULL DEFAULT 0,
  retry_backoff jsonb NOT NULL DEFAULT '[]'::jsonb,
  status varchar(40) NOT NULL,
  work_kind varchar(24) NOT NULL,
  attempt integer NOT NULL DEFAULT 0,
  output jsonb NOT NULL DEFAULT '{}'::jsonb,
  signal jsonb NOT NULL DEFAULT '{}'::jsonb,
  wait_key varchar(320) NOT NULL DEFAULT '',
  wait_correlation_key varchar(320) NOT NULL DEFAULT '',
  wait_event_type varchar(200) NOT NULL DEFAULT '',
  wait_event_version integer NOT NULL DEFAULT 0,
  wait_expected_digest varchar(128) NOT NULL DEFAULT '',
  wait_deadline timestamptz,
  wait_checkpoint jsonb NOT NULL DEFAULT '{}'::jsonb,
  lease_owner varchar(160) NOT NULL DEFAULT '',
  lease_until timestamptz,
  available_at timestamptz NOT NULL,
  error_code varchar(160) NOT NULL DEFAULT '',
  error_message varchar(2000) NOT NULL DEFAULT '',
  CONSTRAINT uq_shopping_saga_steps_run_id_step_key_tenant_id UNIQUE (tenant_id, run_id, step_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_steps_claim ON shopping.saga_steps (status, available_at, lease_until);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_steps_tenant ON shopping.saga_steps (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_steps_run ON shopping.saga_steps (run_id);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_steps_created ON shopping.saga_steps (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_steps_updated ON shopping.saga_steps (updated_at);

CREATE TABLE IF NOT EXISTS shopping.saga_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  event_id varchar(160) NOT NULL,
  run_id uuid NOT NULL,
  command_type varchar(40) NOT NULL,
  command_digest varchar(64) NOT NULL DEFAULT '',
  CONSTRAINT uq_shopping_saga_commands_event_id_tenant_id UNIQUE (tenant_id, event_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_commands_tenant ON shopping.saga_commands (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_commands_run ON shopping.saga_commands (run_id);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_commands_created ON shopping.saga_commands (created_at);

CREATE TABLE IF NOT EXISTS shopping.saga_history (
  id uuid PRIMARY KEY,
  sequence_id bigserial,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  run_id uuid NOT NULL,
  step_key varchar(160) NOT NULL DEFAULT '',
  event_type varchar(120) NOT NULL,
  data jsonb NOT NULL DEFAULT '{}'::jsonb,
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_shopping_saga_history_legacy_key UNIQUE (sequence_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_history_tenant ON shopping.saga_history (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_saga_history_run ON shopping.saga_history (run_id);

CREATE TABLE IF NOT EXISTS shopping.storefront_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  host_digest varchar(64) NOT NULL,
  store_id varchar(36) NOT NULL,
  store_ref varchar(200) NOT NULL,
  channel_id varchar(36) NOT NULL,
  currency_code char(3) NOT NULL,
  origin_jurisdiction_ref varchar(200) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('active','disabled')),
  CONSTRAINT uq_shopping_storefront_bindings_host_digest UNIQUE (host_digest),
  CONSTRAINT uq_shopping_storefront_bindings_store_ref_tenant_id UNIQUE (tenant_id, store_ref),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_bindings_tenant ON shopping.storefront_bindings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_bindings_store ON shopping.storefront_bindings (tenant_id, store_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_bindings_created ON shopping.storefront_bindings (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_bindings_updated ON shopping.storefront_bindings (updated_at);

CREATE TABLE IF NOT EXISTS shopping.storefront_sessions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  binding_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  cart_id varchar(36) NOT NULL,
  session_digest varchar(64) NOT NULL,
  actor_ref uuid NOT NULL CHECK (uuid_extract_version(actor_ref)=7),
  customer_ref varchar(200) NOT NULL DEFAULT '',
  customer_snapshot jsonb,
  guest_contact_ref varchar(200) NOT NULL,
  expires_at timestamptz NOT NULL,
  last_seen_at timestamptz NOT NULL,
  CONSTRAINT uq_shopping_storefront_sessions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_shopping_storefront_sessions_session_digest_tenant_id UNIQUE (tenant_id, session_digest),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_sessions_expiry ON shopping.storefront_sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_sessions_tenant ON shopping.storefront_sessions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_sessions_binding ON shopping.storefront_sessions (binding_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_sessions_store ON shopping.storefront_sessions (store_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_sessions_cart ON shopping.storefront_sessions (tenant_id, cart_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_sessions_created ON shopping.storefront_sessions (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_sessions_updated ON shopping.storefront_sessions (updated_at);

CREATE TABLE IF NOT EXISTS shopping.storefront_address_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  store_id varchar(36) NOT NULL,
  owner_ref varchar(200) NOT NULL,
  address_ref varchar(200) NOT NULL,
  address_snapshot jsonb NOT NULL,
  jurisdiction_ref varchar(200) NOT NULL,
  owner_version bigint NOT NULL CHECK (owner_version>0),
  status varchar(24) NOT NULL CHECK (status IN ('active','retired')),
  CONSTRAINT uq_shopping_storefront_address_bindings_address_ref_owner_ref_store_id_tenant_id UNIQUE (tenant_id, store_id, owner_ref, address_ref),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_addresses_tenant ON shopping.storefront_address_bindings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_addresses_store ON shopping.storefront_address_bindings (store_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_addresses_created ON shopping.storefront_address_bindings (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_addresses_updated ON shopping.storefront_address_bindings (updated_at);

CREATE TABLE IF NOT EXISTS shopping.storefront_delivery_offers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  store_id varchar(36) NOT NULL,
  cart_id varchar(36) NOT NULL,
  shipping_option_ref varchar(200) NOT NULL,
  selection jsonb NOT NULL,
  selection_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('offered','selected','expired','withdrawn')),
  expires_at timestamptz NOT NULL,
  CONSTRAINT uq_shopping_storefront_delivery_offers_cart_id_shipping_option_ref_tenant_id UNIQUE (tenant_id, cart_id, shipping_option_ref),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_offers_tenant ON shopping.storefront_delivery_offers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_offers_store ON shopping.storefront_delivery_offers (store_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_offers_cart ON shopping.storefront_delivery_offers (tenant_id, cart_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_offers_created ON shopping.storefront_delivery_offers (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_offers_updated ON shopping.storefront_delivery_offers (updated_at);

CREATE TABLE IF NOT EXISTS shopping.storefront_checkout_intents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  session_id uuid NOT NULL,
  cart_id varchar(36) NOT NULL,
  checkout_id uuid,
  checkout_ref varchar(200) NOT NULL,
  mode varchar(24) NOT NULL CHECK (mode IN ('guest','customer','b2b')),
  state varchar(40) NOT NULL,
  address_selection jsonb NOT NULL DEFAULT '{}'::jsonb,
  payment_selection jsonb NOT NULL DEFAULT '{}'::jsonb,
  delivery_selection jsonb NOT NULL DEFAULT '{}'::jsonb,
  purchase_order jsonb,
  version bigint NOT NULL CHECK (version>0),
  expires_at timestamptz NOT NULL,
  submitted_at timestamptz,
  CONSTRAINT uq_shopping_storefront_checkout_intents_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_shopping_storefront_checkout_intents_checkout_ref_tenant_id UNIQUE (tenant_id, checkout_ref),
  CONSTRAINT uq_shopping_storefront_checkout_intents_cart_id_tenant_id UNIQUE (tenant_id, cart_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_checkout_intents_expiry ON shopping.storefront_checkout_intents (state, expires_at);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_intents_tenant ON shopping.storefront_checkout_intents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_intents_session ON shopping.storefront_checkout_intents (tenant_id, session_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_intents_cart ON shopping.storefront_checkout_intents (tenant_id, cart_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_intents_checkout ON shopping.storefront_checkout_intents (tenant_id, checkout_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_intents_created ON shopping.storefront_checkout_intents (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_intents_updated ON shopping.storefront_checkout_intents (updated_at);

CREATE TABLE IF NOT EXISTS shopping.storefront_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  session_id uuid NOT NULL,
  command_id uuid NOT NULL CHECK (uuid_extract_version(command_id)=7),
  command_type varchar(48) NOT NULL,
  request_digest varchar(64) NOT NULL,
  response_json jsonb NOT NULL,
  CONSTRAINT uq_shopping_storefront_commands_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_commands_created ON shopping.storefront_commands (created_at);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_commands_tenant ON shopping.storefront_commands (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_commands_session ON shopping.storefront_commands (tenant_id, session_id);

CREATE TABLE IF NOT EXISTS shopping.partner_capability_installations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  activated_at timestamptz,
  capabilities jsonb NOT NULL DEFAULT '[]',
  idempotency_key varchar(180) NOT NULL,
  limits jsonb NOT NULL DEFAULT '{}',
  offer_version_ref uuid NOT NULL,
  partner_ref varchar(160) NOT NULL,
  revision_id uuid,
  snapshot_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  subscription_id uuid NOT NULL,
  supersedes_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'superseded', 'suspended')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_partner_capability_installations_tenant ON shopping.partner_capability_installations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_shopping_partner_capability_installation ON shopping.partner_capability_installations (tenant_id, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS shopping.storefront_binding_stores (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  binding_id uuid NOT NULL,
  store_id varchar(36) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('active','disabled')),
  CONSTRAINT uq_shopping_storefront_binding_stores_binding_id_store_id UNIQUE (binding_id, store_id),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_binding_stores_tenant ON shopping.storefront_binding_stores (tenant_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_binding_stores_binding ON shopping.storefront_binding_stores (binding_id);
CREATE INDEX IF NOT EXISTS idx_shopping_storefront_binding_stores_store ON shopping.storefront_binding_stores (tenant_id, store_id);
