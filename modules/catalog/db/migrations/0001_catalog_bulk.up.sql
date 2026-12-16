-- Pilot OSS DDL for catalog: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS catalog;

CREATE TABLE IF NOT EXISTS catalog.brands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  name varchar(240) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'inactive')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_brands_tenant ON catalog.brands (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_brands_id_tenant ON catalog.brands (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_brands_tenant_code ON catalog.brands (tenant_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.catalogs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  current_draft_version_id uuid,
  current_published_version_id uuid,
  name varchar(240) NOT NULL,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_catalogs_tenant ON catalog.catalogs (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalogs_id_tenant ON catalog.catalogs (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalogs_tenant_code ON catalog.catalogs (tenant_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.domain_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_ref uuid NOT NULL,
  aggregate_id uuid NOT NULL,
  aggregate_type varchar(100) NOT NULL,
  aggregate_version bigint NOT NULL,
  causation_id uuid,
  content_hash varchar(64) NOT NULL,
  correlation_id uuid NOT NULL,
  event_type varchar(160) NOT NULL,
  legal_hold_reference varchar(160),
  occurred_at timestamptz NOT NULL,
  payload jsonb NOT NULL,
  retention_reference varchar(160) NOT NULL,
  schema_version integer NOT NULL,
  source_event_id uuid NOT NULL,
  supersedes_record_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_catalog_domain_events_tenant ON catalog.domain_events (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_domain_events_id_tenant ON catalog.domain_events (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_domain_events_source_event ON catalog.domain_events (tenant_id, source_event_id);

CREATE TABLE IF NOT EXISTS catalog.pending_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  aggregate_id uuid NOT NULL,
  aggregate_type varchar(100) NOT NULL,
  attempt_count integer NOT NULL DEFAULT 0,
  command_type varchar(100) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  last_error_code varchar(100),
  request_hash varchar(64) NOT NULL,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'reserved',
  workflow_instance_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('reserved', 'waiting_approval', 'approved', 'rejected', 'completed', 'failed', 'expired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_catalog_pending_commands_tenant ON catalog.pending_commands (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_pending_command_idem ON catalog.pending_commands (tenant_id, command_type, idempotency_key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_pending_commands_id_tenant ON catalog.pending_commands (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approval_required boolean NOT NULL DEFAULT false,
  catalog_id uuid NOT NULL,
  effective_from timestamptz,
  effective_to timestamptz,
  published_at timestamptz,
  published_by uuid,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'draft',
  version_number integer NOT NULL,
  workflow_instance_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'validating', 'validation_failed', 'ready', 'approval_pending', 'approved', 'publishing', 'published', 'failed', 'cancelled', 'superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_catalog_versions_tenant ON catalog.versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_versions_id_catalog_tenant ON catalog.versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_versions_id_tenant ON catalog.versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_versions_number ON catalog.versions (tenant_id, catalog_id, version_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.version_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_version_id uuid NOT NULL,
  position integer NOT NULL DEFAULT 0,
  product_id uuid NOT NULL,
  product_version_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_catalog_version_items_tenant ON catalog.version_items (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_version_items_id_tenant ON catalog.version_items (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_version_product ON catalog.version_items (tenant_id, catalog_version_id, product_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.categories (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  category_tree_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_categories_tenant ON catalog.categories (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_categories_id_tenant ON catalog.categories (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_categories_tree_code ON catalog.categories (tenant_id, category_tree_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.category_trees (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  current_published_version_id uuid,
  name varchar(240) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_category_trees_tenant ON catalog.category_trees (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_category_trees_catalog_code ON catalog.category_trees (tenant_id, catalog_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_category_trees_id_tenant ON catalog.category_trees (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.category_tree_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  category_tree_id uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'draft',
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'published', 'superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_category_tree_versions_tenant ON catalog.category_tree_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_category_tree_versions_id_tenant ON catalog.category_tree_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_category_tree_versions_number ON catalog.category_tree_versions (tenant_id, category_tree_id, version_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.category_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  category_id uuid NOT NULL,
  category_tree_version_id uuid NOT NULL,
  name varchar(240) NOT NULL,
  parent_category_id uuid,
  position integer NOT NULL DEFAULT 0,
  slug varchar(180) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_category_versions_tenant ON catalog.category_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_category_version_tree ON catalog.category_versions (tenant_id, category_tree_version_id, slug) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_category_versions_id_tenant ON catalog.category_versions (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.channel_projections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active_catalog_version_id uuid,
  active_publication_manifest_id uuid,
  catalog_id uuid NOT NULL,
  channel_id uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'inactive',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('inactive', 'publishing', 'active', 'failed', 'rolling_back')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_channel_projections_tenant ON catalog.channel_projections (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_channel_projection ON catalog.channel_projections (tenant_id, channel_id, catalog_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_channel_projections_id_tenant ON catalog.channel_projections (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.collections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  current_published_version_id uuid,
  name varchar(240) NOT NULL,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_collections_tenant ON catalog.collections (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_collections_catalog_code ON catalog.collections (tenant_id, catalog_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_collections_id_tenant ON catalog.collections (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.collection_memberships (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  collection_version_id uuid NOT NULL,
  position integer NOT NULL DEFAULT 0,
  product_version_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_collection_memberships_tenant ON catalog.collection_memberships (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_collection_membership ON catalog.collection_memberships (tenant_id, collection_version_id, product_version_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_collection_memberships_id_tenant ON catalog.collection_memberships (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.collection_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  collection_id uuid NOT NULL,
  description text,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'draft',
  title varchar(240) NOT NULL,
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'published', 'superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_collection_versions_tenant ON catalog.collection_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_collection_versions_id_tenant ON catalog.collection_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_collection_versions_number ON catalog.collection_versions (tenant_id, collection_id, version_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.price_books (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  currency_code char(3) NOT NULL,
  current_published_version_id uuid,
  name varchar(240) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_price_books_tenant ON catalog.price_books (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_price_books_catalog_code ON catalog.price_books (tenant_id, catalog_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_price_books_id_tenant ON catalog.price_books (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.price_book_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  channel_id uuid NOT NULL,
  effective_from timestamptz,
  effective_to timestamptz,
  price_book_id uuid NOT NULL,
  priority integer NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_price_book_assignments_tenant ON catalog.price_book_assignments (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_price_book_assignment ON catalog.price_book_assignments (tenant_id, price_book_id, channel_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_price_book_assignments_id_tenant ON catalog.price_book_assignments (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.price_book_entries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount_minor bigint NOT NULL,
  currency_code char(3) NOT NULL,
  effective_from timestamptz,
  effective_to timestamptz,
  minimum_quantity numeric(20,6) NOT NULL DEFAULT 1,
  price_book_version_id uuid NOT NULL,
  priority integer NOT NULL DEFAULT 0,
  product_id uuid NOT NULL,
  product_variant_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_price_book_entries_tenant ON catalog.price_book_entries (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_price_book_entries_id_tenant ON catalog.price_book_entries (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.price_book_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from timestamptz,
  effective_to timestamptz,
  price_book_id uuid NOT NULL,
  published_at timestamptz,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'draft',
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'published', 'superseded', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_price_book_versions_tenant ON catalog.price_book_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_price_book_versions_id_tenant ON catalog.price_book_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_price_book_versions_number ON catalog.price_book_versions (tenant_id, price_book_id, version_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.products (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  current_draft_version_id uuid,
  current_published_version_id uuid,
  retired_at timestamptz,
  retired_by uuid,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_products_id_tenant ON catalog.products (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_tenant ON catalog.products (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_products_catalog_code ON catalog.products (tenant_id, catalog_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_products_id_tenant ON catalog.products (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.custom_field_registry_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  entity_type varchar(120) NOT NULL,
  code varchar(180) NOT NULL,
  active_version_id uuid,
  status varchar(20) NOT NULL,
  source_event_id uuid NOT NULL,
  source_updated_at timestamptz NOT NULL,
  synced_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uq_custom_field_registry_definition_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_custom_field_registry_code UNIQUE (tenant_id, entity_type, code),
  CHECK (status IN ('DRAFT','ACTIVE','INACTIVE','ARCHIVED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_custom_field_registry_definitions_tenant ON catalog.custom_field_registry_definitions (tenant_id);

CREATE TABLE IF NOT EXISTS catalog.custom_field_registry_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  version_number integer NOT NULL,
  data_type varchar(40) NOT NULL,
  lookup_id uuid,
  entity_reference_type varchar(160),
  value_scope varchar(30) NOT NULL,
  is_multivalued boolean NOT NULL,
  is_sensitive boolean NOT NULL,
  is_encrypted boolean NOT NULL,
  is_searchable boolean NOT NULL,
  is_filterable boolean NOT NULL,
  is_sortable boolean NOT NULL,
  is_unique boolean NOT NULL,
  status varchar(20) NOT NULL,
  checksum varchar(64) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  source_event_id uuid NOT NULL,
  source_updated_at timestamptz NOT NULL,
  synced_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uq_custom_field_registry_version_identity UNIQUE (id, field_definition_id, tenant_id),
  CONSTRAINT uq_custom_field_registry_version_number UNIQUE (tenant_id, field_definition_id, version_number),
  CHECK (status IN ('PUBLISHED','ARCHIVED')),
  CHECK (value_scope IN ('ENTITY','SUBMISSION','SECTION_INSTANCE')),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_custom_field_registry_versions_active ON catalog.custom_field_registry_versions (tenant_id, field_definition_id, status, effective_from);
CREATE INDEX IF NOT EXISTS idx_custom_field_registry_versions_definition_fk ON catalog.custom_field_registry_versions (field_definition_id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.products_custom_text_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  value text NOT NULL,
  is_encrypted boolean NOT NULL DEFAULT FALSE,
  value_hash varchar(128),
  masked_value text,
  encryption_key_reference varchar(240),
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_products_custom_text_values_current_index ON catalog.products_custom_text_values (tenant_id, product_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_custom_text_values_entity_field ON catalog.products_custom_text_values (tenant_id, product_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_products_custom_text_values_field_version_fk ON catalog.products_custom_text_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_custom_text_values_field_fk ON catalog.products_custom_text_values (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_custom_text_values_entity_tenant ON catalog.products_custom_text_values (product_id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.products_custom_number_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  value_type varchar(20) NOT NULL,
  value numeric(30,10) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (value_type IN ('INTEGER','DECIMAL','MONEY','PERCENTAGE','BOOLEAN')),
  CHECK (value_type <> 'BOOLEAN' OR value IN (0,1)),
  CHECK (value_type <> 'INTEGER' OR value = trunc(value)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_products_custom_number_values_current_index ON catalog.products_custom_number_values (tenant_id, product_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_custom_number_values_entity_field ON catalog.products_custom_number_values (tenant_id, product_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_products_custom_number_values_field_version_fk ON catalog.products_custom_number_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_custom_number_values_field_fk ON catalog.products_custom_number_values (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_custom_number_values_entity_tenant ON catalog.products_custom_number_values (product_id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.products_custom_temporal_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  temporal_type varchar(20) NOT NULL,
  date_value date,
  time_value time,
  datetime_value timestamptz,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK ((temporal_type = 'DATE' AND date_value IS NOT NULL AND time_value IS NULL AND datetime_value IS NULL) OR (temporal_type = 'TIME' AND date_value IS NULL AND time_value IS NOT NULL AND datetime_value IS NULL) OR (temporal_type = 'DATETIME' AND date_value IS NULL AND time_value IS NULL AND datetime_value IS NOT NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_products_custom_temporal_values_current_index ON catalog.products_custom_temporal_values (tenant_id, product_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_custom_temporal_values_entity_field ON catalog.products_custom_temporal_values (tenant_id, product_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_products_custom_temporal_values_field_version_fk ON catalog.products_custom_temporal_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_custom_temporal_values_field_fk ON catalog.products_custom_temporal_values (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_custom_temporal_values_entity_tenant ON catalog.products_custom_temporal_values (product_id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.products_custom_reference_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  reference_type varchar(20) NOT NULL,
  option_id uuid,
  file_id uuid,
  referenced_entity_type varchar(120),
  referenced_entity_id uuid,
  display_value_snapshot text,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK ((reference_type = 'LOOKUP_OPTION' AND option_id IS NOT NULL AND file_id IS NULL AND referenced_entity_type IS NULL AND referenced_entity_id IS NULL) OR (reference_type = 'FILE' AND option_id IS NULL AND file_id IS NOT NULL AND referenced_entity_type IS NULL AND referenced_entity_id IS NULL) OR (reference_type = 'ENTITY' AND option_id IS NULL AND file_id IS NULL AND referenced_entity_type IS NOT NULL AND referenced_entity_id IS NOT NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_products_custom_reference_values_current_index ON catalog.products_custom_reference_values (tenant_id, product_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_custom_reference_values_entity_field ON catalog.products_custom_reference_values (tenant_id, product_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_products_custom_reference_values_field_version_fk ON catalog.products_custom_reference_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_custom_reference_values_field_fk ON catalog.products_custom_reference_values (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_products_custom_reference_values_entity_tenant ON catalog.products_custom_reference_values (product_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_products_custom_reference_values_current_option ON catalog.products_custom_reference_values (tenant_id, product_id, field_definition_id, option_id) WHERE option_id IS NOT NULL AND deleted_at IS NULL AND effective_to IS NULL;

CREATE TABLE IF NOT EXISTS catalog.product_category_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  category_version_id uuid NOT NULL,
  "primary" boolean NOT NULL DEFAULT false,
  product_version_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_category_assignments_tenant ON catalog.product_category_assignments (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_category_assignment ON catalog.product_category_assignments (tenant_id, product_version_id, category_version_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_category_assignments_id_tenant ON catalog.product_category_assignments (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.product_completeness_results (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_hash varchar(64) NOT NULL,
  error_count integer NOT NULL DEFAULT 0,
  legal_hold_reference varchar(160),
  outcome varchar(20) NOT NULL,
  product_version_id uuid NOT NULL,
  result jsonb NOT NULL,
  retention_reference varchar(160) NOT NULL,
  source_event_id uuid NOT NULL,
  supersedes_record_id uuid,
  warning_count integer NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CHECK (outcome IN ('passed', 'failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_completeness_results_tenant ON catalog.product_completeness_results (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_completeness_results_id_tenant ON catalog.product_completeness_results (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_completeness_results_source_event ON catalog.product_completeness_results (tenant_id, source_event_id);

CREATE TABLE IF NOT EXISTS catalog.product_documents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  document_id uuid NOT NULL,
  media_type varchar(160) NOT NULL,
  retention_status varchar(20) NOT NULL DEFAULT 'active',
  sha256 varchar(64) NOT NULL,
  size_bytes bigint NOT NULL,
  source_version varchar(160) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (retention_status IN ('active', 'retained', 'expired', 'legal_hold', 'purged')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_documents_tenant ON catalog.product_documents (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_documents_id_tenant ON catalog.product_documents (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.product_identifiers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_id uuid NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  kind varchar(20) NOT NULL,
  normalized_value varchar(180) NOT NULL,
  product_id uuid NOT NULL,
  product_variant_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (kind IN ('sku', 'gtin', 'mpn')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_identifiers_tenant ON catalog.product_identifiers (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_identifiers_id_tenant ON catalog.product_identifiers (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_identifiers_scope ON catalog.product_identifiers (tenant_id, catalog_id, kind, normalized_value) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.product_media (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  alt_text varchar(500),
  position integer NOT NULL DEFAULT 0,
  product_document_id uuid NOT NULL,
  product_variant_version_id uuid,
  product_version_id uuid NOT NULL,
  role varchar(24) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (role IN ('primary', 'gallery', 'thumbnail', 'video', 'manual', 'certificate')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_media_tenant ON catalog.product_media (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_media_id_tenant ON catalog.product_media (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_media_role_position ON catalog.product_media (tenant_id, product_version_id, role, position) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.product_option_axes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  name varchar(180) NOT NULL,
  position integer NOT NULL DEFAULT 0,
  product_version_id uuid NOT NULL,
  required boolean NOT NULL DEFAULT true,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_option_axes_tenant ON catalog.product_option_axes (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_option_axes_code ON catalog.product_option_axes (tenant_id, product_version_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_option_axes_id_tenant ON catalog.product_option_axes (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.product_option_axis_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  axis_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  label varchar(180) NOT NULL,
  position integer NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_option_axis_values_tenant ON catalog.product_option_axis_values (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_option_axis_values_code ON catalog.product_option_axis_values (tenant_id, axis_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_option_axis_values_id_tenant ON catalog.product_option_axis_values (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.product_variants (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  current_draft_version_id uuid,
  current_published_version_id uuid,
  is_default boolean NOT NULL DEFAULT false,
  product_id uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_variants_id_tenant ON catalog.product_variants (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_tenant ON catalog.product_variants (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_variants_id_tenant ON catalog.product_variants (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_variants_product_code ON catalog.product_variants (tenant_id, code) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.product_variants_custom_text_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_variant_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  value text NOT NULL,
  is_encrypted boolean NOT NULL DEFAULT FALSE,
  value_hash varchar(128),
  masked_value text,
  encryption_key_reference varchar(240),
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_variants_custom_text_values_current_index ON catalog.product_variants_custom_text_values (tenant_id, product_variant_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_text_values_entity_field ON catalog.product_variants_custom_text_values (tenant_id, product_variant_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_text_values_field_version_fk ON catalog.product_variants_custom_text_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_text_values_field_fk ON catalog.product_variants_custom_text_values (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_text_values_entity_tenant ON catalog.product_variants_custom_text_values (product_variant_id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.product_variants_custom_number_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_variant_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  value_type varchar(20) NOT NULL,
  value numeric(30,10) NOT NULL,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (value_type IN ('INTEGER','DECIMAL','MONEY','PERCENTAGE','BOOLEAN')),
  CHECK (value_type <> 'BOOLEAN' OR value IN (0,1)),
  CHECK (value_type <> 'INTEGER' OR value = trunc(value)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_variants_custom_number_values_current_index ON catalog.product_variants_custom_number_values (tenant_id, product_variant_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_number_values_entity_field ON catalog.product_variants_custom_number_values (tenant_id, product_variant_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_number_values_field_version_fk ON catalog.product_variants_custom_number_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_number_values_field_fk ON catalog.product_variants_custom_number_values (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_number_values_entity_tenant ON catalog.product_variants_custom_number_values (product_variant_id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.product_variants_custom_temporal_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_variant_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  temporal_type varchar(20) NOT NULL,
  date_value date,
  time_value time,
  datetime_value timestamptz,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK ((temporal_type = 'DATE' AND date_value IS NOT NULL AND time_value IS NULL AND datetime_value IS NULL) OR (temporal_type = 'TIME' AND date_value IS NULL AND time_value IS NOT NULL AND datetime_value IS NULL) OR (temporal_type = 'DATETIME' AND date_value IS NULL AND time_value IS NULL AND datetime_value IS NOT NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_variants_custom_temporal_values_current_index ON catalog.product_variants_custom_temporal_values (tenant_id, product_variant_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_temporal_values_entity_field ON catalog.product_variants_custom_temporal_values (tenant_id, product_variant_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_temporal_values_field_version_fk ON catalog.product_variants_custom_temporal_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_temporal_values_field_fk ON catalog.product_variants_custom_temporal_values (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_temporal_values_entity_tenant ON catalog.product_variants_custom_temporal_values (product_variant_id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.product_variants_custom_reference_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_variant_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  value_index integer NOT NULL DEFAULT 0,
  reference_type varchar(20) NOT NULL,
  option_id uuid,
  file_id uuid,
  referenced_entity_type varchar(120),
  referenced_entity_id uuid,
  display_value_snapshot text,
  schema_version integer NOT NULL DEFAULT 1,
  effective_from date NOT NULL DEFAULT CURRENT_DATE,
  effective_to date,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (value_index >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK ((reference_type = 'LOOKUP_OPTION' AND option_id IS NOT NULL AND file_id IS NULL AND referenced_entity_type IS NULL AND referenced_entity_id IS NULL) OR (reference_type = 'FILE' AND option_id IS NULL AND file_id IS NOT NULL AND referenced_entity_type IS NULL AND referenced_entity_id IS NULL) OR (reference_type = 'ENTITY' AND option_id IS NULL AND file_id IS NULL AND referenced_entity_type IS NOT NULL AND referenced_entity_id IS NOT NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_variants_custom_reference_values_current_index ON catalog.product_variants_custom_reference_values (tenant_id, product_variant_id, field_definition_id, value_index) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_reference_values_entity_field ON catalog.product_variants_custom_reference_values (tenant_id, product_variant_id, field_definition_id, value_index);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_reference_values_field_version_fk ON catalog.product_variants_custom_reference_values (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_reference_values_field_fk ON catalog.product_variants_custom_reference_values (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_variants_custom_reference_values_entity_tenant ON catalog.product_variants_custom_reference_values (product_variant_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_variants_custom_reference_values_current_option ON catalog.product_variants_custom_reference_values (tenant_id, product_variant_id, field_definition_id, option_id) WHERE option_id IS NOT NULL AND deleted_at IS NULL AND effective_to IS NULL;

CREATE TABLE IF NOT EXISTS catalog.product_variant_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  custom_schema_version integer,
  custom_values_sha256 varchar(64),
  custom_values_snapshot jsonb,
  product_variant_id uuid NOT NULL,
  product_version_id uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'draft',
  title varchar(300),
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'ready', 'published', 'superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_variant_versions_tenant ON catalog.product_variant_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_variant_versions_id_parent_tenant ON catalog.product_variant_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_variant_versions_id_tenant ON catalog.product_variant_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_variant_versions_number ON catalog.product_variant_versions (tenant_id, product_variant_id, version_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.product_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  brand_id uuid,
  custom_schema_version integer,
  custom_values_sha256 varchar(64),
  custom_values_snapshot jsonb,
  description text,
  product_id uuid NOT NULL,
  published_at timestamptz,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'draft',
  title varchar(300) NOT NULL,
  unit_code varchar(32),
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'validating', 'validation_failed', 'ready', 'approved', 'published', 'superseded')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_versions_tenant ON catalog.product_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_versions_id_product_tenant ON catalog.product_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_versions_id_tenant ON catalog.product_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_versions_number ON catalog.product_versions (tenant_id, product_id, version_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.publication_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  artifact_document_id uuid,
  attempt_count integer NOT NULL DEFAULT 0,
  base_job_id uuid,
  base_job_run_id uuid,
  cancellation_requested_at timestamptz,
  cancelled_at timestamptz,
  catalog_version_id uuid NOT NULL,
  channel_projection_id uuid NOT NULL,
  completed_at timestamptz,
  correlation_id uuid NOT NULL,
  error_code varchar(80),
  error_reference varchar(240),
  expected_version bigint NOT NULL DEFAULT 0,
  failed_at timestamptz,
  idempotency_key varchar(160) NOT NULL,
  next_retry_at timestamptz,
  operation_type varchar(80) NOT NULL,
  partition_cursor varchar(500),
  previous_manifest_id uuid,
  requested_at timestamptz NOT NULL,
  retry_of_operation_id uuid,
  row_version bigint NOT NULL DEFAULT 0,
  started_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'requested',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('requested', 'running', 'succeeded', 'failed', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_publication_jobs_tenant ON catalog.publication_jobs (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_publication_jobs_id_tenant ON catalog.publication_jobs (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_publication_jobs_operation_idempotency ON catalog.publication_jobs (tenant_id, operation_type, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.publication_job_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  discrepancy jsonb,
  partition_key varchar(180) NOT NULL,
  publication_job_id uuid NOT NULL,
  source_count bigint NOT NULL DEFAULT 0,
  source_digest varchar(64),
  status varchar(20) NOT NULL DEFAULT 'requested',
  target_count bigint NOT NULL DEFAULT 0,
  target_digest varchar(64),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('requested', 'running', 'succeeded', 'failed', 'cancelled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_publication_job_items_tenant ON catalog.publication_job_items (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_publication_job_item ON catalog.publication_job_items (tenant_id, publication_job_id, partition_key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_publication_job_items_id_tenant ON catalog.publication_job_items (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.publication_manifests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  artifact_document_id uuid,
  artifact_encryption_key_reference varchar(240),
  artifact_media_type varchar(160),
  artifact_object_reference varchar(512),
  artifact_retention_status varchar(24),
  artifact_sha256 varchar(64),
  artifact_signing_key_reference varchar(240),
  artifact_size_bytes bigint,
  artifact_source_version varchar(160),
  catalog_version_id uuid NOT NULL,
  certified_at timestamptz NOT NULL,
  channel_projection_id uuid NOT NULL,
  content_hash varchar(64) NOT NULL,
  item_count bigint NOT NULL,
  legal_hold_reference varchar(160),
  publication_job_id uuid NOT NULL,
  retention_reference varchar(160) NOT NULL,
  source_event_id uuid NOT NULL,
  supersedes_record_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CHECK (artifact_retention_status IN ('active', 'retained', 'expired', 'legal_hold', 'purged')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_publication_manifests_tenant ON catalog.publication_manifests (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_publication_manifests_id_tenant ON catalog.publication_manifests (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_publication_manifests_source_event ON catalog.publication_manifests (tenant_id, source_event_id);

CREATE TABLE IF NOT EXISTS catalog.publication_rollbacks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  channel_projection_id uuid NOT NULL,
  completed_at timestamptz NOT NULL,
  content_hash varchar(64) NOT NULL,
  from_manifest_id uuid NOT NULL,
  legal_hold_reference varchar(160),
  reason text,
  retention_reference varchar(160) NOT NULL,
  source_event_id uuid NOT NULL,
  supersedes_record_id uuid,
  to_manifest_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_publication_rollbacks_tenant ON catalog.publication_rollbacks (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_publication_rollbacks_id_tenant ON catalog.publication_rollbacks (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_publication_rollbacks_source_event ON catalog.publication_rollbacks (tenant_id, source_event_id);

CREATE TABLE IF NOT EXISTS catalog.variant_combination_signatures (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  product_version_id uuid NOT NULL,
  signature_sha256 varchar(64) NOT NULL,
  variant_version_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_variant_combination_signatures_tenant ON catalog.variant_combination_signatures (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_variant_combination_signature ON catalog.variant_combination_signatures (tenant_id, product_version_id, signature_sha256) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_variant_combination_signatures_id_tenant ON catalog.variant_combination_signatures (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_variant_combination_variant ON catalog.variant_combination_signatures (tenant_id, variant_version_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.variant_option_selections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  axis_id uuid NOT NULL,
  axis_value_id uuid NOT NULL,
  variant_version_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_variant_option_selections_tenant ON catalog.variant_option_selections (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_variant_option_axis ON catalog.variant_option_selections (tenant_id, variant_version_id, axis_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_variant_option_selections_id_tenant ON catalog.variant_option_selections (id, tenant_id);

CREATE TABLE IF NOT EXISTS catalog.outbox_terminal_failures (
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
  CONSTRAINT uq_catalog_outbox_terminal_failures_module_name_outbox_id UNIQUE (module_name, outbox_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_tenant ON catalog.outbox_terminal_failures (tenant_id, failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_failed_at ON catalog.outbox_terminal_failures (failed_at, id);
CREATE INDEX IF NOT EXISTS idx_outbox_terminal_failures_created_at ON catalog.outbox_terminal_failures (created_at, id);

CREATE TABLE IF NOT EXISTS catalog.product_bundles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  current_version_id uuid,
  "key" varchar(120) NOT NULL,
  kind varchar(16) NOT NULL DEFAULT 'bundle',
  name varchar(200) NOT NULL,
  product_id uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (kind IN ('bundle', 'kit')),
  CHECK (status IN ('draft', 'ready', 'published', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_bundles_tenant ON catalog.product_bundles (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_bundles_id_tenant ON catalog.product_bundles (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_bundles_key ON catalog.product_bundles (tenant_id, product_id, "key") WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.product_bundle_components (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  bundle_version_id uuid NOT NULL,
  component_number integer NOT NULL,
  component_variant_version_id uuid NOT NULL,
  maximum_quantity numeric(24,8),
  minimum_quantity numeric(24,8),
  optional boolean NOT NULL DEFAULT false,
  price_allocation_weight numeric(18,8) NOT NULL DEFAULT 0,
  quantity numeric(24,8) NOT NULL,
  unit_code varchar(32),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_bundle_components_tenant ON catalog.product_bundle_components (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_bundle_components_id_tenant ON catalog.product_bundle_components (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_bundle_components_number ON catalog.product_bundle_components (tenant_id, bundle_version_id, component_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.product_bundle_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  bundle_id uuid NOT NULL,
  checksum char(64) NOT NULL,
  commercial_policy jsonb NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  pricing_behavior varchar(32) NOT NULL,
  published_at timestamptz,
  row_version bigint NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'draft',
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (pricing_behavior IN ('component_sum', 'bundle_price', 'allocated')),
  CHECK (status IN ('draft', 'ready', 'published', 'superseded', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_product_bundle_versions_tenant ON catalog.product_bundle_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_bundle_versions_id_tenant ON catalog.product_bundle_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_product_bundle_versions_number ON catalog.product_bundle_versions (tenant_id, bundle_id, version_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS catalog.sellable_selection_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  product_version_id uuid NOT NULL,
  variant_version_id uuid NOT NULL,
  channel_id uuid NOT NULL,
  currency_code char(3) NOT NULL,
  currency_exponent integer NOT NULL CHECK (currency_exponent BETWEEN 0 AND 4),
  tax_category_ref varchar(200) NOT NULL,
  inventory_item_binding_ref uuid NOT NULL,
  inventory_uom_ref uuid NOT NULL,
  inventory_node_ref uuid NOT NULL,
  owner_evidence_ref uuid NOT NULL,
  owner_evidence_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('active','retired')),
  valid_from timestamptz NOT NULL,
  valid_until timestamptz,
  CONSTRAINT uq_catalog_sellable_selection_bindings_channel_id_currency_code_product_version_id_tenant_id_variant_version_id UNIQUE (tenant_id, product_version_id, variant_version_id, channel_id, currency_code),
  CHECK(valid_until IS NULL OR valid_until>valid_from),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_catalog_sellable_selection_bindings_lookup ON catalog.sellable_selection_bindings (tenant_id, variant_version_id, channel_id, currency_code, status);
CREATE INDEX IF NOT EXISTS idx_catalog_sellable_selection_bindings_valid_from ON catalog.sellable_selection_bindings (tenant_id, valid_from, id);
CREATE INDEX IF NOT EXISTS idx_catalog_sellable_selection_bindings_valid_until ON catalog.sellable_selection_bindings (tenant_id, valid_until, id);
CREATE INDEX IF NOT EXISTS idx_catalog_sellable_selection_bindings_created ON catalog.sellable_selection_bindings (created_at, id);
CREATE INDEX IF NOT EXISTS idx_catalog_sellable_selection_bindings_updated ON catalog.sellable_selection_bindings (updated_at, id);

CREATE TABLE IF NOT EXISTS catalog.retention_rule_manifests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL CHECK (module_name ~ '^[a-z][a-z0-9_]{0,62}$'),
  manifest_version text NOT NULL CHECK (manifest_version = 'base.retention.manifest/v1'),
  manifest_digest char(64) NOT NULL CHECK (manifest_digest ~ '^[0-9a-f]{64}$'),
  manifest_json jsonb NOT NULL CHECK (jsonb_typeof(manifest_json) = 'object'),
  execution_enabled boolean NOT NULL DEFAULT false CHECK (execution_enabled = false),
  CONSTRAINT uq_catalog_retention_rule_manifests_legacy_key UNIQUE (tenant_id, module_name, manifest_digest),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_manifests_tenant ON catalog.retention_rule_manifests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_manifests_created_at ON catalog.retention_rule_manifests (created_at);

CREATE TABLE IF NOT EXISTS catalog.retention_event_contract_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  selector_key text NOT NULL CHECK (selector_key ~ '^[a-z][a-z0-9_]{0,62}$'),
  selector_digest char(64) NOT NULL CHECK (selector_digest ~ '^[0-9a-f]{64}$'),
  table_name text NOT NULL CHECK (table_name IN('event_outbox','event_inbox')),
  event_type text NOT NULL CHECK (event_type ~ '^[a-z][a-z0-9_.-]{0,126}$'),
  event_version integer NOT NULL CHECK (event_version>0),
  retention_class text NOT NULL CHECK (retention_class ~ '^[a-z][a-z0-9_]{0,62}$'),
  CONSTRAINT uq_catalog_retention_event_contract_rules_event_type_event_version_manifest_digest_module_name_table_name_tenant_id UNIQUE (tenant_id, module_name, manifest_digest, table_name, event_type, event_version),
  CONSTRAINT uq_catalog_retention_event_contract_rules_legacy_key UNIQUE (tenant_id, module_name, manifest_digest, selector_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant_contract ON catalog.retention_event_contract_rules (tenant_id, table_name, event_type, event_version, selector_key);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant_manifest ON catalog.retention_event_contract_rules (tenant_id, module_name, manifest_digest);
CREATE INDEX IF NOT EXISTS idx_retention_rules_tenant ON catalog.retention_event_contract_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_rules_created_at ON catalog.retention_event_contract_rules (created_at);

CREATE TABLE IF NOT EXISTS catalog.retention_legal_holds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  evidence_id text NOT NULL,
  mode text NOT NULL CHECK (mode='RETAIN_WHOLE_BATCH'),
  active boolean NOT NULL DEFAULT true CHECK (active=true),
  CONSTRAINT uq_catalog_retention_legal_holds_legacy_key UNIQUE (tenant_id, module_name, manifest_digest, evidence_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_holds_tenant_manifest ON catalog.retention_legal_holds (tenant_id, module_name, manifest_digest, created_at);
CREATE INDEX IF NOT EXISTS idx_retention_holds_tenant ON catalog.retention_legal_holds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_retention_holds_created_at ON catalog.retention_legal_holds (created_at);

CREATE TABLE IF NOT EXISTS catalog.retention_dry_run_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  plan_id text NOT NULL,
  module_name text NOT NULL,
  manifest_digest char(64) NOT NULL,
  command_digest char(64) NOT NULL CHECK (command_digest ~ '^[0-9a-f]{64}$'),
  cutoff timestamptz NOT NULL,
  legal_hold_mode text NOT NULL CHECK (legal_hold_mode IN('NONE','RETAIN_WHOLE_BATCH')),
  legal_hold_evidence_id text NOT NULL DEFAULT '',
  selector_counts_json jsonb NOT NULL CHECK (jsonb_typeof(selector_counts_json)='array'),
  total_matching_rows bigint NOT NULL CHECK (total_matching_rows>=0),
  status text NOT NULL CHECK (status='DRY_RUN_ONLY_DESTRUCTIVE_EXECUTION_DISABLED'),
  execution_enabled boolean NOT NULL DEFAULT false CHECK (execution_enabled=false),
  receipt_digest char(64) NOT NULL CHECK (receipt_digest ~ '^[0-9a-f]{64}$'),
  planned_at timestamptz NOT NULL,
  CONSTRAINT uq_catalog_retention_dry_run_receipts_receipt_digest_tenant_id UNIQUE (tenant_id, receipt_digest),
  CONSTRAINT uq_catalog_retention_dry_run_receipts_legacy_key UNIQUE (tenant_id, plan_id),
  CHECK((legal_hold_mode='NONE' AND legal_hold_evidence_id='') OR (legal_hold_mode='RETAIN_WHOLE_BATCH' AND legal_hold_evidence_id<>'')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_retention_receipts_tenant_manifest ON catalog.retention_dry_run_receipts (tenant_id, module_name, manifest_digest, planned_at, plan_id);
CREATE INDEX IF NOT EXISTS idx_retention_receipts_tenant ON catalog.retention_dry_run_receipts (tenant_id);

CREATE TABLE IF NOT EXISTS catalog.partner_package_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  capabilities jsonb NOT NULL DEFAULT '[]',
  display_name varchar(200) NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_until timestamptz,
  limit_ceilings jsonb NOT NULL DEFAULT '{}',
  marketing jsonb NOT NULL DEFAULT '{}',
  module_keys jsonb NOT NULL DEFAULT '[]',
  package_key varchar(120) NOT NULL,
  package_ref varchar(160) NOT NULL,
  package_version_ref varchar(160) NOT NULL,
  published_at timestamptz NOT NULL,
  site_template_ref varchar(160) NOT NULL,
  snapshot_digest char(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'published',
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  module_entities jsonb NOT NULL DEFAULT '[]',
  roles jsonb NOT NULL DEFAULT '[]',
  CHECK (status IN ('published', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_catalog_partner_package_versions_tenant ON catalog.partner_package_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_partner_package_version_ref ON catalog.partner_package_versions (tenant_id, package_version_ref) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_catalog_partner_package_versions_id_tenant ON catalog.partner_package_versions (id, tenant_id);
