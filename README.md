# Transaction service observability

Go **1.22+**, Beego v2.1.6. Correlation is logging metadata, never authentication,
a database key, or idempotency. No schema change is required to run this change.

## Shared module, provenance and builds

The service imports `github.com/msys/go-common/trace`. Its source-pinned local
module is an **unchanged** copy from gateway commit
`efd2a9f4596684fea300e36bded1d5fa90a2cf85`, not a new trace implementation.
See [source provenance, hashes and replacement procedure](shared/README.md).
The source PR was WIP and not yet gateway-integrated at the time of the pin.

```sh
go test -race ./...
(cd shared/go-common && go test -race ./...)
go vet ./...
go build -o /tmp/transaction-service .
```

The local replacement directory must be present in build contexts. CI now uses
Go 1.22.x and runs both test suites. The workflow's remote deployment still uses
the **remote host's Go executable**; ensure that host also has Go 1.22+ before
shipping. No deployment, commit, push, schema migration or upstream PR operation
is performed by this change.

## Configuration

Environment variables override the corresponding `conf/app.conf` key. Missing
or invalid/non-positive durations fall back to 15s; invalid concurrency falls
back to 8. Invalid log level falls back to INFO with a fixed warning event.

| Environment variable | App config | Default | Meaning |
|---|---|---|---|
| `LOG_LEVEL` | `log_level` | `INFO` | Application DEBUG/INFO/WARN/ERROR severity |
| `INCLUDE_REQUEST_ID_IN_LEGACY_BODY` | `include_request_id_in_legacy_body` | `false` | Object-only `trace_request_id` enrichment; see compatibility below |
| `INTERNAL_TRACE_HOSTS` | `internal_trace_hosts` | `localhost:5083,localhost:5082,localhost:5880` | Explicit comma-separated internal host:port allowlist |
| `WRITE_TIMEOUT` | `write_timeout` | `15s` | Per-model mutation timeout, detached from the caller |
| `OUTBOUND_TIMEOUT` | `outbound_timeout` | `15s` | HTTP operation timeout through response-body reading |
| `BACKGROUND_TIMEOUT` | `background_timeout` | `15s` | Background task timeout |
| `BACKGROUND_CONCURRENCY` | `background_concurrency` | `8` | Maximum admitted customer-update jobs |

Access logging remains enabled at INFO regardless of application `LOG_LEVEL`,
so there is still one access event at WARN/ERROR. No user-provided string is
interpolated into a logging message.

### Destination / pm2

JSON lines go to **stdout only**. The file writer for
`../logs/transaction_service.log` was removed from `main.go`. That was the only
checked-in config/code/script reference to the old path. External pm2 or host
configuration was not available for inspection.

Install pm2 rotation on the deployment host:

```sh
pm2 install pm2-logrotate
```

Set retention/size limits to operational policy. **Do not enable pm2 `--time` or
`log_date_format`**: those prefixes would make the captured stream cease to be
JSON lines. pm2 process-manager messages and pre-initialization failures are not
application log events. Run with a valid `conf/app.conf` in the working directory;
Beego itself may print missing/invalid configuration diagnostics before package
logging initialization (including when running individual package tests).

## Inbound IDs and request lifecycle

- BeforeRouter validates `X-Session-Id`, `X-Trace-Id`, `X-Request-Id` through the
  shared helper: 8–64 ASCII letters/digits/underscore/hyphen, single value only.
  Invalid values are discarded wholesale, never logged or echoed. No trimming,
  partial sanitization or untrusted value embedded in a warning.
- A missing/invalid request ID gets a random UUID; absent trace ID defaults to
  that request ID; absent session is empty. Valid independent trace/session IDs
  are retained. These are not business `request_id`/`api_request_id` fields.
- An idempotent outer filter chain also installs the context/response headers,
  because static serving, invalid methods and request parsing can happen before
  Beego's BeforeRouter stage. The required BeforeRouter filter is registered
  before CORS. Response IDs therefore exist on early responses and unmatched
  routes, too. The wrapper is write-through, not a body-rewriting buffer.
