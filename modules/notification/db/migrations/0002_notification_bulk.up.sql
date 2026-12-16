-- Pilot OSS DDL for notification: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS notification;

CREATE TABLE IF NOT EXISTS notification.audiences (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  description text,
  default_from_name varchar(200),
  default_from_email varchar(200),
  default_reply_to varchar(200),
  settings jsonb,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_audiences_created_at ON notification.audiences (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_audiences_updated_at ON notification.audiences (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_audiences_tenant_id ON notification.audiences (tenant_id);

CREATE TABLE IF NOT EXISTS notification.campaigns (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  audience_id varchar(36) NOT NULL,
  template_id varchar(36),
  provider_id varchar(36),
  name varchar(200) NOT NULL,
  subject varchar(400),
  type varchar(40) NOT NULL DEFAULT '',
  status varchar(40) NOT NULL DEFAULT '',
  settings jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  scheduled_at timestamptz,
  sent_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_campaigns_created_at ON notification.campaigns (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_campaigns_updated_at ON notification.campaigns (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_campaigns_audience_id ON notification.campaigns (audience_id);
CREATE INDEX IF NOT EXISTS idx_notification_campaigns_provider_id ON notification.campaigns (provider_id);
CREATE INDEX IF NOT EXISTS idx_notification_campaigns_template_id ON notification.campaigns (template_id);
CREATE INDEX IF NOT EXISTS idx_notification_campaigns_tenant_id ON notification.campaigns (tenant_id);

CREATE TABLE IF NOT EXISTS notification.campaign_contents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  campaign_id varchar(36) NOT NULL,
  html text,
  text text,
  json jsonb,
  preview_text text,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_campaign_contents_created_at ON notification.campaign_contents (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_campaign_contents_updated_at ON notification.campaign_contents (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_campaign_contents_campaign_id ON notification.campaign_contents (campaign_id);
CREATE INDEX IF NOT EXISTS idx_notification_campaign_contents_tenant_id ON notification.campaign_contents (tenant_id);

CREATE TABLE IF NOT EXISTS notification.contact_tags (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  audience_id varchar(36) NOT NULL,
  contact_id varchar(36) NOT NULL,
  tag_id varchar(36) NOT NULL,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_contact_tags_created_at ON notification.contact_tags (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_contact_tags_updated_at ON notification.contact_tags (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_contact_tags_audience_id ON notification.contact_tags (audience_id);
CREATE INDEX IF NOT EXISTS idx_notification_contact_tags_contact_id ON notification.contact_tags (contact_id);
CREATE INDEX IF NOT EXISTS idx_notification_contact_tags_tag_id ON notification.contact_tags (tag_id);
CREATE INDEX IF NOT EXISTS idx_notification_contact_tags_tenant_id ON notification.contact_tags (tenant_id);

CREATE TABLE IF NOT EXISTS notification.delivery_logs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  notification_id varchar(36) NOT NULL,
  channel varchar(40) NOT NULL,
  status varchar(40) NOT NULL DEFAULT '',
  error_message text,
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  sent_at timestamptz,
  delivered_at timestamptz,
  provider_id varchar(36),
  provider_message_id varchar(200),
  request_snapshot jsonb,
  response_snapshot jsonb,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_logs_created_at ON notification.delivery_logs (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_logs_updated_at ON notification.delivery_logs (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_logs_channel ON notification.delivery_logs (channel);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_logs_notification_id ON notification.delivery_logs (notification_id);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_logs_tenant_id ON notification.delivery_logs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_logs_tenant_provider_message ON notification.delivery_logs (tenant_id, provider_id, provider_message_id) WHERE provider_message_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS notification.device_endpoints (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  user_id varchar(36),
  audience_id varchar(36),
  platform varchar(40) NOT NULL,
  device_id varchar(200),
  token text,
  endpoint text,
  p256dh text,
  auth text,
  locale varchar(20),
  timezone varchar(60),
  enabled boolean NOT NULL DEFAULT FALSE,
  created_by varchar(64),
  updated_by varchar(64),
  last_seen_at timestamptz,
  app_id varchar(120) NOT NULL DEFAULT 'default',
  contact_id varchar(36),
  disabled_at timestamptz,
  expires_at timestamptz,
  metadata jsonb NOT NULL DEFAULT '{}',
  status varchar(40) NOT NULL DEFAULT 'active',
  token_hash varchar(128),
  token_hash_algorithm varchar(40) NOT NULL DEFAULT 'hmac_sha256',
  token_hash_key_version varchar(80),
  user_ref varchar(120),
  CHECK (platform IN ('ios', 'android', 'web')),
  CHECK (status IN ('active', 'disabled', 'invalid', 'expired')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_device_endpoints_created_at ON notification.device_endpoints (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_device_endpoints_updated_at ON notification.device_endpoints (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_device_endpoints_audience_id ON notification.device_endpoints (audience_id);
CREATE INDEX IF NOT EXISTS idx_notification_device_endpoints_platform ON notification.device_endpoints (platform);
CREATE INDEX IF NOT EXISTS idx_notification_device_endpoints_tenant_id ON notification.device_endpoints (tenant_id);
CREATE INDEX IF NOT EXISTS idx_notification_device_endpoints_user_id ON notification.device_endpoints (user_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_notification_device_endpoints_tenant_app_platform_hash ON notification.device_endpoints (tenant_id, app_id, platform, token_hash) WHERE token_hash IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notification_device_endpoints_tenant_user_ref ON notification.device_endpoints (tenant_id, user_ref);
CREATE INDEX IF NOT EXISTS idx_notification_device_endpoints_user_ref ON notification.device_endpoints (user_ref);

CREATE TABLE IF NOT EXISTS notification.journeys (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  audience_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT '',
  trigger_type varchar(80) NOT NULL,
  trigger_config jsonb,
  entry_rules jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_journeys_created_at ON notification.journeys (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_journeys_updated_at ON notification.journeys (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_journeys_audience_id ON notification.journeys (audience_id);
CREATE INDEX IF NOT EXISTS idx_notification_journeys_tenant_id ON notification.journeys (tenant_id);

CREATE TABLE IF NOT EXISTS notification.journey_steps (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  journey_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  step_type varchar(80) NOT NULL,
  config jsonb,
  position integer NOT NULL DEFAULT 0,
  delay_seconds integer NOT NULL DEFAULT 0,
  next_step_id varchar(36),
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_journey_steps_created_at ON notification.journey_steps (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_journey_steps_updated_at ON notification.journey_steps (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_journey_steps_journey_id ON notification.journey_steps (journey_id);
CREATE INDEX IF NOT EXISTS idx_notification_journey_steps_next_step_id ON notification.journey_steps (next_step_id);
CREATE INDEX IF NOT EXISTS idx_notification_journey_steps_tenant_id ON notification.journey_steps (tenant_id);

CREATE TABLE IF NOT EXISTS notification.notifications (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  template_id varchar(36),
  provider_id varchar(36),
  channel varchar(40) NOT NULL,
  recipient varchar(400) NOT NULL,
  subject varchar(400),
  body text,
  payload jsonb,
  status varchar(40) NOT NULL DEFAULT '',
  error_message text,
  created_by varchar(64),
  updated_by varchar(64),
  scheduled_at timestamptz,
  sent_at timestamptz,
  delivered_at timestamptz,
  class varchar(40),
  topic varchar(120),
  priority varchar(40),
  user_ref varchar(120),
  contact_id varchar(36),
  source_module varchar(120),
  source_ref varchar(200),
  read_at timestamptz,
  dismissed_at timestamptz,
  archived_at timestamptz,
  expires_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notification.notifications (created_at);
CREATE INDEX IF NOT EXISTS idx_notifications_updated_at ON notification.notifications (updated_at);
CREATE INDEX IF NOT EXISTS idx_notifications_channel ON notification.notifications (channel);
CREATE INDEX IF NOT EXISTS idx_notifications_provider_id ON notification.notifications (provider_id);
CREATE INDEX IF NOT EXISTS idx_notifications_status ON notification.notifications (status);
CREATE INDEX IF NOT EXISTS idx_notifications_template_id ON notification.notifications (template_id);
CREATE INDEX IF NOT EXISTS idx_notifications_tenant_id ON notification.notifications (tenant_id);
CREATE INDEX IF NOT EXISTS idx_notifications_tenant_in_app_inbox ON notification.notifications (tenant_id, user_ref, archived_at, expires_at, read_at, created_at);

CREATE TABLE IF NOT EXISTS notification.events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  notification_id varchar(36) NOT NULL,
  event_type varchar(80) NOT NULL,
  metadata jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  occurred_at timestamptz,
  provider_id varchar(36),
  provider_event_id varchar(200),
  provider_message_id varchar(200),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_events_created_at ON notification.events (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_events_updated_at ON notification.events (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_events_event_type ON notification.events (event_type);
CREATE INDEX IF NOT EXISTS idx_notification_events_notification_id ON notification.events (notification_id);
CREATE INDEX IF NOT EXISTS idx_notification_events_tenant_id ON notification.events (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_notification_events_tenant_provider_event ON notification.events (tenant_id, provider_id, provider_event_id) WHERE provider_event_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS notification.preferences (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  user_id varchar(36) NOT NULL,
  channel varchar(40) NOT NULL,
  enabled boolean NOT NULL DEFAULT FALSE,
  settings jsonb,
  created_by varchar(64),
  updated_by varchar(64),
  user_ref varchar(120),
  topic varchar(120),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_preferences_created_at ON notification.preferences (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_preferences_updated_at ON notification.preferences (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_preferences_channel ON notification.preferences (channel);
CREATE INDEX IF NOT EXISTS idx_notification_preferences_tenant_id ON notification.preferences (tenant_id);
CREATE INDEX IF NOT EXISTS idx_notification_preferences_user_id ON notification.preferences (user_id);
CREATE INDEX IF NOT EXISTS idx_notification_preferences_tenant_lookup ON notification.preferences (tenant_id, user_id, user_ref, channel, topic);

CREATE TABLE IF NOT EXISTS notification.push_credentials (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider_id varchar(36),
  platform varchar(40) NOT NULL,
  key_id varchar(120),
  team_id varchar(120),
  bundle_id varchar(200),
  credentials jsonb,
  vapid_public_key text,
  vapid_private_key text,
  enabled boolean NOT NULL DEFAULT FALSE,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_push_credentials_created_at ON notification.push_credentials (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_push_credentials_updated_at ON notification.push_credentials (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_push_credentials_platform ON notification.push_credentials (platform);
CREATE INDEX IF NOT EXISTS idx_notification_push_credentials_provider_id ON notification.push_credentials (provider_id);
CREATE INDEX IF NOT EXISTS idx_notification_push_credentials_tenant_id ON notification.push_credentials (tenant_id);

CREATE TABLE IF NOT EXISTS notification.segments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  audience_id varchar(36) NOT NULL,
  name varchar(200) NOT NULL,
  type varchar(40) NOT NULL,
  definition jsonb,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_segments_created_at ON notification.segments (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_segments_updated_at ON notification.segments (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_segments_audience_id ON notification.segments (audience_id);
CREATE INDEX IF NOT EXISTS idx_notification_segments_tenant_id ON notification.segments (tenant_id);

CREATE TABLE IF NOT EXISTS notification.segment_members (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  segment_id varchar(36) NOT NULL,
  contact_id varchar(36) NOT NULL,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_segment_members_created_at ON notification.segment_members (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_segment_members_updated_at ON notification.segment_members (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_segment_members_contact_id ON notification.segment_members (contact_id);
CREATE INDEX IF NOT EXISTS idx_notification_segment_members_segment_id ON notification.segment_members (segment_id);
CREATE INDEX IF NOT EXISTS idx_notification_segment_members_tenant_id ON notification.segment_members (tenant_id);

CREATE TABLE IF NOT EXISTS notification.suppressions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  audience_id varchar(36),
  contact_id varchar(36),
  channel varchar(40) NOT NULL,
  reason varchar(200),
  source varchar(100),
  notes text,
  created_by varchar(64),
  updated_by varchar(64),
  suppressed_at timestamptz,
  topic varchar(120),
  recipient_hash varchar(128),
  recipient_hash_algorithm varchar(40) NOT NULL DEFAULT 'hmac_sha256',
  recipient_hash_key_version varchar(80),
  expires_at timestamptz,
  reversed_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_suppressions_created_at ON notification.suppressions (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_suppressions_updated_at ON notification.suppressions (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_suppressions_audience_id ON notification.suppressions (audience_id);
CREATE INDEX IF NOT EXISTS idx_notification_suppressions_channel ON notification.suppressions (channel);
CREATE INDEX IF NOT EXISTS idx_notification_suppressions_contact_id ON notification.suppressions (contact_id);
CREATE INDEX IF NOT EXISTS idx_notification_suppressions_tenant_id ON notification.suppressions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_notification_suppressions_tenant_lookup ON notification.suppressions (tenant_id, channel, topic, contact_id, recipient_hash, expires_at);

CREATE TABLE IF NOT EXISTS notification.tags (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  audience_id varchar(36) NOT NULL,
  name varchar(120) NOT NULL,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_tags_created_at ON notification.tags (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_tags_updated_at ON notification.tags (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_tags_audience_id ON notification.tags (audience_id);
CREATE INDEX IF NOT EXISTS idx_notification_tags_tenant_id ON notification.tags (tenant_id);

CREATE TABLE IF NOT EXISTS notification.webhooks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  audience_id varchar(36),
  url text NOT NULL,
  secret varchar(200),
  events jsonb,
  enabled boolean NOT NULL DEFAULT FALSE,
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_webhooks_created_at ON notification.webhooks (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_webhooks_updated_at ON notification.webhooks (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_webhooks_audience_id ON notification.webhooks (audience_id);
CREATE INDEX IF NOT EXISTS idx_notification_webhooks_tenant_id ON notification.webhooks (tenant_id);

CREATE TABLE IF NOT EXISTS notification.tenant_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  marketing_default varchar(40) NOT NULL DEFAULT 'opt_in_required',
  transactional_bypass_opt_out boolean NOT NULL DEFAULT TRUE,
  message_body_retention_days integer NOT NULL DEFAULT 90,
  provider_payload_retention_days integer NOT NULL DEFAULT 30,
  webhook_payload_retention_days integer NOT NULL DEFAULT 30,
  recipient_hash_algorithm varchar(40) NOT NULL DEFAULT 'hmac_sha256',
  token_hash_algorithm varchar(40) NOT NULL DEFAULT 'hmac_sha256',
  hash_key_ref varchar(300) NOT NULL,
  current_hash_key_version varchar(80) NOT NULL,
  previous_hash_key_versions jsonb NOT NULL DEFAULT '[]'::jsonb,
  updated_by varchar(120) NOT NULL,
  CONSTRAINT uq_notification_tenant_policies_legacy_key UNIQUE (tenant_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_tenant_policies_updated_at ON notification.tenant_policies (updated_at);
CREATE INDEX IF NOT EXISTS idx_notification_tenant_policies_created_at ON notification.tenant_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_tenant_policies_tenant_id ON notification.tenant_policies (tenant_id);

CREATE TABLE IF NOT EXISTS notification.tenant_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  partner_id varchar(64),
  display_name varchar(200) NOT NULL DEFAULT '',
  logo_url text NOT NULL DEFAULT '',
  primary_color varchar(20) NOT NULL DEFAULT '#2563eb',
  reply_to_email varchar(320) NOT NULL DEFAULT '',
  footer_text text NOT NULL DEFAULT '',
  default_locale varchar(20) NOT NULL DEFAULT 'en',
  timezone varchar(80) NOT NULL DEFAULT 'UTC',
  bootstrap_status varchar(40) NOT NULL DEFAULT 'ready',
  initialized_at timestamptz NOT NULL DEFAULT NOW(),
  created_by varchar(64) NOT NULL DEFAULT 'notification_bootstrap',
  updated_by varchar(64) NOT NULL DEFAULT 'notification_bootstrap',
  CONSTRAINT uq_notification_tenant_profiles_legacy_key UNIQUE (tenant_id),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_tenant_profiles_partner ON notification.tenant_profiles (partner_id) WHERE partner_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notification_tenant_profiles_tenant_id ON notification.tenant_profiles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_notification_tenant_profiles_created_at ON notification.tenant_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_tenant_profiles_updated_at ON notification.tenant_profiles (updated_at);

CREATE TABLE IF NOT EXISTS notification.template_catalog (
  id uuid PRIMARY KEY,
  legacy_id varchar(64),
  scope_type varchar(20) NOT NULL,
  scope_id varchar(64) NOT NULL DEFAULT '',
  template_key varchar(160) NOT NULL,
  channel varchar(40) NOT NULL,
  locale varchar(20) NOT NULL DEFAULT 'en',
  version integer NOT NULL,
  notification_class varchar(40) NOT NULL DEFAULT 'transactional',
  subject text NOT NULL DEFAULT '',
  body text NOT NULL,
  variables jsonb NOT NULL DEFAULT '[]'::jsonb,
  platform_delivery_allowed boolean NOT NULL DEFAULT FALSE,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by varchar(64) NOT NULL DEFAULT 'platform_seed',
  updated_by varchar(64) NOT NULL DEFAULT 'platform_seed',
  CONSTRAINT uq_notification_template_catalog_channel_locale_scope_id_scope_type_template_key_version UNIQUE (scope_type, scope_id, template_key, channel, locale, version),
  CONSTRAINT uq_notification_template_catalog_legacy_key UNIQUE (legacy_id),
  CHECK (scope_type IN ('platform', 'partner')),
  CHECK (status IN ('draft', 'active', 'retired')),
  CHECK (notification_class IN ('transactional', 'operational', 'marketing')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_template_catalog_resolution ON notification.template_catalog (scope_type, scope_id, template_key, channel, locale, status, version);
CREATE INDEX IF NOT EXISTS idx_notification_template_catalog_created_at ON notification.template_catalog (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_template_catalog_updated_at ON notification.template_catalog (updated_at);

CREATE TABLE IF NOT EXISTS notification.template_overrides (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  template_key varchar(160) NOT NULL,
  channel varchar(40) NOT NULL,
  locale varchar(20) NOT NULL DEFAULT 'en',
  version integer NOT NULL,
  notification_class varchar(40) NOT NULL DEFAULT 'transactional',
  subject text NOT NULL DEFAULT '',
  body text NOT NULL,
  variables jsonb NOT NULL DEFAULT '[]'::jsonb,
  platform_delivery_allowed boolean NOT NULL DEFAULT FALSE,
  status varchar(20) NOT NULL DEFAULT 'active',
  created_by varchar(64) NOT NULL,
  updated_by varchar(64) NOT NULL,
  CONSTRAINT uq_notification_template_override_version UNIQUE (tenant_id, template_key, channel, locale, version),
  CHECK (status IN ('draft', 'active', 'retired')),
  CHECK (notification_class IN ('transactional', 'operational', 'marketing')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_template_override_resolution ON notification.template_overrides (tenant_id, template_key, channel, locale, status, version);
CREATE INDEX IF NOT EXISTS idx_notification_template_override_created_at ON notification.template_overrides (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_template_override_updated_at ON notification.template_overrides (updated_at);

CREATE TABLE IF NOT EXISTS notification.configuration_audits (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(120) NOT NULL,
  resource_type varchar(80) NOT NULL,
  resource_key varchar(200) NOT NULL DEFAULT '',
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  actor_id varchar(64) NOT NULL,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_configuration_audits_tenant_created ON notification.configuration_audits (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_notification_configuration_audits_created_at ON notification.configuration_audits (created_at);

CREATE TABLE IF NOT EXISTS notification.provisioning_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (tenant_id::text ~* '^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'),
  command_id uuid NOT NULL CHECK (command_id::text ~* '^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'),
  provisioning_run_id uuid NOT NULL CHECK (provisioning_run_id::text ~* '^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'),
  input_digest char(64) NOT NULL CHECK (input_digest ~ '^[0-9a-f]{64}$'),
  status varchar(40) NOT NULL CHECK (status = 'accepted'),
  result_digest char(64) NOT NULL CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  notification_id uuid NOT NULL,
  send_job_id uuid NOT NULL,
  administrator_id uuid NOT NULL CHECK (administrator_id::text ~* '^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'),
  actor_ref varchar(200) NOT NULL,
  CONSTRAINT uq_notification_provisioning_receipts_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_notification_provisioning_receipts_notification_id_tenant_id UNIQUE (tenant_id, notification_id),
  CONSTRAINT uq_notification_provisioning_receipts_send_job_id_tenant_id UNIQUE (tenant_id, send_job_id),
  CHECK (id::text ~* '^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_provisioning_receipts_run ON notification.provisioning_receipts (tenant_id, provisioning_run_id, created_at);
CREATE INDEX IF NOT EXISTS idx_notification_provisioning_receipts_cursor ON notification.provisioning_receipts (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_notification_provisioning_receipts_created_at ON notification.provisioning_receipts (created_at);

CREATE TABLE IF NOT EXISTS notification.commerce_acceptances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  source_event_id uuid NOT NULL,
  source_module text NOT NULL,
  source_event_type text NOT NULL,
  source_version integer NOT NULL CHECK (source_version = 1),
  aggregate_ref text NOT NULL,
  customer_ref text NOT NULL DEFAULT '',
  recipient_ref text NOT NULL,
  communication_ref text NOT NULL,
  correlation_id uuid NOT NULL,
  causation_id uuid NOT NULL,
  template_key text NOT NULL,
  locale text NOT NULL,
  variables jsonb NOT NULL CHECK (jsonb_typeof(variables) = 'array'),
  input_digest text NOT NULL CHECK (length(input_digest) = 64),
  notification_id uuid NOT NULL,
  send_job_id uuid NOT NULL,
  status text NOT NULL CHECK (status IN ('accepted_pending_recipient','queued')),
  resolved_at timestamptz,
  delivery_ref text,
  resolution_locale varchar(20),
  CONSTRAINT uq_notification_commerce_acceptances_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_notification_commerce_acceptances_source_event_id_tenant_id UNIQUE (tenant_id, source_event_id),
  CONSTRAINT uq_notification_commerce_acceptances_communication_ref_tenant_id UNIQUE (tenant_id, communication_ref),
  CHECK (source_version IN (1, 3)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_commerce_correlation ON notification.commerce_acceptances (tenant_id, correlation_id, created_at);
CREATE INDEX IF NOT EXISTS idx_notification_commerce_pending ON notification.commerce_acceptances (tenant_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_notification_commerce_created_at ON notification.commerce_acceptances (created_at);
CREATE INDEX IF NOT EXISTS idx_notification_commerce_delivery_ref ON notification.commerce_acceptances (tenant_id, delivery_ref) WHERE delivery_ref IS NOT NULL;

CREATE TABLE IF NOT EXISTS notification.delivery_outcomes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  request_ref varchar(200) NOT NULL,
  communication_ref varchar(200) NOT NULL,
  send_job_ref varchar(36) NOT NULL,
  notification_ref varchar(36) NOT NULL,
  outcome varchar(32) NOT NULL CHECK (outcome IN ('succeeded', 'failed', 'recoverable_unknown', 'dead_lettered')),
  attempt integer NOT NULL CHECK (attempt > 0),
  reason_code varchar(120) NOT NULL,
  provider_summary_digest char(64) NOT NULL CHECK (provider_summary_digest ~ '^[0-9a-f]{64}$'),
  correlation_id uuid NOT NULL,
  causation_id uuid NOT NULL,
  event_id uuid NOT NULL,
  audit_event_id uuid NOT NULL,
  occurred_at timestamptz NOT NULL,
  CONSTRAINT uq_notification_delivery_outcomes_attempt_outcome_send_job_ref_tenant_id UNIQUE (tenant_id, send_job_ref, outcome, attempt),
  CONSTRAINT uq_notification_delivery_outcomes_event_id_tenant_id UNIQUE (tenant_id, event_id),
  CONSTRAINT uq_notification_delivery_outcomes_audit_event_id_tenant_id UNIQUE (tenant_id, audit_event_id),
  CHECK (uuid_extract_version(id) = 7),
  CHECK (uuid_extract_version(tenant_id) = 7),
  CHECK (uuid_extract_version(correlation_id) = 7),
  CHECK (uuid_extract_version(causation_id) = 7),
  CHECK (uuid_extract_version(event_id) = 7),
  CHECK (uuid_extract_version(audit_event_id) = 7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_outcomes_tenant_notification ON notification.delivery_outcomes (tenant_id, notification_ref, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_outcomes_tenant_request ON notification.delivery_outcomes (tenant_id, request_ref, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_outcomes_tenant_created ON notification.delivery_outcomes (tenant_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_notification_delivery_outcomes_created_cursor ON notification.delivery_outcomes (created_at, id);

CREATE TABLE IF NOT EXISTS notification.test_recipients (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  added_by varchar(160) NOT NULL,
  email varchar(320) NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_test_recipients_tenant ON notification.test_recipients (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_notification_test_recipients_tenant_email
    ON notification.test_recipients (tenant_id, lower(email));

CREATE TABLE IF NOT EXISTS notification.app_workspaces (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_app_workspaces_tenant ON notification.app_workspaces (tenant_id);
