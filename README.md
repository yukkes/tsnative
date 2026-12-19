# tsnative

**The goal is to turn a TypeScript application into one standalone executable.**
tsnative translates TypeScript into Go, then uses the Go toolchain to build
a native binary. The first target is a statically linked Linux amd64 program
that runs without Node.js or an embedded JavaScript engine.

> **Project status** — All [30 core cases](docs/results/native-core.tsv)
> match Node on Linux amd64. The compiler supports a limited subset with
> statically resolved calls, module imports and finite control flow.
> See [setup and limitations](docs/TOOLS.md). Application validation is pending.

## From source to executable

```mermaid
flowchart LR
    TS["TypeScript"] -->|tsnative| GO["Go code"]
    GO --> BUILD["Go compiler"]
    RT["Go runtime helpers"] --> BUILD
    BUILD --> BIN(["Binary"])
```

For a file named `hello.ts` containing `console.log("hello")`, run these commands from the checkout.

```sh
go build -o ./tsnative ./cmd/tsnative
./tsnative build hello.ts -o hello
./hello
# hello
```

The Go toolchain runs on the build machine. Only the executable goes to the
target machine. Programs that read external files still need those files.
Pass --debugger=ignore after the output path to omit TypeScript debugger
statements for execution without a JavaScript inspector. The default still
rejects such statements.

## How the compiler reads TypeScript

The front end uses [typescript-go](https://github.com/microsoft/typescript-go)
to recognize TypeScript syntax. tsnative then checks whether it can translate
each statement faithfully. A valid TypeScript program can still use a feature
outside the compiler's supported subset.

```mermaid
flowchart TD
    S["UTF-8 source"] --> P["Scan tokens and parse"]
    P -->|Syntax error| E["Report file, line and column"]
    P -->|Syntax tree| B["Resolve names and check supported forms"]
    B -->|Unknown name or unsupported form| E
    B -->|Accepted| I["Build ordered operations"]
    I --> V["Validate operands and value IDs"]
    V -->|Valid| A["Analyze the program"]
    V -->|Invalid| F["Report a compiler error"]
```

For `console.log("hello")`, the parser groups the tokens into a call with
one string argument. Once tsnative confirms that `console` refers to the
global object, it can express the call as two operations in its intermediate
representation (IR).

```text
v0 = String("hello")
LogLine(v0)
```

| Input | Planned decision |
| --- | --- |
| `console.log("hello")` | Accept in the first milestone. Decode the literal once. |
| `console.log("hello"` | Syntax error. The closing parenthesis is missing. |
| `console.log(42)` | Print the numeric value followed by a newline. |
| `const a = { x: "first" }` | Allocate one object. |
| `console.log(a.x)` | Accept if `a` is bound and `x` is a known string field. |

If any statement fails, the build stops before Go runs. Earlier calls produce
no output during compilation. See [the grammar and AST rules](docs/03_source_and_ir.md)
for the exact checks.

## Why translation needs more than types

Two TypeScript variables can refer to the same object even when their types
differ. In this [example](spec/objects/alias-write.txtar), writing through
`b` must change what `a` sees.

```ts
const a = { x: "first" }
const b: any = a
b.x = "second"
console.log(a.x) // second
```

```mermaid
flowchart LR
    B["b"] -->|writes second| OBJ["Shared object"]
    A["a"] -->|reads x| OBJ
    OBJ --> OUT(["Prints second"])
```

Copying the fields when assigning `b` would print `first`. To avoid that
mistake, the compiler will track which names can reach each object and
which operations can change it.

## How the compiler will choose a representation

```mermaid
flowchart TD
    P["Validated operations"] --> A["Trace references, reads and writes"]
    A --> Q["Safe to use fixed fields?"]
    Q -->|Yes| N["Use a Go struct"]
    Q -->|No or unknown| R["Use runtime storage"]
    N --> G["Generate Go code"]
    R --> G
```

A point with two fixed numeric fields can often use a Go struct. An object
whose keys are added or deleted may need extra information about field
presence and insertion order. If neither representation supports an operation,
the compiler will report its source location and stop.

See [object behavior](docs/05_objects.md) and [storage decisions](docs/07_modules_and_codegen.md)
for the detailed rules.

## What works today

The [30 core examples](spec/catalog.tsv) capture behavior that generated programs
will need to reproduce. Node.js supplies the reference results. You can run
these checks now with Python 3 and Node.js 24.22.3.

```sh
# Replay the shared-object example
python3 scripts/oracle.py objects/alias-write

# Check the entire core suite and the examples in the manual
python3 scripts/oracle.py
python3 scripts/check_examples.py
```

## Roadmap

| Stage | What will demonstrate success |
| --- | --- |
| Reference tests · available | Node.js matches the expected results for all 30 core programs |
| First executable · available | The hello binary runs with an empty PATH and passes static linking checks |
| Language support | Native programs match Node.js for objects, calls, control flow and modules |
| Optimization | Baseline and optimized builds agree with Node.js on the same inputs |
| Application compatibility | Test the TypeScript compiler and Pi Coding Agent with unchanged application sources |

## Explore the project

- **Understand the design** — Start with the [build walkthrough](docs/01_overview.md) or browse the [eight-chapter manual](docs/README.md).
- **Check compatibility** — Read the [test cases](spec/README.md) and [verification procedure](docs/08_verification.md).
- **Contribute** — Pick a ready task from the [queue](docs/TASKS.md), open its [task card](docs/CARDS.md) and follow the [workflow](AGENTS.md).

<details>
<summary>Example prompt for an AI coding session</summary>

For a fresh AI session, paste this prompt and change the task ID as needed.

```text
Implement B01 only. Read AGENTS.md and find B01 in docs/TASKS.md.
Read its linked card and only the files it needs. Check prerequisites.
Record the initial evidence, implement the smallest change, then run the
listed checks. Report evidence and the next ready ID. Stop after one task.
```

</details>
