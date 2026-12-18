# tsnative implementation specification

The goal is to let a developer rebuild the same behavior from these chapters.
Read them in order for an overview. For one change, open the chapter that
answers your question and follow its example links.

The [current CLI](TOOLS.md) passes all 30 native core comparisons and
two static ELF checks. The [compatibility report](results/compatibility.md)
separates the historical archive from application entry probes. The chapters
also describe requirements beyond the implemented subset.

| Chapter | Question | Related tasks |
| --- | --- | --- |
| [01 Overview](01_overview.md) | Which component owns a decision? | A01, T03 |
| [02 CLI and build](02_cli_and_build.md) | What happens to the input, output and exit status? | T01, T06–T10 |
| [03 Source and IR](03_source_and_ir.md) | How does an expression become ordered operations? | T02–T05, T18–T19 |
| [04 Values and arrays](04_values_and_arrays.md) | What distinguishes a missing element from undefined? | T12, L05 |
| [05 Objects](05_objects.md) | When are identity, fields and key order preserved? | T13–T16, T21, L01–L03 |
| [06 Calls and control flow](06_calls_and_control.md) | Which receiver, arguments and pending actions survive? | L04, E01–E02 |
| [07 Modules and code generation](07_modules_and_codegen.md) | When may storage change? How often does a module run? | R01–R05, G01–G02, M01–M03 |
| [08 Verification](08_verification.md) | How do I reproduce and interpret a result? | C01–C02, A02, O02, V01–V03 |

## How to use this specification

Use the [task queue](TASKS.md) for dependencies and milestones. Open the
[implementation cards](CARDS.md) for the exact check and pass condition.
The chapters define behavior and design. The [catalog](../spec/catalog.tsv) indexes
executable examples. A task can implement only part of a chapter.

For an alias bug, read chapter 05, replay the two writer directions in chapter
08, then check chapter 07 for a storage decision that copied the object.
Keep this reading order separate from the order in which tasks are scheduled.

Scope covers the core examples and their immediate failure cases. Full ECMAScript,
the complete Node standard library and arbitrary npm packages remain outside
this document. Add a rule and an observable example before expanding support.

## Find a rule by symptom

| Symptom | Read first | Check next |
| --- | --- | --- |
| A failed build overwrote a working binary | 02 §4, output replacement | 02 §6, filesystem tests |
| A valid expression runs twice | 03 §7, evaluation order | 05 §8, spread getters |
| Null, missing and undefined collapse | 04 §§1 and 4, presence and defaults | 05 §6, inherited lookup |
| A field disappears across a generic call | 05 §4, order observers | 07 §6, propagation constraints |
| A callback reads stale state | 06 §§4–5, bindings and lookup | 07 §7, layout decision |
| An exception hides the original error | 06 §6, completion records | 08 §5, raw comparison |
| An initializer runs twice | 07 §5, canonical module graph | 01 §3, lifetime |
| A random difference cannot be reproduced | 08 §6, seed and reduction | 08 §7, evidence |

Run `python3 scripts/check_examples.py` to verify the paired JavaScript
examples in this manual. Run `python3 scripts/oracle.py` separately for the
core catalog. Both commands execute reviewed source code on your machine.
