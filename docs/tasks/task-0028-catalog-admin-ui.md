# task-0028: Catalog pages in the admin UI

- Status: todo
- Change: [change-0016](../changes/change-0016-catalog-admin-writes.md)
- Spec: [spec-0006](../specs/spec-0006-catalog-database-hot-reload.md) section 8
- Done when: an admin can add, edit and delete providers, accounts and models (with targets) from the Providers and Models pages, and see the change history; viewers and file mode see read-only pages; a stale revision shows a clear message and reloads.

## 1. Plan

1. `web/app/types/admin.ts`: catalog view and input types (same as the API in task-0027).
2. Providers page: add and edit provider (type, base URL, Anthropic settings, policy, sticky, tries, rest), delete; add, edit and delete accounts (key as reference or typed value, weight, overrides, credit); account order.
3. Models page: add, edit and delete models with their targets (provider, upstream model, weight, formats, price), target order; change history.
4. Read-only in file mode and for viewers. A `412` reloads the catalog and asks the admin to try again.
5. Check: `pnpm typecheck` and `pnpm build`.
