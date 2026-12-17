-- Fix translator-truncated digest column types in existing pilot databases.
-- Legacy DDL declared these as character(64); translation dropped the length
-- suffix, emitting bare character (char(1)) while retaining 64-hex CHECKs.

ALTER TABLE IF EXISTS auth.review_event_dead_letters
  ALTER COLUMN payload_sha256 TYPE character(64);

ALTER TABLE IF EXISTS auth.partner_onboarding_runs
  ALTER COLUMN request_digest TYPE character(64);

ALTER TABLE IF EXISTS auth.provisioning_step_receipts
  ALTER COLUMN input_digest TYPE character(64);

ALTER TABLE IF EXISTS auth.provisioning_step_receipts
  ALTER COLUMN result_digest TYPE character(64);