- Each request has one access event, including panic/abort/CORS/static/404
  paths: method, safe path, matched route, status, duration_ms and written bytes.
  **Privacy choice:** `path` is the matched route template, not raw dynamic
  segments; unmatched/static paths use `[unmatched-or-static]`. This prevents
  usernames/tokens hidden in arbitrary path segments from being logged. Query
  values are never recorded. `route` is empty when no route is matched.
- Existing CORS headers/options are unchanged. In particular, this change does
  not expand `Access-Control-Expose-Headers`; browsers behind that CORS policy
  cannot newly read the trace headers in JavaScript without a separate CORS
  approval/gateway configuration. The headers are present on the wire.

### Callbacks

Both `/v2/callback/process` and `/v2/callback/tx/process` always receive fresh
request/trace IDs, even if the caller supplies syntactically valid tracing
headers. Caller session is discarded. This deliberately treats direct provider
callbacks as independent untrusted requests, rather than letting providers
choose gateway correlation. Missing headers never reject the callback.
`ExternalTransactionId` is logged as `provider_reference`, and `TransactionId`
as a business field, after a bounded ASCII opaque-ID check. Callback payloads,
provider status text and response bodies are never logged. The business reference
can link the callback to prior work without trusting a caller's trace context.

### Recovery and errors

Unhandled, uncommitted panics produce HTTP 500:

```json
{"error":{"code":"internal_error","message":"Internal server error","request_id":"generated-or-forwarded-id"}}
```

A panic log contains correlation IDs and stack **symbols/line numbers**. It never
contains the panic value, raw runtime argument values, URL/query, or body. No
stack is sent to clients. Beego `ErrAbort` and registered numeric `CustomAbort` error pages remain normal
flow control with their legacy responses.

**HTTP limitation:** if a handler already committed response bytes/status or
flushed a stream, recovery cannot replace that response with a 500 while also
preserving existing write-through behavior. Such a panic is logged and the
committed response is left intact; its single access event records the actual
status/bytes. Full response buffering was intentionally not introduced. An ID
random-source failure before IDs can be created is also not a recoverable normal
tracing path. Neither limitation is hidden by claiming a successful JSON 500.

`respondError` / `observability.RespondError` are for **new** paths and panic
recovery only. Existing status codes, business code/message values and shapes
are preserved, including failures intentionally sent with HTTP 200. The
`X-Request-Id` response header is always the correlation source of truth.

| Legacy shape | Default behavior | With opt-in body flag |
|---|---|---|
| `{"error":"..."}` | Unchanged | Add sibling `trace_request_id` |
| DTO object (`StatusCode`, `StatusDesc`, `StatusMessage`, data) | Unchanged | Add sibling `trace_request_id` |
| Object containing business `request_id` | Unchanged | Preserve business field; add only `trace_request_id` |
| Object already containing `trace_request_id` | Unchanged | Preserve existing field, do not overwrite |
| JSON string, including `err.Error()` and `"OK"` | Unchanged | **Unresolved/header-only**; never convert to object |
| Array, null, empty, non-JSON/static/framework response | Unchanged | **Unresolved/header-only** |
| Serialized Go `error` values (often `{}`) | Unchanged | Object-only enrichment where serializable; no normalization |

The optional object enrichment occurs before Beego serialization in controllers,
not by parsing/rewriting HTTP response bytes. It is not applied to static files
or arbitrary framework error pages. The gateway/client parsing rules are not
in this checkout; default-off is the compatibility guarantee. Legacy raw error
strings may themselves expose information to clients; changing them is a
separate compatibility/security review, not silently bundled here.

## Outbound HTTP inventory and allowlist

| Configured authority | Classification | Call paths |
|---|---|---|
| `localhost:5083` | Internal | users (ID/username), customers (ID/username), branches; password PUT; customer last-transaction PUT |
| `localhost:5082` | Internal | item GET, item quantity GET/PUT, service listing GET, check-item-quantity GET |
| `localhost:5880` | Internal | currencies, countries, statuses, billers (one/list), services (one), operators |
| Third-party/provider URLs | None found in checked-in outbound call sites | Unknown future/runtime overrides default to **not forwarded** unless explicitly approved/allowlisted |

