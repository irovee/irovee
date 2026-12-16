-- Pilot OSS DDL for sales: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS sales;

CREATE TABLE IF NOT EXISTS sales.quotations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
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
CREATE INDEX IF NOT EXISTS idx_sales_quotations_code ON sales.quotations (code);
CREATE INDEX IF NOT EXISTS idx_sales_quotations_created_at ON sales.quotations (created_at);
CREATE INDEX IF NOT EXISTS idx_sales_quotations_deleted_at ON sales.quotations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_sales_quotations_status ON sales.quotations (status);
CREATE INDEX IF NOT EXISTS idx_sales_quotations_tenant ON sales.quotations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_quotations_tenant_id ON sales.quotations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_quotations_updated_at ON sales.quotations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_sales_quotations_tenant_id ON sales.quotations (id, tenant_id);

CREATE TABLE IF NOT EXISTS sales.sales_contracts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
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
CREATE INDEX IF NOT EXISTS idx_sales_sales_contracts_code ON sales.sales_contracts (code);
CREATE INDEX IF NOT EXISTS idx_sales_sales_contracts_created_at ON sales.sales_contracts (created_at);
CREATE INDEX IF NOT EXISTS idx_sales_sales_contracts_deleted_at ON sales.sales_contracts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_sales_sales_contracts_status ON sales.sales_contracts (status);
CREATE INDEX IF NOT EXISTS idx_sales_sales_contracts_tenant ON sales.sales_contracts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_sales_contracts_tenant_id ON sales.sales_contracts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_sales_contracts_updated_at ON sales.sales_contracts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_sales_sales_contracts_tenant_id ON sales.sales_contracts (id, tenant_id);

