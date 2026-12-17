// Package evidence implements DB-backed audit and outbox evidence adapters
// for the pilot Auth module.
//
// Two canonical tables are used exclusively:
//
//   - base.outbox: the shared cross-module outbox defined by
//     starter-base/coord/schema/outbox.up.sql. The harness boot
//     (irovee/app/harness.New) creates the base schema and this table from
//     irovee/app/harness/schema.sql, so no extra pilot migration is required
//     for the default base.outbox path. EnsureSchema is still exposed for
//     isolated tests and custom schema provisioning and executes the same
//     canonical DDL without creating functions or triggers.
//   - auth.security_events: the pilot security/audit event table from
//     migrations/0002_auth_bulk.up.sql.
//
// Writes accept the caller's pgx transaction (directly or through txctx) so
// evidence commits and rolls back atomically with the governed mutation.
// Hook adapters fail closed: validation errors or SQL failures are returned
// to the ceremony, which rolls the mutation back.
package evidence
