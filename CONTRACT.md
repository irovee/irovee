# Irovee Contract (normative)

Irovee is the open-source, single-tenant core. One deployment serves one
organization. Anyone can download it, run one command, and build anything on
it — CRM, school, clinic, shop.

Closed source extends irovee. It never forks it.

License: Apache-2.0. See `LICENSE` when published.

## 1. Single tenancy (hard)

- One deployment serves exactly one organization.
- No tenant provisioning, switching, listing, or onboarding flows.
- No `tenant_id` (or equivalent: `org_id`, `workspace_id`, `customer_id`
  used as a tenant discriminator) and no `partner_id` (or equivalent:
  `partner_ref`, `reseller_id`, `storefront_id` used as a partner
  discriminator) in any API request contract: body, query, path,
  or header. A shop running irovee *is* the business — there is no
  platform for partners to sit on, so the concept does not exist.
- No tenant marker in persistence either — not even a fixed server-side
  default. OSS tables, entities, migrations, and tests contain zero tenant
  symbols. The word `tenant` must not appear in OSS code outside this
  contract and its design docs. Scoping beyond one organization, if it
  exists, lives entirely in extension overlays outside this tree
  (see CONTRACT-CLARIFICATIONS §3).

## 2. Monolith: single bundle, single port, path-prefixed modules (hard)

- One binary. One database. One process (plus the database itself).
- One HTTP port: `:8080`. The `Host` header never routes anything.
- Every module owns a unique URL prefix:

  `:8080/{module}/v1/...`

  Examples: `:8080/sales/v1/orders`, `:8080/hr/v1/employees`,
  `:8080/base/v1/healthz`.

- Rules:
  - `{module}` is lowercase, equals the module name, equals the schema name.
  - `/v1/` is mandatory from day one so `/v2/` never breaks paths.
  - No bare `/v1/...`, `/healthz`, `/readyz`, `/swagger/...` at root.
  - Each module serves its own `/{module}/v1/healthz`,
    `/{module}/v1/readyz`, `/{module}/v1/swagger/doc.json`.
  - CI fails duplicate prefixes and any root-level route.

## 3. Database: single database, multiple schemas, zero cross-schema references (hard)

- One PostgreSQL database. One schema per module. Schema name == module
  name: `base`, `sales`, `hr`, `school`, `crm`, and so on.
- All table references are schema-qualified (`sales.orders`).
- Each module owns only its schema's migrations.
- Forbidden across schemas:
  - foreign keys, joins, views, triggers, stored procedures, or any
    `schema_a.` reference from `schema_b` code, migrations, or queries.
  - Each schema must be independently extractable today:
    `pg_dump -n sales` yields complete, dangling-reference-free data.
- Cross-module links are logical only: store the other module's ID as a
  plain `uuid` column with no FK constraint. Resolve through outbox events
  (section 4), never through joins.
- ACID scope: one use-case transaction touches exactly one module schema
  plus the central `base.outbox` insert. Never a spanning multi-schema
  transaction.
- Central outbox: one `base.outbox` table for all modules
  (`id, schema, aggregate, type, payload, idempotency_key, status`).
  No tenant column in OSS. An extension overlay may add scoping
  columns; inline modes ignore them.
  One relay to operate; handlers filter by their schema of interest.
- CI parses migrations and repository queries and fails on any
  cross-schema reference. Same enforcement spirit as the repository-wide
  ban on authored DB routines and triggers.

## 4. Transactional today, saga tomorrow — same code, config-only switch (hard)

- All state changes go through the framework coordinator:
  `Begin(schema…)` → `Emit(tx, event)` → `Commit(tx)`. Modules declare
  intent; the framework decides transport.
- OSS default relay mode is `inline-joint`: one RDBMS transaction across
  N declared schemas plus `base.outbox`, handlers synchronous
  post-commit. Genuinely atomic across schemas inside one Postgres.
- `inline-joint` guardrails: declared schema pairs only (startup
  validation fails undeclared pairs); same-database only (coordinator
  refuses joint mode against split databases); handlers run as separate
  idempotent post-commit transactions; every joint-mode use-case flagged
  in the registry; every joint-mode use-case ships a validated saga
  definition that executes under `queue+saga`. Joint approval is per
  use-case, never per schema pair.
- Other modes (`inline-immediate`, `inline-deferred`, `inline-cron`,
  extension `queue+saga`) keep single-schema origin + outbox in one tx.
- Switching modes is configuration only. No module code changes, ever.
  "Topics vs outbox table" is a relay implementation detail, never a
  module concern.
