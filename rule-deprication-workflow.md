# Rule Deprecation Workflow

## 1. Goal

A deployment-gated workflow to retire (deprecate) a detection rule across all orgs:

1. The rule engine stops loading the deprecated rule (no new findings).
2. All **active** findings (insights + risks) for that rule move to `rejected`, by the system.
3. The timeline shows the system-driven transition with comment:
   `This rule was deprecated on {date} because {reason}`.

Deprecation is not customer-triggerable in this phase — it requires a code change + deploy.

## Flow at a glance

```
 ┌──────────────────────────────────────────────────────────────────┐
 │ 1. CODE CHANGE (deploy-gated)                                    │
 │    internal/rules/*.go  →  set Deprecated / DeprecatedAt /        │
 │    DeprecatedReason on the retired rule                           │
 └───────────────────────────────┬──────────────────────────────────┘
                                 ▼
 ┌──────────────────────────────────────────────────────────────────┐
 │ 2. DEPLOY scheduler (runs RunDeprecation + consumes status_changed)  │
 └───────────────────────────────┬──────────────────────────────────┘
                                 ▼
 ┌──────────────────────────────────────────────────────────────────┐
 │ 3. CATALOG FILTER (immediate, from boot)                          │
 │    AllInsightRules() / AllRiskRules() skip Deprecated==true        │
 │    → evaluators never receive the rule → NO new findings, any org   │
 └───────────────────────────────┬──────────────────────────────────┘
                                 ▼
 ┌──────────────────────────────────────────────────────────────────┐
 │ 4. RunDeprecation (startup one-shot, idempotent)                  │
 │    a. enumerate deprecated rules + their At/Reason from catalog   │
 │    b. for each org (paged OrgLister):                              │
 │         scan insights + risks where status ∈ openBucket AND        │
 │           rule.ruleId ∈ deprecatedIDs                              │
 │         publish one tenant.{id}.{insight|risk}.status_changed       │
 │           per finding (changedBy=system:deprecation,               │
 │           trigger=deprecation, reason="This rule was deprecated    │
 │           on {date} because {reason}")                              │
 │    c. one org failing does not abort the run                       │
 └───────────────────────────────┬──────────────────────────────────┘
                                 ▼
 ┌──────────────────────────────────────────────────────────────────┐
 │ 5. STATUS_CHANGED CONSUMER (scheduler router, unchanged)         │
 │    StatusChangedHandler → FSM applyDeprecation (openBucket →     │
 │      rejected) → applyRiskTransition / applyInsightTransition     │
 │         risk: ClosedAt + ClosedReason=deprecated (deprecation    │
 │              only)                                                │
 │    → Mongo upsert (status=rejected)                              │
 │    → Aerospike lifecycleEvents (system transition; audit comment   │
 │           carried via reason) → audit.Publish                      │
 └───────────────────────────────┬──────────────────────────────────┘
                                 ▼
 ┌──────────────────────────────────────────────────────────────────┐
 │ 6. DASHBOARD (eventual)                                            │
 │    inactive/rejected section reads ClickHouse risks_minimal,       │
 │    refreshed on the 5-min sync tick → rejected risks appear there  │
 └──────────────────────────────────────────────────────────────────┘
```

Idempotent: a re-run (e.g. binary restart) finds no open-bucket rows for the rule
(they are now `rejected`), so it is a no-op. Already-closed findings are never touched.

Rollback: unset the three fields and redeploy — the rule resumes evaluation; already
rejected findings stay rejected (history is not rewritten).

## 2. Scope

In:
- `Deprecated` / `DeprecatedAt` / `DeprecatedReason` on `models.SecurityRule`.
- Catalog-level exclusion of deprecated rules from evaluation.
- New `TriggerDeprecation` (open-bucket → rejected).
- `ClosedAt` / `ClosedReason` on risk docs for deprecation rejections only (§4.4).
- Publish-only, per-org, idempotent startup job.
- Audit comment via the existing `status_changed` `reason` field.

