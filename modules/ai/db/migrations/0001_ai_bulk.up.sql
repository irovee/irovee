-- Pilot OSS DDL for ai: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS ai;

CREATE TABLE IF NOT EXISTS ai.models (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  capabilities jsonb NOT NULL DEFAULT '[]',
  display_name varchar(220) NOT NULL,
  max_output_tokens bigint NOT NULL DEFAULT 0,
  model_code varchar(160) NOT NULL,
  provider_id uuid NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  embedding_dimension integer,
  knowledge_cutoff_date date,
  max_input_tokens bigint DEFAULT 0,
  metadata jsonb DEFAULT '{}',
  model_type varchar(24),
  retired_at timestamptz,
  supports_audio boolean DEFAULT false,
  supports_batch boolean DEFAULT false,
  supports_reasoning boolean DEFAULT false,
  supports_streaming boolean DEFAULT false,
  supports_structured_output boolean DEFAULT false,
  supports_tools boolean DEFAULT false,
  supports_vision boolean DEFAULT false,
  CHECK (model_type IN ('chat', 'embedding', 'image', 'audio', 'video', 'multimodal')),
  CHECK (status IN ('draft', 'active', 'disabled', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_models_provider_id_tenant_id ON ai.models (provider_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ai_models_tenant ON ai.models (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ai_models_code ON ai.models (tenant_id, provider_id, model_code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ai_models_id_tenant ON ai.models (id, tenant_id);

CREATE TABLE IF NOT EXISTS ai.model_pricing_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  cached_input_token_price numeric(20,8) NOT NULL DEFAULT 0,
  currency varchar(3) NOT NULL DEFAULT 'USD',
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  embedding_token_price numeric(20,8) NOT NULL DEFAULT 0,
  input_token_price numeric(20,8) NOT NULL DEFAULT 0,
  model_id uuid NOT NULL,
  output_token_price numeric(20,8) NOT NULL DEFAULT 0,
  price_unit_tokens bigint NOT NULL DEFAULT 1000000,
  reasoning_token_price numeric(20,8) NOT NULL DEFAULT 0,
  source_reference varchar(500),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  CHECK (
    price_unit_tokens > 0
    AND input_token_price >= 0
    AND cached_input_token_price >= 0
    AND output_token_price >= 0
    AND reasoning_token_price >= 0
    AND embedding_token_price >= 0
),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_model_pricing_versions_model_id_tenant_id ON ai.model_pricing_versions (model_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ai_model_pricing_versions_tenant ON ai.model_pricing_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ai_model_pricing_versions_id_model_tenant ON ai.model_pricing_versions (id, model_id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ai_model_pricing_versions_id_tenant ON ai.model_pricing_versions (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ai_model_pricing_versions_created_at ON ai.model_pricing_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_ai_model_pricing_versions_updated_at ON ai.model_pricing_versions (updated_at);
CREATE INDEX IF NOT EXISTS idx_ai_model_pricing_versions_deleted_at ON ai.model_pricing_versions (deleted_at);

CREATE TABLE IF NOT EXISTS ai.providers (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  base_url varchar(500),
  capabilities jsonb NOT NULL DEFAULT '[]',
  code varchar(100) NOT NULL,
  kind varchar(32) NOT NULL,
  metadata jsonb NOT NULL DEFAULT '{}',
  name varchar(200) NOT NULL,
  secret_ref varchar(2000) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  api_version varchar(80),
  health_status varchar(24) DEFAULT 'unknown',
  last_health_check_at timestamptz,
  max_retries integer DEFAULT 2,
  organization_ref varchar(160),
  project_ref varchar(160),
  region varchar(80),
  timeout_ms integer DEFAULT 30000,
  version integer DEFAULT 1,
  CHECK (health_status IN ('unknown', 'healthy', 'degraded', 'unavailable')),
  CHECK (kind IN ('openai', 'azure_openai', 'anthropic', 'google', 'aws_bedrock', 'local', 'custom')),
  CHECK (status IN ('draft', 'active', 'disabled', 'retired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_providers_tenant ON ai.providers (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ai_providers_code ON ai.providers (tenant_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ai_providers_id_tenant ON ai.providers (id, tenant_id);

CREATE TABLE IF NOT EXISTS ai.requests (
  id uuid PRIMARY KEY,
  request_id varchar(160) NOT NULL,
  tenant_id uuid NOT NULL,
  actor_id varchar(160) NOT NULL,
  actor_type varchar(40) NOT NULL,
  caller_module varchar(80) NOT NULL,
  purpose varchar(160) NOT NULL,
  workflow varchar(160) NOT NULL,
  status varchar(40) NOT NULL,
  provider varchar(120) NOT NULL DEFAULT '',
  model varchar(160) NOT NULL DEFAULT '',
  prompt_key varchar(160) NOT NULL DEFAULT '',
  prompt_version_id uuid,
  input_hash varchar(128) NOT NULL DEFAULT '',
  output_hash varchar(128) NOT NULL DEFAULT '',
  error_code varchar(120) NOT NULL DEFAULT '',
  latency_ms bigint NOT NULL DEFAULT 0 CHECK (latency_ms >= 0),
  data_classification varchar(32) NOT NULL DEFAULT 'internal',
  contains_sensitive_data boolean NOT NULL DEFAULT FALSE,
  retention_until timestamptz,
  redaction_status varchar(32) NOT NULL DEFAULT 'not_required',
  encryption_key_reference varchar(500),
  purged_at timestamptz,
  completed_at timestamptz,
  CONSTRAINT uq_ai_requests_legacy_key UNIQUE (tenant_id, request_id),
  CHECK (actor_type IN ('user', 'service', 'system')),
  CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'cancelled')),
  CHECK (data_classification IN ('public', 'internal', 'confidential', 'restricted')),
  CHECK (redaction_status IN ('not_required', 'pending', 'redacted', 'failed')),
  CHECK (completed_at IS NULL OR completed_at >= created_at),
  CHECK (retention_until IS NULL OR retention_until >= created_at),
  CHECK (purged_at IS NULL OR purged_at >= created_at),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_requests_tenant_created ON ai.requests (tenant_id, created_at, request_id);
CREATE INDEX IF NOT EXISTS idx_ai_requests_prompt_version_id_tenant_id ON ai.requests (prompt_version_id, tenant_id);

CREATE TABLE IF NOT EXISTS ai.responses (
  id uuid PRIMARY KEY,
  request_id varchar(160) NOT NULL,
  status varchar(40) NOT NULL,
  output_hash varchar(128) NOT NULL DEFAULT '',
  error_code varchar(120) NOT NULL DEFAULT '',
  content_ref varchar(700),
  data_classification varchar(32) NOT NULL DEFAULT 'internal',
  contains_sensitive_data boolean NOT NULL DEFAULT FALSE,
  retention_until timestamptz,
  purged_at timestamptz,
  tenant_id uuid NOT NULL,
  CONSTRAINT uq_ai_responses_request_id_tenant_id UNIQUE (tenant_id, request_id),
  CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'cancelled')),
  CHECK (data_classification IN ('public', 'internal', 'confidential', 'restricted')),
  CHECK (retention_until IS NULL OR retention_until >= created_at),
  CHECK (purged_at IS NULL OR purged_at >= created_at),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_responses_tenant_id_request_id ON ai.responses (tenant_id, request_id);
CREATE INDEX IF NOT EXISTS idx_ai_responses_tenant_id ON ai.responses (tenant_id);

CREATE TABLE IF NOT EXISTS ai.usage_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  request_id varchar(160) NOT NULL,
  caller_module varchar(80) NOT NULL,
  provider_id uuid,
  model_id uuid,
  pricing_version_id uuid,
  provider varchar(120) NOT NULL DEFAULT '',
  model varchar(160) NOT NULL DEFAULT '',
  prompt_key varchar(160) NOT NULL DEFAULT '',
  prompt_version_id uuid,
  input_tokens bigint NOT NULL DEFAULT 0,
  cached_input_tokens bigint NOT NULL DEFAULT 0,
  output_tokens bigint NOT NULL DEFAULT 0,
  reasoning_tokens bigint NOT NULL DEFAULT 0,
  embedding_tokens bigint NOT NULL DEFAULT 0,
  audio_input_units numeric(20,8) NOT NULL DEFAULT 0,
  audio_output_units numeric(20,8) NOT NULL DEFAULT 0,
  image_units numeric(20,8) NOT NULL DEFAULT 0,
  latency_ms bigint NOT NULL DEFAULT 0,
  provider_reported_cost numeric(20,8) NOT NULL DEFAULT 0,
  calculated_cost numeric(20,8) NOT NULL DEFAULT 0,
  estimated_cost numeric(20,8) NOT NULL DEFAULT 0,
  currency varchar(3) NOT NULL DEFAULT 'USD',
  provider_request_id varchar(200),
  rate_limit_remaining bigint,
  unit_price_snapshot jsonb NOT NULL DEFAULT '{}',
  status varchar(40) NOT NULL,
  CHECK (input_tokens >= 0 AND cached_input_tokens >= 0 AND cached_input_tokens <= input_tokens AND output_tokens >= 0 AND reasoning_tokens >= 0 AND embedding_tokens >= 0 AND latency_ms >= 0),
  CHECK (audio_input_units >= 0 AND audio_output_units >= 0 AND image_units >= 0),
  CHECK (provider_reported_cost >= 0 AND calculated_cost >= 0 AND estimated_cost >= 0),
  CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'cancelled')),
  CHECK (char_length(currency) = 3),
  CHECK (rate_limit_remaining IS NULL OR rate_limit_remaining >= 0),
  CHECK (jsonb_typeof(unit_price_snapshot) = 'object'),
  CHECK (pricing_version_id IS NULL OR model_id IS NOT NULL),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_usage_events_tenant_created ON ai.usage_events (tenant_id, created_at, request_id);
CREATE INDEX IF NOT EXISTS idx_ai_usage_events_tenant_id_request_id ON ai.usage_events (tenant_id, request_id);
CREATE INDEX IF NOT EXISTS idx_ai_usage_events_provider_id_tenant_id ON ai.usage_events (provider_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ai_usage_events_model_id_tenant_id ON ai.usage_events (model_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_ai_usage_events_pricing_model_tenant ON ai.usage_events (pricing_version_id, model_id, tenant_id) WHERE pricing_version_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ai_usage_events_prompt_version_id_tenant_id ON ai.usage_events (prompt_version_id, tenant_id);
