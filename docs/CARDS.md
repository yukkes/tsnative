# Implementation cards

Use the [queue](TASKS.md) for prerequisites and the [manual](README.md) for behavior.
Find the heading for your task ID. Read only that card and the relevant chapter.
Paths are relative to the repository root. Include adjacent tests.
Test names are deliverables. Format edited Go files and confirm that the named
test ran. Go can succeed with zero matching tests. Run the common checks in
[AGENTS.md](../AGENTS.md). Use Linux amd64 for release checks.
For report tasks, attach the required evidence in addition to running the command.

## B01

**Record the pinned baseline environment**

Work area — scripts, docs/results

Read [chapter 08, section 8](08_verification.md). Capture version and tree checks. List missing inputs explicitly. Keep performance work independent.

`python3 scripts/catalog.py`

Pass condition — A verified catalog and a reproducible environment report.

## B02

**Measure the reference build**

Work area — docs/results

Use [chapter 08, section 8](08_verification.md) and the verified environment. Save five paired-ready reference observations. Leave open if tools are missing.

`size -A .work/reference`

Pass condition — Raw build logs and .text bytes for the pinned application.

## T01

**Bootstrap Go**

**Work area** — `go.mod`, `cmd/tsnative/main.go`

Initialize github.com/yukkes/tsnative with the installed stable Go version. Add a run function returning an exit code. No arguments print usage to stderr and exit 2. Leave build unimplemented.

```sh
go build -o /tmp/tsnative-t01 ./cmd/tsnative
```

**Pass when** — Invoke the built file without arguments. Check status 2 and empty stdout.

## A01

**Enforce package direction**

Work area — internal/architecture

Inspect imports with go/parser against [chapter 01, section 8](01_overview.md). Reject rt importing front. Test valid and invalid synthetic packages.

`go test ./internal/architecture -count=1 -v -run TestImports`

Pass condition — The invalid edge names both packages.

## A02

**Account for all outcomes**

Work area — internal/spec

Read spec/catalog.tsv. Join by ID with a separate results file. Default to pending. Reject duplicate or unknown results.

`go test ./internal/spec -count=1 -v -run TestCoverage`

Pass condition — For N catalog rows, start with N pending. One pass leaves N minus one pending. Missing evidence cannot count as pass.

## T02

**Pin the parser**

**Work area** — `internal/front`, `go.mod`, `go.sum`, `docs/TOOLS.md`

Pin a typescript-go revision and a compatible Go toolchain. Use its supported API or an isolated shim under the permitted module path. Record exact versions, setup and a Node 24 patch version. Parse a file from memory. Expose no upstream nodes outside front.

```sh
go test ./internal/front -run TestParse -v
```

**Pass when** — Accept console.log("ok"). Report a syntax error for const =. A clean checkout needs no sibling repositories.

## T03

**Define ordered operations**

**Work area** — `internal/ir`

Define Program, Span, ValueID, String and LogLine. Validate definitions before use. Keep the instruction set closed. Skip types and optimization.

```sh
go test ./internal/ir -run TestValidate -v
```

**Pass when** — Accept String then LogLine of its ID. Reject an undefined ID and duplicate definitions.

## T04

**Lower string output**

**Work area** — `internal/front`

Read the IR types. Add Lower(path, source) returning a program or a located error. Accept only direct console.log calls with one string literal. Decode escapes once. Reject every other statement.

```sh
go test ./internal/front -run TestLower -v
```

**Pass when** — Two calls yield two ordered pairs. A second line containing debugger; fails at line 2, column 1 with the feature name.

## T05

**Emit Go**

**Work area** — `internal/emit`

Read internal/ir. Validate first. Emit package main with fmt.Println for each LogLine. Quote data with Go syntax and format with go/format. Skip disk access.

```sh
go test ./internal/emit -run TestSource -v
```

**Pass when** — Parse the result with go/parser. Check a quote, a newline and a backslash round-trip. Compare two emissions byte for byte.

## G01

