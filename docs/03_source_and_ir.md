# 03. Source and ordered operations

## 1. Accepted input by step

* T04 accepts a sequence of direct, unshadowed console.log calls. Each takes
  one string literal. Parse before lowering. Decode escape sequences once.
* T19 adds top-level const bindings, a single string field in an object
  literal, an optional any annotation on an alias, a field assignment and
  logging a field. A const binding fixes the reference. Its fields can change.
* Later chapters describe additional operations. Until implemented, reject
  each unsupported construct at its source location.

For a valid call followed by `debugger;` on the next line, report the path,
line 2, column 1 and the unsupported feature. The earlier call produces no output.

### 1.1 From bytes to a syntax tree

Use the TypeScript parser in .ts mode for the initial entry file. Preserve
the original source text and line starts for diagnostics. Reject malformed
UTF-8 before scanning. Let the scanner handle identifiers, quoted strings,
escape sequences, comments and punctuation. Let the parser determine statement
boundaries, precedence and automatic semicolon insertion. Splitting the file
at newlines would break calls that span several lines.

For example, this is one statement under T04.

```ts
console /* global logger */ .log(
  ("hello")
)
```

The abstract syntax tree (AST) groups the receiver and method before applying
the argument list. This simplified view omits punctuation and end-of-file nodes.

```text
SourceFile
  ExpressionStatement
    CallExpression
      callee: PropertyAccessExpression
        receiver: Identifier(console)
        name: Identifier(log)
      arguments[0]: ParenthesizedExpression
        StringLiteral("hello")
```

Check syntax diagnostics for the whole file before walking the tree. A parser
may recover from an error by synthesizing a missing token. Never lower such
a recovered tree. Report the earliest syntax error in source order. Preserve
the start of the offending token for the diagnostic, excluding leading trivia.
For a missing token at end of file, use the end position.

### 1.2 Match the tree in source order

Resolve names by scope before identifying built-ins. Keep declaration identity
separate from the initialized value map. A later local declaration named
console shadows the global name throughout its scope, even before the local
initializer has run. No earlier call in that scope may become an intrinsic.

| Node | Required checks | Action |
| --- | --- | --- |
| SourceFile | No syntax errors | Visit top-level statements in order |
| ParenthesizedExpression | Wrapping an otherwise supported expression | Unwrap for matching and keep the original span |
| CallExpression | Direct global console.log, no optional chain or type arguments, exactly one ordinary argument | Lower the argument before LogLine |
| StringLiteral | Single or double quotes | Use the decoded value from the parser |
| VariableStatement at T19 | One const declarator, identifier binding, supported initializer and annotation | Resolve the initializer before binding its result |
| ObjectLiteralExpression at T19 | One ordinary property assignment with an identifier key and string value | Allocate once, then initialize the field |
| PropertyAccessExpression at T19 | Bound object and known field | Read with Get or select the target of Set |
| Assignment at T19 | Plain equals, writable field and string literal on the right | Evaluate the receiver once, then the value, then Set |

Match the whole statement before emitting its operations. At these milestones,
reject any unmatched node, including an empty statement, a template literal,
a spread argument or a bracket lookup. Keep the rejection specific to the
first unsupported feature. For example, a bracket lookup on console is a
valid TypeScript expression but fails the direct property access rule.

### 1.3 Diagnostic priority and test inputs

| Input or situation | First failure | Expected result |
| --- | --- | --- |
| A valid log followed by an unclosed call | Parsing | Report the syntax error before lowering either call |
| A local console used before its declaration | Name resolution | Reject the uninitialized reference |
| A log with two string arguments | Call matching | Report the unsupported argument count |
| A read of a missing field at T19 | Field matching | Report the field at the access site |
| A LogLine instruction with a missing definition | IR validation | Report an internal error with the operation ID |

T02 tests scanning and parsing. T04 tests call recognition. T19 tests
bindings and property access. T03 tests malformed IR directly. Keep these
tests independent so a parser recovery change cannot mask a lowering defect.

## 2. Program state

| Field | Meaning |
| --- | --- |
| Span | Source path and one-based start line and column |
| ValueID | Unique definition within the program |
| Operands | Previously defined IDs in evaluation order |
| Literal | Decoded string or property key when the opcode requires one |
| Bindings | Resolved local symbol to current value ID |

Validate each operand before recording the result. Reject unknown opcodes,
undefined operands, duplicate definitions and malformed operand counts.
An operation with only a side effect needs no result binding.

