-- Pilot OSS DDL for translation: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS translation;

CREATE TABLE IF NOT EXISTS translation.translations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  context varchar(240),
  is_active boolean DEFAULT true,
  "key" varchar(320) NOT NULL,
  locale varchar(16) NOT NULL,
  lookup_id varchar(36),
  namespace varchar(160) NOT NULL,
  source varchar(120),
  value text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translations_created_at ON translation.translations (created_at);
CREATE INDEX IF NOT EXISTS idx_translations_deleted_at ON translation.translations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_translations_key ON translation.translations ("key");
CREATE INDEX IF NOT EXISTS idx_translations_locale ON translation.translations (locale);
CREATE INDEX IF NOT EXISTS idx_translations_lookup_id ON translation.translations (lookup_id);
CREATE INDEX IF NOT EXISTS idx_translations_namespace ON translation.translations (namespace);
CREATE INDEX IF NOT EXISTS idx_translations_tenant ON translation.translations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translations_tenant_id ON translation.translations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translations_updated_at ON translation.translations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_translations_tenant_id ON translation.translations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_translations_tenant_locale_namespace_key ON translation.translations (tenant_id, locale, namespace, "key") WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS translation.locale_settings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  enabled_locales jsonb NOT NULL DEFAULT '["en"]'::jsonb,
  default_locale varchar(16) NOT NULL DEFAULT 'en',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_locale_settings_legacy_key UNIQUE (tenant_id),
  CHECK (jsonb_typeof(enabled_locales) = 'array'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_locale_settings_tenant ON translation.locale_settings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_locale_settings_created ON translation.locale_settings (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_locale_settings_updated ON translation.locale_settings (updated_at, tenant_id);

CREATE TABLE IF NOT EXISTS translation.publications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  locale varchar(16) NOT NULL,
  revision bigint NOT NULL,
  messages jsonb NOT NULL,
  checksum varchar(64) NOT NULL,
  published_at timestamptz NOT NULL DEFAULT now(),
  published_by varchar(80) NOT NULL,
  CONSTRAINT uq_translation_publications_legacy_key UNIQUE (tenant_id, locale, revision),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_publications_latest ON translation.publications (tenant_id, locale, revision);

CREATE TABLE IF NOT EXISTS translation.platform_messages (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  locale varchar(40) NOT NULL,
  namespace varchar(160) NOT NULL,
  "key" varchar(320) NOT NULL,
  value text NOT NULL,
  is_active boolean NOT NULL DEFAULT true,
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_platform_messages_legacy_key UNIQUE (tenant_id, locale, namespace, "key"),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_platform_messages_tenant ON translation.platform_messages (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_platform_messages_locale ON translation.platform_messages (locale);
CREATE INDEX IF NOT EXISTS idx_translation_platform_messages_namespace ON translation.platform_messages (namespace);
CREATE INDEX IF NOT EXISTS idx_translation_platform_messages_tenant_locale_namespace_key ON translation.platform_messages (tenant_id, locale, namespace, "key");
CREATE INDEX IF NOT EXISTS idx_translation_platform_messages_created_at ON translation.platform_messages (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_platform_messages_updated_at ON translation.platform_messages (updated_at);

CREATE TABLE IF NOT EXISTS translation.locale_catalog (
  id uuid PRIMARY KEY,
  canonical_tag varchar(160) NOT NULL,
  language_id varchar(36),
  script_id varchar(36),
  region_id varchar(36),
  variants_json jsonb NOT NULL DEFAULT '[]'::jsonb,
  extensions_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  direction varchar(12) NOT NULL DEFAULT 'ltr',
  cldr_version varchar(40),
  plural_rule_id varchar(36),
  parent_locale_id varchar(36),
  active boolean NOT NULL DEFAULT true,
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_locale_catalog_canonical_tag UNIQUE (canonical_tag),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_locale_catalog_canonical ON translation.locale_catalog (canonical_tag);
CREATE INDEX IF NOT EXISTS idx_translation_locale_catalog_active ON translation.locale_catalog (active);
CREATE INDEX IF NOT EXISTS idx_translation_locale_catalog_created_at ON translation.locale_catalog (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_locale_catalog_parent_locale_id ON translation.locale_catalog (parent_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_locale_catalog_updated_at ON translation.locale_catalog (updated_at);

CREATE TABLE IF NOT EXISTS translation.locale_aliases (
  id uuid PRIMARY KEY,
  alias_tag varchar(160) NOT NULL,
  canonical_locale_id varchar(36) NOT NULL,
  alias_type varchar(32) NOT NULL DEFAULT 'deprecated',
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_locale_aliases_alias_tag UNIQUE (alias_tag),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_locale_aliases_tag ON translation.locale_aliases (alias_tag);
CREATE INDEX IF NOT EXISTS idx_translation_locale_aliases_canonical_locale_id ON translation.locale_aliases (canonical_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_locale_aliases_created_at ON translation.locale_aliases (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_locale_aliases_updated_at ON translation.locale_aliases (updated_at);

CREATE TABLE IF NOT EXISTS translation.fallback_policies (
  id uuid PRIMARY KEY,
  owner_tenant_id varchar(36) NOT NULL,
  "key" varchar(160) NOT NULL,
  name varchar(240) NOT NULL,
  fallback_mode varchar(40) NOT NULL DEFAULT 'strict',
  fail_on_cycle boolean NOT NULL DEFAULT true,
  current_version_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_fallback_policies_key_owner_tenant_id UNIQUE (owner_tenant_id, "key"),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_policies_created_at ON translation.fallback_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_policies_current_version_id ON translation.fallback_policies (current_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_policies_updated_at ON translation.fallback_policies (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_policies_owner_tenant_id ON translation.fallback_policies (owner_tenant_id);

CREATE TABLE IF NOT EXISTS translation.fallback_policy_versions (
  id uuid PRIMARY KEY,
  policy_id varchar(36) NOT NULL,
  version bigint NOT NULL,
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  published_at timestamptz,
  published_by varchar(80),
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_fallback_policy_versions_policy_id_version UNIQUE (policy_id, version),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_policy_versions_created_at ON translation.fallback_policy_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_policy_versions_policy_id ON translation.fallback_policy_versions (policy_id);

CREATE TABLE IF NOT EXISTS translation.fallback_edges (
  id uuid PRIMARY KEY,
  policy_version_id varchar(36) NOT NULL,
  from_locale_id varchar(36) NOT NULL,
  to_locale_id varchar(36) NOT NULL,
  priority integer NOT NULL DEFAULT 0,
  condition_scope_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_fallback_edges_from_locale_id_policy_version_id_priority_to_locale_id UNIQUE (policy_version_id, from_locale_id, to_locale_id, priority),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_edges_policy ON translation.fallback_edges (policy_version_id, priority);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_edges_created_at ON translation.fallback_edges (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_edges_from_locale_id ON translation.fallback_edges (from_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_fallback_edges_to_locale_id ON translation.fallback_edges (to_locale_id);

CREATE TABLE IF NOT EXISTS translation.tenant_settings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  default_locale_id varchar(36),
  source_locale_id varchar(36),
  pseudo_locale_enabled boolean NOT NULL DEFAULT false,
  current_policy_version_id varchar(36),
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  row_version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_translation_tenant_settings_legacy_key UNIQUE (tenant_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_settings_created_at ON translation.tenant_settings (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_settings_current_policy_version_id ON translation.tenant_settings (current_policy_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_settings_default_locale_id ON translation.tenant_settings (default_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_settings_source_locale_id ON translation.tenant_settings (source_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_settings_updated_at ON translation.tenant_settings (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_settings_tenant_id ON translation.tenant_settings (tenant_id);

CREATE TABLE IF NOT EXISTS translation.tenant_locale_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  "key" varchar(160) NOT NULL,
  current_version_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_tenant_locale_policies UNIQUE (tenant_id, "key"),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policies_created_at ON translation.tenant_locale_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policies_current_version_id ON translation.tenant_locale_policies (current_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policies_updated_at ON translation.tenant_locale_policies (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policies_tenant_id ON translation.tenant_locale_policies (tenant_id);

CREATE TABLE IF NOT EXISTS translation.tenant_locale_policy_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  policy_id varchar(36) NOT NULL,
  version bigint NOT NULL,
  default_locale_id varchar(36),
  source_locale_id varchar(36),
  missing_translation_action varchar(40) NOT NULL DEFAULT 'fallback',
  stale_translation_action varchar(40) NOT NULL DEFAULT 'warn',
  runtime_fallback_policy_id varchar(36),
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  published_at timestamptz,
  published_by varchar(80),
  status varchar(24) NOT NULL DEFAULT 'draft',
  CONSTRAINT uq_translation_tenant_locale_policy_versions_policy_id_version UNIQUE (policy_id, version),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policy_versions_default_locale_id ON translation.tenant_locale_policy_versions (default_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policy_versions_runtime__69127dd0 ON translation.tenant_locale_policy_versions (runtime_fallback_policy_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policy_versions_source_locale_id ON translation.tenant_locale_policy_versions (source_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policy_versions_tenant_id ON translation.tenant_locale_policy_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_policy_versions_policy_id ON translation.tenant_locale_policy_versions (policy_id);

CREATE TABLE IF NOT EXISTS translation.tenant_locales (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  locale_id varchar(36) NOT NULL,
  policy_version_id varchar(36) NOT NULL,
  enabled boolean NOT NULL DEFAULT true,
  translation_required boolean NOT NULL DEFAULT true,
  machine_translation_allowed boolean NOT NULL DEFAULT false,
  human_review_required boolean NOT NULL DEFAULT false,
  completion_threshold numeric(5,2) NOT NULL DEFAULT 0.00,
  rollout_percentage smallint NOT NULL DEFAULT 100 CHECK (rollout_percentage BETWEEN 0 AND 100),
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_tenant_locales_unique_key UNIQUE (tenant_id, locale_id, status),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locales_created_at ON translation.tenant_locales (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locales_locale_id ON translation.tenant_locales (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locales_policy_version_id ON translation.tenant_locales (policy_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locales_tenant_id ON translation.tenant_locales (tenant_id);

CREATE TABLE IF NOT EXISTS translation.tenant_locale_channels (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  tenant_locale_id varchar(36) NOT NULL,
  channel varchar(40) NOT NULL,
  enabled boolean NOT NULL DEFAULT true,
  fallback_locale_id varchar(36),
  bundle_profile_id varchar(36),
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_tenant_locale_channels_channel_tenant_locale_id UNIQUE (tenant_locale_id, channel),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_channels_created_at ON translation.tenant_locale_channels (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_channels_fallback_locale_id ON translation.tenant_locale_channels (fallback_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_channels_tenant_id ON translation.tenant_locale_channels (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_locale_channels_tenant_locale_id ON translation.tenant_locale_channels (tenant_locale_id);

CREATE TABLE IF NOT EXISTS translation.projects (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_key varchar(120) NOT NULL,
  name varchar(240) NOT NULL,
  description text,
  source_locale_id varchar(36),
  project_type varchar(40) NOT NULL DEFAULT 'ui',
  workflow_profile_id varchar(36),
  current_settings_version_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'active',
  row_version bigint NOT NULL DEFAULT 1,
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_projects_tenant_key UNIQUE (tenant_id, project_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_projects_created_at ON translation.projects (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_projects_current_settings_version_id ON translation.projects (current_settings_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_projects_source_locale_id ON translation.projects (source_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_projects_updated_at ON translation.projects (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_projects_tenant_id ON translation.projects (tenant_id);

CREATE TABLE IF NOT EXISTS translation.project_settings_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_id varchar(36) NOT NULL,
  version bigint NOT NULL,
  locale_policy_id varchar(36),
  quality_profile_id varchar(36),
  terminology_set_id varchar(36),
  memory_set_id varchar(36),
  machine_translation_policy_id varchar(36),
  key_policy_id varchar(36),
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_project_settings_versions_project_id_version UNIQUE (project_id, version),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_project_settings_versions_created_at ON translation.project_settings_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_project_settings_versions_tenant_id ON translation.project_settings_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_project_settings_versions_project_id ON translation.project_settings_versions (project_id);

CREATE TABLE IF NOT EXISTS translation.project_locales (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_id varchar(36) NOT NULL,
  locale_id varchar(36) NOT NULL,
  workflow_profile_id varchar(36),
  vendor_assignment_policy_id varchar(36),
  due_date_policy_id varchar(36),
  enabled boolean NOT NULL DEFAULT true,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_project_locales_locale_id_project_id UNIQUE (project_id, locale_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_project_locales_created_at ON translation.project_locales (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_project_locales_locale_id ON translation.project_locales (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_project_locales_tenant_id ON translation.project_locales (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_project_locales_project_id ON translation.project_locales (project_id);

CREATE TABLE IF NOT EXISTS translation.applications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_key varchar(120) NOT NULL,
  name varchar(240) NOT NULL,
  application_type varchar(40) NOT NULL DEFAULT 'backend',
  owner_module varchar(120),
  repository_ref varchar(240),
  current_version_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'active',
  row_version bigint NOT NULL DEFAULT 1,
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_applications_tenant_key UNIQUE (tenant_id, application_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_applications_created_at ON translation.applications (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_applications_current_version_id ON translation.applications (current_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_applications_updated_at ON translation.applications (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_applications_tenant_id ON translation.applications (tenant_id);

CREATE TABLE IF NOT EXISTS translation.application_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_id varchar(36) NOT NULL,
  version varchar(80) NOT NULL,
  source_commit_hash varchar(160),
  source_extraction_run_id varchar(36),
  schema_contract_version varchar(80),
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_application_versions_application_id_version UNIQUE (application_id, version),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_application_versions_created_at ON translation.application_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_application_versions_tenant_id ON translation.application_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_application_versions_application_id ON translation.application_versions (application_id);

CREATE TABLE IF NOT EXISTS translation.modules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_id varchar(36) NOT NULL,
  module_key varchar(120) NOT NULL,
  name varchar(240) NOT NULL,
  owner_team_ref varchar(120),
  default_namespace_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_modules_application_id_module_key UNIQUE (application_id, module_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_modules_created_at ON translation.modules (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_modules_tenant_id ON translation.modules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_modules_application_id ON translation.modules (application_id);

CREATE TABLE IF NOT EXISTS translation.namespaces (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_id varchar(36),
  application_id varchar(36),
  module_id varchar(36),
  namespace_key varchar(160) NOT NULL,
  description text,
  key_policy_id varchar(36),
  current_source_version varchar(80),
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_namespaces_tenant_key UNIQUE (tenant_id, namespace_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_namespaces_application_id ON translation.namespaces (application_id);
CREATE INDEX IF NOT EXISTS idx_translation_namespaces_created_at ON translation.namespaces (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_namespaces_module_id ON translation.namespaces (module_id);
CREATE INDEX IF NOT EXISTS idx_translation_namespaces_project_id ON translation.namespaces (project_id);
CREATE INDEX IF NOT EXISTS idx_translation_namespaces_updated_at ON translation.namespaces (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_namespaces_tenant_id ON translation.namespaces (tenant_id);

CREATE TABLE IF NOT EXISTS translation.message_keys (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  namespace_id varchar(36),
  stable_key varchar(320) NOT NULL,
  key_hash char(64),
  description text,
  meaning text,
  developer_comment text,
  current_source_revision_id varchar(36),
  lifecycle_status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1,
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_message_keys UNIQUE (tenant_id, namespace_id, stable_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_message_keys_created_at ON translation.message_keys (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_message_keys_current_source_revision_id ON translation.message_keys (current_source_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_message_keys_namespace_id ON translation.message_keys (namespace_id);
CREATE INDEX IF NOT EXISTS idx_translation_message_keys_updated_at ON translation.message_keys (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_message_keys_tenant_id ON translation.message_keys (tenant_id);

CREATE TABLE IF NOT EXISTS translation.message_source_revisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  message_key_id varchar(36) NOT NULL,
  revision_number bigint NOT NULL,
  source_locale_id varchar(36) NOT NULL,
  source_text text NOT NULL,
  source_hash char(64),
  content_type varchar(40) NOT NULL DEFAULT 'text',
  message_format varchar(40) NOT NULL DEFAULT 'icu',
  argument_schema_id varchar(36),
  character_limit_policy_id varchar(36),
  source_location_manifest_id varchar(36),
  application_version_id varchar(36),
  created_by varchar(80) NOT NULL DEFAULT 'system',
  status varchar(24) NOT NULL DEFAULT 'approved',
  CONSTRAINT uq_translation_message_source_revisions_message_key_id_revision_number UNIQUE (message_key_id, revision_number),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_message_source_revisions_created_at ON translation.message_source_revisions (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_message_source_revisions_source_locale_id ON translation.message_source_revisions (source_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_message_source_revisions_tenant_id ON translation.message_source_revisions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_message_source_revisions_message_key_id ON translation.message_source_revisions (message_key_id);

CREATE TABLE IF NOT EXISTS translation.message_source_locations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  source_revision_id varchar(36) NOT NULL,
  repository_path varchar(512) NOT NULL,
  line_no integer,
  column_no integer,
  component_ref varchar(240),
  extraction_unit_id varchar(80),
  occurrence_hash char(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_message_source_locations_source_revision_id ON translation.message_source_locations (source_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_message_source_locations_tenant_id ON translation.message_source_locations (tenant_id);

CREATE TABLE IF NOT EXISTS translation.argument_schemas (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  schema_key varchar(160) NOT NULL,
  version bigint NOT NULL,
  message_format varchar(40) NOT NULL,
  checksum char(64),
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_argument_schemas_schema_key_version UNIQUE (schema_key, version),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_argument_schemas_created_at ON translation.argument_schemas (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_argument_schemas_tenant_id ON translation.argument_schemas (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_argument_schemas_updated_at ON translation.argument_schemas (updated_at);

CREATE TABLE IF NOT EXISTS translation.message_arguments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  schema_id varchar(36) NOT NULL,
  argument_name varchar(120) NOT NULL,
  argument_type varchar(60) NOT NULL,
  required boolean NOT NULL DEFAULT true,
  format_style varchar(80),
  allowed_values_json jsonb,
  example_value_redacted text,
  description text,
  CONSTRAINT uq_translation_message_arguments_argument_name_schema_id UNIQUE (schema_id, argument_name),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_message_arguments_created_at ON translation.message_arguments (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_message_arguments_tenant_id ON translation.message_arguments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_message_arguments_updated_at ON translation.message_arguments (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_message_arguments_schema_id ON translation.message_arguments (schema_id);

CREATE TABLE IF NOT EXISTS translation.message_descriptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  message_key_id varchar(36) NOT NULL,
  locale_id varchar(36) NOT NULL,
  description text NOT NULL,
  examples_document_id varchar(36),
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_message_descriptions_locale_id ON translation.message_descriptions (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_message_descriptions_message_key_id ON translation.message_descriptions (message_key_id);
CREATE INDEX IF NOT EXISTS idx_translation_message_descriptions_tenant_id ON translation.message_descriptions (tenant_id);

CREATE TABLE IF NOT EXISTS translation.translation_units (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  message_key_id varchar(36) NOT NULL,
  target_locale_id varchar(36) NOT NULL,
  unit_type varchar(20) NOT NULL DEFAULT 'message',
  current_revision_id varchar(36),
  workflow_state varchar(40) NOT NULL DEFAULT 'draft',
  assignment_id varchar(36),
  locked_by varchar(80),
  lock_expires_at timestamptz,
  row_version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_translation_translation_units UNIQUE (tenant_id, message_key_id, target_locale_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_translation_units_current_revision_id ON translation.translation_units (current_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_units_message_key_id ON translation.translation_units (message_key_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_units_target_locale_id ON translation.translation_units (target_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_units_updated_at ON translation.translation_units (updated_at);
CREATE INDEX IF NOT EXISTS idx_translation_translation_units_tenant_id ON translation.translation_units (tenant_id);

CREATE TABLE IF NOT EXISTS translation.translation_revisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  translation_unit_id varchar(36) NOT NULL,
  revision_number bigint NOT NULL,
  source_revision_id varchar(36),
  translated_text text NOT NULL,
  normalized_text_hash char(64),
  structure_hash char(64),
  origin varchar(24) NOT NULL DEFAULT 'human',
  origin_ref varchar(160),
  author_id varchar(80),
  status varchar(24) NOT NULL DEFAULT 'draft',
  CONSTRAINT uq_translation_translation_revisions_revision_number_translation_unit_id UNIQUE (translation_unit_id, revision_number),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_translation_revisions_created_at ON translation.translation_revisions (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_translation_revisions_source_revision_id ON translation.translation_revisions (source_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_revisions_tenant_id ON translation.translation_revisions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_revisions_translation_unit_id ON translation.translation_revisions (translation_unit_id);

CREATE TABLE IF NOT EXISTS translation.translation_status_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  translation_unit_id varchar(36) NOT NULL,
  from_state varchar(40),
  to_state varchar(40) NOT NULL,
  revision_id varchar(36),
  reason_code varchar(80),
  occurred_at timestamptz NOT NULL DEFAULT NOW(),
  actor_id varchar(80),
  workflow_instance_id varchar(36),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_translation_status_history_revision_id ON translation.translation_status_history (revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_status_history_tenant_id ON translation.translation_status_history (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_status_history_translation_unit_id ON translation.translation_status_history (translation_unit_id);

CREATE TABLE IF NOT EXISTS translation.translation_locks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  translation_unit_id varchar(36) NOT NULL,
  lock_type varchar(24) NOT NULL DEFAULT 'edit',
  owner_type varchar(24) NOT NULL,
  owner_id varchar(80) NOT NULL,
  fencing_token bigint NOT NULL,
  acquired_at timestamptz NOT NULL DEFAULT NOW(),
  expires_at timestamptz NOT NULL,
  heartbeat_at timestamptz,
  CONSTRAINT uq_translation_translation_locks_lock_type_translation_unit_id UNIQUE (translation_unit_id, lock_type),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_translation_locks_tenant_id ON translation.translation_locks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_locks_translation_unit_id ON translation.translation_locks (translation_unit_id);

CREATE TABLE IF NOT EXISTS translation.translation_reviews (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  translation_unit_id varchar(36) NOT NULL,
  revision_id varchar(36) NOT NULL,
  review_type varchar(24) NOT NULL DEFAULT 'linguistic',
  reviewer_id varchar(80) NOT NULL,
  decision varchar(24) NOT NULL,
  score smallint,
  comments_document_id varchar(36),
  reviewed_at timestamptz NOT NULL DEFAULT NOW(),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_translation_reviews_revision_id ON translation.translation_reviews (revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_reviews_tenant_id ON translation.translation_reviews (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_reviews_translation_unit_id ON translation.translation_reviews (translation_unit_id);

CREATE TABLE IF NOT EXISTS translation.translation_approvals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  translation_unit_id varchar(36) NOT NULL,
  revision_id varchar(36) NOT NULL,
  approval_type varchar(24) NOT NULL DEFAULT 'publish',
  workflow_step_id varchar(36),
  decision varchar(24) NOT NULL DEFAULT 'approved',
  decided_at timestamptz NOT NULL DEFAULT NOW(),
  decided_by varchar(80) NOT NULL,
  comment_document_id varchar(36),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_translation_approvals_revision_id ON translation.translation_approvals (revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_approvals_tenant_id ON translation.translation_approvals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_approvals_translation_unit_id ON translation.translation_approvals (translation_unit_id);

CREATE TABLE IF NOT EXISTS translation.source_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_id varchar(36),
  source_version varchar(120),
  manifest_document_id varchar(36),
  message_count integer NOT NULL DEFAULT 0,
  checksum char(64),
  captured_at timestamptz NOT NULL DEFAULT NOW(),
  status varchar(24) NOT NULL DEFAULT 'active',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_source_snapshots_project_id ON translation.source_snapshots (project_id);
CREATE INDEX IF NOT EXISTS idx_translation_source_snapshots_tenant_id ON translation.source_snapshots (tenant_id);

CREATE TABLE IF NOT EXISTS translation.source_snapshot_members (
  id uuid PRIMARY KEY,
  snapshot_id varchar(36) NOT NULL,
  source_revision_id varchar(36) NOT NULL,
  namespace_id varchar(36),
  stable_key varchar(320) NOT NULL,
  source_hash char(64) NOT NULL,
  CONSTRAINT uq_translation_source_snapshot_members_legacy_key UNIQUE (snapshot_id, source_revision_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_source_snapshot_members_source_revision_id ON translation.source_snapshot_members (source_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_source_snapshot_members_snapshot_id ON translation.source_snapshot_members (snapshot_id);

CREATE TABLE IF NOT EXISTS translation.translation_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_id varchar(36),
  locale_id varchar(36) NOT NULL,
  snapshot_at timestamptz NOT NULL DEFAULT NOW(),
  approved_only boolean NOT NULL DEFAULT true,
  member_count integer NOT NULL DEFAULT 0,
  manifest_document_id varchar(36),
  checksum char(64),
  status varchar(24) NOT NULL DEFAULT 'active',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_translation_snapshots_created_at ON translation.translation_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_translation_snapshots_locale_id ON translation.translation_snapshots (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_snapshots_project_id ON translation.translation_snapshots (project_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_snapshots_tenant_id ON translation.translation_snapshots (tenant_id);

CREATE TABLE IF NOT EXISTS translation.translation_snapshot_members (
  id uuid PRIMARY KEY,
  snapshot_id varchar(36) NOT NULL,
  translation_unit_id varchar(36) NOT NULL,
  translation_revision_id varchar(36) NOT NULL,
  source_revision_id varchar(36) NOT NULL,
  normalized_hash char(64) NOT NULL,
  CONSTRAINT uq_translation_translation_snapshot_members_legacy_key UNIQUE (snapshot_id, translation_unit_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_translation_snapshot_members_source_revision_id ON translation.translation_snapshot_members (source_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_snapshot_members_translati_7858e89a ON translation.translation_snapshot_members (translation_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_snapshot_members_translati_e926f1b0 ON translation.translation_snapshot_members (translation_unit_id);
CREATE INDEX IF NOT EXISTS idx_translation_translation_snapshot_members_snapshot_id ON translation.translation_snapshot_members (snapshot_id);

CREATE TABLE IF NOT EXISTS translation.workflow_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  "key" varchar(120) NOT NULL,
  name varchar(240) NOT NULL,
  current_version_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_workflow_profiles UNIQUE (tenant_id, "key"),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_workflow_profiles_created_at ON translation.workflow_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_workflow_profiles_current_version_id ON translation.workflow_profiles (current_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_workflow_profiles_tenant_id ON translation.workflow_profiles (tenant_id);

CREATE TABLE IF NOT EXISTS translation.workflow_profile_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  profile_id varchar(36) NOT NULL,
  version bigint NOT NULL,
  workflow_definition_id varchar(36),
  state_mapping_json jsonb,
  auto_transition_rules_json jsonb,
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_workflow_profile_versions_profile_id_version UNIQUE (profile_id, version),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_workflow_profile_versions_created_at ON translation.workflow_profile_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_workflow_profile_versions_tenant_id ON translation.workflow_profile_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_workflow_profile_versions_profile_id ON translation.workflow_profile_versions (profile_id);

CREATE TABLE IF NOT EXISTS translation.assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_id varchar(36),
  assignment_type varchar(40) NOT NULL,
  target_locale_id varchar(36),
  scope_type varchar(80),
  scope_id varchar(120),
  assignee_type varchar(40),
  assignee_id varchar(80),
  source_snapshot_id varchar(36),
  priority integer NOT NULL DEFAULT 5,
  due_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'open',
  row_version bigint NOT NULL DEFAULT 1,
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_assignments_created_at ON translation.assignments (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_assignments_project_id ON translation.assignments (project_id);
CREATE INDEX IF NOT EXISTS idx_translation_assignments_source_snapshot_id ON translation.assignments (source_snapshot_id);
CREATE INDEX IF NOT EXISTS idx_translation_assignments_target_locale_id ON translation.assignments (target_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_assignments_tenant_id ON translation.assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_assignments_updated_at ON translation.assignments (updated_at);

CREATE TABLE IF NOT EXISTS translation.assignment_units (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assignment_id varchar(36) NOT NULL,
  translation_unit_id varchar(36) NOT NULL,
  sequence integer NOT NULL DEFAULT 0,
  word_count integer NOT NULL DEFAULT 0,
  weighted_word_count integer NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'queued',
  completed_at timestamptz,
  CONSTRAINT uq_translation_assignment_units_assignment_id_translation_unit_id UNIQUE (assignment_id, translation_unit_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_assignment_units_tenant_id ON translation.assignment_units (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_assignment_units_translation_unit_id ON translation.assignment_units (translation_unit_id);
CREATE INDEX IF NOT EXISTS idx_translation_assignment_units_assignment_id ON translation.assignment_units (assignment_id);

CREATE TABLE IF NOT EXISTS translation.quality_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  "key" varchar(160) NOT NULL,
  name varchar(240) NOT NULL,
  current_version_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_quality_profiles UNIQUE (tenant_id, "key"),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_quality_profiles_created_at ON translation.quality_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_quality_profiles_current_version_id ON translation.quality_profiles (current_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_profiles_tenant_id ON translation.quality_profiles (tenant_id);

CREATE TABLE IF NOT EXISTS translation.quality_profile_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  profile_id varchar(36) NOT NULL,
  version bigint NOT NULL,
  scoring_model varchar(120),
  pass_threshold numeric(5,2),
  warn_threshold numeric(5,2),
  enabled_rule_sets_json jsonb,
  effective_from timestamptz NOT NULL DEFAULT NOW(),
  effective_to timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_quality_profile_versions_profile_id_version UNIQUE (profile_id, version),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_quality_profile_versions_created_at ON translation.quality_profile_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_quality_profile_versions_tenant_id ON translation.quality_profile_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_profile_versions_profile_id ON translation.quality_profile_versions (profile_id);

CREATE TABLE IF NOT EXISTS translation.quality_rules (
  id uuid PRIMARY KEY,
  owner_tenant_id varchar(36),
  rule_code varchar(120) NOT NULL,
  category varchar(80),
  description text,
  input_content_types_json jsonb,
  parameters_schema jsonb,
  default_severity varchar(24),
  engine_ref varchar(80),
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_quality_rules_rule_code UNIQUE (rule_code),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_quality_rules_created_at ON translation.quality_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_quality_rules_owner_tenant_id ON translation.quality_rules (owner_tenant_id);

CREATE TABLE IF NOT EXISTS translation.quality_profile_rules (
  id uuid PRIMARY KEY,
  profile_version_id varchar(36) NOT NULL,
  quality_rule_id varchar(36) NOT NULL,
  severity varchar(24),
  parameters_json jsonb,
  weight numeric(6,3),
  blocking boolean NOT NULL DEFAULT false,
  enabled boolean NOT NULL DEFAULT true,
  CONSTRAINT uq_translation_quality_profile_rules_profile_version_id_quality_rule_id UNIQUE (profile_version_id, quality_rule_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_quality_profile_rules_quality_rule_id ON translation.quality_profile_rules (quality_rule_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_profile_rules_profile_version_id ON translation.quality_profile_rules (profile_version_id);

CREATE TABLE IF NOT EXISTS translation.quality_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  scope_type varchar(60) NOT NULL,
  scope_id varchar(120) NOT NULL,
  profile_version_id varchar(36) NOT NULL,
  source_snapshot_id varchar(36),
  translation_snapshot_id varchar(36),
  started_at timestamptz NOT NULL DEFAULT NOW(),
  completed_at timestamptz,
  missing_count integer NOT NULL DEFAULT 0,
  stale_count integer NOT NULL DEFAULT 0,
  invalid_count integer NOT NULL DEFAULT 0,
  blocking_count integer NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'queued',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_quality_runs_created_at ON translation.quality_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_quality_runs_profile_version_id ON translation.quality_runs (profile_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_runs_source_snapshot_id ON translation.quality_runs (source_snapshot_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_runs_tenant_id ON translation.quality_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_runs_translation_snapshot_id ON translation.quality_runs (translation_snapshot_id);

CREATE TABLE IF NOT EXISTS translation.quality_findings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_id varchar(36) NOT NULL,
  translation_unit_id varchar(36),
  translation_revision_id varchar(36),
  rule_id varchar(36) NOT NULL,
  category varchar(80),
  severity varchar(24),
  source_target_spans jsonb,
  message text NOT NULL,
  blocking boolean NOT NULL DEFAULT false,
  disposition varchar(24),
  status varchar(24) NOT NULL DEFAULT 'open',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_quality_findings_created_at ON translation.quality_findings (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_quality_findings_rule_id ON translation.quality_findings (rule_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_findings_run_id ON translation.quality_findings (run_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_findings_tenant_id ON translation.quality_findings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_findings_translation_revision_id ON translation.quality_findings (translation_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_quality_findings_translation_unit_id ON translation.quality_findings (translation_unit_id);

CREATE TABLE IF NOT EXISTS translation.extraction_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  "key" varchar(160) NOT NULL,
  source_type varchar(40) NOT NULL DEFAULT 'repository',
  parser_key varchar(120) NOT NULL DEFAULT 'arb',
  parser_version varchar(80) NOT NULL DEFAULT '1',
  include_exclude_patterns_json jsonb,
  key_generation_policy_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_extraction_profiles UNIQUE (tenant_id, "key"),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_profiles_created_at ON translation.extraction_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_profiles_tenant_id ON translation.extraction_profiles (tenant_id);

CREATE TABLE IF NOT EXISTS translation.extraction_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_version_id varchar(36),
  profile_id varchar(36) NOT NULL,
  source_commit_id varchar(120),
  source_document_ref varchar(240),
  started_at timestamptz NOT NULL DEFAULT NOW(),
  completed_at timestamptz,
  discovered_count integer NOT NULL DEFAULT 0,
  new_count integer NOT NULL DEFAULT 0,
  changed_count integer NOT NULL DEFAULT 0,
  orphan_count integer NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'running',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_runs_application_version_id ON translation.extraction_runs (application_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_runs_created_at ON translation.extraction_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_runs_profile_id ON translation.extraction_runs (profile_id);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_runs_tenant_id ON translation.extraction_runs (tenant_id);

CREATE TABLE IF NOT EXISTS translation.extraction_units (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_id varchar(36) NOT NULL,
  source_path varchar(512) NOT NULL,
  parser_version varchar(80) NOT NULL,
  source_hash char(64),
  discovered_count integer NOT NULL DEFAULT 0,
  error_count integer NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'done',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_units_run_id ON translation.extraction_units (run_id);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_units_tenant_id ON translation.extraction_units (tenant_id);

CREATE TABLE IF NOT EXISTS translation.extraction_findings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  extraction_unit_id varchar(36) NOT NULL,
  location_ref varchar(512),
  finding_type varchar(80),
  severity varchar(24),
  details_json jsonb,
  status varchar(24) NOT NULL DEFAULT 'open',
  occurred_at timestamptz NOT NULL DEFAULT NOW(),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_findings_extraction_unit_id ON translation.extraction_findings (extraction_unit_id);
CREATE INDEX IF NOT EXISTS idx_translation_extraction_findings_tenant_id ON translation.extraction_findings (tenant_id);

CREATE TABLE IF NOT EXISTS translation.import_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_id varchar(36),
  document_id varchar(36),
  format varchar(40) NOT NULL DEFAULT 'json',
  locale_mapping_json jsonb,
  conflict_policy varchar(40) NOT NULL DEFAULT 'reject',
  requested_by varchar(80),
  started_at timestamptz,
  completed_at timestamptz,
  matched_count integer NOT NULL DEFAULT 0,
  new_count integer NOT NULL DEFAULT 0,
  changed_count integer NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'queued',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_import_jobs_created_at ON translation.import_jobs (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_import_jobs_project_id ON translation.import_jobs (project_id);
CREATE INDEX IF NOT EXISTS idx_translation_import_jobs_tenant_id ON translation.import_jobs (tenant_id);

CREATE TABLE IF NOT EXISTS translation.import_units (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  job_id varchar(36) NOT NULL,
  external_unit_id varchar(160),
  namespace_key varchar(160),
  key_name varchar(320),
  locale_id varchar(36),
  source_hash char(64),
  message_key_id varchar(36),
  translation_revision_id varchar(36),
  outcome varchar(40) NOT NULL DEFAULT 'imported',
  error_count integer NOT NULL DEFAULT 0,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_import_units_job_id ON translation.import_units (job_id);
CREATE INDEX IF NOT EXISTS idx_translation_import_units_locale_id ON translation.import_units (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_import_units_tenant_id ON translation.import_units (tenant_id);

CREATE TABLE IF NOT EXISTS translation.import_errors (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  job_id varchar(36) NOT NULL,
  path_ref varchar(512),
  line_ref integer,
  field_path varchar(240),
  error_code varchar(80),
  severity varchar(24) NOT NULL DEFAULT 'error',
  message text NOT NULL,
  raw_value_hash char(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_import_errors_created_at ON translation.import_errors (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_import_errors_job_id ON translation.import_errors (job_id);
CREATE INDEX IF NOT EXISTS idx_translation_import_errors_tenant_id ON translation.import_errors (tenant_id);

CREATE TABLE IF NOT EXISTS translation.export_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  project_id varchar(36),
  assignment_id varchar(36),
  release_id varchar(36),
  locale_ids_json jsonb,
  format varchar(40) NOT NULL DEFAULT 'json',
  filter_json jsonb,
  requested_by varchar(80),
  requested_at timestamptz NOT NULL DEFAULT NOW(),
  document_id varchar(36),
  unit_count integer NOT NULL DEFAULT 0,
  checksum char(64),
  status varchar(24) NOT NULL DEFAULT 'queued',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_export_jobs_created_at ON translation.export_jobs (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_export_jobs_project_id ON translation.export_jobs (project_id);
CREATE INDEX IF NOT EXISTS idx_translation_export_jobs_tenant_id ON translation.export_jobs (tenant_id);

CREATE TABLE IF NOT EXISTS translation.release_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_id varchar(36) NOT NULL,
  release_key varchar(120) NOT NULL,
  environment varchar(40) NOT NULL,
  bundle_profile_id varchar(36),
  locale_policy_id varchar(36),
  source_snapshot_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_release_definitions_application_id_release_key UNIQUE (application_id, release_key),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_release_definitions_created_at ON translation.release_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_release_definitions_tenant_id ON translation.release_definitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_definitions_application_id ON translation.release_definitions (application_id);

CREATE TABLE IF NOT EXISTS translation.releases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  release_definition_id varchar(36) NOT NULL,
  release_number integer NOT NULL,
  parent_release_id varchar(36),
  application_version_id varchar(36) NOT NULL,
  source_snapshot_id varchar(36),
  translation_snapshot_refs_json jsonb,
  manifest_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'draft',
  published_at timestamptz,
  checksum char(64) NOT NULL,
  CONSTRAINT uq_translation_releases_release_definition_id_release_number UNIQUE (release_definition_id, release_number),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_releases_application_version_id ON translation.releases (application_version_id);
CREATE INDEX IF NOT EXISTS idx_translation_releases_created_at ON translation.releases (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_releases_parent_release_id ON translation.releases (parent_release_id);
CREATE INDEX IF NOT EXISTS idx_translation_releases_tenant_id ON translation.releases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_releases_release_definition_id ON translation.releases (release_definition_id);

CREATE TABLE IF NOT EXISTS translation.release_manifests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  release_id varchar(36) NOT NULL,
  schema_version varchar(40) NOT NULL,
  runtime_contract_version varchar(40),
  manifest_document_id varchar(36),
  manifest_hash char(64) NOT NULL,
  locale_count integer NOT NULL DEFAULT 0,
  message_count integer NOT NULL DEFAULT 0,
  generated_at timestamptz NOT NULL DEFAULT NOW(),
  validated_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  CONSTRAINT uq_translation_release_manifests_release_id_status UNIQUE (release_id, status),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_release_manifests_tenant_id ON translation.release_manifests (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_manifests_release_id ON translation.release_manifests (release_id);

CREATE TABLE IF NOT EXISTS translation.release_members (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  release_id varchar(36) NOT NULL,
  locale_id varchar(36) NOT NULL,
  namespace_id varchar(36),
  message_key_id varchar(36),
  source_revision_id varchar(36) NOT NULL,
  translation_revision_id varchar(36),
  resolved_from_locale_id varchar(36),
  value_hash char(64),
  status varchar(24) NOT NULL DEFAULT 'active',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_release_members_created_at ON translation.release_members (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_release_members_locale_id ON translation.release_members (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_members_message_key_id ON translation.release_members (message_key_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_members_release_id ON translation.release_members (release_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_members_resolved_from_locale_id ON translation.release_members (resolved_from_locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_members_source_revision_id ON translation.release_members (source_revision_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_members_tenant_id ON translation.release_members (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_members_translation_revision_id ON translation.release_members (translation_revision_id);

CREATE TABLE IF NOT EXISTS translation.bundle_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  "key" varchar(160) NOT NULL,
  format varchar(40) NOT NULL DEFAULT 'json',
  partition_strategy varchar(40) NOT NULL DEFAULT 'namespace',
  compression varchar(40),
  max_bundle_size integer,
  include_source boolean NOT NULL DEFAULT false,
  fallback_materialization boolean NOT NULL DEFAULT false,
  current_version integer NOT NULL DEFAULT 1,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by varchar(80) NOT NULL DEFAULT 'system',
  updated_by varchar(80) NOT NULL DEFAULT 'system',
  CONSTRAINT uq_translation_bundle_profiles UNIQUE (tenant_id, "key"),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_profiles_created_at ON translation.bundle_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_profiles_tenant_id ON translation.bundle_profiles (tenant_id);

CREATE TABLE IF NOT EXISTS translation.bundle_builds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  release_id varchar(36) NOT NULL,
  locale_id varchar(36) NOT NULL,
  partition_key varchar(160),
  bundle_profile_id varchar(36) NOT NULL,
  build_number integer NOT NULL DEFAULT 1,
  started_at timestamptz NOT NULL DEFAULT NOW(),
  completed_at timestamptz,
  artifact_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'running',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_builds_bundle_profile_id ON translation.bundle_builds (bundle_profile_id);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_builds_locale_id ON translation.bundle_builds (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_builds_release_id ON translation.bundle_builds (release_id);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_builds_tenant_id ON translation.bundle_builds (tenant_id);

CREATE TABLE IF NOT EXISTS translation.bundle_artifacts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  bundle_build_id varchar(36) NOT NULL,
  format varchar(40) NOT NULL,
  compression varchar(40),
  content_hash char(64) NOT NULL,
  size_bytes bigint NOT NULL DEFAULT 0,
  entry_count integer NOT NULL DEFAULT 0,
  etag varchar(80),
  artifact_ref varchar(240),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_artifacts_bundle_build_id ON translation.bundle_artifacts (bundle_build_id);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_artifacts_created_at ON translation.bundle_artifacts (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_artifacts_tenant_id ON translation.bundle_artifacts (tenant_id);

CREATE TABLE IF NOT EXISTS translation.bundle_indexes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  release_id varchar(36) NOT NULL,
  locale_id varchar(36) NOT NULL,
  index_document_id varchar(36) NOT NULL,
  partition_manifest_json jsonb,
  checksum char(64) NOT NULL,
  CONSTRAINT uq_translation_bundle_indexes_locale_id_release_id UNIQUE (release_id, locale_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_indexes_created_at ON translation.bundle_indexes (created_at);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_indexes_locale_id ON translation.bundle_indexes (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_indexes_tenant_id ON translation.bundle_indexes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_translation_bundle_indexes_release_id ON translation.bundle_indexes (release_id);

CREATE TABLE IF NOT EXISTS translation.release_validation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  release_id varchar(36) NOT NULL,
  quality_profile_id varchar(36),
  started_at timestamptz NOT NULL DEFAULT NOW(),
  completed_at timestamptz,
  missing_count integer NOT NULL DEFAULT 0,
  stale_count integer NOT NULL DEFAULT 0,
  invalid_count integer NOT NULL DEFAULT 0,
  blocking_count integer NOT NULL DEFAULT 0,
  status varchar(24) NOT NULL DEFAULT 'running',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_release_validation_runs_release_id ON translation.release_validation_runs (release_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_validation_runs_tenant_id ON translation.release_validation_runs (tenant_id);

CREATE TABLE IF NOT EXISTS translation.release_deployments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  release_id varchar(36) NOT NULL,
  environment_id varchar(36),
  artifact_distribution_ref varchar(240),
  deployment_number integer NOT NULL DEFAULT 1,
  strategy varchar(40) NOT NULL DEFAULT 'direct',
  requested_by varchar(80),
  requested_at timestamptz NOT NULL DEFAULT NOW(),
  started_at timestamptz,
  completed_at timestamptz,
  outcome varchar(24),
  previous_deployment_id varchar(36),
  status varchar(24) NOT NULL DEFAULT 'queued',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_release_deployments_previous_deployment_id ON translation.release_deployments (previous_deployment_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_deployments_release_id ON translation.release_deployments (release_id);
CREATE INDEX IF NOT EXISTS idx_translation_release_deployments_tenant_id ON translation.release_deployments (tenant_id);

CREATE TABLE IF NOT EXISTS translation.runtime_release_states (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_id varchar(36) NOT NULL,
  environment_id varchar(36) NOT NULL,
  locale_id varchar(36) NOT NULL,
  active_release_id varchar(36),
  deployment_id varchar(36),
  bundle_index_hash char(64),
  activated_at timestamptz NOT NULL DEFAULT NOW(),
  row_version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_translation_runtime_release_states_legacy_key UNIQUE (tenant_id, application_id, environment_id, locale_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_runtime_release_states_active_release_id ON translation.runtime_release_states (active_release_id);
CREATE INDEX IF NOT EXISTS idx_translation_runtime_release_states_application_id ON translation.runtime_release_states (application_id);
CREATE INDEX IF NOT EXISTS idx_translation_runtime_release_states_deployment_id ON translation.runtime_release_states (deployment_id);
CREATE INDEX IF NOT EXISTS idx_translation_runtime_release_states_locale_id ON translation.runtime_release_states (locale_id);
CREATE INDEX IF NOT EXISTS idx_translation_runtime_release_states_tenant_id ON translation.runtime_release_states (tenant_id);

CREATE TABLE IF NOT EXISTS translation.tenant_packages (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  source_revision varchar(200) NOT NULL,
  source_sequence bigint NOT NULL CHECK (source_sequence > 0),
  content_digest char(64) NOT NULL CHECK (content_digest ~ '^[0-9a-f]{64}$'),
  default_locale varchar(35) NOT NULL,
  enabled_locales jsonb NOT NULL CHECK (jsonb_typeof(enabled_locales) = 'array'),
  fallback_chains jsonb NOT NULL CHECK (jsonb_typeof(fallback_chains) = 'object'),
  namespace_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(namespace_refs) = 'array'),
  glossary_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(glossary_refs) = 'array'),
  version bigint NOT NULL CHECK (version > 0),
  published_at timestamptz NOT NULL,
  published_by varchar(200) NOT NULL,
  CONSTRAINT uq_translation_tenant_packages_tenant_id_version UNIQUE (tenant_id, version),
  CONSTRAINT uq_translation_tenant_packages_source_sequence_tenant_id UNIQUE (tenant_id, source_sequence),
  CHECK (uuid_extract_version(id) = 7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_packages_latest ON translation.tenant_packages (tenant_id, version);

CREATE TABLE IF NOT EXISTS translation.tenant_package_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id) = 7),
  command_id uuid NOT NULL CHECK (uuid_extract_version(command_id) = 7),
  provisioning_run_id uuid NOT NULL CHECK (uuid_extract_version(provisioning_run_id) = 7),
  source_revision varchar(200) NOT NULL,
  source_sequence bigint NOT NULL CHECK (source_sequence > 0),
  input_digest char(64) NOT NULL CHECK (input_digest ~ '^[0-9a-f]{64}$'),
  receipt_id uuid NOT NULL CHECK (uuid_extract_version(receipt_id) = 7),
  package_id uuid NOT NULL CHECK (uuid_extract_version(package_id) = 7),
  package_version bigint NOT NULL CHECK (package_version > 0),
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  completed_at timestamptz NOT NULL,
  CONSTRAINT uq_translation_tenant_package_commands_receipt_id UNIQUE (receipt_id),
  CONSTRAINT uq_translation_tenant_package_commands_provisioning_run_id_source_sequence_tenant_id UNIQUE (tenant_id, provisioning_run_id, source_sequence),
  CONSTRAINT uq_translation_tenant_package_commands_legacy_key UNIQUE (tenant_id, command_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_package_commands_run ON translation.tenant_package_commands (tenant_id, provisioning_run_id);
CREATE INDEX IF NOT EXISTS idx_translation_tenant_package_commands_package ON translation.tenant_package_commands (package_id);