**Define typed Go nodes**

Work area — internal/gir, internal/lower

Lower string and LogLine into typed nodes with origin IDs. Reject undefined operands before printing.

`go test ./internal/gir -count=1 -v -run TestLowerString`

Pass condition — The hello program retains ordered source IDs.

## T06

**Build a binary**

**Work area** — `internal/build`

Accept generated source bytes and an output path. Resolve the path before changing directories. Write a temporary module and run go build with CGO_ENABLED=0, GOWORK=off and -trimpath. Clean up on failure. Test with hand-written Go.

```sh
go test ./internal/build -run TestBuild -v
```

**Pass when** — A path containing spaces works. The program prints hello. Invalid Go returns the tool error and creates no executable.

## T07

**Wire the CLI**

**Work area** — `cmd/tsnative`

Read front, emit and build entry points. Connect build INPUT -o OUTPUT. Keep usage errors at 2 and compilation failures at 1. Forward located diagnostics to stderr.

```sh
go test ./cmd/tsnative -run TestCLI -v
```

**Pass when** — Build and run the README example. Reject missing -o and debugger; with the expected statuses. Test run directly for exit codes.

## G02

**Switch to typed printing**

Work area — internal/emit, cmd/tsnative

Move the T05 printer to Go nodes. Wire lower into the driver. Preserve existing T05 and CLI tests.

`go test ./internal/emit -count=1 -v -run TestSource`

Pass condition — The same hello output passes through gir.

## A03

**Guard deterministic output**

Work area — internal/architecture

Compile the same hello twice in separate directories. Compare generated Go bytes. Reject embedded temp paths.

`go test ./internal/architecture -count=1 -v -run TestDeterminism`

Pass condition — One changed byte triggers the negative test.

## T08

**Compare with Node**

**Work area** — `internal/spec`

Read basics/hello and basics/escapes from the core catalog. Run each input.ts
via the pinned Node and the compiled binary in separate temporary directories.
Compare exact stdout, stderr and status with a timeout. Keep all other IDs pending.

```sh
go test ./internal/spec -run TestSpec/basics -count=1 -v
```

**Pass when** — Both cases match. Introduce a temporary output difference to verify the failure shows both results, then revert that difference.

## T09

**Verify static linking**

**Work area** — `internal/spec`

Use debug/elf on the hello executable on Linux amd64. Reject PT_INTERP and DT_NEEDED. Copy only the binary to an empty directory and invoke it by absolute path with an empty PATH.

```sh
go test ./internal/spec -run TestStaticHello -count=1 -v
```

**Pass when** — Require hello followed by a newline and status 0. A skip on another platform leaves this gate open.

## T10

**Automate the first gate**

**Work area** — `.github/workflows/test.yml`, `docs/TOOLS.md`

Read T02 tool pins. On Linux amd64 install those versions, run the common checks and require the static test to run. Keep application suites out of this job.

```sh
go test -count=1 -v ./...
```

**Pass when** — Record a clean-checkout run. Verify the CI log contains passing hello comparisons and TestStaticHello before closing the first executable slice.

## T11

**Record alias hazards**

**Work area** — `docs/CASES.md`

Record the operation, crossing and observable failure for the following core
cases. Use the existing inputs unchanged.

```sh
python3 scripts/oracle.py objects/alias-write objects/reinsert functions/extra-param-through-narrow-type
```

**Pass when** — All three match. Record the Node version and one incorrect
implementation that each case catches.

## T12

**Represent absence**

**Work area** — `rt/value.go`, `rt/value_test.go`

Define tagged string, null and undefined values. Represent a lookup as a value and a separate present flag. Keep the empty string distinct. No object storage yet.

```sh
go test ./rt -run TestLookupStates -v
```

**Pass when** — Table-test missing, present undefined, present null and present empty string. All four states differ.

## T13

**Prototype shared slots**

**Work area** — `internal/prototype/slots`

