-- Minimal auth OSS schema: login only. Tenants and partners live in
-- the EE distribution (auth-owned); this tree carries no partner
-- concept, and tenant_id appears only where the legacy tables already
-- have it (nullable unless the legacy column is NOT NULL).
-- No FOREIGN KEYs anywhere: cross-table links are logical UUIDs only.
-- UUIDv7 shape CHECKs mirror the legacy tenant checks.
CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE IF NOT EXISTS auth.accounts (
  id         uuid PRIMARY KEY,
  authorization_version integer NOT NULL DEFAULT 1,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  display_name_encrypted text,
  failed_attempts integer NOT NULL DEFAULT 0,
  first_authenticated_at timestamptz,
  last_authenticated_at timestamptz,
  last_failed_at timestamptz,
  locked_until timestamptz,
  principal_type text NOT NULL CHECK (principal_type IN ('human', 'service', 'workload', 'device', 'agent')),
  realm_id   uuid NOT NULL,
  security_version integer NOT NULL DEFAULT 1,
  status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'active', 'suspended', 'locked', 'deleted')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.authenticators (
  id         uuid PRIMARY KEY,
  account_id uuid NOT NULL,
  authenticator_type text NOT NULL CHECK (authenticator_type IN ('password', 'passkey', 'totp', 'recovery', 'device_key', 'federated')),
  credential_id_hash text,
  encrypted_material text,
  expires_at timestamptz,
  key_reference text,
  last_used_at timestamptz,
  profile_version text NOT NULL,
  realm_id   uuid NOT NULL,
  secret_hash text,
  status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'active', 'suspended', 'revoked', 'retired')),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  force_change_required boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.sessions (
  id         uuid PRIMARY KEY,
  tenant_id  uuid CONSTRAINT chk_auth_sessions_tenant_v7 CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  user_id    uuid,
  client_id  uuid,
  ip_address text,
  user_agent text,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  session_hash text NOT NULL,
  status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'expired', 'revoked')),
  mfa_level  text,
  mfa_verified_at timestamptz,
  revoked_reason text,
  connection_id uuid,
  organization_id uuid,
  authentication_time timestamptz,
  last_activity_at timestamptz,
  idle_expires_at timestamptz,
  absolute_expires_at timestamptz,
  acr        text,
  amr        jsonb NOT NULL DEFAULT '[]'::jsonb,
  ip_hash    text,
  user_agent_hash text,
  credentials_version integer NOT NULL DEFAULT 1,
  account_id uuid NOT NULL,
  application_id uuid NOT NULL,
  assurance_level text NOT NULL,
  auth_methods jsonb NOT NULL DEFAULT '[]'::jsonb,
  auth_time  timestamptz NOT NULL,
  context_type text NOT NULL CHECK (context_type IN ('app', 'tenant', 'partner', 'platform', 'delegated_partner', 'delegated_tenant', 'emergency')),
  last_seen_at timestamptz NOT NULL,
  membership_id uuid,
  application_membership_id uuid,
  realm_id   uuid NOT NULL,
  deleted_at timestamptz,
  created_by text,
  updated_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_auth_sessions_id_tenant UNIQUE (id, tenant_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_auth_sessions_session_hash
  ON auth.sessions (session_hash) WHERE session_hash IS NOT NULL;

CREATE TABLE IF NOT EXISTS auth.refresh_tokens (
  id         uuid PRIMARY KEY,
  tenant_id  uuid CONSTRAINT chk_auth_refresh_tokens_tenant_v7 CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  client_id  uuid NOT NULL,
  token_hash text NOT NULL,
  scope      text,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  audience   text,
  subject_type text NOT NULL DEFAULT 'user',
  subject_id uuid,
  session_id uuid,
  refresh_family_id uuid NOT NULL,
  status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'consumed', 'revoked', 'expired')),
  mfa_level  text,
  issued_at  timestamptz NOT NULL DEFAULT now(),
  consumed_at timestamptz,
  reuse_detected_at timestamptz,
  replaced_by_token_id uuid,
  parent_token_id uuid,
  generation integer NOT NULL DEFAULT 0,
  absolute_expires_at timestamptz,
  idle_expires_at timestamptz,
  last_used_at timestamptz,
  last_used_ip_hash text,
  sender_constraint_type text,
  sender_constraint_value_hash text,
  revocation_reason text,
  account_id uuid NOT NULL,
  application_id uuid NOT NULL,
  assurance_level text NOT NULL,
  authorization_version integer NOT NULL,
  context_type text NOT NULL CHECK (context_type IN ('app', 'tenant', 'partner', 'platform', 'delegated_partner', 'delegated_tenant', 'emergency')),
  membership_id uuid,
  application_membership_id uuid,
  realm_id   uuid NOT NULL,
  deleted_at timestamptz,
  created_by text,
  updated_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_auth_refresh_tokens_token_hash UNIQUE (token_hash)
);

