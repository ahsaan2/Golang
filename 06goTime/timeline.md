# Global Timeline — Backend API Changes

The new Global Timeline UI adds status badges, detection/reopen copy, row actions (change status, create ticket, remediate), an identities filter, and type counts. This document lists every field and parameter the backend must add or populate. Custom date/time does **not** need a new parameter — `startDate` and `endDate` already exist.

Row actions are **existing APIs**, not new timeline writes. Once the timeline payload returns the required keys, the frontend calls the same endpoints the risks & insights drawer already uses.

---

can we use the same api's reused or do we need to create a new one for status
Most latest status



## 1. Missing fields on the list card

**Endpoint:** `GET /api/event-timeline/tenant/{tenantId}/events`. [done -> risks / insights ]
**Schema:** `EventTimelineEvent`

The spec already declares these properties but the **backend does not return them**. `mapApiEventToTimelineEntry` on the frontend never receives them.

| Design field | Where it shows | Type |
|---|---|---|
| `status` | Risk & insight cards, second line (Open, In review, …) | `string` |. (current status; not the transations)
| `reopen_count` | Same line, when status is "reopened" → "Reopened 1×" | `integer` |
| `detected_by` | Card footer → "Detected by Unosecur" | `string` |
| `reopened_by` | Footer instead of "detected by" when reopened (email) | `string` |   (blank for operator)
 `identifier` | Not visible. Required to open the Audit Logs tab | `string` |
| `insight_id` (or `issue_id`) | Not visible. Required for the status PATCH | `string` |
| `available_transitions` | Drives which status-change actions are enabled | `string[]` |  (open state: )



status change : from --> to (for all the audit entries) (if from present use, else handle gracefully)
status feild
Which identity created this ticket (email)
Need to check for the comment
ticket created && ticket linked


SELECT
    event_uno_id,
    event_name_lower,
    event_timestamp,
    source_event_id,
    externalTickets
    JSONExtractString(toString(event_json), 'from')          AS from_status,
    JSONExtractString(toString(event_json), 'to')            AS to_status,
    JSONExtractString(toString(event_json), 'changedBy')      AS changed_by,
    JSONExtractString(toString(event_json), 'changedById')    AS changed_by_id,
    JSONExtractString(toString(event_json), 'trigger')         AS trigger,
    JSONExtractString(toString(event_json), 'comment')        AS comment,
    JSONExtractRaw(toString(event_json), 'externalTickets')   AS external_tickets
FROM unosecur_organization_61dd03df814a7c1b12b37a5d.unosecur_events
WHERE event_name_lower = 'risk.resolved'
  AND event_timestamp >= toDateTime64('2026-10-09 09:40:00', 3, 'UTC')
  AND event_timestamp <= toDateTime64('2026-10-09 10:00:00', 3, 'UTC')
  AND JSONExtractString(toString(event_json), 'comment') = 'check the comment in audit log'
ORDER BY event_timestamp DESC
LIMIT 10;


SELECT
    event_uno_id,
    event_name_lower,
    event_timestamp,
    source_event_id,
    JSONExtractRaw(toString(event_json), 'externalTickets')   AS external_tickets
   FROM unosecur_organization_61dd03df814a7c1b12b37a5d.unosecur_events
    WHERE event_name_lower = 'risk.resolved'
 
ORDER BY event_timestamp DESC
LIMIT 10;


external ticket or interal ticket
creat


SELECT
  event_name_lower,
  event_timestamp,
  JSONExtractString(assumeNotNull(event_json), 'changedBy') AS created_by,
  JSONExtractArrayRaw(assumeNotNull(event_json), 'externalTickets') AS tickets
FROM unosecur_organization_61dd03df814a7c1b12b37a5d.unosecur_events
WHERE event_uno_id = '17d14cbf-f360-54df-9349-d3516823b1a8'
LIMIT 20;


linked_tickets->

> **Event-type cards** drop status and the three action buttons. They still need the `detected_by` footer.

---




## 2. Same fields missing on related endpoints

### 2a. Event detail (drawer header)

**Endpoint:** `GET /api/event-timeline/tenant/{tenantId}/events/{eventId}`  ***NOT USED currently. {fallback api}**
**Schema:** `GetEventTimelineEventDetailsResponseData`

Add the same fields listed above so the drawer header can show the status badge ("In review") and the audit tab can be opened.

