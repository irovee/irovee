-- Pilot OSS DDL for manufacturing: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS manufacturing;

CREATE TABLE IF NOT EXISTS manufacturing.boms (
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
CREATE INDEX IF NOT EXISTS idx_manufacturing_boms_code ON manufacturing.boms (code);
CREATE INDEX IF NOT EXISTS idx_manufacturing_boms_created_at ON manufacturing.boms (created_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_boms_deleted_at ON manufacturing.boms (deleted_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_boms_status ON manufacturing.boms (status);
CREATE INDEX IF NOT EXISTS idx_manufacturing_boms_tenant ON manufacturing.boms (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_boms_tenant_id ON manufacturing.boms (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_boms_updated_at ON manufacturing.boms (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_manufacturing_boms_tenant_id ON manufacturing.boms (id, tenant_id);

CREATE TABLE IF NOT EXISTS manufacturing.production_batchs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_manufacturing_production_batchs_code ON manufacturing.production_batchs (code);
CREATE INDEX IF NOT EXISTS idx_manufacturing_production_batchs_created_at ON manufacturing.production_batchs (created_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_production_batchs_deleted_at ON manufacturing.production_batchs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_production_batchs_status ON manufacturing.production_batchs (status);
CREATE INDEX IF NOT EXISTS idx_manufacturing_production_batchs_tenant ON manufacturing.production_batchs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_production_batchs_tenant_id ON manufacturing.production_batchs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_production_batchs_updated_at ON manufacturing.production_batchs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_manufacturing_production_batchs_tenant_id ON manufacturing.production_batchs (id, tenant_id);

CREATE TABLE IF NOT EXISTS manufacturing.quality_checks (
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
CREATE INDEX IF NOT EXISTS idx_manufacturing_quality_checks_code ON manufacturing.quality_checks (code);
CREATE INDEX IF NOT EXISTS idx_manufacturing_quality_checks_created_at ON manufacturing.quality_checks (created_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_quality_checks_deleted_at ON manufacturing.quality_checks (deleted_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_quality_checks_status ON manufacturing.quality_checks (status);
CREATE INDEX IF NOT EXISTS idx_manufacturing_quality_checks_tenant ON manufacturing.quality_checks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_quality_checks_tenant_id ON manufacturing.quality_checks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_quality_checks_updated_at ON manufacturing.quality_checks (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_manufacturing_quality_checks_tenant_id ON manufacturing.quality_checks (id, tenant_id);

CREATE TABLE IF NOT EXISTS manufacturing.work_orders (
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
CREATE INDEX IF NOT EXISTS idx_manufacturing_work_orders_code ON manufacturing.work_orders (code);
CREATE INDEX IF NOT EXISTS idx_manufacturing_work_orders_created_at ON manufacturing.work_orders (created_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_work_orders_deleted_at ON manufacturing.work_orders (deleted_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_work_orders_status ON manufacturing.work_orders (status);
CREATE INDEX IF NOT EXISTS idx_manufacturing_work_orders_tenant ON manufacturing.work_orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_work_orders_tenant_id ON manufacturing.work_orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_work_orders_updated_at ON manufacturing.work_orders (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_manufacturing_work_orders_tenant_id ON manufacturing.work_orders (id, tenant_id);

CREATE TABLE IF NOT EXISTS manufacturing.batches (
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
CREATE INDEX IF NOT EXISTS idx_manufacturing_batches_code ON manufacturing.batches (code);
CREATE INDEX IF NOT EXISTS idx_manufacturing_batches_created_at ON manufacturing.batches (created_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_batches_deleted_at ON manufacturing.batches (deleted_at);
CREATE INDEX IF NOT EXISTS idx_manufacturing_batches_status ON manufacturing.batches (status);
CREATE INDEX IF NOT EXISTS idx_manufacturing_batches_tenant ON manufacturing.batches (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_batches_tenant_id ON manufacturing.batches (tenant_id);
CREATE INDEX IF NOT EXISTS idx_manufacturing_batches_updated_at ON manufacturing.batches (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_manufacturing_batches_tenant_id ON manufacturing.batches (id, tenant_id);

CREATE TABLE IF NOT EXISTS manufacturing.operation_evidence (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  cure_started_at timestamptz,
  description text,
  name varchar(200) NOT NULL,
  operation_code varchar(80) NOT NULL,
  photo_ref varchar(200),
  qc_ref varchar(200),
  seq integer NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'reported',
  torque_nm numeric(18,2),
  work_order_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('reported', 'accepted', 'rejected')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_manufacturing_operation_evidence_code ON manufacturing.operation_evidence (code);
CREATE INDEX IF NOT EXISTS idx_manufacturing_operation_evidence_tenant ON manufacturing.operation_evidence (tenant_id);
