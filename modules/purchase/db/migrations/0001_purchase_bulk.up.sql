-- Pilot OSS DDL for purchase: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS purchase;

CREATE TABLE IF NOT EXISTS purchase.goods_receipts (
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
CREATE INDEX IF NOT EXISTS idx_purchase_goods_receipts_code ON purchase.goods_receipts (code);
CREATE INDEX IF NOT EXISTS idx_purchase_goods_receipts_created_at ON purchase.goods_receipts (created_at);
CREATE INDEX IF NOT EXISTS idx_purchase_goods_receipts_deleted_at ON purchase.goods_receipts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_purchase_goods_receipts_status ON purchase.goods_receipts (status);
CREATE INDEX IF NOT EXISTS idx_purchase_goods_receipts_tenant ON purchase.goods_receipts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_purchase_goods_receipts_tenant_id ON purchase.goods_receipts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_purchase_goods_receipts_updated_at ON purchase.goods_receipts (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_purchase_goods_receipts_tenant_id ON purchase.goods_receipts (id, tenant_id);

CREATE TABLE IF NOT EXISTS purchase.purchase_orders (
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
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_orders_code ON purchase.purchase_orders (code);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_orders_created_at ON purchase.purchase_orders (created_at);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_orders_deleted_at ON purchase.purchase_orders (deleted_at);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_orders_status ON purchase.purchase_orders (status);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_orders_tenant ON purchase.purchase_orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_orders_tenant_id ON purchase.purchase_orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_orders_updated_at ON purchase.purchase_orders (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_purchase_purchase_orders_tenant_id ON purchase.purchase_orders (id, tenant_id);

CREATE TABLE IF NOT EXISTS purchase.purchase_requisitions (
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
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_requisitions_code ON purchase.purchase_requisitions (code);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_requisitions_created_at ON purchase.purchase_requisitions (created_at);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_requisitions_deleted_at ON purchase.purchase_requisitions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_requisitions_status ON purchase.purchase_requisitions (status);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_requisitions_tenant ON purchase.purchase_requisitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_requisitions_tenant_id ON purchase.purchase_requisitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_purchase_purchase_requisitions_updated_at ON purchase.purchase_requisitions (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_purchase_purchase_requisitions_tenant_id ON purchase.purchase_requisitions (id, tenant_id);

CREATE TABLE IF NOT EXISTS purchase.rfqs (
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
CREATE INDEX IF NOT EXISTS idx_purchase_rfqs_code ON purchase.rfqs (code);
CREATE INDEX IF NOT EXISTS idx_purchase_rfqs_created_at ON purchase.rfqs (created_at);
CREATE INDEX IF NOT EXISTS idx_purchase_rfqs_deleted_at ON purchase.rfqs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_purchase_rfqs_status ON purchase.rfqs (status);
CREATE INDEX IF NOT EXISTS idx_purchase_rfqs_tenant ON purchase.rfqs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_purchase_rfqs_tenant_id ON purchase.rfqs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_purchase_rfqs_updated_at ON purchase.rfqs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_purchase_rfqs_tenant_id ON purchase.rfqs (id, tenant_id);
