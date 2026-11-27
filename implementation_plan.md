# Rule Deprecation Workflow — Implementation Plan

> **Source of truth:** `docs/features/rule-deprecation-workflow.md` (§1–§11). This plan
> is the **build sequence** for that design; it adds nothing of its own. Section
> references (e.g. "§4.5") point into the source of truth.
>
> Phases 1–5 build the one-time framework; Phase 6 ships the first real
> deprecation; Phase 7 closes the one open E2E item; Phase 8 is the ongoing
> per-rule cost.

## Phase ordering & dependencies

```mermaid
flowchart TD
  P1[Phase 1 - Model & catalog] --> P4
  P2[Phase 2 - Lifecycle FSM trigger] --> P4
  P3[Phase 3 - Risk ClosedReason] --> P4
  P4[Phase 4 - Deprecation job] --> P5
  P5[Phase 5 - Scheduler wiring] --> P6
  P6[Phase 6 - First deprecation] --> P7
  P7[Phase 7 - Live E2E + close section 10] --> P8
  P8[Phase 8 - Steady state]
```

Phases 1–3 are independent leaf work and can be done in parallel. Phase 4 depends
on 1 (catalog enumeration) and 2 (FSM). Phase 5 depends on 4. Phase 6 depends on 5.
Phase 7 depends on 6. Phase 8 is unbounded.

---

## Phase 1 — Model & catalog (foundation)

**Goal:** the rule carries the deprecation flag, and the catalog both *skips*
deprecated rules (so evaluators never see them) and *exposes* them (so the job can
enumerate them) (source §4.1, §4.2, §4.5).

**Changes:**
- `internal/models/securityRule.go` — add `Deprecated`, `DeprecatedAt *time.Time`,
  `DeprecatedReason string` (§4.1). The file must import `time` for the
  `*time.Time` field to compile.
- `internal/evaluationRules/platform_catalog.go` — `if r.Deprecated { continue }`
  in `AllInsightRules()` / `AllRiskRules()` (§4.2); add
  `DeprecatedInsightRules()` / `DeprecatedRiskRules()` returning `RuleID` +
  `DeprecatedAt` + `DeprecatedReason` (read off `models.SecurityRule`, not the slim
  served defs) (§4.5).
- `internal/evaluationRules/types.go`, `merge.go` — propagate `Deprecated` onto
  served `SignalRuleDef` / `RiskRuleDef` for visibility (§5).

**Tests** (source §6):
- Catalog filter excludes `Deprecated==true` from served lists.
- `DeprecatedInsightRules`/`DeprecatedRiskRules` return exactly the deprecated set
  with `At`/`Reason`.
- `Deprecated` flag propagated to served defs.

**Done when:** a rule marked `Deprecated` is absent from served lists but present in
the deprecated lists; no evaluator receives it.

---

## Phase 2 — Lifecycle FSM trigger

**Goal:** the state machine knows a `deprecation` transition (open-bucket →
`rejected`) and validates it (source §4.3).

**Changes:**
- `internal/lifecycle/types.go` — add `TriggerDeprecation = "deprecation"`; extend
  `isKnownTrigger`.
- `internal/lifecycle/validator.go` — add switch case → `applyDeprecation`:
  target must be `StatusRejected`; current must be open-bucket; closed-bucket →
  error (defensive); returns `ok(..., StatusRejected, "rejected",
  TransitionMeta{ClosedReason: "deprecated"})`.

**Tests** (source §6):
- `open` / `in_review` / `re_opened` → `rejected` (ok).
- closed-bucket current → error; non-`rejected` target → error.
- `deprecation` no longer returns `"unknown trigger"`.

**Done when:** the FSM accepts and validates the deprecation transition with no side
effects (pure).

---

## Phase 3 — Risk `ClosedReason` (deprecation only)

**Goal:** rejected risks carry `closedAt` + `closedReason="deprecated"` **only** for
deprecation — every other closure stays byte-for-byte unchanged (source §4.4).

**Changes:**
- `internal/statemanager/manager.go` — extend `applyRiskTransition` to set
  `ClosedAt`/`ClosedReason` only when `cmd.Trigger == TriggerDeprecation` and
  `IsClosedBucket(result.Next)`.

**Tests** (source §6):
- Characterization: operator reject / resolve / expire / suppress risk closures
  still produce **no** `closedReason` (before/after the change).
- Deprecation rejection sets `closedAt` + `closedReason="deprecated"`.

**Done when:** the deprecation-only scoping is proven; existing closures unchanged.

---

## Phase 4 — Deprecation job (publish-only, per-org, idempotent)

**Goal:** a startup job that, for each deprecated rule across all orgs, scans active
findings and publishes one `status_changed` envelope per finding (source §4.5).

**Changes:**
- `internal/jobs/deprecation_scanner.go` — `DeprecationScanner` port + Mongo impl
  (collections `insights` / `risks`; filter
  `status in openBucket AND rule.ruleId in ruleIDs`).
