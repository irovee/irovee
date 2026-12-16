-- Pilot OSS DDL for algotrade: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS algotrade;

CREATE TABLE IF NOT EXISTS algotrade.accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_accounts_tenant_id ON algotrade.accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_accounts_deleted_at ON algotrade.accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounts_created_at ON algotrade.accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_accounts_deleted_at ON algotrade.accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_accounts_tenant_id ON algotrade.accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounts_updated_at ON algotrade.accounts (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.account_balances (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_account_balances_tenant_id ON algotrade.account_balances (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_account_balances_deleted_at ON algotrade.account_balances (deleted_at);
CREATE INDEX IF NOT EXISTS idx_account_balances_created_at ON algotrade.account_balances (created_at);
CREATE INDEX IF NOT EXISTS idx_account_balances_deleted_at ON algotrade.account_balances (deleted_at);
CREATE INDEX IF NOT EXISTS idx_account_balances_tenant_id ON algotrade.account_balances (tenant_id);
CREATE INDEX IF NOT EXISTS idx_account_balances_updated_at ON algotrade.account_balances (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.alert_deliveries (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  alert_event_id varchar(36) NOT NULL,
  alert_rule_id varchar(36),
  attempt_count integer NOT NULL DEFAULT 0,
  channel varchar(30) NOT NULL,
  delivered_at timestamptz,
  destination varchar(500) NOT NULL,
  failure_reason varchar(1000),
  provider varchar(80),
  provider_ref varchar(160),
  queued_at timestamptz,
  sent_at timestamptz,
  CHECK (channel IN ('push', 'email', 'sms', 'telegram', 'whatsapp')),
  CHECK (status IN ('queued', 'sending', 'delivered', 'failed', 'canceled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_alert_rule_id ON algotrade.alert_deliveries (alert_rule_id);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_channel_status ON algotrade.alert_deliveries (channel, status);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_event ON algotrade.alert_deliveries (alert_event_id);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_provider ON algotrade.alert_deliveries (provider);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_provider_ref ON algotrade.alert_deliveries (provider_ref);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_queued_at ON algotrade.alert_deliveries (queued_at);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_sent_at ON algotrade.alert_deliveries (sent_at);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_status_date ON algotrade.alert_deliveries (delivered_at, status);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_tenant_id ON algotrade.alert_deliveries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_alert_deliveries_tenant_id ON algotrade.alert_deliveries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_alert_deliveries_deleted_at ON algotrade.alert_deliveries (deleted_at);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_created_at ON algotrade.alert_deliveries (created_at);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_deleted_at ON algotrade.alert_deliveries (deleted_at);
CREATE INDEX IF NOT EXISTS idx_alert_deliveries_updated_at ON algotrade.alert_deliveries (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.alert_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36),
  acknowledged_at timestamptz,
  alert_rule_id varchar(36),
  event_type varchar(80) NOT NULL,
  message varchar(2000) NOT NULL,
  occurred_at timestamptz NOT NULL,
  severity varchar(30) NOT NULL DEFAULT 'info',
  source_id varchar(120),
  source_type varchar(80),
  strategy_id varchar(36),
  strategy_run_id varchar(36),
  title varchar(240) NOT NULL,
  CHECK (event_type IN ('order_submitted', 'order_filled', 'order_rejected', 'position_opened', 'position_closed', 'risk_breached', 'strategy_halted', 'backtest_completed', 'broker_disconnected', 'kill_switch_triggered')),
  CHECK (severity IN ('info', 'warning', 'critical')),
  CHECK (status IN ('created', 'queued', 'delivered', 'failed', 'acknowledged')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_alert_events_account_id ON algotrade.alert_events (account_id);
CREATE INDEX IF NOT EXISTS idx_alert_events_acknowledged_at ON algotrade.alert_events (acknowledged_at);
CREATE INDEX IF NOT EXISTS idx_alert_events_alert_rule_id ON algotrade.alert_events (alert_rule_id);
CREATE INDEX IF NOT EXISTS idx_alert_events_occurred_at ON algotrade.alert_events (occurred_at);
CREATE INDEX IF NOT EXISTS idx_alert_events_severity ON algotrade.alert_events (severity);
CREATE INDEX IF NOT EXISTS idx_alert_events_source_id ON algotrade.alert_events (source_id);
CREATE INDEX IF NOT EXISTS idx_alert_events_source_type ON algotrade.alert_events (source_type);
CREATE INDEX IF NOT EXISTS idx_alert_events_strategy_id ON algotrade.alert_events (strategy_id);
CREATE INDEX IF NOT EXISTS idx_alert_events_strategy_run_id ON algotrade.alert_events (strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_alert_events_tenant_id ON algotrade.alert_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_alert_events_type_status ON algotrade.alert_events (event_type, status);
CREATE INDEX IF NOT EXISTS idx_baseline_alert_events_tenant_id ON algotrade.alert_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_alert_events_deleted_at ON algotrade.alert_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_alert_events_created_at ON algotrade.alert_events (created_at);
CREATE INDEX IF NOT EXISTS idx_alert_events_deleted_at ON algotrade.alert_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_alert_events_updated_at ON algotrade.alert_events (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.alert_rules (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36),
  channel varchar(30) NOT NULL,
  destination varchar(500) NOT NULL,
  destination_verification_status varchar(30) NOT NULL DEFAULT 'pending',
  destination_verified boolean NOT NULL DEFAULT false,
  event_type varchar(80) NOT NULL,
  filters jsonb NOT NULL DEFAULT '{}',
  last_triggered_at timestamptz,
  name varchar(160) NOT NULL,
  strategy_id varchar(36),
  user_id varchar(36),
  CHECK (channel IN ('push', 'email', 'sms', 'telegram', 'whatsapp')),
  CHECK (destination_verification_status IN ('pending', 'verified', 'failed')),
  CHECK (event_type IN ('order_submitted', 'order_filled', 'order_rejected', 'position_opened', 'position_closed', 'risk_breached', 'strategy_halted', 'backtest_completed', 'broker_disconnected', 'kill_switch_triggered')),
  CHECK (status IN ('active', 'paused', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_alert_rules_account_id ON algotrade.alert_rules (account_id);
CREATE INDEX IF NOT EXISTS idx_alert_rules_channel_status ON algotrade.alert_rules (channel, status);
CREATE INDEX IF NOT EXISTS idx_alert_rules_destination_verification_status ON algotrade.alert_rules (destination_verification_status);
CREATE INDEX IF NOT EXISTS idx_alert_rules_destination_verified ON algotrade.alert_rules (destination_verified);
CREATE INDEX IF NOT EXISTS idx_alert_rules_event_status ON algotrade.alert_rules (event_type, status);
CREATE INDEX IF NOT EXISTS idx_alert_rules_last_triggered_at ON algotrade.alert_rules (last_triggered_at);
CREATE INDEX IF NOT EXISTS idx_alert_rules_name ON algotrade.alert_rules (name);
CREATE INDEX IF NOT EXISTS idx_alert_rules_strategy_id ON algotrade.alert_rules (strategy_id);
CREATE INDEX IF NOT EXISTS idx_alert_rules_tenant_id ON algotrade.alert_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_alert_rules_user_id ON algotrade.alert_rules (user_id);
CREATE INDEX IF NOT EXISTS idx_baseline_alert_rules_tenant_id ON algotrade.alert_rules (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_alert_rules_deleted_at ON algotrade.alert_rules (deleted_at);
CREATE INDEX IF NOT EXISTS idx_alert_rules_created_at ON algotrade.alert_rules (created_at);
CREATE INDEX IF NOT EXISTS idx_alert_rules_deleted_at ON algotrade.alert_rules (deleted_at);
CREATE INDEX IF NOT EXISTS idx_alert_rules_updated_at ON algotrade.alert_rules (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.audit_logs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_audit_logs_tenant_id ON algotrade.audit_logs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_audit_logs_deleted_at ON algotrade.audit_logs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON algotrade.audit_logs (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_deleted_at ON algotrade.audit_logs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant_id ON algotrade.audit_logs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_updated_at ON algotrade.audit_logs (updated_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant_strategy_run_activity
  ON algotrade.audit_logs (tenant_id, (data ->> 'strategy_run_id'), created_at DESC, id DESC)
  WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS algotrade.backtest_positions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  avg_entry_price numeric(30,10) NOT NULL DEFAULT 0,
  backtest_run_id varchar(36) NOT NULL,
  closed_at timestamptz,
  exit_price numeric(30,10),
  instrument_id varchar(36) NOT NULL,
  opened_at timestamptz,
  quantity numeric(30,10) NOT NULL,
  realized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  side varchar(20) NOT NULL,
  strategy_id varchar(36) NOT NULL,
  strategy_leg_id varchar(36),
  strategy_version_id varchar(36) NOT NULL,
  unrealized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  CHECK (side IN ('long', 'short', 'flat')),
  CHECK (status IN ('open', 'closed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_closed_at ON algotrade.backtest_positions (closed_at);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_instrument_status ON algotrade.backtest_positions (instrument_id, status);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_opened_at ON algotrade.backtest_positions (opened_at);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_run_status ON algotrade.backtest_positions (backtest_run_id, status);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_side ON algotrade.backtest_positions (side);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_strategy_id ON algotrade.backtest_positions (strategy_id);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_strategy_leg_id ON algotrade.backtest_positions (strategy_leg_id);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_strategy_version_id ON algotrade.backtest_positions (strategy_version_id);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_tenant_id ON algotrade.backtest_positions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_backtest_positions_tenant_id ON algotrade.backtest_positions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_backtest_positions_deleted_at ON algotrade.backtest_positions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_created_at ON algotrade.backtest_positions (created_at);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_deleted_at ON algotrade.backtest_positions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_backtest_positions_updated_at ON algotrade.backtest_positions (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.backtest_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  assumptions jsonb NOT NULL DEFAULT '{}',
  brokerage_bps numeric(18,6) NOT NULL DEFAULT 0,
  completed_at timestamptz,
  date_from timestamptz NOT NULL,
  date_to timestamptz NOT NULL,
  error_code varchar(120),
  error_message varchar(1000),
  initial_capital numeric(30,10) NOT NULL,
  slippage_bps numeric(18,6) NOT NULL DEFAULT 0,
  started_at timestamptz,
  strategy_id varchar(36) NOT NULL,
  strategy_version_id varchar(36) NOT NULL,
  CHECK (status IN ('draft', 'queued', 'running', 'completed', 'failed', 'canceled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_completed_at ON algotrade.backtest_runs (completed_at);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_date_range ON algotrade.backtest_runs (date_from, date_to);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_error_code ON algotrade.backtest_runs (error_code);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_started_at ON algotrade.backtest_runs (started_at);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_strategy_id ON algotrade.backtest_runs (strategy_id);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_tenant_id ON algotrade.backtest_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_version_status ON algotrade.backtest_runs (status, strategy_version_id);
CREATE INDEX IF NOT EXISTS idx_baseline_backtest_runs_tenant_id ON algotrade.backtest_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_backtest_runs_deleted_at ON algotrade.backtest_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_created_at ON algotrade.backtest_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_deleted_at ON algotrade.backtest_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_updated_at ON algotrade.backtest_runs (updated_at);
CREATE INDEX IF NOT EXISTS idx_backtest_runs_status ON algotrade.backtest_runs (status);

CREATE TABLE IF NOT EXISTS algotrade.backtest_trades (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  backtest_run_id varchar(36) NOT NULL,
  bar_time timestamptz,
  executed_at timestamptz NOT NULL,
  fees numeric(30,10) NOT NULL DEFAULT 0,
  instrument_id varchar(36) NOT NULL,
  notional numeric(30,10) NOT NULL,
  price numeric(30,10) NOT NULL,
  quantity numeric(30,10) NOT NULL,
  realized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  side varchar(20) NOT NULL,
  slippage numeric(30,10) NOT NULL DEFAULT 0,
  strategy_id varchar(36) NOT NULL,
  strategy_leg_id varchar(36),
  strategy_version_id varchar(36) NOT NULL,
  CHECK (side IN ('buy', 'sell')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_bar_time ON algotrade.backtest_trades (bar_time);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_instrument_time ON algotrade.backtest_trades (executed_at, instrument_id);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_run_time ON algotrade.backtest_trades (backtest_run_id, executed_at);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_side ON algotrade.backtest_trades (side);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_strategy_id ON algotrade.backtest_trades (strategy_id);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_strategy_leg_id ON algotrade.backtest_trades (strategy_leg_id);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_strategy_version_id ON algotrade.backtest_trades (strategy_version_id);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_tenant_id ON algotrade.backtest_trades (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_backtest_trades_tenant_id ON algotrade.backtest_trades (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_backtest_trades_deleted_at ON algotrade.backtest_trades (deleted_at);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_created_at ON algotrade.backtest_trades (created_at);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_deleted_at ON algotrade.backtest_trades (deleted_at);
CREATE INDEX IF NOT EXISTS idx_backtest_trades_updated_at ON algotrade.backtest_trades (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.broker_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36) NOT NULL,
  broker varchar(80) NOT NULL,
  broker_account_ref varchar(160) NOT NULL,
  display_name varchar(200),
  environment varchar(30) NOT NULL,
  is_paper boolean NOT NULL DEFAULT false,
  verified_at timestamptz,
  owner_user_id uuid NOT NULL,
  CHECK (environment IN ('paper', 'sandbox', 'live')),
  CHECK (status IN ('draft', 'active', 'disabled', 'suspended', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_account_status ON algotrade.broker_accounts (account_id, status);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_broker ON algotrade.broker_accounts (broker);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_broker_account_ref ON algotrade.broker_accounts (broker_account_ref);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_environment ON algotrade.broker_accounts (environment);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_is_paper ON algotrade.broker_accounts (is_paper);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_tenant_id ON algotrade.broker_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_verified_at ON algotrade.broker_accounts (verified_at);
CREATE INDEX IF NOT EXISTS idx_baseline_broker_accounts_tenant_id ON algotrade.broker_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_broker_accounts_deleted_at ON algotrade.broker_accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_created_at ON algotrade.broker_accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_deleted_at ON algotrade.broker_accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_updated_at ON algotrade.broker_accounts (updated_at);
CREATE INDEX IF NOT EXISTS idx_broker_accounts_owner_user_id ON algotrade.broker_accounts (owner_user_id);

CREATE TABLE IF NOT EXISTS algotrade.broker_credentials (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  secret_ref text,
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36) NOT NULL,
  broker varchar(80) NOT NULL,
  broker_account_id varchar(36) NOT NULL,
  credential_type varchar(40) NOT NULL,
  environment varchar(30) NOT NULL,
  expires_at timestamptz,
  last_verified_at timestamptz,
  secret_key_id uuid,
  CHECK (credential_type IN ('api_key', 'oauth', 'wallet', 'session', 'token')),
  CHECK (environment IN ('paper', 'sandbox', 'live')),
  CHECK (status IN ('draft', 'active', 'disabled', 'expired', 'revoked')),
  CHECK (secret_key_id IS NULL OR substring(secret_key_id::text from 15 for 1) = '7'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_account_status ON algotrade.broker_credentials (account_id, status);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_broker ON algotrade.broker_credentials (broker);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_broker_account_status ON algotrade.broker_credentials (broker_account_id, status);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_credential_type ON algotrade.broker_credentials (credential_type);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_environment ON algotrade.broker_credentials (environment);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_expires_at ON algotrade.broker_credentials (expires_at);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_last_verified_at ON algotrade.broker_credentials (last_verified_at);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_tenant_id ON algotrade.broker_credentials (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_broker_credentials_tenant_id ON algotrade.broker_credentials (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_broker_credentials_deleted_at ON algotrade.broker_credentials (deleted_at);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_created_at ON algotrade.broker_credentials (created_at);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_deleted_at ON algotrade.broker_credentials (deleted_at);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_updated_at ON algotrade.broker_credentials (updated_at);
CREATE INDEX IF NOT EXISTS idx_broker_credentials_secret_key_id ON algotrade.broker_credentials (secret_key_id, id);

CREATE TABLE IF NOT EXISTS algotrade.candles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  close numeric NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  end_time timestamptz NOT NULL,
  exchange_code varchar(80) NOT NULL,
  high numeric NOT NULL,
  instrument_id varchar(36) NOT NULL,
  low numeric NOT NULL,
  open numeric NOT NULL,
  provider varchar(80) NOT NULL,
  provider_instrument_id varchar(160) NOT NULL,
  provider_payload jsonb NOT NULL DEFAULT '{}',
  start_time timestamptz NOT NULL,
  status varchar(80) NOT NULL DEFAULT 'draft',
  symbol varchar(160) NOT NULL,
  timeframe varchar(80) NOT NULL,
  turnover numeric,
  volume numeric,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  price_basis varchar(40) NOT NULL DEFAULT 'last',
  CHECK (timeframe IN ('1m', '3m', '5m', '15m', '30m', '1h', '1d', '1w')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_candles_tenant_provider_instrument_timeframe_start ON algotrade.candles (tenant_id, provider, provider_instrument_id, timeframe, start_time) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_baseline_candles_tenant_id ON algotrade.candles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_candles_deleted_at ON algotrade.candles (deleted_at);
CREATE INDEX IF NOT EXISTS idx_candles_created_at ON algotrade.candles (created_at);
CREATE INDEX IF NOT EXISTS idx_candles_deleted_at ON algotrade.candles (deleted_at);
CREATE INDEX IF NOT EXISTS idx_candles_tenant_id ON algotrade.candles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_candles_updated_at ON algotrade.candles (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_candles_polymarket_natural_key ON algotrade.candles (tenant_id, provider, provider_instrument_id, timeframe, start_time) WHERE deleted_at IS NULL AND provider = 'polymarket';
CREATE UNIQUE INDEX IF NOT EXISTS uniq_candles_provider_identity ON algotrade.candles (tenant_id, provider, provider_instrument_id, timeframe, start_time) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS algotrade.debug_price_overrides (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  ask numeric(30,10),
  bid numeric(30,10),
  debug_session_id varchar(36) NOT NULL,
  effective_at timestamptz,
  expires_at timestamptz,
  instrument_id varchar(36) NOT NULL,
  last numeric(30,10),
  reason varchar(500),
  spread numeric(30,10),
  strategy_run_id varchar(36),
  CHECK (status IN ('active', 'expired', 'canceled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_effective_at ON algotrade.debug_price_overrides (effective_at);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_expires_at ON algotrade.debug_price_overrides (expires_at);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_instrument_status ON algotrade.debug_price_overrides (instrument_id, status);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_session_status ON algotrade.debug_price_overrides (debug_session_id, status);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_strategy_run_id ON algotrade.debug_price_overrides (strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_tenant_id ON algotrade.debug_price_overrides (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_debug_price_overrides_tenant_id ON algotrade.debug_price_overrides (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_debug_price_overrides_deleted_at ON algotrade.debug_price_overrides (deleted_at);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_created_at ON algotrade.debug_price_overrides (created_at);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_deleted_at ON algotrade.debug_price_overrides (deleted_at);
CREATE INDEX IF NOT EXISTS idx_debug_price_overrides_updated_at ON algotrade.debug_price_overrides (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.debug_sessions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  ended_at timestamptz,
  expires_at timestamptz,
  mode varchar(40) NOT NULL,
  started_at timestamptz,
  strategy_id varchar(36) NOT NULL,
  strategy_run_id varchar(36),
  strategy_version_id varchar(36) NOT NULL,
  CHECK (mode IN ('dry_cycle', 'condition_trace', 'price_override')),
  CHECK (status IN ('draft', 'active', 'completed', 'expired', 'canceled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_ended_at ON algotrade.debug_sessions (ended_at);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_expires_at ON algotrade.debug_sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_mode ON algotrade.debug_sessions (mode);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_run_status ON algotrade.debug_sessions (status, strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_started_at ON algotrade.debug_sessions (started_at);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_strategy_id ON algotrade.debug_sessions (strategy_id);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_strategy_version_id ON algotrade.debug_sessions (strategy_version_id);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_tenant_id ON algotrade.debug_sessions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_debug_sessions_tenant_id ON algotrade.debug_sessions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_debug_sessions_deleted_at ON algotrade.debug_sessions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_created_at ON algotrade.debug_sessions (created_at);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_deleted_at ON algotrade.debug_sessions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_updated_at ON algotrade.debug_sessions (updated_at);
CREATE INDEX IF NOT EXISTS idx_debug_sessions_status ON algotrade.debug_sessions (status);

CREATE TABLE IF NOT EXISTS algotrade.exchanges (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  country varchar(80),
  data jsonb NOT NULL DEFAULT '{}',
  exchange_code varchar(80) NOT NULL,
  metadata jsonb NOT NULL DEFAULT '{}',
  mic varchar(20),
  name varchar(200) NOT NULL,
  provider varchar(80) NOT NULL,
  status varchar(80) NOT NULL DEFAULT 'draft',
  timezone varchar(80) NOT NULL,
  trading_calendar jsonb NOT NULL DEFAULT '{}',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_exchanges_tenant_id ON algotrade.exchanges (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_exchanges_deleted_at ON algotrade.exchanges (deleted_at);
CREATE INDEX IF NOT EXISTS idx_exchanges_created_at ON algotrade.exchanges (created_at);
CREATE INDEX IF NOT EXISTS idx_exchanges_deleted_at ON algotrade.exchanges (deleted_at);
CREATE INDEX IF NOT EXISTS idx_exchanges_tenant_id ON algotrade.exchanges (tenant_id);
CREATE INDEX IF NOT EXISTS idx_exchanges_updated_at ON algotrade.exchanges (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.execution_logs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_execution_logs_tenant_id ON algotrade.execution_logs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_execution_logs_deleted_at ON algotrade.execution_logs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_execution_logs_created_at ON algotrade.execution_logs (created_at);
CREATE INDEX IF NOT EXISTS idx_execution_logs_deleted_at ON algotrade.execution_logs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_execution_logs_tenant_id ON algotrade.execution_logs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_execution_logs_updated_at ON algotrade.execution_logs (updated_at);
CREATE INDEX IF NOT EXISTS idx_execution_logs_tenant_strategy_run_activity
  ON algotrade.execution_logs (tenant_id, (data ->> 'strategy_run_id'), created_at DESC, id DESC)
  WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS algotrade.external_sync_states (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  import_key text,
  CHECK (import_key IS NULL OR import_key ~ '^[0-9a-f]{64}$'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_external_sync_states_tenant_id ON algotrade.external_sync_states (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_external_sync_states_deleted_at ON algotrade.external_sync_states (deleted_at);
CREATE INDEX IF NOT EXISTS idx_external_sync_states_created_at ON algotrade.external_sync_states (created_at);
CREATE INDEX IF NOT EXISTS idx_external_sync_states_deleted_at ON algotrade.external_sync_states (deleted_at);
CREATE INDEX IF NOT EXISTS idx_external_sync_states_tenant_id ON algotrade.external_sync_states (tenant_id);
CREATE INDEX IF NOT EXISTS idx_external_sync_states_updated_at ON algotrade.external_sync_states (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_external_sync_import ON algotrade.external_sync_states (tenant_id, import_key);

CREATE TABLE IF NOT EXISTS algotrade.instruments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asset_class varchar(80) NOT NULL,
  base_asset varchar(160),
  data jsonb NOT NULL DEFAULT '{}',
  exchange_code varchar(80) NOT NULL,
  exchange_id varchar(36) NOT NULL,
  expiry timestamptz,
  instrument_type varchar(80),
  lot_size numeric NOT NULL DEFAULT 1,
  metadata jsonb NOT NULL DEFAULT '{}',
  name varchar(240) NOT NULL,
  option_type varchar(80) NOT NULL,
  provider varchar(80) NOT NULL,
  provider_attributes jsonb NOT NULL DEFAULT '{}',
  provider_instrument_id varchar(160) NOT NULL,
  quote_asset varchar(160),
  status varchar(80) NOT NULL DEFAULT 'draft',
  strike numeric,
  symbol varchar(160) NOT NULL,
  tick_size numeric NOT NULL DEFAULT 0,
  tradable boolean NOT NULL DEFAULT true,
  trading_symbol varchar(160) NOT NULL,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (asset_class IN ('equity', 'option', 'future', 'crypto', 'forex', 'commodity', 'prediction_market')),
  CHECK (
      (asset_class = 'option' AND option_type IN ('call', 'put'))
      OR (asset_class <> 'option' AND option_type = '')
    ),
  CHECK ((asset_class = 'option' AND option_type IN ('call', 'put')) OR (asset_class <> 'option' AND option_type = '')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_instruments_polymarket_market_type
    ON algotrade.instruments (tenant_id, provider, (provider_attributes ->> 'market_type'), expiry)
    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_baseline_instruments_tenant_id ON algotrade.instruments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_instruments_deleted_at ON algotrade.instruments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_instruments_created_at ON algotrade.instruments (created_at);
CREATE INDEX IF NOT EXISTS idx_instruments_deleted_at ON algotrade.instruments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_instruments_tenant_id ON algotrade.instruments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_instruments_updated_at ON algotrade.instruments (updated_at);
CREATE INDEX IF NOT EXISTS idx_instruments_polymarket_explicit_quote_capture ON algotrade.instruments (tenant_id, expiry, provider_instrument_id) WHERE deleted_at IS NULL
      AND provider = 'polymarket'
      AND status = 'active'
      AND tradable = true
      AND COALESCE(data ->> 'candle_subscription_enabled', 'false') = 'true';
CREATE UNIQUE INDEX IF NOT EXISTS uq_instruments_provider_identity ON algotrade.instruments (tenant_id, provider, exchange_code, provider_instrument_id);

CREATE TABLE IF NOT EXISTS algotrade.market_feeds (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_market_feeds_tenant_id ON algotrade.market_feeds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_market_feeds_deleted_at ON algotrade.market_feeds (deleted_at);
CREATE INDEX IF NOT EXISTS idx_market_feeds_created_at ON algotrade.market_feeds (created_at);
CREATE INDEX IF NOT EXISTS idx_market_feeds_deleted_at ON algotrade.market_feeds (deleted_at);
CREATE INDEX IF NOT EXISTS idx_market_feeds_tenant_id ON algotrade.market_feeds (tenant_id);
CREATE INDEX IF NOT EXISTS idx_market_feeds_updated_at ON algotrade.market_feeds (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.market_ticks (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  ask numeric,
  ask_size numeric,
  bid numeric,
  bid_size numeric,
  data jsonb NOT NULL DEFAULT '{}',
  event_time timestamptz NOT NULL,
  exchange_code varchar(80) NOT NULL,
  instrument_id varchar(36) NOT NULL,
  last_price numeric NOT NULL,
  provider varchar(80) NOT NULL,
  provider_instrument_id varchar(160) NOT NULL,
  provider_payload jsonb NOT NULL DEFAULT '{}',
  received_at timestamptz,
  status varchar(80) NOT NULL DEFAULT 'draft',
  symbol varchar(160) NOT NULL,
  volume numeric,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_market_ticks_tenant_id ON algotrade.market_ticks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_market_ticks_deleted_at ON algotrade.market_ticks (deleted_at);
CREATE INDEX IF NOT EXISTS idx_market_ticks_created_at ON algotrade.market_ticks (created_at);
CREATE INDEX IF NOT EXISTS idx_market_ticks_deleted_at ON algotrade.market_ticks (deleted_at);
CREATE INDEX IF NOT EXISTS idx_market_ticks_tenant_id ON algotrade.market_ticks (tenant_id);
CREATE INDEX IF NOT EXISTS idx_market_ticks_updated_at ON algotrade.market_ticks (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.orders (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36),
  avg_fill_price numeric(30,10),
  broker_account_id varchar(36),
  broker_order_id varchar(120),
  client_order_id varchar(120),
  filled_at timestamptz,
  filled_quantity numeric(30,10) NOT NULL DEFAULT 0,
  idempotency_key varchar(160) NOT NULL,
  instrument_id varchar(36) NOT NULL,
  order_type varchar(30) NOT NULL,
  price numeric(30,10),
  quantity numeric(30,10) NOT NULL,
  side varchar(20) NOT NULL,
  strategy_id varchar(36) NOT NULL,
  strategy_leg_id varchar(36),
  strategy_run_id varchar(36) NOT NULL,
  submitted_at timestamptz,
  CHECK (order_type IN ('market', 'limit', 'stop', 'stop_limit')),
  CHECK (side IN ('buy', 'sell')),
  CHECK (status IN ('draft', 'pending', 'submitted', 'open', 'partially_filled', 'filled', 'canceled', 'expired', 'rejected', 'failed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_orders_tenant_idempotency ON algotrade.orders (tenant_id, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_orders_account_status ON algotrade.orders (account_id, status);
CREATE INDEX IF NOT EXISTS idx_orders_broker_account_id ON algotrade.orders (broker_account_id);
CREATE INDEX IF NOT EXISTS idx_orders_broker_order_id ON algotrade.orders (broker_order_id);
CREATE INDEX IF NOT EXISTS idx_orders_client_order_id ON algotrade.orders (client_order_id);
CREATE INDEX IF NOT EXISTS idx_orders_filled_at ON algotrade.orders (filled_at);
CREATE INDEX IF NOT EXISTS idx_orders_instrument_status ON algotrade.orders (instrument_id, status);
CREATE INDEX IF NOT EXISTS idx_orders_run_status ON algotrade.orders (status, strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_orders_side ON algotrade.orders (side);
CREATE INDEX IF NOT EXISTS idx_orders_strategy_id ON algotrade.orders (strategy_id);
CREATE INDEX IF NOT EXISTS idx_orders_strategy_leg_id ON algotrade.orders (strategy_leg_id);
CREATE INDEX IF NOT EXISTS idx_orders_submitted_at ON algotrade.orders (submitted_at);
CREATE INDEX IF NOT EXISTS idx_orders_tenant_id ON algotrade.orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_orders_tenant_id ON algotrade.orders (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_orders_deleted_at ON algotrade.orders (deleted_at);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON algotrade.orders (created_at);
CREATE INDEX IF NOT EXISTS idx_orders_deleted_at ON algotrade.orders (deleted_at);
CREATE INDEX IF NOT EXISTS idx_orders_updated_at ON algotrade.orders (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.orderbook_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  asks jsonb NOT NULL,
  best_ask numeric,
  best_bid numeric,
  bids jsonb NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  depth integer NOT NULL DEFAULT 0,
  event_time timestamptz NOT NULL,
  exchange_code varchar(80) NOT NULL,
  instrument_id varchar(36) NOT NULL,
  provider varchar(80) NOT NULL,
  provider_instrument_id varchar(160) NOT NULL,
  provider_payload jsonb NOT NULL DEFAULT '{}',
  received_at timestamptz,
  status varchar(80) NOT NULL DEFAULT 'draft',
  symbol varchar(160) NOT NULL,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_orderbook_snapshots_tenant_id ON algotrade.orderbook_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_orderbook_snapshots_deleted_at ON algotrade.orderbook_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_orderbook_snapshots_created_at ON algotrade.orderbook_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_orderbook_snapshots_deleted_at ON algotrade.orderbook_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_orderbook_snapshots_tenant_id ON algotrade.orderbook_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_orderbook_snapshots_updated_at ON algotrade.orderbook_snapshots (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.order_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_order_events_tenant_id ON algotrade.order_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_order_events_deleted_at ON algotrade.order_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_order_events_created_at ON algotrade.order_events (created_at);
CREATE INDEX IF NOT EXISTS idx_order_events_deleted_at ON algotrade.order_events (deleted_at);
CREATE INDEX IF NOT EXISTS idx_order_events_tenant_id ON algotrade.order_events (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_events_updated_at ON algotrade.order_events (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.performance_metrics (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36),
  backtest_run_id varchar(36) NOT NULL,
  losing_trades integer NOT NULL DEFAULT 0,
  max_drawdown numeric(30,10) NOT NULL DEFAULT 0,
  metric_date timestamptz,
  metric_type varchar(30) NOT NULL,
  realized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  sharpe numeric(18,8),
  strategy_id varchar(36) NOT NULL,
  strategy_version_id varchar(36) NOT NULL,
  total_pnl numeric(30,10) NOT NULL DEFAULT 0,
  trade_count integer NOT NULL DEFAULT 0,
  unrealized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  win_rate numeric(10,6) NOT NULL DEFAULT 0,
  winning_trades integer NOT NULL DEFAULT 0,
  CHECK (metric_type IN ('summary', 'daily', 'monthly')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_account_id ON algotrade.performance_metrics (account_id);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_metric_date ON algotrade.performance_metrics (metric_date);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_run_type ON algotrade.performance_metrics (backtest_run_id, metric_type);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_strategy_id ON algotrade.performance_metrics (strategy_id);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_strategy_version_id ON algotrade.performance_metrics (strategy_version_id);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_tenant_id ON algotrade.performance_metrics (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_performance_metrics_tenant_id ON algotrade.performance_metrics (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_performance_metrics_deleted_at ON algotrade.performance_metrics (deleted_at);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_created_at ON algotrade.performance_metrics (created_at);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_deleted_at ON algotrade.performance_metrics (deleted_at);
CREATE INDEX IF NOT EXISTS idx_performance_metrics_updated_at ON algotrade.performance_metrics (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.pnl_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_pnl_snapshots_tenant_id ON algotrade.pnl_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_pnl_snapshots_deleted_at ON algotrade.pnl_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_pnl_snapshots_created_at ON algotrade.pnl_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_pnl_snapshots_deleted_at ON algotrade.pnl_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_pnl_snapshots_tenant_id ON algotrade.pnl_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_pnl_snapshots_updated_at ON algotrade.pnl_snapshots (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.portfolios (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36) NOT NULL,
  base_currency varchar(12) NOT NULL,
  current_exposure numeric(30,10) NOT NULL DEFAULT 0,
  description varchar(1000),
  last_snapshot_at timestamptz,
  max_exposure numeric(30,10) NOT NULL DEFAULT 0,
  name varchar(160) NOT NULL,
  realized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  target_capital numeric(30,10) NOT NULL DEFAULT 0,
  unrealized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  CHECK (status IN ('draft', 'active', 'paused', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_portfolios_account_status ON algotrade.portfolios (account_id, status);
CREATE INDEX IF NOT EXISTS idx_portfolios_base_currency ON algotrade.portfolios (base_currency);
CREATE INDEX IF NOT EXISTS idx_portfolios_last_snapshot_at ON algotrade.portfolios (last_snapshot_at);
CREATE INDEX IF NOT EXISTS idx_portfolios_name ON algotrade.portfolios (name);
CREATE INDEX IF NOT EXISTS idx_portfolios_tenant_id ON algotrade.portfolios (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_portfolios_tenant_id ON algotrade.portfolios (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_portfolios_deleted_at ON algotrade.portfolios (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolios_created_at ON algotrade.portfolios (created_at);
CREATE INDEX IF NOT EXISTS idx_portfolios_deleted_at ON algotrade.portfolios (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolios_updated_at ON algotrade.portfolios (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.portfolio_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36) NOT NULL,
  allocation_pct numeric(10,6) NOT NULL DEFAULT 0,
  broker_account_id varchar(36),
  capital_limit numeric(30,10) NOT NULL DEFAULT 0,
  current_exposure numeric(30,10) NOT NULL DEFAULT 0,
  portfolio_id varchar(36) NOT NULL,
  CHECK (status IN ('active', 'paused', 'removed')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_portfolio_accounts_account ON algotrade.portfolio_accounts (account_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_accounts_broker_account_id ON algotrade.portfolio_accounts (broker_account_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_accounts_portfolio_status ON algotrade.portfolio_accounts (portfolio_id, status);
CREATE INDEX IF NOT EXISTS idx_portfolio_accounts_tenant_id ON algotrade.portfolio_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_portfolio_accounts_tenant_id ON algotrade.portfolio_accounts (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_portfolio_accounts_deleted_at ON algotrade.portfolio_accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_accounts_created_at ON algotrade.portfolio_accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_accounts_deleted_at ON algotrade.portfolio_accounts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_accounts_updated_at ON algotrade.portfolio_accounts (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.portfolio_allocation_targets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36),
  effective_from timestamptz,
  effective_to timestamptz,
  instrument_id varchar(36),
  max_allocation numeric(10,6) NOT NULL DEFAULT 1,
  min_allocation numeric(10,6) NOT NULL DEFAULT 0,
  portfolio_id varchar(36) NOT NULL,
  strategy_id varchar(36),
  target_allocation numeric(10,6) NOT NULL,
  target_exposure numeric(30,10) NOT NULL DEFAULT 0,
  target_type varchar(30) NOT NULL,
  CHECK (status IN ('active', 'paused', 'archived')),
  CHECK (target_type IN ('account', 'strategy', 'instrument', 'cash')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_allocation_targets_portfolio_status ON algotrade.portfolio_allocation_targets (portfolio_id, status);
CREATE INDEX IF NOT EXISTS idx_allocation_targets_strategy ON algotrade.portfolio_allocation_targets (strategy_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_account_id ON algotrade.portfolio_allocation_targets (account_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_effective_from ON algotrade.portfolio_allocation_targets (effective_from);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_effective_to ON algotrade.portfolio_allocation_targets (effective_to);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_instrument_id ON algotrade.portfolio_allocation_targets (instrument_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_target_type ON algotrade.portfolio_allocation_targets (target_type);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_tenant_id ON algotrade.portfolio_allocation_targets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_portfolio_allocation_targets_tenant_id ON algotrade.portfolio_allocation_targets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_portfolio_allocation_targets_deleted_at ON algotrade.portfolio_allocation_targets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_created_at ON algotrade.portfolio_allocation_targets (created_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_deleted_at ON algotrade.portfolio_allocation_targets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_allocation_targets_updated_at ON algotrade.portfolio_allocation_targets (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.portfolio_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36),
  actual_allocation numeric(10,6),
  allocation_drift numeric(10,6),
  cash_value numeric(30,10) NOT NULL DEFAULT 0,
  gross_exposure numeric(30,10) NOT NULL DEFAULT 0,
  net_exposure numeric(30,10) NOT NULL DEFAULT 0,
  portfolio_id varchar(36) NOT NULL,
  position_count integer NOT NULL DEFAULT 0,
  realized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  snapshot_at timestamptz NOT NULL,
  snapshot_date timestamptz NOT NULL,
  strategy_id varchar(36),
  target_allocation numeric(10,6),
  total_value numeric(30,10) NOT NULL DEFAULT 0,
  unrealized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_account_id ON algotrade.portfolio_snapshots (account_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_portfolio_date ON algotrade.portfolio_snapshots (portfolio_id, snapshot_date);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_snapshot_at ON algotrade.portfolio_snapshots (snapshot_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_strategy_id ON algotrade.portfolio_snapshots (strategy_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_tenant_id ON algotrade.portfolio_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_portfolio_snapshots_tenant_id ON algotrade.portfolio_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_portfolio_snapshots_deleted_at ON algotrade.portfolio_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_created_at ON algotrade.portfolio_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_deleted_at ON algotrade.portfolio_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_updated_at ON algotrade.portfolio_snapshots (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.positions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36),
  avg_entry_price numeric(30,10) NOT NULL DEFAULT 0,
  broker_account_id varchar(36),
  closed_at timestamptz,
  instrument_id varchar(36) NOT NULL,
  last_trade_id varchar(36),
  mark_price numeric(30,10),
  opened_at timestamptz,
  quantity numeric(30,10) NOT NULL,
  realized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  side varchar(20) NOT NULL,
  strategy_id varchar(36),
  strategy_leg_id varchar(36),
  strategy_run_id varchar(36),
  unrealized_pnl numeric(30,10) NOT NULL DEFAULT 0,
  CHECK (side IN ('long', 'short', 'flat')),
  CHECK (status IN ('open', 'closed', 'reconciling')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_positions_account_status ON algotrade.positions (account_id, status);
CREATE INDEX IF NOT EXISTS idx_positions_broker_account_id ON algotrade.positions (broker_account_id);
CREATE INDEX IF NOT EXISTS idx_positions_closed_at ON algotrade.positions (closed_at);
CREATE INDEX IF NOT EXISTS idx_positions_instrument_status ON algotrade.positions (instrument_id, status);
CREATE INDEX IF NOT EXISTS idx_positions_last_trade_id ON algotrade.positions (last_trade_id);
CREATE INDEX IF NOT EXISTS idx_positions_opened_at ON algotrade.positions (opened_at);
CREATE INDEX IF NOT EXISTS idx_positions_run_status ON algotrade.positions (status, strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_positions_side ON algotrade.positions (side);
CREATE INDEX IF NOT EXISTS idx_positions_strategy_id ON algotrade.positions (strategy_id);
CREATE INDEX IF NOT EXISTS idx_positions_strategy_leg_id ON algotrade.positions (strategy_leg_id);
CREATE INDEX IF NOT EXISTS idx_positions_tenant_id ON algotrade.positions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_positions_tenant_id ON algotrade.positions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_positions_deleted_at ON algotrade.positions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_positions_created_at ON algotrade.positions (created_at);
CREATE INDEX IF NOT EXISTS idx_positions_deleted_at ON algotrade.positions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_positions_updated_at ON algotrade.positions (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.report_exports (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_report_exports_tenant_id ON algotrade.report_exports (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_report_exports_deleted_at ON algotrade.report_exports (deleted_at);
CREATE INDEX IF NOT EXISTS idx_report_exports_created_at ON algotrade.report_exports (created_at);
CREATE INDEX IF NOT EXISTS idx_report_exports_deleted_at ON algotrade.report_exports (deleted_at);
CREATE INDEX IF NOT EXISTS idx_report_exports_tenant_id ON algotrade.report_exports (tenant_id);
CREATE INDEX IF NOT EXISTS idx_report_exports_updated_at ON algotrade.report_exports (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.resource_leases (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_resource_leases_tenant_id ON algotrade.resource_leases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_resource_leases_deleted_at ON algotrade.resource_leases (deleted_at);
CREATE INDEX IF NOT EXISTS idx_resource_leases_created_at ON algotrade.resource_leases (created_at);
CREATE INDEX IF NOT EXISTS idx_resource_leases_deleted_at ON algotrade.resource_leases (deleted_at);
CREATE INDEX IF NOT EXISTS idx_resource_leases_tenant_id ON algotrade.resource_leases (tenant_id);
CREATE INDEX IF NOT EXISTS idx_resource_leases_updated_at ON algotrade.resource_leases (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.risk_limits (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36) NOT NULL,
  action varchar(40) NOT NULL,
  active_from timestamptz,
  active_to timestamptz,
  limit_type varchar(60) NOT NULL,
  priority integer NOT NULL DEFAULT 100,
  review_required boolean NOT NULL DEFAULT false,
  review_status varchar(30) NOT NULL DEFAULT 'not_required',
  scope varchar(30) NOT NULL,
  strategy_id varchar(36),
  strategy_run_id varchar(36),
  threshold_unit varchar(30) NOT NULL,
  threshold_value numeric(30,10) NOT NULL,
  CHECK (action IN ('warn', 'block', 'halt', 'kill_switch', 'reduce_only')),
  CHECK (limit_type IN ('max_loss', 'max_drawdown', 'max_order_value', 'max_position_value', 'max_exposure', 'max_daily_trades', 'max_daily_loss', 'kill_switch', 'custom')),
  CHECK (review_status IN ('not_required', 'pending', 'approved', 'rejected')),
  CHECK (scope IN ('global', 'account', 'strategy', 'run', 'portfolio')),
  CHECK (status IN ('active', 'paused', 'archived')),
  CHECK (threshold_unit IN ('amount', 'percent', 'count', 'boolean')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_risk_limits_account_status ON algotrade.risk_limits (account_id, status);
CREATE INDEX IF NOT EXISTS idx_risk_limits_action ON algotrade.risk_limits (action);
CREATE INDEX IF NOT EXISTS idx_risk_limits_active_from ON algotrade.risk_limits (active_from);
CREATE INDEX IF NOT EXISTS idx_risk_limits_active_to ON algotrade.risk_limits (active_to);
CREATE INDEX IF NOT EXISTS idx_risk_limits_limit_type ON algotrade.risk_limits (limit_type);
CREATE INDEX IF NOT EXISTS idx_risk_limits_priority ON algotrade.risk_limits (priority);
CREATE INDEX IF NOT EXISTS idx_risk_limits_review_required ON algotrade.risk_limits (review_required);
CREATE INDEX IF NOT EXISTS idx_risk_limits_review_status ON algotrade.risk_limits (review_status);
CREATE INDEX IF NOT EXISTS idx_risk_limits_scope ON algotrade.risk_limits (scope);
CREATE INDEX IF NOT EXISTS idx_risk_limits_strategy_run_id ON algotrade.risk_limits (strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_risk_limits_strategy_status ON algotrade.risk_limits (status, strategy_id);
CREATE INDEX IF NOT EXISTS idx_risk_limits_tenant_id ON algotrade.risk_limits (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_risk_limits_tenant_id ON algotrade.risk_limits (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_risk_limits_deleted_at ON algotrade.risk_limits (deleted_at);
CREATE INDEX IF NOT EXISTS idx_risk_limits_created_at ON algotrade.risk_limits (created_at);
CREATE INDEX IF NOT EXISTS idx_risk_limits_deleted_at ON algotrade.risk_limits (deleted_at);
CREATE INDEX IF NOT EXISTS idx_risk_limits_updated_at ON algotrade.risk_limits (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.rule_breaches (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36) NOT NULL,
  action varchar(40) NOT NULL,
  breach_type varchar(60) NOT NULL,
  detected_at timestamptz NOT NULL,
  excess_value numeric(30,10),
  observed_value numeric(30,10) NOT NULL,
  order_id varchar(36),
  resolved_at timestamptz,
  review_note varchar(1000),
  reviewed_by varchar(120),
  risk_limit_id varchar(36) NOT NULL,
  severity varchar(30) NOT NULL,
  strategy_id varchar(36),
  strategy_run_id varchar(36),
  threshold_value numeric(30,10) NOT NULL,
  CHECK (action IN ('warn', 'block', 'halt', 'kill_switch', 'reduce_only')),
  CHECK (breach_type IN ('max_loss', 'max_drawdown', 'max_order_value', 'max_position_value', 'max_exposure', 'max_daily_trades', 'max_daily_loss', 'kill_switch', 'custom')),
  CHECK (severity IN ('info', 'warning', 'critical')),
  CHECK (status IN ('open', 'reviewing', 'resolved', 'ignored')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_account_status ON algotrade.rule_breaches (account_id, status);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_action ON algotrade.rule_breaches (action);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_breach_type ON algotrade.rule_breaches (breach_type);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_detected_at ON algotrade.rule_breaches (detected_at);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_limit_status ON algotrade.rule_breaches (risk_limit_id, status);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_order_id ON algotrade.rule_breaches (order_id);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_resolved_at ON algotrade.rule_breaches (resolved_at);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_severity ON algotrade.rule_breaches (severity);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_strategy_run_id ON algotrade.rule_breaches (strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_strategy_status ON algotrade.rule_breaches (status, strategy_id);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_tenant_id ON algotrade.rule_breaches (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_rule_breaches_tenant_id ON algotrade.rule_breaches (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_rule_breaches_deleted_at ON algotrade.rule_breaches (deleted_at);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_created_at ON algotrade.rule_breaches (created_at);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_deleted_at ON algotrade.rule_breaches (deleted_at);
CREATE INDEX IF NOT EXISTS idx_rule_breaches_updated_at ON algotrade.rule_breaches (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.rule_execution_traces (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  completed_at timestamptz,
  cpu_ms integer NOT NULL DEFAULT 0,
  rule_id varchar(120) NOT NULL,
  rule_version_id varchar(120) NOT NULL,
  decision varchar(30) NOT NULL DEFAULT 'no_action',
  error_code varchar(120),
  error_message varchar(1000),
  input jsonb NOT NULL DEFAULT '{}',
  memory_mb integer NOT NULL DEFAULT 0,
  mode varchar(30) NOT NULL,
  network_attempted boolean NOT NULL DEFAULT false,
  order_placement_attempted boolean NOT NULL DEFAULT false,
  output jsonb NOT NULL DEFAULT '{}',
  started_at timestamptz NOT NULL,
  strategy_id varchar(36),
  strategy_run_id varchar(36),
  trace jsonb NOT NULL DEFAULT '{}',
  CHECK (decision IN ('no_action', 'emit_intent', 'block', 'error')),
  CHECK (mode IN ('validate', 'test', 'paper', 'live')),
  CHECK (status IN ('passed', 'failed', 'timeout', 'blocked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_completed_at ON algotrade.rule_execution_traces (completed_at);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_rule_id ON algotrade.rule_execution_traces (rule_id);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_decision ON algotrade.rule_execution_traces (decision);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_error_code ON algotrade.rule_execution_traces (error_code);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_network_attempted ON algotrade.rule_execution_traces (network_attempted);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_order_placement_attempted ON algotrade.rule_execution_traces (order_placement_attempted);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_started_at ON algotrade.rule_execution_traces (started_at);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_status ON algotrade.rule_execution_traces (status);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_strategy_id ON algotrade.rule_execution_traces (strategy_id);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_strategy_run_id ON algotrade.rule_execution_traces (strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_tenant_id ON algotrade.rule_execution_traces (tenant_id);
CREATE INDEX IF NOT EXISTS idx_rule_traces_version_mode ON algotrade.rule_execution_traces (rule_version_id, mode);
CREATE INDEX IF NOT EXISTS idx_baseline_rule_execution_traces_tenant_id ON algotrade.rule_execution_traces (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_rule_execution_traces_deleted_at ON algotrade.rule_execution_traces (deleted_at);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_created_at ON algotrade.rule_execution_traces (created_at);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_deleted_at ON algotrade.rule_execution_traces (deleted_at);
CREATE INDEX IF NOT EXISTS idx_rule_execution_traces_updated_at ON algotrade.rule_execution_traces (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.strategies (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  description text,
  labels jsonb NOT NULL DEFAULT '{}',
  metadata jsonb NOT NULL DEFAULT '{}',
  name varchar(200) NOT NULL,
  status varchar(80) NOT NULL DEFAULT 'draft',
  strategy_kind varchar(80) NOT NULL,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  owner_user_id varchar(36) NOT NULL,
  CHECK (strategy_kind IN ('multi_leg')),
  CHECK (COALESCE(data #>> '{decision_model,model_type}', '') <> 'RANKED_PORTFOLIO'),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_strategies_tenant_id ON algotrade.strategies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_strategies_deleted_at ON algotrade.strategies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_strategies_created_at ON algotrade.strategies (created_at);
CREATE INDEX IF NOT EXISTS idx_strategies_deleted_at ON algotrade.strategies (deleted_at);
CREATE INDEX IF NOT EXISTS idx_strategies_tenant_id ON algotrade.strategies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_strategies_updated_at ON algotrade.strategies (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_strategy_automation_instance
    ON algotrade.strategies (tenant_id, (data ->> 'automation_instance_key'))
    WHERE deleted_at IS NULL AND data ->> 'automation_instance_key' IS NOT NULL;

CREATE TABLE IF NOT EXISTS algotrade.strategy_deployments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_strategy_deployments_tenant_id ON algotrade.strategy_deployments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_strategy_deployments_deleted_at ON algotrade.strategy_deployments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_strategy_deployments_created_at ON algotrade.strategy_deployments (created_at);
CREATE INDEX IF NOT EXISTS idx_strategy_deployments_deleted_at ON algotrade.strategy_deployments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_strategy_deployments_tenant_id ON algotrade.strategy_deployments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_strategy_deployments_updated_at ON algotrade.strategy_deployments (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_strategy_automation_version
    ON algotrade.strategy_deployments (tenant_id, (data ->> 'automation_id'), ((data ->> 'version')::integer))
    WHERE deleted_at IS NULL AND data ->> 'schema' = 'strategy_automation/v1';
CREATE UNIQUE INDEX IF NOT EXISTS uq_strategy_automation_semantics
    ON algotrade.strategy_deployments (tenant_id, (data ->> 'owner_user_id'), (data ->> 'semantic_hash'))
    WHERE deleted_at IS NULL AND data ->> 'schema' = 'strategy_automation/v1';
CREATE INDEX IF NOT EXISTS idx_strategy_automation_status
    ON algotrade.strategy_deployments (status, tenant_id, (data ->> 'owner_user_id'))
    WHERE deleted_at IS NULL AND data ->> 'schema' = 'strategy_automation/v1';

CREATE TABLE IF NOT EXISTS algotrade.strategy_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_strategy_runs_tenant_id ON algotrade.strategy_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_strategy_runs_deleted_at ON algotrade.strategy_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_strategy_runs_created_at ON algotrade.strategy_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_strategy_runs_deleted_at ON algotrade.strategy_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_strategy_runs_tenant_id ON algotrade.strategy_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_strategy_runs_updated_at ON algotrade.strategy_runs (updated_at);
CREATE INDEX IF NOT EXISTS idx_strategy_runs_tenant_strategy_activity
  ON algotrade.strategy_runs (tenant_id, (data ->> 'strategy_id'), updated_at DESC, id DESC)
  WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_strategy_runs_quote_discovery_active ON algotrade.strategy_runs (tenant_id, status, updated_at, id) WHERE deleted_at IS NULL
      AND status IN ('paper_running', 'live_paused', 'live_running', 'running');

CREATE TABLE IF NOT EXISTS algotrade.strategy_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  change_note text,
  config jsonb NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  schema varchar(80) NOT NULL,
  status varchar(80) NOT NULL DEFAULT 'draft',
  strategy_id varchar(36) NOT NULL,
  strategy_kind varchar(80) NOT NULL,
  validation_errors jsonb NOT NULL DEFAULT '{}',
  validation_status varchar(80) NOT NULL,
  version integer NOT NULL,
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  import_content_hash text,
  portable_manifest_hash text,
  portable_manifest_ref text,
  composite_feature_version_id uuid,
  CHECK (schema IN ('multi_leg_v1')),
  CHECK (strategy_kind IN ('multi_leg')),
  CHECK (validation_status IN ('pending', 'valid', 'invalid')),
  CHECK (import_content_hash IS NULL OR import_content_hash ~ '^[0-9a-f]{64}$'),
  CHECK (portable_manifest_hash IS NULL OR portable_manifest_hash ~ '^[0-9a-f]{64}$'),
  CHECK ((portable_manifest_ref IS NULL) = (portable_manifest_hash IS NULL)),
  CHECK (
        COALESCE(config #>> '{decision_model,model_type}', '') <> 'RANKED_PORTFOLIO'
        AND COALESCE(data #>> '{portable_bundle,schema}', '') NOT IN (
            'algotrade.strategy-bundle/v2',
            'algotrade.strategy-bundle/v3'
        )
    ),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_baseline_strategy_versions_tenant_id ON algotrade.strategy_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_strategy_versions_deleted_at ON algotrade.strategy_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_strategy_versions_created_at ON algotrade.strategy_versions (created_at);
CREATE INDEX IF NOT EXISTS idx_strategy_versions_deleted_at ON algotrade.strategy_versions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_strategy_versions_tenant_id ON algotrade.strategy_versions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_strategy_versions_updated_at ON algotrade.strategy_versions (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_strategy_versions_import_content_hash ON algotrade.strategy_versions (tenant_id, import_content_hash);

CREATE TABLE IF NOT EXISTS algotrade.trades (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  status varchar(80) NOT NULL DEFAULT 'draft',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  account_id varchar(36),
  broker_account_id varchar(36),
  broker_trade_id varchar(120),
  executed_at timestamptz NOT NULL,
  fees numeric(30,10) NOT NULL DEFAULT 0,
  instrument_id varchar(36) NOT NULL,
  liquidity varchar(20) NOT NULL DEFAULT 'unknown',
  notional numeric(30,10) NOT NULL,
  order_id varchar(36) NOT NULL,
  position_effect varchar(30) NOT NULL DEFAULT 'unknown',
  price numeric(30,10) NOT NULL,
  provider_payload_id varchar(160),
  quantity numeric(30,10) NOT NULL,
  settlement_status varchar(30) NOT NULL DEFAULT 'pending',
  side varchar(20) NOT NULL,
  strategy_id varchar(36) NOT NULL,
  strategy_leg_id varchar(36),
  strategy_run_id varchar(36) NOT NULL,
  CHECK (liquidity IN ('maker', 'taker', 'unknown')),
  CHECK (position_effect IN ('open', 'close', 'increase', 'decrease', 'unknown')),
  CHECK (settlement_status IN ('pending', 'settled', 'failed')),
  CHECK (side IN ('buy', 'sell')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trades_account_time ON algotrade.trades (account_id, executed_at);
CREATE INDEX IF NOT EXISTS idx_trades_broker_account_id ON algotrade.trades (broker_account_id);
CREATE INDEX IF NOT EXISTS idx_trades_broker_trade_id ON algotrade.trades (broker_trade_id);
CREATE INDEX IF NOT EXISTS idx_trades_instrument_time ON algotrade.trades (executed_at, instrument_id);
CREATE INDEX IF NOT EXISTS idx_trades_order_id ON algotrade.trades (order_id);
CREATE INDEX IF NOT EXISTS idx_trades_provider_payload_id ON algotrade.trades (provider_payload_id);
CREATE INDEX IF NOT EXISTS idx_trades_run_time ON algotrade.trades (executed_at, strategy_run_id);
CREATE INDEX IF NOT EXISTS idx_trades_settlement_status ON algotrade.trades (settlement_status);
CREATE INDEX IF NOT EXISTS idx_trades_side ON algotrade.trades (side);
CREATE INDEX IF NOT EXISTS idx_trades_strategy_id ON algotrade.trades (strategy_id);
CREATE INDEX IF NOT EXISTS idx_trades_strategy_leg_id ON algotrade.trades (strategy_leg_id);
CREATE INDEX IF NOT EXISTS idx_trades_tenant_id ON algotrade.trades (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_trades_tenant_id ON algotrade.trades (tenant_id);
CREATE INDEX IF NOT EXISTS idx_baseline_trades_deleted_at ON algotrade.trades (deleted_at);
CREATE INDEX IF NOT EXISTS idx_trades_created_at ON algotrade.trades (created_at);
CREATE INDEX IF NOT EXISTS idx_trades_deleted_at ON algotrade.trades (deleted_at);
CREATE INDEX IF NOT EXISTS idx_trades_updated_at ON algotrade.trades (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.investment_approvals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  actor_user_id varchar(36) NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  decided_at timestamptz NOT NULL,
  decision varchar(30) NOT NULL,
  disclosures_accepted boolean NOT NULL DEFAULT false,
  investment_proposal_id varchar(36) NOT NULL,
  proposal_hash varchar(128) NOT NULL,
  reason text,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (decision IN ('approved', 'rejected', 'changes_requested', 'revoked')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_actor_user_id ON algotrade.investment_approvals (actor_user_id);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_created_at ON algotrade.investment_approvals (created_at);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_decided_at ON algotrade.investment_approvals (decided_at);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_decision ON algotrade.investment_approvals (decision);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_deleted_at ON algotrade.investment_approvals (deleted_at);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_investment_proposal_id ON algotrade.investment_approvals (investment_proposal_id);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_proposal_hash ON algotrade.investment_approvals (proposal_hash);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_tenant ON algotrade.investment_approvals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_tenant_id ON algotrade.investment_approvals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_investment_approvals_updated_at ON algotrade.investment_approvals (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_investment_approvals_tenant_id ON algotrade.investment_approvals (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.investment_goals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  goal_type varchar(40) NOT NULL,
  initial_investment numeric(30,10) NOT NULL DEFAULT 0,
  investor_profile_id varchar(36) NOT NULL,
  name varchar(160) NOT NULL,
  portfolio_id varchar(36),
  priority integer NOT NULL DEFAULT 100,
  recurring_contribution numeric(30,10) NOT NULL DEFAULT 0,
  status varchar(30) NOT NULL DEFAULT 'active',
  target_amount numeric(30,10) NOT NULL,
  target_date timestamptz NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (goal_type IN ('wealth_creation', 'retirement', 'education', 'home', 'emergency_fund', 'income', 'custom')),
  CHECK (status IN ('draft', 'active', 'paused', 'achieved', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_investment_goals_created_at ON algotrade.investment_goals (created_at);
CREATE INDEX IF NOT EXISTS idx_investment_goals_deleted_at ON algotrade.investment_goals (deleted_at);
CREATE INDEX IF NOT EXISTS idx_investment_goals_goal_type ON algotrade.investment_goals (goal_type);
CREATE INDEX IF NOT EXISTS idx_investment_goals_investor_profile_id ON algotrade.investment_goals (investor_profile_id);
CREATE INDEX IF NOT EXISTS idx_investment_goals_portfolio_id ON algotrade.investment_goals (portfolio_id);
CREATE INDEX IF NOT EXISTS idx_investment_goals_priority ON algotrade.investment_goals (priority);
CREATE INDEX IF NOT EXISTS idx_investment_goals_status ON algotrade.investment_goals (status);
CREATE INDEX IF NOT EXISTS idx_investment_goals_target_date ON algotrade.investment_goals (target_date);
CREATE INDEX IF NOT EXISTS idx_investment_goals_tenant ON algotrade.investment_goals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_investment_goals_tenant_id ON algotrade.investment_goals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_investment_goals_updated_at ON algotrade.investment_goals (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_investment_goals_tenant_id ON algotrade.investment_goals (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.investment_proposals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  ai_audit_ref varchar(128),
  ai_model varchar(160),
  ai_provider varchar(80),
  data jsonb NOT NULL DEFAULT '{}',
  explanation text,
  investment_goal_id varchar(36) NOT NULL,
  investor_profile_id varchar(36) NOT NULL,
  portfolio_id varchar(36),
  proposal_hash varchar(128) NOT NULL,
  proposal_version integer NOT NULL DEFAULT 1,
  risk_assessment_id varchar(36) NOT NULL,
  status varchar(30) NOT NULL DEFAULT 'draft',
  valid_until timestamptz,
  deleted_at timestamptz,
  review_notes text,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('draft', 'review_required', 'simulated', 'approved', 'rejected', 'expired', 'superseded')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_ai_audit_ref ON algotrade.investment_proposals (ai_audit_ref);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_created_at ON algotrade.investment_proposals (created_at);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_deleted_at ON algotrade.investment_proposals (deleted_at);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_investment_goal_id ON algotrade.investment_proposals (investment_goal_id);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_investor_profile_id ON algotrade.investment_proposals (investor_profile_id);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_portfolio_id ON algotrade.investment_proposals (portfolio_id);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_proposal_hash ON algotrade.investment_proposals (proposal_hash);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_risk_assessment_id ON algotrade.investment_proposals (risk_assessment_id);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_status ON algotrade.investment_proposals (status);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_tenant ON algotrade.investment_proposals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_tenant_id ON algotrade.investment_proposals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_updated_at ON algotrade.investment_proposals (updated_at);
CREATE INDEX IF NOT EXISTS idx_investment_proposals_valid_until ON algotrade.investment_proposals (valid_until);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_investment_proposals_tenant_id ON algotrade.investment_proposals (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.investor_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id varchar(36),
  base_currency varchar(12) NOT NULL DEFAULT 'INR',
  consent_status varchar(30) NOT NULL DEFAULT 'pending',
  data jsonb NOT NULL DEFAULT '{}',
  investor_type varchar(30) NOT NULL DEFAULT 'individual',
  name varchar(160) NOT NULL,
  owner_user_id varchar(36) NOT NULL,
  profile_version integer NOT NULL DEFAULT 1,
  status varchar(30) NOT NULL DEFAULT 'draft',
  valid_until timestamptz,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (consent_status IN ('pending', 'accepted', 'withdrawn', 'expired')),
  CHECK (investor_type IN ('individual', 'joint', 'institutional')),
  CHECK (status IN ('draft', 'active', 'suspended', 'archived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_account_id ON algotrade.investor_profiles (account_id);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_consent_status ON algotrade.investor_profiles (consent_status);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_created_at ON algotrade.investor_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_deleted_at ON algotrade.investor_profiles (deleted_at);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_owner_user_id ON algotrade.investor_profiles (owner_user_id);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_status ON algotrade.investor_profiles (status);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_tenant ON algotrade.investor_profiles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_tenant_id ON algotrade.investor_profiles (tenant_id);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_updated_at ON algotrade.investor_profiles (updated_at);
CREATE INDEX IF NOT EXISTS idx_investor_profiles_valid_until ON algotrade.investor_profiles (valid_until);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_investor_profiles_tenant_id ON algotrade.investor_profiles (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.proposal_allocations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  action varchar(30) NOT NULL,
  asset_class varchar(30) NOT NULL,
  current_weight numeric(10,6) NOT NULL DEFAULT 0,
  data jsonb NOT NULL DEFAULT '{}',
  instrument_id varchar(36) NOT NULL,
  investment_proposal_id varchar(36) NOT NULL,
  rationale text,
  target_value numeric(30,10) NOT NULL DEFAULT 0,
  target_weight numeric(10,6) NOT NULL,
  deleted_at timestamptz,
  review_notes text,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (action IN ('buy', 'hold', 'reduce', 'sell')),
  CHECK (asset_class IN ('equity', 'etf', 'cash')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_proposal_allocations_asset_class ON algotrade.proposal_allocations (asset_class);
CREATE INDEX IF NOT EXISTS idx_proposal_allocations_created_at ON algotrade.proposal_allocations (created_at);
CREATE INDEX IF NOT EXISTS idx_proposal_allocations_deleted_at ON algotrade.proposal_allocations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_proposal_allocations_instrument_id ON algotrade.proposal_allocations (instrument_id);
CREATE INDEX IF NOT EXISTS idx_proposal_allocations_investment_proposal_id ON algotrade.proposal_allocations (investment_proposal_id);
CREATE INDEX IF NOT EXISTS idx_proposal_allocations_tenant ON algotrade.proposal_allocations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_proposal_allocations_tenant_id ON algotrade.proposal_allocations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_proposal_allocations_updated_at ON algotrade.proposal_allocations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_proposal_allocations_tenant_id ON algotrade.proposal_allocations (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.proposal_simulations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  completed_at timestamptz,
  data jsonb NOT NULL DEFAULT '{}',
  investment_proposal_id varchar(36) NOT NULL,
  metrics jsonb NOT NULL DEFAULT '{}',
  period_end timestamptz NOT NULL,
  period_start timestamptz NOT NULL,
  reproducibility_hash varchar(128) NOT NULL,
  status varchar(30) NOT NULL DEFAULT 'pending',
  deleted_at timestamptz,
  label varchar(160),
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_completed_at ON algotrade.proposal_simulations (completed_at);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_created_at ON algotrade.proposal_simulations (created_at);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_deleted_at ON algotrade.proposal_simulations (deleted_at);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_investment_proposal_id ON algotrade.proposal_simulations (investment_proposal_id);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_period_end ON algotrade.proposal_simulations (period_end);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_period_start ON algotrade.proposal_simulations (period_start);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_reproducibility_hash ON algotrade.proposal_simulations (reproducibility_hash);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_status ON algotrade.proposal_simulations (status);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_tenant ON algotrade.proposal_simulations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_tenant_id ON algotrade.proposal_simulations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_proposal_simulations_updated_at ON algotrade.proposal_simulations (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_proposal_simulations_tenant_id ON algotrade.proposal_simulations (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.research_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_hash varchar(128) NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  effective_at timestamptz,
  facts jsonb NOT NULL DEFAULT '{}',
  fresh_until timestamptz,
  instrument_id varchar(36) NOT NULL,
  observed_at timestamptz NOT NULL,
  provider varchar(80) NOT NULL,
  source_ref varchar(500) NOT NULL,
  status varchar(30) NOT NULL DEFAULT 'active',
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('active', 'stale', 'superseded', 'invalid')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_content_hash ON algotrade.research_snapshots (content_hash);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_created_at ON algotrade.research_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_deleted_at ON algotrade.research_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_effective_at ON algotrade.research_snapshots (effective_at);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_fresh_until ON algotrade.research_snapshots (fresh_until);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_instrument_id ON algotrade.research_snapshots (instrument_id);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_observed_at ON algotrade.research_snapshots (observed_at);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_provider ON algotrade.research_snapshots (provider);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_status ON algotrade.research_snapshots (status);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_tenant ON algotrade.research_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_tenant_id ON algotrade.research_snapshots (tenant_id);
CREATE INDEX IF NOT EXISTS idx_research_snapshots_updated_at ON algotrade.research_snapshots (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_research_snapshots_tenant_id ON algotrade.research_snapshots (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.risk_assessments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  assessed_at timestamptz,
  data jsonb NOT NULL DEFAULT '{}',
  expires_at timestamptz,
  investor_profile_id varchar(36) NOT NULL,
  questionnaire jsonb NOT NULL DEFAULT '{}',
  risk_capacity varchar(20) NOT NULL,
  risk_score numeric(10,4) NOT NULL,
  risk_tolerance varchar(30) NOT NULL,
  status varchar(30) NOT NULL DEFAULT 'draft',
  version integer NOT NULL DEFAULT 1,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (risk_capacity IN ('low', 'medium', 'high')),
  CHECK (risk_tolerance IN ('conservative', 'moderately_conservative', 'moderate', 'moderately_aggressive', 'aggressive')),
  CHECK (status IN ('draft', 'completed', 'expired', 'superseded')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_assessed_at ON algotrade.risk_assessments (assessed_at);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_created_at ON algotrade.risk_assessments (created_at);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_deleted_at ON algotrade.risk_assessments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_expires_at ON algotrade.risk_assessments (expires_at);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_investor_profile_id ON algotrade.risk_assessments (investor_profile_id);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_risk_tolerance ON algotrade.risk_assessments (risk_tolerance);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_status ON algotrade.risk_assessments (status);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_tenant ON algotrade.risk_assessments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_tenant_id ON algotrade.risk_assessments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_risk_assessments_updated_at ON algotrade.risk_assessments (updated_at);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_risk_assessments_tenant_id ON algotrade.risk_assessments (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.broker_canary_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  broker_account_id uuid NOT NULL,
  broker varchar(32) NOT NULL,
  state varchar(32) NOT NULL,
  scenario varchar(24) NOT NULL DEFAULT 'cancel_only',
  instrument_id uuid NOT NULL,
  broker_instrument_id varchar(200) NOT NULL,
  quantity numeric(30,10) NOT NULL,
  price numeric(30,10) NOT NULL,
  max_notional numeric(30,10) NOT NULL,
  baseline_quantity numeric(30,10) NOT NULL DEFAULT 0,
  broker_order_id varchar(200) NOT NULL DEFAULT '',
  cleanup_order_id varchar(200) NOT NULL DEFAULT '',
  filled_quantity numeric(30,10) NOT NULL DEFAULT 0,
  residual_quantity numeric(30,10) NOT NULL DEFAULT 0,
  failure text NOT NULL DEFAULT '',
  confirmation_hash char(64) NOT NULL,
  confirmation_expires_at timestamptz NOT NULL,
  idempotency_key varchar(200) NOT NULL DEFAULT '',
  recovery_attempts integer NOT NULL DEFAULT 0,
  last_reconciled_at timestamptz,
  recovery_lease_until timestamptz,
  placement_evidence jsonb NOT NULL DEFAULT '{}'::jsonb,
  cleanup_evidence jsonb NOT NULL DEFAULT '{}'::jsonb,
  CHECK (state IN ('prepared','executing','submission_unknown','placed','cleanup_pending','cleanup_required','failed','succeeded')),
  CHECK (scenario IN ('cancel_only','round_trip')),
  CHECK (substring(id::text from 15 for 1) = '7'),
  CHECK (quantity > 0 AND price > 0 AND max_notional > 0),
  CHECK (scenario IN ('cancel_only', 'deep_cancel_only', 'round_trip')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_broker_canary_runs_tenant_idempotency ON algotrade.broker_canary_runs (tenant_id, idempotency_key) WHERE idempotency_key <> '';
CREATE UNIQUE INDEX IF NOT EXISTS uniq_broker_canary_runs_one_active_account ON algotrade.broker_canary_runs (tenant_id, broker_account_id) WHERE state IN ('prepared','executing','placed','cleanup_pending','cleanup_required');
CREATE INDEX IF NOT EXISTS idx_broker_canary_runs_account_created ON algotrade.broker_canary_runs (tenant_id, broker_account_id, created_at);
CREATE INDEX IF NOT EXISTS idx_broker_canary_runs_broker_account_id ON algotrade.broker_canary_runs (broker_account_id);
CREATE INDEX IF NOT EXISTS idx_broker_canary_runs_instrument_id ON algotrade.broker_canary_runs (instrument_id);
CREATE INDEX IF NOT EXISTS idx_broker_canary_runs_created_at ON algotrade.broker_canary_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_broker_canary_runs_updated_at ON algotrade.broker_canary_runs (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.trade_market_data_dataset_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calendar_version_ref text NOT NULL,
  checksum text NOT NULL,
  dataset_key text NOT NULL,
  manifest_document_ref text NOT NULL,
  range_from timestamptz NOT NULL,
  range_to timestamptz NOT NULL,
  revision integer NOT NULL,
  sealed_at timestamptz NOT NULL,
  source_versions jsonb NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  assurance_level varchar(16) NOT NULL DEFAULT 'research',
  CHECK (checksum ~ '^[0-9a-f]{64}$'),
  CHECK (range_to >= range_from),
  CHECK (revision > 0),
  CHECK (assurance_level IN ('research','certified')),
  CHECK (assurance_level IN ('research', 'certified')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_market_data_dataset_snapshots_tenant ON algotrade.trade_market_data_dataset_snapshots (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_dataset_revision ON algotrade.trade_market_data_dataset_snapshots (tenant_id, dataset_key, revision) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_market_data_dataset_snapshots_id_tenant ON algotrade.trade_market_data_dataset_snapshots (id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.trade_market_data_snapshot_parts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  available_through timestamptz NOT NULL,
  checksum text NOT NULL,
  document_ref text NOT NULL,
  part_key text NOT NULL,
  row_count bigint NOT NULL,
  snapshot_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (checksum ~ '^[0-9a-f]{64}$'),
  CHECK (row_count >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_market_data_snapshot_parts_tenant ON algotrade.trade_market_data_snapshot_parts (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_dataset_part ON algotrade.trade_market_data_snapshot_parts (tenant_id, snapshot_id, part_key) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_market_data_snapshot_parts_id_tenant ON algotrade.trade_market_data_snapshot_parts (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_trade_market_data_snapshot_parts_snapshot_id_tenant_id ON algotrade.trade_market_data_snapshot_parts (snapshot_id, tenant_id);

CREATE TABLE IF NOT EXISTS algotrade.trade_market_data_import_rows (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  snapshot_id uuid NOT NULL,
  logical_key varchar(320) NOT NULL,
  session_date date NOT NULL,
  symbol varchar(160) NOT NULL,
  isin varchar(32) NOT NULL,
  payload jsonb NOT NULL,
  source_checksum varchar(64) NOT NULL,
  evidence_tier varchar(32) NOT NULL DEFAULT 'research',
  created_by text,
  updated_by text,
  deleted_at timestamptz,
  CHECK (source_checksum ~ '^[0-9a-f]{64}$'),
  CHECK (evidence_tier IN ('research', 'certified')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_market_data_import_rows_key ON algotrade.trade_market_data_import_rows (tenant_id, snapshot_id, logical_key);
CREATE INDEX IF NOT EXISTS idx_trade_market_data_import_rows_session ON algotrade.trade_market_data_import_rows (tenant_id, session_date, evidence_tier);
CREATE INDEX IF NOT EXISTS idx_trade_market_data_import_rows_snapshot_fk ON algotrade.trade_market_data_import_rows (snapshot_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_trade_market_data_import_rows_deleted_at ON algotrade.trade_market_data_import_rows (deleted_at);
CREATE INDEX IF NOT EXISTS idx_trade_market_data_import_rows_created_at ON algotrade.trade_market_data_import_rows (created_at);
CREATE INDEX IF NOT EXISTS idx_trade_market_data_import_rows_updated_at ON algotrade.trade_market_data_import_rows (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.market_feature_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  composite_version_id uuid NOT NULL,
  dataset_snapshot_id uuid NOT NULL,
  decision_at timestamptz NOT NULL,
  feature_hash text NOT NULL,
  feature_values_document_ref text NOT NULL,
  instrument_id uuid NOT NULL,
  publication_fence integer NOT NULL,
  publication_generation integer NOT NULL,
  publication_scope_hash text NOT NULL,
  snapshot_key text NOT NULL,
  source_watermarks jsonb NOT NULL,
  strategy_run_id uuid,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  assurance_level varchar(16) NOT NULL DEFAULT 'research',
  CHECK (publication_fence > 0),
  CHECK (publication_generation > 0),
  CHECK (feature_hash ~ '^[0-9a-f]{64}$'),
  CHECK (publication_scope_hash ~ '^[0-9a-f]{64}$'),
  CHECK (assurance_level IN ('research','certified')),
  CHECK (assurance_level IN ('research', 'certified')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_market_feature_snapshots_tenant ON algotrade.market_feature_snapshots (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_market_feature_snapshots_id_tenant ON algotrade.market_feature_snapshots (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_market_feature_snapshots ON algotrade.market_feature_snapshots (tenant_id, snapshot_key);

CREATE TABLE IF NOT EXISTS algotrade.trade_feature_calculation_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calculation_key text NOT NULL,
  dataset_snapshot_id uuid NOT NULL,
  engine_version text NOT NULL,
  feature_version_id uuid NOT NULL,
  input_manifest_hash text NOT NULL,
  input_manifest_ref text NOT NULL,
  parameters_hash text NOT NULL,
  result_hash text,
  status varchar(24) NOT NULL DEFAULT 'running',
  universe_version_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  blocking_reasons jsonb NOT NULL DEFAULT '{}',
  complete_count integer NOT NULL,
  completed_at timestamptz,
  coverage numeric(14,12) NOT NULL,
  decision_at timestamptz NOT NULL,
  eligible_denominator integer NOT NULL,
  publication_fence integer NOT NULL,
  publication_generation integer NOT NULL,
  assurance_level varchar(16) NOT NULL DEFAULT 'research',
  expected_resolved_hash text NOT NULL,
  strategy_version_id uuid NOT NULL,
  input_available_at timestamptz NOT NULL,
  input_deadline_at timestamptz NOT NULL,
  CHECK (status IN ('running', 'succeeded', 'failed', 'blocked')),
  CHECK (input_manifest_hash ~ '^[0-9a-f]{64}$'),
  CHECK (parameters_hash ~ '^[0-9a-f]{64}$'),
  CHECK (result_hash IS NULL OR result_hash ~ '^[0-9a-f]{64}$'),
  CHECK (complete_count >= 0 AND complete_count <= eligible_denominator),
  CHECK (coverage >= 0 AND coverage <= 1),
  CHECK (eligible_denominator >= 0),
  CHECK (publication_fence > 0 AND publication_fence = publication_generation),
  CHECK (publication_generation > 0),
  CHECK (assurance_level IN ('research', 'certified')),
  CHECK (assurance_level IN ('research','certified')),
  CHECK (expected_resolved_hash ~ '^[0-9a-f]{64}$'),
  CHECK (input_available_at >= decision_at AND input_available_at <= input_deadline_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_feature_calculation_runs_tenant ON algotrade.trade_feature_calculation_runs (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_feature_calculation_runs_id_tenant ON algotrade.trade_feature_calculation_runs (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_feature_calculation_runs ON algotrade.trade_feature_calculation_runs (tenant_id, calculation_key);
CREATE INDEX IF NOT EXISTS idx_trade_feature_calculation_runs_strategy_decision ON algotrade.trade_feature_calculation_runs (strategy_version_id, decision_at);

CREATE TABLE IF NOT EXISTS algotrade.trade_feature_observations (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  available_at timestamptz NOT NULL,
  calculation_run_id uuid NOT NULL,
  instrument_id uuid NOT NULL,
  observation_at timestamptz NOT NULL,
  quality_status varchar(24) NOT NULL,
  source_revision text NOT NULL,
  value numeric(38,18),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  delivery_pct numeric(38,18),
  mwpl_pct numeric(38,18),
  pcr_x100 numeric(38,18),
  CHECK (available_at >= observation_at),
  CHECK (quality_status IN ('valid', 'missing', 'blocked', 'invalid')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_feature_observations_tenant ON algotrade.trade_feature_observations (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_feature_observations_id_tenant ON algotrade.trade_feature_observations (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_feature_observations ON algotrade.trade_feature_observations (tenant_id, calculation_run_id, instrument_id, observation_at);

CREATE TABLE IF NOT EXISTS algotrade.trade_feature_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  availability_policy text NOT NULL,
  checksum text NOT NULL,
  dependencies jsonb NOT NULL,
  expression_spec jsonb NOT NULL,
  feature_key text NOT NULL,
  lookback_sessions integer NOT NULL,
  missing_value_policy text NOT NULL,
  output_schema_ref text NOT NULL,
  version integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (checksum ~ '^[0-9a-f]{64}$'),
  CHECK (lookback_sessions >= 0),
  CHECK (version > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_feature_versions_tenant ON algotrade.trade_feature_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_feature_versions_id_tenant ON algotrade.trade_feature_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_feature_versions ON algotrade.trade_feature_versions (tenant_id, feature_key, version);

CREATE TABLE IF NOT EXISTS algotrade.trade_instrument_universes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  "key" text NOT NULL,
  name text NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_instrument_universes_tenant ON algotrade.trade_instrument_universes (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_instrument_universes_id_tenant ON algotrade.trade_instrument_universes (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_instrument_universes_key ON algotrade.trade_instrument_universes (tenant_id, "key");

CREATE TABLE IF NOT EXISTS algotrade.trade_instrument_universe_members (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  available_at timestamptz NOT NULL,
  dataset_snapshot_id uuid NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  instrument_id uuid NOT NULL,
  reason jsonb NOT NULL,
  universe_version_id uuid NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_instrument_universe_members_tenant ON algotrade.trade_instrument_universe_members (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_instrument_universe_members_id_tenant ON algotrade.trade_instrument_universe_members (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_instrument_universe_members ON algotrade.trade_instrument_universe_members (tenant_id, universe_version_id, instrument_id, effective_from, dataset_snapshot_id);

CREATE TABLE IF NOT EXISTS algotrade.trade_instrument_universe_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  available_at timestamptz NOT NULL,
  content_hash text NOT NULL,
  selection_spec jsonb NOT NULL,
  universe_id uuid NOT NULL,
  version integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (version > 0),
  CHECK (content_hash ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_instrument_universe_versions_tenant ON algotrade.trade_instrument_universe_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_instrument_universe_versions_id_tenant ON algotrade.trade_instrument_universe_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_instrument_universe_versions ON algotrade.trade_instrument_universe_versions (tenant_id, universe_id, version);

CREATE TABLE IF NOT EXISTS algotrade.exchange_calendars (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calendar_code text NOT NULL,
  exchange_id uuid NOT NULL,
  source_checksum text NOT NULL,
  source_ref text NOT NULL,
  timezone_ref text NOT NULL,
  valid_from date NOT NULL,
  valid_to date NOT NULL,
  version integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (source_checksum ~ '^[0-9a-f]{64}$'),
  CHECK (valid_to >= valid_from),
  CHECK (version > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_exchange_calendars_tenant ON algotrade.exchange_calendars (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_exchange_calendars_id_tenant ON algotrade.exchange_calendars (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_exchange_calendars ON algotrade.exchange_calendars (tenant_id, exchange_id, calendar_code, version);

CREATE TABLE IF NOT EXISTS algotrade.exchange_sessions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  calendar_id uuid NOT NULL,
  closes_at timestamptz NOT NULL,
  entry_cutoff_at timestamptz NOT NULL,
  opens_at timestamptz NOT NULL,
  session_date date NOT NULL,
  session_type text NOT NULL,
  settlement_cutoff_at timestamptz,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (closes_at >= opens_at AND entry_cutoff_at >= opens_at AND entry_cutoff_at <= closes_at),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_exchange_sessions_tenant ON algotrade.exchange_sessions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_exchange_sessions_id_tenant ON algotrade.exchange_sessions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_exchange_sessions ON algotrade.exchange_sessions (tenant_id, calendar_id, session_date, session_type);

CREATE TABLE IF NOT EXISTS algotrade.exchange_session_exceptions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  announced_at timestamptz NOT NULL,
  calendar_id uuid NOT NULL,
  exception_type text NOT NULL,
  replacement_session_id uuid,
  session_date date NOT NULL,
  source_ref text NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_exchange_session_exceptions_tenant ON algotrade.exchange_session_exceptions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_exchange_session_exceptions_id_tenant ON algotrade.exchange_session_exceptions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_exchange_session_exceptions ON algotrade.exchange_session_exceptions (tenant_id, calendar_id, session_date, exception_type, source_ref);

CREATE TABLE IF NOT EXISTS algotrade.trade_model_bindings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  binding_key text NOT NULL,
  input_schema_ref text NOT NULL,
  model_ref text NOT NULL,
  model_version_ref text NOT NULL,
  output_schema_ref text NOT NULL,
  policy_ref text NOT NULL,
  prompt_version_ref text,
  version integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (version > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_model_bindings_tenant ON algotrade.trade_model_bindings (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_model_bindings_id_tenant ON algotrade.trade_model_bindings (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_model_bindings ON algotrade.trade_model_bindings (tenant_id, binding_key, version);

CREATE TABLE IF NOT EXISTS algotrade.trade_model_feature_contracts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  availability_policy text NOT NULL,
  feature_version_id uuid,
  indicator_ref text,
  input_key text NOT NULL,
  lookback integer NOT NULL,
  model_binding_id uuid NOT NULL,
  null_policy text NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (lookback >= 0),
  CHECK ((feature_version_id IS NULL) <> (indicator_ref IS NULL)),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trade_model_feature_contracts_tenant ON algotrade.trade_model_feature_contracts (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_trade_model_feature_contracts_id_tenant ON algotrade.trade_model_feature_contracts (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_model_feature_contracts ON algotrade.trade_model_feature_contracts (tenant_id, model_binding_id, input_key);

CREATE TABLE IF NOT EXISTS algotrade.instrument_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  available_at timestamptz NOT NULL,
  content_hash text NOT NULL,
  contract jsonb NOT NULL,
  dataset_snapshot_id uuid NOT NULL,
  effective_from timestamptz NOT NULL,
  effective_to timestamptz,
  instrument_id uuid NOT NULL,
  source_ref text NOT NULL,
  version integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (version > 0),
  CHECK (content_hash ~ '^[0-9a-f]{64}$'),
  CHECK (effective_to IS NULL OR effective_to > effective_from),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_instrument_versions_tenant ON algotrade.instrument_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_instrument_versions_id_tenant ON algotrade.instrument_versions (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_instrument_versions ON algotrade.instrument_versions (tenant_id, instrument_id, version);

CREATE TABLE IF NOT EXISTS algotrade.fo_symbol_board (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  session_date date NOT NULL,
  symbol varchar(160) NOT NULL,
  expiry date,
  calls jsonb NOT NULL DEFAULT '[]',
  puts jsonb NOT NULL DEFAULT '[]',
  source_checksum varchar(64) NOT NULL,
  provider varchar(80) NOT NULL DEFAULT 'NSE',
  deleted_at timestamptz,
  source varchar(40) NOT NULL DEFAULT 'NSE',
  CHECK (source_checksum ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_fo_symbol_board_session ON algotrade.fo_symbol_board (tenant_id, session_date, symbol, expiry, provider) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_fo_symbol_board_deleted_at ON algotrade.fo_symbol_board (deleted_at);
CREATE INDEX IF NOT EXISTS idx_fo_symbol_board_created_at ON algotrade.fo_symbol_board (created_at);
CREATE INDEX IF NOT EXISTS idx_fo_symbol_board_updated_at ON algotrade.fo_symbol_board (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.gate_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  session_date date NOT NULL,
  symbol varchar(160) NOT NULL,
  mwpl_pct numeric,
  delivery_pct numeric,
  pcrx100 numeric,
  banned boolean NOT NULL DEFAULT FALSE,
  source_checksum varchar(64) NOT NULL,
  provider varchar(80) NOT NULL DEFAULT 'NSE',
  deleted_at timestamptz,
  source varchar(40) NOT NULL DEFAULT 'NSE',
  CHECK (source_checksum ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_gate_snapshots_session ON algotrade.gate_snapshots (tenant_id, session_date, symbol, provider) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_gate_snapshots_deleted_at ON algotrade.gate_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_gate_snapshots_created_at ON algotrade.gate_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_gate_snapshots_updated_at ON algotrade.gate_snapshots (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.index_closes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  session_date date NOT NULL,
  index_name varchar(80) NOT NULL,
  close numeric NOT NULL,
  source_checksum varchar(64) NOT NULL,
  provider varchar(80) NOT NULL DEFAULT 'NSE',
  deleted_at timestamptz,
  source varchar(40) NOT NULL DEFAULT 'NSE',
  CHECK (source_checksum ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_index_closes_session ON algotrade.index_closes (tenant_id, session_date, index_name, provider) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_index_closes_deleted_at ON algotrade.index_closes (deleted_at);
CREATE INDEX IF NOT EXISTS idx_index_closes_created_at ON algotrade.index_closes (created_at);
CREATE INDEX IF NOT EXISTS idx_index_closes_updated_at ON algotrade.index_closes (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.index_constituents (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(80) NOT NULL,
  revision_sha varchar(64) NOT NULL,
  symbols jsonb NOT NULL DEFAULT '[]',
  source_url text NOT NULL DEFAULT '',
  received_at timestamptz,
  deleted_at timestamptz,
  CHECK (revision_sha ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_index_constituents_revision ON algotrade.index_constituents (tenant_id, name, revision_sha) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_index_constituents_deleted_at ON algotrade.index_constituents (deleted_at);
CREATE INDEX IF NOT EXISTS idx_index_constituents_created_at ON algotrade.index_constituents (created_at);
CREATE INDEX IF NOT EXISTS idx_index_constituents_updated_at ON algotrade.index_constituents (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.trial_score_cache (
  id uuid PRIMARY KEY,
  "key" varchar(128),
  total integer NOT NULL DEFAULT 0,
  rows jsonb NOT NULL DEFAULT '[]',
  CONSTRAINT uq_algotrade_trial_score_cache_legacy_key UNIQUE ("key"),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trial_score_cache_created_at ON algotrade.trial_score_cache (created_at);
CREATE INDEX IF NOT EXISTS idx_trial_score_cache_updated_at ON algotrade.trial_score_cache (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.trial_windows (
  id uuid PRIMARY KEY,
  window_id varchar(16),
  completed_at timestamptz NOT NULL DEFAULT NOW(),
  result jsonb NOT NULL DEFAULT '{}',
  CONSTRAINT uq_algotrade_trial_windows_legacy_key UNIQUE (window_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trial_windows_completed_at ON algotrade.trial_windows (completed_at);

CREATE TABLE IF NOT EXISTS algotrade.trial_job_records (
  id uuid PRIMARY KEY,
  job_id varchar(64),
  completed_at timestamptz,
  status varchar(16) NOT NULL DEFAULT 'queued',
  requested_by varchar(256) NOT NULL DEFAULT '',
  request jsonb NOT NULL DEFAULT '{}',
  pins jsonb NOT NULL DEFAULT '{}',
  result jsonb,
  error text NOT NULL DEFAULT '',
  kind varchar(16) NOT NULL DEFAULT 'portfolio',
  CONSTRAINT uq_algotrade_trial_job_records_legacy_key UNIQUE (job_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_trial_job_records_created_at ON algotrade.trial_job_records (created_at);
CREATE INDEX IF NOT EXISTS idx_trial_job_records_kind ON algotrade.trial_job_records (kind, created_at);

CREATE TABLE IF NOT EXISTS algotrade.backtest_templates (
  id uuid PRIMARY KEY,
  name varchar(128) NOT NULL,
  version integer NOT NULL CHECK (version >= 1),
  sha256 char(64) NOT NULL,
  content text NOT NULL,
  created_by varchar(256) NOT NULL DEFAULT '',
  CONSTRAINT uq_algotrade_backtest_templates_legacy_key UNIQUE (name, version),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_backtest_templates_name ON algotrade.backtest_templates (name, version);
CREATE INDEX IF NOT EXISTS idx_backtest_templates_created_at ON algotrade.backtest_templates (created_at);

CREATE TABLE IF NOT EXISTS algotrade.portfolio_versions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  change_note text,
  config jsonb NOT NULL,
  portfolio_id uuid NOT NULL,
  status varchar(30) NOT NULL DEFAULT 'draft',
  version integer NOT NULL,
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (version > 0),
  CHECK (status IN ('draft', 'active', 'archived')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_portfolio_versions_portfolio_version ON algotrade.portfolio_versions (portfolio_id, status);
CREATE INDEX IF NOT EXISTS idx_portfolio_versions_tenant_id ON algotrade.portfolio_versions (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_portfolio_versions_portfolio_version ON algotrade.portfolio_versions (portfolio_id, version) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS algotrade.portfolio_reshuffle_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  portfolio_id uuid NOT NULL,
  version integer NOT NULL CHECK (version >= 1),
  session_date date NOT NULL,
  status varchar(30) NOT NULL DEFAULT 'claimed',
  decided_at timestamptz,
  inputs_hash char(64) NOT NULL DEFAULT '',
  summary jsonb NOT NULL DEFAULT '{}',
  error text NOT NULL DEFAULT '',
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  deleted_at timestamptz,
  CHECK (status IN ('claimed', 'done', 'failed', 'skipped')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_portfolio_reshuffle_runs_portfolio_session ON algotrade.portfolio_reshuffle_runs (portfolio_id, session_date) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_portfolio_reshuffle_runs_portfolio_session ON algotrade.portfolio_reshuffle_runs (portfolio_id, session_date);
CREATE INDEX IF NOT EXISTS idx_portfolio_reshuffle_runs_tenant_id ON algotrade.portfolio_reshuffle_runs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_reshuffle_runs_deleted_at ON algotrade.portfolio_reshuffle_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_reshuffle_runs_created_at ON algotrade.portfolio_reshuffle_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_reshuffle_runs_updated_at ON algotrade.portfolio_reshuffle_runs (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.kite_fill_runs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  fill_id varchar(128) NOT NULL,
  session varchar(10) NOT NULL,
  state varchar(16) NOT NULL DEFAULT 'running',
  result jsonb,
  error text NOT NULL DEFAULT '',
  started_at timestamptz NOT NULL DEFAULT NOW(),
  completed_at timestamptz,
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_kite_fill_runs_fill ON algotrade.kite_fill_runs (tenant_id, fill_id);
CREATE INDEX IF NOT EXISTS idx_kite_fill_runs_session ON algotrade.kite_fill_runs (tenant_id, session);
CREATE INDEX IF NOT EXISTS idx_kite_fill_runs_deleted_at ON algotrade.kite_fill_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_kite_fill_runs_created_at ON algotrade.kite_fill_runs (created_at);
CREATE INDEX IF NOT EXISTS idx_kite_fill_runs_updated_at ON algotrade.kite_fill_runs (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.universe_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(80) NOT NULL,
  effective_date date NOT NULL,
  symbols jsonb NOT NULL DEFAULT '[]',
  revision_sha varchar(64) NOT NULL,
  rules_version varchar(40) NOT NULL DEFAULT '',
  source_exchange_sha varchar(64) NOT NULL DEFAULT '',
  source_stats_sha varchar(64) NOT NULL DEFAULT '',
  member_count integer NOT NULL DEFAULT 0,
  deleted_at timestamptz,
  CHECK (revision_sha ~ '^[0-9a-f]{64}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_universe_snapshots_effective ON algotrade.universe_snapshots (tenant_id, name, effective_date) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_universe_snapshots_deleted_at ON algotrade.universe_snapshots (deleted_at);
CREATE INDEX IF NOT EXISTS idx_universe_snapshots_created_at ON algotrade.universe_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_universe_snapshots_updated_at ON algotrade.universe_snapshots (updated_at);

CREATE TABLE IF NOT EXISTS algotrade.broker_credential_secrets (
  id uuid PRIMARY KEY,
  secret_ref text,
  tenant_id uuid NOT NULL,
  broker_account_id uuid NOT NULL,
  envelope text NOT NULL,
  deleted_at timestamptz,
  CONSTRAINT uq_algotrade_broker_credential_secrets_legacy_key UNIQUE (secret_ref),
  CHECK (secret_ref LIKE 'db://broker-credentials/%'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_broker_credential_secrets_account ON algotrade.broker_credential_secrets (tenant_id, broker_account_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_broker_credential_secrets_deleted_at ON algotrade.broker_credential_secrets (deleted_at);
CREATE INDEX IF NOT EXISTS idx_broker_credential_secrets_created_at ON algotrade.broker_credential_secrets (created_at);
CREATE INDEX IF NOT EXISTS idx_broker_credential_secrets_updated_at ON algotrade.broker_credential_secrets (updated_at);