Out: customer dashboard toggle; `rules:invalidate` hot cache; Redis idempotency
marker; throttling; per-tenant overlays; rejecting already-closed findings.

## 3. Decisions (locked)

| Decision | Choice |
|---|---|
| Source of truth | `Deprecated`/`DeprecatedAt`/`DeprecatedReason` on `models.SecurityRule`, set in `internal/rules/*.go`; deploy-gated |
| Entities rejected | Both insights and risks |
| Scope of "active" | Open-bucket only: `open`, `in_review`, `re_opened` |
| Lifecycle trigger | New `TriggerDeprecation` (system) |
| Apply path | Job is publish-only — it emits `status_changed` envelopes and writes nothing itself; the existing status_changed consumer (scheduler router) applies `rejected` via the FSM |
| Run mode | One-shot job on `JobProcessor` at boot (not a cron job); idempotent — mirrors `RunExpiry` |
| `statusChangedBy` | `system:deprecation` |
| `closedReason` on document | `deprecated`; insights via existing path, risks via new deprecation-only fix (§4.4) |
| Audit comment | Rides existing `status_changed` `reason` field → audit path (no new field); UI reads it from ClickHouse `unosecur_events` via `GET /tenants/:tenantId/risks/:id/audit` (§10) |
| `DeprecatedReason` / `DeprecatedAt` | Free-text / explicit date on the rule (not the job wall-clock) |
| Visibility | Deprecated rules remain visible, marked deprecated; findings move to inactive section |
| Catalog filter location | `PlatformCatalog.AllInsightRules` / `AllRiskRules` (global) |

## 4. Design

### 4.1 Deprecation flag on rules

Add to `models.SecurityRule` (`internal/models/securityRule.go`):

```go
Deprecated       bool       `json:"deprecated" bson:"deprecated,omitempty"`
DeprecatedAt     *time.Time `json:"deprecatedAt,omitempty" bson:"deprecatedAt,omitempty"`
DeprecatedReason string     `json:"deprecatedReason,omitempty" bson:"deprecatedReason,omitempty"`
```

Set on the rule's definition in `internal/rules/*.go`. No runtime writer.
`DeprecatedAt` is an explicit date so the audit sentence is deterministic.

### 4.2 Catalog filter

In `internal/evaluationRules/platform_catalog.go`, skip `Deprecated` defs in
`AllInsightRules()` / `AllRiskRules()` (`if r.Deprecated { continue }`). `mergeTenant`
then never serves them, so evaluators never receive deprecated rules — no new findings,
for any tenant. The per-tenant `RuleOverlay.Rejected` seam stays untouched for the
future dashboard.

### 4.3 Lifecycle FSM trigger

`internal/lifecycle/types.go`: add `TriggerDeprecation = "deprecation"`, extend
`isKnownTrigger`. `internal/lifecycle/validator.go`: add a switch case and
`applyDeprecation`:

- target must be `StatusRejected`.
- current must be open-bucket (`open` / `in_review` / `re_opened`).
- closed-bucket current → error (defensive only; scanner guarantees open-bucket, so
  unreachable in practice).
- returns `ok(..., StatusRejected, "rejected", TransitionMeta{ClosedReason: "deprecated"})`.

### 4.4 Risk `ClosedReason` (deprecation only)

`applyRiskTransition` (`internal/statemanager/manager.go`) sets no `ClosedAt`/
`ClosedReason` today. Extend it to set them **only when `cmd.Trigger == TriggerDeprecation`**
and `IsClosedBucket(result.Next)`:

```go
if cmd.Trigger == TriggerDeprecation && IsClosedBucket(result.Next) {
    changedAt := risk.StatusChangedAt
    risk.ClosedAt = &changedAt
    if result.Meta.ClosedReason != "" {
        risk.ClosedReason = &result.Meta.ClosedReason
    }
}
```

