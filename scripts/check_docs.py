"""Check the docs folder: names, numbers, indexes, statuses and links (docs/README.md,
docs/workflow.md section 6, CLAUDE.md sections 3 and 4).

Run: python scripts/check_docs.py [--chars]
Exit 1 on any problem. --chars also reports characters a normal keyboard does not
type (em dash, smart quotes, arrows); that part only reports and never fails.
Standard library only.
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DOCS = ROOT / "docs"
KINDS = {"changes": "change", "specs": "spec", "tasks": "task", "backlogs": "backlog"}
ROW = re.compile(r"^\|\s*\[([a-z]+-\d{4})\]\(([^)]+)\)\s*\|[^|]*\|\s*([a-z]+)\s*\|")
STATUS = re.compile(r"^- Status:\s*([a-z]+)", re.M)
WAITING = re.compile(r"^- Waiting on:", re.M)
SLUG = re.compile(r"[a-z0-9]+(-[a-z0-9]+)*\.[a-z]+")
RESERVED = {"README.md", "INDEX.md"}
# docs/INDEX.md groups (docs/workflow.md section 6.3); a status not listed here is finished.
GROUP = {
    "change": {"draft": "Doing"},
    "spec": {"draft": "Doing", "review": "Doing"},
    "task": {"doing": "Doing", "todo": "Open"},
    "backlog": {"open": "Open"},
}
FINISHED = {
    "change": {"applied", "reverted", "dropped"},
    "spec": {"accepted", "built", "superseded"},
    "task": {"done", "dropped"},
    "backlog": {"accepted", "rejected"},
}
LINK = re.compile(r"\]\(([^)\s]+)\)")


def check_index(folder: str, kind: str) -> list[str]:
    d = DOCS / folder
    errors = []
    readme = (d / "README.md").read_text() if (d / "README.md").exists() else ""
    guides = set(LINK.findall(readme))
    numbers: dict[str, list[str]] = {}
    for f in sorted(p for p in d.iterdir() if p.is_file()):
        name = f.name
        if name in RESERVED:
            continue
        if not name.startswith(f"{kind}-"):
            if not (SLUG.fullmatch(name) and name in guides):
                errors.append(f"{folder}/{name}: not a {kind} doc, README.md, INDEX.md or a guideline linked from README.md")
            continue
        if not re.fullmatch(rf"{kind}-\d{{4}}-[a-z0-9]+(-[a-z0-9]+)*\.[a-z]+", name):
            errors.append(f"{folder}/{name}: name does not match {kind}-<nnnn>-<slug>.<ext>")
        elif name.endswith(".md"):
            numbers.setdefault(name[: len(kind) + 5], []).append(name)
    for num, names in numbers.items():
        if len(names) > 1:
            errors.append(f"{folder}: {num} is used by {len(names)} docs: {', '.join(names)}")
    docs = {p.name: p for p in d.glob(f"{kind}-*.md")}
    index = d / "INDEX.md"
    if not index.exists():
        return errors + [f"{folder}/INDEX.md: missing"]
    listed = {}
    for line in index.read_text().splitlines():
        m = ROW.match(line)
        if m:
            listed[m.group(2)] = m.group(3)
    for name in sorted(set(docs) - set(listed)):
        errors.append(f"{folder}/{name}: not listed in INDEX.md")
    for name in sorted(set(listed) - set(docs)):
        errors.append(f"{folder}/INDEX.md: lists {name}, which does not exist")
    for name, status in listed.items():
        if name not in docs:
            continue
        m = STATUS.search(docs[name].read_text())
        if m and m.group(1) != status:
            errors.append(f"{folder}/{name}: status {m.group(1)}, but INDEX.md says {status}")
    return errors


def check_slug_names(d: Path) -> list[str]:
    """docs/ and docs/products/ (with any sub-folders) hold <slug>.<ext> files only."""
    errors = []
    files = [p for p in d.iterdir() if p.is_file()] if d == DOCS else [p for p in d.rglob("*") if p.is_file()]
    for f in sorted(files):
        if f.name not in RESERVED and not SLUG.fullmatch(f.name):
            errors.append(f"{f.relative_to(ROOT)}: name does not match <slug>.<ext>")
    return errors


def check_open_index() -> list[str]:
    """docs/INDEX.md lists exactly the docs that are not finished, in the right group."""
    errors = []
    want = {}  # docs/INDEX.md link -> group
    for folder, kind in KINDS.items():
        for doc in sorted((DOCS / folder).glob(f"{kind}-*.md")):
            text = doc.read_text()
            m = STATUS.search(text)
            status = m.group(1) if m else ""
            if status in FINISHED[kind]:
                continue
            group = GROUP[kind].get(status)
            if group is None:
                errors.append(f"{doc.relative_to(ROOT)}: status {status or '(none)'} is not a {kind} status (docs/workflow.md section 4)")
                continue
            want[f"{folder}/{doc.name}"] = "Waiting" if WAITING.search(text) else group
    index = DOCS / "INDEX.md"
    if not index.exists():
        return errors + ["docs/INDEX.md: missing"]
    got, group = {}, ""
    for line in index.read_text().splitlines():
        if line.startswith("## "):
            group = line[3:].strip()
        m = re.match(r"^\|\s*\[[a-z]+-\d{4}\]\(([^)]+)\)", line)
        if m:
            got[m.group(1)] = group
    for link in sorted(set(want) - set(got)):
        errors.append(f"docs/INDEX.md: {link} is not finished, so list it under {want[link]}")
    for link in sorted(set(got) - set(want)):
        what = "does not exist" if not (DOCS / link).exists() else "is finished; it belongs only in its folder index"
        errors.append(f"docs/INDEX.md: lists {link}, which {what}")
    for link in sorted(set(got) & set(want)):
        if got[link] != want[link]:
            errors.append(f"docs/INDEX.md: {link} is under {got[link]}, but its status line puts it under {want[link]}")
    return errors


def check_links(path: Path) -> list[str]:
    errors = []
    text = re.sub(r"```.*?```", "", path.read_text(), flags=re.S)
    text = re.sub(r"`[^`\n]*`", "", text)
    for target in LINK.findall(text):
        if re.match(r"[a-z]+:", target) or target.startswith("#"):
            continue
        file = target.split("#", 1)[0]
        if file and not (path.parent / file).exists():
            errors.append(f"{path.relative_to(ROOT)}: broken link {target}")
    return errors


def report_chars(paths: list[Path]) -> None:
    for path in paths:
        for n, line in enumerate(path.read_text().splitlines(), 1):
            odd = sorted({c for c in line if ord(c) > 126})
            if odd:
                print(f"note: {path.relative_to(ROOT)}:{n}: {' '.join(odd)}")


def main() -> int:
    errors = []
    for folder, kind in KINDS.items():
        errors += check_index(folder, kind)
    errors += check_slug_names(DOCS) + check_slug_names(DOCS / "products")
    errors += check_open_index()
    paths = sorted(DOCS.rglob("*.md")) + [ROOT / "CLAUDE.md", ROOT / "README.md", ROOT / "CHANGELOG.md"]
    for path in paths:
        errors += check_links(path)
    if "--chars" in sys.argv:
        report_chars(paths)
    for e in errors:
        print(f"error: {e}")
    print(f"docs check: {len(errors)} problem(s)")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
