-- SCIM 2.0 inbound provisioning adapter support tables.
--
-- Declarative DDL only: no routines, triggers, or seeded authorization rows.
-- Connection configuration/credential lifecycle is keyed by the canonical
-- realm/application identity_connections row and carries the connection's
-- derived tenant scope. SCIM resource mappings keep the Auth-owned platform
-- UUID separate from upstream SCIM externalId strings.
CREATE TABLE IF NOT EXISTS auth.scim_connection_configs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  application_id uuid NOT NULL,
  realm_id uuid NOT NULL,
  connection_id uuid NOT NULL,
  enabled boolean NOT NULL DEFAULT false,
  credential_hash varchar(128) NOT NULL,
  credential_status varchar(24) NOT NULL DEFAULT 'active',
  credential_expires_at timestamptz,
  credential_rotated_at timestamptz,
  credential_revoked_at timestamptz,
  group_role_mappings jsonb NOT NULL DEFAULT '{}'::jsonb,
  allow_privileged_groups boolean NOT NULL DEFAULT false,
  deprovision_revoke_sessions boolean NOT NULL DEFAULT true,
  config_version integer NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_scim_connection_configs_connection UNIQUE (connection_id),
  CONSTRAINT chk_scim_connection_configs_credential_status CHECK (credential_status IN ('active', 'revoked')),
  CONSTRAINT chk_scim_connection_configs_credential_hash CHECK (length(credential_hash) > 0),
  CONSTRAINT chk_scim_connection_configs_config_version CHECK (config_version > 0)
);
CREATE INDEX IF NOT EXISTS idx_scim_connection_configs_tenant ON auth.scim_connection_configs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_scim_connection_configs_application ON auth.scim_connection_configs (application_id, realm_id);

CREATE TABLE IF NOT EXISTS auth.scim_resources (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  connection_id uuid NOT NULL,
  application_id uuid NOT NULL,
  realm_id uuid NOT NULL,
  resource_type varchar(16) NOT NULL,
  external_id varchar(512),
  user_name varchar(512),
  display_name varchar(512),
  given_name varchar(255) NOT NULL DEFAULT '',
  family_name varchar(255) NOT NULL DEFAULT '',
  emails jsonb NOT NULL DEFAULT '[]'::jsonb,
  active boolean NOT NULL DEFAULT true,
  status varchar(24) NOT NULL DEFAULT 'active',
  version bigint NOT NULL DEFAULT 1,
  federated_identity_id uuid,
  last_modified timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT chk_scim_resources_resource_type CHECK (resource_type IN ('user', 'group')),
  CONSTRAINT chk_scim_resources_status CHECK (status IN ('active', 'deprovisioned', 'deleted')),
  CONSTRAINT chk_scim_resources_version CHECK (version > 0),
  CONSTRAINT chk_scim_resources_shape CHECK (
    (resource_type = 'user' AND user_name IS NOT NULL AND length(user_name) > 0)
    OR (resource_type = 'group' AND display_name IS NOT NULL AND length(display_name) > 0)
  )
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_scim_resources_connection_external_id
  ON auth.scim_resources (connection_id, resource_type, external_id)
  WHERE external_id IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_scim_resources_connection_user_name
  ON auth.scim_resources (connection_id, lower(user_name))
  WHERE resource_type = 'user' AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_scim_resources_connection_group_display_name
  ON auth.scim_resources (connection_id, lower(display_name))
  WHERE resource_type = 'group' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_scim_resources_conn_type_created
  ON auth.scim_resources (connection_id, resource_type, deleted_at, created_at, id);
CREATE INDEX IF NOT EXISTS idx_scim_resources_tenant_conn
  ON auth.scim_resources (tenant_id, connection_id);
CREATE INDEX IF NOT EXISTS idx_scim_resources_federated_identity
  ON auth.scim_resources (federated_identity_id)
  WHERE federated_identity_id IS NOT NULL;
