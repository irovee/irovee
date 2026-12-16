-- Pilot OSS DDL for masterdata: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS masterdata;

CREATE TABLE IF NOT EXISTS masterdata.addresses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  address_line1 varchar(240) NOT NULL,
  address_line2 varchar(240),
  address_line3 varchar(240),
  care_of varchar(240),
  city_id uuid,
  country_id uuid NOT NULL,
  district varchar(160),
  effective_from date NOT NULL,
  effective_to date,
  formatted_address text,
  landmark varchar(240),
  latitude numeric(10,7),
  longitude numeric(10,7),
  po_box varchar(80),
  postal_code varchar(32),
  source_reference varchar(120),
  source_system varchar(80),
  state_province_id uuid,
  subdistrict varchar(160),
  timezone varchar(80),
  verification_status varchar(30) NOT NULL DEFAULT 'NOT_VERIFIED',
  verified_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK ((latitude IS NULL OR latitude BETWEEN -90 AND 90) AND (longitude IS NULL OR longitude BETWEEN -180 AND 180)),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (verification_status IN ('NOT_VERIFIED', 'PENDING', 'VERIFIED', 'FAILED')) NOT VALID,
  CHECK (verification_status IN ('NOT_VERIFIED', 'PENDING', 'VERIFIED', 'FAILED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_address_tenant_country_postal ON masterdata.addresses (tenant_id, country_id, postal_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_address_country_fk ON masterdata.addresses (country_id);
CREATE INDEX IF NOT EXISTS idx_address_state_fk ON masterdata.addresses (state_province_id);
CREATE INDEX IF NOT EXISTS idx_address_city_fk ON masterdata.addresses (city_id);
CREATE INDEX IF NOT EXISTS idx_addresses_created_at ON masterdata.addresses (created_at);
CREATE INDEX IF NOT EXISTS idx_addresses_deleted_at ON masterdata.addresses (deleted_at);
CREATE INDEX IF NOT EXISTS idx_addresses_tenant ON masterdata.addresses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_addresses_updated_at ON masterdata.addresses (updated_at);
CREATE INDEX IF NOT EXISTS idx_addresses_state_country ON masterdata.addresses (state_province_id, country_id);
CREATE INDEX IF NOT EXISTS idx_addresses_city_geography ON masterdata.addresses (city_id, country_id, state_province_id);

CREATE TABLE IF NOT EXISTS masterdata.catalog_overrides (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  catalog_type varchar(40) NOT NULL,
  description_override text,
  effective_from date NOT NULL,
  effective_to date,
  is_enabled boolean NOT NULL DEFAULT true,
  label_override varchar(180),
  metadata_json jsonb,
  sort_order_override integer,
  status_override varchar(20),
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  country_id uuid,
  state_province_id uuid,
  city_id uuid,
  currency_id uuid,
  lookup_id uuid,
  lookup_option_id uuid,
  lookup_scope_key uuid,
  lookup_option_scope_key uuid,
  catalog_id uuid,
  CHECK (catalog_type IN ('COUNTRY','STATE_PROVINCE','CITY','CURRENCY','LOOKUP','LOOKUP_OPTION')),
  CHECK (status_override IS NULL OR status_override IN ('DRAFT','ACTIVE','INACTIVE','PUBLISHED','ARCHIVED')),
  CHECK (sort_order_override IS NULL OR sort_order_override >= 0),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (catalog_type IN ('COUNTRY', 'STATE_PROVINCE', 'CITY', 'CURRENCY', 'LOOKUP', 'LOOKUP_OPTION')),
  CHECK (status_override IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'PUBLISHED', 'ARCHIVED')),
  CHECK (
        num_nonnulls(country_id,state_province_id,city_id,currency_id,lookup_id,lookup_option_id)=1
        AND (catalog_type='COUNTRY')=(country_id IS NOT NULL)
        AND (catalog_type='STATE_PROVINCE')=(state_province_id IS NOT NULL)
        AND (catalog_type='CITY')=(city_id IS NOT NULL)
        AND (catalog_type='CURRENCY')=(currency_id IS NOT NULL)
        AND (catalog_type='LOOKUP')=(lookup_id IS NOT NULL)
        AND (catalog_type='LOOKUP_OPTION')=(lookup_option_id IS NOT NULL)
    ),
  CHECK (
        lookup_id IS NULL OR lookup_scope_key IN (tenant_id,'00000000-0000-0000-0000-000000000000'::uuid)
    ),
  CHECK (
        lookup_option_id IS NULL OR lookup_option_scope_key IN (tenant_id,'00000000-0000-0000-0000-000000000000'::uuid)
    ),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_catalog_override ON masterdata.catalog_overrides (tenant_id, catalog_type, catalog_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_created_at ON masterdata.catalog_overrides (created_at);
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_deleted_at ON masterdata.catalog_overrides (deleted_at);
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_tenant ON masterdata.catalog_overrides (tenant_id);
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_updated_at ON masterdata.catalog_overrides (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_catalog_override_current ON masterdata.catalog_overrides (tenant_id, catalog_type, catalog_id) WHERE deleted_at IS NULL AND effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_country ON masterdata.catalog_overrides (country_id);
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_state ON masterdata.catalog_overrides (state_province_id);
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_city ON masterdata.catalog_overrides (city_id);
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_currency ON masterdata.catalog_overrides (currency_id);
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_lookup_scope ON masterdata.catalog_overrides (lookup_id, lookup_scope_key);
CREATE INDEX IF NOT EXISTS idx_catalog_overrides_option_scope ON masterdata.catalog_overrides (lookup_option_id, lookup_option_scope_key);

CREATE TABLE IF NOT EXISTS masterdata.cities (
  id uuid PRIMARY KEY,
  code varchar(64),
  country_id uuid NOT NULL,
  effective_from date,
  effective_to date,
  last_verified_at timestamptz,
  name varchar(180) NOT NULL,
  source_reference varchar(120),
  source_system varchar(80),
  state_province_id uuid,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  timezone varchar(80),
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_city_country_identity UNIQUE (id, country_id),
  CONSTRAINT uq_city_geography UNIQUE (id, country_id, state_province_id),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')) NOT VALID,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_city_country_state_name ON masterdata.cities (country_id, state_province_id, name) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_city_country_fk ON masterdata.cities (country_id);
CREATE INDEX IF NOT EXISTS idx_city_state_fk ON masterdata.cities (state_province_id);
CREATE INDEX IF NOT EXISTS idx_cities_code ON masterdata.cities (code);
CREATE INDEX IF NOT EXISTS idx_cities_country_id ON masterdata.cities (country_id);
CREATE INDEX IF NOT EXISTS idx_cities_created_at ON masterdata.cities (created_at);
CREATE INDEX IF NOT EXISTS idx_cities_deleted_at ON masterdata.cities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_cities_name ON masterdata.cities (name);
CREATE INDEX IF NOT EXISTS idx_cities_state_province_id ON masterdata.cities (state_province_id);
CREATE INDEX IF NOT EXISTS idx_cities_updated_at ON masterdata.cities (updated_at);
CREATE INDEX IF NOT EXISTS idx_cities_state_country ON masterdata.cities (state_province_id, country_id);

CREATE TABLE IF NOT EXISTS masterdata.countries (
  id uuid PRIMARY KEY,
  currency_id uuid,
  effective_from date,
  effective_to date,
  iso_alpha2 varchar(2) NOT NULL,
  iso_alpha3 varchar(3) NOT NULL,
  iso_numeric varchar(3) NOT NULL,
  last_verified_at timestamptz,
  name varchar(160) NOT NULL,
  nationality_name varchar(160),
  phone_code varchar(24),
  source_reference varchar(120),
  source_system varchar(80),
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  timezone_json jsonb NOT NULL DEFAULT '[]',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (iso_alpha2=upper(iso_alpha2) AND iso_alpha3=upper(iso_alpha3)),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')) NOT VALID,
  CHECK (iso_numeric ~ '^[0-9]{3}$') NOT VALID,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_country_alpha2 ON masterdata.countries (iso_alpha2) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_country_alpha3 ON masterdata.countries (iso_alpha3) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_country_numeric ON masterdata.countries (iso_numeric) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_country_currency_fk ON masterdata.countries (currency_id);
CREATE INDEX IF NOT EXISTS idx_countries_created_at ON masterdata.countries (created_at);
CREATE INDEX IF NOT EXISTS idx_countries_currency_id ON masterdata.countries (currency_id);
CREATE INDEX IF NOT EXISTS idx_countries_deleted_at ON masterdata.countries (deleted_at);
CREATE INDEX IF NOT EXISTS idx_countries_name ON masterdata.countries (name);
CREATE INDEX IF NOT EXISTS idx_countries_updated_at ON masterdata.countries (updated_at);

CREATE TABLE IF NOT EXISTS masterdata.currencies (
  id uuid PRIMARY KEY,
  decimal_places integer NOT NULL DEFAULT 2,
  effective_from date,
  effective_to date,
  iso_code varchar(3) NOT NULL,
  last_verified_at timestamptz,
  name varchar(120) NOT NULL,
  source_reference varchar(120),
  source_system varchar(80),
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  symbol varchar(16),
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (iso_code=upper(iso_code)),
  CHECK (decimal_places BETWEEN 0 AND 6),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')) NOT VALID,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_currency_iso_code ON masterdata.currencies (iso_code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_currencies_created_at ON masterdata.currencies (created_at);
CREATE INDEX IF NOT EXISTS idx_currencies_deleted_at ON masterdata.currencies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_currencies_name ON masterdata.currencies (name);
CREATE INDEX IF NOT EXISTS idx_currencies_updated_at ON masterdata.currencies (updated_at);

CREATE TABLE IF NOT EXISTS masterdata.custom_field_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active_version_id uuid,
  code varchar(180) NOT NULL,
  entity_type varchar(120) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  active_version_reference boolean,
  CONSTRAINT uq_custom_field_definitions_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')) NOT VALID,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_field_code ON masterdata.custom_field_definitions (tenant_id, entity_type, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_field_active_version_fk ON masterdata.custom_field_definitions (active_version_id, tenant_id) WHERE active_version_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_custom_field_definitions_created_at ON masterdata.custom_field_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_custom_field_definitions_deleted_at ON masterdata.custom_field_definitions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_field_definitions_tenant ON masterdata.custom_field_definitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_field_definitions_updated_at ON masterdata.custom_field_definitions (updated_at);
CREATE INDEX IF NOT EXISTS idx_fields_active_reference ON masterdata.custom_field_definitions (active_version_id, id, tenant_id, active_version_reference);

CREATE TABLE IF NOT EXISTS masterdata.custom_field_definition_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  applicability_rule_json jsonb,
  data_type varchar(40) NOT NULL,
  default_value_json jsonb,
  description text,
  editability_rule_json jsonb,
  effective_from date NOT NULL,
  effective_to date,
  entity_reference_type varchar(160),
  field_definition_id uuid NOT NULL,
  help_text text,
  is_encrypted boolean NOT NULL DEFAULT false,
  is_filterable boolean NOT NULL DEFAULT false,
  is_multivalued boolean NOT NULL DEFAULT false,
  is_reportable boolean NOT NULL DEFAULT false,
  is_searchable boolean NOT NULL DEFAULT false,
  is_sensitive boolean NOT NULL DEFAULT false,
  is_sortable boolean NOT NULL DEFAULT false,
  is_unique boolean NOT NULL DEFAULT false,
  label varchar(240) NOT NULL,
  lookup_id uuid,
  published_at timestamptz,
  published_by uuid,
  revision_number integer NOT NULL DEFAULT 1,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  validation_rules_json jsonb,
  value_scope varchar(30) NOT NULL DEFAULT 'ENTITY',
  version bigint NOT NULL DEFAULT 0,
  version_number integer NOT NULL,
  visibility_rule_json jsonb,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  is_referenceable boolean,
  lookup_scope_key uuid,
  CONSTRAINT uq_custom_field_definition_versions_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_field_version_stable_identity UNIQUE (id, field_definition_id, tenant_id),
  CONSTRAINT uq_custom_field_version_parent UNIQUE (id, field_definition_id, tenant_id),
  CONSTRAINT uq_custom_field_version_reference UNIQUE (id, field_definition_id, tenant_id, is_referenceable),
  checksum VARCHAR(64),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT','PUBLISHED','ARCHIVED')),
  CHECK (data_type IN ('TEXT','LONG_TEXT','EMAIL','PHONE','URL','INTEGER','DECIMAL','MONEY','PERCENTAGE','BOOLEAN','DATE','TIME','DATETIME','LOOKUP','FILE','ENTITY_REFERENCE')),
  CHECK (value_scope IN ('ENTITY','SUBMISSION','SECTION_INSTANCE')),
  CHECK ((data_type='LOOKUP' AND lookup_id IS NOT NULL AND entity_reference_type IS NULL) OR (data_type='ENTITY_REFERENCE' AND lookup_id IS NULL AND entity_reference_type IS NOT NULL) OR (data_type NOT IN ('LOOKUP','ENTITY_REFERENCE') AND lookup_id IS NULL AND entity_reference_type IS NULL)),
  CHECK (NOT is_encrypted OR (is_sensitive AND NOT is_searchable AND NOT is_filterable AND NOT is_sortable AND NOT is_unique)),
  CHECK (data_type IN ('TEXT', 'LONG_TEXT', 'EMAIL', 'PHONE', 'URL', 'INTEGER', 'DECIMAL', 'MONEY', 'PERCENTAGE', 'BOOLEAN', 'DATE', 'TIME', 'DATETIME', 'LOOKUP', 'FILE', 'ENTITY_REFERENCE')),
  CHECK (status IN ('DRAFT', 'PUBLISHED', 'ARCHIVED')),
  CHECK (value_scope IN ('ENTITY', 'SUBMISSION', 'SECTION_INSTANCE')),
  CHECK (lookup_id IS NULL OR lookup_scope_key IN (tenant_id,'00000000-0000-0000-0000-000000000000'::uuid)),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_field_version_number ON masterdata.custom_field_definition_versions (tenant_id, field_definition_id, version_number) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_field_draft ON masterdata.custom_field_definition_versions (tenant_id, field_definition_id) WHERE status='DRAFT' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_field_version_definition_fk ON masterdata.custom_field_definition_versions (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_field_definition_versions_created_at ON masterdata.custom_field_definition_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_custom_field_definition_versions_deleted_at ON masterdata.custom_field_definition_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_field_definition_versions_tenant ON masterdata.custom_field_definition_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_field_definition_versions_updated_at ON masterdata.custom_field_definition_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_field_versions_lookup_scope ON masterdata.custom_field_definition_versions (lookup_id, lookup_scope_key);

CREATE TABLE IF NOT EXISTS masterdata.custom_forms (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active_version_id uuid,
  code varchar(120) NOT NULL,
  description text,
  module_key varchar(120) NOT NULL,
  name varchar(200) NOT NULL,
  resource_key varchar(180) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  active_version_reference boolean,
  CONSTRAINT uq_custom_forms_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')) NOT VALID,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_form_identity ON masterdata.custom_forms (tenant_id, module_key, resource_key, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_form_active_version_fk ON masterdata.custom_forms (active_version_id, tenant_id) WHERE active_version_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_custom_forms_created_at ON masterdata.custom_forms (created_at);
CREATE INDEX IF NOT EXISTS idx_custom_forms_deleted_at ON masterdata.custom_forms (deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_forms_tenant ON masterdata.custom_forms (tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_forms_updated_at ON masterdata.custom_forms (updated_at);
CREATE INDEX IF NOT EXISTS idx_forms_active_reference ON masterdata.custom_forms (active_version_id, id, tenant_id, active_version_reference);

CREATE TABLE IF NOT EXISTS masterdata.custom_form_field_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  applicability_rule_override_json jsonb,
  default_value_override_json jsonb,
  display_order integer NOT NULL DEFAULT 0,
  editability_rule_override_json jsonb,
  field_definition_id uuid NOT NULL,
  field_definition_version_id uuid NOT NULL,
  form_version_id uuid NOT NULL,
  help_text_override text,
  is_required_override boolean,
  label_override varchar(240),
  placeholder_override varchar(300),
  section_id uuid NOT NULL,
  validation_rule_override_json jsonb,
  version bigint NOT NULL DEFAULT 0,
  visibility_rule_override_json jsonb,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  field_version_reference boolean,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_form_binding ON masterdata.custom_form_field_bindings (tenant_id, section_id, field_definition_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_binding_form_version_fk ON masterdata.custom_form_field_bindings (form_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_binding_section_fk ON masterdata.custom_form_field_bindings (section_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_binding_field_fk ON masterdata.custom_form_field_bindings (field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_binding_field_version_fk ON masterdata.custom_form_field_bindings (field_definition_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_form_field_bindings_created_at ON masterdata.custom_form_field_bindings (created_at);
CREATE INDEX IF NOT EXISTS idx_custom_form_field_bindings_deleted_at ON masterdata.custom_form_field_bindings (deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_form_field_bindings_tenant ON masterdata.custom_form_field_bindings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_form_field_bindings_updated_at ON masterdata.custom_form_field_bindings (updated_at);
CREATE INDEX IF NOT EXISTS idx_binding_stable_field_version ON masterdata.custom_form_field_bindings (field_definition_version_id, field_definition_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_bindings_section_version ON masterdata.custom_form_field_bindings (section_id, form_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_bindings_field_version_reference ON masterdata.custom_form_field_bindings (field_definition_version_id, field_definition_id, tenant_id, field_version_reference);

CREATE TABLE IF NOT EXISTS masterdata.custom_form_sections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  description text,
  display_order integer NOT NULL DEFAULT 0,
  form_version_id uuid NOT NULL,
  is_repeatable boolean NOT NULL DEFAULT false,
  maximum_instances integer,
  minimum_instances integer NOT NULL DEFAULT 0,
  name varchar(200) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  title varchar(300),
  version bigint NOT NULL DEFAULT 0,
  visibility_rule_json jsonb,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_custom_form_sections_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_form_section_version_tenant UNIQUE (id, form_version_id, tenant_id),
  CHECK (minimum_instances >= 0 AND (maximum_instances IS NULL OR maximum_instances >= minimum_instances) AND (is_repeatable OR maximum_instances IS NULL OR maximum_instances <= 1)),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')) NOT VALID,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_form_section_code ON masterdata.custom_form_sections (tenant_id, form_version_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_form_section_version_fk ON masterdata.custom_form_sections (form_version_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_form_sections_created_at ON masterdata.custom_form_sections (created_at);
CREATE INDEX IF NOT EXISTS idx_custom_form_sections_deleted_at ON masterdata.custom_form_sections (deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_form_sections_tenant ON masterdata.custom_form_sections (tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_form_sections_updated_at ON masterdata.custom_form_sections (updated_at);

CREATE TABLE IF NOT EXISTS masterdata.custom_form_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  form_id uuid NOT NULL,
  published_at timestamptz,
  published_by uuid,
  revision_number integer NOT NULL DEFAULT 1,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  version_number integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  is_referenceable boolean,
  CONSTRAINT uq_custom_form_versions_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_custom_form_version_parent UNIQUE (id, form_id, tenant_id),
  CONSTRAINT uq_custom_form_version_reference UNIQUE (id, form_id, tenant_id, is_referenceable),
  checksum VARCHAR(64),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT','PUBLISHED','ARCHIVED')),
  CHECK (status IN ('DRAFT', 'PUBLISHED', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_form_version_number ON masterdata.custom_form_versions (tenant_id, form_id, version_number) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_form_draft ON masterdata.custom_form_versions (tenant_id, form_id) WHERE status='DRAFT' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_form_version_form_fk ON masterdata.custom_form_versions (form_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_form_versions_created_at ON masterdata.custom_form_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_custom_form_versions_deleted_at ON masterdata.custom_form_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_form_versions_tenant ON masterdata.custom_form_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_form_versions_updated_at ON masterdata.custom_form_versions (updated_at);

CREATE TABLE IF NOT EXISTS masterdata.lookups (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allows_hierarchy boolean NOT NULL DEFAULT false,
  code varchar(120) NOT NULL,
  description text,
  effective_from date NOT NULL,
  effective_to date,
  is_system boolean NOT NULL DEFAULT false,
  is_tenant_extensible boolean NOT NULL DEFAULT false,
  label varchar(220) NOT NULL,
  metadata_schema_json jsonb,
  namespace varchar(140) NOT NULL,
  scope_type varchar(20) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  scope_key uuid,
  CONSTRAINT uq_lookups_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_lookup_scope_identity UNIQUE (id, scope_key),
  CHECK ((scope_type='GLOBAL' AND tenant_id IS NULL) OR (scope_type='TENANT' AND tenant_id IS NOT NULL)),
  CHECK (status IN ('DRAFT','ACTIVE','INACTIVE','PUBLISHED','ARCHIVED')),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (scope_type IN ('GLOBAL', 'TENANT')),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'PUBLISHED', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_global_lookup_code ON masterdata.lookups (namespace, code) WHERE tenant_id IS NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_tenant_lookup_code ON masterdata.lookups (tenant_id, namespace, code) WHERE tenant_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_lookups_created_at ON masterdata.lookups (created_at);
CREATE INDEX IF NOT EXISTS idx_lookups_deleted_at ON masterdata.lookups (deleted_at);
CREATE INDEX IF NOT EXISTS idx_lookups_tenant ON masterdata.lookups (tenant_id);
CREATE INDEX IF NOT EXISTS idx_lookups_updated_at ON masterdata.lookups (updated_at);

CREATE TABLE IF NOT EXISTS masterdata.lookup_options (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(120) NOT NULL,
  description text,
  effective_from date NOT NULL,
  effective_to date,
  is_default boolean NOT NULL DEFAULT false,
  label varchar(220) NOT NULL,
  lookup_id uuid NOT NULL,
  metadata_json jsonb,
  parent_option_id uuid,
  sort_order integer NOT NULL DEFAULT 0,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  system_category varchar(120),
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  scope_key uuid,
  CONSTRAINT uq_lookup_option_scope_identity UNIQUE (id, scope_key),
  CONSTRAINT uq_lookup_option_parent_identity UNIQUE (id, lookup_id),
  CHECK (status IN ('DRAFT','ACTIVE','INACTIVE','PUBLISHED','ARCHIVED')),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'PUBLISHED', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_global_lookup_option_code ON masterdata.lookup_options (lookup_id, code) WHERE tenant_id IS NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_tenant_lookup_option_code ON masterdata.lookup_options (tenant_id, lookup_id, code) WHERE tenant_id IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_global_lookup_default ON masterdata.lookup_options (lookup_id) WHERE tenant_id IS NULL AND is_default AND effective_to IS NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_tenant_lookup_default ON masterdata.lookup_options (tenant_id, lookup_id) WHERE tenant_id IS NOT NULL AND is_default AND effective_to IS NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_lookup_option_lookup_fk ON masterdata.lookup_options (lookup_id);
CREATE INDEX IF NOT EXISTS idx_lookup_option_parent_fk ON masterdata.lookup_options (parent_option_id) WHERE parent_option_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_lookup_options_created_at ON masterdata.lookup_options (created_at);
CREATE INDEX IF NOT EXISTS idx_lookup_options_deleted_at ON masterdata.lookup_options (deleted_at);
CREATE INDEX IF NOT EXISTS idx_lookup_options_tenant ON masterdata.lookup_options (tenant_id);
CREATE INDEX IF NOT EXISTS idx_lookup_options_updated_at ON masterdata.lookup_options (updated_at);
CREATE INDEX IF NOT EXISTS idx_lookup_options_parent_lookup ON masterdata.lookup_options (parent_option_id, lookup_id);

CREATE TABLE IF NOT EXISTS masterdata.state_provinces (
  id uuid PRIMARY KEY,
  code varchar(32) NOT NULL,
  country_id uuid NOT NULL,
  effective_from date,
  effective_to date,
  last_verified_at timestamptz,
  name varchar(160) NOT NULL,
  source_reference varchar(120),
  source_system varchar(80),
  state_type varchar(40),
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  version bigint NOT NULL DEFAULT 0,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_state_country_identity UNIQUE (id, country_id),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')) NOT VALID,
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_state_country_code ON masterdata.state_provinces (country_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_state_country_fk ON masterdata.state_provinces (country_id);
CREATE INDEX IF NOT EXISTS idx_state_provinces_code ON masterdata.state_provinces (code);
CREATE INDEX IF NOT EXISTS idx_state_provinces_country_id ON masterdata.state_provinces (country_id);
CREATE INDEX IF NOT EXISTS idx_state_provinces_created_at ON masterdata.state_provinces (created_at);
CREATE INDEX IF NOT EXISTS idx_state_provinces_deleted_at ON masterdata.state_provinces (deleted_at);
CREATE INDEX IF NOT EXISTS idx_state_provinces_name ON masterdata.state_provinces (name);
CREATE INDEX IF NOT EXISTS idx_state_provinces_updated_at ON masterdata.state_provinces (updated_at);

CREATE TABLE IF NOT EXISTS masterdata.workspace_layouts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  audience varchar(20) NOT NULL,
  role_id uuid,
  priority integer NOT NULL DEFAULT 0,
  active_version_id uuid,
  status varchar(20) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  active_version_reference boolean,
  CONSTRAINT uq_workspace_layout_id_tenant UNIQUE (id, tenant_id),
  CHECK ((audience = 'TENANT' AND role_id IS NULL) OR (audience = 'ROLE' AND role_id IS NOT NULL)),
  CHECK (status IN ('DRAFT','ACTIVE','INACTIVE','ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_workspace_tenant_layout ON masterdata.workspace_layouts (tenant_id) WHERE audience = 'TENANT' AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_workspace_role_layout ON masterdata.workspace_layouts (tenant_id, role_id) WHERE audience = 'ROLE' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_workspace_effective ON masterdata.workspace_layouts (tenant_id, audience, priority) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_workspace_layout_active_version ON masterdata.workspace_layouts (active_version_id, tenant_id) WHERE active_version_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_workspace_layout_audit ON masterdata.workspace_layouts (tenant_id, created_at, updated_at, deleted_at);
CREATE INDEX IF NOT EXISTS idx_workspace_layout_created ON masterdata.workspace_layouts (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workspace_layout_updated ON masterdata.workspace_layouts (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workspace_layout_deleted ON masterdata.workspace_layouts (deleted_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workspace_active_reference ON masterdata.workspace_layouts (active_version_id, id, tenant_id, active_version_reference);

CREATE TABLE IF NOT EXISTS masterdata.workspace_layout_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  layout_id uuid NOT NULL,
  version_number integer NOT NULL,
  revision integer NOT NULL DEFAULT 1,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  spec_json jsonb NOT NULL,
  published_at timestamptz,
  published_by uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  is_referenceable boolean,
  CONSTRAINT uq_workspace_version_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_workspace_version_number UNIQUE (tenant_id, layout_id, version_number),
  CONSTRAINT uq_workspace_version_parent UNIQUE (id, layout_id, tenant_id),
  CONSTRAINT uq_workspace_version_reference UNIQUE (id, layout_id, tenant_id, is_referenceable),
  checksum VARCHAR(64) NOT NULL,
  CHECK (status IN ('DRAFT','PUBLISHED','ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_workspace_draft ON masterdata.workspace_layout_versions (tenant_id, layout_id) WHERE status = 'DRAFT' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_workspace_layout_version_layout ON masterdata.workspace_layout_versions (layout_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workspace_layout_version_audit ON masterdata.workspace_layout_versions (tenant_id, created_at, updated_at, deleted_at);
CREATE INDEX IF NOT EXISTS idx_workspace_layout_version_created ON masterdata.workspace_layout_versions (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workspace_layout_version_updated ON masterdata.workspace_layout_versions (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_workspace_layout_version_deleted ON masterdata.workspace_layout_versions (deleted_at, tenant_id);

CREATE TABLE IF NOT EXISTS masterdata.custom_modules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_key varchar(120) NOT NULL,
  slug varchar(120) NOT NULL,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  active_version_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  active_version_reference boolean,
  CONSTRAINT uq_custom_module_id_tenant UNIQUE (id, tenant_id),
  CHECK (status IN ('DRAFT','ACTIVE','INACTIVE','PUBLISHED','ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_module_key ON masterdata.custom_modules (tenant_id, module_key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_module_slug ON masterdata.custom_modules (tenant_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_custom_module_active_version ON masterdata.custom_modules (active_version_id, tenant_id) WHERE active_version_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_custom_module_audit ON masterdata.custom_modules (tenant_id, created_at, updated_at, deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_module_created ON masterdata.custom_modules (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_module_updated ON masterdata.custom_modules (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_module_deleted ON masterdata.custom_modules (deleted_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_modules_active_reference ON masterdata.custom_modules (active_version_id, id, tenant_id, active_version_reference);

CREATE TABLE IF NOT EXISTS masterdata.custom_module_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_id uuid NOT NULL,
  version_number integer NOT NULL,
  revision integer NOT NULL DEFAULT 1,
  status varchar(20) NOT NULL DEFAULT 'DRAFT',
  spec_json jsonb NOT NULL,
  published_at timestamptz,
  published_by uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  is_referenceable boolean,
  CONSTRAINT uq_custom_module_version_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_custom_module_version_number UNIQUE (tenant_id, module_id, version_number),
  CONSTRAINT uq_custom_module_version_parent UNIQUE (id, module_id, tenant_id),
  CONSTRAINT uq_custom_module_version_reference UNIQUE (id, module_id, tenant_id, is_referenceable),
  checksum VARCHAR(64) NOT NULL,
  CHECK (status IN ('DRAFT','PUBLISHED','ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_module_draft ON masterdata.custom_module_versions (tenant_id, module_id) WHERE status = 'DRAFT' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_custom_module_version_module ON masterdata.custom_module_versions (module_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_module_version_audit ON masterdata.custom_module_versions (tenant_id, created_at, updated_at, deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_module_version_created ON masterdata.custom_module_versions (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_module_version_updated ON masterdata.custom_module_versions (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_module_version_deleted ON masterdata.custom_module_versions (deleted_at, tenant_id);

CREATE TABLE IF NOT EXISTS masterdata.custom_module_acls (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_id uuid NOT NULL,
  role_id uuid NOT NULL,
  capabilities jsonb NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_module_acl_role ON masterdata.custom_module_acls (tenant_id, module_id, role_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_custom_module_acl_module ON masterdata.custom_module_acls (module_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_module_acl_audit ON masterdata.custom_module_acls (tenant_id, created_at, updated_at, deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_module_acl_created ON masterdata.custom_module_acls (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_module_acl_updated ON masterdata.custom_module_acls (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_module_acl_deleted ON masterdata.custom_module_acls (deleted_at, tenant_id);

CREATE TABLE IF NOT EXISTS masterdata.custom_records (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  module_id uuid NOT NULL,
  owner_id uuid NOT NULL,
  values_json jsonb NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 0,
  module_version_id uuid NOT NULL,
  schema_format_version integer NOT NULL,
  migrated_from_version_id uuid,
  migrated_at timestamptz,
  migrated_by uuid,
  CHECK (schema_format_version>0),
  CHECK (jsonb_typeof(values_json)='object'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_custom_record_list ON masterdata.custom_records (tenant_id, module_id, created_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_custom_record_owner ON masterdata.custom_records (tenant_id, owner_id, created_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_custom_record_module ON masterdata.custom_records (module_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_record_audit ON masterdata.custom_records (tenant_id, created_at, updated_at, deleted_at);
CREATE INDEX IF NOT EXISTS idx_custom_record_created ON masterdata.custom_records (created_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_record_updated ON masterdata.custom_records (updated_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_record_deleted ON masterdata.custom_records (deleted_at, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_records_module_version ON masterdata.custom_records (module_version_id, module_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_custom_records_migrated_from_version ON masterdata.custom_records (migrated_from_version_id, tenant_id) WHERE migrated_from_version_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS masterdata.navigation_sets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  set_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  application_ref varchar(160) NOT NULL,
  current_version_id uuid,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_navigation_sets_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_navigation_sets_application_ref_set_key_tenant_id UNIQUE (tenant_id, application_ref, set_key),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (status IN ('DRAFT','ACTIVE','RETIRED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_navigation_sets_tenant ON masterdata.navigation_sets (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_navigation_sets_created_cursor ON masterdata.navigation_sets (created_at, id);
CREATE INDEX IF NOT EXISTS idx_navigation_sets_updated_cursor ON masterdata.navigation_sets (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_navigation_sets_current_version_fk ON masterdata.navigation_sets (tenant_id, current_version_id);

CREATE TABLE IF NOT EXISTS masterdata.navigation_set_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  navigation_set_id uuid NOT NULL,
  version_number integer NOT NULL CHECK (version_number > 0),
  workflow_instance_ref varchar(160),
  published_at timestamptz,
  published_by uuid,
  retired_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_navigation_set_versions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_navigation_set_versions_navigation_set_id_tenant_id_version_number UNIQUE (tenant_id, navigation_set_id, version_number),
  CONSTRAINT uq_masterdata_navigation_set_versions_checksum_navigation_set_id_tenant_id UNIQUE (tenant_id, navigation_set_id, checksum),
  checksum VARCHAR(128) NOT NULL,
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (status IN ('DRAFT','PUBLISHED','RETIRED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_navigation_set_versions_tenant ON masterdata.navigation_set_versions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_navigation_set_versions_created_cursor ON masterdata.navigation_set_versions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_navigation_set_versions_updated_cursor ON masterdata.navigation_set_versions (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_navigation_set_versions_set_fk ON masterdata.navigation_set_versions (tenant_id, navigation_set_id);

CREATE TABLE IF NOT EXISTS masterdata.navigation_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  navigation_version_id uuid NOT NULL,
  item_key varchar(120) NOT NULL,
  parent_item_id uuid,
  ordinal integer NOT NULL DEFAULT 0 CHECK (ordinal >= 0),
  label_translation_key varchar(240) NOT NULL,
  route_ref varchar(240),
  component_ref varchar(240),
  required_permission_ref varchar(240),
  icon_ref varchar(240),
  visibility_rule_json jsonb NOT NULL DEFAULT '{}',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_navigation_items_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_navigation_items_item_key_navigation_version_id_tenant_id UNIQUE (tenant_id, navigation_version_id, item_key),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (parent_item_id IS NULL OR parent_item_id <> id),
  CHECK (jsonb_typeof(visibility_rule_json) = 'object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_navigation_items_resolution ON masterdata.navigation_items (tenant_id, navigation_version_id, parent_item_id, ordinal, id);
CREATE INDEX IF NOT EXISTS idx_navigation_items_tenant ON masterdata.navigation_items (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_navigation_items_created_cursor ON masterdata.navigation_items (created_at, id);
CREATE INDEX IF NOT EXISTS idx_navigation_items_updated_cursor ON masterdata.navigation_items (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_navigation_items_parent_fk ON masterdata.navigation_items (tenant_id, parent_item_id);

CREATE TABLE IF NOT EXISTS masterdata.page_layouts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  layout_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  application_ref varchar(160) NOT NULL,
  route_ref varchar(240) NOT NULL,
  page_kind varchar(40) NOT NULL,
  current_version_id uuid,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_page_layouts_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_page_layouts_application_ref_layout_key_tenant_id UNIQUE (tenant_id, application_ref, layout_key),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (status IN ('DRAFT','ACTIVE','RETIRED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_page_layouts_tenant ON masterdata.page_layouts (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_page_layouts_created_cursor ON masterdata.page_layouts (created_at, id);
CREATE INDEX IF NOT EXISTS idx_page_layouts_updated_cursor ON masterdata.page_layouts (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_page_layouts_current_version_fk ON masterdata.page_layouts (tenant_id, current_version_id);

CREATE TABLE IF NOT EXISTS masterdata.page_layout_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  page_layout_id uuid NOT NULL,
  version_number integer NOT NULL CHECK (version_number > 0),
  device_classes jsonb NOT NULL DEFAULT '[]',
  workflow_instance_ref varchar(160),
  published_at timestamptz,
  published_by uuid,
  retired_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_page_layout_versions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_page_layout_versions_page_layout_id_tenant_id_version_number UNIQUE (tenant_id, page_layout_id, version_number),
  CONSTRAINT uq_masterdata_page_layout_versions_checksum_page_layout_id_tenant_id UNIQUE (tenant_id, page_layout_id, checksum),
  checksum VARCHAR(128) NOT NULL,
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (jsonb_typeof(device_classes) = 'array'),
  CHECK (status IN ('DRAFT','PUBLISHED','RETIRED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_page_layout_versions_tenant ON masterdata.page_layout_versions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_page_layout_versions_created_cursor ON masterdata.page_layout_versions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_page_layout_versions_updated_cursor ON masterdata.page_layout_versions (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_page_layout_versions_layout_fk ON masterdata.page_layout_versions (tenant_id, page_layout_id);

CREATE TABLE IF NOT EXISTS masterdata.layout_regions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  layout_version_id uuid NOT NULL,
  region_key varchar(120) NOT NULL,
  parent_region_id uuid,
  ordinal integer NOT NULL DEFAULT 0 CHECK (ordinal >= 0),
  layout_mode varchar(32) NOT NULL,
  responsive_rules_json jsonb NOT NULL DEFAULT '{}',
  style_tokens_json jsonb NOT NULL DEFAULT '{}',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_layout_regions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_layout_regions_layout_version_id_region_key_tenant_id UNIQUE (tenant_id, layout_version_id, region_key),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (parent_region_id IS NULL OR parent_region_id <> id),
  CHECK (jsonb_typeof(responsive_rules_json)='object' AND jsonb_typeof(style_tokens_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_layout_regions_resolution ON masterdata.layout_regions (tenant_id, layout_version_id, parent_region_id, ordinal, id);
CREATE INDEX IF NOT EXISTS idx_layout_regions_tenant ON masterdata.layout_regions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_layout_regions_created_cursor ON masterdata.layout_regions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_layout_regions_updated_cursor ON masterdata.layout_regions (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_layout_regions_parent_fk ON masterdata.layout_regions (tenant_id, parent_region_id);

CREATE TABLE IF NOT EXISTS masterdata.layout_component_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  layout_version_id uuid NOT NULL,
  region_id uuid NOT NULL,
  binding_key varchar(120) NOT NULL,
  component_ref varchar(240) NOT NULL,
  ordinal integer NOT NULL DEFAULT 0 CHECK (ordinal >= 0),
  configuration_json jsonb NOT NULL DEFAULT '{}',
  data_contract_ref varchar(240),
  required_permission_ref varchar(240),
  visibility_rule_json jsonb NOT NULL DEFAULT '{}',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_layout_component_bindings_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_layout_component_bindings_binding_key_layout_version_id_region_id_tenant_id UNIQUE (tenant_id, layout_version_id, region_id, binding_key),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (jsonb_typeof(configuration_json)='object' AND jsonb_typeof(visibility_rule_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_layout_bindings_resolution ON masterdata.layout_component_bindings (tenant_id, layout_version_id, region_id, ordinal, id);
CREATE INDEX IF NOT EXISTS idx_layout_component_bindings_tenant ON masterdata.layout_component_bindings (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_layout_component_bindings_created_cursor ON masterdata.layout_component_bindings (created_at, id);
CREATE INDEX IF NOT EXISTS idx_layout_component_bindings_updated_cursor ON masterdata.layout_component_bindings (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_layout_bindings_region_fk ON masterdata.layout_component_bindings (tenant_id, region_id);

CREATE TABLE IF NOT EXISTS masterdata.layout_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  scope_type varchar(32) NOT NULL,
  scope_ref varchar(160) NOT NULL,
  application_ref varchar(160) NOT NULL,
  navigation_version_id uuid,
  page_layout_version_id uuid,
  priority integer NOT NULL DEFAULT 0,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  workflow_instance_ref varchar(160),
  status varchar(24) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_layout_assignments_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (scope_type IN ('TENANT','APP','ROLE','USER')),
  CHECK (navigation_version_id IS NOT NULL OR page_layout_version_id IS NOT NULL),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_layout_assignment_resolution ON masterdata.layout_assignments (tenant_id, application_ref, scope_type, scope_ref, effective_from, effective_to, priority, id);
CREATE INDEX IF NOT EXISTS idx_layout_assignments_tenant ON masterdata.layout_assignments (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_layout_assignments_created_cursor ON masterdata.layout_assignments (created_at, id);
CREATE INDEX IF NOT EXISTS idx_layout_assignments_updated_cursor ON masterdata.layout_assignments (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_layout_assignments_navigation_fk ON masterdata.layout_assignments (tenant_id, navigation_version_id);
CREATE INDEX IF NOT EXISTS idx_layout_assignments_page_fk ON masterdata.layout_assignments (tenant_id, page_layout_version_id);

CREATE TABLE IF NOT EXISTS masterdata.user_layout_preferences (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  user_ref varchar(160) NOT NULL,
  application_ref varchar(160) NOT NULL,
  base_layout_version_id uuid NOT NULL,
  preference_json jsonb NOT NULL DEFAULT '{}',
  preference_checksum varchar(128) NOT NULL,
  last_validated_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_user_layout_preferences_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_user_layout_preferences_application_ref_base_layout_version_id_tenant_id_user_ref UNIQUE (tenant_id, user_ref, application_ref, base_layout_version_id),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (jsonb_typeof(preference_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_user_layout_preferences_tenant ON masterdata.user_layout_preferences (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_user_layout_preferences_created_cursor ON masterdata.user_layout_preferences (created_at, id);
CREATE INDEX IF NOT EXISTS idx_user_layout_preferences_updated_cursor ON masterdata.user_layout_preferences (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_user_layout_preferences_base_version_fk ON masterdata.user_layout_preferences (tenant_id, base_layout_version_id);

CREATE TABLE IF NOT EXISTS masterdata.lookup_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  lookup_id uuid NOT NULL,
  version_number integer NOT NULL CHECK (version_number > 0),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  published_at timestamptz,
  published_by uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_lookup_versions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_lookup_versions_lookup_id_tenant_id_version_number UNIQUE (tenant_id, lookup_id, version_number),
  CONSTRAINT uq_masterdata_lookup_versions_checksum_lookup_id_tenant_id UNIQUE (tenant_id, lookup_id, checksum),
  checksum VARCHAR(128) NOT NULL,
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_lookup_versions_tenant ON masterdata.lookup_versions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_lookup_versions_created_cursor ON masterdata.lookup_versions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_lookup_versions_updated_cursor ON masterdata.lookup_versions (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_lookup_versions_effective ON masterdata.lookup_versions (tenant_id, lookup_id, effective_from, effective_to, id);

CREATE TABLE IF NOT EXISTS masterdata.lookup_option_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  lookup_version_id uuid NOT NULL,
  option_id uuid NOT NULL,
  option_code varchar(120) NOT NULL,
  label_translation_key varchar(240) NOT NULL,
  ordinal integer NOT NULL DEFAULT 0 CHECK (ordinal >= 0),
  replacement_option_id uuid,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_lookup_option_versions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_lookup_option_versions_lookup_version_id_option_code_tenant_id UNIQUE (tenant_id, lookup_version_id, option_code),
  CONSTRAINT uq_masterdata_lookup_option_versions_lookup_version_id_ordinal_tenant_id UNIQUE (tenant_id, lookup_version_id, ordinal),
  checksum VARCHAR(128) NOT NULL,
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (replacement_option_id IS NULL OR replacement_option_id <> option_id),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_lookup_option_versions_tenant ON masterdata.lookup_option_versions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_lookup_option_versions_created_cursor ON masterdata.lookup_option_versions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_lookup_option_versions_updated_cursor ON masterdata.lookup_option_versions (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_lookup_option_versions_effective ON masterdata.lookup_option_versions (tenant_id, lookup_version_id, effective_from, effective_to, id);

CREATE TABLE IF NOT EXISTS masterdata.lookup_hierarchies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  hierarchy_key varchar(120) NOT NULL,
  lookup_id uuid NOT NULL,
  name varchar(300) NOT NULL,
  current_version_id uuid,
  status varchar(24) NOT NULL DEFAULT 'DRAFT',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_lookup_hierarchies_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_lookup_hierarchies_hierarchy_key_lookup_id_tenant_id UNIQUE (tenant_id, lookup_id, hierarchy_key),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_lookup_hierarchies_tenant ON masterdata.lookup_hierarchies (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_lookup_hierarchies_created_cursor ON masterdata.lookup_hierarchies (created_at, id);
CREATE INDEX IF NOT EXISTS idx_lookup_hierarchies_updated_cursor ON masterdata.lookup_hierarchies (updated_at, id);

CREATE TABLE IF NOT EXISTS masterdata.lookup_hierarchy_nodes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  hierarchy_version_id uuid NOT NULL,
  option_id uuid NOT NULL,
  parent_option_id uuid,
  ordinal integer NOT NULL DEFAULT 0 CHECK (ordinal >= 0),
  depth integer NOT NULL DEFAULT 0 CHECK (depth >= 0),
  path_digest varchar(128) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_lookup_hierarchy_nodes_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_lookup_hierarchy_nodes_hierarchy_version_id_option_id_tenant_id UNIQUE (tenant_id, hierarchy_version_id, option_id),
  CONSTRAINT uq_masterdata_lookup_hierarchy_nodes_hierarchy_version_id_ordinal_parent_option_id_tenant_id UNIQUE (tenant_id, hierarchy_version_id, parent_option_id, ordinal),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (parent_option_id IS NULL OR parent_option_id <> option_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_lookup_hierarchy_traversal ON masterdata.lookup_hierarchy_nodes (tenant_id, hierarchy_version_id, parent_option_id, ordinal, id);
CREATE INDEX IF NOT EXISTS idx_lookup_hierarchy_nodes_tenant ON masterdata.lookup_hierarchy_nodes (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_lookup_hierarchy_nodes_created_cursor ON masterdata.lookup_hierarchy_nodes (created_at, id);
CREATE INDEX IF NOT EXISTS idx_lookup_hierarchy_nodes_updated_cursor ON masterdata.lookup_hierarchy_nodes (updated_at, id);

CREATE TABLE IF NOT EXISTS masterdata.unit_dimensions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  dimension_code varchar(40) NOT NULL,
  name varchar(200) NOT NULL,
  base_unit_id uuid,
  status varchar(24) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_unit_dimensions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_unit_dimensions_dimension_code_tenant_id UNIQUE (tenant_id, dimension_code),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_unit_dimensions_tenant ON masterdata.unit_dimensions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_unit_dimensions_created_cursor ON masterdata.unit_dimensions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_unit_dimensions_updated_cursor ON masterdata.unit_dimensions (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_unit_dimensions_base_unit_fk ON masterdata.unit_dimensions (tenant_id, base_unit_id);

CREATE TABLE IF NOT EXISTS masterdata.units_of_measure (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  unit_code varchar(40) NOT NULL,
  name varchar(200) NOT NULL,
  symbol varchar(40) NOT NULL,
  dimension_id uuid NOT NULL,
  scale integer NOT NULL DEFAULT 6 CHECK (scale BETWEEN 0 AND 18),
  effective_from date NOT NULL,
  effective_to date,
  status varchar(24) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_units_of_measure_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_units_of_measure_tenant_id_unit_code UNIQUE (tenant_id, unit_code),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_units_of_measure_tenant ON masterdata.units_of_measure (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_units_of_measure_created_cursor ON masterdata.units_of_measure (created_at, id);
CREATE INDEX IF NOT EXISTS idx_units_of_measure_updated_cursor ON masterdata.units_of_measure (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_units_of_measure_dimension_fk ON masterdata.units_of_measure (tenant_id, dimension_id);
CREATE INDEX IF NOT EXISTS idx_units_of_measure_effective ON masterdata.units_of_measure (tenant_id, dimension_id, effective_from, effective_to, id);

CREATE TABLE IF NOT EXISTS masterdata.unit_conversions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  from_unit_id uuid NOT NULL,
  to_unit_id uuid NOT NULL,
  multiplier numeric(38,18) NOT NULL CHECK (multiplier > 0),
  conversion_offset numeric(38,18) NOT NULL DEFAULT 0,
  precision_scale integer NOT NULL CHECK (precision_scale BETWEEN 0 AND 18),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_unit_conversions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_unit_conversions_effective_from_from_unit_id_tenant_id_to_unit_id UNIQUE (tenant_id, from_unit_id, to_unit_id, effective_from),
  checksum VARCHAR(128) NOT NULL,
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (from_unit_id <> to_unit_id),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_unit_conversions_tenant ON masterdata.unit_conversions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_unit_conversions_created_cursor ON masterdata.unit_conversions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_unit_conversions_updated_cursor ON masterdata.unit_conversions (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_unit_conversions_to_fk ON masterdata.unit_conversions (tenant_id, to_unit_id);
CREATE INDEX IF NOT EXISTS idx_unit_conversions_effective ON masterdata.unit_conversions (tenant_id, from_unit_id, to_unit_id, effective_from, effective_to, id);

CREATE TABLE IF NOT EXISTS masterdata.languages (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  language_code varchar(16) NOT NULL,
  iso_639_3_code char(3),
  name varchar(200) NOT NULL,
  native_name varchar(200),
  script_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  status varchar(24) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_languages_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_languages_language_code_tenant_id UNIQUE (tenant_id, language_code),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_languages_tenant ON masterdata.languages (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_languages_created_cursor ON masterdata.languages (created_at, id);
CREATE INDEX IF NOT EXISTS idx_languages_updated_cursor ON masterdata.languages (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_languages_effective ON masterdata.languages (tenant_id, effective_from, effective_to, id);

CREATE TABLE IF NOT EXISTS masterdata.locales (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  locale_tag varchar(35) NOT NULL,
  language_id uuid NOT NULL,
  script_id uuid,
  region_id uuid,
  direction varchar(8) NOT NULL,
  canonical_locale_id uuid,
  effective_from date NOT NULL,
  effective_to date,
  status varchar(24) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_locales_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_locales_locale_tag_tenant_id UNIQUE (tenant_id, locale_tag),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (direction IN ('LTR','RTL')),
  CHECK (canonical_locale_id IS NULL OR canonical_locale_id <> id),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_locales_tenant ON masterdata.locales (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_locales_created_cursor ON masterdata.locales (created_at, id);
CREATE INDEX IF NOT EXISTS idx_locales_updated_cursor ON masterdata.locales (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_locales_language_fk ON masterdata.locales (tenant_id, language_id);
CREATE INDEX IF NOT EXISTS idx_locales_canonical_fk ON masterdata.locales (tenant_id, canonical_locale_id);
CREATE INDEX IF NOT EXISTS idx_locales_effective ON masterdata.locales (tenant_id, effective_from, effective_to, id);

CREATE TABLE IF NOT EXISTS masterdata.time_zones (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  iana_name varchar(100) NOT NULL,
  windows_name varchar(100),
  country_id uuid,
  tzdb_version varchar(40) NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  status varchar(24) NOT NULL DEFAULT 'ACTIVE',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_time_zones_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_time_zones_iana_name_tenant_id UNIQUE (tenant_id, iana_name),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_time_zones_tenant ON masterdata.time_zones (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_time_zones_created_cursor ON masterdata.time_zones (created_at, id);
CREATE INDEX IF NOT EXISTS idx_time_zones_updated_cursor ON masterdata.time_zones (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_time_zones_effective ON masterdata.time_zones (tenant_id, effective_from, effective_to, id);

CREATE TABLE IF NOT EXISTS masterdata.reference_publications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  publication_key varchar(160) NOT NULL,
  domain_code varchar(120) NOT NULL,
  version_number integer NOT NULL CHECK (version_number > 0),
  manifest_checksum varchar(128) NOT NULL,
  workflow_instance_ref varchar(160),
  published_at timestamptz NOT NULL,
  published_by uuid NOT NULL,
  supersedes_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_reference_publications_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_reference_publications_domain_code_tenant_id_version_number UNIQUE (tenant_id, domain_code, version_number),
  CONSTRAINT uq_masterdata_reference_publications_domain_code_manifest_checksum_tenant_id UNIQUE (tenant_id, domain_code, manifest_checksum),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (supersedes_id IS NULL OR supersedes_id <> id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_reference_publication_resolution ON masterdata.reference_publications (tenant_id, domain_code, published_at, id);
CREATE INDEX IF NOT EXISTS idx_reference_publications_tenant ON masterdata.reference_publications (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_reference_publications_created_cursor ON masterdata.reference_publications (created_at, id);
CREATE INDEX IF NOT EXISTS idx_reference_publications_updated_cursor ON masterdata.reference_publications (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_reference_publications_supersedes_fk ON masterdata.reference_publications (tenant_id, supersedes_id);

CREATE TABLE IF NOT EXISTS masterdata.publication_snapshot_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  publication_id uuid NOT NULL,
  resource_type varchar(80) NOT NULL,
  resource_id uuid NOT NULL,
  resource_version bigint NOT NULL CHECK (resource_version > 0),
  resource_checksum varchar(128) NOT NULL,
  ordinal bigint NOT NULL CHECK (ordinal >= 0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_publication_snapshot_items_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_publication_snapshot_items_publication_id_resource_id_resource_type_tenant_id UNIQUE (tenant_id, publication_id, resource_type, resource_id),
  CONSTRAINT uq_masterdata_publication_snapshot_items_ordinal_publication_id_tenant_id UNIQUE (tenant_id, publication_id, ordinal),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_publication_snapshot_items_tenant ON masterdata.publication_snapshot_items (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_publication_snapshot_items_created_cursor ON masterdata.publication_snapshot_items (created_at, id);
CREATE INDEX IF NOT EXISTS idx_publication_snapshot_items_updated_cursor ON masterdata.publication_snapshot_items (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_publication_snapshot_cursor ON masterdata.publication_snapshot_items (tenant_id, publication_id, ordinal, id);

CREATE TABLE IF NOT EXISTS masterdata.import_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  request_key varchar(160) NOT NULL,
  domain_code varchar(120) NOT NULL,
  source_document_ref varchar(160) NOT NULL,
  source_checksum varchar(128) NOT NULL,
  schema_version varchar(40) NOT NULL,
  base_job_ref varchar(160) NOT NULL,
  cursor_json jsonb NOT NULL DEFAULT '{}',
  processed_count bigint NOT NULL DEFAULT 0 CHECK (processed_count >= 0),
  error_count bigint NOT NULL DEFAULT 0 CHECK (error_count >= 0),
  completed_at timestamptz,
  failure_code varchar(80),
  status varchar(24) NOT NULL DEFAULT 'PENDING',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_import_requests_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_import_requests_request_key_tenant_id UNIQUE (tenant_id, request_key),
  CONSTRAINT uq_masterdata_import_requests_domain_code_source_checksum_tenant_id UNIQUE (tenant_id, domain_code, source_checksum),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (jsonb_typeof(cursor_json)='object'),
  CHECK (status IN ('PENDING','VALIDATING','RUNNING','COMPLETED','FAILED','CANCELLED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_import_request_queue ON masterdata.import_requests (tenant_id, status, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_import_requests_tenant ON masterdata.import_requests (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_import_requests_created_cursor ON masterdata.import_requests (created_at, id);
CREATE INDEX IF NOT EXISTS idx_import_requests_updated_cursor ON masterdata.import_requests (updated_at, id);

CREATE TABLE IF NOT EXISTS masterdata.import_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  import_request_id uuid NOT NULL,
  item_number bigint NOT NULL CHECK (item_number > 0),
  source_key varchar(240) NOT NULL,
  source_payload_hash varchar(128) NOT NULL,
  target_resource_id uuid,
  outcome varchar(24) NOT NULL,
  failure_code varchar(80),
  processed_at timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_import_items_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_import_items_import_request_id_item_number_tenant_id UNIQUE (tenant_id, import_request_id, item_number),
  CONSTRAINT uq_masterdata_import_items_import_request_id_source_key_tenant_id UNIQUE (tenant_id, import_request_id, source_key),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (outcome IN ('PENDING','IMPORTED','SKIPPED','REJECTED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_import_items_result ON masterdata.import_items (tenant_id, import_request_id, outcome, item_number);
CREATE INDEX IF NOT EXISTS idx_import_items_tenant ON masterdata.import_items (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_import_items_created_cursor ON masterdata.import_items (created_at, id);
CREATE INDEX IF NOT EXISTS idx_import_items_updated_cursor ON masterdata.import_items (updated_at, id);

CREATE TABLE IF NOT EXISTS masterdata.import_validation_findings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  import_request_id uuid NOT NULL,
  item_id uuid,
  rule_code varchar(120) NOT NULL,
  severity varchar(24) NOT NULL,
  field_path varchar(240),
  details_json jsonb NOT NULL DEFAULT '{}',
  finding_digest varchar(128) NOT NULL,
  resolved_at timestamptz,
  resolution_ref varchar(160),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_import_validation_findings_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_import_validation_findings_finding_digest_import_request_id_tenant_id UNIQUE (tenant_id, import_request_id, finding_digest),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (severity IN ('INFO','WARNING','ERROR','BLOCKING')),
  CHECK (jsonb_typeof(details_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_import_findings_unresolved ON masterdata.import_validation_findings (tenant_id, import_request_id, severity, id) WHERE resolved_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_import_validation_findings_tenant ON masterdata.import_validation_findings (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_import_validation_findings_created_cursor ON masterdata.import_validation_findings (created_at, id);
CREATE INDEX IF NOT EXISTS idx_import_validation_findings_updated_cursor ON masterdata.import_validation_findings (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_import_validation_findings_item_fk ON masterdata.import_validation_findings (tenant_id, item_id);
CREATE INDEX IF NOT EXISTS idx_import_findings_item_resolution ON masterdata.import_validation_findings (tenant_id, item_id, severity, id);

CREATE TABLE IF NOT EXISTS masterdata.consumer_checkpoints (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  consumer_ref varchar(160) NOT NULL,
  domain_code varchar(120) NOT NULL,
  publication_id uuid NOT NULL,
  publication_checksum varchar(128) NOT NULL,
  acknowledged_at timestamptz NOT NULL,
  reconciliation_status varchar(24) NOT NULL,
  reconciliation_digest varchar(128),
  last_error_code varchar(80),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  CONSTRAINT uq_masterdata_consumer_checkpoints_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_masterdata_consumer_checkpoints_consumer_ref_domain_code_tenant_id UNIQUE (tenant_id, consumer_ref, domain_code),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (reconciliation_status IN ('PENDING','MATCHED','DIVERGED','FAILED')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_consumer_checkpoints_tenant ON masterdata.consumer_checkpoints (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_consumer_checkpoints_created_cursor ON masterdata.consumer_checkpoints (created_at, id);
CREATE INDEX IF NOT EXISTS idx_consumer_checkpoints_updated_cursor ON masterdata.consumer_checkpoints (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_consumer_checkpoints_publication_fk ON masterdata.consumer_checkpoints (tenant_id, publication_id);

CREATE TABLE IF NOT EXISTS masterdata.tenant_provisioning_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  provisioning_run_id uuid NOT NULL,
  command_kind varchar(32) NOT NULL,
  source_revision varchar(200) NOT NULL,
  input_digest char(64) NOT NULL,
  status varchar(32) NOT NULL,
  result_digest char(64) NOT NULL,
  result_version bigint NOT NULL CHECK (result_version > 0),
  resource_refs_json jsonb NOT NULL DEFAULT '{}',
  actor_ref varchar(240) NOT NULL,
  CONSTRAINT uq_masterdata_tenant_provisioning_receipts_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_masterdata_tenant_provisioning_receipts_command_kind_source_revision_tenant_id UNIQUE (tenant_id, command_kind, source_revision),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (substring(command_id::text from 15 for 1) = '7'),
  CHECK (substring(provisioning_run_id::text from 15 for 1) = '7'),
  CHECK (jsonb_typeof(resource_refs_json) = 'object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tenant_provisioning_receipts_tenant ON masterdata.tenant_provisioning_receipts (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_tenant_provisioning_receipts_created_cursor ON masterdata.tenant_provisioning_receipts (created_at, id);

CREATE TABLE IF NOT EXISTS masterdata.tenant_default_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_number bigint NOT NULL CHECK (version_number > 0),
  source_revision varchar(200) NOT NULL,
  effective_from timestamptz NOT NULL,
  payload_json jsonb NOT NULL,
  published_at timestamptz NOT NULL,
  actor_ref varchar(240) NOT NULL,
  CONSTRAINT uq_masterdata_tenant_default_versions_tenant_id_version_number UNIQUE (tenant_id, version_number),
  CONSTRAINT uq_masterdata_tenant_default_versions_source_revision_tenant_id UNIQUE (tenant_id, source_revision),
  CONSTRAINT uq_masterdata_tenant_default_versions_checksum_tenant_id UNIQUE (tenant_id, checksum),
  checksum CHAR(64) NOT NULL,
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (jsonb_typeof(payload_json) = 'array'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tenant_default_versions_effective ON masterdata.tenant_default_versions (tenant_id, effective_from, version_number);
CREATE INDEX IF NOT EXISTS idx_tenant_default_versions_created_cursor ON masterdata.tenant_default_versions (created_at, id);

CREATE TABLE IF NOT EXISTS masterdata.workspace_provisioning_publications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_number bigint NOT NULL CHECK (version_number > 0),
  source_revision varchar(200) NOT NULL,
  effective_from timestamptz NOT NULL,
  payload_json jsonb NOT NULL,
  published_at timestamptz NOT NULL,
  actor_ref varchar(240) NOT NULL,
  CONSTRAINT uq_masterdata_workspace_provisioning_publications_tenant_id_version_number UNIQUE (tenant_id, version_number),
  CONSTRAINT uq_masterdata_workspace_provisioning_publications_source_revision_tenant_id UNIQUE (tenant_id, source_revision),
  CONSTRAINT uq_masterdata_workspace_provisioning_publications_checksum_tenant_id UNIQUE (tenant_id, checksum),
  checksum CHAR(64) NOT NULL,
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  CHECK (jsonb_typeof(payload_json) = 'object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_workspace_provisioning_publications_effective ON masterdata.workspace_provisioning_publications (tenant_id, effective_from, version_number);
CREATE INDEX IF NOT EXISTS idx_workspace_provisioning_publications_created_cursor ON masterdata.workspace_provisioning_publications (created_at, id);