Surgical and additive: only deprecation rejections get `closedAt` +
`closedReason = "deprecated"`; operator/resolve/expire/suppress risk closures stay
byte-for-byte unchanged. Already-closed risks are not backfilled (history unchanged).
Characterization test: existing closures still produce no `closedReason`.

### 4.5 Deprecation job

`RunDeprecation(ctx)` is a one-shot job on `JobProcessor` (like `RunExpiry`), not a cron
job — it runs once at scheduler boot (§4.6). It mirrors the expiry job trio
(`internal/jobs/mongo_scanner.go`, `expiry_publish.go`, `processor.go`). It is
publish-only: it emits `status_changed` envelopes and performs no
`Validator`/`StateManager`/Mongo writes; the existing status_changed consumer applies
`rejected` via the FSM.

Scanner (`internal/jobs/deprecation_scanner.go`), per org, collections `insights` /
`risks`:

```go
bson.M{"status": bson.M{"$in": openBucketStatuses()}, "rule.ruleId": bson.M{"$in": ruleIDs}}
```

Envelope (`internal/jobs/deprecation_publish.go`), subject
`tenant.{id}.risk.status_changed` (or `.insight.`):

```go
payload := map[string]any{
    "entityType": string(lifecycle.EntityTypeRisk), // or EntityTypeInsight
    "previous":   map[string]any{"status": risk.Status},
    "target":     map[string]any{"status": string(lifecycle.StatusRejected)},
    "changedBy":  "system:deprecation",
    "reason": fmt.Sprintf("This rule was deprecated on %s because %s",
        rule.DeprecatedAt.Format("2006-01-02"), rule.DeprecatedReason),
    "trigger": string(lifecycle.TriggerDeprecation),
    "risk":    risk, // or "insight": insight
}
```

`reason` carries the audit sentence (the consumer already threads `reason` through the
audit path, so no consumer/cmd/payload changes). `closedReason` is not in the
envelope — derived by the FSM.

`RunDeprecation(ctx)` on `JobProcessor`: enumerate deprecated rules via
`PlatformCatalog.DeprecatedInsightRules()` / `DeprecatedRiskRules()` — catalog methods
that return `RuleID` + `DeprecatedAt` + `DeprecatedReason` (read off
`models.SecurityRule`, not the slim served defs), built in the same load pass that
`AllInsightRules()` / `AllRiskRules()` use to skip deprecated defs. The job depends on
the catalog, not on `rules.GetSignalRules()` / `GetIncidentRules()`. Then iterate
orgs via `OrgLister`; scan active findings per rule; publish one envelope per finding;
log per-org counts; one org failing does not abort. Idempotent: rejected rows leave
the open-bucket filter, so re-runs are no-ops.

### 4.6 Startup invocation

`cmd/scheduler/scheduler.go`, after `rulesService.Start` and `JobProcessor` built:

```go
if err := jobProcessor.RunDeprecation(ctx); err != nil {
    log.Errorf("deprecation job: %v", err)
}
```

Not a cron job. Failure is logged, non-fatal (catalog filter still prevents new findings).

## 5. Files touched

New: `internal/jobs/deprecation_scanner.go`, `deprecation_publish.go`, and their
unit tests (`deprecation_scanner_test.go`, `deprecation_publish_test.go`,
`processor_deprecation_test.go`).

Modified:
- `internal/models/securityRule.go` — add 3 fields.
- `internal/evaluationRules/platform_catalog.go`, `types.go`, `merge.go` — skip +
  propagate `Deprecated`; add `DeprecatedInsightRules()` / `DeprecatedRiskRules()`
  (return `RuleID` + `DeprecatedAt` + `DeprecatedReason`).
- `internal/lifecycle/types.go`, `validator.go` — `TriggerDeprecation` + `applyDeprecation`.
- `internal/statemanager/manager.go` — `applyRiskTransition` (§4.4).
- `internal/jobs/processor.go`, `types.go` — `RunDeprecation` + `DeprecationScanner`.
- `cmd/scheduler/scheduler.go` — wire scanner + startup call.

