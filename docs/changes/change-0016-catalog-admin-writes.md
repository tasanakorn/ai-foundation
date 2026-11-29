# change-0016: Manage the catalog in the admin API and UI

- Status: applied (on merge of its pull request)
- Date: 2026-11-29
- Related: [spec-0006](../specs/spec-0006-catalog-database-hot-reload.md) section 8, D46-D49; [task-0027](../tasks/task-0027-catalog-admin-api.md); [task-0028](../tasks/task-0028-catalog-admin-ui.md)

## 1. What changes

1. **Admin API reads:** `GET /admin/v1/catalog` returns the stored catalog (providers with accounts, models with targets), its revision, the catalog mode and whether typed keys can be stored. `GET /admin/v1/catalog/changes` returns the change history.
2. **Admin API writes** (admin role, `catalog.mode: database` only):
   1. Providers: `POST /admin/v1/providers`, `PUT` and `DELETE /admin/v1/providers/{name}`.
   2. Accounts: `POST /admin/v1/providers/{name}/accounts`, `PUT` and `DELETE /admin/v1/providers/{name}/accounts/{account}`.
   3. Models: `POST /admin/v1/models`, `PUT` and `DELETE /admin/v1/models/{name}`.
   4. Every write needs `If-Match: <revision>`. Missing: `428`. Stale: `412`. File mode: `409`.
3. **Keys:** an account key is sent as a reference (`env:NAME`, `file:/path`) or as a value. A value is stored encrypted and needs `catalog.secret_keys`. Keys are never returned, only their form and the last 4 characters.
4. **Validate:** `POST /admin/v1/catalog/validate` checks a whole catalog in the config file format (YAML or JSON) without saving it.
5. **A write must load:** before it commits, the gateway builds the new catalog on the node that takes the write, with its keys. A key reference that does not resolve there is refused with `400`.
6. **Admin UI:** the Providers page can add, edit and delete providers and accounts. The Models page can add, edit and delete models with their targets, and shows the change history. In file mode, or for a viewer, the pages stay read-only.

## 2. Why

1. Today a catalog change in database mode needs a shell on a gateway host (`aif catalog import` or `set-key`). Spec-0006 section 8 planned the admin API and UI for this.
2. Keys typed into the UI are the reason encrypted keys exist (spec-0006 section 4.4).

## 3. Impact

1. Public API (`/v1`, `/anthropic`): no change.
2. Admin API: new endpoints listed in section 1. `GET /admin/v1/models` and `GET /admin/v1/providers` stay as they are (they show what the node serves, not what is stored).
3. Spec-0006 section 8: the shape changes from `PATCH` to `PUT` (whole object), create is `POST` on the collection, and four decisions are added (D46-D49).
4. Config: no new setting. Typed keys need the existing `catalog.secret_keys` (`AIF_CATALOG_SECRET_KEY`).
5. Data: no migration. Writes use the existing catalog tables, revision and change rows.
6. NATS: no change. Writes publish the existing `aif.control.v1.catalog_changed`.
7. Web: `web/app/types/admin.ts` gains the catalog types.
8. Product doc: one line, the catalog can be managed in the admin UI.

## 4. Left out

1. `passthrough`: stays as set by the file or `aif catalog import`.
2. Renaming a provider, account or model: delete it and add it again.
3. Rollback to an older revision from the history (spec-0006 open question 2).

## 5. Roll back

1. Go back to the previous release. There is no migration, so nothing has to be undone in the database.
2. Catalog changes made through the API stay in the database and keep working with the older release.
