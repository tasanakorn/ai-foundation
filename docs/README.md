# Docs

All project documentation. Each folder has its own `README.md` with its rules.

The audit trail is basic: there is no `Audit trail: extended` line here. An agent may make the three decisions of [workflow.md](workflow.md) section 6 (scope, spec, accepted result) and records each one with `Agreed by:`. Push, PR and merge still need the owner's approval (`CLAUDE.md`).

## 1. Folders

| Folder                   | Purpose                              | Kind      | Rules                        |
| ------------------------ | ------------------------------------ | --------- | ---------------------------- |
| [`products/`](products/) | Product overviews, goals, personas   | —         | [README](products/README.md) |
| [`changes/`](changes/)   | Change records: what changed and why | `change`  | [README](changes/README.md)  |
| [`specs/`](specs/)       | Technical and functional specs       | `spec`    | [README](specs/README.md)    |
| [`tasks/`](tasks/)       | Concrete, scoped units of work       | `task`    | [README](tasks/README.md)    |
| [`backlogs/`](backlogs/) | Ideas and requests not yet scheduled | `backlog` | [README](backlogs/README.md) |

[INDEX.md](INDEX.md) lists the work that is not finished, from all folders.

## 2. File names

1. Numbered docs: `<kind>-<nnnn>-<slug>.<ext>`
   1. `<kind>` — `change`, `spec`, `task`, or `backlog`.
   2. `<nnnn>` — 4-digit, zero-padded, per-kind sequence. Use the next free number. Never reuse one.
   3. `<slug>` — lowercase kebab-case (`a-z`, `0-9`, `-`), 2–6 words.
   4. `<ext>` — usually `md`.
2. A file that belongs to a numbered doc, such as an image, takes the same `<kind>-<nnnn>` and its own slug: `spec-0007-login-flow.png` belongs to `spec-0007-email-login.md`.
3. Never delete a numbered doc. Give it its end status instead (change `dropped`, spec `superseded`, task `dropped`, backlog `rejected`), so its number is never given again.
4. Other files: `<slug>.<ext>` (for example `products/ai-gateway.md`).
5. Reserved names:
   1. `README.md` — explains a folder.
   2. `INDEX.md` — optional listing of a folder's files.
   3. `GUIDELINE.md` — a folder's longer rules, split out of its `README.md` when they pass about one screen. At most one per folder; link it from the README.
   4. Uppercase marks these standard files. Every other file is lowercase.
6. A numbered folder holds only its numbered files, `README.md`, `INDEX.md` and `GUIDELINE.md`.

## 3. Examples

| Path                                      | Why                         |
| ----------------------------------------- | --------------------------- |
| `products/ai-gateway.md`                  | Product doc, slug only      |
| `changes/change-0001-move-to-k8s.md`      | First change record         |
| `specs/spec-0004-model-routing.md`        | Fourth spec                 |
| `tasks/task-0012-add-gpu-node-pool.md`    | Twelfth task                |
| `backlogs/backlog-0007-cost-dashboard.md` | Backlog uses kind `backlog` |

## 4. Workflow

Follow [workflow.md](workflow.md): every change starts with a change document (`draft`), then the product and spec documents, then the tasks, then the code. Ideas that are not scheduled go to `backlogs/`.
