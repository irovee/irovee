-- CRM pilot schema: companies + contacts. Tenant-free by construction.
-- Cross-links are logical uuid columns with no FK constraints
-- (company_id on contacts is a plain reference, resolved via outbox
-- events, never joins). Email uniqueness is global in OSS; the EE
-- overlay may rescope it per the widen-only rule.
CREATE SCHEMA IF NOT EXISTS crm;

CREATE TABLE IF NOT EXISTS crm.companies (
  id         uuid PRIMARY KEY,
  code       text NOT NULL,
  name       text NOT NULL,
  email      text NOT NULL DEFAULT '',
  phone      text NOT NULL DEFAULT '',
  status     text NOT NULL DEFAULT 'active'
               CHECK (status IN ('active','inactive','archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_crm_companies_code UNIQUE (code)
);
CREATE INDEX IF NOT EXISTS idx_crm_companies_name
  ON crm.companies (name);

CREATE TABLE IF NOT EXISTS crm.contacts (
  id          uuid PRIMARY KEY,
  company_id  uuid NULL,
  code        text NOT NULL,
  first_name  text NOT NULL,
  last_name   text NOT NULL DEFAULT '',
  email       text NOT NULL DEFAULT '',
  phone       text NOT NULL DEFAULT '',
  job_title   text NOT NULL DEFAULT '',
  status      text NOT NULL DEFAULT 'active'
                CHECK (status IN ('active','inactive','anonymized','archived')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_crm_contacts_code UNIQUE (code),
  CONSTRAINT uq_crm_contacts_email UNIQUE (email)
);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_company
  ON crm.contacts (company_id);
CREATE INDEX IF NOT EXISTS idx_crm_contacts_name
  ON crm.contacts (first_name, last_name);
