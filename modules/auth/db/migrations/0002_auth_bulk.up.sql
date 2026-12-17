-- Pilot OSS DDL for auth: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE IF NOT EXISTS auth.access_tokens (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid,
  client_id uuid NOT NULL,
  token_hash varchar NOT NULL,
  scope text,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  audience text,
  jti varchar,
  realm_id uuid NOT NULL,
  application_id uuid NOT NULL,
  account_id uuid,
  context_type varchar NOT NULL,
  membership_id uuid,
  application_membership_id uuid,
  deleted_at timestamptz,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((((context_type)::text = 'app'::text) AND (tenant_id IS NULL) AND (membership_id IS NULL) AND (application_membership_id IS NOT NULL) AND (account_id IS NOT NULL)) OR (((context_type)::text = 'tenant'::text) AND (tenant_id IS NOT NULL) AND (membership_id IS NOT NULL) AND (application_membership_id IS NULL) AND (account_id IS NOT NULL)) OR (((context_type)::text = ANY ((ARRAY['platform'::character varying, 'partner'::character varying])::text[])) AND (tenant_id IS NULL) AND (membership_id IS NULL) AND (application_membership_id IS NULL) AND (account_id IS NOT NULL)) OR (((context_type)::text = 'service'::text) AND (membership_id IS NULL) AND (application_membership_id IS NULL)))),
  CHECK (((context_type)::text = ANY ((ARRAY['app'::character varying, 'tenant'::character varying, 'platform'::character varying, 'partner'::character varying, 'service'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_access_tokens_account_id ON auth.access_tokens (account_id);
CREATE INDEX IF NOT EXISTS idx_access_tokens_application_id ON auth.access_tokens (application_id);
CREATE INDEX IF NOT EXISTS idx_access_tokens_client_id ON auth.access_tokens (client_id);
CREATE INDEX IF NOT EXISTS idx_access_tokens_context_type ON auth.access_tokens (context_type);
CREATE INDEX IF NOT EXISTS idx_access_tokens_expires_at ON auth.access_tokens (expires_at);
CREATE INDEX IF NOT EXISTS idx_access_tokens_membership_id ON auth.access_tokens (membership_id);
CREATE INDEX IF NOT EXISTS idx_access_tokens_realm_id ON auth.access_tokens (realm_id);
CREATE INDEX IF NOT EXISTS idx_access_tokens_revoked_at ON auth.access_tokens (revoked_at);
CREATE INDEX IF NOT EXISTS idx_access_tokens_tenant ON auth.access_tokens (tenant_id);
CREATE INDEX IF NOT EXISTS idx_access_tokens_tenant_id ON auth.access_tokens (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_access_tokens_jti ON auth.access_tokens (jti) WHERE (jti IS NOT NULL);
  -- folded unique index uniq_access_tokens_token_hash into constraint uq_auth_access_tokens_token_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_access_tokens_token_hash') THEN ALTER TABLE auth.access_tokens ADD CONSTRAINT uq_auth_access_tokens_token_hash UNIQUE (token_hash); END IF; END $$;
CREATE INDEX IF NOT EXISTS idx_access_tokens_application_membership_id ON auth.access_tokens (application_membership_id);

CREATE TABLE IF NOT EXISTS auth.account_identifiers (
  id uuid PRIMARY KEY,
  account_id uuid NOT NULL,
  display_value_encrypted text NOT NULL,
  identifier_type varchar NOT NULL,
  normalized_hash varchar NOT NULL,
  realm_id uuid NOT NULL,
  recycled_after timestamptz,
  status varchar NOT NULL DEFAULT 'pending'::character varying,
  verified_at timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (((identifier_type)::text = ANY ((ARRAY['email'::character varying, 'phone'::character varying, 'username'::character varying, 'federated'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'verified'::character varying, 'suspended'::character varying, 'retired'::character varying])::text[]))),
  CHECK (identifier_type IN ('email', 'phone', 'username', 'federated')),
  CHECK (status IN ('pending', 'verified', 'suspended', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_account_identifiers_realm_type_hash ON auth.account_identifiers (realm_id, identifier_type, normalized_hash) WHERE deleted_at IS NULL AND status <> 'retired';

CREATE TABLE IF NOT EXISTS auth.api_keys (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid NOT NULL,
  owner_type varchar NOT NULL DEFAULT 'user'::character varying,
  owner_id varchar NOT NULL,
  key_prefix varchar NOT NULL,
  key_hash varchar NOT NULL,
  name varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  scope text NOT NULL DEFAULT ''::text,
  allowed_scopes text NOT NULL DEFAULT ''::text,
  allowed_permissions_json text NOT NULL DEFAULT '[]'::text,
  allowed_audiences_json text NOT NULL DEFAULT '[]'::text,
  expires_at timestamptz,
  revoked_at timestamptz,
  revoked_by varchar,
  revoked_reason text,
  last_used_at timestamptz,
  last_used_ip_hash varchar,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_api_keys_expires_at ON auth.api_keys (expires_at);
CREATE INDEX IF NOT EXISTS idx_api_keys_key_prefix ON auth.api_keys (key_prefix);
CREATE INDEX IF NOT EXISTS idx_api_keys_last_used_at ON auth.api_keys (last_used_at);
CREATE INDEX IF NOT EXISTS idx_api_keys_owner ON auth.api_keys (tenant_id, owner_type, owner_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_revoked_at ON auth.api_keys (revoked_at);
CREATE INDEX IF NOT EXISTS idx_api_keys_tenant_id ON auth.api_keys (tenant_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_tenant_status ON auth.api_keys (tenant_id, status, expires_at);
  -- folded unique index uniq_api_keys_key_hash into constraint uq_auth_api_keys_key_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_api_keys_key_hash') THEN ALTER TABLE auth.api_keys ADD CONSTRAINT uq_auth_api_keys_key_hash UNIQUE (key_hash); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.app_custom_permission_definitions (
  id uuid PRIMARY KEY,
  app_id uuid NOT NULL,
  permission text NOT NULL,
  created_by text NOT NULL DEFAULT 'system'::text,
  updated_by text NOT NULL DEFAULT 'system'::text,
  CONSTRAINT uq_auth_app_custom_permission_definitions_legacy_key UNIQUE (app_id, permission),
  CHECK ((permission = lower(TRIM(BOTH FROM permission)))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_app_custom_permission_definitions_app_id ON auth.app_custom_permission_definitions (app_id);
CREATE INDEX IF NOT EXISTS idx_app_custom_permission_definitions_created_at ON auth.app_custom_permission_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_app_custom_permission_definitions_updated_at ON auth.app_custom_permission_definitions (updated_at);

CREATE TABLE IF NOT EXISTS auth.app_module_entitlements (
  id uuid PRIMARY KEY,
  app_id uuid NOT NULL,
  module_key text NOT NULL,
  status text NOT NULL DEFAULT 'enabled'::text,
  enabled_at timestamptz,
  disabled_at timestamptz,
  updated_by text NOT NULL DEFAULT 'system'::text,
  CONSTRAINT uq_auth_app_module_entitlements_legacy_key UNIQUE (app_id, module_key),
  CHECK ((status = ANY (ARRAY['enabled'::text, 'disabled'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_app_module_entitlements_app_id ON auth.app_module_entitlements (app_id);
CREATE INDEX IF NOT EXISTS idx_app_module_entitlements_module_key ON auth.app_module_entitlements (module_key);
CREATE INDEX IF NOT EXISTS idx_app_module_entitlements_status ON auth.app_module_entitlements (status);
CREATE INDEX IF NOT EXISTS idx_app_module_entitlements_updated_at ON auth.app_module_entitlements (updated_at);

CREATE TABLE IF NOT EXISTS auth.applications (
  id uuid PRIMARY KEY,
  default_tenant_id uuid,
  description text,
  name varchar NOT NULL,
  partner_id uuid,
  permission_catalog_version varchar NOT NULL DEFAULT ''::character varying,
  permission_claim_format varchar NOT NULL DEFAULT 'strings'::character varying,
  permission_enforcement_mode varchar NOT NULL DEFAULT 'module_enforced'::character varying,
  permission_grant_mode varchar NOT NULL DEFAULT 'exact_only'::character varying,
  published_policy_digest varchar NOT NULL DEFAULT ''::character varying,
  published_policy_version varchar NOT NULL DEFAULT ''::character varying,
  realm_id uuid NOT NULL,
  signup_mode varchar NOT NULL DEFAULT 'authorized'::character varying,
  signup_roles jsonb NOT NULL DEFAULT '[]'::jsonb,
  slug varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'provisioning'::character varying,
  workspace_mode varchar NOT NULL DEFAULT 'multitenant'::character varying,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (((partner_id IS NOT NULL) OR ((status)::text = ANY ((ARRAY['provisioning'::character varying, 'active'::character varying, 'suspended'::character varying, 'retired'::character varying])::text[])))),
  CHECK (((permission_claim_format)::text = ANY ((ARRAY['strings'::character varying, 'bitset'::character varying])::text[]))),
  CHECK (((permission_enforcement_mode)::text = ANY ((ARRAY['catalog_only'::character varying, 'module_enforced'::character varying])::text[]))),
  CHECK (((permission_grant_mode)::text = ANY ((ARRAY['exact_only'::character varying, 'bounded_wildcards'::character varying])::text[]))),
  CHECK (((signup_mode)::text = ANY ((ARRAY['disabled'::character varying, 'invitation'::character varying, 'authorized'::character varying, 'public'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['provisioning'::character varying, 'active'::character varying, 'suspended'::character varying, 'retired'::character varying])::text[]))),
  CHECK (((workspace_mode)::text = ANY ((ARRAY['singletenant'::character varying, 'multitenant'::character varying])::text[]))),
  CHECK ((workspace_mode = 'multitenant' AND default_tenant_id IS NULL) OR (workspace_mode = 'singletenant' AND (status <> 'active' OR default_tenant_id IS NOT NULL))),
  CHECK (permission_claim_format IN ('strings', 'bitset')),
  CHECK (permission_enforcement_mode IN ('catalog_only', 'module_enforced')),
  CHECK (permission_grant_mode IN ('exact_only', 'bounded_wildcards')),
  CHECK (signup_mode IN ('disabled', 'invitation', 'authorized', 'public')),
  CHECK (status IN ('provisioning', 'active', 'suspended', 'retired')),
  CHECK (workspace_mode IN ('singletenant', 'multitenant')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_applications_slug ON auth.applications (slug) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.application_memberships (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  account_id uuid NOT NULL,
  status varchar NOT NULL DEFAULT 'invited'::character varying,
  membership_version integer NOT NULL DEFAULT 1,
  invited_at timestamptz,
  accepted_at timestamptz,
  suspended_at timestamptz,
  revoked_at timestamptz,
  expires_at timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (((status)::text = ANY ((ARRAY['invited'::character varying, 'active'::character varying, 'suspended'::character varying, 'revoked'::character varying, 'expired'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_application_memberships_application_account_current ON auth.application_memberships (application_id, account_id) WHERE deleted_at IS NULL AND status IN ('invited','active','suspended');

CREATE TABLE IF NOT EXISTS auth.client_tenant_bindings (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  expires_at timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'suspended'::character varying, 'revoked'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_client_tenant_bindings_client_tenant_current ON auth.client_tenant_bindings (client_id, tenant_id) WHERE deleted_at IS NULL AND status = 'active';

CREATE TABLE IF NOT EXISTS auth.app_identities (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  site_id varchar NOT NULL,
  handle varchar NOT NULL,
  display_name varchar NOT NULL,
  audience varchar NOT NULL,
  resource_server_id uuid NOT NULL,
  api_client_id uuid NOT NULL,
  customer_web_client_id uuid NOT NULL,
  admin_web_client_id uuid NOT NULL,
  mobile_client_id uuid NOT NULL,
  identity_policy jsonb NOT NULL,
  configuration_digest varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'ready'::character varying,
  version bigint NOT NULL DEFAULT 1,
  last_error_code varchar,
  CONSTRAINT uq_auth_app_identities_application_id_handle UNIQUE (application_id, handle),
  CONSTRAINT uq_auth_app_identities_application_id_site_id UNIQUE (application_id, site_id),
  CHECK (((status)::text = ANY ((ARRAY['provisioning'::character varying, 'ready'::character varying, 'failed'::character varying, 'disabled'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_app_identity_created ON auth.app_identities (application_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_auth_app_identity_status ON auth.app_identities (application_id, status, updated_at, id);

CREATE TABLE IF NOT EXISTS auth.app_identity_domains (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  app_identity_id uuid NOT NULL,
  environment_key varchar NOT NULL,
  surface_key varchar NOT NULL,
  hostname varchar NOT NULL,
  origin text NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  CONSTRAINT uq_auth_app_identity_domains_application_id_hostname UNIQUE (application_id, hostname),
  CONSTRAINT uq_auth_app_identity_domains_app_identity_id_application_id_environment_key_surface_key UNIQUE (application_id, app_identity_id, environment_key, surface_key),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'disabled'::character varying])::text[]))),
  CHECK (((surface_key)::text = ANY ((ARRAY['api'::character varying, 'customer_web'::character varying, 'admin_web'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_app_identity_domains_created ON auth.app_identity_domains (application_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_auth_app_identity_domains_identity ON auth.app_identity_domains (application_id, app_identity_id, environment_key);
CREATE INDEX IF NOT EXISTS idx_auth_app_identity_domains_updated ON auth.app_identity_domains (application_id, updated_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_auth_app_identity_domains_hostname_global ON auth.app_identity_domains USING btree (lower((hostname)::text));

CREATE TABLE IF NOT EXISTS auth.app_identity_operations (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  idempotency_key varchar NOT NULL,
  operation varchar NOT NULL,
  request_digest varchar NOT NULL,
  response_payload jsonb NOT NULL,
  CONSTRAINT uq_auth_app_identity_operations_application_id_idempotency_key_operation UNIQUE (application_id, operation, idempotency_key),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_app_identity_operations_created ON auth.app_identity_operations (application_id, created_at, id);

CREATE TABLE IF NOT EXISTS auth.data_sharing_policy_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  allowed_permissions jsonb NOT NULL,
  code varchar NOT NULL,
  default_visibility varchar NOT NULL DEFAULT 'private'::character varying,
  name varchar NOT NULL,
  resource_type varchar NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  sensitivity varchar NOT NULL DEFAULT 'standard'::character varying,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  deleted_at timestamptz,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  CHECK (((default_visibility)::text = ANY ((ARRAY['private'::character varying, 'scope'::character varying, 'explicit'::character varying])::text[]))),
  CHECK (((sensitivity)::text = ANY ((ARRAY['standard'::character varying, 'financial'::character varying, 'restricted'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying, 'archived'::character varying])::text[]))),
  CHECK ((jsonb_typeof(allowed_permissions) = 'array'::text)),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_data_sharing_policy_definitions_default_visibility ON auth.data_sharing_policy_definitions (default_visibility);
CREATE INDEX IF NOT EXISTS idx_auth_data_sharing_policy_definitions_deleted_at ON auth.data_sharing_policy_definitions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_auth_data_sharing_policy_definitions_resource_type ON auth.data_sharing_policy_definitions (resource_type);
CREATE INDEX IF NOT EXISTS idx_auth_data_sharing_policy_definitions_sensitivity ON auth.data_sharing_policy_definitions (sensitivity);
CREATE INDEX IF NOT EXISTS idx_auth_data_sharing_policy_definitions_status ON auth.data_sharing_policy_definitions (status);
CREATE INDEX IF NOT EXISTS idx_auth_data_sharing_policy_definitions_tenant_id ON auth.data_sharing_policy_definitions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_auth_sharing_policy_code ON auth.data_sharing_policy_definitions (code);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_data_sharing_policy_definitions_tenant_id ON auth.data_sharing_policy_definitions (id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_data_sharing_policy_tenant_code_active ON auth.data_sharing_policy_definitions (tenant_id, code) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.legal_entities (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  base_currency varchar NOT NULL,
  code varchar NOT NULL,
  country_code varchar NOT NULL,
  metadata_json jsonb,
  name varchar NOT NULL,
  organization_id text NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  tax_identifier varchar,
  deleted_at timestamptz,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying, 'archived'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_legal_entities_base_currency ON auth.legal_entities (base_currency);
CREATE INDEX IF NOT EXISTS idx_auth_legal_entities_code ON auth.legal_entities (code);
CREATE INDEX IF NOT EXISTS idx_auth_legal_entities_country_code ON auth.legal_entities (country_code);
CREATE INDEX IF NOT EXISTS idx_auth_legal_entities_deleted_at ON auth.legal_entities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_auth_legal_entities_organization_id ON auth.legal_entities (organization_id);
CREATE INDEX IF NOT EXISTS idx_auth_legal_entities_status ON auth.legal_entities (status);
CREATE INDEX IF NOT EXISTS idx_auth_legal_entities_tenant_id ON auth.legal_entities (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_legal_entities_tenant_code_active ON auth.legal_entities (tenant_id, code) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_legal_entities_tenant_id ON auth.legal_entities (id);

CREATE TABLE IF NOT EXISTS auth.organization_unit_relationships (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  relationship_type varchar NOT NULL,
  source_unit_id uuid NOT NULL,
  status varchar NOT NULL DEFAULT 'ACTIVE'::character varying,
  target_unit_id uuid NOT NULL,
  version bigint NOT NULL DEFAULT 0,
  created_by varchar NOT NULL,
  updated_by varchar NOT NULL,
  deleted_at timestamptz,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((relationship_type)::text = ANY ((ARRAY['REPORTS_TO'::character varying, 'FINANCED_BY'::character varying, 'SERVES'::character varying, 'OPERATES_AT'::character varying, 'MANAGED_BY'::character varying, 'SUPPORTED_BY'::character varying, 'PART_OF'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['ACTIVE'::character varying, 'INACTIVE'::character varying])::text[]))),
  CHECK (((effective_to IS NULL) OR (effective_to >= effective_from))),
  CHECK (((source_unit_id)::text <> (target_unit_id)::text)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_organization_unit_relationships_deleted_at ON auth.organization_unit_relationships (deleted_at);
CREATE INDEX IF NOT EXISTS idx_auth_organization_unit_relationships_source_unit_id ON auth.organization_unit_relationships (source_unit_id);
CREATE INDEX IF NOT EXISTS idx_auth_organization_unit_relationships_status ON auth.organization_unit_relationships (status);
CREATE INDEX IF NOT EXISTS idx_auth_organization_unit_relationships_target_unit_id ON auth.organization_unit_relationships (target_unit_id);
CREATE INDEX IF NOT EXISTS idx_auth_organization_unit_relationships_tenant_id ON auth.organization_unit_relationships (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_auth_unit_relationship ON auth.organization_unit_relationships (tenant_id, source_unit_id, target_unit_id, relationship_type, effective_from);

CREATE TABLE IF NOT EXISTS auth.organizational_units (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar NOT NULL,
  legal_entity_id text,
  metadata_json jsonb,
  name varchar NOT NULL,
  organization_id text NOT NULL,
  parent_unit_id text,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  unit_type varchar NOT NULL,
  deleted_at timestamptz,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  description text,
  effective_from date NOT NULL,
  effective_to date,
  hierarchy_level integer NOT NULL DEFAULT 0,
  hierarchy_path varchar,
  sort_order integer NOT NULL DEFAULT 0,
  version bigint NOT NULL DEFAULT 0,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((effective_to IS NULL) OR (effective_to >= effective_from))),
  CHECK (((parent_unit_id IS NULL) OR (parent_unit_id <> (id)::text))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying, 'archived'::character varying])::text[]))),
  CHECK (((unit_type)::text = ANY ((ARRAY['business_unit'::character varying, 'division'::character varying, 'branch'::character varying, 'department'::character varying, 'warehouse'::character varying, 'project'::character varying, 'cost_center'::character varying, 'shared_service'::character varying, 'other'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_code ON auth.organizational_units (code);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_deleted_at ON auth.organizational_units (deleted_at);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_effective_from ON auth.organizational_units (effective_from);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_effective_to ON auth.organizational_units (effective_to);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_legal_entity_id ON auth.organizational_units (legal_entity_id);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_organization_id ON auth.organizational_units (organization_id);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_parent_unit_id ON auth.organizational_units (parent_unit_id);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_status ON auth.organizational_units (status);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_tenant_id ON auth.organizational_units (tenant_id);
CREATE INDEX IF NOT EXISTS idx_auth_organizational_units_unit_type ON auth.organizational_units (unit_type);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_organizational_units_tenant_code_active ON auth.organizational_units (tenant_id, code) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_organizational_units_tenant_id ON auth.organizational_units (id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_auth_organizational_unit_code ON auth.organizational_units (tenant_id, organization_id, code) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.organizations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar NOT NULL,
  hierarchy_version bigint NOT NULL DEFAULT 1,
  metadata_json jsonb,
  name varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  deleted_at timestamptz,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying, 'archived'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_organizations_code ON auth.organizations (code);
CREATE INDEX IF NOT EXISTS idx_auth_organizations_deleted_at ON auth.organizations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_auth_organizations_status ON auth.organizations (status);
CREATE INDEX IF NOT EXISTS idx_auth_organizations_tenant_id ON auth.organizations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_organizations_id_tenant ON auth.organizations (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_organizations_tenant_code_active ON auth.organizations (tenant_id, code) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_organizations_tenant_id ON auth.organizations (id);

CREATE TABLE IF NOT EXISTS auth.review_event_dead_letters (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provisioning_run_id uuid NOT NULL,
  source_event_id text NOT NULL,
  workflow_instance_id uuid NOT NULL,
  payload_sha256 character(64) NOT NULL,
  attempt_count integer NOT NULL,
  failure_code varchar NOT NULL,
  failed_at timestamptz NOT NULL,
  CONSTRAINT uq_auth_review_event_dead_letters_source_event_id UNIQUE (source_event_id),
  CHECK ((attempt_count > 0)),
  CHECK ((SUBSTRING((id)::text FROM 15 FOR 1) = '7')),
  CHECK ((payload_sha256 ~ '^[0-9a-f]{64}$'::text)),
  CHECK ((SUBSTRING((provisioning_run_id)::text FROM 15 FOR 1) = '7')),
  CHECK ((SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7')),
  CHECK ((SUBSTRING((workflow_instance_id)::text FROM 15 FOR 1) = '7')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_review_dead_letters_created_at ON auth.review_event_dead_letters (created_at);
CREATE INDEX IF NOT EXISTS idx_auth_review_dead_letters_failed_at ON auth.review_event_dead_letters (failed_at);
CREATE INDEX IF NOT EXISTS idx_auth_review_dead_letters_run ON auth.review_event_dead_letters (provisioning_run_id);
CREATE INDEX IF NOT EXISTS idx_auth_review_dead_letters_tenant_run ON auth.review_event_dead_letters (tenant_id, provisioning_run_id);

CREATE TABLE IF NOT EXISTS auth.saga_commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  event_id varchar NOT NULL,
  run_id uuid NOT NULL,
  command_type varchar NOT NULL,
  command_digest varchar NOT NULL DEFAULT ''::character varying,
  CONSTRAINT auth_saga_commands_tenant_id_event_id_key UNIQUE (tenant_id, event_id),
  CHECK ((SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_saga_commands_created ON auth.saga_commands (created_at);
CREATE INDEX IF NOT EXISTS idx_auth_saga_commands_run_id ON auth.saga_commands (run_id);
CREATE INDEX IF NOT EXISTS idx_auth_saga_commands_tenant ON auth.saga_commands (tenant_id);

CREATE TABLE IF NOT EXISTS auth.saga_history (
  id uuid PRIMARY KEY,
  sequence_id bigint NOT NULL,
  tenant_id uuid NOT NULL,
  run_id uuid NOT NULL,
  step_key varchar NOT NULL DEFAULT ''::character varying,
  event_type varchar NOT NULL,
  data jsonb NOT NULL DEFAULT '{}'::jsonb,
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_auth_saga_history_legacy_key UNIQUE (sequence_id),
  CHECK ((SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_saga_history_run ON auth.saga_history (tenant_id, run_id, sequence_id);
CREATE INDEX IF NOT EXISTS idx_auth_saga_history_run_id ON auth.saga_history (run_id);

CREATE TABLE IF NOT EXISTS auth.saga_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  definition_name varchar NOT NULL,
  definition_version integer NOT NULL,
  business_key varchar NOT NULL,
  idempotency_key varchar NOT NULL,
  actor_id varchar NOT NULL DEFAULT ''::character varying,
  status varchar NOT NULL,
  input jsonb NOT NULL DEFAULT '{}'::jsonb,
  output jsonb NOT NULL DEFAULT '{}'::jsonb,
  error_code varchar NOT NULL DEFAULT ''::character varying,
  error_message varchar NOT NULL DEFAULT ''::character varying,
  revision bigint NOT NULL DEFAULT 1,
  CONSTRAINT auth_saga_runs_tenant_id_idempotency_key_key UNIQUE (tenant_id, idempotency_key),
  CHECK ((SUBSTRING((id)::text FROM 15 FOR 1) = '7')),
  CHECK ((SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_saga_runs_created ON auth.saga_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_auth_saga_runs_status ON auth.saga_runs (status, updated_at);
CREATE INDEX IF NOT EXISTS idx_auth_saga_runs_tenant ON auth.saga_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_auth_saga_runs_updated ON auth.saga_runs (updated_at);

CREATE TABLE IF NOT EXISTS auth.saga_steps (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_id uuid NOT NULL,
  step_index integer NOT NULL,
  step_key varchar NOT NULL,
  handler varchar NOT NULL,
  compensates boolean NOT NULL DEFAULT false,
  max_attempts integer NOT NULL DEFAULT 8,
  timeout_nanos bigint NOT NULL DEFAULT 0,
  retry_backoff jsonb NOT NULL DEFAULT '[]'::jsonb,
  status varchar NOT NULL,
  work_kind varchar NOT NULL,
  attempt integer NOT NULL DEFAULT 0,
  output jsonb NOT NULL DEFAULT '{}'::jsonb,
  signal jsonb NOT NULL DEFAULT '{}'::jsonb,
  wait_key varchar NOT NULL DEFAULT ''::character varying,
  lease_owner varchar NOT NULL DEFAULT ''::character varying,
  lease_until timestamptz,
  available_at timestamptz NOT NULL,
  error_code varchar NOT NULL DEFAULT ''::character varying,
  error_message varchar NOT NULL DEFAULT ''::character varying,
  wait_correlation_key varchar NOT NULL DEFAULT ''::character varying,
  wait_event_type varchar NOT NULL DEFAULT ''::character varying,
  wait_event_version integer NOT NULL DEFAULT 0,
  wait_expected_digest varchar NOT NULL DEFAULT ''::character varying,
  wait_deadline timestamptz,
  wait_checkpoint jsonb NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT auth_saga_steps_tenant_id_run_id_step_key_key UNIQUE (tenant_id, run_id, step_key),
  CHECK ((SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_saga_steps_claim ON auth.saga_steps (status, available_at, lease_until);
CREATE INDEX IF NOT EXISTS idx_auth_saga_steps_created ON auth.saga_steps (created_at);
CREATE INDEX IF NOT EXISTS idx_auth_saga_steps_run_id ON auth.saga_steps (run_id);
CREATE INDEX IF NOT EXISTS idx_auth_saga_steps_tenant ON auth.saga_steps (tenant_id);
CREATE INDEX IF NOT EXISTS idx_auth_saga_steps_updated ON auth.saga_steps (updated_at);
CREATE INDEX IF NOT EXISTS idx_auth_saga_steps_wait ON auth.saga_steps (tenant_id, wait_key) WHERE ((status)::text = 'waiting_event'::text);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_saga_steps_external_wait ON auth.saga_steps (tenant_id, run_id, step_key) WHERE ((status)::text = 'waiting_external'::text);

CREATE TABLE IF NOT EXISTS auth.scope_hierarchy_closure (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  ancestor_node_id text NOT NULL,
  depth integer NOT NULL,
  descendant_node_id text NOT NULL,
  hierarchy_version bigint NOT NULL,
  deleted_at timestamptz,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_scope_hierarchy_closure_ancestor_node_id ON auth.scope_hierarchy_closure (ancestor_node_id);
CREATE INDEX IF NOT EXISTS idx_auth_scope_hierarchy_closure_deleted_at ON auth.scope_hierarchy_closure (deleted_at);
CREATE INDEX IF NOT EXISTS idx_auth_scope_hierarchy_closure_descendant_node_id ON auth.scope_hierarchy_closure (descendant_node_id);
CREATE INDEX IF NOT EXISTS idx_auth_scope_hierarchy_closure_hierarchy_version ON auth.scope_hierarchy_closure (hierarchy_version);
CREATE INDEX IF NOT EXISTS idx_auth_scope_hierarchy_closure_tenant_id ON auth.scope_hierarchy_closure (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_scope_hierarchy_closure_path_active ON auth.scope_hierarchy_closure (tenant_id, ancestor_node_id, descendant_node_id, hierarchy_version) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_scope_hierarchy_closure_tenant_id ON auth.scope_hierarchy_closure (id);

CREATE TABLE IF NOT EXISTS auth.scope_nodes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  hierarchy_version bigint NOT NULL DEFAULT 1,
  label varchar NOT NULL,
  parent_node_id text,
  scope_id uuid NOT NULL,
  scope_type varchar NOT NULL,
  source_module varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  deleted_at timestamptz,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((scope_type)::text = ANY ((ARRAY['tenant'::character varying, 'organization'::character varying, 'legal_entity'::character varying, 'business_unit'::character varying, 'branch'::character varying, 'department'::character varying, 'warehouse'::character varying, 'project'::character varying, 'cost_center'::character varying, 'shared_service'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying, 'archived'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_scope_nodes_deleted_at ON auth.scope_nodes (deleted_at);
CREATE INDEX IF NOT EXISTS idx_auth_scope_nodes_hierarchy_version ON auth.scope_nodes (hierarchy_version);
CREATE INDEX IF NOT EXISTS idx_auth_scope_nodes_parent_node_id ON auth.scope_nodes (parent_node_id);
CREATE INDEX IF NOT EXISTS idx_auth_scope_nodes_scope_id ON auth.scope_nodes (scope_id);
CREATE INDEX IF NOT EXISTS idx_auth_scope_nodes_scope_type ON auth.scope_nodes (scope_type);
CREATE INDEX IF NOT EXISTS idx_auth_scope_nodes_source_module ON auth.scope_nodes (source_module);
CREATE INDEX IF NOT EXISTS idx_auth_scope_nodes_status ON auth.scope_nodes (status);
CREATE INDEX IF NOT EXISTS idx_auth_scope_nodes_tenant_id ON auth.scope_nodes (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_scope_nodes_tenant_id ON auth.scope_nodes (id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_scope_nodes_tenant_scope_active ON auth.scope_nodes (tenant_id, scope_type, scope_id) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.tenant_regional_settings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  default_country_code varchar,
  default_currency_code varchar,
  default_locale varchar NOT NULL DEFAULT 'en'::character varying,
  enabled_country_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  enabled_currency_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  enabled_locales jsonb NOT NULL DEFAULT '["en"]'::jsonb,
  time_zone varchar NOT NULL DEFAULT 'UTC'::character varying,
  deleted_at timestamptz,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  CHECK ((jsonb_typeof(enabled_country_codes) = 'array'::text)),
  CHECK ((jsonb_typeof(enabled_currency_codes) = 'array'::text)),
  CHECK ((jsonb_typeof(enabled_locales) = 'array'::text)),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_auth_tenant_regional_settings_deleted_at ON auth.tenant_regional_settings (deleted_at);
CREATE INDEX IF NOT EXISTS idx_auth_tenant_regional_settings_tenant_id ON auth.tenant_regional_settings (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_tenant_regional_settings_active ON auth.tenant_regional_settings (tenant_id) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_auth_tenant_regional_settings_tenant_id ON auth.tenant_regional_settings (id);

CREATE TABLE IF NOT EXISTS auth.authorization_codes (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid,
  client_id uuid NOT NULL,
  code_hash varchar NOT NULL,
  redirect_uri text,
  scope text,
  nonce varchar,
  code_challenge varchar,
  code_challenge_method varchar,
  expires_at timestamptz NOT NULL,
  consumed_at timestamptz,
  audience text,
  scope_snapshot jsonb,
  auth_time timestamptz,
  acr varchar,
  amr jsonb,
  realm_id uuid NOT NULL,
  application_id uuid NOT NULL,
  account_id uuid NOT NULL,
  context_type varchar NOT NULL,
  membership_id uuid,
  application_membership_id uuid,
  deleted_at timestamptz,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((code_challenge_method)::text = 'S256'::text)),
  CHECK (((((context_type)::text = 'app'::text) AND (tenant_id IS NULL) AND (membership_id IS NULL) AND (application_membership_id IS NOT NULL)) OR (((context_type)::text = 'tenant'::text) AND (tenant_id IS NOT NULL) AND (membership_id IS NOT NULL) AND (application_membership_id IS NULL)))),
  CHECK (((context_type)::text = ANY ((ARRAY['app'::character varying, 'tenant'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_account_id ON auth.authorization_codes (account_id);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_application_id ON auth.authorization_codes (application_id);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_client_id ON auth.authorization_codes (client_id);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_consumed_at ON auth.authorization_codes (consumed_at);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_context_type ON auth.authorization_codes (context_type);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_expires_at ON auth.authorization_codes (expires_at);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_membership_id ON auth.authorization_codes (membership_id);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_realm_id ON auth.authorization_codes (realm_id);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_tenant ON auth.authorization_codes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_tenant_id ON auth.authorization_codes (tenant_id);
  -- folded unique index uniq_authorization_codes_code_hash into constraint uq_auth_authorization_codes_code_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_authorization_codes_code_hash') THEN ALTER TABLE auth.authorization_codes ADD CONSTRAINT uq_auth_authorization_codes_code_hash UNIQUE (code_hash); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_authorization_codes_tenant_hash ON auth.authorization_codes (tenant_id, code_hash);
CREATE INDEX IF NOT EXISTS idx_authorization_codes_application_membership_id ON auth.authorization_codes (application_membership_id);

CREATE TABLE IF NOT EXISTS auth.authorization_scope_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  app_id uuid NOT NULL,
  principal_type varchar NOT NULL,
  principal_id uuid NOT NULL,
  authorization_version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_auth_authorization_scope_versions_legacy_key UNIQUE (tenant_id, app_id, principal_type, principal_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_authorization_scope_versions_tenant ON auth.authorization_scope_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_authorization_scope_versions_updated ON auth.authorization_scope_versions (updated_at);

CREATE TABLE IF NOT EXISTS auth.blocked_identifiers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  identifier_type varchar NOT NULL,
  identifier_hash varchar NOT NULL,
  reason text NOT NULL,
  source varchar NOT NULL,
  blocked_at timestamptz NOT NULL DEFAULT now(),
  blocked_until timestamptz,
  unblocked_at timestamptz,
  created_by varchar,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_blocked_identifiers_lookup ON auth.blocked_identifiers (tenant_id, identifier_type, identifier_hash, blocked_until) WHERE (unblocked_at IS NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_blocked_identifiers_active ON auth.blocked_identifiers (tenant_id, identifier_type, identifier_hash) WHERE (unblocked_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.brand_assets (
  id uuid PRIMARY KEY,
  scope_type text NOT NULL,
  scope_ref text NOT NULL,
  kind text NOT NULL,
  storage_key text NOT NULL,
  media_type text NOT NULL,
  content_hash text NOT NULL,
  size_bytes bigint NOT NULL,
  status text NOT NULL DEFAULT 'draft'::text,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  CONSTRAINT uq_auth_brand_assets_storage_key UNIQUE (storage_key),
  CHECK ((kind = ANY (ARRAY['logo_light'::text, 'logo_dark'::text, 'favicon'::text]))),
  CHECK ((scope_type = ANY (ARRAY['platform'::text, 'app'::text, 'partner'::text, 'tenant'::text]))),
  CHECK ((size_bytes > 0)),
  CHECK ((status = ANY (ARRAY['draft'::text, 'published'::text, 'deleted'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS brand_assets_scope_idx ON auth.brand_assets (scope_type, scope_ref, status);

CREATE TABLE IF NOT EXISTS auth.brand_base_domains (
  id uuid PRIMARY KEY,
  scope_type text NOT NULL,
  scope_ref text NOT NULL,
  base_domain text NOT NULL,
  status text NOT NULL DEFAULT 'pending_verification'::text,
  verification_token_hash text NOT NULL,
  wildcard_ready boolean NOT NULL DEFAULT false,
  verified_at timestamptz,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  dns_failure_count integer NOT NULL DEFAULT 0,
  last_dns_checked_at timestamptz,
  CONSTRAINT uq_auth_brand_base_domains_base_domain UNIQUE (base_domain),
  CONSTRAINT uq_auth_brand_base_domains_base_domain_scope_ref_scope_type UNIQUE (scope_type, scope_ref, base_domain),
  CHECK ((scope_type = ANY (ARRAY['platform'::text, 'app'::text, 'partner'::text]))),
  CHECK ((status = ANY (ARRAY['pending_verification'::text, 'verified'::text, 'suspended_dns'::text, 'disabled'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_brand_base_domains_dns_reconcile ON auth.brand_base_domains (status, last_dns_checked_at) WHERE (status = ANY (ARRAY['pending_verification'::text, 'verified'::text, 'suspended_dns'::text]));

CREATE TABLE IF NOT EXISTS auth.brand_profile_versions (
  id uuid PRIMARY KEY,
  profile_id uuid NOT NULL,
  version bigint NOT NULL,
  state text NOT NULL,
  company_name text NOT NULL DEFAULT ''::text,
  primary_color text NOT NULL DEFAULT ''::text,
  secondary_color text NOT NULL DEFAULT ''::text,
  accent_color text NOT NULL DEFAULT ''::text,
  logo_light_asset_id uuid,
  logo_dark_asset_id uuid,
  favicon_asset_id uuid,
  published_at timestamptz,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  CONSTRAINT uq_auth_brand_profile_versions_profile_id_version UNIQUE (profile_id, version),
  CHECK ((state = ANY (ARRAY['draft'::text, 'published'::text, 'superseded'::text]))),
  CHECK ((version > 0)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS brand_profile_versions_profile_state_idx ON auth.brand_profile_versions (profile_id, state, version);

CREATE TABLE IF NOT EXISTS auth.brand_profiles (
  id uuid PRIMARY KEY,
  scope_type text NOT NULL,
  scope_ref text NOT NULL,
  draft_version_id uuid,
  published_version_id uuid,
  created_by text NOT NULL,
  updated_by text NOT NULL,
  CONSTRAINT uq_auth_brand_profiles_scope_ref_scope_type UNIQUE (scope_type, scope_ref),
  CHECK ((scope_type = ANY (ARRAY['platform'::text, 'app'::text, 'partner'::text, 'tenant'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS brand_profiles_scope_idx ON auth.brand_profiles (scope_type, scope_ref);

CREATE TABLE IF NOT EXISTS auth.breached_credential_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  user_id uuid NOT NULL,
  connection_id uuid,
  detected_at timestamptz NOT NULL DEFAULT now(),
  provider_reference varchar,
  resolution_status varchar NOT NULL DEFAULT 'open'::character varying,
  resolved_at timestamptz,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((resolution_status)::text = ANY ((ARRAY['open'::character varying, 'notified'::character varying, 'credentials_revoked'::character varying, 'resolved'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_breached_credential_events_user ON auth.breached_credential_events (tenant_id, user_id, resolution_status, detected_at);

CREATE TABLE IF NOT EXISTS auth.client_grant_scopes (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  client_grant_id uuid NOT NULL,
  resource_server_scope_id uuid NOT NULL,
  created_by varchar,
  CONSTRAINT uq_auth_client_grant_scopes_legacy_key UNIQUE (client_grant_id, resource_server_scope_id),
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.client_grant_types (
  id uuid PRIMARY KEY,
  client_id uuid NOT NULL,
  application_id uuid NOT NULL,
  grant_type varchar NOT NULL,
  CONSTRAINT uq_auth_client_grant_types_legacy_key UNIQUE (client_id, grant_type),
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.client_grants (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  resource_server_id uuid NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  created_by varchar,
  updated_by varchar,
  revoked_at timestamptz,
  revoked_by varchar,
  CONSTRAINT uq_auth_client_grants_application_id_client_id_resource_server_id UNIQUE (application_id, client_id, resource_server_id),
  CONSTRAINT uq_client_grants_id_tenant UNIQUE (id, application_id),
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'revoked'::character varying, 'disabled'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.client_logout_uris (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  logout_uri text NOT NULL,
  created_by varchar,
  CONSTRAINT uq_auth_client_logout_uris_application_id_client_id_logout_uri UNIQUE (application_id, client_id, logout_uri),
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.client_redirect_uris (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  redirect_uri text NOT NULL,
  uri_type varchar NOT NULL DEFAULT 'callback'::character varying,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  created_by varchar,
  CONSTRAINT uq_auth_client_redirect_uris_application_id_client_id_redirect_uri UNIQUE (application_id, client_id, redirect_uri),
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.client_scopes (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  scope_id uuid NOT NULL,
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_client_scopes_client_id ON auth.client_scopes (client_id);
CREATE INDEX IF NOT EXISTS idx_client_scopes_scope_id ON auth.client_scopes (scope_id);
CREATE INDEX IF NOT EXISTS idx_client_scopes_application_id ON auth.client_scopes (application_id);

CREATE TABLE IF NOT EXISTS auth.client_secrets (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  secret_prefix varchar NOT NULL,
  secret_hash varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  activated_at timestamptz NOT NULL DEFAULT now(),
  retiring_at timestamptz,
  revoked_at timestamptz,
  expires_at timestamptz,
  created_by varchar,
  revoked_by varchar,
  updated_by varchar,
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_client_secrets_client_status ON auth.client_secrets (application_id, client_id, status, expires_at);
CREATE INDEX IF NOT EXISTS idx_client_secrets_created_at ON auth.client_secrets (created_at);
CREATE INDEX IF NOT EXISTS idx_client_secrets_prefix ON auth.client_secrets (secret_prefix);
CREATE INDEX IF NOT EXISTS idx_client_secrets_updated_at ON auth.client_secrets (updated_at);
  -- folded unique index uniq_client_secrets_secret_hash into constraint uq_auth_client_secrets_secret_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_client_secrets_secret_hash') THEN ALTER TABLE auth.client_secrets ADD CONSTRAINT uq_auth_client_secrets_secret_hash UNIQUE (secret_hash); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.client_settings (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  settings jsonb NOT NULL DEFAULT '{}'::jsonb,
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_client_settings_client_created_desc ON auth.client_settings (client_id, created_at);
CREATE INDEX IF NOT EXISTS idx_client_settings_client_id ON auth.client_settings (client_id);
CREATE INDEX IF NOT EXISTS idx_client_settings_application_id ON auth.client_settings (application_id);
CREATE INDEX IF NOT EXISTS idx_client_settingss_client_id ON auth.client_settings (client_id);
CREATE INDEX IF NOT EXISTS idx_client_settingss_created_at ON auth.client_settings (created_at);
CREATE INDEX IF NOT EXISTS idx_client_settingss_application_id ON auth.client_settings (application_id);
CREATE INDEX IF NOT EXISTS idx_client_settingss_updated_at ON auth.client_settings (updated_at);

CREATE TABLE IF NOT EXISTS auth.client_web_origins (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  origin text NOT NULL,
  created_by varchar,
  CONSTRAINT uq_auth_client_web_origins_application_id_client_id_origin UNIQUE (application_id, client_id, origin),
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.clients (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  application_id uuid NOT NULL,
  name varchar NOT NULL,
  secret_hash varchar NOT NULL,
  redirect_uris text,
  grant_types text,
  default_scopes text,
  signing_alg varchar NOT NULL DEFAULT 'RS256'::character varying,
  key_id varchar,
  hmac_secret text,
  public_key_pem text,
  private_key_pem text,
  confidential boolean NOT NULL DEFAULT true,
  disabled boolean NOT NULL DEFAULT false,
  require_pkce boolean NOT NULL DEFAULT true,
  allow_refresh boolean NOT NULL DEFAULT true,
  mobile_login_mode varchar NOT NULL DEFAULT 'disabled'::character varying,
  secret_rotated_at timestamptz,
  client_type varchar NOT NULL DEFAULT 'regular_web'::character varying,
  application_type varchar NOT NULL DEFAULT 'web'::character varying,
  token_endpoint_auth_method varchar NOT NULL DEFAULT 'client_secret_post'::character varying,
  id_token_signing_alg varchar NOT NULL DEFAULT 'RS256'::character varying,
  access_token_signing_alg varchar NOT NULL DEFAULT 'RS256'::character varying,
  require_par boolean NOT NULL DEFAULT false,
  require_dpop boolean NOT NULL DEFAULT false,
  refresh_token_rotation_type varchar NOT NULL DEFAULT 'rotating'::character varying,
  refresh_token_reuse_interval_seconds integer NOT NULL DEFAULT 0,
  access_token_lifetime_seconds integer NOT NULL DEFAULT 3600,
  id_token_lifetime_seconds integer NOT NULL DEFAULT 3600,
  authorization_code_lifetime_seconds integer NOT NULL DEFAULT 300,
  session_lifetime_seconds integer NOT NULL DEFAULT 86400,
  idle_session_lifetime_seconds integer NOT NULL DEFAULT 3600,
  organization_usage varchar NOT NULL DEFAULT 'deny'::character varying,
  organization_require_behavior varchar NOT NULL DEFAULT 'never'::character varying,
  first_party boolean NOT NULL DEFAULT false,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((application_type)::text = ANY ((ARRAY['web'::character varying, 'native'::character varying])::text[]))) NOT VALID,
  CHECK (((refresh_token_reuse_interval_seconds >= 0) AND (access_token_lifetime_seconds > 0) AND (id_token_lifetime_seconds > 0) AND (authorization_code_lifetime_seconds > 0) AND (session_lifetime_seconds > 0) AND (idle_session_lifetime_seconds > 0) AND (idle_session_lifetime_seconds <= session_lifetime_seconds))) NOT VALID,
  CHECK (((organization_require_behavior)::text = ANY ((ARRAY['never'::character varying, 'when_present'::character varying, 'always'::character varying])::text[]))) NOT VALID,
  CHECK (((organization_usage)::text = ANY ((ARRAY['deny'::character varying, 'allow'::character varying, 'require'::character varying])::text[]))) NOT VALID,
  CHECK (((refresh_token_rotation_type)::text = ANY ((ARRAY['rotating'::character varying, 'non_rotating'::character varying, 'disabled'::character varying])::text[]))) NOT VALID,
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'disabled'::character varying, 'archived'::character varying])::text[]))) NOT VALID,
  CHECK (((token_endpoint_auth_method)::text = ANY ((ARRAY['none'::character varying, 'client_secret_basic'::character varying, 'client_secret_post'::character varying, 'private_key_jwt'::character varying])::text[]))) NOT VALID,
  CHECK (((client_type)::text = ANY ((ARRAY['regular_web'::character varying, 'spa'::character varying, 'native'::character varying, 'machine_to_machine'::character varying, 'device'::character varying])::text[]))) NOT VALID,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_clients_key_id ON auth.clients (key_id);
CREATE INDEX IF NOT EXISTS idx_clients_application_id ON auth.clients (application_id);
CREATE INDEX IF NOT EXISTS idx_clients_tenant_status_type ON auth.clients (application_id, status, client_type, created_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_clients_id_tenant ON auth.clients (id, application_id);

CREATE TABLE IF NOT EXISTS auth.connection_clients (
  id uuid PRIMARY KEY,
  connection_id uuid NOT NULL,
  client_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  is_enabled boolean NOT NULL DEFAULT true,
  created_by varchar,
  CONSTRAINT uq_auth_connection_clients_legacy_key UNIQUE (connection_id, client_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.connection_domains (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  connection_id uuid NOT NULL,
  domain varchar NOT NULL,
  verification_status varchar NOT NULL DEFAULT 'pending'::character varying,
  verification_token_hash varchar,
  verified_at timestamptz,
  CONSTRAINT uq_connection_domains_domain UNIQUE (tenant_id, connection_id, domain),
  CONSTRAINT uq_connection_domains_id_tenant UNIQUE (id, tenant_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((verification_status)::text = ANY ((ARRAY['pending'::character varying, 'verified'::character varying, 'failed'::character varying, 'revoked'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.connections (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar NOT NULL,
  strategy varchar NOT NULL,
  display_name varchar,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  is_domain_connection boolean NOT NULL DEFAULT false,
  show_as_button boolean NOT NULL DEFAULT true,
  configuration_encrypted text,
  configuration_key_reference varchar,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_by varchar,
  updated_by varchar,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_connections_id_tenant UNIQUE (id, tenant_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((configuration_encrypted IS NULL) OR (configuration_key_reference IS NOT NULL))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'disabled'::character varying, 'archived'::character varying])::text[]))),
  CHECK (((strategy)::text = ANY ((ARRAY['database'::character varying, 'google_oauth2'::character varying, 'microsoft'::character varying, 'github'::character varying, 'apple'::character varying, 'oidc'::character varying, 'saml'::character varying, 'ad'::character varying, 'ldap'::character varying, 'email_passwordless'::character varying, 'sms_passwordless'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_connections_tenant_status ON auth.connections (tenant_id, status, strategy, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_connections_name_active ON auth.connections (tenant_id, name) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.consent_grants (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid NOT NULL,
  user_id uuid NOT NULL,
  client_id uuid NOT NULL,
  audience text NOT NULL DEFAULT ''::text,
  scope_hash varchar NOT NULL,
  scopes_json jsonb NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  granted_at timestamptz NOT NULL,
  revoked_at timestamptz,
  revoked_reason text,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_consent_grants_client_user ON auth.consent_grants (tenant_id, client_id, user_id);
CREATE INDEX IF NOT EXISTS idx_consent_grants_created_at ON auth.consent_grants (created_at);
CREATE INDEX IF NOT EXISTS idx_consent_grants_updated_at ON auth.consent_grants (updated_at);
CREATE INDEX IF NOT EXISTS idx_consent_grants_user_status_created ON auth.consent_grants (tenant_id, user_id, status, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_consent_grants_active_unique ON auth.consent_grants (tenant_id, user_id, client_id, audience, scope_hash) WHERE ((status)::text = 'active'::text);

CREATE TABLE IF NOT EXISTS auth.csrf_tokens (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid NOT NULL,
  context_hash varchar NOT NULL,
  token_hash varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_csrf_tokens_created_at ON auth.csrf_tokens (created_at);
CREATE INDEX IF NOT EXISTS idx_csrf_tokens_status_expires ON auth.csrf_tokens (status, expires_at);
CREATE INDEX IF NOT EXISTS idx_csrf_tokens_tenant_id ON auth.csrf_tokens (tenant_id);
CREATE INDEX IF NOT EXISTS idx_csrf_tokens_updated_at ON auth.csrf_tokens (updated_at);
  -- folded unique index uniq_csrf_tokens_context_hash into constraint uq_auth_csrf_tokens_context_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_csrf_tokens_context_hash') THEN ALTER TABLE auth.csrf_tokens ADD CONSTRAINT uq_auth_csrf_tokens_context_hash UNIQUE (context_hash); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.custom_field_registry_definitions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  entity_type varchar NOT NULL,
  code varchar NOT NULL,
  active_version_id uuid,
  status varchar NOT NULL,
  source_event_id uuid NOT NULL,
  source_updated_at timestamptz NOT NULL,
  synced_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uq_custom_field_registry_code UNIQUE (tenant_id, entity_type, code),
  CONSTRAINT uq_custom_field_registry_definition_tenant UNIQUE (id, tenant_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((status)::text = ANY ((ARRAY['DRAFT'::character varying, 'ACTIVE'::character varying, 'INACTIVE'::character varying, 'ARCHIVED'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_custom_field_registry_definitions_tenant ON auth.custom_field_registry_definitions (tenant_id);

CREATE TABLE IF NOT EXISTS auth.custom_field_registry_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  field_definition_id uuid NOT NULL,
  version_number integer NOT NULL,
  data_type varchar NOT NULL,
  lookup_id uuid,
  entity_reference_type varchar,
  value_scope varchar NOT NULL,
  is_multivalued boolean NOT NULL,
  is_sensitive boolean NOT NULL,
  is_encrypted boolean NOT NULL,
  is_searchable boolean NOT NULL,
  is_filterable boolean NOT NULL,
  is_sortable boolean NOT NULL,
  is_unique boolean NOT NULL,
  status varchar NOT NULL,
  checksum varchar NOT NULL,
  effective_from date NOT NULL,
  effective_to date,
  source_event_id uuid NOT NULL,
  source_updated_at timestamptz NOT NULL,
  synced_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT uq_custom_field_registry_version_identity UNIQUE (id, field_definition_id, tenant_id),
  CONSTRAINT uq_custom_field_registry_version_number UNIQUE (tenant_id, field_definition_id, version_number),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((effective_to IS NULL) OR (effective_to > effective_from))),
  CHECK (((value_scope)::text = ANY ((ARRAY['ENTITY'::character varying, 'SUBMISSION'::character varying, 'SECTION_INSTANCE'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['PUBLISHED'::character varying, 'ARCHIVED'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_custom_field_registry_versions_active ON auth.custom_field_registry_versions (tenant_id, field_definition_id, status, effective_from);
CREATE INDEX IF NOT EXISTS idx_custom_field_registry_versions_definition_fk ON auth.custom_field_registry_versions (field_definition_id, tenant_id);

CREATE TABLE IF NOT EXISTS auth.custom_lookup_option_registry (
  id uuid PRIMARY KEY,
  option_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  lookup_id uuid NOT NULL,
  code varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  source_event_id varchar NOT NULL,
  source_updated_at timestamptz NOT NULL,
  synced_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_custom_lookup_option_code UNIQUE (tenant_id, lookup_id, code),
  CONSTRAINT uq_auth_custom_lookup_option_registry_legacy_key UNIQUE (option_id, tenant_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.device_codes (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid NOT NULL,
  client_id uuid NOT NULL,
  device_hash varchar NOT NULL,
  user_code varchar NOT NULL,
  scope text,
  interval_sec integer NOT NULL DEFAULT 5,
  expires_at timestamptz NOT NULL,
  approved_at timestamptz,
  user_id uuid,
  last_polled_at timestamptz,
  audience text,
  status varchar NOT NULL DEFAULT 'pending'::character varying,
  denied_at timestamptz,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_device_codes_approved_at ON auth.device_codes (approved_at);
CREATE INDEX IF NOT EXISTS idx_device_codes_client_id ON auth.device_codes (client_id);
CREATE INDEX IF NOT EXISTS idx_device_codes_denied_at ON auth.device_codes (denied_at);
CREATE INDEX IF NOT EXISTS idx_device_codes_expires_at ON auth.device_codes (expires_at);
CREATE INDEX IF NOT EXISTS idx_device_codes_last_polled_at ON auth.device_codes (last_polled_at);
CREATE INDEX IF NOT EXISTS idx_device_codes_status_expires ON auth.device_codes (status, expires_at);
CREATE INDEX IF NOT EXISTS idx_device_codes_tenant_id ON auth.device_codes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_device_codes_user_id ON auth.device_codes (user_id);
  -- folded unique index uniq_device_codes_device_hash into constraint uq_auth_device_codes_device_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_device_codes_device_hash') THEN ALTER TABLE auth.device_codes ADD CONSTRAINT uq_auth_device_codes_device_hash UNIQUE (device_hash); END IF; END $$;
  -- folded unique index uniq_device_codes_user_code into constraint uq_auth_device_codes_user_code
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_device_codes_user_code') THEN ALTER TABLE auth.device_codes ADD CONSTRAINT uq_auth_device_codes_user_code UNIQUE (user_code); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.identity_realms (
  id uuid PRIMARY KEY,
  configuration_region varchar NOT NULL,
  issuer varchar NOT NULL,
  jwt_signing_alg varchar NOT NULL DEFAULT 'RS256'::character varying,
  name varchar NOT NULL,
  passkey_relying_party_id varchar NOT NULL,
  passkey_relying_party_name varchar NOT NULL,
  published_policy_digest varchar NOT NULL DEFAULT ''::character varying,
  published_policy_version varchar NOT NULL DEFAULT ''::character varying,
  slug varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'provisioning'::character varying,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (((jwt_signing_alg)::text = ANY ((ARRAY['RS256'::character varying, 'ES256'::character varying, 'EdDSA'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['provisioning'::character varying, 'active'::character varying, 'suspended'::character varying, 'retired'::character varying])::text[]))),
  CHECK (jwt_signing_alg IN ('RS256', 'ES256', 'EdDSA')),
  CHECK (status IN ('provisioning', 'active', 'suspended', 'retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_identity_realms_issuer ON auth.identity_realms (issuer) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_identity_realms_slug ON auth.identity_realms (slug) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.ip_risk_states (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  ip_prefix_hash varchar NOT NULL,
  failure_count integer NOT NULL DEFAULT 0,
  risk_score numeric(5,2) NOT NULL DEFAULT 0,
  status varchar NOT NULL DEFAULT 'monitor'::character varying,
  window_started_at timestamptz NOT NULL DEFAULT now(),
  blocked_until timestamptz,
  CONSTRAINT uq_ip_risk_state_prefix UNIQUE (tenant_id, ip_prefix_hash),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((risk_score >= (0)::numeric) AND (risk_score <= (100)::numeric))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.mfa_policies (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid NOT NULL,
  required boolean NOT NULL DEFAULT false,
  allowed_factors_json text NOT NULL DEFAULT '["authy_compatible_totp"]'::text,
  step_up_actions_json text NOT NULL DEFAULT '["mfa.enroll","mfa.recovery_codes","mfa.factor_delete"]'::text,
  CONSTRAINT mfa_policies_tenant_id_key UNIQUE (tenant_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_mfa_policies_created_at ON auth.mfa_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_mfa_policies_tenant_id ON auth.mfa_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_mfa_policies_updated_at ON auth.mfa_policies (updated_at);

CREATE TABLE IF NOT EXISTS auth.module_dependencies (
  id uuid PRIMARY KEY,
  module_key text NOT NULL,
  depends_on_module_key text NOT NULL,
  CONSTRAINT uq_auth_module_dependencies_legacy_key UNIQUE (module_key, depends_on_module_key),
  CHECK ((module_key <> depends_on_module_key)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_module_dependencies_created_at ON auth.module_dependencies (created_at);
CREATE INDEX IF NOT EXISTS idx_module_dependencies_depends_on_module_key ON auth.module_dependencies (depends_on_module_key);
CREATE INDEX IF NOT EXISTS idx_module_dependencies_module_key ON auth.module_dependencies (module_key);

CREATE TABLE IF NOT EXISTS auth.module_entitlement_history (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  app_id uuid NOT NULL,
  module_key text NOT NULL,
  from_status text NOT NULL DEFAULT ''::text,
  to_status text NOT NULL,
  reason text NOT NULL DEFAULT ''::text,
  actor_id text NOT NULL DEFAULT 'system'::text,
  occurred_at timestamptz NOT NULL DEFAULT now(),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_module_entitlement_history_app_id ON auth.module_entitlement_history (app_id);
CREATE INDEX IF NOT EXISTS idx_module_entitlement_history_module_key ON auth.module_entitlement_history (module_key);
CREATE INDEX IF NOT EXISTS idx_module_entitlement_history_occurred_at ON auth.module_entitlement_history (occurred_at);
CREATE INDEX IF NOT EXISTS idx_module_entitlement_history_tenant_id ON auth.module_entitlement_history (tenant_id);

CREATE TABLE IF NOT EXISTS auth.module_permission_definitions (
  id uuid PRIMARY KEY,
  module_key text NOT NULL,
  permission text NOT NULL,
  status text NOT NULL DEFAULT 'active'::text,
  CONSTRAINT uq_auth_module_permission_definitions_legacy_key UNIQUE (module_key, permission),
  CHECK ((status = ANY (ARRAY['active'::text, 'deprecated'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_module_permission_definitions_created_at ON auth.module_permission_definitions (created_at);
CREATE INDEX IF NOT EXISTS idx_module_permission_definitions_module_key ON auth.module_permission_definitions (module_key);
CREATE INDEX IF NOT EXISTS idx_module_permission_definitions_status ON auth.module_permission_definitions (status);
  -- folded unique index uniq_module_permission_definition_permission into constraint uq_auth_module_permission_definitions_permission
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_module_permission_definitions_permission') THEN ALTER TABLE auth.module_permission_definitions ADD CONSTRAINT uq_auth_module_permission_definitions_permission UNIQUE (permission); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.module_purge_event_inbox (
  id uuid PRIMARY KEY,
  event_id text NOT NULL,
  job_id uuid NOT NULL,
  event_type text NOT NULL,
  received_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_auth_module_purge_event_inbox_legacy_key UNIQUE (event_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_module_purge_event_inbox_job_id ON auth.module_purge_event_inbox (job_id);

CREATE TABLE IF NOT EXISTS auth.module_purge_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  app_id uuid NOT NULL,
  module_key text NOT NULL,
  status text NOT NULL DEFAULT 'pending'::text,
  due_at timestamptz NOT NULL,
  attempts integer NOT NULL DEFAULT 0,
  last_error text NOT NULL DEFAULT ''::text,
  deletion_request_id uuid,
  completed_at timestamptz,
  generation integer NOT NULL DEFAULT 1,
  current_attempt_id uuid,
  CONSTRAINT module_purge_jobs_tenant_id_module_key_due_at_key UNIQUE (tenant_id, module_key, due_at),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK ((generation > 0)),
  CHECK ((status = ANY (ARRAY['pending'::text, 'dispatching'::text, 'dispatched'::text, 'completed'::text, 'failed'::text, 'cancelled'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_module_purge_jobs_app_id ON auth.module_purge_jobs (app_id);
CREATE INDEX IF NOT EXISTS idx_module_purge_jobs_created_at ON auth.module_purge_jobs (created_at);
CREATE INDEX IF NOT EXISTS idx_module_purge_jobs_deletion_request_id ON auth.module_purge_jobs (deletion_request_id) WHERE (deletion_request_id IS NOT NULL);
CREATE INDEX IF NOT EXISTS idx_module_purge_jobs_due_at ON auth.module_purge_jobs (due_at);
CREATE INDEX IF NOT EXISTS idx_module_purge_jobs_module_key ON auth.module_purge_jobs (module_key);
CREATE INDEX IF NOT EXISTS idx_module_purge_jobs_status ON auth.module_purge_jobs (status);
CREATE INDEX IF NOT EXISTS idx_module_purge_jobs_tenant_id ON auth.module_purge_jobs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_module_purge_jobs_updated_at ON auth.module_purge_jobs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_module_purge_jobs_attempt ON auth.module_purge_jobs (current_attempt_id) WHERE (current_attempt_id IS NOT NULL);

CREATE TABLE IF NOT EXISTS auth.module_purge_terminal_evidence (
  id uuid PRIMARY KEY,
  event_id text NOT NULL,
  job_id uuid NOT NULL,
  attempt_id uuid NOT NULL,
  generation integer NOT NULL,
  event_type text NOT NULL,
  outcome text NOT NULL,
  tenant_id uuid NOT NULL,
  app_id uuid NOT NULL,
  module_key text NOT NULL,
  source_module text NOT NULL,
  manifest_version text NOT NULL,
  manifest_hash text NOT NULL,
  result_digest text NOT NULL,
  deleted_rows bigint NOT NULL DEFAULT 0,
  anonymized_rows bigint NOT NULL DEFAULT 0,
  retained_rows bigint NOT NULL DEFAULT 0,
  retention_evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb,
  failed_step text NOT NULL DEFAULT ''::text,
  error_code text NOT NULL DEFAULT ''::text,
  attempt_count integer,
  occurred_at timestamptz NOT NULL,
  received_at timestamptz NOT NULL,
  payload_json jsonb NOT NULL,
  payload_digest text NOT NULL,
  CONSTRAINT uq_auth_module_purge_terminal_evidence_attempt_id UNIQUE (attempt_id),
  CONSTRAINT uq_auth_module_purge_terminal_evidence_legacy_key UNIQUE (event_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK ((anonymized_rows >= 0)),
  CHECK (((attempt_count IS NULL) OR (attempt_count > 0))),
  CHECK ((((event_type = 'auth.module_data.purge_failed'::text) AND (outcome = 'failed'::text) AND (failed_step <> ''::text) AND (error_code <> ''::text) AND (attempt_count IS NOT NULL)) OR ((event_type = 'auth.module_data.purge_completed'::text) AND (outcome = ANY (ARRAY['completed'::text, 'completed_with_retention'::text])) AND (failed_step = ''::text) AND (error_code = ''::text) AND (attempt_count IS NULL)))),
  CHECK ((deleted_rows >= 0)),
  CHECK ((event_type = ANY (ARRAY['auth.module_data.purge_completed'::text, 'auth.module_data.purge_failed'::text]))),
  CHECK ((generation > 0)),
  CHECK ((outcome = ANY (ARRAY['completed'::text, 'completed_with_retention'::text, 'failed'::text]))),
  CHECK ((retained_rows >= 0)),
  CHECK ((jsonb_typeof(retention_evidence_refs) = 'array'::text)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_module_purge_terminal_evidence_job ON auth.module_purge_terminal_evidence (job_id, generation);
CREATE INDEX IF NOT EXISTS idx_module_purge_terminal_evidence_tenant ON auth.module_purge_terminal_evidence (tenant_id, received_at);

CREATE TABLE IF NOT EXISTS auth.organization_connections (
  id uuid PRIMARY KEY,
  organization_id uuid NOT NULL,
  connection_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  assign_membership_on_login boolean NOT NULL DEFAULT false,
  is_enabled boolean NOT NULL DEFAULT true,
  created_by varchar,
  CONSTRAINT uq_auth_organization_connections_legacy_key UNIQUE (organization_id, connection_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.organization_invitations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  organization_id uuid NOT NULL,
  inviter_user_id uuid,
  invitee_email_normalized varchar NOT NULL,
  connection_id uuid,
  token_hash varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'pending'::character varying,
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz,
  accepted_by_user_id uuid,
  revoked_at timestamptz,
  created_by varchar,
  CONSTRAINT uq_organization_invitations_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_auth_organization_invitations_token_hash UNIQUE (token_hash),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'accepted'::character varying, 'expired'::character varying, 'revoked'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_organization_invitations_pending ON auth.organization_invitations (tenant_id, organization_id, status, expires_at);

CREATE TABLE IF NOT EXISTS auth.organization_member_roles (
  id uuid PRIMARY KEY,
  organization_member_id uuid NOT NULL,
  role_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  created_by varchar,
  CONSTRAINT uq_auth_organization_member_roles_legacy_key UNIQUE (organization_member_id, role_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.organization_members (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  organization_id uuid NOT NULL,
  user_id uuid NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  joined_at timestamptz,
  suspended_at timestamptz,
  created_by varchar,
  updated_by varchar,
  CONSTRAINT uq_organization_members_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_organization_members_user UNIQUE (tenant_id, organization_id, user_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((status)::text = ANY ((ARRAY['invited'::character varying, 'active'::character varying, 'suspended'::character varying, 'removed'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.partner_admin_invites (
  id uuid PRIMARY KEY,
  partner_id uuid NOT NULL,
  email varchar NOT NULL,
  role varchar NOT NULL DEFAULT 'partner_super_admin'::character varying,
  token_hash varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'pending'::character varying,
  invited_by varchar NOT NULL,
  accepted_by varchar,
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz,
  revoked_at timestamptz,
  revoked_by varchar,
  revoked_reason text,
  CHECK (((role)::text = ANY ((ARRAY['partner_super_admin'::character varying, 'partner_admin'::character varying, 'partner_support_admin'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'accepted'::character varying, 'revoked'::character varying, 'expired'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partner_admin_invites_created_at ON auth.partner_admin_invites (created_at);
CREATE INDEX IF NOT EXISTS idx_partner_admin_invites_partner_email_status ON auth.partner_admin_invites (partner_id, email, status, expires_at);
CREATE INDEX IF NOT EXISTS idx_partner_admin_invites_updated_at ON auth.partner_admin_invites (updated_at);
  -- folded unique index uniq_partner_admin_invites_token_hash into constraint uq_auth_partner_admin_invites_token_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_partner_admin_invites_token_hash') THEN ALTER TABLE auth.partner_admin_invites ADD CONSTRAINT uq_auth_partner_admin_invites_token_hash UNIQUE (token_hash); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.partner_customer_continuity_operations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  partner_id uuid NOT NULL,
  command_id uuid NOT NULL,
  action text NOT NULL,
  target_partner_id uuid,
  evidence_ref text NOT NULL,
  reason text NOT NULL,
  resulting_status text NOT NULL,
  resulting_partner_id uuid NOT NULL,
  sales_blocked boolean NOT NULL,
  created_by text NOT NULL,
  CONSTRAINT partner_customer_continuity_operation_partner_id_command_id_key UNIQUE (partner_id, command_id),
  CHECK ((action = ANY (ARRAY['suspend'::text, 'reactivate'::text, 'transfer'::text, 'terminate'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_command ON auth.partner_customer_continuity_operations (command_id);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_created ON auth.partner_customer_continuity_operations (created_at);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_created_id ON auth.partner_customer_continuity_operations (created_at, id);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_created_plain ON auth.partner_customer_continuity_operations (created_at);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_partner ON auth.partner_customer_continuity_operations (partner_id);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_result_partner ON auth.partner_customer_continuity_operations (resulting_partner_id);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_status ON auth.partner_customer_continuity_operations (resulting_status);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_target_partner ON auth.partner_customer_continuity_operations (target_partner_id) WHERE (target_partner_id IS NOT NULL);
CREATE INDEX IF NOT EXISTS idx_partner_customer_continuity_tenant_created ON auth.partner_customer_continuity_operations (tenant_id, created_at);

CREATE TABLE IF NOT EXISTS auth.partner_entry_challenges (
  id uuid PRIMARY KEY,
  partner_id uuid NOT NULL,
  entry_host text NOT NULL,
  email_hash text NOT NULL,
  email_ciphertext bytea NOT NULL,
  encryption_key_id text NOT NULL DEFAULT 'verification-secret-v1'::text,
  code_hash text NOT NULL,
  status text NOT NULL DEFAULT 'active'::text,
  attempt_count integer NOT NULL DEFAULT 0,
  expires_at timestamptz NOT NULL,
  verified_at timestamptz,
  consumed_at timestamptz,
  purpose text NOT NULL DEFAULT 'login'::text,
  CHECK ((attempt_count >= 0)),
  CHECK ((purpose = ANY (ARRAY['login'::text, 'signup'::text]))),
  CHECK ((status = ANY (ARRAY['active'::text, 'verified'::text, 'consumed'::text, 'expired'::text, 'locked'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partner_entry_challenges_created_at ON auth.partner_entry_challenges (created_at, id);
CREATE INDEX IF NOT EXISTS idx_partner_entry_challenges_expiry ON auth.partner_entry_challenges (status, expires_at);
CREATE INDEX IF NOT EXISTS idx_partner_entry_challenges_partner_id ON auth.partner_entry_challenges (partner_id);
CREATE INDEX IF NOT EXISTS idx_partner_entry_challenges_updated_at ON auth.partner_entry_challenges (updated_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_partner_entry_active_email ON auth.partner_entry_challenges (partner_id, email_hash) WHERE (status = 'active'::text);

CREATE TABLE IF NOT EXISTS auth.partner_login_handoffs (
  id uuid PRIMARY KEY,
  challenge_id uuid NOT NULL,
  partner_id uuid NOT NULL,
  customer_tenant_id uuid NOT NULL,
  customer_host text NOT NULL,
  token_hash text NOT NULL,
  status text NOT NULL DEFAULT 'active'::text,
  expires_at timestamptz NOT NULL,
  consumed_at timestamptz,
  CONSTRAINT uq_auth_partner_login_handoffs_token_hash UNIQUE (token_hash),
  CHECK ((status = ANY (ARRAY['active'::text, 'consumed'::text, 'expired'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partner_login_handoffs_challenge_id ON auth.partner_login_handoffs (challenge_id);
CREATE INDEX IF NOT EXISTS idx_partner_login_handoffs_created_at ON auth.partner_login_handoffs (created_at, id);
CREATE INDEX IF NOT EXISTS idx_partner_login_handoffs_customer_tenant_id ON auth.partner_login_handoffs (customer_tenant_id);
CREATE INDEX IF NOT EXISTS idx_partner_login_handoffs_expiry ON auth.partner_login_handoffs (status, expires_at);
CREATE INDEX IF NOT EXISTS idx_partner_login_handoffs_partner_id ON auth.partner_login_handoffs (partner_id);
CREATE INDEX IF NOT EXISTS idx_partner_login_handoffs_updated_at ON auth.partner_login_handoffs (updated_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_partner_login_handoff_active_challenge ON auth.partner_login_handoffs (challenge_id) WHERE (status = 'active'::text);

CREATE TABLE IF NOT EXISTS auth.partner_memberships (
  id uuid PRIMARY KEY,
  partner_id uuid NOT NULL,
  principal_type varchar NOT NULL,
  principal_id uuid NOT NULL,
  email varchar,
  role varchar NOT NULL DEFAULT 'partner_super_admin'::character varying,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  activated_at timestamptz,
  revoked_at timestamptz,
  created_by varchar,
  updated_by varchar,
  revoked_by varchar,
  revoked_reason text,
  CHECK (((principal_type)::text = ANY ((ARRAY['user'::character varying, 'service_client'::character varying])::text[]))),
  CHECK (((role)::text = ANY ((ARRAY['partner_super_admin'::character varying, 'partner_admin'::character varying, 'partner_support_admin'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'active'::character varying, 'revoked'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partner_memberships_created_at ON auth.partner_memberships (created_at);
CREATE INDEX IF NOT EXISTS idx_partner_memberships_partner_status ON auth.partner_memberships (partner_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_partner_memberships_principal_status ON auth.partner_memberships (principal_type, principal_id, status);
CREATE INDEX IF NOT EXISTS idx_partner_memberships_updated_at ON auth.partner_memberships (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_partner_memberships_active_principal ON auth.partner_memberships (partner_id, principal_type, principal_id) WHERE ((status)::text = 'active'::text);

CREATE TABLE IF NOT EXISTS auth.partner_onboarding_runs (
  id uuid PRIMARY KEY,
  partner_id uuid NOT NULL,
  actor_id varchar NOT NULL,
  status varchar NOT NULL,
  version integer NOT NULL DEFAULT 1,
  request_digest character(64) NOT NULL,
  draft_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  readiness_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  workflow_instance_id uuid,
  application_id uuid,
  site_id uuid,
  failure_code varchar,
  failure_message text,
  created_by varchar NOT NULL,
  updated_by varchar NOT NULL,
  onboarding_journey_id uuid,
  CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'pending_approval'::character varying, 'provisioning'::character varying, 'waiting_readiness'::character varying, 'activating'::character varying, 'completed'::character varying, 'rejected'::character varying, 'failed'::character varying, 'cancelled'::character varying])::text[]))),
  CHECK ((version > 0)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partner_onboarding_application_id ON auth.partner_onboarding_runs (application_id);
CREATE INDEX IF NOT EXISTS idx_partner_onboarding_created_at ON auth.partner_onboarding_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_partner_onboarding_partner_id ON auth.partner_onboarding_runs (partner_id);
CREATE INDEX IF NOT EXISTS idx_partner_onboarding_status_updated ON auth.partner_onboarding_runs (status, updated_at);
CREATE INDEX IF NOT EXISTS idx_partner_onboarding_updated_at ON auth.partner_onboarding_runs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_partner_onboarding_open_partner ON auth.partner_onboarding_runs (partner_id) WHERE ((status)::text <> ALL ((ARRAY['completed'::character varying, 'cancelled'::character varying])::text[]));
CREATE UNIQUE INDEX IF NOT EXISTS uq_partner_onboarding_runs_onboarding_journey_id ON auth.partner_onboarding_runs (onboarding_journey_id) WHERE (onboarding_journey_id IS NOT NULL);

CREATE TABLE IF NOT EXISTS auth.partner_public_signups (
  id uuid PRIMARY KEY,
  partner_id uuid NOT NULL,
  entry_host text NOT NULL,
  signup_session_id uuid NOT NULL,
  idempotency_key text NOT NULL,
  offer_version_ref uuid NOT NULL,
  customer_name text NOT NULL,
  customer_code text NOT NULL,
  administrator_name text NOT NULL,
  branding_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  billing_enrollment_ref text NOT NULL DEFAULT ''::text,
  status text NOT NULL,
  customer_url text NOT NULL DEFAULT ''::text,
  checkout_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  failure_code text NOT NULL DEFAULT ''::text,
  request_digest text NOT NULL DEFAULT ''::text,
  CONSTRAINT partner_public_signups_partner_id_customer_code_key UNIQUE (partner_id, customer_code),
  CONSTRAINT partner_public_signups_partner_id_idempotency_key_key UNIQUE (partner_id, idempotency_key),
  CHECK (((request_digest = ''::text) OR (request_digest ~ '^[0-9a-f]{64}$'::text))),
  CHECK ((status = ANY (ARRAY['submitted'::text, 'payment_required'::text, 'provisioning'::text, 'active'::text, 'failed'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partner_public_signups_created_at ON auth.partner_public_signups (created_at, id);
CREATE INDEX IF NOT EXISTS idx_partner_public_signups_session_id ON auth.partner_public_signups (signup_session_id);
CREATE INDEX IF NOT EXISTS idx_partner_public_signups_status ON auth.partner_public_signups (partner_id, status, updated_at);
CREATE INDEX IF NOT EXISTS idx_partner_public_signups_updated_at ON auth.partner_public_signups (updated_at, id);

CREATE TABLE IF NOT EXISTS auth.partner_signup_sessions (
  id uuid PRIMARY KEY,
  challenge_id uuid NOT NULL,
  partner_id uuid NOT NULL,
  entry_host text NOT NULL,
  email_ciphertext bytea NOT NULL,
  token_hash text NOT NULL,
  status text NOT NULL,
  expires_at timestamptz NOT NULL,
  consumed_at timestamptz,
  CONSTRAINT uq_auth_partner_signup_sessions_token_hash UNIQUE (token_hash),
  CHECK ((status = ANY (ARRAY['active'::text, 'consumed'::text, 'expired'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partner_signup_sessions_challenge_id ON auth.partner_signup_sessions (challenge_id);
CREATE INDEX IF NOT EXISTS idx_partner_signup_sessions_created_at ON auth.partner_signup_sessions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_partner_signup_sessions_lookup ON auth.partner_signup_sessions (partner_id, entry_host, status, expires_at);
CREATE INDEX IF NOT EXISTS idx_partner_signup_sessions_updated_at ON auth.partner_signup_sessions (updated_at, id);

CREATE TABLE IF NOT EXISTS auth.partners (
  id uuid PRIMARY KEY,
  name varchar NOT NULL,
  slug varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  brand_config_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_by varchar,
  updated_by varchar,
  signup_billing_tenant_id uuid,
  CHECK (((status)::text = ANY ((ARRAY['onboarding'::character varying, 'active'::character varying, 'suspended'::character varying, 'archived'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_partners_created_at ON auth.partners (created_at);
CREATE INDEX IF NOT EXISTS idx_partners_status_created ON auth.partners (status, created_at);
CREATE INDEX IF NOT EXISTS idx_partners_updated_at ON auth.partners (updated_at);
  -- folded unique index uniq_partners_slug into constraint uq_auth_partners_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_partners_slug') THEN ALTER TABLE auth.partners ADD CONSTRAINT uq_auth_partners_slug UNIQUE (slug); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_partners_signup_billing_workspace ON auth.partners (signup_billing_tenant_id) WHERE signup_billing_tenant_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_partners_signup_billing_workspace_fk ON auth.partners (signup_billing_tenant_id, id);

CREATE TABLE IF NOT EXISTS auth.password_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  connection_id uuid NOT NULL,
  minimum_length integer NOT NULL DEFAULT 12,
  maximum_length integer NOT NULL DEFAULT 128,
  require_uppercase boolean NOT NULL DEFAULT true,
  require_lowercase boolean NOT NULL DEFAULT true,
  require_number boolean NOT NULL DEFAULT true,
  require_symbol boolean NOT NULL DEFAULT true,
  password_history_count integer NOT NULL DEFAULT 5,
  maximum_age_days integer,
  minimum_age_minutes integer NOT NULL DEFAULT 0,
  breached_password_detection_enabled boolean NOT NULL DEFAULT true,
  dictionary_check_enabled boolean NOT NULL DEFAULT true,
  personal_data_check_enabled boolean NOT NULL DEFAULT true,
  lockout_threshold integer NOT NULL DEFAULT 5,
  lockout_duration_seconds integer NOT NULL DEFAULT 900,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_password_policies_id_tenant UNIQUE (id, tenant_id),
  CONSTRAINT uq_password_policy_connection UNIQUE (tenant_id, connection_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((password_history_count >= 0) AND (lockout_threshold > 0) AND (lockout_duration_seconds > 0))),
  CHECK (((minimum_length >= 8) AND (maximum_length >= minimum_length))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.permission_catalog_versions (
  id uuid PRIMARY KEY,
  app_id uuid NOT NULL,
  version varchar NOT NULL,
  permissions jsonb NOT NULL,
  source varchar NOT NULL DEFAULT 'migration'::character varying,
  source_revision varchar NOT NULL DEFAULT ''::character varying,
  actor_id varchar NOT NULL DEFAULT 'migration'::character varying,
  reason varchar NOT NULL DEFAULT ''::character varying,
  CONSTRAINT uq_auth_permission_catalog_versions_legacy_key UNIQUE (app_id, version),
  CHECK ((jsonb_typeof(permissions) = 'array'::text)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_permission_catalog_versions_created_at ON auth.permission_catalog_versions (app_id, created_at);
CREATE INDEX IF NOT EXISTS idx_permission_catalog_versions_cursor ON auth.permission_catalog_versions (created_at);

CREATE TABLE IF NOT EXISTS auth.platform_admin_invites (
  id uuid PRIMARY KEY,
  email varchar NOT NULL,
  token_hash varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'pending'::character varying,
  invited_by varchar NOT NULL,
  accepted_by varchar,
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz,
  revoked_at timestamptz,
  revoked_by varchar,
  revoked_reason text,
  CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'accepted'::character varying, 'revoked'::character varying, 'expired'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_platform_admin_invites_created_at ON auth.platform_admin_invites (created_at);
CREATE INDEX IF NOT EXISTS idx_platform_admin_invites_email_status ON auth.platform_admin_invites (email, status, expires_at);
CREATE INDEX IF NOT EXISTS idx_platform_admin_invites_updated_at ON auth.platform_admin_invites (updated_at);
  -- folded unique index uniq_platform_admin_invites_token_hash into constraint uq_auth_platform_admin_invites_token_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_platform_admin_invites_token_hash') THEN ALTER TABLE auth.platform_admin_invites ADD CONSTRAINT uq_auth_platform_admin_invites_token_hash UNIQUE (token_hash); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.platform_memberships (
  id uuid PRIMARY KEY,
  principal_type varchar NOT NULL,
  principal_id uuid NOT NULL,
  email varchar,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  activated_at timestamptz,
  revoked_at timestamptz,
  created_by varchar,
  updated_by varchar,
  revoked_by varchar,
  revoked_reason text,
  CHECK (((principal_type)::text = ANY ((ARRAY['user'::character varying, 'service_client'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'active'::character varying, 'revoked'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_platform_memberships_created_at ON auth.platform_memberships (created_at);
CREATE INDEX IF NOT EXISTS idx_platform_memberships_status_created ON auth.platform_memberships (status, created_at);
CREATE INDEX IF NOT EXISTS idx_platform_memberships_updated_at ON auth.platform_memberships (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_platform_memberships_active_principal ON auth.platform_memberships (principal_type, principal_id) WHERE ((status)::text = 'active'::text);

CREATE TABLE IF NOT EXISTS auth.platform_modules (
  id uuid PRIMARY KEY,
  module_key text NOT NULL,
  display_name text NOT NULL,
  description text NOT NULL DEFAULT ''::text,
  manifest_version text NOT NULL,
  status text NOT NULL DEFAULT 'active'::text,
  origin text NOT NULL DEFAULT 'platform'::text,
  owner_app_id uuid,
  purge_mode text NOT NULL DEFAULT 'event_v1'::text,
  purge_readiness text NOT NULL DEFAULT 'pending'::text,
  removable boolean NOT NULL DEFAULT true,
  archived_at timestamptz,
  CONSTRAINT uq_auth_platform_modules_legacy_key UNIQUE (module_key),
  CHECK ((origin = ANY (ARRAY['platform'::text, 'app_private'::text]))),
  CHECK ((((origin = 'platform'::text) AND (owner_app_id IS NULL)) OR ((origin = 'app_private'::text) AND (owner_app_id IS NOT NULL)))),
  CHECK ((purge_mode = ANY (ARRAY['none'::text, 'event_v1'::text]))),
  CHECK ((purge_readiness = ANY (ARRAY['pending'::text, 'verified'::text, 'failed'::text]))),
  CHECK ((status = ANY (ARRAY['active'::text, 'deprecated'::text, 'disabled'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_platform_modules_created_at ON auth.platform_modules (created_at);
CREATE INDEX IF NOT EXISTS idx_platform_modules_origin_status ON auth.platform_modules (origin, status);
CREATE INDEX IF NOT EXISTS idx_platform_modules_owner_app_id ON auth.platform_modules (owner_app_id);
CREATE INDEX IF NOT EXISTS idx_platform_modules_status ON auth.platform_modules (status);
CREATE INDEX IF NOT EXISTS idx_platform_modules_updated_at ON auth.platform_modules (updated_at);

CREATE TABLE IF NOT EXISTS auth.principal_role_scope_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  app_id uuid NOT NULL,
  authorization_version bigint NOT NULL DEFAULT 1,
  include_descendants boolean NOT NULL DEFAULT false,
  principal_id uuid NOT NULL,
  principal_type varchar NOT NULL,
  reason text,
  role_id uuid NOT NULL,
  scope_node_id uuid NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  valid_from timestamptz,
  valid_until timestamptz,
  deleted_at timestamptz,
  scope_type varchar NOT NULL,
  effect varchar NOT NULL DEFAULT 'allow'::character varying,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((effect)::text = ANY ((ARRAY['allow'::character varying, 'deny'::character varying])::text[]))),
  CHECK (((principal_type)::text = ANY ((ARRAY['account'::character varying, 'service'::character varying])::text[]))),
  CHECK (((scope_type)::text = ANY ((ARRAY['tenant'::character varying, 'organization'::character varying, 'legal_entity'::character varying, 'business_unit'::character varying, 'branch'::character varying, 'department'::character varying, 'warehouse'::character varying, 'project'::character varying, 'cost_center'::character varying, 'shared_service'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'suspended'::character varying, 'revoked'::character varying, 'expired'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_active_principal ON auth.principal_role_scope_assignments (tenant_id, app_id, principal_type, principal_id, status, scope_type, scope_node_id, role_id) WHERE (deleted_at IS NULL);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_app_id ON auth.principal_role_scope_assignments (app_id);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_authorization_version ON auth.principal_role_scope_assignments (authorization_version);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_deleted_at ON auth.principal_role_scope_assignments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_effect ON auth.principal_role_scope_assignments (effect);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_principal_id ON auth.principal_role_scope_assignments (principal_id);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_principal_type ON auth.principal_role_scope_assignments (principal_type);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_role_id ON auth.principal_role_scope_assignments (role_id);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_scope_node_id ON auth.principal_role_scope_assignments (scope_node_id);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_scope_type ON auth.principal_role_scope_assignments (scope_type);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_status ON auth.principal_role_scope_assignments (status);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_tenant_id ON auth.principal_role_scope_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_valid_from ON auth.principal_role_scope_assignments (valid_from);
CREATE INDEX IF NOT EXISTS idx_principal_role_scope_assignments_valid_until ON auth.principal_role_scope_assignments (valid_until);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_principal_role_scope_assignment ON auth.principal_role_scope_assignments (tenant_id, app_id, principal_type, principal_id, role_id, scope_type, scope_node_id) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_principal_role_scope_assignments_tenant_id ON auth.principal_role_scope_assignments (id, tenant_id);

CREATE TABLE IF NOT EXISTS auth.provisioning_runs (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid NOT NULL,
  admin_user_id uuid NOT NULL,
  status varchar NOT NULL,
  response_body text NOT NULL DEFAULT ''::text,
  saga_run_id uuid,
  failure_code varchar NOT NULL DEFAULT ''::character varying,
  failure_message varchar NOT NULL DEFAULT ''::character varying,
  attempt_count integer NOT NULL DEFAULT 1,
  version bigint NOT NULL DEFAULT 1,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK ((SUBSTRING((id)::text FROM 15 FOR 1) = '7')),
  CHECK (((status)::text = ANY ((ARRAY['PROVISIONING'::character varying, 'AWAITING_REVIEW'::character varying, 'ACTIVE'::character varying, 'PROVISIONING_FAILED'::character varying, 'RECONCILIATION_REQUIRED'::character varying, 'CANCELLED'::character varying, 'completed'::character varying, 'failed'::character varying, 'in_progress'::character varying])::text[]))),
  CHECK ((attempt_count > 0)),
  CHECK ((version > 0)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_provisioning_runs_created_at ON auth.provisioning_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_provisioning_runs_tenant_id ON auth.provisioning_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_provisioning_runs_updated_at ON auth.provisioning_runs (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_provisioning_runs_saga ON auth.provisioning_runs (saga_run_id) WHERE (saga_run_id IS NOT NULL);

CREATE TABLE IF NOT EXISTS auth.provisioning_step_receipts (
  id uuid PRIMARY KEY,
  provisioning_run_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  step_key varchar NOT NULL,
  participant varchar NOT NULL,
  command_id uuid NOT NULL,
  source_revision varchar NOT NULL,
  input_digest character(64) NOT NULL,
  result_digest character(64) NOT NULL,
  receipt_version bigint NOT NULL,
  event_type varchar NOT NULL,
  event_version integer NOT NULL,
  status varchar NOT NULL,
  evidence jsonb NOT NULL DEFAULT '{}'::jsonb,
  completed_at timestamptz NOT NULL,
  CONSTRAINT uq_auth_provisioning_step_receipts_provisioning_run_id_step_key UNIQUE (provisioning_run_id, step_key),
  CONSTRAINT provisioning_step_receipts_tenant_id_participant_command_id_key UNIQUE (tenant_id, participant, command_id),
  CHECK ((SUBSTRING((command_id)::text FROM 15 FOR 1) = '7')),
  CHECK ((event_version > 0)),
  CHECK ((jsonb_typeof(evidence) = 'object'::text)),
  CHECK ((SUBSTRING((id)::text FROM 15 FOR 1) = '7')),
  CHECK ((input_digest ~ '^[0-9a-f]{64}$'::text)),
  CHECK ((SUBSTRING((provisioning_run_id)::text FROM 15 FOR 1) = '7')),
  CHECK ((receipt_version > 0)),
  CHECK ((result_digest ~ '^[0-9a-f]{64}$'::text)),
  CHECK (((status)::text = ANY ((ARRAY['accepted'::character varying, 'completed'::character varying, 'awaiting_review'::character varying])::text[]))),
  CHECK ((SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_provisioning_step_receipts_completed ON auth.provisioning_step_receipts (completed_at);
CREATE INDEX IF NOT EXISTS idx_provisioning_step_receipts_created ON auth.provisioning_step_receipts (created_at);
CREATE INDEX IF NOT EXISTS idx_provisioning_step_receipts_event ON auth.provisioning_step_receipts (event_type, event_version, completed_at);
CREATE INDEX IF NOT EXISTS idx_provisioning_step_receipts_run ON auth.provisioning_step_receipts (provisioning_run_id);
CREATE INDEX IF NOT EXISTS idx_provisioning_step_receipts_tenant ON auth.provisioning_step_receipts (tenant_id, provisioning_run_id);

CREATE TABLE IF NOT EXISTS auth.resource_server_scopes (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  resource_server_id uuid NOT NULL,
  scope_key varchar NOT NULL,
  display_name varchar,
  description text,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  created_by varchar,
  updated_by varchar,
  deleted_at timestamptz,
  CONSTRAINT uq_resource_server_scopes_id_tenant UNIQUE (id, application_id),
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'deprecated'::character varying, 'disabled'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_resource_server_scopes_key_active ON auth.resource_server_scopes (application_id, resource_server_id, scope_key) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.resource_servers (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  name varchar NOT NULL,
  identifier varchar NOT NULL,
  signing_algorithm varchar NOT NULL DEFAULT 'RS256'::character varying,
  signing_key_id uuid,
  token_lifetime_seconds integer NOT NULL DEFAULT 3600,
  token_lifetime_for_browser_seconds integer NOT NULL DEFAULT 900,
  allow_offline_access boolean NOT NULL DEFAULT false,
  enforce_rbac boolean NOT NULL DEFAULT true,
  include_permissions_in_token boolean NOT NULL DEFAULT false,
  skip_consent_for_verifiable_first_party_clients boolean NOT NULL DEFAULT false,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  created_by varchar,
  updated_by varchar,
  deleted_at timestamptz,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_resource_servers_id_tenant UNIQUE (id, application_id),
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((token_lifetime_seconds > 0) AND (token_lifetime_for_browser_seconds > 0))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'disabled'::character varying, 'archived'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_resource_servers_tenant_status ON auth.resource_servers (application_id, status, created_at, id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_resource_servers_identifier_active ON auth.resource_servers (application_id, identifier) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.role_permission_grants (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  grant_pattern varchar NOT NULL,
  role_id uuid NOT NULL,
  deleted_at timestamptz,
  created_by varchar NOT NULL DEFAULT ''::character varying,
  updated_by varchar NOT NULL DEFAULT ''::character varying,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_role_permission_grants_active_role ON auth.role_permission_grants (tenant_id, role_id, grant_pattern) WHERE (deleted_at IS NULL);
CREATE INDEX IF NOT EXISTS idx_role_permission_grants_created_at ON auth.role_permission_grants (created_at);
CREATE INDEX IF NOT EXISTS idx_role_permission_grants_deleted_at ON auth.role_permission_grants (deleted_at);
CREATE INDEX IF NOT EXISTS idx_role_permission_grants_role_id ON auth.role_permission_grants (role_id);
CREATE INDEX IF NOT EXISTS idx_role_permission_grants_tenant_id ON auth.role_permission_grants (tenant_id);
CREATE INDEX IF NOT EXISTS idx_role_permission_grants_updated_at ON auth.role_permission_grants (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_role_permission_grants_tenant_id ON auth.role_permission_grants (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_role_permission_grants_unique ON auth.role_permission_grants (tenant_id, grant_pattern, role_id) WHERE (deleted_at IS NULL);

CREATE TABLE IF NOT EXISTS auth.roles (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  tenant_id uuid NOT NULL,
  name varchar NOT NULL,
  description text,
  is_managed boolean NOT NULL DEFAULT false,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_roles_is_managed ON auth.roles (is_managed);
CREATE INDEX IF NOT EXISTS idx_roles_tenant_id ON auth.roles (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_roles_id_tenant ON auth.roles (id, tenant_id);

CREATE TABLE IF NOT EXISTS auth.scopes (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  application_id uuid NOT NULL,
  name varchar NOT NULL,
  description text,
  CHECK (((application_id IS NULL) OR (SUBSTRING((application_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_scopes_application_id ON auth.scopes (application_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_scopes_id_tenant ON auth.scopes (id, application_id);

CREATE TABLE IF NOT EXISTS auth.security_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  event_type varchar NOT NULL,
  user_id uuid,
  identifier_hash varchar,
  client_id uuid,
  connection_id uuid,
  session_id uuid,
  ip_hash varchar,
  user_agent_hash varchar,
  risk_score numeric(5,2),
  risk_level varchar,
  decision varchar NOT NULL,
  reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
  occurred_at timestamptz NOT NULL DEFAULT now(),
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((decision)::text = ANY ((ARRAY['allow'::character varying, 'challenge'::character varying, 'deny'::character varying, 'monitor'::character varying])::text[]))),
  CHECK (((risk_score IS NULL) OR ((risk_score >= (0)::numeric) AND (risk_score <= (100)::numeric)))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_security_events_tenant_occurred ON auth.security_events (tenant_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_security_events_user_occurred ON auth.security_events (tenant_id, user_id, occurred_at) WHERE (user_id IS NOT NULL);

CREATE TABLE IF NOT EXISTS auth.session_clients (
  id uuid PRIMARY KEY,
  session_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  client_id uuid NOT NULL,
  authorized_at timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz,
  logout_at timestamptz,
  CONSTRAINT uq_auth_session_clients_legacy_key UNIQUE (session_id, client_id),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.support_delegated_sessions (
  id uuid PRIMARY KEY,
  grant_id uuid NOT NULL,
  session_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  linked_at timestamptz NOT NULL,
  CONSTRAINT uq_auth_support_delegated_sessions_legacy_key UNIQUE (grant_id, session_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_delegated_sessions_grant_id ON auth.support_delegated_sessions (grant_id);
CREATE INDEX IF NOT EXISTS idx_support_delegated_sessions_session_id ON auth.support_delegated_sessions (session_id);
CREATE INDEX IF NOT EXISTS idx_support_delegated_sessions_tenant_grant ON auth.support_delegated_sessions (tenant_id, grant_id);

CREATE TABLE IF NOT EXISTS auth.support_delegation_grants (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  partner_id uuid NOT NULL,
  approved_by varchar NOT NULL,
  permissions_json jsonb NOT NULL,
  status varchar NOT NULL,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  revoked_by varchar,
  revoked_reason text,
  CHECK ((jsonb_typeof(permissions_json) = 'array'::text)),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'revoked'::character varying, 'expired'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_delegation_grants_created_at ON auth.support_delegation_grants (created_at);
CREATE INDEX IF NOT EXISTS idx_support_delegation_grants_partner_id ON auth.support_delegation_grants (partner_id);
CREATE INDEX IF NOT EXISTS idx_support_delegation_grants_tenant_status_expiry ON auth.support_delegation_grants (tenant_id, status, expires_at);
CREATE INDEX IF NOT EXISTS idx_support_delegation_grants_updated_at ON auth.support_delegation_grants (updated_at);

CREATE TABLE IF NOT EXISTS auth.tenant_deletion_requests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  app_id uuid NOT NULL,
  target_kind text NOT NULL,
  tenant_name text NOT NULL,
  tenant_slug text NOT NULL,
  status text NOT NULL DEFAULT 'pending'::text,
  retention_days integer NOT NULL,
  requested_at timestamptz NOT NULL,
  purge_after timestamptz NOT NULL,
  purge_started_at timestamptz,
  completed_at timestamptz,
  restored_at timestamptz,
  requested_by text NOT NULL,
  reason text NOT NULL DEFAULT ''::text,
  last_error text NOT NULL DEFAULT ''::text,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((retention_days >= 7) AND (retention_days <= 90))),
  CHECK ((status = ANY (ARRAY['pending'::text, 'purging'::text, 'completed'::text, 'failed'::text, 'restored'::text]))),
  CHECK ((target_kind = ANY (ARRAY['tenant'::text, 'app'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tenant_deletion_requests_app_id ON auth.tenant_deletion_requests (app_id, status);
CREATE INDEX IF NOT EXISTS idx_tenant_deletion_requests_created_at ON auth.tenant_deletion_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_tenant_deletion_requests_due ON auth.tenant_deletion_requests (purge_after, status);
CREATE INDEX IF NOT EXISTS idx_tenant_deletion_requests_updated_at ON auth.tenant_deletion_requests (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tenant_deletion_requests_active ON auth.tenant_deletion_requests (tenant_id) WHERE (status = ANY (ARRAY['pending'::text, 'purging'::text, 'failed'::text]));

CREATE TABLE IF NOT EXISTS auth.tenant_domains (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  domain_type varchar NOT NULL,
  host varchar NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  site_key varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'active'::character varying,
  verified_at timestamptz,
  created_by text,
  updated_by text,
  tenant_ref_id uuid NOT NULL,
  cname_target varchar,
  last_verification_at timestamptz,
  last_verification_error text,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((domain_type)::text = ANY ((ARRAY['subdomain'::character varying, 'custom'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'pending_verification'::character varying, 'disabled'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tenant_domains_domain_type ON auth.tenant_domains (domain_type);
CREATE INDEX IF NOT EXISTS idx_tenant_domains_site_key ON auth.tenant_domains (site_key);
CREATE INDEX IF NOT EXISTS idx_tenant_domains_status ON auth.tenant_domains (status);
CREATE INDEX IF NOT EXISTS idx_tenant_domains_tenant_id ON auth.tenant_domains (tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_domains_tenant_ref_id ON auth.tenant_domains (tenant_ref_id);
CREATE INDEX IF NOT EXISTS idx_tenant_domains_verified_at ON auth.tenant_domains (verified_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_tenant_domains_active_primary ON auth.tenant_domains (tenant_ref_id) WHERE ((is_primary = true) AND ((status)::text = 'active'::text));
  -- folded unique index uniq_tenant_domains_host into constraint uq_auth_tenant_domains_host
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_tenant_domains_host') THEN ALTER TABLE auth.tenant_domains ADD CONSTRAINT uq_auth_tenant_domains_host UNIQUE (host); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.tenant_memberships (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accepted_at timestamptz,
  account_id uuid NOT NULL,
  expires_at timestamptz,
  invited_at timestamptz,
  membership_version integer NOT NULL DEFAULT 1,
  revoked_at timestamptz,
  status varchar NOT NULL DEFAULT 'invited'::character varying,
  suspended_at timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (((status)::text = ANY ((ARRAY['invited'::character varying, 'active'::character varying, 'suspended'::character varying, 'revoked'::character varying, 'expired'::character varying, 'pending_transfer'::character varying])::text[]))),
  CHECK (status IN ('invited', 'active', 'suspended', 'revoked', 'expired', 'pending_transfer')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tenant_memberships_tenant ON auth.tenant_memberships (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_tenant_memberships_tenant_account_current ON auth.tenant_memberships (tenant_id, account_id) WHERE deleted_at IS NULL AND status IN ('invited', 'active', 'suspended', 'pending_transfer');

CREATE TABLE IF NOT EXISTS auth.tenant_module_entitlements (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  app_id uuid NOT NULL,
  module_key text NOT NULL,
  status text NOT NULL DEFAULT 'enabled'::text,
  enabled_at timestamptz,
  removal_requested_at timestamptz,
  purge_after timestamptz,
  purged_at timestamptz,
  updated_by text NOT NULL DEFAULT 'system'::text,
  CONSTRAINT uq_auth_tenant_module_entitlements_legacy_key UNIQUE (tenant_id, module_key),
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK ((((status = 'pending_purge'::text) AND (purge_after IS NOT NULL)) OR (status <> 'pending_purge'::text))),
  CHECK ((status = ANY (ARRAY['enabled'::text, 'pending_purge'::text, 'purging'::text, 'purged'::text]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tenant_module_entitlements_app_id ON auth.tenant_module_entitlements (app_id);
CREATE INDEX IF NOT EXISTS idx_tenant_module_entitlements_due_purge ON auth.tenant_module_entitlements (purge_after) WHERE (status = 'pending_purge'::text);
CREATE INDEX IF NOT EXISTS idx_tenant_module_entitlements_module_key ON auth.tenant_module_entitlements (module_key);
CREATE INDEX IF NOT EXISTS idx_tenant_module_entitlements_status ON auth.tenant_module_entitlements (status);
CREATE INDEX IF NOT EXISTS idx_tenant_module_entitlements_tenant_id ON auth.tenant_module_entitlements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_module_entitlements_updated_at ON auth.tenant_module_entitlements (updated_at);

CREATE TABLE IF NOT EXISTS auth.tenant_user_invites (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  email varchar NOT NULL,
  role varchar NOT NULL DEFAULT 'member'::character varying,
  token_hash varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'pending'::character varying,
  invited_by varchar NOT NULL,
  accepted_by varchar,
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz,
  revoked_at timestamptz,
  revoked_by varchar,
  revoked_reason text,
  metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  CHECK (((tenant_id IS NULL) OR (SUBSTRING((tenant_id)::text FROM 15 FOR 1) = '7'::text))),
  CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'accepted'::character varying, 'revoked'::character varying, 'expired'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tenant_user_invites_created_at ON auth.tenant_user_invites (created_at);
CREATE INDEX IF NOT EXISTS idx_tenant_user_invites_tenant_email_status ON auth.tenant_user_invites (tenant_id, email, status, expires_at);
CREATE INDEX IF NOT EXISTS idx_tenant_user_invites_updated_at ON auth.tenant_user_invites (updated_at);
  -- folded unique index uniq_tenant_user_invites_token_hash into constraint uq_auth_tenant_user_invites_token_hash
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_tenant_user_invites_token_hash') THEN ALTER TABLE auth.tenant_user_invites ADD CONSTRAINT uq_auth_tenant_user_invites_token_hash UNIQUE (token_hash); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.tenants (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  name varchar NOT NULL,
  slug varchar NOT NULL,
  description text,
  active boolean NOT NULL DEFAULT true,
  partner_id uuid,
  app_id uuid NOT NULL,
  deletion_retention_days integer NOT NULL DEFAULT 15,
  access_state text NOT NULL DEFAULT 'active'::text,
  sales_blocked boolean NOT NULL DEFAULT false,
  deleted_at timestamptz,
  CONSTRAINT tenants_id_app_id_key UNIQUE (id, app_id),
  CHECK (((deletion_retention_days >= 7) AND (deletion_retention_days <= 90))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tenants_access_state ON auth.tenants (access_state);
CREATE INDEX IF NOT EXISTS idx_tenants_app_id ON auth.tenants (app_id);
CREATE INDEX IF NOT EXISTS idx_tenants_partner_id ON auth.tenants (partner_id);
CREATE INDEX IF NOT EXISTS idx_tenants_sales_blocked ON auth.tenants (sales_blocked);
CREATE INDEX IF NOT EXISTS idx_tenants_updated_at_continuity ON auth.tenants (updated_at);
  -- folded unique index uniq_tenants_slug into constraint uq_auth_tenants_slug
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_auth_tenants_slug') THEN ALTER TABLE auth.tenants ADD CONSTRAINT uq_auth_tenants_slug UNIQUE (slug); END IF; END $$;

CREATE TABLE IF NOT EXISTS auth.account_preferences (
  id uuid PRIMARY KEY,
  account_id uuid NOT NULL,
  preferred_locale varchar(35) NOT NULL DEFAULT 'en',
  realm_id uuid NOT NULL,
  time_zone varchar(64) NOT NULL DEFAULT 'UTC',
  version integer NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_account_preferences_account_id ON auth.account_preferences (account_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS auth.authorization_transactions (
  id uuid PRIMARY KEY,
  tenant_id uuid,
  account_id uuid NOT NULL,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  code_challenge varchar(200) NOT NULL DEFAULT '',
  consumed_at timestamptz,
  expires_at timestamptz NOT NULL,
  membership_id uuid NOT NULL,
  realm_id uuid NOT NULL,
  redirect_uri text NOT NULL DEFAULT '',
  reference_hash varchar(64) NOT NULL,
  request_digest varchar(64) NOT NULL DEFAULT '',
  session_hash varchar(64) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('pending','consumed','expired','revoked')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_authorization_transactions_tenant ON auth.authorization_transactions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_authorization_transactions_reference_hash ON auth.authorization_transactions (reference_hash) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS auth.federated_identities (
  id uuid PRIMARY KEY,
  account_id uuid NOT NULL,
  connection_id uuid NOT NULL,
  last_authenticated_at timestamptz,
  provider_subject_hash varchar(128) NOT NULL,
  realm_id uuid NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active','suspended','unlinked')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.group_memberships (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  expires_at timestamptz,
  group_id uuid NOT NULL,
  membership_id uuid NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active','revoked')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_group_memberships_tenant ON auth.group_memberships (tenant_id);

CREATE TABLE IF NOT EXISTS auth.identity_connections (
  id uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  client_id uuid NOT NULL,
  config_version integer NOT NULL DEFAULT 1,
  connection_key varchar(128) NOT NULL,
  issuer varchar(512) NOT NULL,
  protocol varchar(24) NOT NULL,
  realm_id uuid NOT NULL,
  secret_ref varchar(512),
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (protocol IN ('oidc','saml','scim','ldap')),
  CHECK (status IN ('draft','active','suspended','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.membership_invitations (
  id uuid PRIMARY KEY,
  tenant_id uuid,
  acceptance_host varchar(253) NOT NULL,
  accepted_at timestamptz,
  accepted_by_account_id uuid,
  application_id uuid,
  credential_hash varchar(128) NOT NULL,
  display_value_encrypted text NOT NULL,
  expires_at timestamptz NOT NULL,
  identifier_hash varchar(64) NOT NULL,
  invited_by_account_id uuid NOT NULL,
  realm_id uuid NOT NULL,
  reason text,
  revoked_at timestamptz,
  role_key varchar(120) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'pending',
  target_ref varchar(120) NOT NULL,
  target_type varchar(24) NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('pending','accepted','revoked','expired')),
  CHECK (target_type IN ('platform','application','partner','tenant','organization')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_membership_invitations_tenant ON auth.membership_invitations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_membership_invitations_credential_hash ON auth.membership_invitations (credential_hash) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS auth.refresh_families (
  id uuid PRIMARY KEY,
  tenant_id uuid,
  account_id uuid NOT NULL,
  application_id uuid NOT NULL,
  audience varchar(512) NOT NULL,
  authorization_version integer NOT NULL,
  client_id uuid NOT NULL,
  context_type varchar(24) NOT NULL,
  expires_at timestamptz NOT NULL,
  membership_id uuid,
  application_membership_id uuid,
  realm_id uuid NOT NULL,
  reuse_detected_at timestamptz,
  revoked_at timestamptz,
  scope text NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (context_type IN ('app','tenant','partner','platform','delegated_partner','delegated_tenant','emergency')),
  CHECK (status IN ('active','revoked','expired','compromised')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_refresh_families_tenant ON auth.refresh_families (tenant_id);
CREATE INDEX IF NOT EXISTS idx_refresh_families_application_membership_id ON auth.refresh_families (application_membership_id);

CREATE TABLE IF NOT EXISTS auth.groups (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  description varchar(500),
  name varchar(160) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'active',
  version integer NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('active','suspended','retired')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_groups_tenant ON auth.groups (tenant_id);

CREATE TABLE IF NOT EXISTS auth.authentication_challenges (
  id uuid PRIMARY KEY,
  created_by varchar,
  updated_by varchar,
  realm_id uuid NOT NULL,
  application_id uuid NOT NULL,
  account_id uuid,
  purpose varchar NOT NULL,
  ceremony_kind varchar NOT NULL,
  challenge_hash varchar NOT NULL,
  subject_ref varchar,
  binding_digest varchar,
  encrypted_material text,
  status varchar NOT NULL DEFAULT 'pending'::character varying,
  attempt_count integer NOT NULL DEFAULT 0,
  expires_at timestamptz NOT NULL,
  consumed_at timestamptz,
  verified_at timestamptz,
  assurance_level varchar NOT NULL DEFAULT ''::character varying,
  step_up_expires_at timestamptz,
  deleted_at timestamptz,
  CHECK (((purpose)::text = ANY ((ARRAY['login'::character varying, 'mfa'::character varying, 'recovery'::character varying, 'password_reset'::character varying, 'passkey'::character varying, 'invitation'::character varying, 'email_verification'::character varying])::text[]))),
  CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'consumed'::character varying, 'expired'::character varying, 'revoked'::character varying, 'failed'::character varying])::text[]))),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_authentication_challenges_challenge_hash ON auth.authentication_challenges (challenge_hash) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_authentication_challenges_account_id ON auth.authentication_challenges (account_id);
CREATE INDEX IF NOT EXISTS idx_authentication_challenges_application_id ON auth.authentication_challenges (application_id);
CREATE INDEX IF NOT EXISTS idx_authentication_challenges_expires_at ON auth.authentication_challenges (expires_at);
CREATE INDEX IF NOT EXISTS idx_authentication_challenges_realm_id ON auth.authentication_challenges (realm_id);
CREATE INDEX IF NOT EXISTS idx_authentication_challenges_status ON auth.authentication_challenges (status);

CREATE TABLE IF NOT EXISTS auth.app_product_bindings (
  id uuid PRIMARY KEY,
  product_key varchar(120) NOT NULL,
  package_version_ref varchar(160),
  snapshot_digest varchar(64),
  module_keys jsonb NOT NULL DEFAULT '[]',
  bound_at timestamptz NOT NULL DEFAULT now(),
  bound_by varchar(36),
  module_entities jsonb NOT NULL DEFAULT '[]',
  roles jsonb NOT NULL DEFAULT '[]',
  brand jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_app_product_bindings_created_at ON auth.app_product_bindings (created_at);
CREATE INDEX IF NOT EXISTS idx_app_product_bindings_updated_at ON auth.app_product_bindings (updated_at);