- Domain logic emits events; it never calls another module directly.
- Forbidden outside the coordinator: direct cross-module function calls,
  direct cross-schema writes, shared transactions spanning schemas,
  synchronous HTTP calls between modules for state mutation.
- Extraction path: lift schema + module + its outbox handlers, point the
  relay at the broker. No data-model surgery.

## 5. Overlay constraint replacement (hard)

Extension overlays may widen but never narrow identity:

- Allowed overlay statements, exhaustively: `ADD COLUMN`,
  `CREATE INDEX`, and `DROP CONSTRAINT → ADD CONSTRAINT` pairs where
  the new constraint is a strict superset (same columns plus the
  scoping column first). The pair must appear in the same overlay
  file — never a bare `DROP CONSTRAINT`.
- The classic case is uniqueness rescoping: OSS `UNIQUE (email)`
  becomes extension `UNIQUE (tenant_id, email)` (and, where partner
  scoping applies, `UNIQUE (tenant_id, partner_id, email)` — tenant
  first, partner second, always in that order). Because OSS enforced
  global uniqueness, existing data trivially satisfies the wider
  constraint after backfill — the runner proves this with a
  pre-flight duplicate check and aborts on violation.
- Downgrade (removing scoping) can create collisions. A down-migration
  that would merge distinct scoped identities must detect the
  collision and refuse loudly rather than proceed. Downgrade-refusal
  has a dedicated test per affected table.
- CI cross-references every `DROP CONSTRAINT` against the OSS
  migration that created it; dropping anything else fails.

## 6. Standard scoping overlay (hard)

Every EE business table carries `tenant_id`; partner-scoped tables
carry `partner_id` too. Semantics are fixed:

- `tenant_id uuid NOT NULL` (after harden) — always required.
- `partner_id` exists on a table if and only if that table declares
  partner-level uniqueness (the EE spec's PartnerScoped ⟺
  PartnerUnique rule, generator-enforced). Every other table stays
  tenant-only; its partner is always detectable through the tenant
  record and is never stored per row.
- In partner mode every scope column is populated on every row —
  including platform-admin rows (the platform is itself a partner in
  the registry). There is no NULL-direct in partner mode: NULL means
  unmigrated, and the harden step refuses to leave any behind.
- Assignment lives on the tenant record (auth `public.tenants`
  `partner_id`), one partner per tenant. A non-null `partner_id` must
  reference an active registry entry; suspended, archived, unknown,
  or unassigned tenants fail closed at the edge/decorator.
- Ordering is tenant first, partner second — in columns, indexes,
  unique rescopes, decorator predicates, and edge resolution.
- Application is two-step, in this order:
  1. **Add** (nullable, no backfill): the overlay adds scope columns
     as nullable plus indexes and paired rescopes. Deployments stay
     fully operational; new writes carry scope from day one via the
     decorator.
  2. **Harden** (backfill + SET NOT NULL): a provisioner step
     backfills `tenant_id` from the explicit org mapping and
     `partner_id` per row from the tenants-table join (uniform fills
     would misattribute), runs pre-flight duplicate checks, then sets
     NOT NULL. The harden refuses tables with unattributable rows.
     It never runs inside overlay SQL (overlays allow no data
     mutation, §5).
- A column is never added NOT NULL in the same statement batch as the
  backfill it depends on. The add step must succeed on a live database
  with zero downtime; the harden step is the gate.

Edge authority (normative, per the auth platform contract): the token
carries the signed tenant claim and the edge requires it on closed
routes; `X-Tenant-ID` is honored only on open endpoints (and must
equal the token claim when both are present); partner is always
resolved server-side from the tenant record, never from client input.

Cross-schema references are logical UUIDs only, never foreign keys —
partner links included, no exceptions:

- `REFERENCES` clauses are valid only within the same schema.
- A module overlay's `partner_id` is a plain `uuid` with an
  index and no constraint. The registry (auth's `partners` table) is
  the authority; enforcement happens at the edge (assignment) and in
  the decorator (existence + active-status check on write paths),
  never in DDL.
- Rationale: the day a module extracts to its own service, every
  cross-schema FK becomes a distributed-transaction problem. The
  extractability rule (`pg_dump -n <schema>` is self-contained)
  admits no partner exception.
- Orphan detection (a `partner_id` with no live registry row) is a
  scheduled reconciliation that flags for operator review — detect,
  don't block, since blocking on eventual consistency couples
  availability across modules.
- Unique rescopes are unaffected (uniqueness is intra-table):
  `UNIQUE(x)` → `UNIQUE(tenant_id, x)` → `UNIQUE(tenant_id,
  partner_id, x)` only on partner-scoped tables; everything else
  stays tenant-scoped.

Backfill rule: OSS→EE migration adds scoping columns nullable, then
the provisioner backfills `tenant_id` (explicit org) and `partner_id`
(per-row from the tenant record join) — never inferred, never
defaulted, never uniform-filled. No data reinterpretation, no
sentinel invention.

## 7. No queues in OSS (hard)

- No message brokers, no event bus, no async consumers, no
  outbox-then-publish-to-infra in irovee.
- Allowed: the coordinator's inline modes (`inline-joint` default,
  `inline-immediate`, `inline-deferred`, `inline-cron`) and
  in-process scheduled tasks (section 6).
