# task-0028: Catalog pages in the admin UI

- Status: done
- Change: [change-0016](../changes/change-0016-catalog-admin-writes.md)
- Spec: [spec-0006](../specs/spec-0006-catalog-database-hot-reload.md) section 8
- Done when: an admin can add, edit and delete providers, accounts and models (with targets) from the Providers and Models pages, and see the change history; viewers and file mode see read-only pages; a stale revision shows a clear message and reloads.

## 1. Plan

1. `web/app/types/admin.ts`: catalog view and input types (same as the API in task-0027).
2. Providers page: add and edit provider (type, base URL, Anthropic settings, policy, sticky, tries, rest), delete; add, edit and delete accounts (key as reference or typed value, weight, overrides, credit); account order.
3. Models page: add, edit and delete models with their targets (provider, upstream model, weight, formats, price), target order; change history.
4. Read-only in file mode and for viewers. A `412` reloads the catalog and asks the admin to try again.
5. Check: `pnpm typecheck` and `pnpm build`.

## Result

1. `useCatalog` composable: loads `GET /catalog`, sends each write with `If-Match`, takes the new catalog from the answer, and on `412` reads the catalog again and says so.
2. Providers page: Add provider (with its first account), Edit, Delete; per account: Edit, Move up or down, Delete; a Key column (reference, or "encrypted, ...last 4"). Dialogs: `ProviderModal`, `AccountModal`, `AccountFields`.
3. Models page: Add model, Edit, Delete (`ModelModal`, targets in order with price, weight and formats) and History (`CatalogHistory`).
4. Buttons show only for admins in database mode; file mode shows a notice.
5. Not done: not tried in a browser yet, only type-checked and built.

## Verification

1. `cd web && pnpm typecheck && pnpm build`: pass.
