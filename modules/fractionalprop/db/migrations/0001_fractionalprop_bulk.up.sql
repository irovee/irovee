-- Pilot OSS DDL for fractionalprop: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS fractionalprop;

CREATE TABLE IF NOT EXISTS fractionalprop.properties (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address varchar(400),
  area_sqft bigint NOT NULL DEFAULT 0,
  bathrooms bigint NOT NULL DEFAULT 0,
  bedrooms bigint NOT NULL DEFAULT 0,
  city varchar(120),
  code varchar(80) NOT NULL,
  country varchar(80),
  maintenance_cents bigint NOT NULL DEFAULT 0,
  name varchar(200) NOT NULL,
  occupancy_status varchar(40) NOT NULL DEFAULT 'vacant',
  ownership_status varchar(40) NOT NULL DEFAULT 'open',
  postal_code varchar(40),
  property_type varchar(40) NOT NULL,
  share_price_cents bigint NOT NULL DEFAULT 0,
  state varchar(120),
  status varchar(40) NOT NULL DEFAULT 'draft',
  total_shares bigint NOT NULL DEFAULT 10000,
  created_by text,
  updated_by text,
  CHECK (occupancy_status IN ('vacant', 'occupied', 'booked', 'under_maintenance', 'unavailable')),
  CHECK (ownership_status IN ('open', 'partially_allocated', 'fully_allocated', 'blocked', 'closed')),
  CHECK (property_type IN ('flat', 'apartment', 'villa', 'plot', 'land', 'farm_land', 'commercial_unit', 'other')),
  CHECK (status IN ('draft', 'active', 'suspended', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_properties_city ON fractionalprop.properties (city);
CREATE INDEX IF NOT EXISTS idx_properties_code ON fractionalprop.properties (code);
CREATE INDEX IF NOT EXISTS idx_properties_country ON fractionalprop.properties (country);
CREATE INDEX IF NOT EXISTS idx_properties_created_at ON fractionalprop.properties (created_at);
CREATE INDEX IF NOT EXISTS idx_properties_name ON fractionalprop.properties (name);
CREATE INDEX IF NOT EXISTS idx_properties_occupancy_status ON fractionalprop.properties (occupancy_status);
CREATE INDEX IF NOT EXISTS idx_properties_ownership_status ON fractionalprop.properties (ownership_status);
CREATE INDEX IF NOT EXISTS idx_properties_postal_code ON fractionalprop.properties (postal_code);
CREATE INDEX IF NOT EXISTS idx_properties_property_type ON fractionalprop.properties (property_type);
CREATE INDEX IF NOT EXISTS idx_properties_state ON fractionalprop.properties (state);
CREATE INDEX IF NOT EXISTS idx_properties_status ON fractionalprop.properties (status);
CREATE INDEX IF NOT EXISTS idx_properties_tenant ON fractionalprop.properties (tenant_id);
CREATE INDEX IF NOT EXISTS idx_properties_updated_at ON fractionalprop.properties (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_properties_tenant_code ON fractionalprop.properties (tenant_id, code);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_properties_tenant_id ON fractionalprop.properties (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_properties_tenant_id ON fractionalprop.properties (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.property_shares (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  acquired_at varchar(10) NOT NULL,
  owner_id varchar(36) NOT NULL,
  property_id varchar(36) NOT NULL,
  purchase_price_cents bigint NOT NULL DEFAULT 0,
  shares_owned bigint NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'pending',
  created_by text,
  updated_by text,
  CHECK (status IN ('pending', 'active', 'cancelled', 'transferred', 'suspended', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_property_shares_acquired_at ON fractionalprop.property_shares (acquired_at);
CREATE INDEX IF NOT EXISTS idx_property_shares_created_at ON fractionalprop.property_shares (created_at);
CREATE INDEX IF NOT EXISTS idx_property_shares_owner_current ON fractionalprop.property_shares (tenant_id, owner_id, property_id, status);
CREATE INDEX IF NOT EXISTS idx_property_shares_owner_id ON fractionalprop.property_shares (owner_id);
CREATE INDEX IF NOT EXISTS idx_property_shares_property ON fractionalprop.property_shares (tenant_id, property_id);
CREATE INDEX IF NOT EXISTS idx_property_shares_property_id ON fractionalprop.property_shares (property_id);
CREATE INDEX IF NOT EXISTS idx_property_shares_property_tenant ON fractionalprop.property_shares (property_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_property_shares_status ON fractionalprop.property_shares (status);
CREATE INDEX IF NOT EXISTS idx_property_shares_tenant_id ON fractionalprop.property_shares (tenant_id);
CREATE INDEX IF NOT EXISTS idx_property_shares_updated_at ON fractionalprop.property_shares (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_property_shares_current_owner ON fractionalprop.property_shares (tenant_id, property_id, owner_id) WHERE status IN ('pending', 'active', 'suspended');

CREATE TABLE IF NOT EXISTS fractionalprop.property_usage_reservations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approval_status varchar(40) NOT NULL DEFAULT 'pending',
  end_date varchar(10) NOT NULL,
  nights bigint NOT NULL DEFAULT 0,
  notes varchar(2000),
  property_id varchar(36) NOT NULL,
  purpose varchar(40) NOT NULL,
  requester_id varchar(36) NOT NULL,
  start_date varchar(10) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'requested',
  created_by text,
  updated_by text,
  CHECK (approval_status IN ('pending', 'approved', 'rejected', 'needs_review')),
  CHECK (purpose IN ('stay', 'maintenance', 'inspection', 'guest', 'blocked')),
  CHECK (status IN ('requested', 'approved', 'rejected', 'cancelled', 'checked_in', 'checked_out', 'completed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_approval_status ON fractionalprop.property_usage_reservations (approval_status);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_created_at ON fractionalprop.property_usage_reservations (created_at);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_property_dates ON fractionalprop.property_usage_reservations (tenant_id, end_date, property_id, start_date);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_property_id ON fractionalprop.property_usage_reservations (property_id);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_property_tenant ON fractionalprop.property_usage_reservations (property_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_purpose ON fractionalprop.property_usage_reservations (purpose);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_requester_id ON fractionalprop.property_usage_reservations (requester_id);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_status ON fractionalprop.property_usage_reservations (status);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_tenant_id ON fractionalprop.property_usage_reservations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_updated_at ON fractionalprop.property_usage_reservations (updated_at);
CREATE INDEX IF NOT EXISTS idx_property_usage_reservations_tenant_property_range ON fractionalprop.property_usage_reservations (tenant_id, property_id, start_date, end_date);

CREATE TABLE IF NOT EXISTS fractionalprop.assets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_type varchar(40) NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  document_ref varchar(512),
  external_ref varchar(255),
  name varchar(200) NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'draft',
  usage_policy varchar(40) NOT NULL DEFAULT 'none',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (asset_type IN ('farmland', 'cottage', 'vehicle', 'fleet_pool', 'custom')),
  CHECK (status IN ('draft', 'active', 'suspended', 'archived')),
  CHECK (usage_policy IN ('none', 'nights_quota')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_assets_tenant ON fractionalprop.assets (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_fractionalprop_assets_id_tenant ON fractionalprop.assets (id, tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.distribution_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  distributable numeric(20,6) NOT NULL DEFAULT 0,
  expense_amount numeric(20,6) NOT NULL DEFAULT 0,
  fee_amount numeric(20,6) NOT NULL DEFAULT 0,
  fee_rule_version bigint NOT NULL DEFAULT 1,
  gross_amount numeric(20,6) NOT NULL DEFAULT 0,
  holdings_snapshot jsonb,
  idempotency_key varchar(160) NOT NULL,
  net_amount numeric(20,6) NOT NULL DEFAULT 0,
  period_end timestamptz NOT NULL,
  period_start timestamptz NOT NULL,
  record_date timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'calculated', 'approved', 'paid', 'void')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_distribution_runs_asset_id_tenant_id ON fractionalprop.distribution_runs (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_distribution_runs_tenant ON fractionalprop.distribution_runs (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_fractionalprop_distribution_runs_id_tenant ON fractionalprop.distribution_runs (id, tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.distribution_entitlements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  distribution_id uuid NOT NULL,
  gross_share numeric(20,6) NOT NULL DEFAULT 0,
  holder_ref varchar(160) NOT NULL,
  net_share numeric(20,6) NOT NULL DEFAULT 0,
  units numeric(28,8) NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_distribution_entitlements_distribution_id_tenant_id ON fractionalprop.distribution_entitlements (distribution_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_distribution_entitlements_tenant ON fractionalprop.distribution_entitlements (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_fractionalprop_distribution_entitlements_id_tenant ON fractionalprop.distribution_entitlements (id, tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.expense_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(20,6) NOT NULL DEFAULT 0,
  asset_id uuid NOT NULL,
  category varchar(40) NOT NULL,
  currency varchar(3) NOT NULL,
  invoice_ref varchar(160),
  note varchar(512),
  occurred_at timestamptz NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  vendor_ref varchar(160),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (category IN ('seed', 'labour', 'upkeep', 'fuel', 'maintenance', 'crew', 'fee', 'tax', 'manual')),
  CHECK (status IN ('pending', 'confirmed', 'void')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_expense_entries_asset_id_tenant_id ON fractionalprop.expense_entries (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_expense_entries_tenant ON fractionalprop.expense_entries (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.fee_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  effective_from timestamptz NOT NULL,
  fixed_amount numeric(20,6) NOT NULL DEFAULT 0,
  platform_pct numeric(7,6) NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'active',
  version bigint NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_fee_rules_asset_id_tenant_id ON fractionalprop.fee_rules (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_fee_rules_tenant ON fractionalprop.fee_rules (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.holdings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  holder_ref varchar(160) NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'active',
  units numeric(28,8) NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'locked', 'closed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_holdings_asset_id_tenant_id ON fractionalprop.holdings (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_holdings_tenant ON fractionalprop.holdings (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.income_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(20,6) NOT NULL DEFAULT 0,
  asset_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  note varchar(512),
  occurred_at timestamptz NOT NULL,
  payment_ref varchar(160),
  receipt_ref varchar(512),
  source_type varchar(40) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (source_type IN ('crop_sale', 'cottage_booking', 'trip_revenue', 'rental', 'manual')),
  CHECK (status IN ('pending', 'confirmed', 'void')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_income_entries_asset_id_tenant_id ON fractionalprop.income_entries (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_income_entries_tenant ON fractionalprop.income_entries (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.payout_instructions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount numeric(20,6) NOT NULL DEFAULT 0,
  beneficiary_ref varchar(160) NOT NULL,
  currency varchar(3) NOT NULL,
  entitlement_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  paid_at timestamptz,
  payment_ref varchar(160),
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'pending',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('pending', 'instructed', 'paid', 'failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_payout_instructions_entitlement_id_tenant_id ON fractionalprop.payout_instructions (entitlement_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_payout_instructions_tenant ON fractionalprop.payout_instructions (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.transfers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  from_holder_ref varchar(160) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  mode varchar(24) NOT NULL DEFAULT 'manual',
  reason varchar(512),
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'requested',
  to_holder_ref varchar(160) NOT NULL,
  units numeric(28,8) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (mode IN ('manual', 'automatic')),
  CHECK (status IN ('requested', 'approved', 'executed', 'rejected', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_transfers_asset_id_tenant_id ON fractionalprop.transfers (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_transfers_tenant ON fractionalprop.transfers (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.cases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  description text,
  kind varchar(40) NOT NULL,
  resolution varchar(2000),
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'open',
  subject varchar(200) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (kind IN ('discrepancy', 'dispute', 'refund', 'other')),
  CHECK (status IN ('open', 'in_review', 'resolved', 'closed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_cases_asset_id_tenant_id ON fractionalprop.cases (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_cases_tenant ON fractionalprop.cases (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.issuances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  holder_ref varchar(160) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  subscription_id uuid NOT NULL,
  units numeric(28,8) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_issuances_asset_id_tenant_id ON fractionalprop.issuances (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_issuances_subscription_id_tenant_id ON fractionalprop.issuances (subscription_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_issuances_tenant ON fractionalprop.issuances (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.subscriptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  holder_ref varchar(160) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  payment_ref varchar(160),
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'requested',
  units_requested numeric(28,8) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('requested', 'approved', 'issued', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_subscriptions_asset_id_tenant_id ON fractionalprop.subscriptions (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_subscriptions_tenant ON fractionalprop.subscriptions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_fractionalprop_subscriptions_id_tenant ON fractionalprop.subscriptions (id, tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.buyback_elections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  holder_ref varchar(160) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  offer_id uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'elected',
  units_accepted numeric(28,8) NOT NULL DEFAULT 0,
  units_offered numeric(28,8) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('elected', 'accepted', 'rejected', 'settled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_buyback_elections_offer_id_tenant_id ON fractionalprop.buyback_elections (offer_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_buyback_elections_tenant ON fractionalprop.buyback_elections (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.buyback_offers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  expires_at timestamptz,
  idempotency_key varchar(160) NOT NULL,
  max_units numeric(28,8) NOT NULL,
  price_per_unit numeric(20,6) NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  settlement_ref varchar(160),
  status varchar(40) NOT NULL DEFAULT 'open',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('open', 'settled', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_buyback_offers_asset_id_tenant_id ON fractionalprop.buyback_offers (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_buyback_offers_tenant ON fractionalprop.buyback_offers (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_fractionalprop_buyback_offers_id_tenant ON fractionalprop.buyback_offers (id, tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.corporate_actions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  holdings_snapshot jsonb,
  idempotency_key varchar(160) NOT NULL,
  kind varchar(40) NOT NULL,
  ratio_den bigint NOT NULL DEFAULT 1,
  ratio_num bigint NOT NULL DEFAULT 1,
  recipient_holder varchar(160),
  record_date timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'draft',
  units_new numeric(28,8) NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (kind IN ('split', 'consolidation', 'expansion')),
  CHECK (status IN ('draft', 'approved', 'executed', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_corporate_actions_asset_id_tenant_id ON fractionalprop.corporate_actions (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_corporate_actions_tenant ON fractionalprop.corporate_actions (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.investor_eligibility_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  decision_ref varchar(160),
  holder_ref varchar(160) NOT NULL,
  kyc_status varchar(40) NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'active',
  valid_until timestamptz NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (kyc_status IN ('pending', 'verified', 'rejected')),
  CHECK (status IN ('active', 'archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_investor_eligibility_refs_asset_id_tenant_id ON fractionalprop.investor_eligibility_refs (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_investor_eligibility_refs_tenant ON fractionalprop.investor_eligibility_refs (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.secondary_listings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  expires_at timestamptz,
  filled numeric(28,8) NOT NULL DEFAULT 0,
  holder_ref varchar(160) NOT NULL,
  price numeric(20,6) NOT NULL,
  quantity numeric(28,8) NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  side varchar(8) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'open',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (side IN ('buy', 'sell')),
  CHECK (status IN ('open', 'partial', 'filled', 'cancelled', 'expired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_secondary_listings_asset_id_tenant_id ON fractionalprop.secondary_listings (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_secondary_listings_tenant ON fractionalprop.secondary_listings (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_fractionalprop_secondary_listings_id_tenant ON fractionalprop.secondary_listings (id, tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.trade_matches (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  buy_listing_id uuid NOT NULL,
  buyer_ref varchar(160) NOT NULL,
  currency varchar(3) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  price numeric(20,6) NOT NULL,
  quantity numeric(28,8) NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  sell_listing_id uuid NOT NULL,
  seller_ref varchar(160) NOT NULL,
  settlement_ref varchar(160),
  status varchar(40) NOT NULL DEFAULT 'matched',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('matched', 'settled', 'failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_trade_matches_asset_id_tenant_id ON fractionalprop.trade_matches (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_trade_matches_buy_listing_id_tenant_id ON fractionalprop.trade_matches (buy_listing_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_trade_matches_sell_listing_id_tenant_id ON fractionalprop.trade_matches (sell_listing_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_trade_matches_tenant ON fractionalprop.trade_matches (tenant_id);

CREATE TABLE IF NOT EXISTS fractionalprop.valuation_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_id uuid NOT NULL,
  currency varchar(3) NOT NULL,
  inputs_ref varchar(512),
  method varchar(40) NOT NULL,
  per_unit_value numeric(20,6) NOT NULL,
  record_date timestamptz NOT NULL,
  row_version bigint NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (method IN ('appraisal', 'income_capitalization', 'comparable_sales', 'book_value', 'manual')),
  CHECK (status IN ('draft', 'approved', 'superseded', 'void')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_valuation_snapshots_asset_id_tenant_id ON fractionalprop.valuation_snapshots (asset_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_fractionalprop_valuation_snapshots_tenant ON fractionalprop.valuation_snapshots (tenant_id);