- The system is fully correct even if scheduled tasks never run.

## 8. In-process scheduler (allowed, constrained)

- Cron-in-the-monolith is allowed for maintenance: purge, recompute,
  reminders, digest preparation.
- Constraints: idempotent, optional, single-schema + outbox only,
  no cross-module calls except via outbox events, bounded intervals,
  must not be on any correctness path for request handling.

## 9. No domain resolving (hard)

- `Host` (and `X-Forwarded-Host`, `:authority`) never selects a tenant,
  module, or site. All routes serve identically on `localhost` or any
  single configured address.

## 10. No billing (hard)

- No metering, subscriptions, entitlements, usage accounting, trials,
  plans, or payment provider adapters — not even sandbox.
- Every feature is fully enabled, unconditionally.

## 11. Local providers only (hard)

- Storage: local filesystem. Mail: log output (or a local catcher in dev).
- Anything requiring a third-party key in production does not exist in
  irovee. Live adapters plug in behind the registry seam (section 11).

## 12. Module portability (hard)

A vertical (CRM, school, …) is irovee-compatible only if:

- defined via resource definitions + generated CRUD + use-cases + HTTP
  handlers under its `/{module}/v1/...` prefix and its own schema;
- imports nothing outside the irovee tree;
- contains no tenant branching, no queue usage, no domain logic,
  no billing checks, no cross-schema references;
- boots and passes its tests inside the irovee harness alone.

## 13. Extension seams (hard)

Irovee defines the interfaces and ships working defaults. Extension
bindings may exist alongside; shared module logic calls the interface,
never an implementation directly. What extensions contain is not
described here.

| Seam | OSS binding | Extension |
|---|---|---|
| `ScopeProvider` | Single organization, fixed | May resolve multiple organizations |
| `BillingMeter` | Allow-all noop | May meter and enforce |
| `EventRelay` | `inline-joint` default (other inline modes selectable) | May publish to a broker with saga orchestration |
| `DomainRouter` | Ignored (`Host` never read) | May route by hostname |
| `ProviderRegistry` | Local/sandbox only | May register live providers |

## 14. Schema and migration discipline (hard)

- Migrations are additive and single-database, one schema per module.
- No RLS policies, no per-tenant schemas, no cross-database references,
  no multi-tenant-shaped constructs in irovee migrations.
- Multi-organization extras, if any, ship as extension overlays,
  never in irovee.

## 15. Verification (hard)

CI fails an irovee build on:

- any import outside the irovee tree;
- any SDK import for queues, billing, or SaaS auth;
- any tenant/domain/billing symbol in API contracts;
- any cross-schema reference in migrations or queries;
- duplicate or missing `/{module}/v1/` prefixes;
- direct cross-module calls bypassing the outbox interface;
- raw string literals in identifier position (see §15).

The one-command boot (`clone` → single script → seeded running app on
`:8080`) is itself a CI job and must pass before any release.

OSS docs describe what OSS is, never what extensions contain.
Interfaces and extension points are public; extension contents are
private. Any document naming extension internals belongs outside
this tree.

## 16. No string literals for identifiers (hard)

System identifiers must be typed constants or enums defined once,
never raw string literals in runtime code. Covered identifiers:
module/schema/table/column names, event types, saga step keys,
handler names, job keys, status values, relay modes, seam names,
route path segments, constraint and index names.

- The generator emits the constant files (`field.gen.go`,
  `filter_patch.gen.go`, `registry.gen.go`, event registries);
  hand-written code references only the constants.
- User-facing copy (display names, messages, descriptions) may
  remain literals.
- Tests reference the same constants as runtime code.
- CI fails raw literals in identifier position, with an allowlist
  for copy.

## 17. Non-goals

Irovee will never provision tenants, never bill, never route by domain,
never run async workers or brokers. Requests requiring any of these are
answered with "that needs an extension" and a pointer to the seam in
section 11.
