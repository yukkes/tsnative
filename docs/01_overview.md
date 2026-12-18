# 01. Overview

## 1. What is built

The planned compiler accepts one TypeScript entry point. It emits Go source
and invokes Go to produce one executable. Node supplies reference results
during development. The executable contains the runtime operations used by
the program and requires no JavaScript engine.

## 2. One build from start to finish

For a file containing `console.log("hello")`, the following data crosses each boundary.

| Owner | Input | Result |
| --- | --- | --- |
| cmd/tsnative | Command arguments | Input path and output path |
| internal/front | UTF-8 source | Parsed call, resolved console binding and location |
| internal/ir | Ordered operations from front | A validated string definition and a use |
| internal/analysis | Validated program | No mutable aliases for the literal |
| internal/repr | Facts and supported operations | String storage safe for this use |
| internal/lower | Program and storage decisions | Typed Go string and output operations in internal/gir |
| internal/emit | Go nodes | Formatted package main |
| internal/build | Source and destination | Executable at the requested path |

Only running the resulting file prints `hello` followed by a newline. Building
the program must never execute its top-level statements.

## 3. Where state lives

Each build starts with empty symbol, allocation and diagnostic tables.
Each executable invocation starts with fresh module records, objects and jobs.
The compiler can cache immutable inputs. Sharing program state between
invocations would make the second execution depend on the first.

## 4. First implementation

Start with the two output examples. The temporary emitter may consume validated
string operations directly. Switch to typed Go nodes before adding object
operations. Start the object runtime with a single shared identity per allocation.
Enable specialized storage only after the checks in [chapter 07](07_modules_and_codegen.md).

## 5. Follow one change across the compiler

Suppose a contributor adds `b.x = "second"` to a program that already
creates an object and prints a property. Which layers change?

| Question | Owner | Required evidence |
| --- | --- | --- |
| Does b resolve to a declared binding? | front | The name resolves to a symbol or a diagnostic points to b |
| Does the write happen before the later read? | ir | Set precedes Get on the same reference |
| Which objects might change? | analysis | A write through b appears in the facts for a |
| Can the field change type? | repr | The reason for the layout includes the set of possible writes |
| How is this particular write performed? | lower | Direct field store or runtime Set, chosen once |
| Can the printer reorder it? | emit | Printed statements preserve the effect order |
| What can the caller observe? | rt and the generated program | A subsequent read through a prints second |

A parser change cannot fix a lost write when both names already resolve to
the same ID. Check the first boundary where the expected evidence disappears.

## 6. Build records and lifetime

These are logical fields. Go implementations can choose different names
while preserving the information and ownership.

| Record | Created by | Required fields | Last consumer |
| --- | --- | --- | --- |
| Request | CLI | Entry, output and original working directory | build |
| Source | front | Stable file ID, display path, bytes and line starts | diagnostics |
| Program | front | Entry ID, ordered modules, symbols and operations | lower |
| Allocation facts | analysis | Allocation site, possible writes, observations and escape reasons | repr |
| Layout decision | repr | Site, kind, supported operations and reason | lower |
| Artifact | emit | Relative filename and formatted bytes | build |

Do not put runtime references into these records. An allocation site inside a
function has one analysis record but creates a new object each time execution
reaches it. Two calls to a factory can share generated code without sharing state.

```js
function make() { return { count: 0 } }
const first = make()
const second = make()
first.count++
console.log(first === second, second.count)
```
```text
false 0
```

## 7. Failure boundaries

A stage either returns a complete result for its caller or reports failure.
Discard partial IR after a source diagnostic. Stop before printing if a layout
cannot implement an operation. Keep Go build failures distinct from source
errors so the user can identify a broken toolchain. A compiler invariant
failure must identify its stage and operation ID when available.

A valid program may have effects before throwing at runtime. A rejected
program has no runtime effects at all. This distinction matters when the
first statement logs a message and the last statement cannot be compiled.

## 8. Package boundaries for A01

The command assembles the pipeline. Only front may import typescript-go.
Keep ir independent of the parser. Analysis reads ir. Representation planning
reads facts and ir. Lower consumes decisions and builds gir. The printer reads
gir without consulting analysis. Build accepts formatted source and handles
the Go tool. The runtime must never import compiler packages. Keep Node and
fixture loading in the test harness. Never embed a JavaScript engine.