No changes to: `internal/router/status_handler.go`,
`internal/statemanager/types.go`, `internal/pec/*`, `internal/jobs/register.go`
(consumer, cmd, PEC, cron all reused). No Mongo migration.

## 6. Tests & traceability

Tests are written after implementation.

| Acceptance criterion | Test | Code |
|---|---|---|
| No new findings for deprecated rule | unit: catalog filter excludes `Deprecated==true`; flag propagated to served rules | `platform_catalog.go` |
| Active insights + risks → rejected | unit: `RunDeprecation` + FSM `applyDeprecation` (open/in_review/re_opened → rejected; closed-bucket → error; non-rejected target → error); integration: `status=rejected` persisted | `deprecation_scanner.go`, `deprecation_publish.go`, `processor.go`, `validator.go` |
| System-driven transition | unit: `changedBy=system:deprecation`, `trigger=deprecation` | `deprecation_publish.go`, `validator.go` |
| `closedReason=deprecated` on risks | unit+integration: `applyRiskTransition` sets it only for `trigger=deprecation`; characterization asserts other closures unchanged | `manager.go` §4.4 |
| Timeline audit comment | integration: audit comment == "This rule was deprecated on {date} because {reason}", verified as `event_json.comment` in ClickHouse `unosecur_events` (§10) | `deprecation_publish.go` `reason` |
| Idempotent re-run | unit+integration: open-bucket filter yields no rows once rejected | scanner filter |
| Deploy-gated (no runtime writer) | — | `internal/rules/*.go` only |
| Trigger known | unit: `deprecation` no longer returns `"unknown trigger"` | `types.go`, `validator.go` |

E2E: deploy with a rule marked deprecated → existing active risk appears in the
inactive/rejected section with the timeline comment; new events for that rule produce
no new findings.

## 7. Rollout / rollback

1. Set `Deprecated`/`DeprecatedAt`/`DeprecatedReason` on the retired rule in
   `internal/rules/*.go`.
2. Deploy `scheduler`. It both runs `RunDeprecation` and consumes the
   `*.status_changed` envelopes it publishes (via its router's `StatusChangedHandler`
   → FSM). `postureEventsConsumer` is the ingest path (insights/risks/evidence →
   Mongo/ClickHouse); it does not load the rule catalog and does not consume
   `status_changed`, so it needs no change for this feature.
3. On startup, `RunDeprecation` rejects active findings across all orgs and emits
   timeline audit events; the catalog filter prevents new findings from deploy on.

Dashboard inactive section reads from ClickHouse `risks_minimal`, which updates on the
`risks_minimal` sync tick (default 5 min), so rejected risks appear there within that
window. Mongo/Aerospike/timeline update on consume.

Rollback: unset the three fields and redeploy. Already-rejected findings stay rejected
(history not rewritten); the rule resumes evaluation for new findings.

## 8. Worked example — deprecating two toxic-posture rules

Both are risk rules in `internal/rules/anomalyIncidentRules.go` (`AnomalyIncidentRules`
set); `RuleID` == `Name` (string, not UUID):

- `STANDING_PRIVILEGED_ACCESS_ON_UNOWNED_INACTIVE_IDENTITY` — `anomalyIncidentRules.go:1040`
- `PRIVILEGED_IDENTITY_WITHOUT_MFA` — `anomalyIncidentRules.go:1082`

The only code change — add the three fields to each rule literal (shown once; identical
for the second):

```go
{
    Name:             "STANDING_PRIVILEGED_ACCESS_ON_UNOWNED_INACTIVE_IDENTITY",
    Title:            "Standing Privileged Access on Unowned / Inactive Identity (Toxic Posture)",
    RuleID:           "STANDING_PRIVILEGED_ACCESS_ON_UNOWNED_INACTIVE_IDENTITY",
    // ... existing fields ...
    Deprecated:       true,
    DeprecatedAt:     &deprecationDate, // package-level fixed time.Time, 2026-09-22
    DeprecatedReason: "Toxic-posture rules consolidated into the new identity-hygiene pack; superseded by ...",
},
```