- `internal/jobs/deprecation_publish.go` — envelope builders (subject
  `tenant.{id}.{insight|risk}.status_changed`; `changedBy=system:deprecation`,
  `trigger=deprecation`, `reason="This rule was deprecated on {date} because
  {reason}"`).
- `internal/jobs/processor.go` — `RunDeprecation(ctx)`: enumerate via catalog
  deprecated methods; iterate orgs via `OrgLister`; scan + publish per finding; log
  per-org counts; one org failing does not abort. Publish-only: no
  `Validator`/`StateManager`/Mongo writes (§3 *Apply path*).
- `internal/jobs/types.go` — `DeprecationScanner` interface + `JobNameDeprecation`
  const (logging/metrics only).

**Tests** (source §6):
- Scanner returns only open-bucket rows for the deprecated rule IDs.
- Envelope shape: `changedBy`, `trigger`, `reason` sentence, `entityType`, target.
- `RunDeprecation` publishes one envelope per finding per org.
- Idempotent: a second run is a no-op (rows now `rejected`).
- One org failing → run continues.

**Done when:** the job publishes correct envelopes and is idempotent; it writes no
Mongo/Validator/StateManager directly (publish-only).

---

## Phase 5 — Scheduler wiring

**Goal:** the scheduler runs `RunDeprecation` once on boot and consumes the envelopes
it publishes (source §4.6, §5).

**Changes:**
- `cmd/scheduler/scheduler.go` — construct `DeprecationScanner`; wire into
  `JobProcessor`; after `rulesService.Start` and `JobProcessor` built, call
  `RunDeprecation(ctx)` once. Not a cron job (do not add it to `RegisterDefaultJobs`,
  which is cron-only). Failure is logged, non-fatal (catalog filter still prevents
  new findings).

**Tests** (source §6):
- Integration: publish → `StatusChangedHandler` → FSM `applyDeprecation` → Mongo
  upsert `status=rejected` + risk `closedReason=deprecated` + Aerospike
  lifecycle event + audit.

**Done when:** on a scheduler boot with a deprecated rule, active findings are
rejected and audited; no new findings are produced.

---

## Phase 6 — First deprecation (worked example)

**Goal:** ship the first real deprecation using the framework (source §8, §7).

**Changes:**
- `internal/rules/anomalyIncidentRules.go` — add the 3 fields to:
  - `STANDING_PRIVILEGED_ACCESS_ON_UNOWNED_INACTIVE_IDENTITY` (~line 1040)
  - `PRIVILEGED_IDENTITY_WITHOUT_MFA` (~line 1082)
  - `DeprecatedAt` = package-level fixed `time.Time` (2026-09-22);
    `DeprecatedReason` = "Toxic-posture rules consolidated into the new
    identity-hygiene pack; superseded by …".

**Deploy:** scheduler only. `postureEventsConsumer` needs no change (ingest path;
no catalog; no `status_changed`) (source §7).

**Verify** (source §8, §6 E2E):
- No new findings for the two rules across orgs.
- Active risks for those rules → `rejected` + `closedReason=deprecated` +
  timeline comment "This rule was deprecated on 2026-09-22 because …".
- Already-closed risks untouched.
- Dashboard inactive section shows them within the ~5-min `risks_minimal` sync
  window.
- Underlying `ANOMALY_RULE_SAAS_FINDINGS_*` signal rules stay active (only the
  two risk rules are deprecated).

**Done when:** the two rules are retired in prod and verified.

---

## Phase 7 — Live E2E + close §10

**Goal:** prove the comment is visible end-to-end, then close the one open item
(source §10).

**Work:**
- Deploy a rule marked deprecated; reject an active risk.
- Call `GET /tenants/{tenantId}/risks/{identifier}/audit` and assert the returned
  `comment` equals "This rule was deprecated on {date} because {reason}".
- Use the risk's `identifier` as the `:id` (not its Mongo `_id`); for reopened
  risks they differ — an empty list means the wrong id, not a missing comment.
- Close the §10 item once the E2E passes.

**Done when:** the E2E proves the deprecation sentence is visible in the UI Audit
Logs tab for a real deprecated finding; the §10 open item is closed.

---

## Phase 8 — Steady state (future deprecations)

**Goal:** each subsequent deprecation costs 1 file / 3 lines + a deploy — no
framework work (source §9).

**Per deprecation:**
- Edit the rule's definition file (see §9.2 for risk vs insight file list).
- Add `Deprecated: true`, `DeprecatedAt: &deprecationDate`,
  `DeprecatedReason: "…"`.
- Deploy scheduler.
- Optional: a regression test for the specific high-impact rule (framework tests
  are generic, so this is optional).

`internal/rules/index.go` (aggregator) is never edited for a deprecation.
Rollback: unset the three fields and redeploy (§7); already-rejected findings
stay rejected.

**Done when:** the per-rule cost is confirmed in practice (1 file / 3 lines /
1 deploy) for at least one follow-on deprecation.

