# spec-0006: Catalog in the database, cached, with hot reload

- Status: built (tasks 0015-0019, 0027-0028)
- Owner: project owner
- Related: [spec-0001](spec-0001-gateway-core-architecture.md) D4, sections 8.1, 9; [spec-0004](spec-0004-provider-accounts-and-policy.md); [spec-0005](spec-0005-model-routing-targets.md)

## 1. Summary

1. The **catalog** is providers, their accounts, models and their targets, prices and `passthrough`. Today it lives only in `aif.yaml` and loads once at startup (spec-0001 D4).
2. This spec moves the catalog into PostgreSQL as the source of truth. Each node keeps an in-memory **snapshot** (the cache) and swaps it when the catalog changes, with no restart.
3. The file stays for easy bootstrap: on the first start it seeds an empty catalog.
4. The admin API and UI manage the catalog in database mode (section 8).
5. This replaces D4 for the catalog. Infra settings stay in the file (section 2).

## 2. What moves, what stays

| Stays in `aif.yaml` (infra, needs a restart)                             | Moves to the database (catalog, hot reload)                         |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------- |
| `server`, `admin`, `metrics`, `database`, `nats`, `metering`, `dev_mode` | `providers` (with accounts), `models` (with targets), `passthrough` |
| Hook settings (`nats.hooks`)                                             | Prices (part of models and targets)                                 |

## 3. Modes

New setting `catalog.mode`:

| Mode                 | Source of truth | At startup                                                                                                                   | Admin API writes                            |
| -------------------- | --------------- | ---------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------- |
| `database` (default) | Database        | If the catalog is empty, import the file's catalog once (seed). Later starts ignore the file's catalog and log that they did | Allowed                                     |
| `file`               | File            | Replace the database catalog with the file's catalog (one transaction). Reload when the file changes (section 5.4)           | Refused (409, "catalog is managed by file") |

1. `database` is for teams that manage models in the UI or API.
2. `file` is for GitOps: a reviewed commit changes the file, and the gateway applies it. The database still holds a copy, so the admin UI can show it and every node reads the same thing.
3. Seeding works like `admin.bootstrap`: safe when several nodes start at once. It writes only at revision 0, in one transaction with a revision check, so exactly one node seeds.
4. Keys in the file: `api_key: ${NAME}` is stored as `env:NAME`; `env:NAME` and `file:/path` are stored as written. A key value written in the file is refused, because keys are never stored in the database (section 4.4).

## 4. Storage

1. Tables: `catalog_providers`, `catalog_accounts`, `catalog_models`, `catalog_targets`, plus `catalog_meta` with one row: `revision bigint`, `updated_at`, `updated_by`.
2. Every change is one transaction that validates the **whole** catalog with the same rules as the file today (types, formats, names, prices, policies), then bumps `revision`. An invalid catalog is never committed.
3. `catalog_changes`: one row per revision: who (admin user, master key, `file`, `seed`), when, and a short summary. This replaces the git history that file-only setups had.
4. Provider keys (secrets): an account's key is stored in one of two forms.

   | Form      | Stored in the database                             | Use it for                               |
   | --------- | -------------------------------------------------- | ---------------------------------------- |
   | Reference | `env:ANTHROPIC_KEY_A` or `file:/run/secrets/key-a` | GitOps, Kubernetes Secrets, seeded files |
   | Encrypted | AES-256-GCM ciphertext and a key ID                | Keys typed into the admin UI later       |

   1. Encrypted keys need `catalog.secret_key` (env `AIF_CATALOG_SECRET_KEY`, 32 random bytes, base64). Without it, only references are accepted.
   2. Several key IDs may be configured, so the secret key can be rotated: new writes use the first key, and reads use the key ID stored with the value.
   3. The API never returns a key: only its form, and for encrypted keys the last 4 characters.
   4. A `file:` reference is read again on every reload, so a rotated Kubernetes Secret (mounted as a volume) takes effect without a restart. An `env:` reference changes only on restart.

## 5. Cache and hot reload