On deploy, `RunDeprecation` scans per org:

```go
bson.M{
    "status":      bson.M{"$in": []string{"open", "in_review", "re_opened"}},
    "rule.ruleId": bson.M{"$in": []string{
        "STANDING_PRIVILEGED_ACCESS_ON_UNOWNED_INACTIVE_IDENTITY",
        "PRIVILEGED_IDENTITY_WITHOUT_MFA",
    }},
}
```

and publishes one `tenant.{id}.risk.status_changed` per matching risk; the
scheduler's status_changed consumer applies `rejected` + `closedReason=deprecated` +
the timeline comment. Already-closed risks are left untouched.

Scope note: both are toxic-combination **risk** rules built over underlying
`ANOMALY_RULE_SAAS_FINDINGS_*` **signal** rules. Deprecating the risk rule stops the
risk; the signal rules stay active and keep producing insights. This deprecates only
the two risk rules, not the signals.

## 9. Future deprecations (after the framework is built)

The framework is a one-time build. Each subsequent deprecation is rule-agnostic —
catalog filter, job, FSM, consumer, and audit path all key off the `Deprecated` flag
generically, so they need **no** changes.

### 9.1 Per-deprecation cost

| Item | Cost |
|---|---|
| Files edited | 1 — the rule's definition file |
| Lines added | 3 — `Deprecated`, `DeprecatedAt`, `DeprecatedReason` on that one rule |
| Framework / job / FSM / consumer changes | 0 |
| Deploy | 1 (required — that is the gate) |

### 9.2 Which file to edit

- **Risk (incident) rule** → `anomalyIncidentRules.go`, `incidentRules.go`,
  `complianceIncidentRules.go`, `azuregcpComplianceIncidentRules.go`,
  `oktaIncidentRules.go`, or `oneloginIncidentRules.go`.
- **Insight (signal) rule** → `sigmaRules.go`, `customRules.go`,
  `awsComplianceRules.go`, `azureComplianceRules.go`, `gcpComplianceRules.go`, or
  `threatRules.go`.

`internal/rules/index.go` is the aggregator (`GetSignalRules` / `GetIncidentRules`);
never edited for a deprecation. The framework operates on the aggregated
`[]models.SecurityRule`, so the source file is irrelevant — the same 3-field edit
works regardless of which file the rule lives in.

Optional: a regression test for the specific rule (not required; framework tests are
generic). Rollback: see §7.

## 10. Confirmed audit path + open E2E

1. **Timeline source store**: the store feeding the UI per-finding "Audit Logs"
   tab is **confirmed by code** to be ClickHouse `unosecur_events` (per-tenant DB
   `unosecur_organization_{tenantId}`), read via
   `GET /tenants/:tenantId/risks/:id/audit` →
   `JSONExtractString(event_json, 'comment')` (`clickHouseAuditEventRepository.ts`).
   Rows are keyed by `source_event_id` = the risk's `identifier` (lineage key),
   **not** its Mongo `_id` — the two differ for reopened risks, so the `:id` in the
   URL must be the `identifier` or the audit list returns empty. The deprecation
   `reason` reaches this path as `event_json.comment` via the existing
   `status_changed` → audit pipeline (`audit_sink.go` → `audit_builder.go`).
   **Open part**: live E2E — deploy a rule marked deprecated, reject an active
   risk, and assert the sentence `This rule was deprecated on {date} because
   {reason}` renders in the UI Audit Logs tab (using the risk's `identifier`
   as `:id`). Until that passes, the end-to-end visibility is unverified.

## 11. Future extension (dashboard enable/disable)