---

## Testing locally

How to verify each layer locally before pushing to dev/prod. Test targets come
from §6; the audit-store path comes from §10.

### Unit tests (fast, no external deps)

Pure core (FSM, envelope builder) is unit-testable with in-memory fakes. Run per
package:

```bash
# Catalog filter + deprecated-rule enumeration
go test ./internal/evaluationRules/...

# Lifecycle FSM: applyDeprecation, trigger known
go test ./internal/lifecycle/...

# Risk ClosedReason (deprecation only); characterization of other closures
go test ./internal/statemanager/...

# Deprecation scanner + envelope + RunDeprecation (publish-only, idempotent)
go test ./internal/jobs/...
```

Assert from §6:
- catalog excludes `Deprecated==true`; flag propagated to served defs.
- `open`/`in_review`/`re_opened` → `rejected`; closed-bucket → error;
  `deprecation` no longer returns `"unknown trigger"`.
- `applyRiskTransition` sets `closedReason="deprecated"` only for
  `trigger=deprecation`; other closures unchanged.
- scanner returns only open-bucket rows; envelope carries `changedBy=
  system:deprecation`, `trigger=deprecation`, the sentence; `RunDeprecation`
  publishes one envelope per finding; a second run is a no-op; one org failing
  does not abort.

### Integration tests (real datastore contracts)

Need local Mongo + ClickHouse + NATS. From the local env
(`unosecur-entities/.env`): Mongo at `mongodb://localhost:27017/unosecur`,
ClickHouse at `localhost:8123` (user `default`, password `clickhouse`).

```bash
go test -tags=integration ./internal/jobs/...      # publish -> consume -> rejected persisted
go test -tags=integration ./internal/statemanager/... # status=rejected + closedReason persisted
```

Assert from §6:
- `status=rejected` persisted to Mongo `risks`/`insights`.
- risk `closedReason=deprecated` persisted (deprecation only).
- audit comment reaches the audit path as `event_json.comment`.

### Verifying the audit comment in ClickHouse (the §10 path)

The durable comment lives only in ClickHouse `unosecur_events.event_json.comment`,
keyed by `source_event_id` = the risk's `identifier` (not its Mongo `_id`). After
a local deprecation run, verify the row:

```sql
SELECT
    event_name,
    event_timestamp,
    source_event_id,
    JSONExtractString(toString(event_json), 'comment')   AS comment,
    JSONExtractString(toString(event_json), 'changedBy') AS changed_by,
    JSONExtractString(toString(event_json), 'trigger')   AS trigger
FROM unosecur_organization_<orgId>.unosecur_events FINAL
WHERE event_category = 'risk'
  AND source_event_id = '<risk-identifier>'
ORDER BY event_timestamp DESC
LIMIT 100
```

Expect a row with:
- `comment` = `This rule was deprecated on {date} because {reason}`
- `changed_by` = `system:deprecation`
- `trigger` = `deprecation`

Notes:
- `<orgId>` is the organization id (the per-tenant DB suffix,
  `unosecur_organization_{orgId}`).
- `<risk-identifier>` is the risk's `identifier` field (a UUID), **not** its Mongo
  `_id` and not the resource name — the two differ for reopened risks.
- `unosecur_events` is `ReplacingMergeTree`; read with `FINAL`. A row written
  seconds ago can be skipped by the `source_event_id` bloom index until parts
  merge — if a `source_event_id` filter returns empty, filter by `event_name`
  + `comment` instead to confirm the row exists.
- Local ClickHouse (from `copy_uno_entities.sh`) only copies `uno_entities` and
  `provider_identity`; `unosecur_events` is not copied locally, so this query
  runs against dev/prod ClickHouse, or a local `unosecur_events` table must be
  created first.

### Mongo check (document state, no sentence)

```js
db.risks.findOne(
  { identifier: "<risk-identifier>" },
  { status: 1, closedReason: 1, closedAt: 1, statusChangedBy: 1, identifier: 1 }
)
```

Expect `status: "rejected"`, `closedReason: "deprecated"`, `closedAt` set,
`statusChangedBy: "system:deprecation"`. There is **no** `comment` field on the
risk document — the sentence lives only in ClickHouse.

### Idempotency check (local)

Restart the scheduler (so `RunDeprecation` runs again). Confirm:
- the open-bucket scanner filter returns no rows for the deprecated rule (rows are
  now `rejected`);
- no new `status_changed` envelopes are published;
- no new `event_json.comment` rows appear in `unosecur_events` for that
  `source_event_id`.

### End-to-end (local, before dev)

Source §6 E2E: deploy with a rule marked deprecated → the existing active risk
appears in the inactive/rejected section with the timeline comment; new events
for that rule produce no new findings. Run this against a local scheduler + local
Mongo/ClickHouse/NATS before pushing to dev.

---

*Derived from `docs/features/rule-deprecation-workflow.md` (source of truth).*