| Field | Purpose |
|---|---|
| `status` | Drawer header status badge |
| `reopen_count` | "Reopened 1×" label |
| `detected_by` | Footer copy |
| `reopened_by` | Footer copy when reopened |
| `identifier` | Required to fetch audit logs |
| `insight_id` / `issue_id` | Required for status PATCH |
| `available_transitions` | Status action buttons |
| `linked_tickets` | Ticket button state |
| `status_changed_by` | Audit context |
| `status_changed_at` | Audit context |

### 2b. Contributing insights (Insights tab rows)

**Endpoint:** `GET /api/event-timeline/tenant/{tenantId}/events/{eventId}/contributing-insights` [ Done ]
**Schema:** `EventTimelineContributingItem`

These rows render with the same card component (TimelineActivityCard → RiskInsightCardBody) and need the same operator fields for the action buttons:

| Field | Purpose |
|---|---|
| `status` | Status badge | (P). 
| `reopen_count` | "Reopened N×" |   ******** (operator cannot open the insight) . 
| `detected_by` | Footer copy |   'unosecur'
| `reopened_by` | Footer copy |        ***
| `status_changed_by` | "Reopened by: email" |   is a polymorphich action string, not a clean "email". The operator path docs put the email in 'statusChangedBy'. , the detection-path docs put a 'system name' in statusChangedBy. 
| `status_changed_at` | Timestamp context |   (P)
| `identifier` | Audit tab key |  (P)
| `insight_id` / `issue_id` | Status PATCH key |  (_id == uno_id)
| `available_transitions` | Which actions are enabled | same as api 1
<!-- | `linked_tickets` | Ticket button state | --> { not required here}

Date is coming from mongodb,  pending  linked_tickets 

### 2c. Contributing events    **OPEN**

**Endpoint:** `GET /api/event-timeline/tenant/{tenantId}/events/{eventId}/contributing-events`  ((API only for the insights))
**Schema:** `EventTimelineContributingEvent`


 ****for contributing events, we don't have these feilds, so they will be always null***


Only needed if these rows are rendered as the same card with actions. Currently they are. Same fields as 2b apply:

`status`, `reopen_count`, `detected_by`, `reopened_by`, `status_changed_by`, `status_changed_at`, `identifier`, `insight_id`/`issue_id`, `available_transitions`, `linked_tickets`,.

> The **Audit Logs tab** does **not** use the contributing-events endpoint.

---

## 3. Row actions use existing APIs (no new writes)

Once a timeline item returns `identifier`, `insightId`/`issueId`, `status`, and `availableTransitions`, the frontend calls:


risk/ id (will give us identifier, and from identifier we get audit)

| Action | API | Key used |
|---|---|---|
| Change status | `PATCH /api/tenants/{tenantId}/{risks\|insights}/{insightId}/status` | `insightId` or `issueId` |
| Audit Logs tab | `GET /api/tenants/{tenantId}/{risks\|insights}/{identifier}/audit` | `identifier` |
| Create ticket | Existing ticketing flow | `PrincipalRow` built from timeline entry |
| Remediate | Existing remediation drawer (gated by `issueDetails.remediate`) | `PrincipalRow` |

The audit response already has `from-status`, `to-status`, `comment`, `actor`, `timestamp`, and `ticket links`. The "1" badges and "See more" are derived client-side. **The timeline drawer cannot call audit today because the timeline payload has no `identifier`.**


id": "0b18e832-a0a0-5ebd-ad63-605b8172c3b1",

source_event_id == identifier == _id already returned for the audit
---

## 4. Filters endpoint changes

**Endpoint:** `GET /api/event-timeline/tenant/{tenantId}/filters`
**Schema:** `GetEventTimelineFiltersResponseData`

Current response returns `sources`, `event_types`, `entity_types` (value + label), and `severities`. Missing: counts, identities, provider type for integration icons.

| Design control | What to add to the response | Notes |
|---|---|---|
| **Type counts** — "Users (120), NHIs (251), AI Agents (21), Resources (2)" | Add `count` to each `entity_types` item. Labels should match the four groups. | `entityType` query param already exists on the list endpoint. No new param needed. |

(Count should come as: all-time or date-scoped ??)

