# 07. Modules and code generation

## 1. Module identity

Resolve each relative import from its importing file. Normalize redundant
path components before assigning a module ID. In the initial acyclic subset,
create a record for each resolved module with an ID, initialization state
and export bindings.

| State | Action |
| --- | --- |
| New | Mark initializing, initialize dependencies in source order and run the body |
| Initializing | A cycle was reached. Reject unsupported cycles before emission |
| Ready | Reuse the existing bindings |
| Failed | Propagate the failure without running the body again |

Discover unsupported cycles while walking the graph before code generation.
Runtime initialization executes only for accepted graphs. Grouping cycles
into Go packages solves a packaging problem. JavaScript live bindings and
early reads still need their own tests.

In [shared imports](../spec/modules/shared.txtar), both paths denote state.ts.
Its initializer prints init once. Both imports expose the same object, so
the next line is true.

## 2. Package boundaries

Resolve a bare package through an explicit adapter mapping. A missing mapping
must identify the original import before the build starts. The oracle stages
a local JavaScript package. Native tests use a Go adapter with the same
observable contract. An adapter may enumerate keys even if the caller never
does. See [external enumeration](../spec/bindings/package-observes-keys.txtar).

## 3. Storage planning

1. Assign stable IDs to allocations in source order. Seed each result with
   its own ID. Maintain a set of possible IDs for each reference.
2. Propagate those sets along assignments, call arguments, captured variables,
   stores, loads and returns. Revisit consumers when a set grows.
3. Record writes, deletion, identity comparisons and enumeration against all
   reachable targets. Unknown consumers may retain and mutate nested objects.
4. Stop when facts stop changing. Missing analysis information blocks any
   optimization that requires it. Record the source location and reason.

| Evidence | Permitted choice | Fallback |
| --- | --- | --- |
| Fixed fields and compatible writes, no unknown observers | Native fields with preserved identity | Shared runtime object |
| Known shape with observable presence or order | Shared object with tested metadata | Shared runtime object |
| Unknown writes or consumers | General runtime operations | Located error if semantics are unsupported |

For [a closed point](../spec/objects/closed.txtar), the planner may use two
numeric fields. The sum must be 5 in both modes. For [a callback write](../spec/objects/escape.txtar),
the later read must observe string changed. A numeric field with no path for
a different value would invalidate that result.

## 4. Lowering and printing

Lower consumes the chosen representation and produces typed Go nodes.
Preserve the originating operation ID. The printer formats those nodes
without reconsidering storage. Sort unordered compiler data by stable ID.
Keep observable property and operation order intact. Two builds in different
temporary directories must emit byte-identical Go for identical inputs and tools.

## 5. Resolving a small module graph

Given entry.ts importing left.ts and right.ts in that order, with each
importing state.ts, construct one record per canonical file identity.
In this acyclic subset use source order for dependency traversal.

| Visit | Record transition | Body run so far |
| --- | --- | --- |
| entry then left | Both enter Initializing | None |
| state from left | New to Initializing to Ready | state |
| Return to left | Initializing to Ready | state, left |
| right imports state | state is Ready | state, left |
| Finish right then entry | Both reach Ready | state, left, right, entry |

Named imports refer to the exporting binding. Storing its initial value in
a new local would hide later assignments. A type-only import creates no
runtime initialization edge. A side-effect import creates an edge even
when it supplies no local name. Resolve missing imports before executing
any initializer. Include the importing file and original specifier in the error.

For M02, compute strongly connected components over runtime edges. Assign
one Go package per selected group. Preserve initialization order separately
from package names. Grouping two files does not license running both bodies
in alphabetical order. Until cyclic binding initialization is implemented,
diagnose the cycle with its import chain.

## 6. Alias analysis by example

For each value v, let targets(v) be a set of allocation sites plus an
optional unknown marker. For each site s and property k, keep targets(s,k).
A wildcard property accumulates writes whose key is unknown. Primitive
writes still contribute possible value kinds even with no reference targets.