Read rt/value.go. Build a small Go-only object backed by shared slots. Give typed and dynamic accessors the same storage. Add a benchmark for alternating reads and writes.

```sh
go test ./internal/prototype/slots -bench . -benchmem
```

**Pass when** — Write through each accessor and read through the other. Store null after a string and recover the correct tag. Record allocations.

## T14

**Prototype a struct**

**Work area** — `internal/prototype/record`

Read the slots tests. Repeat exactly the workload with a typed struct and dynamic methods on its pointer. Track incompatible writes explicitly. Keep this experiment isolated.

```sh
go test ./internal/prototype/record -bench . -benchmem
```

**Pass when** — Pass the same identity and null tests as slots. Verify a later string write clears any stale dynamic override.

## T15

**Choose object storage**

**Work area** — `docs/STORAGE.md`

Read both prototypes. Compare correctness, allocations, time and implementation complexity. Disqualify any design that copies on aliasing. Prefer shared slots on a tie. If neither passes, record the smallest failing example and leave this open.

```sh
go test ./internal/prototype/... -bench . -benchmem -count=5
```

**Pass when** — Record toolchain, machine, range of results, chosen storage and one reason to revisit. Do not optimize production code here.

## T16

**Implement plain objects**

**Work area** — `rt/object.go`, `rt/object_test.go`

Read STORAGE and value.go. Implement NewObject, Get, Set and Delete for own string keys using the chosen storage. Keep one stable identity per object. Defer prototypes and enumeration.

```sh
go test ./rt -run TestObject -v
```

**Pass when** — Aliases see changes both ways. Deleting a present undefined changes presence. Deleting twice leaves the key missing.

## T17

**Link the runtime**

**Work area** — `internal/build`

Make rt available in the temporary module via an explicit local module replacement to the checkout for development. Use the module path from go.mod. Keep the generated binary independent of that path. Use hand-written Go importing rt.

```sh
go test ./internal/build -run TestRuntime -v
```

**Pass when** — Build with GOWORK=off. Read a stored string from an object and print it. Run the copied binary outside the build tree.

## T18

**Extend the IR**

**Work area** — `internal/ir`

Add NewObject, Get and Set with literal string keys. Reuse the original ID for an alias. Read [chapter 03, section 3](03_source_and_ir.md) for the exact example.

```sh
go test ./internal/ir -run TestObjectOps -v
```

**Pass when** — Validate allocation, write and read in order. Reject a write through an unknown ID.

## R01

**Propagate alias sets**

Work area — internal/analysis

Use T18 operations. For a=b and c=a attach a write through c to b. Iterate a cyclic synthetic graph to convergence.

`go test ./internal/analysis -count=1 -v -run TestAliasFlow`

Pass condition — All three share an allocation. An unrelated fourth stays separate.

## R02

**Model unknown effects**

Work area — internal/analysis

Feed a synthetic unknown consumer the alias from R01. Propagate possible writes and escape to reachable allocations.

`go test ./internal/analysis -count=1 -v -run TestEscape`

Pass condition — A nested object escapes. A disconnected object stays closed.

## R03

**Choose storage with reasons**

Work area — internal/repr

Use [chapter 07, section 8](07_modules_and_codegen.md). Compare closed, metadata-observed and unknown objects. Disable unimplemented choices. Test the planner with mock capabilities.

`go test ./internal/repr -count=1 -v -run TestDecision`

Pass condition — Native, hybrid and dynamic decisions are explained. Missing capability forces baseline.

## R04

**Validate the operation matrix**

Work area — internal/repr

Create a table for the operations in [chapter 07, section 8](07_modules_and_codegen.md). Reference a passing test or an inapplicable reason for each enabled cell.

`go test ./internal/repr -count=1 -v -run TestMatrix`

Pass condition — Removing a required cell disables the candidate.

## T19

**Lower const aliases**

**Work area** — `internal/front`

Read the object IR. Accept top-level const bindings, optional any annotation, one string field, simple alias assignment at declaration, field writes and logging a field. Reject unsupported forms.

