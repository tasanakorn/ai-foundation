# task-0029: Docs Control blueprint, light adoption

- Status: done
- Change: [change-0017](../changes/change-0017-docs-control-light.md)
- Spec: none (process); rules in [docs/README.md](../README.md) and [workflow.md](../workflow.md)
- Done when: `docs/README.md` states the audit trail mode (basic), names `GUIDELINE.md` and links each folder README; `workflow.md` describes `Agreed by:`, `Waiting on:` and `docs/INDEX.md`; no rule allows deleting a numbered doc; `docs/INDEX.md` exists; `python scripts/check_docs.py` checks change-0017 section 1.6 and finds 0 problems.

## 1. Plan

1. `docs/README.md`: the `Audit trail:` line, links to the folder READMEs, never delete a numbered doc, files that belong to a numbered doc.
2. `docs/workflow.md`: decisions (`Agreed by:`), `Waiting on:`, `docs/INDEX.md`, change status `dropped`.
3. `CLAUDE.md` section 3 and 4, and the folder READMEs: never delete a numbered doc; update `docs/INDEX.md` with a status.
4. `docs/INDEX.md`.
5. `scripts/check_docs.py`: the four checks of change-0017 section 1.6.

## Result

1. `docs/README.md`: the audit trail is basic (the owner's choice, 2026-11-30; no line, by the blueprint of 2026-11-30), `GUIDELINE.md` as a standard file, links to the folder READMEs, the rules for files that belong to a numbered doc and for never deleting a numbered doc.
2. `docs/workflow.md`: change status `dropped`, and section 6 (decisions, waiting, open work).
3. `CLAUDE.md` sections 3 and 4, and the four folder READMEs: never delete a numbered doc; `GUIDELINE.md`; keep `docs/INDEX.md` current; change and spec headers show `Agreed by:` (a name, not a role) and `Waiting on:`.
4. `docs/INDEX.md`: lists backlogs 0001, 0003 and 0004 as open.
5. `scripts/check_docs.py`: the four checks of change-0017 section 1.6.

## Verification

1. `python scripts/check_docs.py`: 0 problems.
2. On a copy of `docs/` with planted faults (a stray file, a lowercase `guideline.md`, a duplicate number, a bad product file name, a finished doc in `docs/INDEX.md`, an unfinished doc left out, a doc in the wrong group), each one is reported; a `spec-0006-flow.png` beside its spec and a `GUIDELINE.md` in a numbered folder and in `products/` are not.
