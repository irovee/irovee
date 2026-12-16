-- Pilot OSS DDL for support: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS support;

CREATE TABLE IF NOT EXISTS support.sla_policies (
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
  response_minutes integer,
  resolution_minutes integer,
  calendar_ref varchar(255),
  CHECK (status IN ('draft', 'active', 'inactive', 'archived')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (response_minutes IS NULL OR response_minutes > 0),
  CHECK (resolution_minutes IS NULL OR resolution_minutes > 0),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_sla_policies_code ON support.sla_policies (code);
CREATE INDEX IF NOT EXISTS idx_support_sla_policies_created_at ON support.sla_policies (created_at);
CREATE INDEX IF NOT EXISTS idx_support_sla_policies_deleted_at ON support.sla_policies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_support_sla_policies_status ON support.sla_policies (status);
CREATE INDEX IF NOT EXISTS idx_support_sla_policies_tenant ON support.sla_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_policies_tenant_id ON support.sla_policies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_policies_updated_at ON support.sla_policies (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_support_sla_policies_tenant_id ON support.sla_policies (id, tenant_id);

CREATE TABLE IF NOT EXISTS support.tickets (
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
CREATE INDEX IF NOT EXISTS idx_support_tickets_code ON support.tickets (code);
CREATE INDEX IF NOT EXISTS idx_support_tickets_created_at ON support.tickets (created_at);
CREATE INDEX IF NOT EXISTS idx_support_tickets_deleted_at ON support.tickets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_support_tickets_status ON support.tickets (status);
CREATE INDEX IF NOT EXISTS idx_support_tickets_tenant ON support.tickets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_tickets_tenant_id ON support.tickets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_tickets_updated_at ON support.tickets (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_support_tickets_tenant_id ON support.tickets (id, tenant_id);

CREATE TABLE IF NOT EXISTS support.ticket_comments (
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
CREATE INDEX IF NOT EXISTS idx_support_ticket_comments_code ON support.ticket_comments (code);
CREATE INDEX IF NOT EXISTS idx_support_ticket_comments_created_at ON support.ticket_comments (created_at);
CREATE INDEX IF NOT EXISTS idx_support_ticket_comments_deleted_at ON support.ticket_comments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_support_ticket_comments_status ON support.ticket_comments (status);
CREATE INDEX IF NOT EXISTS idx_support_ticket_comments_tenant ON support.ticket_comments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_ticket_comments_tenant_id ON support.ticket_comments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_ticket_comments_updated_at ON support.ticket_comments (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_support_ticket_comments_tenant_id ON support.ticket_comments (id, tenant_id);

CREATE TABLE IF NOT EXISTS support.case_types (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(64) NOT NULL,
  name varchar(200) NOT NULL,
  default_priority varchar(32) NOT NULL DEFAULT 'normal',
  default_sla_policy_id uuid,
  status varchar(32) NOT NULL DEFAULT 'draft',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_case_types_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_case_types_tenant ON support.case_types (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_case_types_default_sla_policy_id ON support.case_types (default_sla_policy_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_case_types_created_at ON support.case_types (created_at);
CREATE INDEX IF NOT EXISTS idx_support_case_types_updated_at ON support.case_types (updated_at);

CREATE TABLE IF NOT EXISTS support.queues (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(64) NOT NULL,
  name varchar(200) NOT NULL,
  channel varchar(32) NOT NULL DEFAULT 'any',
  status varchar(32) NOT NULL DEFAULT 'active',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_queues_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_queues_tenant ON support.queues (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_queues_created_at ON support.queues (created_at);
CREATE INDEX IF NOT EXISTS idx_support_queues_updated_at ON support.queues (updated_at);

CREATE TABLE IF NOT EXISTS support.cases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_number varchar(64) NOT NULL,
  case_type_id uuid NOT NULL,
  requester_ref_id uuid,
  queue_id uuid,
  subject varchar(300) NOT NULL,
  description text,
  priority varchar(32) NOT NULL DEFAULT 'normal',
  status varchar(32) NOT NULL DEFAULT 'new',
  source_channel varchar(32) NOT NULL,
  external_dedupe_key varchar(255) NOT NULL,
  resolved_at timestamptz,
  resolution_code varchar(64),
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_cases_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_cases_tenant ON support.cases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_cases_case_type_id ON support.cases (case_type_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_cases_requester_ref_id ON support.cases (requester_ref_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_cases_queue_id ON support.cases (queue_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_cases_created_at ON support.cases (created_at);
CREATE INDEX IF NOT EXISTS idx_support_cases_updated_at ON support.cases (updated_at);

CREATE TABLE IF NOT EXISTS support.case_state_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  from_status varchar(32),
  to_status varchar(32) NOT NULL,
  reason_code varchar(64) NOT NULL,
  actor_ref varchar(255) NOT NULL,
  occurred_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_case_state_events_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_case_state_events_tenant ON support.case_state_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_case_state_events_case_id ON support.case_state_events (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_case_state_events_created_at ON support.case_state_events (created_at);
CREATE INDEX IF NOT EXISTS idx_support_case_state_events_updated_at ON support.case_state_events (updated_at);

CREATE TABLE IF NOT EXISTS support.requester_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  party_ref varchar(255) NOT NULL,
  display_name varchar(200),
  preferred_channel varchar(32),
  contact_token varchar(255),
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_requester_refs_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_requester_refs_tenant ON support.requester_refs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_requester_refs_created_at ON support.requester_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_support_requester_refs_updated_at ON support.requester_refs (updated_at);

CREATE TABLE IF NOT EXISTS support.customer_context_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  customer_ref varchar(255) NOT NULL,
  snapshot_version varchar(64) NOT NULL,
  snapshot_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  captured_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_customer_context_snapshots_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_customer_context_snapshots_tenant ON support.customer_context_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_customer_context_snapshots_case_id ON support.customer_context_snapshots (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_customer_context_snapshots_created_at ON support.customer_context_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_support_customer_context_snapshots_updated_at ON support.customer_context_snapshots (updated_at);

CREATE TABLE IF NOT EXISTS support.case_participants (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  subject_ref varchar(255) NOT NULL,
  role varchar(32) NOT NULL,
  active boolean NOT NULL DEFAULT true,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_case_participants_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_case_participants_tenant ON support.case_participants (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_case_participants_case_id ON support.case_participants (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_case_participants_created_at ON support.case_participants (created_at);
CREATE INDEX IF NOT EXISTS idx_support_case_participants_updated_at ON support.case_participants (updated_at);

CREATE TABLE IF NOT EXISTS support.conversations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  channel varchar(32) NOT NULL,
  external_thread_ref varchar(255),
  status varchar(32) NOT NULL DEFAULT 'open',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_conversations_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_conversations_tenant ON support.conversations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_conversations_case_id ON support.conversations (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_conversations_created_at ON support.conversations (created_at);
CREATE INDEX IF NOT EXISTS idx_support_conversations_updated_at ON support.conversations (updated_at);

CREATE TABLE IF NOT EXISTS support.messages (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  conversation_id uuid NOT NULL,
  direction varchar(16) NOT NULL,
  sender_ref varchar(255),
  body_text text,
  provider_message_ref varchar(255),
  sent_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_messages_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_messages_tenant ON support.messages (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_messages_conversation_id ON support.messages (conversation_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_messages_created_at ON support.messages (created_at);
CREATE INDEX IF NOT EXISTS idx_support_messages_updated_at ON support.messages (updated_at);

CREATE TABLE IF NOT EXISTS support.message_attachment_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  message_id uuid NOT NULL,
  document_ref varchar(255) NOT NULL,
  document_version_ref varchar(255) NOT NULL,
  purpose varchar(64) NOT NULL,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_message_attachment_refs_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_message_attachment_refs_tenant ON support.message_attachment_refs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_message_attachment_refs_message_id ON support.message_attachment_refs (message_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_message_attachment_refs_created_at ON support.message_attachment_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_support_message_attachment_refs_updated_at ON support.message_attachment_refs (updated_at);

CREATE TABLE IF NOT EXISTS support.inbound_channel_receipts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  channel varchar(32) NOT NULL,
  provider_event_id varchar(255) NOT NULL,
  payload_digest char(64) NOT NULL,
  received_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  processing_status varchar(32) NOT NULL DEFAULT 'received',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_inbound_channel_receipts_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_inbound_channel_receipts_tenant ON support.inbound_channel_receipts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_inbound_channel_receipts_created_at ON support.inbound_channel_receipts (created_at);
CREATE INDEX IF NOT EXISTS idx_support_inbound_channel_receipts_updated_at ON support.inbound_channel_receipts (updated_at);

CREATE TABLE IF NOT EXISTS support.agent_assignments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  queue_id uuid NOT NULL,
  agent_ref varchar(255),
  assigned_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  ended_at timestamptz,
  reason_code varchar(64) NOT NULL,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_agent_assignments_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_agent_assignments_tenant ON support.agent_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_agent_assignments_case_id ON support.agent_assignments (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_agent_assignments_queue_id ON support.agent_assignments (queue_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_agent_assignments_created_at ON support.agent_assignments (created_at);
CREATE INDEX IF NOT EXISTS idx_support_agent_assignments_updated_at ON support.agent_assignments (updated_at);

CREATE TABLE IF NOT EXISTS support.routing_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  code varchar(64) NOT NULL,
  priority integer NOT NULL DEFAULT 100,
  condition_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  target_queue_id uuid NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'draft',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_routing_rules_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_routing_rules_tenant ON support.routing_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_routing_rules_target_queue_id ON support.routing_rules (target_queue_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_routing_rules_created_at ON support.routing_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_support_routing_rules_updated_at ON support.routing_rules (updated_at);

CREATE TABLE IF NOT EXISTS support.routing_decisions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  routing_rule_id uuid,
  selected_queue_id uuid NOT NULL,
  reason_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  decided_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_routing_decisions_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_routing_decisions_tenant ON support.routing_decisions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_routing_decisions_case_id ON support.routing_decisions (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_routing_decisions_routing_rule_id ON support.routing_decisions (routing_rule_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_routing_decisions_selected_queue_id ON support.routing_decisions (selected_queue_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_routing_decisions_created_at ON support.routing_decisions (created_at);
CREATE INDEX IF NOT EXISTS idx_support_routing_decisions_updated_at ON support.routing_decisions (updated_at);

CREATE TABLE IF NOT EXISTS support.sla_clocks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  sla_policy_id uuid NOT NULL,
  objective varchar(32) NOT NULL,
  started_at timestamptz NOT NULL,
  due_at timestamptz NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'running',
  paused_seconds bigint NOT NULL DEFAULT 0,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_sla_clocks_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_sla_clocks_tenant ON support.sla_clocks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_clocks_case_id ON support.sla_clocks (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_clocks_sla_policy_id ON support.sla_clocks (sla_policy_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_clocks_created_at ON support.sla_clocks (created_at);
CREATE INDEX IF NOT EXISTS idx_support_sla_clocks_updated_at ON support.sla_clocks (updated_at);

CREATE TABLE IF NOT EXISTS support.sla_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  sla_clock_id uuid NOT NULL,
  event_type varchar(32) NOT NULL,
  reason_code varchar(64),
  occurred_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_sla_events_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_sla_events_tenant ON support.sla_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_events_sla_clock_id ON support.sla_events (sla_clock_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_events_created_at ON support.sla_events (created_at);
CREATE INDEX IF NOT EXISTS idx_support_sla_events_updated_at ON support.sla_events (updated_at);

CREATE TABLE IF NOT EXISTS support.sla_breaches (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  sla_clock_id uuid NOT NULL,
  case_id uuid NOT NULL,
  breached_at timestamptz NOT NULL,
  escalation_workflow_ref varchar(255),
  status varchar(32) NOT NULL DEFAULT 'open',
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_sla_breaches_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_sla_breaches_tenant ON support.sla_breaches (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_breaches_sla_clock_id ON support.sla_breaches (sla_clock_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_breaches_case_id ON support.sla_breaches (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_sla_breaches_created_at ON support.sla_breaches (created_at);
CREATE INDEX IF NOT EXISTS idx_support_sla_breaches_updated_at ON support.sla_breaches (updated_at);

CREATE TABLE IF NOT EXISTS support.commercial_context_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  owner_module varchar(32) NOT NULL,
  resource_type varchar(64) NOT NULL,
  resource_ref varchar(255) NOT NULL,
  producer_version varchar(64),
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_commercial_context_refs_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_commercial_context_refs_tenant ON support.commercial_context_refs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_commercial_context_refs_case_id ON support.commercial_context_refs (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_commercial_context_refs_created_at ON support.commercial_context_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_support_commercial_context_refs_updated_at ON support.commercial_context_refs (updated_at);

CREATE TABLE IF NOT EXISTS support.handoffs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  target_module varchar(32) NOT NULL,
  target_queue_ref varchar(255),
  reason_code varchar(64) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'requested',
  external_work_ref varchar(255),
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_handoffs_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_handoffs_tenant ON support.handoffs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_handoffs_case_id ON support.handoffs (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_handoffs_created_at ON support.handoffs (created_at);
CREATE INDEX IF NOT EXISTS idx_support_handoffs_updated_at ON support.handoffs (updated_at);

CREATE TABLE IF NOT EXISTS support.knowledge_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  document_ref varchar(255) NOT NULL,
  document_version_ref varchar(255) NOT NULL,
  usage varchar(32) NOT NULL,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_knowledge_refs_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_knowledge_refs_tenant ON support.knowledge_refs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_knowledge_refs_case_id ON support.knowledge_refs (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_knowledge_refs_created_at ON support.knowledge_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_support_knowledge_refs_updated_at ON support.knowledge_refs (updated_at);

CREATE TABLE IF NOT EXISTS support.ai_assistance_refs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  ai_run_ref varchar(255) NOT NULL,
  suggestion_type varchar(32) NOT NULL,
  decision varchar(32) NOT NULL DEFAULT 'pending',
  decided_by_ref varchar(255),
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_ai_assistance_refs_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_ai_assistance_refs_tenant ON support.ai_assistance_refs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_ai_assistance_refs_case_id ON support.ai_assistance_refs (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_ai_assistance_refs_created_at ON support.ai_assistance_refs (created_at);
CREATE INDEX IF NOT EXISTS idx_support_ai_assistance_refs_updated_at ON support.ai_assistance_refs (updated_at);

CREATE TABLE IF NOT EXISTS support.satisfaction_surveys (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  case_id uuid NOT NULL,
  template_ref varchar(255) NOT NULL,
  recipient_token varchar(255) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'pending',
  expires_at timestamptz NOT NULL,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_satisfaction_surveys_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_satisfaction_surveys_tenant ON support.satisfaction_surveys (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_satisfaction_surveys_case_id ON support.satisfaction_surveys (case_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_satisfaction_surveys_created_at ON support.satisfaction_surveys (created_at);
CREATE INDEX IF NOT EXISTS idx_support_satisfaction_surveys_updated_at ON support.satisfaction_surveys (updated_at);

CREATE TABLE IF NOT EXISTS support.satisfaction_responses (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  survey_id uuid NOT NULL,
  score smallint NOT NULL,
  comment_text text,
  submitted_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_satisfaction_responses_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_satisfaction_responses_tenant ON support.satisfaction_responses (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_satisfaction_responses_survey_id ON support.satisfaction_responses (survey_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_satisfaction_responses_created_at ON support.satisfaction_responses (created_at);
CREATE INDEX IF NOT EXISTS idx_support_satisfaction_responses_updated_at ON support.satisfaction_responses (updated_at);

CREATE TABLE IF NOT EXISTS support.reconciliation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_type varchar(64) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'running',
  started_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
  completed_at timestamptz,
  result_digest char(64),
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_reconciliation_runs_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_reconciliation_runs_tenant ON support.reconciliation_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_reconciliation_runs_created_at ON support.reconciliation_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_support_reconciliation_runs_updated_at ON support.reconciliation_runs (updated_at);

CREATE TABLE IF NOT EXISTS support.reconciliation_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  run_id uuid NOT NULL,
  resource_type varchar(64) NOT NULL,
  resource_ref varchar(255) NOT NULL,
  finding_code varchar(64) NOT NULL,
  status varchar(32) NOT NULL DEFAULT 'open',
  resolution_note text,
  version bigint NOT NULL DEFAULT 1,
  CONSTRAINT uq_support_reconciliation_items_id_tenant UNIQUE (id, tenant_id),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (substring(tenant_id::text from 15 for 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_reconciliation_items_tenant ON support.reconciliation_items (tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_reconciliation_items_run_id ON support.reconciliation_items (run_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_support_reconciliation_items_created_at ON support.reconciliation_items (created_at);
CREATE INDEX IF NOT EXISTS idx_support_reconciliation_items_updated_at ON support.reconciliation_items (updated_at);

CREATE TABLE IF NOT EXISTS support.commerce_source_facts (
  id uuid PRIMARY KEY,
  event_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  source_module text NOT NULL,
  event_type text NOT NULL,
  event_version integer NOT NULL CHECK (event_version > 0),
  aggregate_kind text NOT NULL,
  aggregate_ref text NOT NULL,
  producer_version bigint NOT NULL CHECK (producer_version >= 0),
  order_id uuid,
  correlation_id uuid,
  causation_id uuid,
  envelope_digest text NOT NULL,
  payload_digest text NOT NULL,
  normalized_json jsonb NOT NULL,
  occurred_at timestamptz NOT NULL,
  recorded_at timestamptz NOT NULL,
  CONSTRAINT uq_support_commerce_source_facts_event_id_tenant_id UNIQUE (tenant_id, event_id),
  CHECK (jsonb_typeof(normalized_json) = 'object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_commerce_source_facts_order ON support.commerce_source_facts (tenant_id, order_id, occurred_at, event_id) WHERE order_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_support_commerce_source_facts_correlation ON support.commerce_source_facts (tenant_id, correlation_id, occurred_at, event_id) WHERE correlation_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS support.commerce_projection_versions (
  id uuid PRIMARY KEY,
  source_event_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  kind text NOT NULL,
  resource_ref text NOT NULL,
  order_id uuid,
  producer_version bigint NOT NULL CHECK (producer_version >= 0),
  status text NOT NULL,
  amount_minor bigint NOT NULL DEFAULT 0,
  currency_code varchar(3),
  currency_exponent smallint NOT NULL DEFAULT 0 CHECK (currency_exponent BETWEEN 0 AND 4),
  manual_action_required boolean NOT NULL DEFAULT false,
  document_ref text,
  evidence_digest text,
  normalized_json jsonb NOT NULL,
  occurred_at timestamptz NOT NULL,
  recorded_at timestamptz NOT NULL,
  CONSTRAINT uq_support_commerce_projection_versions_source_event_id_tenant_id UNIQUE (tenant_id, source_event_id),
  CHECK (jsonb_typeof(normalized_json) = 'object'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_commerce_projection_order ON support.commerce_projection_versions (tenant_id, order_id, occurred_at, source_event_id) WHERE order_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_support_commerce_projection_resource ON support.commerce_projection_versions (tenant_id, kind, resource_ref, producer_version, source_event_id);
CREATE INDEX IF NOT EXISTS idx_support_commerce_projection_source_fk ON support.commerce_projection_versions (tenant_id, source_event_id);

CREATE TABLE IF NOT EXISTS support.commerce_read_audits (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_id text NOT NULL,
  actor_type text NOT NULL,
  request_id text NOT NULL,
  purpose text NOT NULL,
  lookup_kind text NOT NULL,
  lookup_ref text NOT NULL,
  result_count integer NOT NULL CHECK (result_count >= 0),
  result_digest text NOT NULL,
  read_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_commerce_read_audits_tenant ON support.commerce_read_audits (tenant_id, read_at, id);

CREATE TABLE IF NOT EXISTS support.commerce_reconciliation_items (
  id uuid PRIMARY KEY,
  source_event_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  resource_ref text NOT NULL,
  code text NOT NULL,
  expected text NOT NULL,
  observed text NOT NULL,
  recorded_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_support_commerce_reconciliation_items_tenant ON support.commerce_reconciliation_items (tenant_id, recorded_at, id);
CREATE INDEX IF NOT EXISTS idx_support_commerce_reconciliation_source_fk ON support.commerce_reconciliation_items (tenant_id, source_event_id);
