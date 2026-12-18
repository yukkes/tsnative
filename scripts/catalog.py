"""Validate the core specification and build its review index."""
import argparse
import re
from pathlib import Path

SPEC = Path(__file__).resolve().parents[1] / "spec"
INDEX = SPEC / "catalog.tsv"


def cases():
    seen = set()
    for path in sorted(SPEC.rglob("*.txtar")):
        name = path.relative_to(SPEC).with_suffix("").as_posix()
        if not re.fullmatch(r"[a-z]+/[a-z0-9-]+", name):
            raise ValueError(name)
        parts = re.split(rb"^-- (.+?) --\n", path.read_bytes(), flags=re.M)
        phase, summary = parts[0].decode().strip().split(" | ")
        if not re.fullmatch(r"P[2-9]", phase) or not summary or "\n" in summary or "\t" in summary:
            raise ValueError(name)
        files = {}
        for raw, data in zip(parts[1::2], parts[2::2]):
            key = raw.decode()
            if key in files or not re.fullmatch(r"(?:[\w-]+/)*(?:[\w-]+(?:\.d)?\.(?:ts|js|json)|stdout)", key):
                raise ValueError((name, key))
            files[key] = data
        if not files.get("input.ts") or "stdout" not in files:
            raise ValueError(name)
        inputs = tuple(sorted((k, v) for k, v in files.items() if k != "stdout"))
        if inputs in seen:
            raise ValueError("duplicate program " + name)
        seen.add(inputs)
        yield name, phase, summary, files


def check(write=False):
    rows = ["id\tphase\tcontract"]
    for name, phase, summary, _ in cases():
        rows.append(f"{name}\t{phase}\t{summary}")
    if len(rows) == 1:
        raise ValueError("empty suite")
    data = ("\n".join(rows) + "\n").encode()
    if write:
        INDEX.write_bytes(data)
    if INDEX.read_bytes() != data:
        raise SystemExit("Catalog drift. Review changes before running with --write.")
    print(len(rows)-1, "contracts")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--write", action="store_true")
    check(parser.parse_args().write)
