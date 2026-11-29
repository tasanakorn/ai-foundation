# task-0027: Catalog writes in the admin API

- Status: done
- Change: [change-0016](../changes/change-0016-catalog-admin-writes.md)
- Spec: [spec-0006](../specs/spec-0006-catalog-database-hot-reload.md) section 8, D46-D49
- Done when: an admin can add, replace and delete providers, accounts and models through the admin API in database mode; every write needs a current `If-Match`, is validated and built (keys included) before it commits, and reaches the other nodes; file mode and viewers are refused; keys are never returned.

## 1. Plan

1. `catalog` package:
   1. `Normalize` writes the defaults into a stored catalog (D49).
   2. `Manager.Write`: refuse file mode, run the change, normalize, build with keys (D47), commit with the revision check, then publish and reload.
   3. API types: provider and account views (no key, `key_form`, `key_hint`, `cooldown` as a string) and inputs (`key_ref` or `api_key`).
2. Admin API: `GET /catalog`, `GET /catalog/changes`, `POST /catalog/validate`, and the writes of spec-0006 section 8.2. `If-Match` (428, 412), file mode (409), not found (404), exists (409), invalid (400).
3. Wiring: `app` passes the catalog manager to the admin handler.
4. Tests: create, replace, delete for each object; reorder accounts; stale and missing `If-Match`; file mode; viewer; typed key stored encrypted and never returned; typed key without `catalog.secret_keys`; a key reference that does not resolve; a delete that breaks a model; validate; the change reaches a peer node.
5. Docs: CHANGELOG `[Unreleased]`.

## Result

1. `catalog` package: `Normalize` (D49), `Manager.Write` (file mode refused, change, normalize, build with keys on this node (D47), commit with the revision check, publish and reload), views and inputs in `edit.go`, and `ParseCheck` for validate.
2. Admin API (`internal/admin/catalog.go`): the endpoints of spec-0006 section 8. Error codes: `revision_required` (428), `stale_revision` (412), `catalog_managed_by_file` (409), `already_exists` (409), `not_found` (404), `no_secret_key` and `invalid_catalog` (400). Every write answers with the whole catalog and an `ETag`. The change history names the actor and says when a key was set, never the key.
3. Validate uses the new `config.ParseCatalogNoEnv`: `${NAME}` is not looked up in the gateway's environment, so no variable value can show up in an answer.
4. Tests (`internal/gateway/catalog_admin_test.go`): every write kind, defaults stored, typed key used upstream and never returned, key kept on replace, account order, 17 refusals with no commit, file mode, a peer node reloads, validate.
5. Not done: no test with a viewer session; the role check is the existing one for every admin write (`authenticate`).

## Verification

1. `make -C gateway vet test`: all pass.