These are source defaults, not a verified list of production destinations. The
CORS origins, license/Swagger links, GitHub URLs and MySQL DSN are not HTTP
upstream destinations. No Redis/cache/queue client was found. MySQL is configured
on localhost:3306 in the checked-in DSN (internal DB); do not log that DSN.

All 19 service-helper call sites flow through `api.Client.SendRequest(ctx)`.
Exactly the same IDs are attached only to explicitly allowlisted authorities,
not all hosts from BaseURL config. Set actual internal production DNS names and
ports in `INTERNAL_TRACE_HOSTS`; an empty environment variable forwards to none.
Entries require explicit ports and do not allow wildcards, userinfo, paths or
suffix matching. DNS case is normalized. Default HTTP/HTTPS ports are recognized
when matching a destination URL. The allowlist is an operator trust decision,
not a DNS/IP security boundary against a compromised internal host.

The transport removes any pre-existing correlation headers and applies policy
again on **every redirect hop**. Missing session removes stale session headers.
A provider response cannot force ID forwarding to a disallowed redirect target.
Authorization/cookie business behavior remains the HTTP client's existing
behavior; it is not redefined here. HTTP request/response debugging is disabled.

Non-GET/HEAD calls are treated as mutations: bounded `WithoutCancel` context,
so a caller disconnect does not cancel an already initiated external state
change. GET/HEAD calls are cancellable reads, still bounded. Current mutating
HTTP operations are password, inventory quantity, and customer last-txn updates;
no direct payment-provider initiation/confirmation URL was found. If any future
GET endpoint changes state, mark it explicitly as a mutation before use rather
than relying on this method classification.

The existing v1 httplib encoder and default **zero application retries** remain.
The default ten-redirect limit remains. Request-local transport lifetime is
preserved, with context-aware dialing and cleanup on response-body close. Always
close outbound bodies to release timeout/transport resources.

## DB contexts and business IDs

All runtime model entry points now accept explicit `context.Context` and all
controller callers pass `c.Ctx.Request.Context()`. Reads use ORM terminal
`*WithCtx` operations, including related loads, counts and lists. Writes,
deletes, and their internal read-before-write steps first use bounded
`context.WithoutCancel(ctx)` contexts. Context is **not** passed using the ORM's
deprecated `QueryTableWithCtx`, which would not apply it.

Beego v2.1.6 `RawWithCtx` **ignores its context argument** and `rawSet.Exec` uses
plain `Exec`. The two existing raw update helpers therefore use
`orm.GetDB("default").ExecContext` with identical SQL and parameters instead.
SQL/parameter dumps are disabled and ORM diagnostics discarded. There are no
existing explicit DB transactions to migrate; future `BeginWithCtx` and every
operation in a transaction must share a bounded detached write context.

Writes on order/transaction/main detail records log the existing business ID
and outcome, once available. There is no observability field in the models and
no new database write just to record IDs. Business key generators, primary keys,
constraints and statement ordering are unchanged. These writes are not made
atomic by this logging change, and a detached in-progress operation can finish
after the HTTP caller has gone away. Timeout does not prove a remote write did
not happen.

## Background work, queues and replay risks

No queue producers/consumers or schedulers were found. No new queue/retry or
idempotency mechanism is introduced. If queues are introduced later, IDs must
be put in message metadata, validated and restored via shared trace context
helpers in consumers; absent IDs must not prevent processing.

The sole explicit background job is the order-creation customer last-transaction
update. It writes **customer-service state**, not local orders/transactions. It
now captures immutable values and context IDs, never a pooled Beego controller;
it has a deadline, panic recovery, and bounded concurrency. At saturation,
admission blocks rather than silently dropping the update or retrying it.
Tasks must cooperate with their context; Go cannot kill a stuck goroutine.
The customer-update HTTP call has its own bounded detached mutation timeout.
Jobs remain in-process/non-durable, as before; a process kill can lose them.

