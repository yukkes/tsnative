"""Compare all reviewed core fixtures against Node without updating expectations."""
import os
import subprocess
import sys
import tempfile
from pathlib import Path

from catalog import cases, check


def run(name, files):
    with tempfile.TemporaryDirectory() as tmp:
        for key, data in files.items():
            if key == "stdout":
                continue
            path = Path(tmp, key).resolve()
            path.relative_to(Path(tmp).resolve())
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)
        p = subprocess.run(["node", "--experimental-transform-types", "--no-warnings", "input.ts"],
                           cwd=tmp, capture_output=True, timeout=10,
                           env={"PATH": os.environ["PATH"], "TZ": "UTC"})
        if (p.returncode, p.stderr, p.stdout) != (0, b"", files["stdout"]):
            raise SystemExit(f"{name}: exit {p.returncode}, stderr {p.stderr!r}, "
                             f"expected {files['stdout']!r}, got {p.stdout!r}")
        print("PASS", name)


if __name__ == "__main__":
    check()
    selected = set(sys.argv[1:])
    programs = {name: files for name, _, _, files in cases()}
    if selected - programs.keys():
        raise SystemExit(f"Unknown IDs: {sorted(selected - programs.keys())}")
    for name in sorted(selected or programs):
        run(name, programs[name])
