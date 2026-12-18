# 08. Verification and evidence

## 1. Run the current tools

From the repository root, with Python 3 and Node 24.22.3, run the following.

```sh
python3 scripts/check_plan.py
python3 scripts/catalog.py
python3 scripts/oracle.py objects/alias-write objects/alias-read
python3 scripts/oracle.py
```

| Tool | Input | Success | Failure examples |
| --- | --- | --- | --- |
| check_plan.py | Queue, chapter references and local links | Reports task count | Forward dependency, missing file or unreferenced core case |
| catalog.py | spec/**/*.txtar | Reports contract count | Duplicate program, invalid section or stale catalog |
| oracle.py | Zero or more exact IDs | One PASS line per selected program | Unknown ID, timeout, stream mismatch or nonzero exit |

With no IDs the oracle runs all cases in sorted order. It stops on the first
failure. Only run reviewed fixtures. A temporary directory isolates files but
does not sandbox program execution.

## 2. File format

The ID is the path relative to spec without the .txtar suffix. The first
line contains a review phase P2 through P9, a vertical bar and the contract.
Each section begins with a marker on its own line. For example, the
[hello fixture](../spec/basics/hello.txtar) contains the following.

```text
P2 | Print a single string.
-- input.ts --
console.log("hello")
-- stdout --
hello
```

The newline after hello is part of the expectation. Section names are unique.
The oracle writes input.ts and any supporting files into a fresh directory.
It keeps stdout in memory and runs Node with type transformation enabled,
warnings suppressed, UTC and a ten-second timeout. Success requires exact
stdout bytes, empty stderr and exit status zero.

After an intentional contract change, review the input and expected output.
Use `python3 scripts/catalog.py --write` to regenerate the index. This command
never regenerates expected output. Replay the affected cases and the full suite.

## 3. Planned native acceptance

For each ID record Node, native baseline and optimized results separately.
Start native entries as pending. A compiler rejection is unsupported. A crash,
timeout or different result is a failure. Record the command and first differing
stream or exit status. Do not count unrun cases as passing.

For a failure, preserve the smallest counterexample. Compare it with the
nearest passing case. If only optimized mode differs, inspect the storage
decision and the facts that allowed it. If both modes differ, trace the
ordered operations and runtime effects before changing the printer.
Use the protocol in section 8 for application and size claims.

## 4. Check the examples in this manual

```sh
python3 scripts/check_examples.py
```

The checker runs each js block as an ES module with its following text
block in a numbered chapter. Each pair is an independent program with
expected stdout. A final newline counts. The checker uses Node in a fresh
directory for each pair. A nonzero exit, stderr output, timeout or mismatched
line fails the check. TypeScript fragments, negative inputs, pseudocode
and Go excerpts illustrate individual steps and are outside this check.

The manual examples probe boundary conditions. The catalog defines the
small native acceptance suite. Promote a manual example into the catalog
only when it catches a distinct implementation error in the supported subset.

## 5. Read a failing comparison

Consider the alias-write program with expected output `second`. If a new
compiler prints `first`, collect evidence in this order.

| Observation | Next inspection |
| --- | --- |
| Node also prints first | Inspect fixture version, input bytes and staged dependencies |
| Node prints second, both native modes print first | Check for duplicate allocations and a missing Set |
| Baseline prints second, optimized prints first | Check alias propagation and stale field-load reuse |
| Both print second but a process fails | Preserve the exit code and stderr. Inspect runtime shutdown |
| Results alternate across runs | Save the seed and compare module order, map iteration and job scheduling |

Compare raw bytes before displaying a line diff. Do not trim spaces, merge
streams or discard a missing final newline. Compare compiler status before
attempting execution. A failed build must never run a previous executable.

## 6. Planned property and differential tests

Use a reproducible integer seed to choose a small sequence of operations
on ordinary objects. Generate only syntax supported by all compared modes.
Log the seed, source, tool versions, build flags and observed bytes.

| Generated operation | Property to check |
| --- | --- |
| Create a second name then write a data field | Both names observe the same value |
| Delete then set a non-index key | The key moves to the end of its string group |
| Overwrite a present key | Its enumeration position stays fixed |
| Clone an object with two references to the same child | The clone shares one new child across both references |
| Append through an array alias | Both lengths and the last occupied index agree |

Run the identical input on Node and both compiler modes. If a mismatch
appears, remove one statement at a time. Keep a removal only if the program
remains valid and reproduces the same failure category. Then simplify keys
and literals. Preserve the smallest known failing program with the original
seed. A compiler rejection is a different failure from incorrect stdout.

## 7. Evidence for a completed behavior

A useful handoff includes the exact example ID, chapter section, command,
expected bytes, observed bytes, mode and exit status. Keep a separate row
per mode. A missing run stays pending. Do not infer support for other cases
in a family from one passing example. The release comparison in section 8
uses a separate fixed population so adding a small example cannot hide a
lost application test.

## 8. Compare with scriptgo2

[Upstream evidence](https://github.com/yukkes/scriptgo2/blob/4be35856afd5c0e2ece1272eb4157654ec434d80/docs/VERIFIED_CHECKPOINT.md)
reports 5,907 tsc cases and 44 Pi 1.8.0 mock scenarios. The checkpoint used
Go 1.27.5 and Node 24.24.0. Local oracle checks used Node 24.22.3.
Repeat both sides with identical tools before drawing conclusions.

Use a disposable checkout at the corpus pin. Reconstruct its adjacent runtime
from ad37c65cc7712df5af9807dab74d4ebf3147131f and the checkpoint patch.
Verify tree 2408d280ee36ce3b898e8c103bb21c304cc8b796. Keep fixtures, library
paths, mock services, CPU, Go flags, environment and dependency revisions fixed.
Run one heavy job at a time with external network disabled.

| Measure | Proposed target relative to scriptgo2 |
| --- | --- |
| Core specs | Every catalog ID matched, zero missing |
| Historical compatibility | Compare the [pinned 384 cases](https://github.com/yukkes/tsnative/tree/93ab5ffc7ec87d6115aaefe96089b147ea51d93c/spec) separately at release time. Report missing cases and regressions |
| tsc diagnostics and output | 5,907 matched with identical library layout |
| Pi mock E2E | 44 matched |
| Pi upstream | Preserve every previously passing case on the same revision |
| ELF .text bytes | At most 80% |
| Peak build RSS | At most 70% |
| Incremental build time | At most 30% |
| Program wall time | At most 100% |
| Delivery | Linux amd64, CGO disabled, no PT_INTERP or DT_NEEDED |

These budgets are proposals. Performance values for both projects are
unmeasured here. Measure the same Pi CLI build and fixed offline invocation.
Capture compiler and Go build separately and end to end. Use separate empty
GOCACHE directories for cold trials. Warm each cache, change the same leaf
literal, rebuild, restore and repeat. Alternate projects for five measured
pairs. Save raw observations and medians. Report variance and repeat noisy
comparisons. Use GNU time -v for elapsed time and maximum RSS, size -A for
.text and stat for total bytes. Report executable bytes and generated Go
bytes separately. Compare candidate median divided by baseline median.

Store reports under docs/results with date, revisions, host, exact commands,
flags, raw data, units, exit codes and missing inputs. Compare passing IDs,
timeouts and skips separately. Keep aspirational budgets distinct from the
measured regression limits enforced in CI.