HTTP callback handlers are not background consumers: both write transaction,
history/status and request records. Existing risks intentionally left unchanged:

- Replayed order creation can create additional orders/transactions and repeat
  inventory updates; there is no new idempotency key.
- Order creation performs multiple DB/HTTP writes without a single atomic
  transaction; partial failure followed by a caller retry can repeat effects.
- Repeated bill callbacks can insert additional `bil_ins_transactions` history
  rows. Repeated/out-of-order callbacks can update status again. The user callback
  has a separate history-update path; it is not made replay-safe here.
- Confirmation/return routes perform several independent writes; repeated
  returns can repeat inventory effects.
- No direct provider-charge call exists here, so a duplicate-charge path cannot
  be proven from this checkout alone. Consult gateway/payment-service behavior.

## Logging inventory, remaining work and questions

[Full original call-site inventory](docs/logging-inventory.md) lists every
removed/changed executable logging call. There are **no remaining non-migrated
runtime application Beego/fmt log calls**, nor runtime context-free model calls.
Critical flows and read/list/count paths were all migrated in this pass.

Beego/standard/driver libraries do not supply request context to their logging
adapters. Those messages become fixed safe JSON events with empty correlation
values (all four required fields still exist). Never use a global current
request or goroutine-ID map to pretend those events are request-correlated.
Application logs/access/panics/background work do carry their context IDs.
Stack traces, severity, timestamps, method/route and timing/bytes are operational
metadata; business fields are limited to validated order/transaction/detail IDs,
provider reference, status and outcome. No free-form error text, PII, tokens,
Authorization/cookies, request/response bodies, query values or SQL parameters.

[Schema proposal](docs/observability-schema-proposal.md): nullable
`observability_request_id`, `trace_id`, `session_id VARCHAR(64)` on main tables,
**proposal only**, no execution/indexes/backfill. Live row counts/size,
engine/version, locking safety and final order require operator measurements.

### Illustrative JSON lines

```json
{"time":"2026-11-28T12:00:00Z","level":"INFO","msg":"AddOrders","service":"transaction_service","session_id":"session-123","trace_id":"trace-12345","request_id":"request-123","order_id":"42","outcome":"success"}
{"time":"2026-11-28T12:00:00Z","level":"INFO","msg":"access","service":"transaction_service","session_id":"session-123","trace_id":"trace-12345","request_id":"request-123","method":"POST","path":"/v1/orders/","route":"/v1/orders/","status":200,"duration_ms":12.4,"bytes":210}
```

### Tests / limits

Tests cover valid/boundary/invalid/missing/duplicate/injected headers; independent
trace IDs; success/error/panic headers and canonical panic body; one access event
for 404, OPTIONS/CORS, static files, early exits and aborts; write-through response
comparisons; legacy flag behavior; actual malformed callback error compatibility;
fresh callback IDs; internal forwarding, stale headers/session removal, external
and redirect non-forwarding; read cancellation, detached HTTP mutation and
bounded timeout; SQL-driver-observed IDs/cancellation/deadlines and DB transaction
context; background timeout, bound and panic recovery; JSON-only/no-sensitive-log
assertions; and immutable upstream file hashes. No live MySQL/provider test or
production performance/load test was performed.

Open operational questions before rollout:

1. Actual production internal host:port allowlist and appropriate operation/job
   timeout/concurrency budgets, especially for inventory/payment-adjacent writes.
2. Remote build host Go 1.22+ and deployment pm2 timestamp/rotation settings.
3. Published upstream module version and gateway tracing deployment status.
4. Whether a later approved CORS change should expose response IDs to browsers.
5. Live schema/version/size/traffic/lock measurements for a separate migration.
6. Whether the opt-in legacy-body flag is needed at all, given header authority;
   scalar/non-JSON shapes remain header-only intentionally.
