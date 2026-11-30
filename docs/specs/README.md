# Specs

Technical and functional specs: the problem, the design, and the decisions.

## 1. File names

1. Pattern: `spec-<nnnn>-<slug>.<ext>` (for example `spec-0001-example-slug.md`).
2. `<nnnn>` is the next free 4-digit number in this folder. Never reuse a number. Never delete a doc: give it its end status ([docs/README.md](../README.md) section 2.3).
3. `<slug>` is lowercase kebab-case, 2–6 words.

## 2. Suggested header

```markdown
# spec-<nnnn>: <Title>

- Status: draft | review | accepted | built | superseded
- Agreed by: <name, not a role> <date> (spec)
- Waiting on: <question, suggested answer, why; only while waiting>
- Owner: <name>
- Related: <links to backlog items / tasks>
```

## 3. Index

List every doc in [INDEX.md](INDEX.md). Update it, and [docs/INDEX.md](../INDEX.md), whenever you add a doc or change a status.
