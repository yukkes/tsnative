"""Validate local document targets and the ordered task graph."""
import re
from pathlib import Path

root = Path(__file__).resolve().parents[1]
seen = set()
for line in (root / "docs/TASKS.md").read_text().splitlines():
    if not line.startswith("| ["):
        continue
    task = line.split("] | [")[1].split()[0]
    deps = line.split("|")[-2].strip()
    if task in seen or (deps != "None" and not set(deps.split(", ")) <= seen):
        raise ValueError(line)
    seen.add(task)
for doc in [*root.glob("*.md"), *root.glob("docs/*.md"), root / "spec/README.md"]:
    for url in re.findall(r"\]\(([^)]+)\)", doc.read_text()):
        if url.startswith("https://"):
            continue
        path, _, anchor = url.partition("#")
        target = doc.parent / path
        if not target.is_file() or (anchor and "## " + anchor.upper() not in target.read_text().splitlines()):
            raise ValueError((doc, url))
chapters = sorted((root / "docs").glob("[0-9][0-9]_*.md"))
index = (root / "docs/README.md").read_text()
for chapter in chapters:
    if f"]({chapter.name})" not in index:
        raise ValueError(f"Missing chapter link for {chapter.name}")
linked = set()
for chapter in chapters:
    linked.update(re.findall(r"\]\(\.\./spec/([^()]+\.txtar)\)", chapter.read_text()))
expected = {p.relative_to(root / "spec").as_posix() for p in (root / "spec").rglob("*.txtar")}
if expected != linked:
    raise ValueError(f"Check chapter references: {sorted(expected ^ linked)}")
print(len(chapters), "chapters,", len(linked), "referenced contracts")
print(len(seen), "tasks, links and dependencies OK")
