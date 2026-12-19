# Development tools

Use Linux amd64 with Go 1.27.5, Node 24.22.3 and Python 3. Install the
official Go and Node distributions on PATH. Check with `go version` and
`node --version`. From a fresh checkout run the following commands.

```sh
go mod download
python3 scripts/check_plan.py
python3 scripts/catalog.py
python3 scripts/oracle.py
go test -count=1 -v ./...
go build -o ./tsnative ./cmd/tsnative
```

The nested module in internal/front/shim accesses the internal parser at
microsoft/typescript-go revision 89d5d5b2849a0db0957065889ca58536fa6d2e4a.
The root module replaces only the shim with its in-tree path. No sibling
checkout is required. Go downloads dependencies on first use. The CLI
needs Go on PATH to build programs. For object programs, keep the original
checkout in place and build the compiler without -trimpath. The generated
module uses a local replacement for rt during development. The resulting executable runs alone.

## First clean CI run

[Linux amd64 job 155238255284](https://github.com/yukkes/tsnative/actions/runs/50325228109/job/155238255284)
checked out b2a0b3af6ac8eb19458ccd886c3da881b8da63f3 on 2026-12-18.
TestSpec/basics/hello, TestSpec/basics/escapes, TestStaticHello and
TestStaticAlias all passed. The job requires explicit PASS lines.

Run `go test -count=1 -v ./internal/spec -run TestNativeCatalog` to audit
every catalog entry. Count only NATIVE lines ending in pass as supported.
A successful audit can include reported compiler rejections. TestSpec
independently requires the promoted cases to compile and match Node.

At 7aefdbd, [the baseline audit](results/native-7aefdbd.tsv) recorded 5 passes
and 25 unsupported cases on Linux amd64. These are compiler results only.
The 25 rejections are grouped under N01 through N12 in the task queue.
Reproduce the TSV from the checkout with the following commands.

```sh
go test -count=1 -v ./internal/spec -run '^TestNativeCatalog$' > native.log
awk '/NATIVE /{print $3"\t"$4}' native.log
```

The [N06 audit](results/native-N06.tsv) on Linux amd64 with Go 1.27.5
and Node 24.22.3 recorded 16 native passes, 14 unsupported, zero crashes
and zero timeouts. All 16 also passed TestSpec against Node. See the [current compatibility report](results/compatibility.md) for the later full run. This report covers the default compiler.

## Calls and module resolution

The tagged path inlines calls whose targets can be resolved statically.
Each invocation has fresh parameters and shares cells with its lexical
environment. Recursive expansion and rest parameters are unsupported.
Relative .ts imports use a per-build cache. Named exports of functions and const values
are supported. The compiler rejects cycles before invoking Go.

The test harness sets `TSNATIVE_KEY_ADAPTER=demo-pkg#keyList` on the
compiler to map a named import to the offline adapter that joins own keys
with commas. Set this variable to `package#export` only for a function
with that contract. Without a mapping, bare imports fail. The generated
program needs neither this setting nor the JavaScript package.


## Class initialization

Static identifier fields (including readonly fields) initialize once, in source
order, after the class is bound. An initializer can construct its own class.
For a base class with an explicit constructor, evaluate arguments before
instance fields, then run the constructor against the new receiver; overload
signatures are erased. Reject derived or inherited explicit constructors,
parameter properties, non-undefined constructor returns, and early reads of
not-yet-initialized static fields. Synchronous identifier-named static
methods resolve through the inheritance chain and run with the actual class
receiver. Direct static super access starts at the declaring class's base.
Static getters, static blocks, dynamic writes to static fields, and detached
calls that read this are outside this subset.

## Control flow subset

The compiler expands finite, statically resolved method calls, bound calls,
simple class inheritance with super calls, getters and literal boolean
short circuits. It propagates pending returns through finally blocks.
A direct for-of loop over a finite no-argument generator interleaves yields
with the loop body. A break runs pending finally blocks before continuation.

For direct Promise.resolve reactions, the compiler queues the reaction
bodies and emits their operations in FIFO order after synchronous work.
This subset excludes timers, rejected promises and general chained promises.
The core suite does not establish compatibility with arbitrary applications.

## Regular-expression subset

Regular-expression literals expose .test() and, for the existing g
subset, lastIndex. Non-global patterns admit ^, $ and (?:...).
The standalone i flag folds ASCII literals, ranges and negated classes
without introducing Go's Unicode case folding, so k does not gain a
match for the Kelvin sign. Reject non-ASCII pattern characters and
escapes with i, combined/Unicode flags, lookaround and backreferences.
Match captures and dot semantics are not provided.


### Confined synchronous stack capture

For a statically resolved local standard Error inside a named function or
supported arrow, tsnative supports direct Error.captureStackTrace calls in
the same proven activation and branch as construction. A static capability
guard or typeof query reports the operation as present. The optional known
lexical function trims through its activation; if not present in the trace,
no frames remain. The target's resulting stack text is observable through
direct stack access and uncaught throw.

Only synchronous user-source frames and source basenames are emitted, not
Node loader/native/helper stack frames or original absolute paths. Uncaptured
stack reads, arbitrary or escaping targets, nested dynamic captures from an
outer activation, asynchronous or other unknown frames, custom stack
formatters, and V8 property reflection are outside this support. Missing
support is diagnosed rather than silently simulated. This does not change
the default rejection of debugger statements.

### Confined Node CJS queue

Build with the optional trailing --host=node-cjs flag to enable only the
implemented Node CJS operations. A direct process.nextTick of a known
callback captures arguments in source order and runs after the current
synchronous body, before Promise reactions. A tick scheduled by a Promise
reaction waits until the current Promise queue is exhausted. The compiler
expands a bounded known queue into executable Go operations; registration
in runtime-dependent control, general callbacks, process mutation, event
loop timers and arbitrary process properties are not supplied.

The flag does not allow reusing this queue for ESM: explicit ESM filenames
are rejected, and a graph with ESM imports or exports cannot schedule
nextTick. Default builds are unchanged. The limited process capability and
absence of browser on stock Node are observable through direct presence
checks only. This is not general Node host compatibility.

In the CJS profile, the confined built-in loader recognizes direct
`require("perf_hooks")` and `require("node:perf_hooks")` only. They expose
the same performance identity, `timeOrigin` and the direct zero-argument
`now()` method. The clock starts at native command entry and measures
elapsed monotonic milliseconds. The command does not load a file or an
npm package; unsupported spellings, escaped require, dynamic arguments,
other modules, detached methods, full reflection and timeline operations
beyond the separately described mark and measure subset are diagnosed rather than simulated. This is not a Node module resolver.

A confined synchronous try/catch may catch built-in Errors produced by
supported direct throws. A simple optional binding can read its name and
message or rethrow the same error. The handler is outside its own protected
block, so its exceptions continue outward. Internal Go panics are not
JavaScript exceptions. This slice rejects escaping bindings, arbitrary
thrown values, catch with finally, control transfer out of a protected
block, and other unproved dynamic effects. Existing try/finally handling
is separate.

In that synchronous catch region, a function-local const shorthand
`{performance}` may take the exact CJS perf_hooks module through the
existing loader. This admits neither another module nor an arbitrary
call or mutable/destructured alias. The binding remains within its
lexical arm; return merging and general effects stay unsupported.

An ordinary synchronous function can return through the confined catch
region when all admitted paths agree on one primitive result tag.
Protected return evaluates its operand before committing a separate
completion bit; explicit undefined and false are not fallthrough.
The exception handler may return or finish normally into the outer
fallback. This does not admit object/primitive mixed joins, nested returning
catches, finally, loops in that activation, or asynchronous control.

Instead of a primitive, every admitted catch-return path may return a
fresh literal record with the same statically proved own-data keys and
field tags. The result slot keeps the actual reference, preserving
identity, field presence and the selected record's property order.
This admits primitive fields and the existing immutable Node performance
reference only. Stored records and later aliases keep normal mutation
semantics. Mixed records with undefined, different shapes, arbitrary
aliased input records, computed keys, getters and spreads are rejected.

The stock Node CJS profile recognizes direct unshadowed reads of
`performance` and `globalThis.performance` as the same native performance
reference exposed by perf_hooks. TypeScript ambient declarations alone
do not enable the profile. Lexical scope and TDZ still govern resolution.
Arbitrary globalThis use, overrides, deletion, custom getters and distinct
host realms are not provided by this profile.

With the same stock CJS profile, call `performance.mark(name)` directly
with one proven string and no options, and call `performance.clearMarks()`
or pass one proven string or `undefined`. The runtime records distinct
entries on the monotonic clock and clears all marks or all matching names.
The returned reference has the inherited `name`, `entryType`,
`startTime`, `duration`, and `detail` fields, none of which are own
properties. The compiler supports reading those fields, reference equality,
`Object.keys`, and string-key `Object.hasOwn` on a mark entry. It does
not model observers, timeline queries, options, coercion, detached calls,
arbitrary inspection or mutation of entries, or additional realms. The
supported measure subset is described below.

The stock CJS timing subset also provides direct
`performance.measure(name, start?, end?)` with a proven string name.
Endpoints must be omitted, known undefined, or validated constant
user-mark names; the latest matching mark wins, and end resolution
precedes start resolution. With no end it samples the same monotonic
clock; with no start it uses zero. A missing user mark stops execution
with the JavaScript exception's name and message, and never publishes a
measure. Negative durations are retained. A measure entry uses the same
inherited fields and identity rules as a mark entry. Direct
`clearMeasures` clears just matching measures, or all measures when
omitted or undefined; marks are preserved. Named nodeTiming milestones
are not modelled as measure endpoints and cannot be user mark names.
General runtime-determined endpoints, numeric/option forms, observers
and exception constructor/code reflection are not part of this profile.

A module can declare a single-identifier, uninitialized export with
`export let name: Type;`. The annotation is erased, but the binding is
initialized to undefined only at the declaration. Sequential writes by
its defining module are visible to named imports and named re-exports,
including an alias imported then re-exported. The read-only import
binding itself cannot be assigned or incremented; rebinding a local copy of an imported
value does not change the original binding. This
subset rejects mutable star re-exports, ESM namespace objects containing
these bindings, guarded cyclic reads and runtime-dependent writes. It
does not change writable members of a TypeScript namespace.
