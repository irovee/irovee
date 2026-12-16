-- Pilot OSS DDL for site: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS site;

CREATE TABLE IF NOT EXISTS site.sites (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  contact_settings jsonb NOT NULL DEFAULT '{}',
  domain varchar(255),
  handle varchar(120) NOT NULL,
  name varchar(200) NOT NULL,
  published_at timestamptz,
  published_version varchar(80),
  seo_defaults jsonb NOT NULL DEFAULT '{}',
  status varchar(40) NOT NULL DEFAULT 'draft',
  supported_modules jsonb NOT NULL DEFAULT '[]',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  source_module varchar(80),
  source_resource_id varchar(64),
  template_detached_at timestamptz,
  template_digest varchar(64),
  template_key varchar(120),
  template_synced_digest varchar(64),
  template_synced_version varchar(40),
  template_version varchar(40),
  CHECK (status IN ('draft', 'published', 'unpublished', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_sites_created_at ON site.sites (created_at);
CREATE INDEX IF NOT EXISTS idx_site_sites_deleted_at ON site.sites (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_sites_published_at ON site.sites (published_at);
CREATE INDEX IF NOT EXISTS idx_site_sites_published_version ON site.sites (published_version);
CREATE INDEX IF NOT EXISTS idx_site_sites_status ON site.sites (status);
CREATE INDEX IF NOT EXISTS idx_site_sites_tenant ON site.sites (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_sites_tenant_id ON site.sites (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_sites_updated_at ON site.sites (updated_at);
  -- folded unique index uniq_site_sites_domain into constraint uq_site_sites_domain
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_sites_domain') THEN ALTER TABLE site.sites ADD CONSTRAINT uq_site_sites_domain UNIQUE (domain); END IF; END $$;
  -- folded unique index uniq_site_sites_tenant_handle into constraint uq_site_sites_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_sites_handle') THEN ALTER TABLE site.sites ADD CONSTRAINT uq_site_sites_handle UNIQUE (handle); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_sites_tenant_id ON site.sites (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_sites_source_module ON site.sites (source_module);
CREATE INDEX IF NOT EXISTS idx_site_sites_source_resource_id ON site.sites (source_resource_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_sites_source ON site.sites (source_module, source_resource_id) WHERE NULLIF(source_module, '') IS NOT NULL AND NULLIF(source_resource_id, '') IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_site_sites_template_key ON site.sites (template_key);
CREATE INDEX IF NOT EXISTS idx_site_sites_template_digest ON site.sites (template_digest);
CREATE INDEX IF NOT EXISTS idx_site_sites_template_detached_at ON site.sites (template_detached_at);

CREATE TABLE IF NOT EXISTS site.audit_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_id varchar(120),
  event_type varchar(120) NOT NULL,
  occurred_at timestamptz NOT NULL,
  payload jsonb NOT NULL DEFAULT '{}',
  request_id varchar(120),
  site_id varchar(36),
  theme_id varchar(36),
  theme_version_id varchar(36),
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_actor_id ON site.audit_events (actor_id);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_created_at ON site.audit_events (created_at);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_deleted_at ON site.audit_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_event_type ON site.audit_events (event_type);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_occurred_at ON site.audit_events (occurred_at);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_request_id ON site.audit_events (request_id);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_site_id ON site.audit_events (site_id);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_tenant ON site.audit_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_tenant_id ON site.audit_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_theme_id ON site.audit_events (theme_id);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_theme_version_id ON site.audit_events (theme_version_id);
CREATE INDEX IF NOT EXISTS idx_site_audit_events_updated_at ON site.audit_events (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_audit_events_tenant_id ON site.audit_events (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.pages (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  layout_mode varchar(80) NOT NULL DEFAULT 'default',
  publish_version varchar(80),
  published_at timestamptz,
  seo_metadata jsonb NOT NULL DEFAULT '{}',
  site_id varchar(36) NOT NULL,
  slug varchar(160) NOT NULL,
  stage varchar(40) NOT NULL DEFAULT 'draft',
  title varchar(200) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (stage IN ('draft', 'published', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_pages_created_at ON site.pages (created_at);
CREATE INDEX IF NOT EXISTS idx_site_pages_deleted_at ON site.pages (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_pages_publish_version ON site.pages (publish_version);
CREATE INDEX IF NOT EXISTS idx_site_pages_published_at ON site.pages (published_at);
CREATE INDEX IF NOT EXISTS idx_site_pages_site_id ON site.pages (site_id);
CREATE INDEX IF NOT EXISTS idx_site_pages_stage ON site.pages (stage);
CREATE INDEX IF NOT EXISTS idx_site_pages_tenant ON site.pages (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_pages_tenant_id ON site.pages (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_pages_updated_at ON site.pages (updated_at);
  -- folded unique index uniq_site_pages_site_slug_stage into constraint uq_site_pages_site_id_slug_stage
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_pages_site_id_slug_stage') THEN ALTER TABLE site.pages ADD CONSTRAINT uq_site_pages_site_id_slug_stage UNIQUE (site_id, slug, stage); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_pages_tenant_id ON site.pages (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.page_sections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  block_type varchar(120) NOT NULL,
  data_reference jsonb NOT NULL DEFAULT '{}',
  page_id varchar(36) NOT NULL,
  provider_key varchar(120),
  publish_version varchar(80),
  published_at timestamptz,
  settings jsonb NOT NULL DEFAULT '{}',
  site_id varchar(36) NOT NULL,
  sort_order integer NOT NULL DEFAULT 0,
  stage varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  custom_block_id varchar(36),
  theme_slot varchar(120),
  depth integer NOT NULL DEFAULT 0,
  parent_section_id varchar(36) NOT NULL DEFAULT '',
  layout jsonb NOT NULL DEFAULT '{}',
  CHECK (stage IN ('draft', 'published', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_block_type ON site.page_sections (block_type);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_created_at ON site.page_sections (created_at);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_deleted_at ON site.page_sections (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_page_id ON site.page_sections (page_id);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_provider_key ON site.page_sections (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_publish_version ON site.page_sections (publish_version);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_published_at ON site.page_sections (published_at);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_site_id ON site.page_sections (site_id);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_stage ON site.page_sections (stage);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_tenant ON site.page_sections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_tenant_id ON site.page_sections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_updated_at ON site.page_sections (updated_at);
  -- folded unique index uniq_site_page_sections_page_stage_order into constraint uq_site_page_sections_page_id_sort_order_stage
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_page_sections_page_id_sort_order_stage') THEN ALTER TABLE site.page_sections ADD CONSTRAINT uq_site_page_sections_page_id_sort_order_stage UNIQUE (page_id, sort_order, stage); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_page_sections_tenant_id ON site.page_sections (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_custom_block_id ON site.page_sections (custom_block_id);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_theme_slot ON site.page_sections (theme_slot);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_depth ON site.page_sections (depth);
CREATE INDEX IF NOT EXISTS idx_site_page_sections_parent_section_id ON site.page_sections (parent_section_id);
  -- folded unique index uniq_site_page_sections_tree_order into constraint uq_site_page_sections_page_id_parent_section_id_sort_order_stage
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_page_sections_page_id_parent_section_id_sort_order_stage') THEN ALTER TABLE site.page_sections ADD CONSTRAINT uq_site_page_sections_page_id_parent_section_id_sort_order_stage UNIQUE (page_id, parent_section_id, sort_order, stage); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.site_themes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  applied_at timestamptz,
  publish_version varchar(80),
  published_at timestamptz,
  site_id varchar(36) NOT NULL,
  stage varchar(40) NOT NULL DEFAULT 'draft',
  theme_id varchar(36) NOT NULL,
  theme_version_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (stage IN ('draft', 'published', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_applied_at ON site.site_themes (applied_at);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_created_at ON site.site_themes (created_at);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_deleted_at ON site.site_themes (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_publish_version ON site.site_themes (publish_version);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_published_at ON site.site_themes (published_at);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_site_id ON site.site_themes (site_id);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_stage ON site.site_themes (stage);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_tenant ON site.site_themes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_tenant_id ON site.site_themes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_theme_id ON site.site_themes (theme_id);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_theme_version_id ON site.site_themes (theme_version_id);
CREATE INDEX IF NOT EXISTS idx_site_site_themes_updated_at ON site.site_themes (updated_at);
  -- folded unique index uniq_site_site_themes_site_stage into constraint uq_site_site_themes_site_id_stage
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_site_themes_site_id_stage') THEN ALTER TABLE site.site_themes ADD CONSTRAINT uq_site_site_themes_site_id_stage UNIQUE (site_id, stage); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_site_themes_tenant_id ON site.site_themes (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.themes (
  id uuid PRIMARY KEY,
  category varchar(80),
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  metadata jsonb NOT NULL DEFAULT '{}',
  name varchar(200) NOT NULL,
  owner_tenant_id varchar(36),
  preview_assets jsonb NOT NULL DEFAULT '[]',
  price_cents bigint NOT NULL DEFAULT 0,
  pricing_model varchar(40) NOT NULL DEFAULT 'free',
  status varchar(40) NOT NULL DEFAULT 'draft',
  theme_key varchar(120) NOT NULL,
  visibility varchar(40) NOT NULL DEFAULT 'public',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (pricing_model IN ('free', 'paid', 'private')),
  CHECK (status IN ('draft', 'active', 'deprecated', 'archived')),
  CHECK (visibility IN ('public', 'private', 'tenant_private')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_themes_category ON site.themes (category);
CREATE INDEX IF NOT EXISTS idx_site_themes_created_at ON site.themes (created_at);
CREATE INDEX IF NOT EXISTS idx_site_themes_deleted_at ON site.themes (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_themes_owner_tenant_id ON site.themes (owner_tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_themes_pricing_model ON site.themes (pricing_model);
CREATE INDEX IF NOT EXISTS idx_site_themes_status ON site.themes (status);
CREATE INDEX IF NOT EXISTS idx_site_themes_updated_at ON site.themes (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_themes_visibility ON site.themes (visibility);
  -- folded unique index uniq_site_themes_theme_key into constraint uq_site_themes_theme_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_themes_theme_key') THEN ALTER TABLE site.themes ADD CONSTRAINT uq_site_themes_theme_key UNIQUE (theme_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.theme_compatibilities (
  id uuid PRIMARY KEY,
  block_type varchar(120) NOT NULL,
  data_contract jsonb NOT NULL DEFAULT '{}',
  min_runtime varchar(80),
  module_key varchar(80) NOT NULL,
  provider_key varchar(120),
  status varchar(40) NOT NULL DEFAULT 'active',
  theme_version_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (status IN ('active', 'deprecated', 'archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_theme_compatibilities_block_type ON site.theme_compatibilities (block_type);
CREATE INDEX IF NOT EXISTS idx_site_theme_compatibilities_created_at ON site.theme_compatibilities (created_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_compatibilities_deleted_at ON site.theme_compatibilities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_compatibilities_module_key ON site.theme_compatibilities (module_key);
CREATE INDEX IF NOT EXISTS idx_site_theme_compatibilities_provider_key ON site.theme_compatibilities (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_theme_compatibilities_status ON site.theme_compatibilities (status);
CREATE INDEX IF NOT EXISTS idx_site_theme_compatibilities_theme_version_id ON site.theme_compatibilities (theme_version_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_compatibilities_updated_at ON site.theme_compatibilities (updated_at);
  -- folded unique index uniq_site_theme_compat_module_block into constraint uq_site_theme_compatibilities_block_type_module_key_theme_version_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_theme_compatibilities_block_type_module_key_theme_version_id') THEN ALTER TABLE site.theme_compatibilities ADD CONSTRAINT uq_site_theme_compatibilities_block_type_module_key_theme_version_id UNIQUE (block_type, module_key, theme_version_id); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.theme_licenses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  expires_at timestamptz,
  license_type varchar(40) NOT NULL DEFAULT 'tenant',
  metadata jsonb NOT NULL DEFAULT '{}',
  payment_reference_id varchar(120),
  revoked_at timestamptz,
  starts_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'active',
  theme_id varchar(36) NOT NULL,
  theme_version_id varchar(36),
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (license_type IN ('tenant', 'private_assignment', 'platform_grant')),
  CHECK (status IN ('active', 'pending_payment', 'expired', 'revoked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_created_at ON site.theme_licenses (created_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_deleted_at ON site.theme_licenses (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_expires_at ON site.theme_licenses (expires_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_license_type ON site.theme_licenses (license_type);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_payment_reference_id ON site.theme_licenses (payment_reference_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_revoked_at ON site.theme_licenses (revoked_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_starts_at ON site.theme_licenses (starts_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_status ON site.theme_licenses (status);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_tenant ON site.theme_licenses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_tenant_id ON site.theme_licenses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_theme_id ON site.theme_licenses (theme_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_theme_version_id ON site.theme_licenses (theme_version_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_licenses_updated_at ON site.theme_licenses (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_theme_licenses_tenant_id ON site.theme_licenses (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.theme_purchase_references (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  amount_cents bigint NOT NULL,
  currency_code varchar(8) NOT NULL,
  last_event_at timestamptz,
  payment_module_ref varchar(160) NOT NULL,
  payment_status varchar(40) NOT NULL DEFAULT 'pending',
  projection_payload jsonb NOT NULL DEFAULT '{}',
  provider_reference varchar(160),
  theme_id varchar(36) NOT NULL,
  theme_license_id varchar(36),
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (payment_status IN ('pending', 'authorized', 'captured', 'failed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_created_at ON site.theme_purchase_references (created_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_deleted_at ON site.theme_purchase_references (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_last_event_at ON site.theme_purchase_references (last_event_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_payment_status ON site.theme_purchase_references (payment_status);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_provider_reference ON site.theme_purchase_references (provider_reference);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_tenant ON site.theme_purchase_references (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_tenant_id ON site.theme_purchase_references (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_theme_id ON site.theme_purchase_references (theme_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_theme_license_id ON site.theme_purchase_references (theme_license_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_purchase_references_updated_at ON site.theme_purchase_references (updated_at);
  -- folded unique index uniq_site_theme_purchase_references_payment_module_ref into constraint uq_site_theme_purchase_references_payment_module_ref
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_theme_purchase_references_payment_module_ref') THEN ALTER TABLE site.theme_purchase_references ADD CONSTRAINT uq_site_theme_purchase_references_payment_module_ref UNIQUE (payment_module_ref); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_theme_purchase_references_tenant_id ON site.theme_purchase_references (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.theme_settings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  last_previewed_at timestamptz,
  publish_version varchar(80),
  published_at timestamptz,
  setting_key varchar(120) NOT NULL,
  setting_value jsonb NOT NULL DEFAULT '{}',
  site_id varchar(36) NOT NULL,
  site_theme_id varchar(36),
  stage varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (stage IN ('draft', 'published', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_created_at ON site.theme_settings (created_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_deleted_at ON site.theme_settings (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_last_previewed_at ON site.theme_settings (last_previewed_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_publish_version ON site.theme_settings (publish_version);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_published_at ON site.theme_settings (published_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_site_id ON site.theme_settings (site_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_site_theme_id ON site.theme_settings (site_theme_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_stage ON site.theme_settings (stage);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_tenant ON site.theme_settings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_tenant_id ON site.theme_settings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_settings_updated_at ON site.theme_settings (updated_at);
  -- folded unique index uniq_site_theme_settings_site_stage_key into constraint uq_site_theme_settings_setting_key_site_id_stage
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_theme_settings_setting_key_site_id_stage') THEN ALTER TABLE site.theme_settings ADD CONSTRAINT uq_site_theme_settings_setting_key_site_id_stage UNIQUE (setting_key, site_id, stage); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_theme_settings_tenant_id ON site.theme_settings (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.theme_versions (
  id uuid PRIMARY KEY,
  compatible_modules jsonb NOT NULL DEFAULT '{}',
  default_tokens jsonb NOT NULL DEFAULT '{}',
  owner_tenant_id varchar(36),
  package_ref varchar(255) NOT NULL,
  preview_assets jsonb NOT NULL DEFAULT '{}',
  published_at timestamptz,
  runtime_version varchar(80) NOT NULL,
  section_templates jsonb NOT NULL DEFAULT '{}',
  status varchar(40) NOT NULL DEFAULT 'draft',
  theme_id varchar(36) NOT NULL,
  token_schema jsonb NOT NULL DEFAULT '{}',
  version_label varchar(80) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  package_manifest jsonb NOT NULL DEFAULT '{}',
  preview_fixture jsonb NOT NULL DEFAULT '{}',
  preview_available boolean NOT NULL DEFAULT false,
  supported_routes jsonb NOT NULL DEFAULT '{}',
  CHECK (status IN ('draft', 'published', 'archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_theme_versions_created_at ON site.theme_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_versions_deleted_at ON site.theme_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_versions_owner_tenant_id ON site.theme_versions (owner_tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_versions_published_at ON site.theme_versions (published_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_versions_status ON site.theme_versions (status);
CREATE INDEX IF NOT EXISTS idx_site_theme_versions_theme_id ON site.theme_versions (theme_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_versions_updated_at ON site.theme_versions (updated_at);
  -- folded unique index uniq_site_theme_versions_theme_version into constraint uq_site_theme_versions_theme_id_version_label
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_theme_versions_theme_id_version_label') THEN ALTER TABLE site.theme_versions ADD CONSTRAINT uq_site_theme_versions_theme_id_version_label UNIQUE (theme_id, version_label); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_site_theme_versions_preview_available ON site.theme_versions (preview_available);

CREATE TABLE IF NOT EXISTS site.block_pack_licenses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  block_pack_key varchar(160) NOT NULL,
  license_status varchar(40) NOT NULL DEFAULT 'active',
  payment_reference_id varchar(120),
  pricing_model varchar(40) NOT NULL DEFAULT 'free',
  provider_key varchar(120) NOT NULL,
  revoked_at timestamptz,
  valid_from timestamptz,
  valid_until timestamptz,
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (license_status IN ('active', 'expired', 'revoked', 'pending_payment')),
  CHECK (pricing_model IN ('free', 'paid', 'private', 'included')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_block_pack_key ON site.block_pack_licenses (block_pack_key);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_created_at ON site.block_pack_licenses (created_at);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_deleted_at ON site.block_pack_licenses (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_license_status ON site.block_pack_licenses (license_status);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_payment_reference_id ON site.block_pack_licenses (payment_reference_id);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_pricing_model ON site.block_pack_licenses (pricing_model);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_provider_key ON site.block_pack_licenses (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_revoked_at ON site.block_pack_licenses (revoked_at);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_tenant ON site.block_pack_licenses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_tenant_id ON site.block_pack_licenses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_updated_at ON site.block_pack_licenses (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_valid_from ON site.block_pack_licenses (valid_from);
CREATE INDEX IF NOT EXISTS idx_site_block_pack_licenses_valid_until ON site.block_pack_licenses (valid_until);
  -- folded unique index uniq_site_block_pack_license_pack into constraint uq_site_block_pack_licenses_block_pack_key_provider_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_block_pack_licenses_block_pack_key_provider_key') THEN ALTER TABLE site.block_pack_licenses ADD CONSTRAINT uq_site_block_pack_licenses_block_pack_key_provider_key UNIQUE (block_pack_key, provider_key); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_block_pack_licenses_tenant_id ON site.block_pack_licenses (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.block_audit_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_id varchar(120),
  block_pack_key varchar(160),
  block_type varchar(120),
  event_type varchar(120) NOT NULL,
  occurred_at timestamptz NOT NULL,
  payload jsonb NOT NULL DEFAULT '{}',
  provider_key varchar(120),
  request_id varchar(120),
  site_id varchar(36),
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_actor_id ON site.block_audit_events (actor_id);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_block_pack_key ON site.block_audit_events (block_pack_key);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_block_type ON site.block_audit_events (block_type);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_created_at ON site.block_audit_events (created_at);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_deleted_at ON site.block_audit_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_event_type ON site.block_audit_events (event_type);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_occurred_at ON site.block_audit_events (occurred_at);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_provider_key ON site.block_audit_events (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_request_id ON site.block_audit_events (request_id);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_site_id ON site.block_audit_events (site_id);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_tenant ON site.block_audit_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_tenant_id ON site.block_audit_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_block_audit_events_updated_at ON site.block_audit_events (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_block_audit_events_tenant_id ON site.block_audit_events (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.block_config_schemas (
  id uuid PRIMARY KEY,
  forbidden_patterns jsonb NOT NULL DEFAULT '[]',
  provider_key varchar(120) NOT NULL,
  schema_body jsonb NOT NULL DEFAULT '{}',
  schema_format varchar(40) NOT NULL DEFAULT 'json_schema',
  schema_key varchar(160) NOT NULL,
  schema_version varchar(80) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (schema_format IN ('json_schema')),
  CHECK (status IN ('draft', 'active', 'deprecated', 'disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_block_config_schemas_created_at ON site.block_config_schemas (created_at);
CREATE INDEX IF NOT EXISTS idx_site_block_config_schemas_deleted_at ON site.block_config_schemas (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_block_config_schemas_provider_key ON site.block_config_schemas (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_block_config_schemas_schema_format ON site.block_config_schemas (schema_format);
CREATE INDEX IF NOT EXISTS idx_site_block_config_schemas_schema_version ON site.block_config_schemas (schema_version);
CREATE INDEX IF NOT EXISTS idx_site_block_config_schemas_status ON site.block_config_schemas (status);
CREATE INDEX IF NOT EXISTS idx_site_block_config_schemas_updated_at ON site.block_config_schemas (updated_at);
  -- folded unique index uniq_site_block_config_schemas_schema_key into constraint uq_site_block_config_schemas_schema_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_block_config_schemas_schema_key') THEN ALTER TABLE site.block_config_schemas ADD CONSTRAINT uq_site_block_config_schemas_schema_key UNIQUE (schema_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.block_definitions (
  id uuid PRIMARY KEY,
  block_type varchar(120) NOT NULL,
  category varchar(80) NOT NULL,
  compatible_modules jsonb NOT NULL DEFAULT '[]',
  compatible_theme_slots jsonb NOT NULL DEFAULT '[]',
  config_schema_ref varchar(160) NOT NULL,
  data_resolver_key varchar(160) NOT NULL,
  description text,
  display_name varchar(200) NOT NULL,
  pricing_model varchar(40) NOT NULL DEFAULT 'free',
  provider_key varchar(120) NOT NULL,
  renderer_contract_ref varchar(160) NOT NULL,
  required_permissions jsonb NOT NULL DEFAULT '[]',
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (pricing_model IN ('free', 'paid', 'private', 'included')),
  CHECK (status IN ('draft', 'active', 'deprecated', 'disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_block_type ON site.block_definitions (block_type);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_category ON site.block_definitions (category);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_config_schema_ref ON site.block_definitions (config_schema_ref);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_created_at ON site.block_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_data_resolver_key ON site.block_definitions (data_resolver_key);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_deleted_at ON site.block_definitions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_pricing_model ON site.block_definitions (pricing_model);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_provider_key ON site.block_definitions (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_renderer_contract_ref ON site.block_definitions (renderer_contract_ref);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_status ON site.block_definitions (status);
CREATE INDEX IF NOT EXISTS idx_site_block_definitions_updated_at ON site.block_definitions (updated_at);
  -- folded unique index uniq_site_block_defs_provider_type into constraint uq_site_block_definitions_block_type_provider_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_block_definitions_block_type_provider_key') THEN ALTER TABLE site.block_definitions ADD CONSTRAINT uq_site_block_definitions_block_type_provider_key UNIQUE (block_type, provider_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.block_providers (
  id uuid PRIMARY KEY,
  display_name varchar(200) NOT NULL,
  manifest_ref varchar(160),
  module_key varchar(80) NOT NULL,
  owner_type varchar(40) NOT NULL DEFAULT 'platform_module',
  provider_key varchar(120) NOT NULL,
  required_permissions jsonb NOT NULL DEFAULT '[]',
  review_notes text,
  status varchar(40) NOT NULL DEFAULT 'draft',
  supported_runtime_versions jsonb NOT NULL DEFAULT '[]',
  trust_level varchar(40) NOT NULL DEFAULT 'internal',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (owner_type IN ('platform_module', 'tenant_private', 'third_party_vendor')),
  CHECK (status IN ('draft', 'review', 'active', 'suspended', 'deprecated')),
  CHECK (trust_level IN ('internal', 'approved_partner', 'sandboxed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_block_providers_created_at ON site.block_providers (created_at);
CREATE INDEX IF NOT EXISTS idx_site_block_providers_deleted_at ON site.block_providers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_block_providers_manifest_ref ON site.block_providers (manifest_ref);
CREATE INDEX IF NOT EXISTS idx_site_block_providers_module_key ON site.block_providers (module_key);
CREATE INDEX IF NOT EXISTS idx_site_block_providers_owner_type ON site.block_providers (owner_type);
CREATE INDEX IF NOT EXISTS idx_site_block_providers_status ON site.block_providers (status);
CREATE INDEX IF NOT EXISTS idx_site_block_providers_trust_level ON site.block_providers (trust_level);
CREATE INDEX IF NOT EXISTS idx_site_block_providers_updated_at ON site.block_providers (updated_at);
  -- folded unique index uniq_site_block_providers_provider_key into constraint uq_site_block_providers_provider_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_block_providers_provider_key') THEN ALTER TABLE site.block_providers ADD CONSTRAINT uq_site_block_providers_provider_key UNIQUE (provider_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.block_renderer_contracts (
  id uuid PRIMARY KEY,
  component_ref varchar(255) NOT NULL,
  contract_key varchar(160) NOT NULL,
  provider_key varchar(120) NOT NULL,
  renderer_mode varchar(60) NOT NULL DEFAULT 'site_runtime_component',
  runtime_version varchar(80) NOT NULL,
  security_profile jsonb NOT NULL DEFAULT '{}',
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (renderer_mode IN ('site_runtime_component', 'module_runtime_component', 'server_rendered_fragment')),
  CHECK (status IN ('draft', 'active', 'deprecated', 'disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_block_renderer_contracts_created_at ON site.block_renderer_contracts (created_at);
CREATE INDEX IF NOT EXISTS idx_site_block_renderer_contracts_deleted_at ON site.block_renderer_contracts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_block_renderer_contracts_provider_key ON site.block_renderer_contracts (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_block_renderer_contracts_renderer_mode ON site.block_renderer_contracts (renderer_mode);
CREATE INDEX IF NOT EXISTS idx_site_block_renderer_contracts_runtime_version ON site.block_renderer_contracts (runtime_version);
CREATE INDEX IF NOT EXISTS idx_site_block_renderer_contracts_status ON site.block_renderer_contracts (status);
CREATE INDEX IF NOT EXISTS idx_site_block_renderer_contracts_updated_at ON site.block_renderer_contracts (updated_at);
  -- folded unique index uniq_site_block_renderer_contracts_contract_key into constraint uq_site_block_renderer_contracts_contract_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_block_renderer_contracts_contract_key') THEN ALTER TABLE site.block_renderer_contracts ADD CONSTRAINT uq_site_block_renderer_contracts_contract_key UNIQUE (contract_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.extension_manifests (
  id uuid PRIMARY KEY,
  block_definitions jsonb NOT NULL DEFAULT '[]',
  compatible_theme_slots jsonb NOT NULL DEFAULT '[]',
  config_schemas jsonb NOT NULL DEFAULT '[]',
  data_resolvers jsonb NOT NULL DEFAULT '[]',
  manifest_key varchar(160) NOT NULL,
  manifest_version varchar(80) NOT NULL,
  module_key varchar(80) NOT NULL,
  permissions jsonb NOT NULL DEFAULT '[]',
  provider_key varchar(120) NOT NULL,
  renderer_contracts jsonb NOT NULL DEFAULT '[]',
  review_status varchar(40) NOT NULL DEFAULT 'draft',
  runtime_version varchar(80) NOT NULL,
  security_declarations jsonb NOT NULL DEFAULT '{}',
  vendor_id varchar(120),
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  capability_manifest jsonb NOT NULL DEFAULT '{}',
  manifest_checksum varchar(64) NOT NULL,
  provenance varchar(40) NOT NULL DEFAULT 'module_submission',
  CHECK (provenance IN ('module_submission', 'platform_builtin', 'manual_import')),
  CHECK (review_status IN ('draft', 'review', 'approved', 'rejected', 'suspended')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_created_at ON site.extension_manifests (created_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_deleted_at ON site.extension_manifests (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_manifest_version ON site.extension_manifests (manifest_version);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_module_key ON site.extension_manifests (module_key);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_provider_key ON site.extension_manifests (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_review_status ON site.extension_manifests (review_status);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_runtime_version ON site.extension_manifests (runtime_version);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_updated_at ON site.extension_manifests (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_vendor_id ON site.extension_manifests (vendor_id);
  -- folded unique index uniq_site_extension_manifests_manifest_key into constraint uq_site_extension_manifests_manifest_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_extension_manifests_manifest_key') THEN ALTER TABLE site.extension_manifests ADD CONSTRAINT uq_site_extension_manifests_manifest_key UNIQUE (manifest_key); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_manifest_checksum ON site.extension_manifests (manifest_checksum);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_manifest_key ON site.extension_manifests (manifest_key);
CREATE INDEX IF NOT EXISTS idx_site_extension_manifests_provenance ON site.extension_manifests (provenance);
  -- folded unique index uniq_site_extension_manifest_version into constraint uq_site_extension_manifests_manifest_key_manifest_version
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_extension_manifests_manifest_key_manifest_version') THEN ALTER TABLE site.extension_manifests ADD CONSTRAINT uq_site_extension_manifests_manifest_key_manifest_version UNIQUE (manifest_key, manifest_version); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.tenant_provider_enablements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  block_pack_key varchar(160) NOT NULL,
  disabled_at timestamptz,
  enabled_at timestamptz,
  enabled_by varchar(120),
  license_id varchar(36),
  provider_key varchar(120) NOT NULL,
  site_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'enabled',
  deleted_at timestamptz,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (status IN ('enabled', 'disabled', 'suspended', 'revoked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_block_pack_key ON site.tenant_provider_enablements (block_pack_key);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_created_at ON site.tenant_provider_enablements (created_at);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_deleted_at ON site.tenant_provider_enablements (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_disabled_at ON site.tenant_provider_enablements (disabled_at);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_enabled_at ON site.tenant_provider_enablements (enabled_at);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_enabled_by ON site.tenant_provider_enablements (enabled_by);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_license_id ON site.tenant_provider_enablements (license_id);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_provider_key ON site.tenant_provider_enablements (provider_key);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_site_id ON site.tenant_provider_enablements (site_id);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_status ON site.tenant_provider_enablements (status);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_tenant ON site.tenant_provider_enablements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_tenant_id ON site.tenant_provider_enablements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_tenant_provider_enablements_updated_at ON site.tenant_provider_enablements (updated_at);
  -- folded unique index uniq_site_provider_enablement_site_pack into constraint uq_site_tenant_provider_enablements_block_pack_key_site_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_tenant_provider_enablements_block_pack_key_site_id') THEN ALTER TABLE site.tenant_provider_enablements ADD CONSTRAINT uq_site_tenant_provider_enablements_block_pack_key_site_id UNIQUE (block_pack_key, site_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_tenant_provider_enablements_tenant_id ON site.tenant_provider_enablements (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.code_files (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content text,
  kind varchar(40) NOT NULL,
  path varchar(255) NOT NULL,
  revision integer NOT NULL DEFAULT 1,
  site_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (kind IN ('layout', 'template', 'section', 'snippet', 'config', 'stylesheet', 'script', 'css', 'javascript')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_code_files_created_at ON site.code_files (created_at);
CREATE INDEX IF NOT EXISTS idx_site_code_files_deleted_at ON site.code_files (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_code_files_kind ON site.code_files (kind);
CREATE INDEX IF NOT EXISTS idx_site_code_files_site_id ON site.code_files (site_id);
CREATE INDEX IF NOT EXISTS idx_site_code_files_tenant ON site.code_files (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_code_files_tenant_id ON site.code_files (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_code_files_updated_at ON site.code_files (updated_at);
  -- folded unique index uniq_site_code_files_site_path into constraint uq_site_code_files_path_site_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_code_files_path_site_id') THEN ALTER TABLE site.code_files ADD CONSTRAINT uq_site_code_files_path_site_id UNIQUE (path, site_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_code_files_tenant_id ON site.code_files (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.drafts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  revision integer NOT NULL DEFAULT 1,
  site_id varchar(36) NOT NULL,
  snapshot jsonb NOT NULL DEFAULT '{}',
  status varchar(40) NOT NULL DEFAULT 'draft',
  validation_report jsonb NOT NULL DEFAULT '{}',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  deleted_at timestamptz,
  CHECK (status IN ('draft', 'valid', 'invalid')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_drafts_created_at ON site.drafts (created_at);
CREATE INDEX IF NOT EXISTS idx_site_drafts_deleted_at ON site.drafts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_drafts_status ON site.drafts (status);
CREATE INDEX IF NOT EXISTS idx_site_drafts_tenant ON site.drafts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_drafts_tenant_id ON site.drafts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_drafts_updated_at ON site.drafts (updated_at);
  -- folded unique index uniq_site_drafts_site_id into constraint uq_site_drafts_site_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_drafts_site_id') THEN ALTER TABLE site.drafts ADD CONSTRAINT uq_site_drafts_site_id UNIQUE (site_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_drafts_tenant_id ON site.drafts (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_hash varchar(64) NOT NULL,
  label varchar(160),
  notes text,
  published_at timestamptz NOT NULL,
  site_id varchar(36) NOT NULL,
  snapshot jsonb NOT NULL DEFAULT '{}',
  source_version_id varchar(36),
  version_number integer NOT NULL,
  deleted_at timestamptz,
  checksum varchar(64) NOT NULL,
  status varchar(40) NOT NULL,
  snapshot_kind varchar(40) NOT NULL DEFAULT 'published',
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (snapshot_kind IN ('published', 'recovery')),
  CHECK (status IN ('published', 'recovery', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_versions_content_hash ON site.versions (content_hash);
CREATE INDEX IF NOT EXISTS idx_site_versions_created_at ON site.versions (created_at);
CREATE INDEX IF NOT EXISTS idx_site_versions_deleted_at ON site.versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_versions_published_at ON site.versions (published_at);
CREATE INDEX IF NOT EXISTS idx_site_versions_site_id ON site.versions (site_id);
CREATE INDEX IF NOT EXISTS idx_site_versions_source_version_id ON site.versions (source_version_id);
CREATE INDEX IF NOT EXISTS idx_site_versions_tenant ON site.versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_versions_tenant_id ON site.versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_versions_updated_at ON site.versions (updated_at);
  -- folded unique index uniq_site_versions_site_number into constraint uq_site_versions_site_id_version_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_versions_site_id_version_number') THEN ALTER TABLE site.versions ADD CONSTRAINT uq_site_versions_site_id_version_number UNIQUE (site_id, version_number); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_versions_tenant_id ON site.versions (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_versions_checksum ON site.versions (checksum);
CREATE INDEX IF NOT EXISTS idx_site_versions_status ON site.versions (status);
CREATE INDEX IF NOT EXISTS idx_site_versions_snapshot_kind ON site.versions (snapshot_kind);

CREATE TABLE IF NOT EXISTS site.theme_template_files (
  id uuid PRIMARY KEY,
  content_hash varchar(64) NOT NULL,
  kind varchar(40) NOT NULL,
  path varchar(500) NOT NULL,
  theme_version_id varchar(36) NOT NULL,
  deleted_at timestamptz,
  media_type varchar(160) NOT NULL,
  owner_tenant_id varchar(36),
  size_bytes bigint NOT NULL,
  storage_key varchar(700) NOT NULL,
  content text,
  CHECK (kind IN ('manifest', 'layout', 'template', 'section', 'snippet', 'config', 'locale', 'css', 'javascript', 'style', 'schema', 'asset', 'font')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_theme_template_files_content_hash ON site.theme_template_files (content_hash);
CREATE INDEX IF NOT EXISTS idx_site_theme_template_files_created_at ON site.theme_template_files (created_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_template_files_deleted_at ON site.theme_template_files (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_theme_template_files_kind ON site.theme_template_files (kind);
CREATE INDEX IF NOT EXISTS idx_site_theme_template_files_theme_version_id ON site.theme_template_files (theme_version_id);
CREATE INDEX IF NOT EXISTS idx_site_theme_template_files_updated_at ON site.theme_template_files (updated_at);
  -- folded unique index uniq_site_theme_files_version_path into constraint uq_site_theme_template_files_path_theme_version_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_theme_template_files_path_theme_version_id') THEN ALTER TABLE site.theme_template_files ADD CONSTRAINT uq_site_theme_template_files_path_theme_version_id UNIQUE (path, theme_version_id); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_site_theme_template_files_owner_tenant_id ON site.theme_template_files (owner_tenant_id);
  -- folded unique index uniq_site_theme_template_files_storage_key into constraint uq_site_theme_template_files_storage_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_theme_template_files_storage_key') THEN ALTER TABLE site.theme_template_files ADD CONSTRAINT uq_site_theme_template_files_storage_key UNIQUE (storage_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.extension_installations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  configuration jsonb NOT NULL DEFAULT '{}',
  consented_hosts jsonb NOT NULL DEFAULT '[]',
  consented_permissions jsonb NOT NULL DEFAULT '[]',
  installed_at timestamptz,
  last_error text,
  listing_id varchar(36) NOT NULL,
  previous_release_id varchar(36),
  purge_after timestamptz,
  release_id varchar(36) NOT NULL,
  site_id varchar(36),
  status varchar(30) NOT NULL DEFAULT 'installing',
  target_scope varchar(20) NOT NULL DEFAULT 'app',
  uninstalled_at timestamptz,
  update_policy varchar(30) NOT NULL DEFAULT 'auto_patch',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('installing', 'enabled', 'disabled', 'upgrading', 'uninstalling', 'uninstalled', 'failed', 'purge_scheduled', 'purged')),
  CHECK (target_scope IN ('app', 'site')),
  CHECK (update_policy IN ('manual', 'auto_patch', 'auto_compatible')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_created_at ON site.extension_installations (created_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_deleted_at ON site.extension_installations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_installed_at ON site.extension_installations (installed_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_listing_id ON site.extension_installations (listing_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_previous_release_id ON site.extension_installations (previous_release_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_purge_after ON site.extension_installations (purge_after);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_release_id ON site.extension_installations (release_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_site_id ON site.extension_installations (site_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_status ON site.extension_installations (status);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_target_scope ON site.extension_installations (target_scope);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_tenant ON site.extension_installations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_tenant_id ON site.extension_installations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_uninstalled_at ON site.extension_installations (uninstalled_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_update_policy ON site.extension_installations (update_policy);
CREATE INDEX IF NOT EXISTS idx_site_extension_installations_updated_at ON site.extension_installations (updated_at);
  -- folded unique index uniq_site_extension_install_target into constraint uq_site_extension_installations_listing_id_site_id_target_scope
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_extension_installations_listing_id_site_id_target_scope') THEN ALTER TABLE site.extension_installations ADD CONSTRAINT uq_site_extension_installations_listing_id_site_id_target_scope UNIQUE (listing_id, site_id, target_scope); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_extension_installations_tenant_id ON site.extension_installations (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.extension_invocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action_key varchar(180) NOT NULL,
  duration_ms bigint NOT NULL DEFAULT 0,
  error_code varchar(120),
  error_message varchar(1000),
  installation_id varchar(36) NOT NULL,
  request_id varchar(80) NOT NULL,
  runtime_kind varchar(30) NOT NULL,
  status varchar(30) NOT NULL DEFAULT 'queued',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (runtime_kind IN ('declarative', 'wasm', 'external', 'hybrid')),
  CHECK (status IN ('queued', 'running', 'completed', 'failed', 'timed_out', 'rejected')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_action_key ON site.extension_invocations (action_key);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_created_at ON site.extension_invocations (created_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_deleted_at ON site.extension_invocations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_error_code ON site.extension_invocations (error_code);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_installation_id ON site.extension_invocations (installation_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_request_id ON site.extension_invocations (request_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_runtime_kind ON site.extension_invocations (runtime_kind);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_status ON site.extension_invocations (status);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_tenant ON site.extension_invocations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_tenant_id ON site.extension_invocations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_invocations_updated_at ON site.extension_invocations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_extension_invocations_tenant_id ON site.extension_invocations (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.extension_listings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  category varchar(100),
  description text,
  display_name varchar(180) NOT NULL,
  extension_key varchar(160) NOT NULL,
  icon_ref varchar(500),
  latest_published_version varchar(80),
  publisher_id varchar(36) NOT NULL,
  status varchar(30) NOT NULL DEFAULT 'draft',
  summary varchar(600),
  visibility varchar(30) NOT NULL DEFAULT 'private',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'suspended', 'deprecated')),
  CHECK (visibility IN ('private', 'unlisted', 'public')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_category ON site.extension_listings (category);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_created_at ON site.extension_listings (created_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_deleted_at ON site.extension_listings (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_display_name ON site.extension_listings (display_name);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_extension_key ON site.extension_listings (extension_key);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_latest_published_version ON site.extension_listings (latest_published_version);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_publisher_id ON site.extension_listings (publisher_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_status ON site.extension_listings (status);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_tenant ON site.extension_listings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_tenant_id ON site.extension_listings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_updated_at ON site.extension_listings (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_listings_visibility ON site.extension_listings (visibility);
  -- folded unique index uniq_site_extension_listing_key into constraint uq_site_extension_listings_extension_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_extension_listings_extension_key') THEN ALTER TABLE site.extension_listings ADD CONSTRAINT uq_site_extension_listings_extension_key UNIQUE (extension_key); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_extension_listings_tenant_id ON site.extension_listings (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.extension_publishers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  contact_email varchar(320) NOT NULL,
  display_name varchar(160) NOT NULL,
  metadata jsonb NOT NULL DEFAULT '{}',
  signing_key_id varchar(160),
  verification_status varchar(40) NOT NULL DEFAULT 'unverified',
  website_url varchar(500),
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (verification_status IN ('unverified', 'pending', 'verified', 'suspended')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_extension_publishers_contact_email ON site.extension_publishers (contact_email);
CREATE INDEX IF NOT EXISTS idx_site_extension_publishers_created_at ON site.extension_publishers (created_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_publishers_deleted_at ON site.extension_publishers (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_publishers_signing_key_id ON site.extension_publishers (signing_key_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_publishers_tenant ON site.extension_publishers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_publishers_tenant_id ON site.extension_publishers (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_publishers_updated_at ON site.extension_publishers (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_publishers_verification_status ON site.extension_publishers (verification_status);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_extension_publishers_tenant_id ON site.extension_publishers (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.extension_releases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approval_request_id varchar(36),
  listing_id varchar(36) NOT NULL,
  manifest jsonb NOT NULL DEFAULT '{}',
  package_ref varchar(700) NOT NULL,
  package_sha256 varchar(64) NOT NULL,
  published_at timestamptz,
  release_status varchar(30) NOT NULL DEFAULT 'uploaded',
  review_status varchar(30) NOT NULL DEFAULT 'draft',
  runtime_kind varchar(30) NOT NULL DEFAULT 'declarative',
  scan_status varchar(30) NOT NULL DEFAULT 'pending',
  security_report jsonb NOT NULL DEFAULT '{}',
  version varchar(80) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (release_status IN ('uploaded', 'scanning', 'review', 'published', 'rejected', 'suspended', 'deprecated', 'withdrawn')),
  CHECK (review_status IN ('draft', 'review', 'approved', 'rejected', 'suspended')),
  CHECK (runtime_kind IN ('declarative', 'wasm', 'external', 'hybrid')),
  CHECK (scan_status IN ('pending', 'running', 'passed', 'failed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_approval_request_id ON site.extension_releases (approval_request_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_created_at ON site.extension_releases (created_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_deleted_at ON site.extension_releases (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_listing_id ON site.extension_releases (listing_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_package_sha256 ON site.extension_releases (package_sha256);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_published_at ON site.extension_releases (published_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_release_status ON site.extension_releases (release_status);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_review_status ON site.extension_releases (review_status);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_runtime_kind ON site.extension_releases (runtime_kind);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_scan_status ON site.extension_releases (scan_status);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_tenant ON site.extension_releases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_tenant_id ON site.extension_releases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_updated_at ON site.extension_releases (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_extension_releases_version ON site.extension_releases (version);
  -- folded unique index uniq_site_extension_release_version into constraint uq_site_extension_releases_listing_id_version
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_extension_releases_listing_id_version') THEN ALTER TABLE site.extension_releases ADD CONSTRAINT uq_site_extension_releases_listing_id_version UNIQUE (listing_id, version); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_extension_releases_tenant_id ON site.extension_releases (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.mobile_apps (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  android_package varchar(255),
  app_key varchar(80) NOT NULL,
  app_model varchar(40) NOT NULL DEFAULT 'shared',
  branding jsonb NOT NULL DEFAULT '{}',
  bundle_id varchar(255),
  display_name varchar(160) NOT NULL,
  enabled_targets jsonb NOT NULL DEFAULT '{}',
  site_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  tenant_resolution varchar(40) NOT NULL DEFAULT 'login',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  project_id uuid,
  CHECK (app_model IN ('shared', 'white_label')),
  CHECK (status IN ('draft', 'active', 'archived')),
  CHECK (tenant_resolution IN ('login', 'domain', 'pinned')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_android_package ON site.mobile_apps (android_package);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_app_model ON site.mobile_apps (app_model);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_bundle_id ON site.mobile_apps (bundle_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_created_at ON site.mobile_apps (created_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_deleted_at ON site.mobile_apps (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_site_id ON site.mobile_apps (site_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_status ON site.mobile_apps (status);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_tenant ON site.mobile_apps (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_tenant_id ON site.mobile_apps (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_apps_updated_at ON site.mobile_apps (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_mobile_apps_tenant_id ON site.mobile_apps (id, tenant_id);
  -- folded unique index uniq_site_mobile_apps_tenant_key into constraint uq_site_mobile_apps_app_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_mobile_apps_app_key') THEN ALTER TABLE site.mobile_apps ADD CONSTRAINT uq_site_mobile_apps_app_key UNIQUE (app_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.mobile_builds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  artifact_ref varchar(500),
  ci_run_ref varchar(500),
  completed_at timestamptz,
  error_message text,
  mobile_app_id varchar(36) NOT NULL,
  mobile_release_id varchar(36) NOT NULL,
  source_checksum varchar(64),
  status varchar(40) NOT NULL DEFAULT 'queued',
  target varchar(40) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  operation_type varchar(80) NOT NULL,
  expected_version bigint NOT NULL DEFAULT 0,
  row_version bigint NOT NULL DEFAULT 0,
  base_job_id uuid,
  base_job_run_id uuid,
  correlation_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  requested_at timestamptz NOT NULL,
  started_at timestamptz,
  failed_at timestamptz,
  cancelled_at timestamptz,
  cancellation_requested_at timestamptz,
  retry_of_operation_id uuid,
  error_code varchar(80),
  error_reference varchar(240),
  artifact_document_id uuid,
  artifact_object_reference varchar(512),
  artifact_sha256 varchar(64),
  artifact_size_bytes bigint,
  artifact_media_type varchar(160),
  artifact_source_version varchar(160),
  artifact_retention_status varchar(24),
  artifact_encryption_key_reference varchar(240),
  artifact_signing_key_reference varchar(240),
  CHECK (status IN ('queued', 'building', 'completed', 'failed', 'cancelled')),
  CHECK (target IN ('source', 'android', 'ios')),
  CHECK (artifact_retention_status IS NULL OR artifact_retention_status IN ('active', 'retained', 'expired', 'legal_hold', 'purged')),
  CHECK (artifact_size_bytes IS NULL OR artifact_size_bytes >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_completed_at ON site.mobile_builds (completed_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_created_at ON site.mobile_builds (created_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_deleted_at ON site.mobile_builds (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_mobile_app_id ON site.mobile_builds (mobile_app_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_mobile_release_id ON site.mobile_builds (mobile_release_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_source_checksum ON site.mobile_builds (source_checksum);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_status ON site.mobile_builds (status);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_target ON site.mobile_builds (target);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_tenant ON site.mobile_builds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_tenant_id ON site.mobile_builds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_updated_at ON site.mobile_builds (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_mobile_builds_tenant_id ON site.mobile_builds (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_mobile_builds_operation_idempotency ON site.mobile_builds (tenant_id, operation_type, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_base_job_id ON site.mobile_builds (base_job_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_base_job_run_id ON site.mobile_builds (base_job_run_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_builds_retry_of_operation_id ON site.mobile_builds (retry_of_operation_id);

CREATE TABLE IF NOT EXISTS site.mobile_drafts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  definition jsonb NOT NULL DEFAULT '{}',
  mobile_app_id varchar(36) NOT NULL,
  revision integer NOT NULL DEFAULT 1,
  status varchar(40) NOT NULL DEFAULT 'draft',
  validation_report jsonb NOT NULL DEFAULT '{}',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'valid', 'invalid')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_mobile_drafts_created_at ON site.mobile_drafts (created_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_drafts_deleted_at ON site.mobile_drafts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_drafts_status ON site.mobile_drafts (status);
CREATE INDEX IF NOT EXISTS idx_site_mobile_drafts_tenant ON site.mobile_drafts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_drafts_tenant_id ON site.mobile_drafts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_drafts_updated_at ON site.mobile_drafts (updated_at);
  -- folded unique index uniq_site_mobile_drafts_mobile_app_id into constraint uq_site_mobile_drafts_mobile_app_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_mobile_drafts_mobile_app_id') THEN ALTER TABLE site.mobile_drafts ADD CONSTRAINT uq_site_mobile_drafts_mobile_app_id UNIQUE (mobile_app_id); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_mobile_drafts_tenant_id ON site.mobile_drafts (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.mobile_releases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  manifest jsonb NOT NULL DEFAULT '{}',
  minimum_runtime varchar(40) NOT NULL,
  mobile_app_id varchar(36) NOT NULL,
  published_at timestamptz NOT NULL,
  release_number integer NOT NULL,
  schema_version varchar(80) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'published',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  checksum VARCHAR(64) NOT NULL,
  CHECK (status IN ('published', 'superseded', 'withdrawn')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_checksum ON site.mobile_releases (checksum);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_created_at ON site.mobile_releases (created_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_deleted_at ON site.mobile_releases (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_mobile_app_id ON site.mobile_releases (mobile_app_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_published_at ON site.mobile_releases (published_at);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_status ON site.mobile_releases (status);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_tenant ON site.mobile_releases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_tenant_id ON site.mobile_releases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_releases_updated_at ON site.mobile_releases (updated_at);
  -- folded unique index uniq_site_mobile_release_number into constraint uq_site_mobile_releases_release_number
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_mobile_releases_release_number') THEN ALTER TABLE site.mobile_releases ADD CONSTRAINT uq_site_mobile_releases_release_number UNIQUE (release_number); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_mobile_releases_tenant_id ON site.mobile_releases (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.capability_installations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  capability_key varchar(160) NOT NULL,
  capability_version varchar(80) NOT NULL,
  configuration jsonb NOT NULL DEFAULT '{}',
  exportable boolean NOT NULL DEFAULT false,
  route_prefix varchar(200),
  site_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'enabled',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('enabled', 'disabled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_capability_key ON site.capability_installations (capability_key);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_created_at ON site.capability_installations (created_at);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_deleted_at ON site.capability_installations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_exportable ON site.capability_installations (exportable);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_site_id ON site.capability_installations (site_id);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_status ON site.capability_installations (status);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_tenant ON site.capability_installations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_tenant_id ON site.capability_installations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_capability_installations_updated_at ON site.capability_installations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_capability_installations_tenant_id ON site.capability_installations (id, tenant_id);
  -- folded unique index uniq_site_capability_version into constraint uq_site_capability_installations_capability_key_capability_version_site_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_capability_installations_capability_key_capability_version_site_id') THEN ALTER TABLE site.capability_installations ADD CONSTRAINT uq_site_capability_installations_capability_key_capability_version_site_id UNIQUE (capability_key, capability_version, site_id); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.custom_blocks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  block_key varchar(120) NOT NULL,
  category varchar(80) NOT NULL DEFAULT 'custom',
  css text,
  default_settings jsonb NOT NULL DEFAULT '{}',
  display_name varchar(200) NOT NULL,
  html text,
  javascript text,
  settings_schema jsonb NOT NULL DEFAULT '{}',
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'disabled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_custom_blocks_category ON site.custom_blocks (category);
CREATE INDEX IF NOT EXISTS idx_site_custom_blocks_created_at ON site.custom_blocks (created_at);
CREATE INDEX IF NOT EXISTS idx_site_custom_blocks_deleted_at ON site.custom_blocks (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_custom_blocks_status ON site.custom_blocks (status);
CREATE INDEX IF NOT EXISTS idx_site_custom_blocks_tenant ON site.custom_blocks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_custom_blocks_tenant_id ON site.custom_blocks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_custom_blocks_updated_at ON site.custom_blocks (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_custom_blocks_tenant_id ON site.custom_blocks (id, tenant_id);
  -- folded unique index uniq_site_custom_blocks_tenant_key into constraint uq_site_custom_blocks_block_key
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_custom_blocks_block_key') THEN ALTER TABLE site.custom_blocks ADD CONSTRAINT uq_site_custom_blocks_block_key UNIQUE (block_key); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.export_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  artifact_ref varchar(500),
  completed_at timestamptz,
  download_url varchar(1000),
  error_message text,
  site_id varchar(36) NOT NULL,
  site_version_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'queued',
  validation_report jsonb NOT NULL DEFAULT '{}',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  operation_type varchar(80) NOT NULL,
  expected_version bigint NOT NULL DEFAULT 0,
  row_version bigint NOT NULL DEFAULT 0,
  base_job_id uuid,
  base_job_run_id uuid,
  correlation_id uuid NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  requested_at timestamptz NOT NULL,
  started_at timestamptz,
  failed_at timestamptz,
  cancelled_at timestamptz,
  cancellation_requested_at timestamptz,
  retry_of_operation_id uuid,
  error_code varchar(80),
  error_reference varchar(240),
  artifact_document_id uuid,
  artifact_object_reference varchar(512),
  artifact_sha256 varchar(64),
  artifact_size_bytes bigint,
  artifact_media_type varchar(160),
  artifact_source_version varchar(160),
  artifact_retention_status varchar(24),
  artifact_encryption_key_reference varchar(240),
  artifact_signing_key_reference varchar(240),
  CHECK (status IN ('queued', 'preflight', 'building', 'validating', 'completed', 'failed')),
  CHECK (status IN ('queued', 'preflight', 'building', 'validating', 'completed', 'failed', 'cancelled')),
  CHECK (artifact_retention_status IS NULL OR artifact_retention_status IN ('active', 'retained', 'expired', 'legal_hold', 'purged')),
  CHECK (artifact_size_bytes IS NULL OR artifact_size_bytes >= 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_completed_at ON site.export_jobs (completed_at);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_created_at ON site.export_jobs (created_at);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_deleted_at ON site.export_jobs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_site_id ON site.export_jobs (site_id);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_site_version_id ON site.export_jobs (site_version_id);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_status ON site.export_jobs (status);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_tenant ON site.export_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_tenant_id ON site.export_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_updated_at ON site.export_jobs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_export_jobs_tenant_id ON site.export_jobs (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_export_jobs_operation_idempotency ON site.export_jobs (tenant_id, operation_type, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_base_job_id ON site.export_jobs (base_job_id);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_base_job_run_id ON site.export_jobs (base_job_run_id);
CREATE INDEX IF NOT EXISTS idx_site_export_jobs_retry_of_operation_id ON site.export_jobs (retry_of_operation_id);

CREATE TABLE IF NOT EXISTS site.export_job_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  export_job_id varchar(36) NOT NULL,
  from_status varchar(40),
  to_status varchar(40) NOT NULL,
  actor_id uuid,
  reason_code varchar(80) NOT NULL,
  correlation_id uuid NOT NULL,
  base_job_run_id uuid,
  occurred_at timestamptz NOT NULL,
  details_json jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(details_json) = 'object'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_export_job_history_tenant_job ON site.export_job_history (tenant_id, export_job_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_site_export_job_history_job ON site.export_job_history (export_job_id, tenant_id, occurred_at, id);

CREATE TABLE IF NOT EXISTS site.mobile_build_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  mobile_build_id varchar(36) NOT NULL,
  from_status varchar(40),
  to_status varchar(40) NOT NULL,
  actor_id uuid,
  reason_code varchar(80) NOT NULL,
  correlation_id uuid NOT NULL,
  base_job_run_id uuid,
  occurred_at timestamptz NOT NULL,
  details_json jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(details_json) = 'object'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_mobile_build_history_tenant_build ON site.mobile_build_history (tenant_id, mobile_build_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_site_mobile_build_history_build ON site.mobile_build_history (mobile_build_id, tenant_id, occurred_at, id);

CREATE TABLE IF NOT EXISTS site.app_environments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  site_id varchar(36) NOT NULL,
  environment_key varchar(40) NOT NULL,
  name varchar(120) NOT NULL,
  class varchar(24) NOT NULL,
  position integer NOT NULL,
  predecessor_id varchar(36),
  state varchar(24) NOT NULL DEFAULT 'active',
  policy_json jsonb NOT NULL DEFAULT '{"approval_required":false}'::jsonb,
  active_deployment_id varchar(36),
  expires_at timestamptz,
  expiry_lease_owner varchar(160),
  expiry_lease_until timestamptz,
  expiry_attempts integer NOT NULL DEFAULT 0,
  expiry_error_code varchar(120),
  expired_at timestamptz,
  CONSTRAINT uq_site_app_environment_key UNIQUE (tenant_id, site_id, environment_key),
  CHECK (class IN ('development','test','acceptance','production','preview')),
  CHECK (state IN ('active','expired','archived')),
  CHECK (position > 0),
  CHECK ((class = 'preview' AND expires_at IS NOT NULL AND predecessor_id IS NOT NULL) OR (class <> 'preview' AND expires_at IS NULL)),
  CHECK (state IN ('active','expiring','expired','archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_site_app_environment_position ON site.app_environments (tenant_id, site_id, position) WHERE class <> 'preview' AND state = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS uq_site_app_environment_production ON site.app_environments (tenant_id, site_id) WHERE class = 'production' AND state = 'active';
CREATE INDEX IF NOT EXISTS idx_site_app_environment_expiry ON site.app_environments (expires_at) WHERE class = 'preview' AND state = 'active';
CREATE INDEX IF NOT EXISTS idx_site_app_environments_site ON site.app_environments (site_id);
CREATE INDEX IF NOT EXISTS idx_site_app_environments_predecessor ON site.app_environments (predecessor_id);
CREATE INDEX IF NOT EXISTS idx_site_app_environments_created ON site.app_environments (created_at);
CREATE INDEX IF NOT EXISTS idx_site_app_environments_updated ON site.app_environments (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_app_environment_expiry_claim ON site.app_environments (state, expires_at, expiry_lease_until) WHERE class='preview' AND state IN ('active','expiring');

CREATE TABLE IF NOT EXISTS site.app_environment_deployments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  site_id varchar(36) NOT NULL,
  environment_id varchar(36) NOT NULL,
  bundle_digest varchar(64) NOT NULL,
  site_version_id varchar(36) NOT NULL,
  previous_deployment_id varchar(36),
  state varchar(24) NOT NULL,
  activated_by varchar(160) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  evidence_json jsonb NOT NULL,
  activated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uq_site_app_environment_deployment_idempotency UNIQUE (tenant_id, environment_id, idempotency_key),
  CHECK (state IN ('active','superseded','rolled_back','failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_site_app_environment_active_deployment ON site.app_environment_deployments (tenant_id, environment_id) WHERE state = 'active';
CREATE INDEX IF NOT EXISTS idx_site_app_environment_deployment_digest ON site.app_environment_deployments (tenant_id, bundle_digest);
CREATE INDEX IF NOT EXISTS idx_site_app_environment_deployments_site ON site.app_environment_deployments (site_id);
CREATE INDEX IF NOT EXISTS idx_site_app_environment_deployments_environment ON site.app_environment_deployments (environment_id);
CREATE INDEX IF NOT EXISTS idx_site_app_environment_deployments_version ON site.app_environment_deployments (site_version_id);
CREATE INDEX IF NOT EXISTS idx_site_app_environment_deployments_previous ON site.app_environment_deployments (previous_deployment_id);
CREATE INDEX IF NOT EXISTS idx_site_app_environment_deployments_created ON site.app_environment_deployments (created_at);
CREATE INDEX IF NOT EXISTS idx_site_app_environment_deployments_activated ON site.app_environment_deployments (activated_at);

CREATE TABLE IF NOT EXISTS site.app_surface_deployments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  site_id varchar(36) NOT NULL,
  environment_id varchar(36) NOT NULL,
  deployment_id varchar(36) NOT NULL,
  surface_key varchar(32) NOT NULL,
  artifact_digest char(64) NOT NULL,
  api_contract_digest char(64) NOT NULL,
  state varchar(24) NOT NULL,
  endpoint_url varchar(500) NOT NULL DEFAULT '',
  error_code varchar(120) NOT NULL DEFAULT '',
  activated_at timestamptz,
  CONSTRAINT uq_site_app_surface_deployment UNIQUE (tenant_id, deployment_id, surface_key),
  CHECK (surface_key IN ('backend', 'customer_web', 'admin_web', 'customer_mobile')),
  CHECK (state IN ('pending', 'active', 'failed', 'superseded')),
  CHECK (artifact_digest ~ '^[0-9a-f]{64}$'),
  CHECK (api_contract_digest ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_site_app_surface_active ON site.app_surface_deployments (tenant_id, environment_id, surface_key) WHERE state = 'active';
CREATE INDEX IF NOT EXISTS idx_site_app_surface_deployments_site_id ON site.app_surface_deployments (site_id);
CREATE INDEX IF NOT EXISTS idx_site_app_surface_deployments_environment_id ON site.app_surface_deployments (environment_id);
CREATE INDEX IF NOT EXISTS idx_site_app_surface_deployments_deployment_id ON site.app_surface_deployments (deployment_id);
CREATE INDEX IF NOT EXISTS idx_site_app_surface_deployments_created_at ON site.app_surface_deployments (created_at);
CREATE INDEX IF NOT EXISTS idx_site_app_surface_deployments_updated_at ON site.app_surface_deployments (updated_at);

CREATE TABLE IF NOT EXISTS site.app_identity_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  site_id varchar(36) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('pending','ready','failed')),
  failure_code varchar(160) NOT NULL DEFAULT '',
  issuer varchar(500) NOT NULL DEFAULT '',
  discovery_url varchar(500) NOT NULL DEFAULT '',
  audience varchar(255) NOT NULL DEFAULT '',
  api_client_id varchar(255) NOT NULL DEFAULT '',
  customer_web_client_id varchar(255) NOT NULL DEFAULT '',
  admin_web_client_id varchar(255) NOT NULL DEFAULT '',
  mobile_client_id varchar(255) NOT NULL DEFAULT '',
  configuration_digest char(64) NOT NULL DEFAULT '',
  evidence jsonb NOT NULL DEFAULT '{}',
  CONSTRAINT uq_site_app_identity_bindings_legacy_key UNIQUE (tenant_id, site_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_app_identity_bindings_tenant_id ON site.app_identity_bindings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_app_identity_bindings_site_id ON site.app_identity_bindings (site_id);
CREATE INDEX IF NOT EXISTS idx_site_app_identity_bindings_updated_at ON site.app_identity_bindings (updated_at);

CREATE TABLE IF NOT EXISTS site.partner_leads (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  captured_at timestamptz NOT NULL,
  command_digest varchar(64) NOT NULL,
  email varchar(320) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  message varchar(2000),
  name varchar(200) NOT NULL,
  partner_ref varchar(160) NOT NULL,
  phone varchar(40),
  product_key varchar(40) NOT NULL,
  site_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (product_key IN ('school', 'real_estate')),
  CHECK (product_key IN ('school', 'realestate')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_partner_leads_site_id_tenant_id ON site.partner_leads (site_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_partner_leads_tenant ON site.partner_leads (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_partner_lead_idempotency ON site.partner_leads (tenant_id, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS site.partner_compensations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  compensated_at timestamptz NOT NULL,
  evidence jsonb NOT NULL DEFAULT '{}',
  idempotency_key varchar(160) NOT NULL,
  operation_id uuid NOT NULL,
  reason varchar(500) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_partner_compensations_operation_id_tenant_id ON site.partner_compensations (operation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_partner_compensations_tenant ON site.partner_compensations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_partner_compensation ON site.partner_compensations (tenant_id, operation_id, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS site.partner_domain_allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  hostname varchar(253) NOT NULL,
  operation_id uuid NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'planned',
  surface_key varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (state IN ('planned', 'verifying', 'active', 'archived')),
  CHECK (surface_key IN ('api', 'customer_web', 'admin_web')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_partner_domain_allocations_operation_id_tenant_id ON site.partner_domain_allocations (operation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_partner_domain_allocations_tenant ON site.partner_domain_allocations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_partner_domain_allocations_id_tenant ON site.partner_domain_allocations (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_active_partner_hostname
  ON site.partner_domain_allocations (lower(hostname))
  WHERE state='active' AND deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS site.partner_provisioning_operations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  brand_snapshot jsonb NOT NULL DEFAULT '{}',
  customer_name varchar(200) NOT NULL,
  customer_slug varchar(160) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  partner_ref varchar(160) NOT NULL,
  product_key varchar(40) NOT NULL,
  request_digest varchar(64) NOT NULL,
  requested_domain varchar(253),
  site_id uuid,
  status varchar(32) NOT NULL DEFAULT 'planned',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (product_key IN ('school', 'real_estate')),
  CHECK (status IN ('planned', 'active', 'archive_pending', 'archived', 'failed')),
  CHECK (product_key IN ('school', 'real_estate', 'erp', 'shopping', 'site', 'pebbleauth')),
  CHECK (product_key IN ('school', 'realestate', 'erp', 'shopping', 'site', 'pebbleauth')),
  CHECK (product_key IN ('school', 'realestate', 'erp', 'shopping', 'site', 'pebbleauth', 'algotrade')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_partner_provisioning_operations_tenant ON site.partner_provisioning_operations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_partner_provisioning_operations_id_tenant ON site.partner_provisioning_operations (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_partner_provisioning_key ON site.partner_provisioning_operations (tenant_id, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS site.partner_surfaces (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  operation_id uuid NOT NULL,
  state varchar(24) NOT NULL DEFAULT 'planned',
  surface_key varchar(32) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (state IN ('planned', 'building', 'deployed', 'archived')),
  CHECK (surface_key IN ('backend', 'customer_web', 'admin_web', 'customer_mobile')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_partner_surfaces_operation_id_tenant_id ON site.partner_surfaces (operation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_partner_surfaces_tenant ON site.partner_surfaces (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_partner_surface ON site.partner_surfaces (tenant_id, operation_id, surface_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS site.active_presentations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  presentation_version_id uuid NOT NULL,
  site_id uuid NOT NULL,
  version bigint NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_active_presentations_presentation_version_id_tenant_id ON site.active_presentations (presentation_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_active_presentations_site_id_tenant_id ON site.active_presentations (site_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_active_presentations_tenant ON site.active_presentations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_active_presentation ON site.active_presentations (tenant_id, site_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS site.presentation_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  auth_receipt_digest varchar(64) NOT NULL,
  billing_evidence_ref varchar(200) NOT NULL,
  brand_snapshot_id uuid NOT NULL,
  command_id uuid NOT NULL,
  domain_allocation_ids jsonb NOT NULL DEFAULT '[]',
  partner_ref varchar(160) NOT NULL,
  site_id uuid NOT NULL,
  version bigint NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_presentation_versions_brand_snapshot_id_tenant_id ON site.presentation_versions (brand_snapshot_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_presentation_versions_site_id_tenant_id ON site.presentation_versions (site_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_presentation_versions_tenant ON site.presentation_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_presentation_version ON site.presentation_versions (tenant_id, site_id, version) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_presentation_versions_id_tenant ON site.presentation_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_presentation_command_tenant ON site.presentation_versions (tenant_id, command_id);
  -- folded unique index uniq_site_presentation_command into constraint uq_site_presentation_versions_command_id
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_site_presentation_versions_command_id') THEN ALTER TABLE site.presentation_versions ADD CONSTRAINT uq_site_presentation_versions_command_id UNIQUE (command_id); END IF; END $$;

CREATE TABLE IF NOT EXISTS site.public_brand_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  digest varchar(64) NOT NULL,
  partner_ref varchar(160) NOT NULL,
  public_brand jsonb NOT NULL,
  revision bigint NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_public_brand_snapshots_tenant ON site.public_brand_snapshots (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_public_brand_revision ON site.public_brand_snapshots (tenant_id, partner_ref, revision) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_public_brand_snapshots_id_tenant ON site.public_brand_snapshots (id, tenant_id);

CREATE TABLE IF NOT EXISTS site.domain_registrations (
  id uuid PRIMARY KEY,
  tenant_id varchar(36) NOT NULL,
  owner_kind varchar(32) NOT NULL,
  owner_id varchar(36) NOT NULL,
  hostname varchar(255) NOT NULL,
  verification_status varchar(24) NOT NULL DEFAULT 'pending',
  lifecycle_status varchar(24) NOT NULL DEFAULT 'reserved',
  verified_at timestamptz,
  released_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (owner_kind IN ('site_domain', 'auth_tenant_domain')),
  CHECK (verification_status IN ('pending', 'verified', 'failed')),
  CHECK (lifecycle_status IN ('reserved', 'released')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_domain_registrations_hostname_reserved ON site.domain_registrations (hostname) WHERE lifecycle_status = 'reserved';
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_domain_registrations_owner_reserved ON site.domain_registrations (owner_kind, owner_id) WHERE lifecycle_status = 'reserved';
CREATE INDEX IF NOT EXISTS idx_site_domain_registrations_tenant_owner ON site.domain_registrations (tenant_id, owner_kind, owner_id);
CREATE INDEX IF NOT EXISTS idx_site_domain_registrations_created_at ON site.domain_registrations (created_at);
CREATE INDEX IF NOT EXISTS idx_site_domain_registrations_updated_at ON site.domain_registrations (updated_at);

CREATE TABLE IF NOT EXISTS site.domain_certificates (
  id uuid PRIMARY KEY,
  registration_id varchar(36) NOT NULL,
  source varchar(16) NOT NULL,
  status varchar(24) NOT NULL,
  certificate_envelope text NOT NULL,
  issuer varchar(255) NOT NULL,
  serial_fingerprint varchar(160) NOT NULL,
  valid_from timestamptz NOT NULL,
  valid_to timestamptz NOT NULL,
  failure_code varchar(120),
  failure_message varchar(1000),
  activated_at timestamptz,
  superseded_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  certificate_key_id uuid,
  CHECK (source IN ('acme', 'manual')),
  CHECK (status IN ('pending', 'active', 'renewing', 'failed', 'revoked', 'superseded')),
  CHECK (valid_to > valid_from),
  CHECK (certificate_key_id IS NULL OR substring(certificate_key_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_domain_certificates_active_registration ON site.domain_certificates (registration_id) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_site_domain_certificates_registration_valid_to ON site.domain_certificates (registration_id, valid_to);
CREATE INDEX IF NOT EXISTS idx_site_domain_certificates_created_at ON site.domain_certificates (created_at);
CREATE INDEX IF NOT EXISTS idx_site_domain_certificates_updated_at ON site.domain_certificates (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_domain_certificates_key_id ON site.domain_certificates (certificate_key_id, id);

CREATE TABLE IF NOT EXISTS site.acme_cache_entries (
  id uuid PRIMARY KEY,
  cache_key varchar(512),
  envelope text NOT NULL,
  created_by varchar(64) NOT NULL DEFAULT 'site-acme',
  updated_by varchar(64) NOT NULL DEFAULT 'site-acme',
  CONSTRAINT uq_site_acme_cache_entries_legacy_key UNIQUE (cache_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_acme_cache_entries_updated_at ON site.acme_cache_entries (updated_at);
CREATE INDEX IF NOT EXISTS idx_site_acme_cache_entries_created_at ON site.acme_cache_entries (created_at);

CREATE TABLE IF NOT EXISTS site.acme_issuance_leases (
  id uuid PRIMARY KEY,
  hostname varchar(255),
  worker_id varchar(128) NOT NULL,
  lease_until timestamptz NOT NULL,
  CONSTRAINT uq_site_acme_issuance_leases_legacy_key UNIQUE (hostname),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_acme_issuance_leases_until ON site.acme_issuance_leases (lease_until);
CREATE INDEX IF NOT EXISTS idx_site_acme_issuance_leases_created_at ON site.acme_issuance_leases (created_at);
CREATE INDEX IF NOT EXISTS idx_site_acme_issuance_leases_updated_at ON site.acme_issuance_leases (updated_at);

CREATE TABLE IF NOT EXISTS site.partner_hub_operations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  partner_ref varchar(160) NOT NULL,
  idempotency_key varchar(160) NOT NULL,
  request_digest varchar(64) NOT NULL,
  status varchar(24) NOT NULL CHECK (status IN ('running', 'completed', 'failed')),
  receipt jsonb NOT NULL DEFAULT '{}'::jsonb,
  failure_message varchar(1000) NOT NULL DEFAULT '',
  CONSTRAINT uq_site_partner_hub_operations_idempotency_key_partner_ref_tenant_id UNIQUE (tenant_id, partner_ref, idempotency_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_partner_hub_operations_status ON site.partner_hub_operations (status, updated_at);
CREATE INDEX IF NOT EXISTS idx_site_partner_hub_operations_tenant ON site.partner_hub_operations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_site_partner_hub_operations_created_at ON site.partner_hub_operations (created_at);
CREATE INDEX IF NOT EXISTS idx_site_partner_hub_operations_updated_at ON site.partner_hub_operations (updated_at);

CREATE TABLE IF NOT EXISTS site.partner_capability_installations (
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
CREATE INDEX IF NOT EXISTS idx_site_partner_capability_installations_tenant ON site.partner_capability_installations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_partner_capability_installation ON site.partner_capability_installations (tenant_id, idempotency_key) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS site.deep_link_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  association_document_ref varchar(255),
  channel_type varchar(64),
  deep_link_uri varchar(255),
  effective_from varchar(255),
  effective_to varchar(255),
  route_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_deep_link_bindings_tenant ON site.deep_link_bindings (tenant_id);

CREATE TABLE IF NOT EXISTS site.mobile_signing_profile_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  bundle_identifier varchar(255) NOT NULL,
  expires_at timestamptz,
  platform varchar(24) NOT NULL,
  profile_key varchar(120) NOT NULL,
  signing_secret_ref varchar(255) NOT NULL,
  site_id uuid NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  team_or_issuer_ref varchar(160) NOT NULL,
  valid_from timestamptz NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active', 'suspended', 'revoked')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_mobile_signing_profile_refs_tenant ON site.mobile_signing_profile_refs (tenant_id);

CREATE TABLE IF NOT EXISTS site.mobile_store_release_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  approved_at timestamptz,
  evidence_ref varchar(255),
  mobile_build_id uuid NOT NULL,
  platform varchar(40) NOT NULL,
  released_at timestamptz,
  store_app_ref varchar(255) NOT NULL,
  store_release_ref varchar(255),
  submission_status varchar(40) NOT NULL DEFAULT 'draft',
  submitted_at timestamptz,
  track varchar(40) NOT NULL,
  version_code varchar(80) NOT NULL,
  version_name varchar(80) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (submission_status IN ('draft', 'submitted', 'approved', 'rejected', 'released')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_mobile_store_release_refs_tenant ON site.mobile_store_release_refs (tenant_id);

CREATE TABLE IF NOT EXISTS site.projects (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_id uuid,
  description varchar(1000),
  handle varchar(120) NOT NULL,
  name varchar(200) NOT NULL,
  parent_domain varchar(253),
  status varchar(40) NOT NULL DEFAULT 'draft',
  template_detached_at timestamptz,
  template_digest varchar(64),
  template_key varchar(120),
  template_synced_digest varchar(64),
  template_synced_version varchar(40),
  template_version varchar(40),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  workspace_tenant_id uuid,
  CHECK (status IN ('draft', 'active', 'archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_site_projects_tenant ON site.projects (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_site_projects_handle ON site.projects (handle) WHERE deleted_at IS NULL;