| Instruction | Constraint |
| --- | --- |
| Allocate s into v | Add s to targets(v) |
| Assign v to w | Union targets(v) into targets(w) |
| Store x into v.k | For each target s of v, union targets(x) into targets(s,k) |
| Read v.k into w | Include targets(s,k) and wildcard writes for each s |
| Read an unknown key | Include every candidate field and wildcard write |
| Call a known function | Propagate actuals to formals and returns back to the call result |
| Call an unknown function | Mark reachable actuals and receiver escaped. Mark the result unknown |

Requeue a constraint whenever one of its inputs grows. Register dependencies
for newly discovered receiver sites as well as value IDs. Escape propagates
through fields discovered after the first visit. Handle recursion with the
same work queue. For a finite set of sites, keys and flags, monotone unions
eventually stop changing. Widen unbounded computed keys to the wildcard.

### 6.1 Late discovery of a nested alias

```ts
const child = { n: 1 }
const box = { child }
const other = box
external(other)
console.log(child.n)
```

If the external-call constraint runs first, it may initially know only that
box escapes. When the store into box.child is discovered, revisit escape
propagation. Both box and child can be mutated by the external consumer.
A disconnected allocation retains its own facts. Changing constraint
processing order must yield the same final facts and explanation.

## 7. Decision procedure and fallback

```text
choose(site, facts, operations):
    if facts are incomplete or unknown effects reach site:
        return checkedBaseline(operations)
    if fixed keys and compatible writes and no metadata observations:
        if native handles every operation: return Native
    if hybrid handles every operation and required metadata: return Hybrid
    return checkedBaseline(operations)
```

checkedBaseline returns a general representation only when every required
operation has runtime semantics. Otherwise report the unsupported operation
at its original span. A capability flag is valid only with the corresponding
test in R04. Choose before execution so all aliases share one backing store.

| Change to a closed point | Required review |
| --- | --- |
| Add another numeric write to x | Native remains possible if no other effects change |
| Delete x | Track presence or fall back |
| Pass through an enumerating adapter | Prove key order or retain metadata |
| Pass to an unknown callback | Use the checked baseline for reachable objects |
| Introduce unsupported Proxy behavior | Report unsupported semantics |

### 7.1 What to inspect in generated Go

For a proven closed point, the generated body can use the following shape.
The field names are illustrative. The observable output is 5.

```go
type point struct {
    X float64
    Y float64
}
p := &point{X: 2, Y: 3}
fmt.Println(p.X + p.Y)
```

For an escaped point the generated code must read the current dynamic
field after the call. Loading it into a temporary before the call is invalid
even if no assignment appears in the caller. Validate both the decision
reason and the final output. A matching output alone cannot prove that
specialization occurred.

## 8. Representation choices and test obligations

| Value | Native candidate | Hybrid candidate | Dynamic baseline |
| --- | --- | --- | --- |
| Number | float64 | Optional tagged number | Tagged value |
| String | Go string for proven safe operations | UTF-16 helpers | JS string value |
| Object | Pointer to fixed fields | One identity with presence and order metadata | Runtime object |
| Array | Dense storage behind stable identity | Shared storage with holes | Runtime array |
| Callable | Direct call with proven receiver and arity | Typed entry on shared function | Variadic runtime call |

Start with baseline and native strings. Enable a new choice only after its
operation tests exist. A closed object requires known keys, compatible writes,
no observable metadata and no unknown consumers. Use hybrid only when every
observed operation has a tested implementation. Otherwise use the baseline.
Reject unsupported semantics with a diagnostic. Baseline and optimized modes
must produce the same observable results.

### Crossings to test

| Path | Conservative effect | Required observation |
| --- | --- | --- |
| any, unknown, assertion, dictionary | Wider writes possible | Aliases share mutation |
| Generic parameter, spread, JSON, external adapter | Key order observable | Preserve creation order and integer-index rules |
| Delete, optional field, keyed write | Presence changes | Missing differs from present undefined |
| Method replacement, bind, prototype, spy | Target or receiver may change | Resolve at call time and pass all arguments |
| Unknown import, callback, Proxy | Arbitrary effects | Keep dynamic or diagnose unsupported behavior |

For each enabled representation track box, unbox, read, write, call, identity,
enumeration, delete and prototype lookup. A supported cell needs a test ID.
Record a reason for inapplicable cells. A missing cell blocks that optimization.
