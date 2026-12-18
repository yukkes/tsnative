# Native compatibility checkpoint

Linux amd64, Go 1.27.5, Node 24.22.3, Python 3.12.14. The development
compiler needs the original checkout. Generated executables run with
CGO disabled, GOWORK off, -trimpath and -buildvcs=false.

## Core

[GitHub Actions run 50409505305](https://github.com/yukkes/tsnative/actions/runs/50409505305)
verified 1329a80. All [30 native cases](native-core.tsv) matched archived
stdout and passed independent comparisons with Node. Both static ELF
checks passed. No optimized-mode or general TypeScript parity is implied.

## Historical sample

The [per-ID results](historical.tsv) contain 28 exact native
matches, 356 located compiler rejections and no missing cases, timeouts,
crashes or mismatches among the programs that built. All 20 matches from c76c956 remain green.
Eight additional cases match, covering templates, enum lookup, re-exports,
a cyclic import, Map initialization and three object cases.
This comparison uses archived stdout, empty stderr and exit 0. It does
not execute the archived JavaScript, adapters or Go snapshots. The same
offline key adapter as the core suite is enabled. The script verifies
the index digest and each fixture digest and exits 1 for incomplete parity.

```sh
work=$(mktemp -d)
mkdir "$work/legacy"
gh api repos/yukkes/tsnative/tarball/93ab5ffc7ec87d6115aaefe96089b147ea51d93c > "$work/legacy.tgz"
tar xzf "$work/legacy.tgz" -C "$work/legacy" --strip-components=1
go build -o "$work/tsnative" ./cmd/tsnative
python3 scripts/historical.py "$work/legacy" "$work/tsnative" > "$work/results.tsv"
```

## Application entry probes

The following GitHub tarball endpoints supplied the source trees. Unpack
each with one leading path component removed. Keep the compiler path
absolute and use a fresh output directory for each probe.

| Tree | Repository | Commit |
| --- | --- | --- |
| TypeScript | microsoft/TypeScript | 4d4f005c8541e0255a9d8791205fdce326e462bc |
| Pi | earendil-works/pi | 867444aa64f64a5dd69efe74a620530fa5fd37ea |
| Pi wrapper | yukkes/pi-scriptgo | 73779907d38f2d43ebe01855af549b317e56f6b0 |

From the TypeScript root, the following command exited 1.

```sh
"$work/tsnative" build src/tsc/tsc.ts -o "$(mktemp -d)/candidate"
```

```text
src/compiler/core.ts:1066:97: unsupported expression
```

The namespace import now resolves through the .js specifier and star
re-exports. Shorthand object parameters and delayed reads through named
imports in cycles are supported. The compiler handles empty Maps and literal
entry pairs with scalar values. Initialization stops at the conditional
expression testing Array.prototype.at. The pinned conformance tree
contains 5,907 .ts and .tsx files. All 5,907 comparisons remain unrun.
There is no candidate executable for library-layout verification.

From the Pi root, the following command exited 1. The diagnostic path
below is relative to that checkout.

```sh
"$work/tsnative" build packages/coding-agent/src/cli.ts -o "$(mktemp -d)/candidate"
```

```text
packages/coding-agent/src/config.ts:1:1: unsupported import "accessSync" from "fs"
```

Ambient declarations are erased. The first unresolved host binding is
accessSync from the Node file system module. The wrapper lists 44 mock scenarios.
All 44 and the upstream tests remain unrun. No live providers were used.
Performance ratios are unknown. The [reference tree discrepancy](B01.md)
and the absence of candidate application binaries prevent paired trials.
