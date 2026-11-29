# task-0029: Docs Control blueprint, light adoption

- Status: doing
- Change: [change-0017](../changes/change-0017-docs-control-light.md)
- Spec: none (process); rules in [docs/README.md](../README.md) and [workflow.md](../workflow.md)
- Done when: `docs/README.md` has the audit trail line and links each folder README; `workflow.md` describes `Agreed by:`, `Waiting on:` and `docs/INDEX.md`; no rule allows deleting a numbered doc; `docs/INDEX.md` exists; `python scripts/check_docs.py` checks change-0017 section 1.6 and finds 0 problems.

## 1. Plan

1. `docs/README.md`: the `Audit trail:` line, links to the folder READMEs, never delete a numbered doc, files that belong to a numbered doc.
2. `docs/workflow.md`: decisions (`Agreed by:`), `Waiting on:`, `docs/INDEX.md`, change status `dropped`.
3. `CLAUDE.md` section 3 and 4, and the folder READMEs: never delete a numbered doc; update `docs/INDEX.md` with a status.
4. `docs/INDEX.md`.
5. `scripts/check_docs.py`: the four checks of change-0017 section 1.6.
