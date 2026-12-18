# Core behavior suite

[The catalog](catalog.tsv) maps each observable contract to one small program.
Open `spec/<id>.txtar` for the input and expected stdout. Phase means the
first design review that needs the example. It does not imply native support.

Run from the repository root with Python 3 and Node 24.22.3.

```sh
python3 scripts/catalog.py
python3 scripts/oracle.py
python3 scripts/oracle.py objects/alias-write objects/alias-read
```

Each reviewed program runs in its own temporary directory. The oracle requires
exact stdout, empty stderr and exit 0. Review inputs before execution. Use
local stubs only. Keep compiler diagnostics and Go output checks in Go tests.

## Why these cases stay separate

* Alias tests reverse the writer and reader. Copying in either direction is a bug.
* Presence, deletion and reinsertion observe different consequences of removing a key.
* Spread shares nested references. Deep cloning separates them.
* The four order probes cross different boundaries. Use objects/generic-record-order
  for dictionary constraints, objects/generic-options-order for intersections,
  objects/spread-into-index-signature-order for JSON and bindings/package-observes-keys
  for external enumeration.
* Pair objects/closed with objects/escape when reviewing storage decisions.
  Check the planner's reasons separately from program output.

## Admission rule

Add a case only when a concrete wrong implementation would pass every existing
case in its family. Identify that implementation in review. Minimize the input,
keep one observable contract and verify the expected output independently.
Use a stable behavior ID. Run `python3 scripts/catalog.py --write`, review the
diff and replay the whole suite. Keep the comparison set fixed during a benchmark.

The [original snapshot](https://github.com/yukkes/tsnative/tree/93ab5ffc7ec87d6115aaefe96089b147ea51d93c/spec)
remains available for compatibility audits. These short programs sample risks.
They do not establish complete language or application parity.
