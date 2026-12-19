# 02. CLI and build

## 1. Invocation

```sh
tsnative build hello.ts -o hello
./hello
```

| Argument | Required | Meaning |
| --- | --- | --- |
| build | Yes | Compile without running the program |
| hello.ts | Yes | One readable UTF-8 entry file |
| -o hello | Yes | One executable destination |
| --debugger=ignore | No | Omit TypeScript debugger statements |
| --host=node-cjs | No | Enable the confined Node CJS host queue |

The four required arguments must be in this order; optional flags go after them and each may be given only once. A reached debugger statement is rejected
by default. With the optional flag, the statement has no runtime effect, as in
ordinary Node execution without a debugger attached. This option does not
provide a JavaScript inspector, breakpoints, or pausing on debugger attachment.
Other statements are still checked normally. Resolve both paths from the
caller's working directory before entering a temporary directory. Pass paths
containing spaces to the Go process as individual arguments.

## 2. Failure and output

| Condition | Exit | Observable result |
| --- | ---: | --- |
| Missing command, unknown flag, extra argument or missing output | 2 | Usage on stderr |
| Unreadable source or invalid destination | 1 | Path and reason on stderr |
| Syntax error or unsupported operation | 1 | Located diagnostic on stderr. Do not start Go |
| Go build fails | 1 | Forward the build error to stderr |
| Success | 0 | Executable installed. Compiler stdout stays empty |

Reject an output that resolves to the input. Build to a temporary file next
to the destination and replace the destination only after success. On failure,
preserve any previous executable. Remove temporary artifacts on both paths.

## 3. Go invocation

1. Create a fresh module directory and write formatted main.go.
2. For runtime imports, provide the checkout's absolute module replacement
   during development. See T17. Keep runtime files out of the delivery directory.
3. Run `go build -trimpath -o TEMP .` with CGO_ENABLED=0 and GOWORK=off.
4. For Linux amd64 acceptance, check that the ELF contains neither PT_INTERP
   nor DT_NEEDED. Copy only the executable to an empty directory. Run it by
   absolute path with an empty PATH. Check the expected output and status.

The ELF check measures linkage. A program that explicitly reads a data file
can still require that file.

## 4. Request validation in order

1. Match the argument vector after the executable name against four entries
   `build`, input, `-o`, output. Reject empty path arguments. Do this before
   touching the filesystem. A malformed invocation always returns 2.
2. Keep the original input spelling for diagnostics. Make absolute working
   paths for I/O. Reject an existing destination directory. Check file identity
   as well as normalized paths so hard links cannot overwrite the input.
3. Read the entry file. Reject malformed UTF-8 before passing it to the parser.
   If parsing fails, return the first source error before attempting a build.
4. Require the output parent to exist. Create a private temporary directory
   under that parent for the candidate executable. This keeps the final rename
   on one filesystem. Use a different private directory for module sources.
5. On a successful Go exit, check that the candidate is a regular executable.
   Rename it to the final destination. If rename fails, report the filesystem
   error and clean up the candidate. Never unlink the previous output first.

## 5. Diagnostic examples

Use the caller's path, one-based line and column, then a reason. The initial
English diagnostic for the second statement below should identify debugger.

```ts
console.log("before")
debugger
```

```text
example.ts:2:1: unsupported statement: debugger
```

The build process exits 1 with empty stdout. Nothing prints before. The
diagnostic goes to stderr. A toolchain failure can include Go's own lines.
Do not invent a TypeScript source location for a missing go executable.

## 6. Acceptance tests for T06 and T07

Run each row in a new directory. Seed the destination with known bytes
when checking replacement. Compare bytes after the process exits.

| Invocation or setup | Exit | Filesystem check |
| --- | ---: | --- |
| No arguments | 2 | No file created |
| `build missing.ts` | 2 | Usage takes priority over a missing file |
| `build missing.ts -o app` | 1 | Existing app unchanged |
| Source equals destination through a hard link | 1 | Both paths still contain the source |
| Valid source, output parent missing | 1 | Parent remains absent |
| Invalid emitted Go in a build-layer test | 1 | No candidate or temporary module left |
| Source and destination both contain spaces | 0 | Executable runs by its exact path |
| Second successful build changes the message | 0 | A fresh invocation prints only the new message |

For process tests, build the CLI once and invoke that file. The go run
wrapper can translate a child exit code into its own status. For unit tests
pass separate stdout and stderr buffers to the command handler.
