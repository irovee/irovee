-- Site pilot schema: tenant-free by construction (scoping columns
-- arrive via EE overlays). Full legacy field parity so the move loses
-- nothing; serving-state columns (verification/TLS/routing/decay)
-- travel with the row and resume post-cutover. Hostname uniqueness is
-- global-while-active at this layer (DNS correctness); the EE tier
-- adds the tenant/partner triple.
CREATE SCHEMA IF NOT EXISTS site;

CREATE TABLE IF NOT EXISTS site.domains (
  id                    uuid PRIMARY KEY,
  hostname              text NOT NULL,
  site_id               uuid NOT NULL,
  environment_id        uuid NOT NULL,
  surface_key           text NOT NULL DEFAULT 'customer_web',
  kind                  text NOT NULL DEFAULT 'custom'
                        CHECK (kind IN ('platform', 'custom')),
  role                  text NOT NULL DEFAULT 'alias'
                        CHECK (role IN ('primary', 'alias')),
  verification_status   text NOT NULL DEFAULT 'pending'
                        CHECK (verification_status IN ('pending', 'verified', 'failed', 'legacy_active')),
  verification_name     text,
  verification_value    text,
  routing_record_type   text,
  routing_record_name   text,
  routing_record_value  text,
  routing_status        text NOT NULL DEFAULT 'pending'
                        CHECK (routing_status IN ('pending', 'ready', 'failed')),
  tls_status            text NOT NULL DEFAULT 'pending'
                        CHECK (tls_status IN ('pending', 'provisioning', 'ready', 'failed')),
  verified_at           timestamptz,
  certificate_expires_at timestamptz,
  last_checked_at       timestamptz,
  retry_count           integer NOT NULL DEFAULT 0,
  next_retry_at         timestamptz,
  error_code            text,
  error_message         text,
  created_by            text NOT NULL DEFAULT '',
  updated_by            text NOT NULL DEFAULT '',
  deleted_at            timestamptz,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_site_domains_active_hostname
  ON site.domains (hostname) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_site_domains_primary_per_site
  ON site.domains (site_id) WHERE role = 'primary' AND deleted_at IS NULL;
