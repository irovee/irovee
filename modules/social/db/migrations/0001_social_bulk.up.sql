-- Pilot OSS DDL for social: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS social;

CREATE TABLE IF NOT EXISTS social.accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider varchar(80) NOT NULL,
  account_ref varchar(255) NOT NULL,
  display_name varchar(255),
  access_token text,
  refresh_token text,
  token_expires_at varchar(64),
  scopes text,
  status varchar(40) NOT NULL DEFAULT 'active',
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_accounts_created_at ON social.accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_social_accounts_updated_at ON social.accounts (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_accounts_account_ref ON social.accounts (account_ref);
CREATE INDEX IF NOT EXISTS idx_social_accounts_provider ON social.accounts (provider);
CREATE INDEX IF NOT EXISTS idx_social_accounts_status ON social.accounts (status);
CREATE INDEX IF NOT EXISTS idx_social_accounts_tenant_id ON social.accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_social_accounts_tenant ON social.accounts (tenant_id);

CREATE TABLE IF NOT EXISTS social.analytics (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider varchar(80) NOT NULL,
  profile_id varchar(36),
  post_id varchar(36),
  period_start varchar(64),
  period_end varchar(64),
  metrics_json jsonb,
  status varchar(40) NOT NULL DEFAULT 'ready',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_analytics_created_at ON social.analytics (created_at);
CREATE INDEX IF NOT EXISTS idx_social_analytics_updated_at ON social.analytics (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_analytics_period_end ON social.analytics (period_end);
CREATE INDEX IF NOT EXISTS idx_social_analytics_period_start ON social.analytics (period_start);
CREATE INDEX IF NOT EXISTS idx_social_analytics_post_id ON social.analytics (post_id);
CREATE INDEX IF NOT EXISTS idx_social_analytics_profile_id ON social.analytics (profile_id);
CREATE INDEX IF NOT EXISTS idx_social_analytics_provider ON social.analytics (provider);
CREATE INDEX IF NOT EXISTS idx_social_analytics_status ON social.analytics (status);
CREATE INDEX IF NOT EXISTS idx_social_analytics_tenant_id ON social.analytics (tenant_id);
CREATE INDEX IF NOT EXISTS idx_social_analytics_tenant_provider_period ON social.analytics (tenant_id, provider, period_start, period_end);
CREATE INDEX IF NOT EXISTS idx_social_analytics_tenant_profile_period ON social.analytics (tenant_id, profile_id, period_start, period_end);
CREATE INDEX IF NOT EXISTS idx_social_analytics_tenant_post_period ON social.analytics (tenant_id, post_id, period_start, period_end);
CREATE INDEX IF NOT EXISTS idx_social_analytics_tenant ON social.analytics (tenant_id);

CREATE TABLE IF NOT EXISTS social.assets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  type varchar(80) NOT NULL,
  url varchar(2000) NOT NULL,
  thumb_url varchar(2000),
  mime_type varchar(120),
  size_bytes bigint NOT NULL DEFAULT 0,
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_assets_created_at ON social.assets (created_at);
CREATE INDEX IF NOT EXISTS idx_social_assets_updated_at ON social.assets (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_assets_tenant_id ON social.assets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_social_assets_type ON social.assets (type);
CREATE INDEX IF NOT EXISTS idx_social_assets_tenant_type ON social.assets (tenant_id, type);
CREATE INDEX IF NOT EXISTS idx_social_assets_tenant ON social.assets (tenant_id);

CREATE TABLE IF NOT EXISTS social.campaigns (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  handle varchar(120) NOT NULL,
  objective varchar(200),
  start_at varchar(64),
  end_at varchar(64),
  status varchar(40) NOT NULL DEFAULT 'active',
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_campaigns_created_at ON social.campaigns (created_at);
CREATE INDEX IF NOT EXISTS idx_social_campaigns_updated_at ON social.campaigns (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_campaigns_end_at ON social.campaigns (end_at);
CREATE INDEX IF NOT EXISTS idx_social_campaigns_start_at ON social.campaigns (start_at);
CREATE INDEX IF NOT EXISTS idx_social_campaigns_status ON social.campaigns (status);
CREATE INDEX IF NOT EXISTS idx_social_campaigns_tenant_id ON social.campaigns (tenant_id);
  -- folded unique index uniq_social_campaigns_handle into constraint uq_social_campaigns_handle
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_social_campaigns_handle') THEN ALTER TABLE social.campaigns ADD CONSTRAINT uq_social_campaigns_handle UNIQUE (handle); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_social_campaigns_tenant_handle ON social.campaigns (tenant_id, handle);
CREATE INDEX IF NOT EXISTS idx_social_campaigns_tenant ON social.campaigns (tenant_id);

CREATE TABLE IF NOT EXISTS social.metrics (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  analytics_id varchar(36) NOT NULL,
  metric_key varchar(120) NOT NULL,
  metric_value decimal(20,6) NOT NULL DEFAULT 0,
  unit varchar(40),
  captured_at varchar(64),
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_metrics_created_at ON social.metrics (created_at);
CREATE INDEX IF NOT EXISTS idx_social_metrics_updated_at ON social.metrics (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_metrics_analytics_id ON social.metrics (analytics_id);
CREATE INDEX IF NOT EXISTS idx_social_metrics_captured_at ON social.metrics (captured_at);
CREATE INDEX IF NOT EXISTS idx_social_metrics_metric_key ON social.metrics (metric_key);
CREATE INDEX IF NOT EXISTS idx_social_metrics_tenant_id ON social.metrics (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_social_metrics_tenant_analytics_metric_unit ON social.metrics (tenant_id, analytics_id, metric_key, unit);
CREATE INDEX IF NOT EXISTS idx_social_metrics_tenant_metric_captured ON social.metrics (tenant_id, metric_key, captured_at);
CREATE INDEX IF NOT EXISTS idx_social_metrics_tenant ON social.metrics (tenant_id);

CREATE TABLE IF NOT EXISTS social.posts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  campaign_id varchar(36),
  author_ref varchar(255),
  title varchar(255),
  body text NOT NULL,
  link_url varchar(1000),
  media_json jsonb,
  status varchar(40) NOT NULL DEFAULT 'draft',
  scheduled_at varchar(64),
  published_at varchar(64),
  external_post_ref varchar(255),
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_posts_created_at ON social.posts (created_at);
CREATE INDEX IF NOT EXISTS idx_social_posts_updated_at ON social.posts (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_posts_author_ref ON social.posts (author_ref);
CREATE INDEX IF NOT EXISTS idx_social_posts_campaign_id ON social.posts (campaign_id);
CREATE INDEX IF NOT EXISTS idx_social_posts_external_post_ref ON social.posts (external_post_ref);
CREATE INDEX IF NOT EXISTS idx_social_posts_published_at ON social.posts (published_at);
CREATE INDEX IF NOT EXISTS idx_social_posts_scheduled_at ON social.posts (scheduled_at);
CREATE INDEX IF NOT EXISTS idx_social_posts_status ON social.posts (status);
CREATE INDEX IF NOT EXISTS idx_social_posts_tenant_id ON social.posts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_social_posts_tenant_campaign_status ON social.posts (tenant_id, campaign_id, status);
CREATE INDEX IF NOT EXISTS idx_social_posts_tenant ON social.posts (tenant_id);

CREATE TABLE IF NOT EXISTS social.post_tags (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  post_id varchar(36) NOT NULL,
  tag_id varchar(36) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_post_tags_created_at ON social.post_tags (created_at);
CREATE INDEX IF NOT EXISTS idx_social_post_tags_updated_at ON social.post_tags (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_post_tags_post_id ON social.post_tags (post_id);
CREATE INDEX IF NOT EXISTS idx_social_post_tags_status ON social.post_tags (status);
CREATE INDEX IF NOT EXISTS idx_social_post_tags_tag_id ON social.post_tags (tag_id);
CREATE INDEX IF NOT EXISTS idx_social_post_tags_tenant_id ON social.post_tags (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_social_post_tags_tenant_post_tag ON social.post_tags (tenant_id, post_id, tag_id);
CREATE INDEX IF NOT EXISTS idx_social_post_tags_tenant ON social.post_tags (tenant_id);

CREATE TABLE IF NOT EXISTS social.post_targets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  post_id varchar(36) NOT NULL,
  profile_id varchar(36) NOT NULL,
  provider varchar(80) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'pending',
  scheduled_at varchar(64),
  published_at varchar(64),
  external_ref varchar(255),
  error_message text,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_created_at ON social.post_targets (created_at);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_updated_at ON social.post_targets (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_external_ref ON social.post_targets (external_ref);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_post_id ON social.post_targets (post_id);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_profile_id ON social.post_targets (profile_id);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_provider ON social.post_targets (provider);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_published_at ON social.post_targets (published_at);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_scheduled_at ON social.post_targets (scheduled_at);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_status ON social.post_targets (status);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_tenant_id ON social.post_targets (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_social_post_targets_tenant_post_profile ON social.post_targets (tenant_id, post_id, profile_id);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_tenant_status_scheduled ON social.post_targets (tenant_id, status, scheduled_at);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_tenant_profile_status_scheduled ON social.post_targets (tenant_id, profile_id, status, scheduled_at);
CREATE INDEX IF NOT EXISTS idx_social_post_targets_tenant ON social.post_targets (tenant_id);

CREATE TABLE IF NOT EXISTS social.profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id varchar(36) NOT NULL,
  provider varchar(80) NOT NULL,
  profile_ref varchar(255) NOT NULL,
  username varchar(255),
  display_name varchar(255),
  profile_url varchar(1000),
  avatar_url varchar(1000),
  status varchar(40) NOT NULL DEFAULT 'active',
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  timezone varchar(64) NOT NULL DEFAULT 'UTC',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_profiles_created_at ON social.profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_social_profiles_updated_at ON social.profiles (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_profiles_account_id ON social.profiles (account_id);
CREATE INDEX IF NOT EXISTS idx_social_profiles_profile_ref ON social.profiles (profile_ref);
CREATE INDEX IF NOT EXISTS idx_social_profiles_provider ON social.profiles (provider);
CREATE INDEX IF NOT EXISTS idx_social_profiles_status ON social.profiles (status);
CREATE INDEX IF NOT EXISTS idx_social_profiles_tenant_id ON social.profiles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_social_profiles_username ON social.profiles (username);
CREATE INDEX IF NOT EXISTS idx_social_profiles_tenant ON social.profiles (tenant_id);

CREATE TABLE IF NOT EXISTS social.queue_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  profile_id varchar(36) NOT NULL,
  post_id varchar(36) NOT NULL,
  schedule_id varchar(36),
  position bigint NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'queued',
  scheduled_at varchar(64),
  published_at varchar(64),
  external_ref varchar(255),
  created_by varchar(64),
  updated_by varchar(64),
  locked_by varchar(120),
  locked_at varchar(64),
  lock_expires_at varchar(64),
  attempt_count bigint NOT NULL DEFAULT 0,
  max_attempts bigint NOT NULL DEFAULT 3,
  next_retry_at varchar(64),
  last_attempt_at varchar(64),
  last_error_code varchar(120),
  last_error_message text,
  provider_idempotency_key varchar(255),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_created_at ON social.queue_items (created_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_updated_at ON social.queue_items (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_external_ref ON social.queue_items (external_ref);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_position ON social.queue_items (position);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_post_id ON social.queue_items (post_id);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_profile_id ON social.queue_items (profile_id);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_published_at ON social.queue_items (published_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_schedule_id ON social.queue_items (schedule_id);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_scheduled_at ON social.queue_items (scheduled_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_status ON social.queue_items (status);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_tenant_id ON social.queue_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_last_attempt_at ON social.queue_items (last_attempt_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_last_error_code ON social.queue_items (last_error_code);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_lock_expires_at ON social.queue_items (lock_expires_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_locked_at ON social.queue_items (locked_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_locked_by ON social.queue_items (locked_by);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_next_retry_at ON social.queue_items (next_retry_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_provider_idempotency_key ON social.queue_items (provider_idempotency_key);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_tenant_profile_status_scheduled ON social.queue_items (tenant_id, profile_id, status, scheduled_at);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_tenant_idempotency ON social.queue_items (tenant_id, provider_idempotency_key);
CREATE INDEX IF NOT EXISTS idx_social_queue_items_tenant ON social.queue_items (tenant_id);

CREATE TABLE IF NOT EXISTS social.schedules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  timezone varchar(64) NOT NULL DEFAULT 'UTC',
  days_of_week jsonb,
  time_of_day varchar(20) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  profile_id varchar(36),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_schedules_created_at ON social.schedules (created_at);
CREATE INDEX IF NOT EXISTS idx_social_schedules_updated_at ON social.schedules (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_schedules_status ON social.schedules (status);
CREATE INDEX IF NOT EXISTS idx_social_schedules_tenant_id ON social.schedules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_social_schedules_profile_id ON social.schedules (profile_id);
CREATE INDEX IF NOT EXISTS idx_social_schedules_tenant_profile_status ON social.schedules (tenant_id, profile_id, status);
CREATE INDEX IF NOT EXISTS idx_social_schedules_tenant ON social.schedules (tenant_id);

CREATE TABLE IF NOT EXISTS social.tags (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(120) NOT NULL,
  color varchar(40),
  status varchar(40) NOT NULL DEFAULT 'active',
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_social_tags_created_at ON social.tags (created_at);
CREATE INDEX IF NOT EXISTS idx_social_tags_updated_at ON social.tags (updated_at);
CREATE INDEX IF NOT EXISTS idx_social_tags_status ON social.tags (status);
CREATE INDEX IF NOT EXISTS idx_social_tags_tenant_id ON social.tags (tenant_id);
  -- folded unique index uniq_social_tags_name into constraint uq_social_tags_name
DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'uq_social_tags_name') THEN ALTER TABLE social.tags ADD CONSTRAINT uq_social_tags_name UNIQUE (name); END IF; END $$;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_social_tags_tenant_name
    ON social.tags (tenant_id, lower(name));
CREATE INDEX IF NOT EXISTS idx_social_tags_tenant ON social.tags (tenant_id);
