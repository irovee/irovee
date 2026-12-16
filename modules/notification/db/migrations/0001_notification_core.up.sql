-- Notification pilot schema. Four tables, no scoping columns.
-- Four tables: templates, providers, send jobs, delivery log.
CREATE SCHEMA IF NOT EXISTS notification;

CREATE TABLE IF NOT EXISTS notification.templates (
  id           uuid PRIMARY KEY,
  name         text NOT NULL,
  channel      text NOT NULL,
  subject      text NOT NULL DEFAULT '',
  body         text NOT NULL DEFAULT '',
  locale       text NOT NULL DEFAULT 'en',
  provider_id  uuid NULL,
  enabled      boolean NOT NULL DEFAULT true,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_templates_channel
  ON notification.templates (channel) WHERE enabled;

CREATE TABLE IF NOT EXISTS notification.providers (
  id         uuid PRIMARY KEY,
  name       text NOT NULL,
  channel    text NOT NULL,
  type       text NOT NULL DEFAULT 'local',
  settings   jsonb NOT NULL DEFAULT '{}',
  enabled    boolean NOT NULL DEFAULT true,
  is_default boolean NOT NULL DEFAULT false,
  status     text NOT NULL DEFAULT 'ready',
  from_name  text NOT NULL DEFAULT '',
  from_email text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_providers_channel
  ON notification.providers (channel) WHERE enabled;

CREATE TABLE IF NOT EXISTS notification.send_jobs (
  id            uuid PRIMARY KEY,
  status        text NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','running','done','failed')),
  scheduled_at  timestamptz NULL,
  started_at    timestamptz NULL,
  finished_at   timestamptz NULL,
  total_count   integer NOT NULL DEFAULT 0,
  success_count integer NOT NULL DEFAULT 0,
  failed_count  integer NOT NULL DEFAULT 0,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notification.delivery_log (
  id                  uuid PRIMARY KEY,
  notification_id     uuid NULL,
  channel             text NOT NULL,
  status              text NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending','sent','failed')),
  provider_message_id text NOT NULL DEFAULT '',
  error_message       text NOT NULL DEFAULT '',
  metadata            jsonb NOT NULL DEFAULT '{}',
  sent_at             timestamptz NULL,
  delivered_at        timestamptz NULL,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notification_deliverylog_status
  ON notification.delivery_log (status, created_at);

-- Contacts: fifth table, carries the unique-email constraint that the
-- A future overlay may rescope email uniqueness with a leading scope column. Reason:
-- proves overlay constraint replacement on a real unique constraint.
CREATE TABLE IF NOT EXISTS notification.contacts (
  id         uuid PRIMARY KEY,
  email      text NOT NULL,
  name       text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_notification_contacts_email UNIQUE (email)
);