| **Integrations with icon** | Add `providerType` (and optionally `providerId`) next to each source. Today `sources` items are objects but `providerType` is not always populated. | `sources` and `tenantProviderIdentityId` query params already exist. |
| **Identities (searchable)** | New `identities` array: `{ value: string, label: string }` | Needs a new `identity` query param on list + export (single value or array, same shape as `entityType`). **The spec already declares this** — backend must implement it. |


***---*** Identity:- primary_entity_uno_id = the value feild from identities dropdown. Its's stable internal id for the actor ***---***



****
http://localhost:4000/api/event-timeline/tenant/6a2e37f572bfe95dc09b2858/events?identity=f992e35305b12f64599aecbfc6eeed5fe4a9405ae9e1d9df883014e8ea99c370&pageLimit=5
****

### Example enriched filters response

```json
{
  "data": {
    "sources": [
      { "value": "okta-prod", "label": "Okta Production", "providerType": "OKTA", "providerId": "prov-123", "count": 450 }
    ],
    "event_types": ["event", "insight", "risk"],
    "entity_types": [
      { "value": "provider_identity_human", "label": "Users", "count": 120 },
      { "value": "provider_identity_nhi", "label": "NHIs", "count": 251 },
      { "value": "provider_resource", "label": "Resources", "count": 2 }
    ],
    "severities": ["low", "medium", "high", "critical"],
    "identities": [
      { "value": "user-uno-id-1", "label": "john.doe@company.com" },
      { "value": "user-uno-id-2", "label": "svc-account-prod" }
    ]
  }
}
```

---

## 5. Query parameters to add

### 5a. On `GET .../events` and `GET .../events/export`

| Param | Type | Notes |
|---|---|---|
| `identity` | `string \| string[]` | Filter by primary entity identifier. **Already in the spec** — backend must implement it. Export must accept the same param or a filtered download won't match the screen. |


| `entityUnoId` | `string` | Scope to a specific UIF entity (`_id` from entity pool). **Already sent by the frontend** via type cast — backend handles it but spec doesn't declare it. |

| `agentUnoId` | `string` | Scope to a specific AI agent. Same situation — frontend sends it, spec doesn't declare it. |
| `correlationId` | `string` | Correlated-identity timeline views. Same situation. |
| `primaryEntityIdentifier` | `string` | CSP NHI/resource scoping (e.g., ARN). Same situation. |

> `startDate`, `endDate`, `eventType`, `entityType`, `sources`, `severity`, `tenantProviderIdentityId` — all already exist. **No new date/time params needed.**

### 5b. On `GET .../events/{eventId}/contributing-insights`

Currently takes only `tenantId` and `eventId`. If the drawer's Insights tab is going to have search, filter, and download icons:

| Param | Type | Purpose |
|---|---|---|
| `search` | `string` | Free-text search within contributing insights |
| `eventType` | `string \| string[]` | Filter by event category |
| `severity` | `string \| string[]` | Filter by severity |
| `entityType` | `string \| string[]` | Filter by entity type |
| `sources` | `string \| string[]` | Filter by source |

Plus a new export route that mirrors `exportEventTimelineEvents` scoped to that event's contributing insights.

> The **Audit Logs tab** already supports `search`, `eventType`, `from`, `to`, and `format=csv` on `GET .../{identifier}/audit`. No changes needed there.

---

## 6. Spec files to update

| File | Changes |
|---|---|
| `specs/paths/.../event-timeline/events.yaml` | Add `entityUnoId`, `agentUnoId`, `correlationId`, `primaryEntityIdentifier` query params. Ensure `identity` is documented. |
| `specs/paths/.../event-timeline/events-export.yaml` | Add `identity`, `entityUnoId` query params to match the list endpoint. |
| `specs/paths/.../event-timeline/contributing-insight.yaml` | Add `search`, `eventType`, `severity`, `entityType`, `sources` query params if the drawer tab has filters. |
| `specs/components/.../event-timeline/responses.yaml` | Ensure `EventTimelineEvent`, `EventTimelineContributingItem`, `EventTimelineContributingEvent`, and `GetEventTimelineEventDetailsResponseData` all include: `status`, `reopen_count`, `detected_by`, `reopened_by`, `status_changed_by`, `status_changed_at`, `identifier`, `insight_id`, `available_transitions`, `linked_tickets`. Add `count` to `entity_types` items, `providerType`/`providerId` to `sources` items, and a new `identities` array in the filters response. |

---