CREATE TABLE IF NOT EXISTS auth.jwt_signing_keys (
  id         uuid PRIMARY KEY,
  realm_id   uuid NOT NULL,
  algorithm  text NOT NULL,
  kid        text NOT NULL,
  status     text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'retiring', 'retired', 'revoked')),
  encrypted_private_key text NOT NULL,
  public_key_pem text NOT NULL,
  fingerprint text NOT NULL,
  activated_at timestamptz,
  retiring_at timestamptz,
  retired_at timestamptz,
  revoked_at timestamptz,
  revoked_reason text,
  created_by text,
  updated_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_auth_jwt_signing_keys_one_active
  ON auth.jwt_signing_keys (realm_id, algorithm) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS auth.login_attempts (
  id         uuid PRIMARY KEY,
  tenant_id  uuid NOT NULL CONSTRAINT chk_auth_login_attempts_tenant_v7 CHECK (SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  email_hash text NOT NULL,
  ip_address text,
  result     text NOT NULL,
  error_code text,
  window_started_at timestamptz,
  failed_count integer NOT NULL DEFAULT 0,
  locked_until timestamptz,
  created_by text,
  updated_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.verification_codes (
  id         uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  realm_id   uuid NOT NULL,
  account_id uuid NOT NULL,
  identifier_id uuid NOT NULL,
  channel    text NOT NULL DEFAULT 'email' CHECK (channel = 'email'),
  destination text NOT NULL,
  purpose    text NOT NULL DEFAULT 'signup_admin' CHECK (purpose = 'signup_admin'),
  code_hash  text NOT NULL,
  expires_at timestamptz NOT NULL,
  consumed_at timestamptz,
  metadata   jsonb NOT NULL DEFAULT '{}'::jsonb,
  status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'consumed', 'invalidated', 'expired')),
  attempt_count integer NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  created_by text,
  updated_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_auth_verification_codes_hash UNIQUE (code_hash)
);

CREATE TABLE IF NOT EXISTS auth.password_reset_tokens (
  id         uuid PRIMARY KEY,
  application_id uuid NOT NULL,
  realm_id   uuid NOT NULL,
  account_id uuid NOT NULL,
  email      text NOT NULL,
  token_hash text NOT NULL,
  status     text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'consumed', 'invalidated', 'expired')),
  expires_at timestamptz NOT NULL,
  consumed_at timestamptz,
  attempt_count integer NOT NULL DEFAULT 0,
  metadata_json text NOT NULL DEFAULT '{}',
  created_by text,
  updated_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_auth_password_reset_tokens_hash UNIQUE (token_hash)
);

CREATE TABLE IF NOT EXISTS auth.mobile_codes (
  id         uuid PRIMARY KEY,
  tenant_id  uuid NOT NULL CONSTRAINT chk_auth_mobile_codes_tenant_v7 CHECK (SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  client_id  uuid NOT NULL,
  user_id    uuid,
  phone      text NOT NULL,
  code_hash  text NOT NULL,
  expires_at bigint,
  consumed_at bigint,
  metadata   jsonb,
  created_by text,
  updated_by text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth.password_history (
  id         uuid PRIMARY KEY,
  tenant_id  uuid NOT NULL CONSTRAINT chk_auth_password_history_tenant_v7 CHECK (SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  user_id    uuid NOT NULL,
  password_hash text NOT NULL,
  algorithm  text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz
);