The dashboard toggle will deprecate/enable a rule per tenant without a deploy by
writing a `RuleOverlay{Rejected: true}` for that tenant. `mergeTenant` already skips
`overlay.Rejected` rules, so no evaluator change is needed. The deploy-gated
`Deprecated` flag (platform-wide) and the per-tenant overlay (dashboard) are
independent seams: a rule is served only if it is not platform-deprecated AND not
tenant-overlay-rejected.


# Requirements — Rule Deprecation Workflow


## Problem statement

A deployment-gated workflow to retire (deprecate) a detection rule across all orgs. When a rule is retired or set deprecated:

1. The rule engine stops loading the deprecated rule (no new findings).
2. All **active** findings (insights + risks) for that rule move to `rejected`, by the system.
3. The timeline shows the system-driven transition with the comment `This rule was deprecated on {date} because {reason}`.

Deprecation is not customer-triggerable in this phase — it requires a code change + deployment.

## In scope

- `Deprecated` / `DeprecatedAt` / `DeprecatedReason` on `models.SecurityRule`.
- Catalog-level exclusion of deprecated rules from evaluation.
- New `TriggerDeprecation` (open-bucket → `rejected`).
- `ClosedAt` / `ClosedReason` on risk docs for deprecation rejections only.
- One-shot job on `JobProcessor` (`RunDeprecation`): publish-only, per-org, idempotent — mirrors `RunExpiry`, not a cron; runs once at scheduler boot.
- Audit comment via the existing `status_changed` `reason` field.

## Out of scope

- Customer dashboard toggle.
- `rules:invalidate` hot cache.
- Redis idempotency marker.
- Throttling.
- Per-tenant overlays.
- Rejecting already-closed findings.

## Standardization / constraints

- Multi-tenant: the deprecation job runs across all orgs via a paged `OrgLister`; one org failing does not abort the run.
- Source of truth is `Deprecated` / `DeprecatedAt` / `DeprecatedReason` on `models.SecurityRule`, set in `internal/rules/*.go`; deploy-gated, no runtime writer.
- Scope of "active" is the open-bucket only: `open`, `in_review`, `re_opened`. Already-closed findings (suppressed / expired / resolved) are never touched.
- `statusChangedBy` is `system:deprecation`; `closedReason` on the document is `deprecated`.
- Rejection is applied by the existing status_changed consumer (`StatusChangedHandler` in the scheduler router), not by the job: the job only scans and publishes `status_changed` envelopes; the consumer runs the FSM and writes `rejected` to Mongo + the timeline/audit. The job performs no `Validator`/`StateManager`/Mongo writes (per the existing `JobProcessor` invariant).
- No Mongo migration; no changes to the status_changed consumer, `postureEventsConsumer`, or cron registration (all reused).
- The dashboard inactive/rejected section reads ClickHouse `risks_minimal`, refreshed on the 5-min sync tick; Mongo / Aerospike / timeline update on consume.

## Affected services / repos

- `uno-detect` (`apps/uno-detect`) — all code changes live here (model, catalog, lifecycle FSM, state manager, jobs, scheduler).

## Confirmed — audit display path

- The deprecation `reason` reaches the UI "Audit Logs" tab as `event_json.comment` in ClickHouse `unosecur_events` (per-tenant DB `unosecur_organization_{tenantId}`), read via `GET /tenants/:tenantId/risks/:id/audit` → `JSONExtractString(event_json, 'comment')`.
- Rows are keyed by `source_event_id` = the risk's `identifier` (lineage key), **not** its Mongo `_id`; the two differ for reopened risks, so pass the `identifier` as `:id` or the audit list returns empty.
- Remaining: live E2E to confirm the sentence renders for a real deprecated finding.



# Acceptance Criteria — Rule Deprecation Workflow

> Each criterion maps to at least one automated test (see `.cursor/rules/automation-testing.mdc`).
> We are changing one rule here, that is Implementation is done first,and then the tests are written


## AC-1: No new findings for a deprecated rule

