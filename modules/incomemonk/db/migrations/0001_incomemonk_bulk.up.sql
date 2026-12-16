-- Pilot OSS DDL for incomemonk: moved 1:1 from legacy shape.
-- FKs dropped to logical UUIDs; checks/defaults/partials carried.
-- Tenant/partner scoping is EE-tier only (overlay), never here.
CREATE SCHEMA IF NOT EXISTS incomemonk;

CREATE TABLE IF NOT EXISTS incomemonk.budgets (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  period varchar(20) NOT NULL DEFAULT 'monthly',
  start_date varchar(20) NOT NULL,
  end_date varchar(20),
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  total_limit_cents bigint NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_budgets_created_at ON incomemonk.budgets (created_at);
CREATE INDEX IF NOT EXISTS idx_budgets_updated_at ON incomemonk.budgets (updated_at);
CREATE INDEX IF NOT EXISTS idx_budgets_end_date ON incomemonk.budgets (end_date);
CREATE INDEX IF NOT EXISTS idx_budgets_period ON incomemonk.budgets (period);
CREATE INDEX IF NOT EXISTS idx_budgets_start_date ON incomemonk.budgets (start_date);
CREATE INDEX IF NOT EXISTS idx_budgets_status ON incomemonk.budgets (status);
CREATE INDEX IF NOT EXISTS idx_budgets_tenant_id ON incomemonk.budgets (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.budget_items (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  budget_id varchar(36) NOT NULL,
  category_id varchar(36) NOT NULL,
  limit_cents bigint NOT NULL DEFAULT 0,
  alert_threshold bigint NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_budget_items_created_at ON incomemonk.budget_items (created_at);
CREATE INDEX IF NOT EXISTS idx_budget_items_updated_at ON incomemonk.budget_items (updated_at);
CREATE INDEX IF NOT EXISTS idx_budget_items_budget_id ON incomemonk.budget_items (budget_id);
CREATE INDEX IF NOT EXISTS idx_budget_items_category_id ON incomemonk.budget_items (category_id);
CREATE INDEX IF NOT EXISTS idx_budget_items_status ON incomemonk.budget_items (status);
CREATE INDEX IF NOT EXISTS idx_budget_items_tenant_id ON incomemonk.budget_items (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.credit_cards (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  issuer varchar(200),
  last4 varchar(4),
  network varchar(40),
  credit_limit_cents bigint NOT NULL DEFAULT 0,
  available_cents bigint NOT NULL DEFAULT 0,
  statement_day integer NOT NULL DEFAULT 1,
  due_day integer NOT NULL DEFAULT 1,
  apr_percent numeric(6,3),
  autopay_account_id varchar(36),
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_credit_cards_created_at ON incomemonk.credit_cards (created_at);
CREATE INDEX IF NOT EXISTS idx_credit_cards_updated_at ON incomemonk.credit_cards (updated_at);
CREATE INDEX IF NOT EXISTS idx_credit_cards_autopay_account_id ON incomemonk.credit_cards (autopay_account_id);
CREATE INDEX IF NOT EXISTS idx_credit_cards_issuer ON incomemonk.credit_cards (issuer);
CREATE INDEX IF NOT EXISTS idx_credit_cards_last4 ON incomemonk.credit_cards (last4);
CREATE INDEX IF NOT EXISTS idx_credit_cards_network ON incomemonk.credit_cards (network);
CREATE INDEX IF NOT EXISTS idx_credit_cards_status ON incomemonk.credit_cards (status);
CREATE INDEX IF NOT EXISTS idx_credit_cards_tenant_id ON incomemonk.credit_cards (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.credit_card_transactions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  credit_card_id varchar(36) NOT NULL,
  category_id varchar(36),
  posted_at varchar(40) NOT NULL,
  amount_cents bigint NOT NULL,
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  merchant varchar(200),
  notes varchar(1000),
  statement_ref varchar(120),
  payment_transaction_id varchar(36),
  status varchar(40) NOT NULL DEFAULT 'posted',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_created_at ON incomemonk.credit_card_transactions (created_at);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_updated_at ON incomemonk.credit_card_transactions (updated_at);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_category_id ON incomemonk.credit_card_transactions (category_id);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_credit_card_id ON incomemonk.credit_card_transactions (credit_card_id);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_merchant ON incomemonk.credit_card_transactions (merchant);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_payment_transaction_id ON incomemonk.credit_card_transactions (payment_transaction_id);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_posted_at ON incomemonk.credit_card_transactions (posted_at);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_statement_ref ON incomemonk.credit_card_transactions (statement_ref);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_status ON incomemonk.credit_card_transactions (status);
CREATE INDEX IF NOT EXISTS idx_credit_card_transactions_tenant_id ON incomemonk.credit_card_transactions (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.financial_accounts (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  account_type varchar(40) NOT NULL,
  institution varchar(200),
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  balance_cents bigint NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_financial_accounts_created_at ON incomemonk.financial_accounts (created_at);
CREATE INDEX IF NOT EXISTS idx_financial_accounts_updated_at ON incomemonk.financial_accounts (updated_at);
CREATE INDEX IF NOT EXISTS idx_financial_accounts_account_type ON incomemonk.financial_accounts (account_type);
CREATE INDEX IF NOT EXISTS idx_financial_accounts_status ON incomemonk.financial_accounts (status);
CREATE INDEX IF NOT EXISTS idx_financial_accounts_tenant_id ON incomemonk.financial_accounts (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.income_sources (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  kind varchar(40) NOT NULL,
  employer varchar(200),
  default_account_id varchar(36),
  expected_cents bigint NOT NULL DEFAULT 0,
  pay_frequency varchar(20) NOT NULL DEFAULT 'monthly',
  next_pay_date varchar(20),
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_income_sources_created_at ON incomemonk.income_sources (created_at);
CREATE INDEX IF NOT EXISTS idx_income_sources_updated_at ON incomemonk.income_sources (updated_at);
CREATE INDEX IF NOT EXISTS idx_income_sources_default_account_id ON incomemonk.income_sources (default_account_id);
CREATE INDEX IF NOT EXISTS idx_income_sources_employer ON incomemonk.income_sources (employer);
CREATE INDEX IF NOT EXISTS idx_income_sources_kind ON incomemonk.income_sources (kind);
CREATE INDEX IF NOT EXISTS idx_income_sources_next_pay_date ON incomemonk.income_sources (next_pay_date);
CREATE INDEX IF NOT EXISTS idx_income_sources_pay_frequency ON incomemonk.income_sources (pay_frequency);
CREATE INDEX IF NOT EXISTS idx_income_sources_status ON incomemonk.income_sources (status);
CREATE INDEX IF NOT EXISTS idx_income_sources_tenant_id ON incomemonk.income_sources (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.investments (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  provider varchar(200),
  investment_type varchar(40) NOT NULL,
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  market_value_cents bigint NOT NULL DEFAULT 0,
  cost_basis_cents bigint NOT NULL DEFAULT 0,
  risk_profile varchar(20) NOT NULL DEFAULT 'moderate',
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_investments_created_at ON incomemonk.investments (created_at);
CREATE INDEX IF NOT EXISTS idx_investments_updated_at ON incomemonk.investments (updated_at);
CREATE INDEX IF NOT EXISTS idx_investments_investment_type ON incomemonk.investments (investment_type);
CREATE INDEX IF NOT EXISTS idx_investments_provider ON incomemonk.investments (provider);
CREATE INDEX IF NOT EXISTS idx_investments_risk_profile ON incomemonk.investments (risk_profile);
CREATE INDEX IF NOT EXISTS idx_investments_status ON incomemonk.investments (status);
CREATE INDEX IF NOT EXISTS idx_investments_tenant_id ON incomemonk.investments (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.loans (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(200) NOT NULL,
  loan_type varchar(40) NOT NULL,
  lender varchar(200),
  principal_cents bigint NOT NULL,
  outstanding_cents bigint NOT NULL DEFAULT 0,
  interest_rate_annual numeric(8,4),
  payment_cents bigint NOT NULL DEFAULT 0,
  payment_frequency varchar(20) NOT NULL DEFAULT 'monthly',
  next_payment_date varchar(20),
  maturity_date varchar(20),
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_loans_created_at ON incomemonk.loans (created_at);
CREATE INDEX IF NOT EXISTS idx_loans_updated_at ON incomemonk.loans (updated_at);
CREATE INDEX IF NOT EXISTS idx_loans_lender ON incomemonk.loans (lender);
CREATE INDEX IF NOT EXISTS idx_loans_loan_type ON incomemonk.loans (loan_type);
CREATE INDEX IF NOT EXISTS idx_loans_maturity_date ON incomemonk.loans (maturity_date);
CREATE INDEX IF NOT EXISTS idx_loans_next_payment_date ON incomemonk.loans (next_payment_date);
CREATE INDEX IF NOT EXISTS idx_loans_payment_frequency ON incomemonk.loans (payment_frequency);
CREATE INDEX IF NOT EXISTS idx_loans_status ON incomemonk.loans (status);
CREATE INDEX IF NOT EXISTS idx_loans_tenant_id ON incomemonk.loans (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.net_worth_snapshots (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  snapshot_date varchar(20) NOT NULL,
  assets_cents bigint NOT NULL DEFAULT 0,
  liabilities_cents bigint NOT NULL DEFAULT 0,
  net_worth_cents bigint NOT NULL DEFAULT 0,
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  notes varchar(1000),
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_net_worth_snapshots_created_at ON incomemonk.net_worth_snapshots (created_at);
CREATE INDEX IF NOT EXISTS idx_net_worth_snapshots_updated_at ON incomemonk.net_worth_snapshots (updated_at);
CREATE INDEX IF NOT EXISTS idx_net_worth_snapshots_snapshot_date ON incomemonk.net_worth_snapshots (snapshot_date);
CREATE INDEX IF NOT EXISTS idx_net_worth_snapshots_tenant_id ON incomemonk.net_worth_snapshots (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.portfolio_holdings (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  investment_id varchar(36) NOT NULL,
  symbol varchar(40) NOT NULL,
  asset_type varchar(40) NOT NULL,
  quantity numeric(20,6) NOT NULL DEFAULT 0,
  avg_cost_cents bigint NOT NULL DEFAULT 0,
  market_price_cents bigint NOT NULL DEFAULT 0,
  market_value_cents bigint NOT NULL DEFAULT 0,
  as_of varchar(40) NOT NULL,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_created_at ON incomemonk.portfolio_holdings (created_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_updated_at ON incomemonk.portfolio_holdings (updated_at);
CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_as_of ON incomemonk.portfolio_holdings (as_of);
CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_asset_type ON incomemonk.portfolio_holdings (asset_type);
CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_investment_id ON incomemonk.portfolio_holdings (investment_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_status ON incomemonk.portfolio_holdings (status);
CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_symbol ON incomemonk.portfolio_holdings (symbol);
CREATE INDEX IF NOT EXISTS idx_portfolio_holdings_tenant_id ON incomemonk.portfolio_holdings (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.recurring_transactions (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id varchar(36) NOT NULL,
  category_id varchar(36),
  name varchar(200) NOT NULL,
  kind varchar(20) NOT NULL,
  amount_cents bigint NOT NULL,
  frequency varchar(20) NOT NULL DEFAULT 'monthly',
  interval_count integer NOT NULL DEFAULT 1,
  next_run_at varchar(40),
  end_at varchar(40),
  auto_post boolean NOT NULL DEFAULT false,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_created_at ON incomemonk.recurring_transactions (created_at);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_updated_at ON incomemonk.recurring_transactions (updated_at);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_account_id ON incomemonk.recurring_transactions (account_id);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_category_id ON incomemonk.recurring_transactions (category_id);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_end_at ON incomemonk.recurring_transactions (end_at);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_frequency ON incomemonk.recurring_transactions (frequency);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_kind ON incomemonk.recurring_transactions (kind);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_next_run_at ON incomemonk.recurring_transactions (next_run_at);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_status ON incomemonk.recurring_transactions (status);
CREATE INDEX IF NOT EXISTS idx_recurring_transactions_tenant_id ON incomemonk.recurring_transactions (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.saving_goals (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  account_id varchar(36),
  name varchar(200) NOT NULL,
  target_cents bigint NOT NULL,
  saved_cents bigint NOT NULL DEFAULT 0,
  target_date varchar(20),
  priority varchar(20) NOT NULL DEFAULT 'medium',
  auto_contribution_cents bigint NOT NULL DEFAULT 0,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_saving_goals_created_at ON incomemonk.saving_goals (created_at);
CREATE INDEX IF NOT EXISTS idx_saving_goals_updated_at ON incomemonk.saving_goals (updated_at);
CREATE INDEX IF NOT EXISTS idx_saving_goals_account_id ON incomemonk.saving_goals (account_id);
CREATE INDEX IF NOT EXISTS idx_saving_goals_priority ON incomemonk.saving_goals (priority);
CREATE INDEX IF NOT EXISTS idx_saving_goals_status ON incomemonk.saving_goals (status);
CREATE INDEX IF NOT EXISTS idx_saving_goals_target_date ON incomemonk.saving_goals (target_date);
CREATE INDEX IF NOT EXISTS idx_saving_goals_tenant_id ON incomemonk.saving_goals (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.transaction_categories (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  name varchar(120) NOT NULL,
  kind varchar(20) NOT NULL,
  parent_id varchar(36),
  color varchar(20),
  icon varchar(80),
  is_essential boolean NOT NULL DEFAULT false,
  status varchar(40) NOT NULL DEFAULT 'active',
  created_by varchar(64),
  updated_by varchar(64),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transaction_categories_created_at ON incomemonk.transaction_categories (created_at);
CREATE INDEX IF NOT EXISTS idx_transaction_categories_updated_at ON incomemonk.transaction_categories (updated_at);
CREATE INDEX IF NOT EXISTS idx_transaction_categories_is_essential ON incomemonk.transaction_categories (is_essential);
CREATE INDEX IF NOT EXISTS idx_transaction_categories_kind ON incomemonk.transaction_categories (kind);
CREATE INDEX IF NOT EXISTS idx_transaction_categories_parent_id ON incomemonk.transaction_categories (parent_id);
CREATE INDEX IF NOT EXISTS idx_transaction_categories_status ON incomemonk.transaction_categories (status);
CREATE INDEX IF NOT EXISTS idx_transaction_categories_tenant_id ON incomemonk.transaction_categories (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.transactions (
  id uuid PRIMARY KEY,
  created_by varchar(64),
  updated_by varchar(64),
  tenant_id uuid NOT NULL,
  account_id varchar(36) NOT NULL,
  category_id varchar(36),
  credit_card_id varchar(36),
  kind varchar(20) NOT NULL,
  amount_cents bigint NOT NULL,
  currency_code varchar(8) NOT NULL DEFAULT 'USD',
  occurred_at varchar(40) NOT NULL,
  merchant varchar(200),
  notes varchar(1000),
  tags varchar(500),
  external_ref varchar(120),
  reconciled boolean NOT NULL DEFAULT false,
  recurring_rule_id varchar(36),
  status varchar(40) NOT NULL DEFAULT 'posted',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transactions_account_id ON incomemonk.transactions (account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_category_id ON incomemonk.transactions (category_id);
CREATE INDEX IF NOT EXISTS idx_transactions_credit_card_id ON incomemonk.transactions (credit_card_id);
CREATE INDEX IF NOT EXISTS idx_transactions_external_ref ON incomemonk.transactions (external_ref);
CREATE INDEX IF NOT EXISTS idx_transactions_kind ON incomemonk.transactions (kind);
CREATE INDEX IF NOT EXISTS idx_transactions_merchant ON incomemonk.transactions (merchant);
CREATE INDEX IF NOT EXISTS idx_transactions_occurred_at ON incomemonk.transactions (occurred_at);
CREATE INDEX IF NOT EXISTS idx_transactions_reconciled ON incomemonk.transactions (reconciled);
CREATE INDEX IF NOT EXISTS idx_transactions_recurring_rule_id ON incomemonk.transactions (recurring_rule_id);
CREATE INDEX IF NOT EXISTS idx_transactions_status ON incomemonk.transactions (status);
CREATE INDEX IF NOT EXISTS idx_transactions_tenant_id ON incomemonk.transactions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON incomemonk.transactions (created_at);
CREATE INDEX IF NOT EXISTS idx_transactions_updated_at ON incomemonk.transactions (updated_at);

CREATE TABLE IF NOT EXISTS incomemonk.ideas (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  affiliate_disclosure_required boolean NOT NULL DEFAULT false,
  archived_at timestamptz,
  canonical_url varchar(1000),
  capital_required_max_cents bigint NOT NULL DEFAULT 0,
  capital_required_min_cents bigint NOT NULL DEFAULT 0,
  category varchar(64) NOT NULL,
  city varchar(120),
  content_version integer NOT NULL DEFAULT 1,
  country varchar(80) NOT NULL DEFAULT 'IN',
  created_by varchar(64),
  description text,
  disclaimer text,
  earning_frequency varchar(60),
  earning_potential_max_cents bigint NOT NULL DEFAULT 0,
  earning_potential_min_cents bigint NOT NULL DEFAULT 0,
  editorial_justification text,
  effort_level varchar(40) NOT NULL,
  gst_relevant boolean NOT NULL DEFAULT false,
  income_type varchar(60),
  is_investment_related boolean NOT NULL DEFAULT false,
  language varchar(16) NOT NULL DEFAULT 'en',
  license_required boolean NOT NULL DEFAULT false,
  meta_description varchar(320),
  meta_title varchar(240),
  monetization_type varchar(80),
  online_mode varchar(40),
  public_warning text,
  published_at timestamptz,
  published_by varchar(64),
  required_skills jsonb,
  required_tools jsonb,
  review_due_at timestamptz,
  reviewed_at timestamptz,
  reviewed_by varchar(64),
  risk_level varchar(40) NOT NULL,
  scam_sensitive boolean NOT NULL DEFAULT false,
  skill_level varchar(40) NOT NULL,
  slug varchar(240) NOT NULL,
  state varchar(120),
  status varchar(40) NOT NULL DEFAULT 'draft',
  sub_category varchar(120),
  suitable_for jsonb,
  summary text,
  tax_note text,
  time_horizon varchar(60),
  time_to_income varchar(60),
  time_to_start varchar(60),
  title varchar(220) NOT NULL,
  updated_by varchar(64),
  deleted_at timestamptz,
  CHECK (category IN ('investment_education', 'job', 'side_income', 'freelancing', 'business', 'passive_income', 'skill', 'government_scheme', 'saving_money', 'tax_saving_education')),
  CHECK (earning_frequency IN ('one_time', 'daily', 'weekly', 'monthly', 'quarterly', 'yearly', 'irregular')),
  CHECK (effort_level IN ('low', 'medium', 'high')),
  CHECK (income_type IN ('active', 'passive', 'semi_passive', 'capital_gain', 'dividend', 'interest', 'salary', 'freelance', 'business')),
  CHECK (language IN ('en', 'hi')),
  CHECK (monetization_type IN ('salary', 'freelance_fee', 'business_profit', 'commission', 'interest', 'dividend', 'capital_gain', 'subsidy', 'savings')),
  CHECK (online_mode IN ('online', 'offline', 'hybrid')),
  CHECK (risk_level IN ('low', 'medium', 'high', 'very_high')),
  CHECK (skill_level IN ('beginner', 'intermediate', 'advanced')),
  CHECK (status IN ('draft', 'in_review', 'compliance_review', 'approved', 'published', 'unpublished', 'archived', 'rejected', 'deleted')),
  CHECK (time_horizon IN ('immediate', 'short_term', 'medium_term', 'long_term')),
  CHECK (time_to_income IN ('immediate', 'weeks', 'months', 'years', 'uncertain')),
  CHECK (time_to_start IN ('immediate', 'days', 'weeks', 'months')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ideas_affiliate_disclosure_required ON incomemonk.ideas (affiliate_disclosure_required);
CREATE INDEX IF NOT EXISTS idx_ideas_archived_at ON incomemonk.ideas (archived_at);
CREATE INDEX IF NOT EXISTS idx_ideas_capital_required_max_cents ON incomemonk.ideas (capital_required_max_cents);
CREATE INDEX IF NOT EXISTS idx_ideas_capital_required_min_cents ON incomemonk.ideas (capital_required_min_cents);
CREATE INDEX IF NOT EXISTS idx_ideas_category ON incomemonk.ideas (category);
CREATE INDEX IF NOT EXISTS idx_ideas_city ON incomemonk.ideas (city);
CREATE INDEX IF NOT EXISTS idx_ideas_country ON incomemonk.ideas (country);
CREATE INDEX IF NOT EXISTS idx_ideas_created_by ON incomemonk.ideas (created_by);
CREATE INDEX IF NOT EXISTS idx_ideas_deleted_at ON incomemonk.ideas (deleted_at);
CREATE INDEX IF NOT EXISTS idx_ideas_earning_frequency ON incomemonk.ideas (earning_frequency);
CREATE INDEX IF NOT EXISTS idx_ideas_earning_potential_max_cents ON incomemonk.ideas (earning_potential_max_cents);
CREATE INDEX IF NOT EXISTS idx_ideas_earning_potential_min_cents ON incomemonk.ideas (earning_potential_min_cents);
CREATE INDEX IF NOT EXISTS idx_ideas_effort_level ON incomemonk.ideas (effort_level);
CREATE INDEX IF NOT EXISTS idx_ideas_gst_relevant ON incomemonk.ideas (gst_relevant);
CREATE INDEX IF NOT EXISTS idx_ideas_income_type ON incomemonk.ideas (income_type);
CREATE INDEX IF NOT EXISTS idx_ideas_is_investment_related ON incomemonk.ideas (is_investment_related);
CREATE INDEX IF NOT EXISTS idx_ideas_language ON incomemonk.ideas (language);
CREATE INDEX IF NOT EXISTS idx_ideas_license_required ON incomemonk.ideas (license_required);
CREATE INDEX IF NOT EXISTS idx_ideas_monetization_type ON incomemonk.ideas (monetization_type);
CREATE INDEX IF NOT EXISTS idx_ideas_online_mode ON incomemonk.ideas (online_mode);
CREATE INDEX IF NOT EXISTS idx_ideas_published_at ON incomemonk.ideas (published_at);
CREATE INDEX IF NOT EXISTS idx_ideas_published_by ON incomemonk.ideas (published_by);
CREATE INDEX IF NOT EXISTS idx_ideas_review_due_at ON incomemonk.ideas (review_due_at);
CREATE INDEX IF NOT EXISTS idx_ideas_reviewed_at ON incomemonk.ideas (reviewed_at);
CREATE INDEX IF NOT EXISTS idx_ideas_reviewed_by ON incomemonk.ideas (reviewed_by);
CREATE INDEX IF NOT EXISTS idx_ideas_risk_level ON incomemonk.ideas (risk_level);
CREATE INDEX IF NOT EXISTS idx_ideas_scam_sensitive ON incomemonk.ideas (scam_sensitive);
CREATE INDEX IF NOT EXISTS idx_ideas_skill_level ON incomemonk.ideas (skill_level);
CREATE INDEX IF NOT EXISTS idx_ideas_state ON incomemonk.ideas (state);
CREATE INDEX IF NOT EXISTS idx_ideas_status ON incomemonk.ideas (status);
CREATE INDEX IF NOT EXISTS idx_ideas_sub_category ON incomemonk.ideas (sub_category);
CREATE INDEX IF NOT EXISTS idx_ideas_tenant ON incomemonk.ideas (tenant_id);
CREATE INDEX IF NOT EXISTS idx_ideas_time_horizon ON incomemonk.ideas (time_horizon);
CREATE INDEX IF NOT EXISTS idx_ideas_time_to_income ON incomemonk.ideas (time_to_income);
CREATE INDEX IF NOT EXISTS idx_ideas_time_to_start ON incomemonk.ideas (time_to_start);
CREATE INDEX IF NOT EXISTS idx_ideas_title ON incomemonk.ideas (title);
CREATE INDEX IF NOT EXISTS idx_ideas_updated_by ON incomemonk.ideas (updated_by);
CREATE INDEX IF NOT EXISTS idx_ideas_tenant_status_category ON incomemonk.ideas (tenant_id, status, category);
CREATE INDEX IF NOT EXISTS idx_ideas_tenant_status_risk_level ON incomemonk.ideas (tenant_id, status, risk_level);
CREATE INDEX IF NOT EXISTS idx_ideas_tenant_status_location ON incomemonk.ideas (tenant_id, status, country, state, city);
CREATE INDEX IF NOT EXISTS idx_ideas_tenant_status_review_due_at ON incomemonk.ideas (tenant_id, status, review_due_at);
CREATE INDEX IF NOT EXISTS idx_ideas_tenant_published_at ON incomemonk.ideas (tenant_id, published_at);
CREATE INDEX IF NOT EXISTS idx_ideas_public_search ON incomemonk.ideas USING GIN (to_tsvector('english', coalesce(title, '') || ' ' || coalesce(summary, '') || ' ' || coalesce(description, '')));
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ideas_tenant_id ON incomemonk.ideas (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_ideas_tenant_slug ON incomemonk.ideas (tenant_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_ideas_created_at ON incomemonk.ideas (created_at);
CREATE INDEX IF NOT EXISTS idx_ideas_updated_at ON incomemonk.ideas (updated_at);
CREATE INDEX IF NOT EXISTS idx_ideas_tenant_id ON incomemonk.ideas (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.idea_affiliate_links (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active boolean NOT NULL DEFAULT true,
  disclosure_text text,
  idea_id varchar(36) NOT NULL,
  label varchar(160) NOT NULL,
  partner_name varchar(160),
  url varchar(1000) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_idea_affiliate_links_active ON incomemonk.idea_affiliate_links (active);
CREATE INDEX IF NOT EXISTS idx_idea_affiliate_links_deleted_at ON incomemonk.idea_affiliate_links (deleted_at);
CREATE INDEX IF NOT EXISTS idx_idea_affiliate_links_idea_id ON incomemonk.idea_affiliate_links (idea_id);
CREATE INDEX IF NOT EXISTS idx_idea_affiliate_links_partner_name ON incomemonk.idea_affiliate_links (partner_name);
CREATE INDEX IF NOT EXISTS idx_idea_affiliate_links_tenant ON incomemonk.idea_affiliate_links (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_idea_affiliate_links_tenant_id ON incomemonk.idea_affiliate_links (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_idea_affiliate_links_created_at ON incomemonk.idea_affiliate_links (created_at);
CREATE INDEX IF NOT EXISTS idx_idea_affiliate_links_updated_at ON incomemonk.idea_affiliate_links (updated_at);
CREATE INDEX IF NOT EXISTS idx_idea_affiliate_links_tenant_id ON incomemonk.idea_affiliate_links (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.idea_compliance_notes (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idea_id varchar(36) NOT NULL,
  note text,
  note_type varchar(60) NOT NULL,
  resolved boolean NOT NULL DEFAULT false,
  resolved_at timestamptz,
  resolved_by varchar(64),
  severity varchar(40) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (note_type IN ('investment', 'job_safety', 'affiliate', 'scheme_eligibility', 'language', 'source_quality', 'other')),
  CHECK (severity IN ('info', 'warning', 'blocker')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_deleted_at ON incomemonk.idea_compliance_notes (deleted_at);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_idea_id ON incomemonk.idea_compliance_notes (idea_id);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_note_type ON incomemonk.idea_compliance_notes (note_type);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_resolved ON incomemonk.idea_compliance_notes (resolved);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_resolved_at ON incomemonk.idea_compliance_notes (resolved_at);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_resolved_by ON incomemonk.idea_compliance_notes (resolved_by);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_severity ON incomemonk.idea_compliance_notes (severity);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_tenant ON incomemonk.idea_compliance_notes (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_idea_compliance_notes_tenant_id ON incomemonk.idea_compliance_notes (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_created_at ON incomemonk.idea_compliance_notes (created_at);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_updated_at ON incomemonk.idea_compliance_notes (updated_at);
CREATE INDEX IF NOT EXISTS idx_idea_compliance_notes_tenant_id ON incomemonk.idea_compliance_notes (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.idea_reviews (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  content_version integer NOT NULL,
  idea_id varchar(36) NOT NULL,
  next_review_due_at timestamptz,
  notes text,
  review_type varchar(40) NOT NULL,
  reviewed_at timestamptz,
  reviewer_id varchar(64),
  status varchar(40) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (review_type IN ('editorial', 'compliance', 'source', 'seo')),
  CHECK (status IN ('pending', 'passed', 'failed', 'changes_requested', 'waived')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_deleted_at ON incomemonk.idea_reviews (deleted_at);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_next_review_due_at ON incomemonk.idea_reviews (next_review_due_at);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_review_type ON incomemonk.idea_reviews (review_type);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_reviewed_at ON incomemonk.idea_reviews (reviewed_at);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_reviewer_id ON incomemonk.idea_reviews (reviewer_id);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_status ON incomemonk.idea_reviews (status);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_tenant ON incomemonk.idea_reviews (tenant_id);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_tenant_idea_version ON incomemonk.idea_reviews (tenant_id, idea_id, content_version);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_idea_reviews_tenant_id ON incomemonk.idea_reviews (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_created_at ON incomemonk.idea_reviews (created_at);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_updated_at ON incomemonk.idea_reviews (updated_at);
CREATE INDEX IF NOT EXISTS idx_idea_reviews_tenant_id ON incomemonk.idea_reviews (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.saved_ideas (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  idea_id varchar(36) NOT NULL,
  notes text,
  rejection_reason varchar(200),
  remind_at timestamptz,
  status varchar(40) NOT NULL DEFAULT 'interested',
  usefulness_rating integer NOT NULL DEFAULT 0,
  user_id varchar(64) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (status IN ('interested', 'researching', 'started', 'paused', 'completed', 'rejected')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_saved_ideas_deleted_at ON incomemonk.saved_ideas (deleted_at);
CREATE INDEX IF NOT EXISTS idx_saved_ideas_idea_id ON incomemonk.saved_ideas (idea_id);
CREATE INDEX IF NOT EXISTS idx_saved_ideas_remind_at ON incomemonk.saved_ideas (remind_at);
CREATE INDEX IF NOT EXISTS idx_saved_ideas_tenant ON incomemonk.saved_ideas (tenant_id);
CREATE INDEX IF NOT EXISTS idx_saved_ideas_tenant_user_status ON incomemonk.saved_ideas (tenant_id, user_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_saved_ideas_tenant_id ON incomemonk.saved_ideas (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_saved_ideas_tenant_user_idea ON incomemonk.saved_ideas (tenant_id, user_id, idea_id);
CREATE INDEX IF NOT EXISTS idx_saved_ideas_created_at ON incomemonk.saved_ideas (created_at);
CREATE INDEX IF NOT EXISTS idx_saved_ideas_updated_at ON incomemonk.saved_ideas (updated_at);
CREATE INDEX IF NOT EXISTS idx_saved_ideas_tenant_id ON incomemonk.saved_ideas (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.user_money_profiles (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  age_group varchar(40),
  available_capital_range varchar(60),
  available_hours_per_week integer NOT NULL DEFAULT 0,
  city varchar(120),
  consented_at timestamptz,
  country varchar(2) NOT NULL DEFAULT 'IN',
  education_level varchar(60),
  employment_status varchar(60),
  goal_timeline varchar(60),
  goals jsonb,
  income_range varchar(60),
  languages jsonb,
  online_mode_preference varchar(20),
  preferred_income_types jsonb,
  risk_appetite varchar(40),
  skills jsonb,
  state varchar(120),
  user_id varchar(64) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (age_group IN ('under_18', '18_24', '25_34', '35_44', '45_54', '55_plus')),
  CHECK (available_capital_range IN ('none', 'under_10k', '10k_50k', '50k_1l', '1l_5l', '5l_plus', 'prefer_not_to_say')),
  CHECK (education_level IN ('school', 'diploma', 'undergraduate', 'postgraduate', 'professional', 'other')),
  CHECK (employment_status IN ('student', 'salaried', 'self_employed', 'freelancer', 'homemaker', 'business_owner', 'job_seeker', 'retired', 'other')),
  CHECK (goal_timeline IN ('immediate', 'one_month', 'three_months', 'six_months', 'one_year', 'long_term')),
  CHECK (income_range IN ('none', 'under_25k', '25k_50k', '50k_1l', '1l_2l', '2l_plus', 'prefer_not_to_say')),
  CHECK (online_mode_preference IN ('online', 'offline', 'hybrid')),
  CHECK (risk_appetite IN ('low', 'medium', 'high', 'very_high')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_age_group ON incomemonk.user_money_profiles (age_group);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_available_capital_range ON incomemonk.user_money_profiles (available_capital_range);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_available_hours_per_week ON incomemonk.user_money_profiles (available_hours_per_week);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_city ON incomemonk.user_money_profiles (city);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_consented_at ON incomemonk.user_money_profiles (consented_at);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_country ON incomemonk.user_money_profiles (country);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_deleted_at ON incomemonk.user_money_profiles (deleted_at);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_education_level ON incomemonk.user_money_profiles (education_level);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_employment_status ON incomemonk.user_money_profiles (employment_status);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_goal_timeline ON incomemonk.user_money_profiles (goal_timeline);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_income_range ON incomemonk.user_money_profiles (income_range);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_online_mode_preference ON incomemonk.user_money_profiles (online_mode_preference);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_risk_appetite ON incomemonk.user_money_profiles (risk_appetite);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_state ON incomemonk.user_money_profiles (state);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_tenant ON incomemonk.user_money_profiles (tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_user_money_profiles_tenant_id ON incomemonk.user_money_profiles (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_user_money_profiles_tenant_user ON incomemonk.user_money_profiles (tenant_id, user_id);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_created_at ON incomemonk.user_money_profiles (created_at);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_updated_at ON incomemonk.user_money_profiles (updated_at);
CREATE INDEX IF NOT EXISTS idx_user_money_profiles_tenant_id ON incomemonk.user_money_profiles (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.idea_faqs (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  answer text,
  idea_id varchar(36) NOT NULL,
  position integer NOT NULL,
  question varchar(280) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_idea_faqs_deleted_at ON incomemonk.idea_faqs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_idea_faqs_position ON incomemonk.idea_faqs (position);
CREATE INDEX IF NOT EXISTS idx_idea_faqs_question ON incomemonk.idea_faqs (question);
CREATE INDEX IF NOT EXISTS idx_idea_faqs_tenant ON incomemonk.idea_faqs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_idea_faqs_tenant_idea ON incomemonk.idea_faqs (tenant_id, idea_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_idea_faqs_tenant_id ON incomemonk.idea_faqs (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_idea_faqs_tenant_idea_position ON incomemonk.idea_faqs (tenant_id, idea_id, position) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_idea_faqs_created_at ON incomemonk.idea_faqs (created_at);
CREATE INDEX IF NOT EXISTS idx_idea_faqs_updated_at ON incomemonk.idea_faqs (updated_at);
CREATE INDEX IF NOT EXISTS idx_idea_faqs_tenant_id ON incomemonk.idea_faqs (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.idea_sources (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  accessed_at timestamptz,
  idea_id varchar(36) NOT NULL,
  is_primary boolean NOT NULL DEFAULT false,
  published_at timestamptz,
  publisher varchar(180),
  source_type varchar(40) NOT NULL,
  title varchar(220) NOT NULL,
  url varchar(1000) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (source_type IN ('government', 'regulator', 'company', 'platform', 'news', 'blog', 'editorial', 'other')),
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_idea_sources_accessed_at ON incomemonk.idea_sources (accessed_at);
CREATE INDEX IF NOT EXISTS idx_idea_sources_deleted_at ON incomemonk.idea_sources (deleted_at);
CREATE INDEX IF NOT EXISTS idx_idea_sources_is_primary ON incomemonk.idea_sources (is_primary);
CREATE INDEX IF NOT EXISTS idx_idea_sources_published_at ON incomemonk.idea_sources (published_at);
CREATE INDEX IF NOT EXISTS idx_idea_sources_publisher ON incomemonk.idea_sources (publisher);
CREATE INDEX IF NOT EXISTS idx_idea_sources_source_type ON incomemonk.idea_sources (source_type);
CREATE INDEX IF NOT EXISTS idx_idea_sources_tenant ON incomemonk.idea_sources (tenant_id);
CREATE INDEX IF NOT EXISTS idx_idea_sources_tenant_idea ON incomemonk.idea_sources (tenant_id, idea_id);
CREATE INDEX IF NOT EXISTS idx_idea_sources_title ON incomemonk.idea_sources (title);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_idea_sources_tenant_id ON incomemonk.idea_sources (id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_idea_sources_created_at ON incomemonk.idea_sources (created_at);
CREATE INDEX IF NOT EXISTS idx_idea_sources_updated_at ON incomemonk.idea_sources (updated_at);
CREATE INDEX IF NOT EXISTS idx_idea_sources_tenant_id ON incomemonk.idea_sources (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.idea_steps (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  description text,
  estimated_time varchar(80),
  idea_id varchar(36) NOT NULL,
  position integer NOT NULL,
  required boolean NOT NULL DEFAULT true,
  title varchar(220) NOT NULL,
  deleted_at timestamptz,
  created_by varchar(64) NOT NULL DEFAULT '',
  updated_by varchar(64) NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_idea_steps_deleted_at ON incomemonk.idea_steps (deleted_at);
CREATE INDEX IF NOT EXISTS idx_idea_steps_position ON incomemonk.idea_steps (position);
CREATE INDEX IF NOT EXISTS idx_idea_steps_required ON incomemonk.idea_steps (required);
CREATE INDEX IF NOT EXISTS idx_idea_steps_tenant ON incomemonk.idea_steps (tenant_id);
CREATE INDEX IF NOT EXISTS idx_idea_steps_tenant_idea ON incomemonk.idea_steps (tenant_id, idea_id);
CREATE INDEX IF NOT EXISTS idx_idea_steps_title ON incomemonk.idea_steps (title);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_idea_steps_tenant_id ON incomemonk.idea_steps (id, tenant_id);
CREATE UNIQUE INDEX IF NOT EXISTS uniq_idea_steps_tenant_idea_position ON incomemonk.idea_steps (tenant_id, idea_id, position) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_idea_steps_created_at ON incomemonk.idea_steps (created_at);
CREATE INDEX IF NOT EXISTS idx_idea_steps_updated_at ON incomemonk.idea_steps (updated_at);
CREATE INDEX IF NOT EXISTS idx_idea_steps_tenant_id ON incomemonk.idea_steps (tenant_id);

CREATE TABLE IF NOT EXISTS incomemonk.idea_recommendation_events (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  user_id text NOT NULL,
  idea_id text NOT NULL,
  reason_code text NOT NULL DEFAULT '',
  rank integer NOT NULL,
  profile_snapshot_hash text NOT NULL DEFAULT '',
  CHECK (tenant_id IS NULL OR SUBSTRING(tenant_id::text FROM 15 FOR 1) = '7'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_idea_recommendation_events_tenant_created ON incomemonk.idea_recommendation_events (tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_idea_recommendation_events_created ON incomemonk.idea_recommendation_events (created_at);
CREATE INDEX IF NOT EXISTS idx_idea_recommendation_events_tenant_user_created ON incomemonk.idea_recommendation_events (tenant_id, user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_idea_recommendation_events_tenant_idea_created ON incomemonk.idea_recommendation_events (tenant_id, idea_id, created_at);
