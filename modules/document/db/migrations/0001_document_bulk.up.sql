-- Pilot OSS DDL for document: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS document;

CREATE TABLE IF NOT EXISTS document.documents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_documents_code ON document.documents (code);
CREATE INDEX IF NOT EXISTS idx_document_documents_created_at ON document.documents (created_at);
CREATE INDEX IF NOT EXISTS idx_document_documents_deleted_at ON document.documents (deleted_at);
CREATE INDEX IF NOT EXISTS idx_document_documents_status ON document.documents (status);
CREATE INDEX IF NOT EXISTS idx_document_documents_tenant ON document.documents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_document_documents_tenant_id ON document.documents (tenant_id);
CREATE INDEX IF NOT EXISTS idx_document_documents_updated_at ON document.documents (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_document_documents_tenant_id ON document.documents (id, tenant_id);

CREATE TABLE IF NOT EXISTS document.document_files (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  checksum varchar(128) NOT NULL,
  file_size_bytes bigint NOT NULL,
  malware_scan_status varchar(24) NOT NULL DEFAULT 'PENDING',
  mime_type varchar(160) NOT NULL,
  original_filename varchar(255) NOT NULL,
  scanned_at timestamptz,
  CHECK (malware_scan_status IN ('PENDING', 'CLEAN', 'INFECTED', 'FAILED')),
  CHECK (status IN ('DRAFT', 'ACTIVE', 'INACTIVE', 'ARCHIVED')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_document_files_code ON document.document_files (code);
CREATE INDEX IF NOT EXISTS idx_document_document_files_created_at ON document.document_files (created_at);
CREATE INDEX IF NOT EXISTS idx_document_document_files_deleted_at ON document.document_files (deleted_at);
CREATE INDEX IF NOT EXISTS idx_document_document_files_status ON document.document_files (status);
CREATE INDEX IF NOT EXISTS idx_document_document_files_tenant ON document.document_files (tenant_id);
CREATE INDEX IF NOT EXISTS idx_document_document_files_tenant_id ON document.document_files (tenant_id);
CREATE INDEX IF NOT EXISTS idx_document_document_files_updated_at ON document.document_files (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_document_document_files_tenant_id ON document.document_files (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_document_document_files_checksum ON document.document_files (checksum);
CREATE INDEX IF NOT EXISTS idx_document_document_files_malware_scan_status ON document.document_files (malware_scan_status);

CREATE TABLE IF NOT EXISTS document.document_templates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(80) NOT NULL,
  description text,
  metadata_json jsonb,
  name varchar(200) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'draft',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_document_templates_code ON document.document_templates (code);
CREATE INDEX IF NOT EXISTS idx_document_document_templates_created_at ON document.document_templates (created_at);
CREATE INDEX IF NOT EXISTS idx_document_document_templates_deleted_at ON document.document_templates (deleted_at);
CREATE INDEX IF NOT EXISTS idx_document_document_templates_status ON document.document_templates (status);
CREATE INDEX IF NOT EXISTS idx_document_document_templates_tenant ON document.document_templates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_document_document_templates_tenant_id ON document.document_templates (tenant_id);
CREATE INDEX IF NOT EXISTS idx_document_document_templates_updated_at ON document.document_templates (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_document_document_templates_tenant_id ON document.document_templates (id, tenant_id);

CREATE TABLE IF NOT EXISTS document.records (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_key varchar(120) NOT NULL,
  title varchar(500) NOT NULL,
  classification_policy_id uuid NOT NULL,
  folder_id uuid,
  owner_subject_ref varchar(160),
  current_version_id uuid,
  retention_binding_id uuid,
  deleted_at timestamptz,
  deleted_by uuid,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_records_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_records_record_key_tenant_id UNIQUE (tenant_id, record_key),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_records_status ON document.records (tenant_id, status, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_records_folder ON document.records (tenant_id, folder_id, status, id);
CREATE INDEX IF NOT EXISTS idx_document_records_tenant_cursor ON document.records (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_records_current_version_fk ON document.records (tenant_id, current_version_id);
CREATE INDEX IF NOT EXISTS idx_document_records_classification_fk ON document.records (tenant_id, classification_policy_id);
CREATE INDEX IF NOT EXISTS idx_document_records_retention_fk ON document.records (tenant_id, retention_binding_id);
CREATE INDEX IF NOT EXISTS idx_document_records_soft_delete ON document.records (tenant_id, deleted_at, id);
CREATE INDEX IF NOT EXISTS idx_document_records_created_at ON document.records (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_records_updated_at ON document.records (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_records_deleted_at ON document.records (deleted_at, id);

CREATE TABLE IF NOT EXISTS document.versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_id uuid NOT NULL,
  version_number bigint NOT NULL CHECK (version_number>0),
  source_version_id uuid,
  metadata_schema_version_id uuid,
  content_manifest_checksum varchar(128) NOT NULL,
  change_summary text,
  published_at timestamptz,
  published_by uuid,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_versions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_versions_record_id_tenant_id_version_number UNIQUE (tenant_id, record_id, version_number),
  CONSTRAINT uq_document_versions_content_manifest_checksum_record_id_tenant_id UNIQUE (tenant_id, record_id, content_manifest_checksum),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_versions_record ON document.versions (tenant_id, record_id, version_number, id);
CREATE INDEX IF NOT EXISTS idx_document_versions_tenant_cursor ON document.versions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_versions_source_fk ON document.versions (tenant_id, source_version_id);
CREATE INDEX IF NOT EXISTS idx_document_versions_metadata_fk ON document.versions (tenant_id, metadata_schema_version_id);
CREATE INDEX IF NOT EXISTS idx_document_versions_created_at ON document.versions (created_at, id);

CREATE TABLE IF NOT EXISTS document.blobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  provider_key varchar(80) NOT NULL,
  object_key varchar(1024) NOT NULL,
  checksum_algorithm varchar(24) NOT NULL,
  checksum_value varchar(128) NOT NULL,
  size_bytes bigint NOT NULL CHECK (size_bytes>=0),
  media_type varchar(255) NOT NULL,
  encryption_key_ref varchar(255) NOT NULL,
  encryption_key_version_ref varchar(128),
  region varchar(80) NOT NULL,
  storage_class varchar(80) NOT NULL,
  custody_status varchar(24) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_blobs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_blobs_object_key_provider_key_tenant_id UNIQUE (tenant_id, provider_key, object_key),
  CONSTRAINT uq_document_blobs_checksum_algorithm_checksum_value_size_bytes_tenant_id UNIQUE (tenant_id, checksum_algorithm, checksum_value, size_bytes),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_blobs_custody ON document.blobs (tenant_id, custody_status, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_blobs_tenant_cursor ON document.blobs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_blobs_created_at ON document.blobs (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_blobs_updated_at ON document.blobs (updated_at, id);

CREATE TABLE IF NOT EXISTS document.version_blobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_id uuid NOT NULL,
  blob_id uuid NOT NULL,
  role varchar(32) NOT NULL,
  ordinal integer NOT NULL DEFAULT 0 CHECK (ordinal>=0),
  binding_checksum varchar(128) NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_version_blobs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_version_blobs_ordinal_role_tenant_id_version_id UNIQUE (tenant_id, version_id, role, ordinal),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_version_blobs_blob ON document.version_blobs (tenant_id, blob_id, id);
CREATE INDEX IF NOT EXISTS idx_document_version_blobs_tenant_cursor ON document.version_blobs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_version_blobs_version_fk ON document.version_blobs (tenant_id, version_id);
CREATE INDEX IF NOT EXISTS idx_document_version_blobs_blob_fk ON document.version_blobs (tenant_id, blob_id);
CREATE INDEX IF NOT EXISTS idx_document_version_blobs_created_at ON document.version_blobs (created_at, id);

CREATE TABLE IF NOT EXISTS document.folders (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  folder_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  parent_folder_id uuid,
  path_cache text NOT NULL,
  depth integer NOT NULL DEFAULT 0 CHECK (depth>=0),
  inheritance_mode varchar(24) NOT NULL DEFAULT 'inherit',
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_folders_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_folders_folder_key_tenant_id UNIQUE (tenant_id, folder_key),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (parent_folder_id IS NULL OR parent_folder_id<>id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_folders_parent ON document.folders (tenant_id, parent_folder_id, status, name, id);
CREATE INDEX IF NOT EXISTS idx_document_folders_tenant_cursor ON document.folders (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_folders_created_at ON document.folders (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_folders_updated_at ON document.folders (updated_at, id);

CREATE TABLE IF NOT EXISTS document.folder_members (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  folder_id uuid NOT NULL,
  record_id uuid NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_folder_members_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_document_folder_member_active ON document.folder_members (tenant_id, folder_id, record_id) WHERE effective_to IS NULL;
CREATE INDEX IF NOT EXISTS idx_document_folder_members_tenant_cursor ON document.folder_members (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_folder_members_folder_fk ON document.folder_members (tenant_id, folder_id);
CREATE INDEX IF NOT EXISTS idx_document_folder_members_record_fk ON document.folder_members (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_folder_members_created_at ON document.folder_members (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_folder_members_updated_at ON document.folder_members (updated_at, id);

CREATE TABLE IF NOT EXISTS document.classification_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  policy_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  sensitivity_code varchar(40) NOT NULL,
  default_retention_class varchar(80) NOT NULL,
  access_policy_json jsonb NOT NULL DEFAULT '{}',
  published_at timestamptz,
  published_by uuid,
  checksum varchar(128) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_classification_policies_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_classification_policies_policy_key_tenant_id UNIQUE (tenant_id, policy_key),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(access_policy_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_classification_tenant_cursor ON document.classification_policies (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_classification_policies_created_at ON document.classification_policies (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_classification_policies_updated_at ON document.classification_policies (updated_at, id);

CREATE TABLE IF NOT EXISTS document.metadata_schemas (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  schema_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  current_version_id uuid,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_metadata_schemas_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_metadata_schemas_schema_key_tenant_id UNIQUE (tenant_id, schema_key),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_metadata_schemas_tenant_cursor ON document.metadata_schemas (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_schemas_created_at ON document.metadata_schemas (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_schemas_updated_at ON document.metadata_schemas (updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_schemas_current_version_fk ON document.metadata_schemas (tenant_id, current_version_id);

CREATE TABLE IF NOT EXISTS document.metadata_schema_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  schema_id uuid NOT NULL,
  version_number integer NOT NULL CHECK (version_number>0),
  definition_json jsonb NOT NULL,
  checksum varchar(128) NOT NULL,
  published_at timestamptz,
  published_by uuid,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_metadata_schema_versions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_metadata_schema_versions_schema_id_tenant_id_version_number UNIQUE (tenant_id, schema_id, version_number),
  CONSTRAINT uq_document_metadata_schema_versions_checksum_schema_id_tenant_id UNIQUE (tenant_id, schema_id, checksum),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(definition_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_metadata_schema_versions_tenant_cursor ON document.metadata_schema_versions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_versions_schema_fk ON document.metadata_schema_versions (tenant_id, schema_id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_schema_versions_created_at ON document.metadata_schema_versions (created_at, id);

CREATE TABLE IF NOT EXISTS document.metadata_values (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_id uuid NOT NULL,
  schema_version_id uuid NOT NULL,
  field_key varchar(160) NOT NULL,
  value_type varchar(24) NOT NULL,
  value_json jsonb NOT NULL,
  value_hash varchar(128) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_metadata_values_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_metadata_values_field_key_record_id_schema_version_id_tenant_id UNIQUE (tenant_id, record_id, schema_version_id, field_key),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (value_type IN ('string','number','boolean','date','timestamp','reference','json')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_metadata_lookup ON document.metadata_values (tenant_id, field_key, value_hash, record_id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_values_tenant_cursor ON document.metadata_values (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_values_record_fk ON document.metadata_values (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_values_schema_fk ON document.metadata_values (tenant_id, schema_version_id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_values_created_at ON document.metadata_values (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_metadata_values_updated_at ON document.metadata_values (updated_at, id);

CREATE TABLE IF NOT EXISTS document.upload_sessions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  session_key varchar(160) NOT NULL,
  record_id uuid,
  expected_size_bytes bigint NOT NULL CHECK (expected_size_bytes>=0),
  expected_checksum varchar(128),
  media_type varchar(255) NOT NULL,
  part_size_bytes bigint NOT NULL CHECK (part_size_bytes>0),
  expires_at timestamptz NOT NULL,
  completed_at timestamptz,
  failure_code varchar(80),
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_upload_sessions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_upload_sessions_session_key_tenant_id UNIQUE (tenant_id, session_key),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (completed_at IS NULL OR completed_at<=expires_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_upload_sessions_queue ON document.upload_sessions (tenant_id, status, expires_at, id);
CREATE INDEX IF NOT EXISTS idx_document_upload_sessions_tenant_cursor ON document.upload_sessions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_upload_sessions_record_fk ON document.upload_sessions (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_upload_sessions_created_at ON document.upload_sessions (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_upload_sessions_updated_at ON document.upload_sessions (updated_at, id);

CREATE TABLE IF NOT EXISTS document.upload_parts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  session_id uuid NOT NULL,
  part_number integer NOT NULL CHECK (part_number>0),
  size_bytes bigint NOT NULL CHECK (size_bytes>=0),
  checksum varchar(128) NOT NULL,
  provider_part_ref varchar(255) NOT NULL,
  uploaded_at timestamptz NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_upload_parts_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_upload_parts_part_number_session_id_tenant_id UNIQUE (tenant_id, session_id, part_number),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_upload_parts_tenant_cursor ON document.upload_parts (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_upload_parts_session_fk ON document.upload_parts (tenant_id, session_id);
CREATE INDEX IF NOT EXISTS idx_document_upload_parts_created_at ON document.upload_parts (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_upload_parts_updated_at ON document.upload_parts (updated_at, id);

CREATE TABLE IF NOT EXISTS document.access_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  policy_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  permissions_json jsonb NOT NULL,
  purpose_required boolean NOT NULL DEFAULT false,
  current_version bigint NOT NULL DEFAULT 1 CHECK (current_version>0),
  checksum varchar(128) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_access_policies_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_access_policies_current_version_policy_key_tenant_id UNIQUE (tenant_id, policy_key, current_version),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(permissions_json) IN ('array','object')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_access_policies_tenant_cursor ON document.access_policies (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_access_policies_created_at ON document.access_policies (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_access_policies_updated_at ON document.access_policies (updated_at, id);

CREATE TABLE IF NOT EXISTS document.access_grants (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_id uuid NOT NULL,
  principal_type varchar(32) NOT NULL,
  principal_ref varchar(160) NOT NULL,
  permission_code varchar(80) NOT NULL,
  purpose_code varchar(80),
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  revoked_at timestamptz,
  revoked_by uuid,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_access_grants_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (effective_to IS NULL OR effective_to>effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_access_grantee ON document.access_grants (tenant_id, principal_type, principal_ref, status, effective_to, id);
CREATE INDEX IF NOT EXISTS idx_document_access_grants_tenant_cursor ON document.access_grants (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_access_grants_record_fk ON document.access_grants (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_access_grants_created_at ON document.access_grants (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_access_grants_updated_at ON document.access_grants (updated_at, id);

CREATE TABLE IF NOT EXISTS document.access_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_id uuid NOT NULL,
  version_id uuid,
  principal_ref varchar(160) NOT NULL,
  action varchar(40) NOT NULL,
  purpose_code varchar(80),
  decision varchar(24) NOT NULL,
  reason_code varchar(80),
  request_id uuid NOT NULL,
  occurred_at timestamptz NOT NULL,
  audit_event_ref varchar(160) NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_access_events_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_access_events_request_id_tenant_id UNIQUE (tenant_id, request_id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (decision IN ('allow','deny')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_access_events_record ON document.access_events (tenant_id, record_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_document_access_events_tenant_cursor ON document.access_events (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_access_events_version_fk ON document.access_events (tenant_id, version_id);
CREATE INDEX IF NOT EXISTS idx_document_access_events_created_at ON document.access_events (created_at, id);

CREATE TABLE IF NOT EXISTS document.checkout_leases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_id uuid NOT NULL,
  version_id uuid NOT NULL,
  holder_principal_ref varchar(160) NOT NULL,
  fencing_token bigint NOT NULL CHECK (fencing_token>0),
  acquired_at timestamptz NOT NULL,
  renewed_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  released_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_checkout_leases_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (expires_at>renewed_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_document_checkout_active ON document.checkout_leases (tenant_id, record_id) WHERE released_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_document_checkout_expiry ON document.checkout_leases (tenant_id, status, expires_at, id);
CREATE INDEX IF NOT EXISTS idx_document_checkout_leases_tenant_cursor ON document.checkout_leases (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_checkout_record_fk ON document.checkout_leases (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_checkout_version_fk ON document.checkout_leases (tenant_id, version_id);
CREATE INDEX IF NOT EXISTS idx_document_checkout_leases_created_at ON document.checkout_leases (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_checkout_leases_updated_at ON document.checkout_leases (updated_at, id);

CREATE TABLE IF NOT EXISTS document.share_grants (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_id uuid NOT NULL,
  version_id uuid NOT NULL,
  share_key_hash varchar(128) NOT NULL,
  recipient_hash varchar(128),
  permission_code varchar(80) NOT NULL,
  purpose_code varchar(80) NOT NULL,
  max_downloads integer CHECK (max_downloads>0),
  download_count integer NOT NULL DEFAULT 0 CHECK (download_count>=0),
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_share_grants_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_share_grants_share_key_hash_tenant_id UNIQUE (tenant_id, share_key_hash),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (max_downloads IS NULL OR download_count<=max_downloads),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_share_expiry ON document.share_grants (tenant_id, status, expires_at, id);
CREATE INDEX IF NOT EXISTS idx_document_share_grants_tenant_cursor ON document.share_grants (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_share_grants_record_fk ON document.share_grants (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_share_grants_version_fk ON document.share_grants (tenant_id, version_id);
CREATE INDEX IF NOT EXISTS idx_document_share_grants_created_at ON document.share_grants (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_share_grants_updated_at ON document.share_grants (updated_at, id);

CREATE TABLE IF NOT EXISTS document.share_access_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  share_grant_id uuid NOT NULL,
  request_id uuid NOT NULL,
  recipient_hash varchar(128),
  action varchar(40) NOT NULL,
  decision varchar(24) NOT NULL,
  occurred_at timestamptz NOT NULL,
  audit_event_ref varchar(160) NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_share_access_events_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_share_access_events_request_id_tenant_id UNIQUE (tenant_id, request_id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (decision IN ('allow','deny')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_share_events_grant ON document.share_access_events (tenant_id, share_grant_id, occurred_at, id);
CREATE INDEX IF NOT EXISTS idx_document_share_access_events_tenant_cursor ON document.share_access_events (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_share_events_grant_fk ON document.share_access_events (tenant_id, share_grant_id);
CREATE INDEX IF NOT EXISTS idx_document_share_access_events_created_at ON document.share_access_events (created_at, id);

CREATE TABLE IF NOT EXISTS document.processing_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_id uuid,
  blob_id uuid,
  job_type varchar(40) NOT NULL,
  profile_ref varchar(160),
  base_job_ref varchar(160) NOT NULL,
  cursor_json jsonb NOT NULL DEFAULT '{}',
  attempt_count integer NOT NULL DEFAULT 0 CHECK (attempt_count>=0),
  max_attempts integer NOT NULL CHECK (max_attempts>0),
  failure_code varchar(80),
  completed_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_processing_jobs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_processing_jobs_base_job_ref_tenant_id UNIQUE (tenant_id, base_job_ref),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK ((version_id IS NULL)<>(blob_id IS NULL)),
  CHECK (jsonb_typeof(cursor_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_processing_queue ON document.processing_jobs (tenant_id, status, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_processing_jobs_tenant_cursor ON document.processing_jobs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_processing_jobs_version_fk ON document.processing_jobs (tenant_id, version_id);
CREATE INDEX IF NOT EXISTS idx_document_processing_jobs_blob_fk ON document.processing_jobs (tenant_id, blob_id);
CREATE INDEX IF NOT EXISTS idx_document_processing_jobs_created_at ON document.processing_jobs (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_processing_jobs_updated_at ON document.processing_jobs (updated_at, id);

CREATE TABLE IF NOT EXISTS document.renditions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  source_version_id uuid NOT NULL,
  rendition_type varchar(40) NOT NULL,
  profile_ref varchar(160),
  blob_id uuid NOT NULL,
  checksum varchar(128) NOT NULL,
  page_count integer CHECK (page_count>=0),
  generated_at timestamptz NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_renditions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_renditions_checksum_profile_ref_rendition_type_source_version_id_tenant_id UNIQUE (tenant_id, source_version_id, rendition_type, profile_ref, checksum),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_renditions_tenant_cursor ON document.renditions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_renditions_version_fk ON document.renditions (tenant_id, source_version_id);
CREATE INDEX IF NOT EXISTS idx_document_renditions_blob_fk ON document.renditions (tenant_id, blob_id);
CREATE INDEX IF NOT EXISTS idx_document_renditions_created_at ON document.renditions (created_at, id);

CREATE TABLE IF NOT EXISTS document.malware_scan_results (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  blob_id uuid NOT NULL,
  engine_ref varchar(160) NOT NULL,
  engine_version varchar(80) NOT NULL,
  definition_version varchar(80),
  result varchar(24) NOT NULL,
  finding_json jsonb NOT NULL DEFAULT '{}',
  scanned_at timestamptz NOT NULL,
  raw_result_document_ref varchar(160),
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_malware_scan_results_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_malware_scan_results_blob_id_engine_ref_engine_version_scanned_at_tenant_id UNIQUE (tenant_id, blob_id, engine_ref, engine_version, scanned_at),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (result IN ('clean','infected','suspicious','failed','unknown')),
  CHECK (jsonb_typeof(finding_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_malware_blob ON document.malware_scan_results (tenant_id, blob_id, scanned_at, id);
CREATE INDEX IF NOT EXISTS idx_document_malware_results_tenant_cursor ON document.malware_scan_results (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_malware_scan_results_created_at ON document.malware_scan_results (created_at, id);

CREATE TABLE IF NOT EXISTS document.dlp_scan_results (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  blob_id uuid NOT NULL,
  policy_ref varchar(160) NOT NULL,
  policy_version varchar(80) NOT NULL,
  result varchar(24) NOT NULL,
  finding_count integer NOT NULL DEFAULT 0 CHECK (finding_count>=0),
  finding_digest varchar(128) NOT NULL,
  scanned_at timestamptz NOT NULL,
  raw_result_document_ref varchar(160),
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_dlp_scan_results_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_dlp_scan_results_blob_id_policy_ref_policy_version_scanned_at_tenant_id UNIQUE (tenant_id, blob_id, policy_ref, policy_version, scanned_at),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (result IN ('clear','finding','failed','unknown')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_dlp_blob ON document.dlp_scan_results (tenant_id, blob_id, scanned_at, id);
CREATE INDEX IF NOT EXISTS idx_document_dlp_results_tenant_cursor ON document.dlp_scan_results (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_dlp_scan_results_created_at ON document.dlp_scan_results (created_at, id);

CREATE TABLE IF NOT EXISTS document.quarantine_cases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  blob_id uuid NOT NULL,
  reason_code varchar(80) NOT NULL,
  opened_at timestamptz NOT NULL,
  workflow_instance_ref varchar(160),
  resolved_at timestamptz,
  resolution_code varchar(80),
  released_by uuid,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_quarantine_cases_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK ((resolved_at IS NULL)=(resolution_code IS NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_document_quarantine_open ON document.quarantine_cases (tenant_id, blob_id) WHERE resolved_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_document_quarantine_cases_tenant_cursor ON document.quarantine_cases (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_quarantine_cases_blob_fk ON document.quarantine_cases (tenant_id, blob_id);
CREATE INDEX IF NOT EXISTS idx_document_quarantine_cases_created_at ON document.quarantine_cases (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_quarantine_cases_updated_at ON document.quarantine_cases (updated_at, id);

CREATE TABLE IF NOT EXISTS document.quarantine_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  from_status varchar(24),
  to_status varchar(24) NOT NULL,
  reason_code varchar(80) NOT NULL,
  actor_ref varchar(160) NOT NULL,
  occurred_at timestamptz NOT NULL,
  audit_event_ref varchar(160) NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_quarantine_events_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_quarantine_events_case_id_occurred_at_tenant_id_to_status UNIQUE (tenant_id, case_id, occurred_at, to_status),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_quarantine_events_tenant_cursor ON document.quarantine_events (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_quarantine_events_case_fk ON document.quarantine_events (tenant_id, case_id);
CREATE INDEX IF NOT EXISTS idx_document_quarantine_events_created_at ON document.quarantine_events (created_at, id);

CREATE TABLE IF NOT EXISTS document.watermark_policies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  policy_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  template_document_ref varchar(160),
  rendering_json jsonb NOT NULL,
  checksum varchar(128) NOT NULL,
  published_at timestamptz,
  published_by uuid,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_watermark_policies_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_watermark_policies_policy_key_tenant_id UNIQUE (tenant_id, policy_key),
  CONSTRAINT uq_document_watermark_policies_checksum_tenant_id UNIQUE (tenant_id, checksum),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(rendering_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_watermark_policies_tenant_cursor ON document.watermark_policies (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_watermark_policies_created_at ON document.watermark_policies (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_watermark_policies_updated_at ON document.watermark_policies (updated_at, id);

CREATE TABLE IF NOT EXISTS document.retention_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_id uuid NOT NULL,
  audit_policy_ref varchar(160) NOT NULL,
  audit_policy_version varchar(80) NOT NULL,
  effective_from timestamptz NOT NULL,
  eligible_at timestamptz,
  decision_evidence_ref varchar(160) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_retention_bindings_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_retention_bindings_effective_from_record_id_tenant_id UNIQUE (tenant_id, record_id, effective_from),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_retention_eligible ON document.retention_bindings (tenant_id, eligible_at, status, id);
CREATE INDEX IF NOT EXISTS idx_document_retention_bindings_tenant_cursor ON document.retention_bindings (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_retention_record_fk ON document.retention_bindings (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_retention_bindings_created_at ON document.retention_bindings (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_retention_bindings_updated_at ON document.retention_bindings (updated_at, id);

CREATE TABLE IF NOT EXISTS document.legal_hold_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  record_id uuid NOT NULL,
  audit_hold_ref varchar(160) NOT NULL,
  scope_digest varchar(128) NOT NULL,
  effective_at timestamptz NOT NULL,
  released_at timestamptz,
  decision_evidence_ref varchar(160) NOT NULL,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_legal_hold_bindings_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (released_at IS NULL OR released_at>effective_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_document_legal_hold_active ON document.legal_hold_bindings (tenant_id, record_id, audit_hold_ref) WHERE released_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_document_legal_hold_bindings_tenant_cursor ON document.legal_hold_bindings (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_legal_hold_record_fk ON document.legal_hold_bindings (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_legal_hold_bindings_created_at ON document.legal_hold_bindings (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_legal_hold_bindings_updated_at ON document.legal_hold_bindings (updated_at, id);

CREATE TABLE IF NOT EXISTS document.signature_evidence_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  version_id uuid NOT NULL,
  provider_transaction_ref varchar(255) NOT NULL,
  signer_subject_refs jsonb NOT NULL,
  signed_version_id uuid NOT NULL,
  verification_checksum varchar(128) NOT NULL,
  verified_at timestamptz NOT NULL,
  workflow_instance_ref varchar(160),
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_signature_evidence_refs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_signature_evidence_refs_provider_transaction_ref_tenant_id UNIQUE (tenant_id, provider_transaction_ref),
  CONSTRAINT uq_document_signature_evidence_refs_signed_version_id_tenant_id_verification_checksum UNIQUE (tenant_id, signed_version_id, verification_checksum),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(signer_subject_refs)='array'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_signature_refs_tenant_cursor ON document.signature_evidence_refs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_signature_version_fk ON document.signature_evidence_refs (tenant_id, version_id);
CREATE INDEX IF NOT EXISTS idx_document_signature_signed_version_fk ON document.signature_evidence_refs (tenant_id, signed_version_id);
CREATE INDEX IF NOT EXISTS idx_document_signature_evidence_refs_created_at ON document.signature_evidence_refs (created_at, id);

CREATE TABLE IF NOT EXISTS document.import_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  job_key varchar(160) NOT NULL,
  manifest_document_ref varchar(160) NOT NULL,
  manifest_checksum varchar(128) NOT NULL,
  base_job_ref varchar(160) NOT NULL,
  cursor_json jsonb NOT NULL DEFAULT '{}',
  processed_count bigint NOT NULL DEFAULT 0 CHECK (processed_count>=0),
  error_count bigint NOT NULL DEFAULT 0 CHECK (error_count>=0),
  completed_at timestamptz,
  failure_code varchar(80),
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_import_jobs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_import_jobs_job_key_tenant_id UNIQUE (tenant_id, job_key),
  CONSTRAINT uq_document_import_jobs_manifest_checksum_tenant_id UNIQUE (tenant_id, manifest_checksum),
  CONSTRAINT uq_document_import_jobs_base_job_ref_tenant_id UNIQUE (tenant_id, base_job_ref),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(cursor_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_import_queue ON document.import_jobs (tenant_id, status, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_import_jobs_tenant_cursor ON document.import_jobs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_import_jobs_created_at ON document.import_jobs (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_import_jobs_updated_at ON document.import_jobs (updated_at, id);

CREATE TABLE IF NOT EXISTS document.import_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  import_job_id uuid NOT NULL,
  item_number bigint NOT NULL CHECK (item_number>0),
  source_key varchar(1024) NOT NULL,
  source_checksum varchar(128) NOT NULL,
  target_record_id uuid,
  target_version_id uuid,
  outcome varchar(24) NOT NULL,
  failure_code varchar(80),
  processed_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_import_items_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_import_items_import_job_id_item_number_tenant_id UNIQUE (tenant_id, import_job_id, item_number),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_import_items_outcome ON document.import_items (tenant_id, import_job_id, outcome, item_number);
CREATE INDEX IF NOT EXISTS idx_document_import_items_tenant_cursor ON document.import_items (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_import_items_job_fk ON document.import_items (tenant_id, import_job_id);
CREATE INDEX IF NOT EXISTS idx_document_import_items_record_fk ON document.import_items (tenant_id, target_record_id);
CREATE INDEX IF NOT EXISTS idx_document_import_items_version_fk ON document.import_items (tenant_id, target_version_id);
CREATE INDEX IF NOT EXISTS idx_document_import_items_created_at ON document.import_items (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_import_items_updated_at ON document.import_items (updated_at, id);

CREATE TABLE IF NOT EXISTS document.export_jobs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  job_key varchar(160) NOT NULL,
  selection_digest varchar(128) NOT NULL,
  base_job_ref varchar(160) NOT NULL,
  cursor_json jsonb NOT NULL DEFAULT '{}',
  exported_count bigint NOT NULL DEFAULT 0 CHECK (exported_count>=0),
  completed_at timestamptz,
  failure_code varchar(80),
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_export_jobs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_export_jobs_job_key_tenant_id UNIQUE (tenant_id, job_key),
  CONSTRAINT uq_document_export_jobs_base_job_ref_tenant_id UNIQUE (tenant_id, base_job_ref),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(cursor_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_export_queue ON document.export_jobs (tenant_id, status, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_export_jobs_tenant_cursor ON document.export_jobs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_export_jobs_created_at ON document.export_jobs (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_export_jobs_updated_at ON document.export_jobs (updated_at, id);

CREATE TABLE IF NOT EXISTS document.export_manifests (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  export_job_id uuid NOT NULL,
  manifest_document_ref varchar(160) NOT NULL,
  manifest_checksum varchar(128) NOT NULL,
  item_count bigint NOT NULL CHECK (item_count>=0),
  total_size_bytes bigint NOT NULL CHECK (total_size_bytes>=0),
  signed_at timestamptz NOT NULL,
  signature_ref varchar(255) NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_export_manifests_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_export_manifests_export_job_id_tenant_id UNIQUE (tenant_id, export_job_id),
  CONSTRAINT uq_document_export_manifests_manifest_checksum_tenant_id UNIQUE (tenant_id, manifest_checksum),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_export_manifests_tenant_cursor ON document.export_manifests (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_export_manifests_job_fk ON document.export_manifests (tenant_id, export_job_id);
CREATE INDEX IF NOT EXISTS idx_document_export_manifests_created_at ON document.export_manifests (created_at, id);

CREATE TABLE IF NOT EXISTS document.storage_reconciliation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_key varchar(160) NOT NULL,
  provider_key varchar(80) NOT NULL,
  scope_json jsonb NOT NULL,
  base_job_ref varchar(160) NOT NULL,
  cursor_json jsonb NOT NULL DEFAULT '{}',
  checked_count bigint NOT NULL DEFAULT 0 CHECK (checked_count>=0),
  finding_count bigint NOT NULL DEFAULT 0 CHECK (finding_count>=0),
  completed_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_storage_reconciliation_runs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_storage_reconciliation_runs_run_key_tenant_id UNIQUE (tenant_id, run_key),
  CONSTRAINT uq_document_storage_reconciliation_runs_base_job_ref_tenant_id UNIQUE (tenant_id, base_job_ref),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(scope_json)='object' AND jsonb_typeof(cursor_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_recon_queue ON document.storage_reconciliation_runs (tenant_id, status, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_reconciliation_runs_tenant_cursor ON document.storage_reconciliation_runs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_storage_reconciliation_runs_created_at ON document.storage_reconciliation_runs (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_storage_reconciliation_runs_updated_at ON document.storage_reconciliation_runs (updated_at, id);

CREATE TABLE IF NOT EXISTS document.storage_reconciliation_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_id uuid NOT NULL,
  blob_id uuid,
  object_key varchar(1024),
  finding_code varchar(80) NOT NULL,
  expected_checksum varchar(128),
  actual_checksum varchar(128),
  severity varchar(24) NOT NULL,
  resolution_ref varchar(160),
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_storage_reconciliation_items_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_storage_reconciliation_items_blob_id_finding_code_object_key_run_id_tenant_id UNIQUE (tenant_id, run_id, blob_id, object_key, finding_code),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (blob_id IS NOT NULL OR object_key IS NOT NULL),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_recon_items_severity ON document.storage_reconciliation_items (tenant_id, run_id, severity, id);
CREATE INDEX IF NOT EXISTS idx_document_reconciliation_items_tenant_cursor ON document.storage_reconciliation_items (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_reconciliation_items_run_fk ON document.storage_reconciliation_items (tenant_id, run_id);
CREATE INDEX IF NOT EXISTS idx_document_reconciliation_items_blob_fk ON document.storage_reconciliation_items (tenant_id, blob_id);
CREATE INDEX IF NOT EXISTS idx_document_storage_reconciliation_items_created_at ON document.storage_reconciliation_items (created_at, id);

CREATE TABLE IF NOT EXISTS document.disposition_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_key varchar(160) NOT NULL,
  audit_decision_ref varchar(160) NOT NULL,
  manifest_hash varchar(128) NOT NULL,
  base_purge_run_ref varchar(160),
  cursor_json jsonb NOT NULL DEFAULT '{}',
  processed_count bigint NOT NULL DEFAULT 0 CHECK (processed_count>=0),
  retained_count bigint NOT NULL DEFAULT 0 CHECK (retained_count>=0),
  deleted_count bigint NOT NULL DEFAULT 0 CHECK (deleted_count>=0),
  completed_at timestamptz,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_disposition_runs_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_disposition_runs_run_key_tenant_id UNIQUE (tenant_id, run_key),
  CONSTRAINT uq_document_disposition_runs_manifest_hash_tenant_id UNIQUE (tenant_id, manifest_hash),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(cursor_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_disposition_queue ON document.disposition_runs (tenant_id, status, updated_at, id);
CREATE INDEX IF NOT EXISTS idx_document_disposition_runs_tenant_cursor ON document.disposition_runs (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_disposition_runs_created_at ON document.disposition_runs (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_disposition_runs_updated_at ON document.disposition_runs (updated_at, id);

CREATE TABLE IF NOT EXISTS document.disposition_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_id uuid NOT NULL,
  record_id uuid,
  blob_id uuid,
  audit_retention_evidence_ref varchar(160) NOT NULL,
  outcome varchar(24) NOT NULL,
  provider_response_digest varchar(128),
  affected_rows bigint NOT NULL DEFAULT 0 CHECK (affected_rows>=0),
  processed_at timestamptz NOT NULL,
  terminal_audit_ref varchar(160) NOT NULL,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_disposition_items_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_disposition_items_blob_id_record_id_run_id_tenant_id UNIQUE NULLS NOT DISTINCT (tenant_id, run_id, record_id, blob_id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK ((record_id IS NULL)<>(blob_id IS NULL)),
  CHECK (outcome IN ('deleted','retained','failed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_disposition_items_outcome ON document.disposition_items (tenant_id, run_id, outcome, id);
CREATE INDEX IF NOT EXISTS idx_document_disposition_items_tenant_cursor ON document.disposition_items (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_disposition_items_run_fk ON document.disposition_items (tenant_id, run_id);
CREATE INDEX IF NOT EXISTS idx_document_disposition_items_record_fk ON document.disposition_items (tenant_id, record_id);
CREATE INDEX IF NOT EXISTS idx_document_disposition_items_blob_fk ON document.disposition_items (tenant_id, blob_id);
CREATE INDEX IF NOT EXISTS idx_document_disposition_items_created_at ON document.disposition_items (created_at, id);

CREATE TABLE IF NOT EXISTS document.templates (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  template_key varchar(120) NOT NULL,
  name varchar(300) NOT NULL,
  document_kind varchar(80) NOT NULL,
  current_version_id uuid,
  status varchar(24) NOT NULL DEFAULT 'draft',
  row_version bigint NOT NULL DEFAULT 1 CHECK (row_version>0),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  CONSTRAINT uq_document_templates_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_templates_template_key_tenant_id UNIQUE (tenant_id, template_key),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_templates_tenant_cursor ON document.templates (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_templates_current_version_fk ON document.templates (tenant_id, current_version_id);
CREATE INDEX IF NOT EXISTS idx_document_templates_created_at ON document.templates (created_at, id);
CREATE INDEX IF NOT EXISTS idx_document_templates_updated_at ON document.templates (updated_at, id);

CREATE TABLE IF NOT EXISTS document.template_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  template_id uuid NOT NULL,
  version_number integer NOT NULL CHECK (version_number>0),
  renderer_ref varchar(160) NOT NULL,
  variable_schema_json jsonb NOT NULL,
  layout_document_ref varchar(160) NOT NULL,
  checksum varchar(128) NOT NULL,
  workflow_instance_ref varchar(160),
  published_at timestamptz,
  published_by uuid,
  created_by uuid NOT NULL,
  CONSTRAINT uq_document_template_versions_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_template_versions_template_id_tenant_id_version_number UNIQUE (tenant_id, template_id, version_number),
  CONSTRAINT uq_document_template_versions_checksum_template_id_tenant_id UNIQUE (tenant_id, template_id, checksum),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (jsonb_typeof(variable_schema_json)='object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_template_versions_tenant_cursor ON document.template_versions (tenant_id, id);
CREATE INDEX IF NOT EXISTS idx_document_template_versions_template_fk ON document.template_versions (tenant_id, template_id);
CREATE INDEX IF NOT EXISTS idx_document_template_versions_created_at ON document.template_versions (created_at, id);

CREATE TABLE IF NOT EXISTS document.onboarding_source_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  command_id uuid NOT NULL,
  provisioning_run_id uuid NOT NULL,
  source_revision varchar(200) NOT NULL,
  input_digest varchar(64) NOT NULL,
  result_digest varchar(64) NOT NULL,
  status varchar(32) NOT NULL CHECK (status IN ('completed','awaiting_review')),
  decision_code varchar(80) NOT NULL,
  purpose varchar(80) NOT NULL,
  actor_ref varchar(200) NOT NULL,
  document_id uuid NOT NULL,
  version_id uuid NOT NULL,
  blob_id uuid NOT NULL,
  quarantine_id uuid,
  receipt_json jsonb NOT NULL CHECK (jsonb_typeof(receipt_json)='object'),
  completed_at timestamptz NOT NULL,
  CONSTRAINT uq_document_onboarding_source_receipts_id_tenant_id UNIQUE (tenant_id, id),
  CONSTRAINT uq_document_onboarding_source_receipts_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CHECK (substring(tenant_id::text from 15 for 1)='7'),
  CHECK (substring(id::text from 15 for 1)='7'),
  CHECK (substring(command_id::text from 15 for 1)='7'),
  CHECK (substring(provisioning_run_id::text from 15 for 1)='7'),
  CHECK (input_digest ~ '^[0-9a-f]{64}$'),
  CHECK (result_digest ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_onboarding_receipts_run ON document.onboarding_source_receipts (tenant_id, provisioning_run_id, completed_at, id);
CREATE INDEX IF NOT EXISTS idx_document_onboarding_receipts_document_fk ON document.onboarding_source_receipts (tenant_id, document_id);
CREATE INDEX IF NOT EXISTS idx_document_onboarding_receipts_version_fk ON document.onboarding_source_receipts (tenant_id, version_id);
CREATE INDEX IF NOT EXISTS idx_document_onboarding_receipts_blob_fk ON document.onboarding_source_receipts (tenant_id, blob_id);
CREATE INDEX IF NOT EXISTS idx_document_onboarding_receipts_quarantine_fk ON document.onboarding_source_receipts (tenant_id, quarantine_id);
CREATE INDEX IF NOT EXISTS idx_document_onboarding_receipts_created_at ON document.onboarding_source_receipts (created_at, id);

CREATE TABLE IF NOT EXISTS document.schema_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL CHECK (uuid_extract_version(tenant_id)=7),
  command_id uuid NOT NULL CHECK (uuid_extract_version(command_id)=7),
  command_digest varchar(64) NOT NULL,
  document_ref uuid NOT NULL CHECK (uuid_extract_version(document_ref)=7),
  checksum_sha256 varchar(64) NOT NULL,
  size_bytes bigint NOT NULL CHECK (size_bytes BETWEEN 1 AND 4194304),
  schema_version varchar(100) NOT NULL CHECK (schema_version='base.postgresql-schema-catalog-fingerprint.v1'),
  database_digest varchar(64) NOT NULL,
  source_revision varchar(160) NOT NULL,
  purpose varchar(80) NOT NULL CHECK (purpose='phase1_schema_receipt'),
  input_digest varchar(64) NOT NULL,
  result_digest varchar(64) NOT NULL,
  audit_event_ref varchar(160) NOT NULL,
  verified_at timestamptz NOT NULL,
  CONSTRAINT uq_document_schema_receipts_command_id_tenant_id UNIQUE (tenant_id, command_id),
  CONSTRAINT uq_document_schema_receipts_id_tenant_id UNIQUE (tenant_id, id),
  CHECK (uuid_extract_version(id)=7),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_document_schema_receipts_tenant ON document.schema_receipts (tenant_id, verified_at, id);
CREATE INDEX IF NOT EXISTS idx_document_schema_receipts_document ON document.schema_receipts (tenant_id, document_ref, id);
CREATE INDEX IF NOT EXISTS idx_document_schema_receipts_created ON document.schema_receipts (created_at, id);