CREATE TABLE IF NOT EXISTS sales.sales_orders (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(18,2) NOT NULL DEFAULT 0,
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
CREATE INDEX IF NOT EXISTS idx_sales_sales_orders_code ON sales.sales_orders (code);
CREATE INDEX IF NOT EXISTS idx_sales_sales_orders_created_at ON sales.sales_orders (created_at);
CREATE INDEX IF NOT EXISTS idx_sales_sales_orders_deleted_at ON sales.sales_orders (deleted_at);
CREATE INDEX IF NOT EXISTS idx_sales_sales_orders_status ON sales.sales_orders (status);
CREATE INDEX IF NOT EXISTS idx_sales_sales_orders_tenant ON sales.sales_orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_sales_orders_tenant_id ON sales.sales_orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_sales_orders_updated_at ON sales.sales_orders (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_sales_sales_orders_tenant_id ON sales.sales_orders (id, tenant_id);

CREATE TABLE IF NOT EXISTS sales.channel_listings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  channel_id varchar(36) NOT NULL,
  currency_code varchar(8) NOT NULL,
  external_listing_id varchar(160) NOT NULL,
  external_sku varchar(160) NOT NULL,
  inventory_item_id varchar(36) NOT NULL,
  metadata jsonb NOT NULL DEFAULT '{}',
  price_cents bigint NOT NULL DEFAULT 0,
  product_id varchar(36) NOT NULL,
  product_variant_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  store_id varchar(36) NOT NULL,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_channel_listings_channel_id ON sales.channel_listings (channel_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_created_at ON sales.channel_listings (created_at);
CREATE INDEX IF NOT EXISTS idx_channel_listings_deleted_at ON sales.channel_listings (deleted_at);
CREATE INDEX IF NOT EXISTS idx_channel_listings_inventory_item_id ON sales.channel_listings (inventory_item_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_product_id ON sales.channel_listings (product_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_product_variant_id ON sales.channel_listings (product_variant_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_status ON sales.channel_listings (status);
CREATE INDEX IF NOT EXISTS idx_channel_listings_store_id ON sales.channel_listings (store_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_tenant_id ON sales.channel_listings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_channel_listings_updated_at ON sales.channel_listings (updated_at);

CREATE TABLE IF NOT EXISTS sales.customers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accepts_marketing boolean NOT NULL DEFAULT false,
  email varchar(320) NOT NULL,
  first_name varchar(120),
  last_name varchar(120),
  note text,
  phone varchar(40),
  state varchar(40) NOT NULL DEFAULT 'enabled',
  store_id varchar(36) NOT NULL,
  tags text,
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_customers_created_at ON sales.customers (created_at);
CREATE INDEX IF NOT EXISTS idx_customers_email ON sales.customers (email);
CREATE INDEX IF NOT EXISTS idx_customers_phone ON sales.customers (phone);
CREATE INDEX IF NOT EXISTS idx_customers_state ON sales.customers (state);
CREATE INDEX IF NOT EXISTS idx_customers_store_id ON sales.customers (store_id);
CREATE INDEX IF NOT EXISTS idx_customers_tenant_id ON sales.customers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_customers_updated_at ON sales.customers (updated_at);

CREATE TABLE IF NOT EXISTS sales.customer_addresses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address1 varchar(255) NOT NULL,
  address2 varchar(255),
  address_type varchar(40) NOT NULL DEFAULT 'shipping',
  city varchar(120) NOT NULL,
  company varchar(160),
  country varchar(120) NOT NULL,
  customer_id varchar(36) NOT NULL,
  first_name varchar(120),
  is_default boolean NOT NULL DEFAULT false,
  last_name varchar(120),
  phone varchar(40),
  province varchar(120),
  store_id varchar(36) NOT NULL,
  zip varchar(40),
  created_by text,
  updated_by text,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_created_at ON sales.customer_addresses (created_at);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_customer_id ON sales.customer_addresses (customer_id);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_store_id ON sales.customer_addresses (store_id);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_tenant_id ON sales.customer_addresses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_customer_addresses_updated_at ON sales.customer_addresses (updated_at);

CREATE TABLE IF NOT EXISTS sales.orders (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  canceled_at timestamptz,
  cart_id varchar(36),
  checkout_idempotency_key varchar(160),
  checkout_payload_hash varchar(64),
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  customer_id varchar(36),
  discount_cents bigint NOT NULL DEFAULT 0,
  email varchar(320),
  financial_status varchar(40) NOT NULL DEFAULT 'pending',
  fulfillment_status varchar(40) NOT NULL DEFAULT 'unfulfilled',
  number varchar(40) NOT NULL,
  payment_reference_id varchar(36),
  placed_at timestamptz,
  shipping_cents bigint NOT NULL DEFAULT 0,
  snapshot_version bigint NOT NULL DEFAULT 1,
  source_channel_id varchar(36),
  status varchar(40) NOT NULL DEFAULT 'open',
  store_id varchar(36),
  subtotal_cents bigint NOT NULL DEFAULT 0,
  tax_cents bigint NOT NULL DEFAULT 0,
  total_cents bigint NOT NULL DEFAULT 0,
  created_by text,
  updated_by text,
  checkout_id uuid,
  checkout_version bigint,
  checkout_digest varchar(128),
  channel_ref varchar(255),
  guest_contact_ref varchar(255),
  customer_snapshot_id uuid,
  customer_snapshot_digest varchar(128),
  billing_address_json jsonb,
  shipping_address_json jsonb,
  currency_exponent smallint NOT NULL DEFAULT 2,
  promotion_decision_ref varchar(255),
  tax_quote_id uuid,
  tax_decision_digest varchar(128),
  reservation_group_id uuid,
  payment_terms_mode varchar(24),
  purchase_order_ref varchar(255),
  capture_policy varchar(24),
  version bigint NOT NULL DEFAULT 1,
  captured_minor bigint NOT NULL DEFAULT 0,
  refunded_minor bigint NOT NULL DEFAULT 0,
  recovery_status text NOT NULL DEFAULT 'none' CHECK (recovery_status IN('none','confirm','defer','compensation_required')),
  recovery_command_id uuid,
  recovery_reason text,
  recovery_source_evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(recovery_source_evidence_refs)='array'),
  recovery_request_digest char(64),
  recovery_result_digest char(64),
  recovery_event_id uuid,
  recovery_audit_event_id uuid,
  CHECK (subtotal_cents >= 0 AND tax_cents >= 0 AND shipping_cents >= 0 AND discount_cents >= 0 AND total_cents >= 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (version > 0),
  CHECK (captured_minor >= 0 AND refunded_minor >= 0 AND refunded_minor <= captured_minor),
  CHECK (currency_exponent BETWEEN 0 AND 4),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_orders_cart_id ON sales.orders (cart_id);
CREATE INDEX IF NOT EXISTS idx_orders_checkout_idempotency_key ON sales.orders (checkout_idempotency_key);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON sales.orders (created_at);
CREATE INDEX IF NOT EXISTS idx_orders_customer_id ON sales.orders (customer_id);
CREATE INDEX IF NOT EXISTS idx_orders_email ON sales.orders (email);
CREATE INDEX IF NOT EXISTS idx_orders_financial_status ON sales.orders (financial_status);
CREATE INDEX IF NOT EXISTS idx_orders_fulfillment_status ON sales.orders (fulfillment_status);
CREATE INDEX IF NOT EXISTS idx_orders_payment_reference_id ON sales.orders (payment_reference_id);
CREATE INDEX IF NOT EXISTS idx_orders_source_channel_id ON sales.orders (source_channel_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON sales.orders (status);
CREATE INDEX IF NOT EXISTS idx_orders_store_id ON sales.orders (store_id);
CREATE INDEX IF NOT EXISTS idx_orders_tenant_id ON sales.orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_orders_updated_at ON sales.orders (updated_at);
  -- folded unique index uniq_orders_number into constraint uq_sales_orders_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_sales_orders_number') THEN ALTER TABLE sales.orders ADD CONSTRAINT uq_sales_orders_number UNIQUE (number); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_orders_tenant_checkout_idempotency ON sales.orders (tenant_id, checkout_idempotency_key) WHERE checkout_idempotency_key IS NOT NULL AND checkout_idempotency_key <> '';
CREATE INDEX IF NOT EXISTS idx_orders_tenant_status_created ON sales.orders (tenant_id, status, created_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_orders_tenant_checkout ON sales.orders (tenant_id, checkout_id) WHERE checkout_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_orders_tenant_financial_cursor ON sales.orders (tenant_id, financial_status, created_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_sales_order_recovery_command ON sales.orders (tenant_id, recovery_command_id) WHERE recovery_command_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS sales.order_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  discount_cents bigint NOT NULL DEFAULT 0,
  fulfillment_state varchar(40) NOT NULL DEFAULT 'unfulfilled',
  line_total_cents bigint NOT NULL DEFAULT 0,
  order_id uuid NOT NULL,
  price_cents bigint NOT NULL DEFAULT 0,
  product_id varchar(36) NOT NULL,
  quantity bigint NOT NULL DEFAULT 1,
  sku varchar(120),
  store_id varchar(36) NOT NULL,
  tax_cents bigint NOT NULL DEFAULT 0,
  title varchar(255) NOT NULL,
  variant_id varchar(36),
  created_by text,
  updated_by text,
  CHECK (quantity > 0),
  CHECK (price_cents >= 0 AND discount_cents >= 0 AND tax_cents >= 0 AND line_total_cents >= 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_order_items_created_at ON sales.order_items (created_at);
CREATE INDEX IF NOT EXISTS idx_order_items_fulfillment_state ON sales.order_items (fulfillment_state);
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON sales.order_items (order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON sales.order_items (product_id);
CREATE INDEX IF NOT EXISTS idx_order_items_sku ON sales.order_items (sku);
CREATE INDEX IF NOT EXISTS idx_order_items_store_id ON sales.order_items (store_id);
CREATE INDEX IF NOT EXISTS idx_order_items_tenant_id ON sales.order_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_items_updated_at ON sales.order_items (updated_at);
CREATE INDEX IF NOT EXISTS idx_order_items_variant_id ON sales.order_items (variant_id);

CREATE TABLE IF NOT EXISTS sales.channels (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  capabilities jsonb NOT NULL DEFAULT '{}',
  currency_code varchar(8) NOT NULL,
  default_location_id varchar(36),
  locale varchar(32),
  name varchar(160) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  store_id varchar(36) NOT NULL,
  type varchar(40) NOT NULL,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sales_channels_created_at ON sales.channels (created_at);
CREATE INDEX IF NOT EXISTS idx_sales_channels_default_location_id ON sales.channels (default_location_id);
CREATE INDEX IF NOT EXISTS idx_sales_channels_deleted_at ON sales.channels (deleted_at);
CREATE INDEX IF NOT EXISTS idx_sales_channels_status ON sales.channels (status);
CREATE INDEX IF NOT EXISTS idx_sales_channels_store_id ON sales.channels (store_id);
CREATE INDEX IF NOT EXISTS idx_sales_channels_tenant_id ON sales.channels (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_channels_type ON sales.channels (type);
CREATE INDEX IF NOT EXISTS idx_sales_channels_updated_at ON sales.channels (updated_at);

CREATE TABLE IF NOT EXISTS sales.quotes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  quote_number varchar(64) NOT NULL,
  customer_ref varchar(255) NOT NULL,
  currency_code char(3) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  valid_until timestamptz,
  total_amount numeric(24,8) NOT NULL DEFAULT 0,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_sales_quotes_quote_number_tenant_id UNIQUE (tenant_id, quote_number),
  CHECK (status IN ('draft','published','accepted','expired','rejected','cancelled')),
  CHECK (version > 0 AND total_amount >= 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_quotes_tenant_status_cursor ON sales.quotes (tenant_id, status, created_at, id);
CREATE INDEX IF NOT EXISTS idx_quotes_tenant ON sales.quotes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_quotes_created ON sales.quotes (created_at);
CREATE INDEX IF NOT EXISTS idx_quotes_updated ON sales.quotes (updated_at);

CREATE TABLE IF NOT EXISTS sales.quote_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  quote_id uuid NOT NULL,
  line_number integer NOT NULL,
  product_ref varchar(255) NOT NULL,
  description text NOT NULL,
  quantity numeric(24,8) NOT NULL,
  unit_price numeric(24,8) NOT NULL,
  tax_decision_ref varchar(255),
  line_total numeric(24,8) NOT NULL DEFAULT 0,
  CONSTRAINT uq_sales_quote_lines_line_number_quote_id UNIQUE (quote_id, line_number),
  CHECK (line_number > 0 AND quantity > 0 AND unit_price >= 0 AND line_total >= 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_quote_lines_tenant_cursor ON sales.quote_lines (tenant_id, quote_id, id);
CREATE INDEX IF NOT EXISTS idx_quote_lines_tenant ON sales.quote_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_quote_lines_quote ON sales.quote_lines (quote_id);
CREATE INDEX IF NOT EXISTS idx_quote_lines_created ON sales.quote_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_quote_lines_updated ON sales.quote_lines (updated_at);

CREATE TABLE IF NOT EXISTS sales.quote_acceptances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  quote_id uuid NOT NULL,
  accepted_by_ref varchar(255) NOT NULL,
  accepted_version bigint NOT NULL,
  acceptance_evidence_ref varchar(255),
  accepted_at timestamptz NOT NULL,
  CONSTRAINT uq_sales_quote_acceptances_quote_id_tenant_id UNIQUE (tenant_id, quote_id),
  CHECK (accepted_version > 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_quote_acceptances_tenant ON sales.quote_acceptances (tenant_id);
CREATE INDEX IF NOT EXISTS idx_quote_acceptances_quote ON sales.quote_acceptances (quote_id);
CREATE INDEX IF NOT EXISTS idx_quote_acceptances_created ON sales.quote_acceptances (created_at);
CREATE INDEX IF NOT EXISTS idx_quote_acceptances_updated ON sales.quote_acceptances (updated_at);

CREATE TABLE IF NOT EXISTS sales.order_lines (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  source_line_id uuid NOT NULL,
  line_number integer NOT NULL,
  product_id uuid NOT NULL,
  product_version_id uuid NOT NULL,
  variant_id uuid NOT NULL,
  variant_version_id uuid NOT NULL,
  title varchar(255) NOT NULL DEFAULT '',
  sku varchar(120) NOT NULL DEFAULT '',
  price_snapshot_id uuid NOT NULL,
  price_digest varchar(128) NOT NULL,
  tax_category_ref varchar(255) NOT NULL,
  quantity bigint NOT NULL,
  unit_price_minor bigint NOT NULL,
  discount_minor bigint NOT NULL DEFAULT 0,
  tax_minor bigint NOT NULL DEFAULT 0,
  line_total_minor bigint NOT NULL,
  fulfilled_quantity bigint NOT NULL DEFAULT 0,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_sales_order_lines_line_number_order_id UNIQUE (order_id, line_number),
  CONSTRAINT uq_sales_order_lines_order_id_source_line_id_tenant_id UNIQUE (tenant_id, order_id, source_line_id),
  CHECK (line_number > 0 AND quantity > 0 AND unit_price_minor >= 0 AND discount_minor >= 0 AND tax_minor >= 0 AND line_total_minor >= 0 AND fulfilled_quantity BETWEEN 0 AND quantity AND version > 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_order_lines_tenant_order_cursor ON sales.order_lines (tenant_id, order_id, id);
CREATE INDEX IF NOT EXISTS idx_order_lines_tenant ON sales.order_lines (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_lines_order ON sales.order_lines (order_id);
CREATE INDEX IF NOT EXISTS idx_order_lines_created ON sales.order_lines (created_at);
CREATE INDEX IF NOT EXISTS idx_order_lines_updated ON sales.order_lines (updated_at);

CREATE TABLE IF NOT EXISTS sales.order_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  order_version bigint NOT NULL,
  snapshot_type varchar(40) NOT NULL,
  snapshot_json jsonb NOT NULL,
  snapshot_digest varchar(128) NOT NULL,
  CONSTRAINT uq_sales_order_snapshots_order_id_order_version_snapshot_type_tenant_id UNIQUE (tenant_id, order_id, order_version, snapshot_type),
  CHECK (order_version > 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_order_snapshots_tenant ON sales.order_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_snapshots_order ON sales.order_snapshots (order_id);
CREATE INDEX IF NOT EXISTS idx_order_snapshots_created ON sales.order_snapshots (created_at);

CREATE TABLE IF NOT EXISTS sales.order_state_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  from_status varchar(40) NOT NULL,
  to_status varchar(40) NOT NULL,
  reason_code varchar(64) NOT NULL,
  order_version bigint NOT NULL,
  source_event_id uuid,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT uq_sales_order_state_events_order_id_order_version_tenant_id_to_status UNIQUE (tenant_id, order_id, order_version, to_status),
  CHECK (order_version > 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_order_state_events_tenant_cursor ON sales.order_state_events (tenant_id, order_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_order_state_events_tenant ON sales.order_state_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_state_events_order ON sales.order_state_events (order_id);
CREATE INDEX IF NOT EXISTS idx_order_state_events_created ON sales.order_state_events (created_at);

CREATE TABLE IF NOT EXISTS sales.order_amendments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  base_version bigint NOT NULL,
  target_version bigint NOT NULL,
  reason_code varchar(64) NOT NULL,
  requested_changes jsonb NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  workflow_ref varchar(255),
  CHECK (base_version > 0 AND target_version > base_version),
  CHECK (status IN ('pending','approved','rejected','applied','cancelled')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_order_amendments_tenant ON sales.order_amendments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_amendments_order ON sales.order_amendments (order_id);
CREATE INDEX IF NOT EXISTS idx_order_amendments_created ON sales.order_amendments (created_at);
CREATE INDEX IF NOT EXISTS idx_order_amendments_updated ON sales.order_amendments (updated_at);

CREATE TABLE IF NOT EXISTS sales.order_holds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  hold_type varchar(32) NOT NULL,
  reason_code varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  placed_at timestamptz NOT NULL,
  released_at timestamptz,
  evidence_ref varchar(255),
  CHECK (status IN ('active','released','expired')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_order_holds_active ON sales.order_holds (tenant_id, order_id, status, id);
CREATE INDEX IF NOT EXISTS idx_order_holds_tenant ON sales.order_holds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_holds_order ON sales.order_holds (order_id);
CREATE INDEX IF NOT EXISTS idx_order_holds_created ON sales.order_holds (created_at);

CREATE TABLE IF NOT EXISTS sales.credit_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  decision_ref varchar(255) NOT NULL,
  decision_digest varchar(128) NOT NULL,
  outcome varchar(24) NOT NULL,
  approved_limit_minor bigint,
  decided_at timestamptz NOT NULL,
  expires_at timestamptz,
  CONSTRAINT uq_sales_credit_decisions_decision_ref_tenant_id UNIQUE (tenant_id, decision_ref),
  CHECK (outcome IN ('approved','declined','review_required')),
  CHECK (approved_limit_minor IS NULL OR approved_limit_minor >= 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_credit_decisions_tenant ON sales.credit_decisions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_credit_decisions_order ON sales.credit_decisions (order_id);
CREATE INDEX IF NOT EXISTS idx_credit_decisions_created ON sales.credit_decisions (created_at);

CREATE TABLE IF NOT EXISTS sales.allocation_demands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  order_version bigint NOT NULL,
  reservation_group_id uuid NOT NULL,
  line_quantities jsonb NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  decision_ref varchar(255),
  CONSTRAINT uq_sales_allocation_demands_order_id_order_version_tenant_id UNIQUE (tenant_id, order_id, order_version),
  CHECK (status IN ('pending','accepted','partial','rejected','cancelled')),
  CHECK (order_version > 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_allocation_demands_pending ON sales.allocation_demands (tenant_id, status, created_at, id);
CREATE INDEX IF NOT EXISTS idx_allocation_demands_tenant ON sales.allocation_demands (tenant_id);
CREATE INDEX IF NOT EXISTS idx_allocation_demands_order ON sales.allocation_demands (order_id);
CREATE INDEX IF NOT EXISTS idx_allocation_demands_created ON sales.allocation_demands (created_at);
CREATE INDEX IF NOT EXISTS idx_allocation_demands_updated ON sales.allocation_demands (updated_at);

CREATE TABLE IF NOT EXISTS sales.fulfillment_demands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  allocation_demand_id uuid,
  order_version bigint NOT NULL,
  ship_to_json jsonb NOT NULL,
  line_quantities jsonb NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  CONSTRAINT uq_sales_fulfillment_demands_order_id_order_version_tenant_id UNIQUE (tenant_id, order_id, order_version),
  CHECK (status IN ('pending','accepted','partial','fulfilled','failed','cancelled')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fulfillment_demands_pending ON sales.fulfillment_demands (tenant_id, status, created_at, id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_demands_tenant ON sales.fulfillment_demands (tenant_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_demands_order ON sales.fulfillment_demands (order_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_demands_allocation ON sales.fulfillment_demands (allocation_demand_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_demands_created ON sales.fulfillment_demands (created_at);
CREATE INDEX IF NOT EXISTS idx_fulfillment_demands_updated ON sales.fulfillment_demands (updated_at);

CREATE TABLE IF NOT EXISTS sales.fulfillment_observations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  fulfillment_demand_id uuid NOT NULL,
  logistics_ref varchar(255) NOT NULL,
  observation_type varchar(32) NOT NULL,
  line_quantities jsonb NOT NULL,
  observed_at timestamptz NOT NULL,
  source_event_id uuid NOT NULL,
  CONSTRAINT uq_sales_fulfillment_observations_source_event_id_tenant_id UNIQUE (tenant_id, source_event_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fulfillment_observations_tenant ON sales.fulfillment_observations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_observations_demand ON sales.fulfillment_observations (fulfillment_demand_id);
CREATE INDEX IF NOT EXISTS idx_fulfillment_observations_created ON sales.fulfillment_observations (created_at);

CREATE TABLE IF NOT EXISTS sales.order_cancellations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  order_version bigint NOT NULL,
  reason_code varchar(64) NOT NULL,
  requested_by_ref varchar(255) NOT NULL,
  compensation_status varchar(32) NOT NULL DEFAULT 'pending',
  cancelled_at timestamptz,
  idempotency_key text,
  request_digest char(64),
  source_evidence jsonb,
  lines_json jsonb,
  stage varchar(48),
  outcome varchar(32),
  decision_digest char(64),
  requested_event_id uuid,
  decision_event_id uuid,
  result_json jsonb,
  inventory_required boolean NOT NULL DEFAULT false,
  tax_required boolean NOT NULL DEFAULT false,
  inventory_terminal_event_id uuid,
  tax_terminal_event_id uuid,
  inventory_evidence jsonb,
  tax_evidence jsonb,
  applied_event_id uuid,
  payment_required boolean NOT NULL DEFAULT false,
  payment_action varchar(16),
  payment_request_event_id uuid,
  payment_terminal_event_id uuid,
  payment_evidence jsonb,
  CONSTRAINT uq_sales_order_cancellations_order_id_tenant_id UNIQUE (tenant_id, order_id),
  CHECK (compensation_status IN ('pending','inventory_released','payment_voided','refund_required','completed','reconciliation_required')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_order_cancellations_tenant ON sales.order_cancellations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_cancellations_order ON sales.order_cancellations (order_id);
CREATE INDEX IF NOT EXISTS idx_order_cancellations_created ON sales.order_cancellations (created_at);
CREATE INDEX IF NOT EXISTS idx_order_cancellations_updated ON sales.order_cancellations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_order_cancellations_tenant_idempotency ON sales.order_cancellations (tenant_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_order_cancellations_payment_request ON sales.order_cancellations (tenant_id, payment_request_event_id) WHERE payment_request_event_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS sales.return_authorizations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  rma_number varchar(64) NOT NULL,
  reason_code varchar(64) NOT NULL,
  line_quantities jsonb NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'authorized',
  expires_at timestamptz,
  CONSTRAINT uq_sales_return_authorizations_rma_number_tenant_id UNIQUE (tenant_id, rma_number),
  CHECK (status IN ('authorized','in_transit','received','inspected','closed','rejected')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_return_authorizations_tenant ON sales.return_authorizations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_return_authorizations_order ON sales.return_authorizations (order_id);
CREATE INDEX IF NOT EXISTS idx_return_authorizations_created ON sales.return_authorizations (created_at);
CREATE INDEX IF NOT EXISTS idx_return_authorizations_updated ON sales.return_authorizations (updated_at);

CREATE TABLE IF NOT EXISTS sales.exchange_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  return_authorization_id uuid NOT NULL,
  replacement_spec jsonb NOT NULL,
  replacement_order_id uuid,
  status varchar(24) NOT NULL DEFAULT 'pending',
  CHECK (status IN ('pending','approved','rejected','ordered','completed','cancelled')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_exchange_requests_tenant ON sales.exchange_requests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_exchange_requests_return ON sales.exchange_requests (return_authorization_id);
CREATE INDEX IF NOT EXISTS idx_exchange_requests_replacement ON sales.exchange_requests (replacement_order_id);
CREATE INDEX IF NOT EXISTS idx_exchange_requests_created ON sales.exchange_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_exchange_requests_updated ON sales.exchange_requests (updated_at);

CREATE TABLE IF NOT EXISTS sales.refund_intents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  return_authorization_id uuid,
  capture_id uuid NOT NULL,
  amount_minor bigint NOT NULL,
  currency_code char(3) NOT NULL,
  reason_code varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'requested',
  payment_refund_id uuid,
  CHECK (amount_minor > 0),
  CHECK (status IN ('requested','accepted','succeeded','failed','unknown','reconciliation_required')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_refund_intents_tenant ON sales.refund_intents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_refund_intents_order ON sales.refund_intents (order_id);
CREATE INDEX IF NOT EXISTS idx_refund_intents_return ON sales.refund_intents (return_authorization_id);
CREATE INDEX IF NOT EXISTS idx_refund_intents_created ON sales.refund_intents (created_at);
CREATE INDEX IF NOT EXISTS idx_refund_intents_updated ON sales.refund_intents (updated_at);

CREATE TABLE IF NOT EXISTS sales.customer_service_actions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  action_type varchar(64) NOT NULL,
  actor_ref varchar(255) NOT NULL,
  reason_code varchar(64) NOT NULL,
  outcome varchar(64) NOT NULL,
  support_case_ref varchar(255),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_customer_service_actions_cursor ON sales.customer_service_actions (tenant_id, order_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_customer_service_actions_tenant ON sales.customer_service_actions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_customer_service_actions_order ON sales.customer_service_actions (order_id);
CREATE INDEX IF NOT EXISTS idx_customer_service_actions_created ON sales.customer_service_actions (created_at);

CREATE TABLE IF NOT EXISTS sales.integration_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  order_id uuid NOT NULL,
  owner_module varchar(40) NOT NULL,
  ref_type varchar(64) NOT NULL,
  external_ref varchar(255) NOT NULL,
  source_event_id varchar(64) NOT NULL,
  amount_minor bigint,
  status varchar(24) NOT NULL,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT uq_sales_integration_refs_external_ref_owner_module_ref_type_tenant_id UNIQUE (tenant_id, owner_module, ref_type, external_ref),
  CONSTRAINT uq_sales_integration_refs_source_event_id_tenant_id UNIQUE (tenant_id, source_event_id),
  CHECK (amount_minor IS NULL OR amount_minor >= 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_integration_refs_order_cursor ON sales.integration_refs (tenant_id, order_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_integration_refs_tenant ON sales.integration_refs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_integration_refs_order ON sales.integration_refs (order_id);
CREATE INDEX IF NOT EXISTS idx_integration_refs_created ON sales.integration_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_integration_refs_updated ON sales.integration_refs (updated_at);

CREATE TABLE IF NOT EXISTS sales.reconciliation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  scope varchar(32) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'running',
  started_at timestamptz NOT NULL,
  completed_at timestamptz,
  result_digest varchar(128),
  finding_count bigint NOT NULL DEFAULT 0,
  CHECK (status IN ('running','completed','failed')),
  CHECK (finding_count >= 0),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_reconciliation_runs_cursor ON sales.reconciliation_runs (tenant_id, status, created_at, id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_runs_tenant ON sales.reconciliation_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_runs_created ON sales.reconciliation_runs (created_at);

CREATE TABLE IF NOT EXISTS sales.reconciliation_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  reconciliation_run_id uuid NOT NULL,
  order_id uuid,
  finding_type varchar(64) NOT NULL,
  expected_json jsonb NOT NULL,
  actual_json jsonb NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'open',
  resolution_ref varchar(255),
  CHECK (status IN ('open','resolved','waived')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_reconciliation_items_cursor ON sales.reconciliation_items (tenant_id, reconciliation_run_id, status, id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_items_tenant ON sales.reconciliation_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_items_run ON sales.reconciliation_items (reconciliation_run_id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_items_order ON sales.reconciliation_items (order_id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_items_created ON sales.reconciliation_items (created_at);
CREATE INDEX IF NOT EXISTS idx_reconciliation_items_updated ON sales.reconciliation_items (updated_at);

CREATE TABLE IF NOT EXISTS sales.outbox_terminal_failures (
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
  CONSTRAINT uq_sales_outbox_terminal_failures_module_name_outbox_id UNIQUE (module_name, outbox_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_tenant ON sales.outbox_terminal_failures (tenant_id, failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_failed_at ON sales.outbox_terminal_failures (failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_created_at ON sales.outbox_terminal_failures (created_at, id);

CREATE TABLE IF NOT EXISTS sales.order_access_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  order_id uuid NOT NULL,
  order_ref varchar(200) NOT NULL,
  customer_ref varchar(200) NOT NULL DEFAULT '',
  guest_session_digest varchar(64) NOT NULL DEFAULT '',
  source_checkout_id uuid NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('active','revoked')),
  CONSTRAINT uq_sales_order_access_bindings_order_id_tenant_id UNIQUE (tenant_id, order_id),
  CONSTRAINT uq_sales_order_access_bindings_order_ref_tenant_id UNIQUE (tenant_id, order_ref),
  CHECK((customer_ref<>'') <> (guest_session_digest<>'')),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sales_order_access_customer ON sales.order_access_bindings (tenant_id, customer_ref, created_at, order_ref);
CREATE INDEX IF NOT EXISTS idx_sales_order_access_guest ON sales.order_access_bindings (guest_session_digest, created_at, order_ref) WHERE guest_session_digest<>'';
CREATE INDEX IF NOT EXISTS idx_sales_order_access_order ON sales.order_access_bindings (order_id);
CREATE INDEX IF NOT EXISTS idx_sales_order_access_created ON sales.order_access_bindings (created_at);
CREATE INDEX IF NOT EXISTS idx_sales_order_access_updated ON sales.order_access_bindings (updated_at);

CREATE TABLE IF NOT EXISTS sales.order_line_access_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  order_id uuid NOT NULL,
  order_line_id uuid NOT NULL,
  line_ref varchar(200) NOT NULL,
  CONSTRAINT uq_sales_order_line_access_bindings_order_line_id_tenant_id UNIQUE (tenant_id, order_line_id),
  CONSTRAINT uq_sales_order_line_access_bindings_line_ref_order_id_tenant_id UNIQUE (tenant_id, order_id, line_ref),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sales_order_line_access_tenant ON sales.order_line_access_bindings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_order_line_access_order ON sales.order_line_access_bindings (order_id);
CREATE INDEX IF NOT EXISTS idx_sales_order_line_access_line ON sales.order_line_access_bindings (order_line_id);
CREATE INDEX IF NOT EXISTS idx_sales_order_line_access_created ON sales.order_line_access_bindings (created_at);

CREATE TABLE IF NOT EXISTS sales.customer_order_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  order_id uuid NOT NULL,
  command_id uuid NOT NULL CHECK (uuid_extract_version(command_id)=7),
  command_type varchar(40) NOT NULL,
  request_digest varchar(64) NOT NULL,
  response_version bigint NOT NULL,
  CONSTRAINT uq_sales_customer_order_commands_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sales_customer_order_commands_created ON sales.customer_order_commands (created_at);
CREATE INDEX IF NOT EXISTS idx_sales_customer_order_commands_tenant ON sales.customer_order_commands (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sales_customer_order_commands_order ON sales.customer_order_commands (order_id);

CREATE TABLE IF NOT EXISTS sales.return_inspection_facts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  event_id uuid NOT NULL,
  inspection_id uuid NOT NULL,
  return_authorization_id uuid NOT NULL,
  order_id uuid NOT NULL,
  return_receipt_id uuid NOT NULL,
  return_request_id uuid NOT NULL,
  shipment_id uuid NOT NULL,
  shipment_version bigint NOT NULL CHECK (shipment_version > 0),
  outcome varchar(16) NOT NULL CHECK (outcome IN ('accepted','rejected')),
  condition_code varchar(64) NOT NULL CHECK (condition_code ~ '^[a-z][a-z0-9_]{0,63}$'),
  evidence_ref varchar(255) NOT NULL,
  evidence_digest char(64) NOT NULL CHECK (evidence_digest ~ '^[0-9a-f]{64}$'),
  correlation_id varchar(255) NOT NULL,
  causation_id varchar(255) NOT NULL,
  inspected_at timestamptz NOT NULL,
  recorded_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_sales_return_inspection_facts_event_id_tenant_id UNIQUE (tenant_id, event_id),
  CONSTRAINT uq_sales_return_inspection_facts_inspection_id_tenant_id UNIQUE (tenant_id, inspection_id),
  CHECK (uuid_extract_version(id) = 7),
  CHECK (uuid_extract_version(tenant_id) = 7),
  CHECK (uuid_extract_version(event_id) = 7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sales_return_inspection_order ON sales.return_inspection_facts (tenant_id, order_id, inspected_at, event_id);
CREATE INDEX IF NOT EXISTS idx_sales_return_inspection_rma ON sales.return_inspection_facts (tenant_id, return_authorization_id, shipment_version, event_id);
CREATE INDEX IF NOT EXISTS idx_sales_return_inspection_order_fk ON sales.return_inspection_facts (order_id);
CREATE INDEX IF NOT EXISTS idx_sales_return_inspection_rma_fk ON sales.return_inspection_facts (return_authorization_id);
CREATE INDEX IF NOT EXISTS idx_sales_return_inspection_recorded ON sales.return_inspection_facts (tenant_id, recorded_at, id);