## 7. Post-update workflow

1. Backend populates the missing fields on all four response schemas (list, detail, contributing insights, contributing events)
2. Update the 4 spec YAML files listed above
3. Run `pnpm run generate:api` to regenerate Orval types + hooks
4. Frontend removes `as Record` type casts in `UifEventTimelineTab.tsx`
5. Frontend removes redundant `& { identifier?: string; ... }` intersection cast in `mapApiEventToTimelineEntry`
6. Frontend adds identities filter section to FilterToolbar
7. Frontend adds type counts from enriched `entity_types` response

---

## Summary

| Category | Count | Priority |
|---|---|---|
| Fields to populate on list response (`EventTimelineEvent`) | 8 | **Must have** |
| Fields to populate on detail response | 10 | **Must have** |
| Fields to populate on contributing items/events | 11 each | **Must have** |
| Filters response enrichment | 3 additions | **Must have** |
| New query params to formalize in spec | 4 (already handled server-side) | Spec hygiene |
| Contributing insights search/filter params | 5 + export route | If drawer tab has filters |



-------------------------------------Backend feild implementation reference 

API 1: 

### 1.1 Field implementation reference (API 1 — list card)

 1 | `status` | Current lifecycle status of the risk/insight. Shown as a badge on the card's second line (`open`, `in_review`, `re_opened`, `resolved`, `rejected`, `suppressed`, `expired`). | Mongo `risks.status` / `insights.status

| 2 | `reopen_count` | How many times this lineage has been reopened. Shown as "Reopened N×" **only when `status === "re_opened"`**. 

--->> Risks can be reopend, But the operator is not able to open reopen the findings.

| 3 | `detected_by` | Footer copy: "Detected by Unosecur". hardcoded

| 4 | `reopened_by` | Operator email who reopened, shown in footer **instead of** "Detected by" — but only when `status === "re_opened"`. | MongoDB has   `` statusChangedBy``

| 5 | `identifier` | 

| 6 | `insight_id` / `issue_id`  (Mongdb _id, event_uno_id == _id)

| 7 | `available_transitions` | List of operator-allowed target statuses from the current `status` — drives which "Change status"  for risks & insights

Ex: status: open, [ in_review, resolved, rejected, suppressed]

| 8 | `linked_tickets` A separate api, where we can show the created tickets associated with the particular risk / insight



### 2b. (a) Field implementation reference (API 3 — contributing insights)

| 1 | `status` | `insight.status` | Already on the doc. One of `open`, `in_review`, `re_opened`, `suppressed`, `expired`, `resolved`, `rejected`. |

| 2 | `reopen_count` | `insight.reopenCount ?? 0` | **Operator cannot reopen an insight**. 
 **always 0** (zero reopened insight docs). Badge "Reopened N×" effectively never renders on these rows. |

| 3 | `detected_by` | hardcode `"Unosecur"` | Footer copy. if risk / insight is reopend-> use the email here otherwise fe fallback to unosecur 

| 4 | `reopened_by` | `insight.status === "re_opened"   | **Operator cannot reopen an insight**, feild not present in insight collection for this


| 5 | `status_changed_by` | `insight.statusChangedBy  | **Polymorphic actor string, NOT a clean email.** Operator path → email in `statusChangedBy` (e.g. `"dipanwita.chandra@unosecur.com"`).
 Detection path → system name in `statusChangedBy` (e.g. `"anomaly-detection"`, `"system"`). 

| 6 | `status_changed_at` | `insight.statusChangedAt \|\| insight.lastStatusChangeAt \|\| null` | Timestamp of last status change (any transition, not just reopen). Already on the doc. |

| 7 | `identifier` | `insight.identifier` |

| 8 | `insight_id` | `insight._id` | Rows are **always insights** → always `insight_id` (never `issue_id`). `_id == event_uno_id`, 

| 9 | `available_transitions` | computed from `insight.status` (INSIGHT table) | 

| 10 | `linked_tickets`  ????


###  4. Filters endpoint changes

`GET /api/event-timeline/tenant/{tenantId}/filters`
1. 

 **Type counts** — "Users (120), NHIs (251), AI Agents (21), Resources (2)" | Add `count` to each `entity_types` item. Labels should match the four groups. | `entityType` query param already exists on the list endpoint. No new param needed. |
 Missing:
