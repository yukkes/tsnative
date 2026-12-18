"""Replay reviewed JavaScript examples in the numbered manual chapters."""
import difflib
import os
from pathlib import Path
import subprocess
import tempfile

DOCS = Path(__file__).resolve().parents[1] / "docs"


def pairs(path):
    lines = path.read_text(encoding="utf-8").splitlines(keepends=True)
    for i, line in enumerate(lines):
        if line.strip() != "```js":
            continue
        label = f"{path.name}:{i + 1}"
        try:
            end = lines.index("```\n", i + 1)
            if lines[end + 1] != "```text\n":
                raise ValueError
            last = lines.index("```\n", end + 2)
        except (ValueError, IndexError):
            raise SystemExit(f"{label}: expected paired js and text blocks")
        yield label, "".join(lines[i + 1:end]), "".join(lines[end + 2:last])


def main():
    count = 0
    for path in sorted(DOCS.glob("[0-9][0-9]_*.md")):
        for label, source, expected in pairs(path):
            with tempfile.TemporaryDirectory() as tmp:
                try:
                    result = subprocess.run(
                        ["node", "--input-type=module", "-"], input=source.encode(),
                        cwd=tmp, capture_output=True, timeout=10,
                        env={"PATH": os.environ["PATH"], "TZ": "UTC"})
                except subprocess.TimeoutExpired:
                    raise SystemExit(f"{label}: timeout")
            if result.returncode or result.stderr or result.stdout != expected.encode():
                diff = difflib.unified_diff(
                    expected.splitlines(True), result.stdout.decode(errors="replace").splitlines(True),
                    "expected", "actual")
                raise SystemExit(f"{label}: exit {result.returncode}, stderr {result.stderr!r}\n"
                                 + "".join(diff))
            count += 1
            print("PASS", label)
    if not count:
        raise SystemExit("No examples found")
    print(count, "examples matched")


if __name__ == "__main__":
    main()
