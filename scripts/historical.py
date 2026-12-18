"""Compare native output to the 384 pinned archives without running archived scripts."""
import argparse
import csv
import hashlib
import io
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

CATALOG = "70e42538d874d80954b34b4dda6b05b380f96956e6afb9cdf246dfb6a60e7408"


def trial(compiler, raw):
    sections = re.split(rb"^-- (.+?) --\n", raw, flags=re.M)
    files = dict(zip(sections[1::2], sections[2::2]))
    with tempfile.TemporaryDirectory() as tmp:
        for key, data in files.items():
            if not key.endswith(b".ts"):
                continue
            path = Path(tmp, key.decode()).resolve()
            path.relative_to(Path(tmp).resolve())
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)
        env = dict(os.environ, TSNATIVE_KEY_ADAPTER="demo-pkg#keyList")
        build = subprocess.run([compiler, "build", "input.ts", "-o", "app"],
                               cwd=tmp, env=env, capture_output=True, timeout=120)
        if build.returncode:
            if build.returncode == 1 and re.match(rb"[^\n]+\.ts:\d+:\d+:", build.stderr):
                return "unsupported"
            return "build-failure"
        if build.stdout or build.stderr:
            return "compiler-output"
        result = subprocess.run([Path(tmp, "app")], cwd=tmp,
                                env={"PATH": "", "TZ": "UTC"}, capture_output=True, timeout=5)
        if result.returncode or result.stderr or result.stdout != files[b"stdout"]:
            return "mismatch"
        return "pass"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("checkout", type=Path)
    parser.add_argument("compiler", type=Path)
    args = parser.parse_args()
    root = args.checkout / "spec"
    catalog = (root / "catalog.tsv").read_bytes()
    if hashlib.sha256(catalog).hexdigest() != CATALOG:
        sys.exit("Unexpected catalog revision")
    passed = 0
    for row in csv.DictReader(io.StringIO(catalog.decode()), delimiter="\t"):
        name = row["id"]
        path = root / "testdata/legacy" / (name + ".txtar")
        if not path.is_file():
            status = "missing"
        else:
            raw = path.read_bytes()
            if hashlib.sha256(raw).hexdigest() != row["sha256"]:
                sys.exit(f"Archive drift: {name}")
            try:
                status = trial(args.compiler.resolve(), raw)
            except subprocess.TimeoutExpired:
                status = "timeout"
        print(name, status, sep="\t", flush=True)
        passed += status == "pass"
    return 0 if passed == 384 else 1


if __name__ == "__main__":
    sys.exit(main())