## 3. Trace of an alias write

```ts
const a = { x: "first" }
const b: any = a
b.x = "second"
console.log(a.x)
```

| Step | Operation | State after the step |
| --- | --- | --- |
| 1 | v0 = NewObject | One empty object |
| 2 | v1 = String("first"), Set(v0, "x", v1) | a resolves to v0 |
| 3 | Bind b to the ID of a | Both symbols resolve to v0 |
| 4 | v2 = String("second"), Set(v0, "x", v2) | The original property changes |
| 5 | v3 = Get(v0, "x"), LogLine(v3) | Output is second followed by a newline |

Preserve the order of effects even if a later operation ignores the value.
Quote data when emitting Go. For example a source backslash must survive a
round trip through the Go printer without another escape decoding pass.

## 4. Examples

- [Single call](../spec/basics/hello.txtar)
- [Escapes and call order](../spec/basics/escapes.txtar)

## 5. Initial grammar and rejection rules

Use the pinned TypeScript parser for lexical syntax, comments, parentheses
and semicolon insertion. Match the resulting AST against this subset.
The grammar below describes accepted node shapes after parsing.

```text
T04 Program    = LogLiteral*
LogLiteral     = console.log(StringLiteral)
T19 Program    = Statement*
Statement      = LogLiteral | Declare | Write | LogField
Declare        = const Name [ : any ] = ( Object | BoundObjectName )
Object         = { Identifier : StringLiteral }
Write          = BoundObjectName . Identifier = StringLiteral
LogField       = console.log(BoundObjectName . Identifier)
```

T19 only accepts fields known to exist on the allocated object. Reject
computed keys, unknown fields, extra arguments and special prototype
initializers until their semantics are implemented. Exclude a local symbol
named console from the intrinsic path. An annotation `any` changes static
information but leaves the binding's runtime identity intact.

Resolve an initializer before committing its binding. A self-reference
during initialization is invalid for this subset. Track symbol identity
independently from the spelling used for diagnostics. Reject an assignment
to the const binding itself. Accept a write to its writable field.

## 6. Instruction reference

| Opcode | Operand IDs | Immediate | Result | Observable effect |
| --- | --- | --- | --- | --- |
| String | None | Decoded text | String | None |
| NewObject | None | None | Fresh reference | Allocates identity |
| Set | Receiver, value | Property key | None | Updates storage |
| Get | Receiver | Property key | Value | May invoke a getter in later phases |
| LogLine | Value | None | None | Writes one line |

A property key belongs to the instruction. It does not consume an operand
slot. A declaration that introduces an alias updates the symbol table and
emits no copy operation. Keep source locations on uses as well as definitions.

### 6.1 Validation algorithm

```text
defined = empty map
for op in program order:
    require a valid source span and known opcode
    require the operand count and immediate allowed by the opcode
    for each operand:
        require its ID already exists in defined
        require its kind is valid for this position
    if this opcode produces a value:
        require a fresh result ID
        insert the result kind into defined
    otherwise require no result ID
```

For T19 a known string field yields a string. A generic Get in a later
phase can produce an arbitrary value. Require an explicit conversion or
a runtime formatter before using such a value as string-only output.

### 6.2 Negative unit vectors

| Sequence | First invalid operation | Reason |
| --- | --- | --- |
| `LogLine(v0)` | LogLine | Use before definition |
| `v0 = String("a"), v0 = NewObject` | NewObject | Duplicate ID |
| `v0 = String("a"), Get(v0,"x")` | Get | Invalid receiver for the subset |
| `v0 = NewObject, Set(v0,"x",v1)` | Set | Undefined value |
| `v0 = String("a"), v1 = LogLine(v0)` | LogLine | Side effect cannot define v1 |

## 7. Evaluation order beyond straight-line code

For a computed assignment evaluate the receiver, key expression and right
side once each, in that order. Preserve the receiver across the right side.
For a short circuit, lower the right operand into a conditional block.
Eagerly evaluating both sides and selecting one result loses side effects.

```js
const events = []
const obj = {}
function step(label, value) { events.push(label); return value }
step("base", obj)[step("key", "x")] = step("rhs", 3)
false && step("skipped", 0)
console.log(events.join(","), obj.x)
```
```text
base,key,rhs 3
```

Once branches exist, a definition available on only one incoming path cannot
be used after the join without merging values from all reachable paths.
The straight-line validator alone cannot establish this condition.