```sh
go test ./internal/front -run TestAlias -v
```

**Pass when** — The design example has one allocation. Both names use the same ID. An unknown name produces a located error.

## R05

**Lower baseline object calls**

Work area — internal/lower

Read T18, R03 and G01. Produce typed runtime calls for NewObject, Set and Get in order. Fail on unsupported storage.

`go test ./internal/lower -count=1 -v -run TestLowerObject`

Pass condition — A write through an alias uses the allocation ID of its original.

## T20

**Emit object operations**

**Work area** — `internal/emit`

Read rt/object.go and the typed Go nodes from R05. Emit calls on one runtime object. Extract a string for LogLine only when the supported subset guarantees it. Keep string-only imports minimal.

```sh
go test ./internal/emit -run TestObject -v
```

**Pass when** — Check the formatted Go for one allocation and ordered calls. Build and run it with internal/build. Expect second.

## T21

**Promote alias fixtures**

**Work area** — `internal/spec`

Enable native checks for objects/alias-read and objects/alias-write.
Repeat the ELF check for a runtime-linked program.

```sh
go test ./internal/spec -run 'TestSpec/objects/alias|TestStaticAlias' -count=1 -v
```

**Pass when** — Both native comparisons print second and TestStaticAlias passes.

## L01

**Replay the deletion contract**

Work area — internal/spec

Read scripts/oracle.py. Extract input.ts and stdout for objects/delete-optional. Reject unsafe paths and duplicate members. Record unsupported native status.

`go test ./internal/spec -count=1 -v -run TestDeletion`

Pass condition — Node prints 1 undefined. A mock compiler rejection remains unsupported.

## L02

**Add the key order family**

Work area — internal/spec

Use the four order cases in spec/README.md. Stage their local modules in isolated directories. Use mock bindings only.

`go test ./internal/spec -count=1 -v -run TestOrderFamily`

Pass condition — Four exact Node matches with individual native outcomes.

## L03

**Track generic observers**

Work area — internal/analysis

Model Object.keys on a generic dictionary parameter with two incoming literals. Mark both allocations order-sensitive.

`go test ./internal/analysis -count=1 -v -run TestGenericOrder`

Pass condition — Both calls retain insertion order. A third unrelated literal stays closed.

## L04

**Preserve extra arguments**

Work area — rt

Read functions/extra-param-through-narrow-type. Test a variadic callable with an omitted then a supplied context.

`go test ./rt -count=1 -v -run TestExtraArguments`

Pass condition — The second call retains context id 7.

## L05

**Distinguish a sparse hole**

Work area — rt

Compare a missing index and stored undefined with the same length.

`go test ./rt -count=1 -v -run TestHole`

Pass condition — Only the stored index is present.

## E01

**Close an iterator on break**

Work area — rt

Record next, return and continuation on early loop exit. Compare with a tiny Node trace.

`go test ./rt -count=1 -v -run TestIteratorClose`

Pass condition — Return occurs exactly once before continuation.

## E02

**Order promise jobs**

Work area — rt

Queue two jobs and append a third inside the first. Compare with a local Node Promise trace.

`go test ./rt -count=1 -v -run TestJobs`

Pass condition — First, second, third in order.

## M01

**Resolve shared modules**

Work area — internal/front

Resolve two relative paths to one module ID. Keep package resolution out of scope.

`go test ./internal/front -count=1 -v -run TestModuleID`

Pass condition — One shared module ID and a located error for missing input.

## M02

**Partition module cycles**

Work area — internal/build

Group a two-module cycle and one independent leaf into Go packages. Check the condensed graph.

`go test ./internal/build -count=1 -v -run TestCycles`

Pass condition — No cyclic Go imports and deterministic grouping.

## M03

**Reject unknown adapters**

Work area — internal/bindings

Use bindings/package-observes-keys as a model. Validate a mapping with a mock adapter. Reject a missing package before Go build.

`go test ./internal/bindings -count=1 -v -run TestBinding`

