# Observability columns — PROPOSAL ONLY, NOT EXECUTED

No migration is registered, no schema/model observability fields are added, and
this service does not yet persist tracing IDs. Deploying the logging change does
not require any database change. No primary/foreign key or idempotency change.

## Evidence and missing deployment measurements

The consolidated `001_initial_models_migration.sql` declares MySQL **InnoDB**
with utf8mb4. Historical Bee migrations differ from that consolidated schema
(including business key types and table names). This is not proof of the live
schema or even the exact MySQL/MariaDB product/version.

No live DB was contacted to prepare this proposal. The following values must be
filled in by the database operator before a separate schema approval/rollout:

| Table | Live engine | Approx. rows | Data bytes | Index bytes |
|---|---|---|---|---|
| orders | unknown | unknown | unknown | unknown |
| order_items | unknown | unknown | unknown | unknown |
| transactions | unknown | unknown | unknown | unknown |
| transaction_details | unknown | unknown | unknown | unknown |
| bil_transactions | unknown | unknown | unknown | unknown |
| bil_ins_transactions | unknown | unknown | unknown | unknown |
| user_transactions | unknown | unknown | unknown | unknown |
| user_ins_transactions | unknown | unknown | unknown | unknown |
| requests | unknown | unknown | unknown | unknown |
| user_requests | unknown | unknown | unknown | unknown |

### Operator-run preflight (read-only; NOT run by this change)

```sql
SELECT VERSION() AS db_version, @@version_comment AS db_product;
SELECT TABLE_NAME, ENGINE, TABLE_ROWS AS approximate_rows,
       DATA_LENGTH AS data_bytes, INDEX_LENGTH AS index_bytes,
       DATA_FREE AS free_bytes, ROW_FORMAT, TABLE_COLLATION
FROM information_schema.TABLES
WHERE TABLE_SCHEMA = DATABASE()
  AND TABLE_NAME IN ('orders','order_items','transactions','transaction_details',
    'bil_transactions','bil_ins_transactions','user_transactions',
    'user_ins_transactions','requests','user_requests')
ORDER BY DATA_LENGTH + INDEX_LENGTH, TABLE_NAME;
SELECT TABLE_NAME, COLUMN_NAME, COLUMN_TYPE, IS_NULLABLE, COLUMN_KEY
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE()
  AND TABLE_NAME IN ('orders','order_items','transactions','transaction_details',
    'bil_transactions','bil_ins_transactions','user_transactions',
    'user_ins_transactions','requests','user_requests')
ORDER BY TABLE_NAME, ORDINAL_POSITION;
```

`TABLE_ROWS` is an estimate for InnoDB. Exact `COUNT(*)` queries can scan large
indexes and load production; only request them separately if estimates are
insufficient. Inspect `SHOW CREATE TABLE` for each table as well, including
existing indexes, partitioning, row-size constraints and foreign keys. Inspect
current long transactions, replication lag, free disk, metadata-lock waiters and
write rates using the operator's product/version-appropriate tools.

## Proposed DDL shape

For **each** main table above, propose these appended columns together in one
ALTER, rather than three ALTERs:

```sql
-- Example ONLY: choose and test algorithm/locking clauses against live version.
ALTER TABLE orders
  ADD COLUMN observability_request_id VARCHAR(64) NULL,
  ADD COLUMN trace_id VARCHAR(64) NULL,
  ADD COLUMN session_id VARCHAR(64) NULL;
```

Do not blindly execute this example: without explicit supported algorithm/lock
clauses the server may silently choose a rebuild. After preflight, produce the
actual per-table migration separately. No indexes, backfill, default expressions,
NOT NULL constraints, foreign keys, or changes to existing business columns.
Absent session IDs remain NULL when persistence is eventually implemented.

### Business-key collision

`requests.request_id` and `transactions.request_id` are existing primary keys;
`bil_transactions.request_id` and `user_transactions.request_id` are existing
business foreign keys in the consolidated schema. Never overwrite/rename them,
or confuse `api_request_id` / `user_request_id` with trace metadata. All tables use
`observability_request_id` consistently for the new, logging-only correlation.

## Locking / capacity risk

- MySQL InnoDB 8.0.12+ can support instant ADD COLUMN in many cases; support
  depends on exact release, table properties, instant-column history and row
  limits. Do not assume MariaDB has identical behavior.
- Even an instant operation needs a metadata lock. A long transaction can block
  it, and a waiting DDL operation can cause application requests to queue behind
  it. Use a short session metadata-lock wait limit and abort/reschedule on
  contention; never leave DDL queued indefinitely.
- MySQL 5.7 / non-instant cases may rebuild the table. An in-place online
  operation can still generate substantial I/O, redo/binlogs, temporary disk
  use, replica lag and final metadata-lock waits. Some tables/versions require
  a blocking copy. Never silently fall back to that algorithm in production.
- Appending three nullable VARCHAR(64) columns does not mean allocating 192
  characters in every existing row immediately. Actual growth depends on the
  chosen algorithm, null bitmap, row format/charset, and later populated values.
  With utf8mb4, each column's character capacity can be up to 256 bytes plus
  length/record overhead. Capacity-plan with sampled real ID lengths and staged
  table measurements rather than a fabricated total size.
- Rehearse on a production-like restore and measure lock duration, write
  latency, total duration, disk growth and replication lag. Verify backups and
  rollback policy before scheduling a maintenance window.

## Application order

Because row counts, sizes and traffic are not known, a fixed claim that one table
is smallest would be unsafe. Proposed gated sequence:

1. Complete preflight and verify all ten table names/columns against live schema.
2. On staging, apply to all tables and verify old application compatibility.
3. In production, canary the **smallest verified, lowest-write-rate** table from
   the list (often a detail/history table, but that must be measured).
4. Pause and validate metrics/replicas. Continue one table at a time in ascending
   measured size within low-, then medium-, then high-write-rate groups. Resolve
   ties in this order: `transaction_details`, `order_items`,
   `bil_ins_transactions`, `user_ins_transactions`, `orders`, `transactions`,
   `bil_transactions`, `user_transactions`, `requests`, `user_requests`.
5. Pause between tables; stop on lock contention, latency or replica-lag limits
   set by the operator. Verify schema and old application after every step.
6. Only after a separately reviewed persistence implementation should the
   application begin populating these optional fields. No historical backfill
   is proposed.

Column additions do not require parent-before-child order because they introduce
no references. Prefer leaving unused nullable columns in place on application
rollback; dropping columns may itself rebuild/lock tables and lose evidence.

## Indexes — separate future decision

No indexes in this change. If support regularly searches a specific table by
trace/request/session ID, an index could be warranted after measuring its query
plan, selectivity, retention and write/storage cost. A request ID usually has
higher selectivity than a session ID; a session can span many requests. Logs may
already satisfy the correlation use case without DB indexes. Do not assume a
three-column composite index helps independent lookups on each column, and do
not index every table speculatively.
