# change-0017: Docs Control blueprint, light adoption

- Status: draft
- Date: 2026-11-30
- Agreed by: project owner 2026-11-30 (scope: light level)
- Waiting on: `Audit trail: yes` or `no`? Suggest `no`: an agent already writes specs and starts tasks without a separate sign-off, and the owner still approves every push, PR and merge (CLAUDE.md). Use `yes` if the project must record who approved each scope, spec and result.
- Related: [task-0029](../tasks/task-0029-docs-control-light.md); [docs/README.md](../README.md); [workflow.md](../workflow.md); [CLAUDE.md](../../CLAUDE.md) sections 3 and 4

## 1. What changes

Parts of the owner's Docs Control blueprint (sections 3, 7, 8.3, 10.5, 13) are adopted. The status sets and doc shapes of this repo stay as they are.

1. **Never delete a numbered doc.** Mark it with its end status instead, so its number is never given again. Changes gain the status `dropped` for a change that is given up before it applies.
2. **Audit trail line:** `docs/README.md` says `Audit trail: yes` or `no`. It sets who may make the three decisions: the scope of a change, the spec before tasks start, and that the result is accepted.
3. **Decisions are written down:** a change or spec gets one `- Agreed by: <who> <date> (<what>)` line per decision, under its status line.
4. **Waiting on:** a doc that needs a decision or an outside answer gets a `- Waiting on:` line: the question, the suggested answer and why.
5. **`docs/INDEX.md`:** one overview of the work that is not finished, in three groups: Waiting, Doing, Open. Finished docs stay only in their folder index.
6. **Checks** in `scripts/check_docs.py`:
   1. A numbered folder holds only its numbered files, `README.md`, `INDEX.md` and guidelines linked from its README.
   2. No two docs (`.md`) in one numbered folder share a number. Other files of one doc, such as an image, share it on purpose.
   3. Files in `docs/` and `docs/products/` are named `<slug>.<ext>`.
   4. `docs/INDEX.md` lists exactly the docs that are not finished, each with its status group.
7. `docs/README.md` links to each folder README.

## 2. Why

1. The owner updated the Docs Control blueprint (2026-11-29) and asked to apply it here.
2. The owner chose the light level (2026-11-30). Blueprint sections 8 to 13 are still proposals, and one status set for every kind would rewrite the status of about 54 docs for little gain.

## 3. Impact

1. Docs, `CLAUDE.md` and `scripts/check_docs.py` only. No code, config, API, data or NATS contract change.
2. Product doc: no update. Users of the gateway see no difference.
3. Specs: none; this is a process change.
4. Existing docs are not rewritten. `Agreed by:` lines start with this change.

## 4. Left out

1. One status set for every kind (`open`, `doing`, `waiting`, `done`, `dropped`) and the plain `Status:` line form (blueprint section 9).
2. Index columns `Waiting on` and `Links` in the folder indexes (blueprint section 10.3). Only `docs/INDEX.md` has `Waiting on`.
3. The task shape Goal, Links, Done when, Check, Notes (blueprint section 11.1). Tasks keep "Done when", Plan, Result and Verification.

## 5. Roll back

1. Revert the commit. Nothing else depends on it.