- **Given** a rule is marked `Deprecated` in `internal/rules/*.go` and deployed
- **When** the scheduler boots and evaluators load the catalog
- **Then** `AllInsightRules()` / `AllRiskRules()` skip the deprecated rule, so no evaluator receives it and no new findings are produced for any org
- **Test refs:** unit — catalog filter excludes `Deprecated==true`; flag propagated to served rules (`platform_catalog.go`)

## AC-2: Active insights and risks move to rejected

- **Given** a deprecated rule has active findings (status ∈ {`open`, `in_review`, `re_opened`}) for an org
- **When** `RunDeprecation` runs on scheduler startup
- **Then** the job (publish-only) emits one `tenant.{id}.{insight|risk}.status_changed` envelope per finding and writes nothing itself; the status_changed consumer (`StatusChangedHandler`) applies `rejected` via `applyDeprecation` (`open` / `in_review` / `re_opened` → `rejected`)
- **Test refs:** unit — `RunDeprecation` + FSM `applyDeprecation` (`deprecation_scanner.go`, `deprecation_publish.go`, `processor.go`, `validator.go`); integration — `status=rejected` persisted

## AC-3: System-driven transition

- **Given** a finding is rejected by deprecation
- **Then** the envelope carries `changedBy=system:deprecation` and `trigger=deprecation`
- **Test refs:** unit — `deprecation_publish.go`, `validator.go`

## AC-4: closedReason=deprecated on risks (deprecation only)

- **Given** a risk is rejected via `trigger=deprecation`
- **Then** `applyRiskTransition` sets `ClosedAt` and `ClosedReason=deprecated`
- **And** operator / resolve / expire / suppress risk closures produce no `closedReason` (unchanged)
- **Test refs:** unit + integration — `manager.go` (§4.4); characterization asserts other closures unchanged

## AC-5: Timeline audit comment

- **Given** a finding is rejected by deprecation
- **Then** the timeline shows the system-driven transition with the comment `This rule was deprecated on {date} because {reason}`, carried via the `status_changed` `reason` field
- **Test refs:** integration — audit comment equals the sentence; verify `event_json.comment` in ClickHouse `unosecur_events` (UI reads via `JSONExtractString(event_json, 'comment')`); live E2E per §10 (store confirmed by code; only the end-to-end render is unverified)

## AC-6: Idempotent re-run

- **Given** `RunDeprecation` already ran and the rule's active findings are now `rejected`
- **When** the scheduler restarts and `RunDeprecation` runs again
- **Then** the open-bucket filter yields no rows for the rule, so the re-run is a no-op; already-closed findings are never touched
- **Test refs:** unit + integration — open-bucket filter yields no rows once rejected (scanner filter)

## AC-7: Trigger is known

- **Given** the `deprecation` trigger is sent through the FSM
- **Then** it is recognized (no longer returns `"unknown trigger"`)
- **Test refs:** unit — `types.go`, `validator.go`

## AC-8: Deploy-gated, no runtime writer

- **Given** a rule needs to be deprecated
- **Then** the only way to set `Deprecated` is a code change in `internal/rules/*.go` plus a deploy; there is no runtime writer
- **Test refs:** — (`internal/rules/*.go` only)

## AC-9: Deprecation job is publish-only and org-resilient

- **Given** `RunDeprecation` runs at scheduler boot as a one-shot job on `JobProcessor` (not a cron)
- **When** it scans per org via `OrgLister` and publishes one `status_changed` envelope per open-bucket finding
- **Then** it performs no Mongo / FSM / StateManager writes directly; one org failing does not abort the run; per-org counts are logged; a restart re-run is a no-op
- **Test refs:** unit — `deprecation_scanner.go`, `deprecation_publish.go`, `processor.go`

## Non-functional criteria

- Performance: one-shot job (not a cron), non-fatal; failure is logged and does not block boot (catalog filter still prevents new findings).
- Security: system-driven transition; `changedBy=system:deprecation`.
- Tenancy isolation: per-org paged scan; one org failing does not abort the run; no cross-tenant access.