1. Each node holds one immutable snapshot: providers with their accounts, the router with its models and targets, and the revision. Requests read it through an atomic pointer, with no lock on the request path.
2. A request keeps the snapshot it started with, so a reload never changes a request halfway.
3. How nodes learn about a change:
   1. The writer publishes `aif.control.v1.catalog_changed` with `{"type": "catalog_changed", "revision": N, "node", "at"}` after the commit (the same shape as `key_revoked`). This is a new subject on the existing control prefix, so it is additive (spec-0001 section 8.1).
   2. Every node also polls `catalog_meta.revision` every 30s (`catalog.poll_interval`), and once after a NATS reconnect, so a missed event costs at most one poll interval.
   3. A node loads the new catalog only when its revision is higher than the one it has.
4. File mode: the node watches `aif.yaml` (it checks the file's change time and content hash every 5s, `catalog.watch_interval`) and on SIGHUP. When the catalog differs from the database, the node writes it with a revision check (the first node wins; the others then see equal content and write nothing), and the event in 5.3 tells the others. In database mode, SIGHUP reloads from the database. A file that fails validation is logged and ignored; the last good catalog stays.
5. A reload that fails (database down, a reference that does not resolve) keeps the last good snapshot, logs an error and sets the metric in section 7. The node retries at the next poll.
6. State carries over: account cooldowns and round-robin positions (spec-0004 section 4.4) move to the new snapshot by provider and account name. Renamed or removed accounts start fresh. This is built with the account pool (task-0020); until then a snapshot has no per-account state.

## 6. Startup

1. Connect to the database and run migrations.
2. Seed (database mode, empty catalog) or sync (file mode).
3. Load the snapshot. If it fails at startup, the node exits: it never serves with no catalog.

## 7. Observability

| Name                              | Type    | Meaning                                 |
| --------------------------------- | ------- | --------------------------------------- |
| `aif_catalog_revision`            | gauge   | Revision this node serves               |
| `aif_catalog_reloads_total`       | counter | Reloads by `result` (`ok`, `error`)     |
| `aif_catalog_last_reload_seconds` | gauge   | Unix time of the last successful reload |

1. `/healthz` stays as it is. A node that serves an old revision is still healthy; the revision gauge shows the difference between nodes.
2. Log lines on every reload: old and new revision, source (event, poll, file, SIGHUP), duration.

## 8. Admin API

1. Read, any role:
   1. `GET /admin/v1/catalog`: the stored catalog and its revision (also in the `ETag` header), plus `mode`, `writable` (database mode) and `encrypted_keys` (`catalog.secret_keys` is set, so typed keys can be stored). Accounts show `key_ref`, `key_form` (`none`, `reference` or `encrypted`) and, for encrypted keys, `key_hint` (last 4 characters). `cooldown` is a Go duration string (`30s`). Headers are shown as stored, to every role: keep secrets in keys, not in headers.
   2. `GET /admin/v1/catalog/changes?limit=N`: the change history, newest first (section 4.3).
   3. `GET /admin/v1/providers` and `GET /admin/v1/models` stay as they were: what this node serves, with account state and credit.
2. Write, admin role, database mode only (file mode: `409 catalog_managed_by_file`). Each write replaces one object (D46):

   | Method and path                                        | Body                                                            |
   | ------------------------------------------------------ | --------------------------------------------------------------- |
   | `POST /admin/v1/providers`                             | Provider with `accounts` (at least one)                         |
   | `PUT /admin/v1/providers/{name}`                       | Provider settings; optional `account_order` (all account names) |
   | `DELETE /admin/v1/providers/{name}`                    | -                                                               |
   | `POST /admin/v1/providers/{name}/accounts`             | Account (added last)                                            |
   | `PUT /admin/v1/providers/{name}/accounts/{account}`    | Account                                                         |
   | `DELETE /admin/v1/providers/{name}/accounts/{account}` | -                                                               |
   | `POST /admin/v1/models`                                | Model with `targets`                                            |
   | `PUT /admin/v1/models/{name}`                          | Model with `targets`                                            |
   | `DELETE /admin/v1/models/{name}`                       | -                                                               |

   1. Field names are the config file's (`base_url`, `openai_format`, `max_attempts`, ...). A field left out takes its default, as in the file; stored values have the defaults written in (D49).
   2. The name comes from the path. A `name` in a `PUT` body must match it: there is no rename (delete and add again).
   3. Account key: `key_ref` (`env:NAME`, `file:/path`, or `""` for no key) or `api_key` (a value, stored encrypted; needs `catalog.secret_keys`). Not both. On `PUT`, neither keeps the current key.
   4. The whole catalog is validated (D39). A delete that leaves a model without its provider, or a provider without accounts, gets `400`.
   5. The answer is the whole catalog as in 8.1.1 (`201` for `POST`, `200` otherwise), so a client never has to read it again.
3. Every write sends the revision it was based on: `If-Match: <revision>` (quotes allowed). Missing: `428 revision_required` (D48). Stale: `412 stale_revision`. So two admins cannot overwrite each other.
4. A write is built on the node that takes it, with its keys, before it commits. A key reference that does not resolve there (variable not set, file missing) gets `400` and nothing is written (D47).
5. `POST /admin/v1/catalog/validate` checks a whole catalog in the config file format (YAML, or JSON with the same field names) without saving it, for the UI and CI. Key values are refused, as in import; keys are not resolved. Answer: `200 {"valid": true, "summary": ...}` or `400 invalid_catalog`.
6. After a write the node publishes `catalog_changed` and reloads (section 5.3); the change row names the admin user ID or `master_key`.
7. CLI: `aif catalog export` writes the database catalog as YAML (references stay references, encrypted keys are left out). `aif catalog import -file x.yaml` replaces it in one transaction (database mode). These give backup and GitOps-style apply in database mode too. Built with them: `aif catalog set-key -provider P [-account A]` (stores an encrypted key; the key is read from the terminal or stdin) and `aif catalog history`. Import keeps the encrypted key of an account that the file gives no key, so export then import loses nothing.
8. Not in the API: `passthrough` (file or import), renames, and rollback to an older revision.

## 9. Decisions

| ID  | Decision                                                                         | Why                                                                |
| --- | -------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| D34 | The catalog lives in PostgreSQL; the file seeds it (replaces D4 for the catalog) | Manage models in the UI or API later; no restart for changes       |
| D35 | Two modes: `database` (default) and `file` (GitOps)                              | Teams that review changes in git keep that workflow                |
| D36 | Immutable snapshot per node, swapped atomically                                  | No lock on the request path; a request never sees half a change    |
| D37 | Change event on NATS plus a revision poll                                        | Fast in the normal case, correct when an event is lost             |
| D38 | Keys as references or encrypted values; never returned                           | Kubernetes Secrets keep working; UI-entered keys are safe at rest  |
| D39 | Whole-catalog validation in one transaction; last good snapshot kept             | A bad edit can never take the gateway down                         |
| D46 | Admin writes replace one object (`PUT`); create is `POST` on the collection      | Forms send the whole object; no merge rules for maps and lists     |
| D47 | A write must build, keys included, on the node that takes it                     | A stored catalog that no node can load would stop every reload     |
| D48 | `If-Match` is required on every write                                            | A write never overwrites a change its sender has not seen          |
| D49 | Stored values have their defaults written in, whatever the source                | One stored form for file, import and API; the UI shows real values |

## 10. Open questions

1. Should file mode also accept a separate catalog file (`catalog.file: catalog.yaml`), so the infra file can stay a ConfigMap that never changes?
2. Catalog history: keep only summaries in `catalog_changes`, or full snapshots so an admin can roll back to a revision?
3. Does the Playground need to pick a specific target or account for testing?

## 11. Tasks

Build order: this spec first (tasks 0015-0019), then [spec-0004](spec-0004-provider-accounts-and-policy.md) (task-0020), then [spec-0005](spec-0005-model-routing-targets.md) (task-0021), because accounts and targets are stored in the catalog.


1. Schema and store methods for the catalog tables, revision and changes.
2. Snapshot type and atomic swap; router and providers built from a snapshot instead of the file.
3. Seed (database mode) and sync with file watch and SIGHUP (file mode).
4. Change event, revision poll, state carry-over, metrics.
5. Key references (`env:`, `file:`) and encryption with key IDs.
6. `aif catalog export | import`.
7. Admin API writes and the UI pages (with `web/app/types/admin.ts`): [task-0027](../tasks/task-0027-catalog-admin-api.md), [task-0028](../tasks/task-0028-catalog-admin-ui.md).