(a) counts on entity_types ==> A new clickhouse query for this
(b) Only 2 groups (NHI & Users, (AI Agents + Resources)) (If the user selects type Resource, what are we going to show him)




***OPEN*** EntityType = Ai agents & resources
***OPEN*** Identities / 


### 2b. (b) Field implementation reference (API 3 — contributing-events)  ***OPEN****
 API only for insights
 eventId = (insight _id) -> db.insights.findOne({_id: insightId})
So, all the required feilds are absent in the clickhouse for this.Zero operator-state feilds.

Q). The operator feilds cannot come from the clickhouse row - they must come from the parent insights. (The inherit parent approach)


 - Contributing events are raw clickhouse activity rows(creationEvidence / latestEvidence)

On `GET .../events` and `GET .../events/export`



  



StatusOpen: {
StatusInReview:   {},
StatusResolved:   {},
StatusRejected:   {},
StatusSuppressed: {},
},
StatusReopened: {
StatusInReview:   {},
StatusResolved:   {},
StatusRejected:   {},
StatusSuppressed: {},
},
StatusInReview: {
StatusOpen:     {},
StatusResolved:   {},
StatusRejected:   {},
StatusSuppressed: {},
},
StatusSuppressed: {
StatusOpen: {}, // Rule C
},



Identities: The panel is searchable list of the actors(users / NHI) that performed actions in the timeline.

feilds
value: primary_entity_uno_id
label: primary_entity_name 



### (b) Analyser - risk api [ Done ]

| Design field | Where it shows | Type |
|---|---|---|
| `status` | Risk & insight cards, second line (Open, In review, …) | `string` |. (current status; not the transations)
| `reopen_count` | Same line, when status is "reopened" → "Reopened 1×" | `integer` |
| `detected_by` | Card footer → "Detected by Unosecur" | `string` |
| `changed_by` | Footer instead of "detected by" when reopened (email) | `string` |   
  ***| `identifier` | Not visible. Required to open the Audit Logs tab | `string` |
| `insight_id` (or `issue_id`) | Not visible. Required for the status PATCH | `string` | (_id)
| `available_transitions` | Drives which status-change actions are enabled | `string[]` |  (open state: )


*** changedBy: present in the response as null, but the gateway converts any null value into underfined and json stringify then omits the key ***



### (b) Analyser - Insight api [ Done ]

| Design field | Where it shows | Type |
|---|---|---|
| `status` | Risk & insight cards, second line (Open, In review, …) | `string` |. (current status; not the transations)
| `reopen_count` | Same line, when status is "reopened" → "Reopened 1×" | `integer` |
| `detected_by` | Card footer → "Detected by Unosecur" | `string` |
| `changed_by` | Footer instead of "detected by" when reopened (email) | `string` |   
  ***| `identifier` | Not visible. Required to open the Audit Logs tab | `string` |
| `insight_id` (or `issue_id`) | Not visible. Required for the status PATCH | `string` |
| `available_transitions` | Drives which status-change actions are enabled | `string[]` |  (open state: )



---- risk analyser api----

Shows the risks for these active set
export const ACTIVE_RISK_STATUSES = [
  RISK_STATUS.open, // "open"
  RISK_STATUS.inReview, // "in_review"
  RISK_STATUS.reOpened, // "re_opened"
];




***Integations filter***
1. value: clickhouse 'identity_provider_name'
2. providerId: CH 'tenant_identity_provider_id' (accountId) 
3. count: CH count() per instance, date-scoped (How many timeline-visisble events that instance produced in the window)
4. providerName: Mongo 'integrations.title' 
5. providerType: Mongo 'integrations.marketplaceId' 

The two data sources and why both needed
1. Clickhouse: 'unosecur_event's knows which source produced events and how many, but only by raw ids (identity_provider_name, tenenat_provider_id) 
2. Mongo:(integrations collection) knows which integrations are installed and their title, marketplaceId. 

What get's droopped: CH pairs with no matching Mongo Integrations --> dropped. this is mostly CSP cloud accounts.
Mongo integrations with no events --> never appear


**Type counts**
counts unique primary_entity_uno_id, distinct NHI identities/ resources / users
The UI data count and this is not supposed to match here, Type count is distinct can nhi's can produce milliions of event rows (each identity generates many events over time). 



// Audit logs api changes introduced

-- Adding only running status to each event's timestamp