Pass condition — A missing mapping identifies the original import.

## O01

**Specialize one closed object**

Work area — internal/lower

Enable a typed two-field struct only with R03 proof and R04 coverage. Compare escaped and closed inputs.

`go test ./internal/lower -count=1 -v -run TestClosedObject`

Pass condition — Only the closed input avoids the runtime object.

## O02

**Compare execution modes**

Work area — internal/spec

Generate deterministic short alias programs. Compare Node, baseline and optimized status and streams. Save mismatching seeds.

`go test ./internal/spec -count=1 -v -run TestDifferential`

Pass condition — A seeded wrong result produces a reproducible case.

## O03

**Detect size regressions**

Work area — internal/architecture

Read a measured budget from docs/results. Test synthetic equal and over-budget section sizes before enabling CI.

`go test ./internal/architecture -count=1 -v -run TestBudget`

Pass condition — Over-budget fails and absent baseline reports unknown.

## V01

**Compare tsc**

Work area — docs/results

Use matching library layouts and the pinned corpus. Keep raw diagnostic differences.

`python3 scripts/catalog.py`

Pass condition — Attach exact runner commands and 5907 matched IDs. Catalog check alone is insufficient.

## V02

**Compare Pi**

Work area — docs/results

Run the pinned offline mocks then upstream suites sequentially. Record all failures and missing fixtures.

`python3 scripts/catalog.py`

Pass condition — Attach runner logs with 44 mock passes and no lost upstream passes.

## V03

**Report release evidence**

Work area — docs/results

Repeat B02 for both projects following [chapter 08, section 8](08_verification.md). Attach separate core and historical reports and static checks.

`python3 scripts/catalog.py`

Pass condition — All denominators reconciled and each proposed budget marked met, missed or unknown.

## Native expansion

Work in the front end, IR, lowering, emitter, runtime and adjacent tests.
For every card add an independent negative or boundary test and promote the
listed IDs to required native comparisons. Stage local modules when needed.
Run `go test -count=1 -v ./internal/spec` and the common checks. Require
matching stdout, stderr and status on Node and a standalone binary for
each listed ID. A rejection leaves the card open.

## N01

Preserve negative zero, distinguish Object.is from strict equality, and add numeric fields without converting them to strings.

Required cases include `values/numbers`, `objects/closed`.

## N02

Lower own-key checks and delete. Distinguish present undefined, null and missing. Preserve siblings.

Required cases include `objects/presence`, `objects/delete-optional`.

## N03

Preserve holes, index presence, length and pushes through aliases.

Required cases include `arrays/hole`, `arrays/shared`.

## N04

Count UTF-16 units for indexing and code points for iteration.

Required cases include `values/utf16`.

## N05

Keep cast identity, share shallow children and isolate structured clones. Exercise keyed writes.

Required cases include `objects/downcast-mutate`, `objects/spread-copy`, `objects/structured-clone-keyed-write`.

## N06

Sort array indices numerically and move reinserted non-index keys to the end.

Required cases include `objects/reinsert`.

## N07

Share captured cells, preserve actual arguments across casts and propagate callback mutations.

Required cases include `functions/closure`, `functions/extra-param-through-narrow-type`, `objects/escape`.

## N08

Preserve creation order across generic calls, intersections, spread, JSON and the offline key adapter.

Required cases include `objects/generic-record-order`, `objects/generic-options-order`, `objects/spread-into-index-signature-order`, `bindings/package-observes-keys`.

## N09

Preserve bound receivers, super dispatch and short-circuit getter effects.

Required cases include `functions/receiver`, `classes/dispatch`, `objects/getter`.

## N10

Honor overriding finally returns and close generators once before continuation.

Required cases include `control/finally`, `control/iterator-close`.

## N11

Drain fulfilled promise reactions in FIFO order including nested scheduling.

Required cases include `async/jobs`.

## N12

Resolve both import paths to one initialized module and one shared export identity.

Required cases include `modules/shared`.
