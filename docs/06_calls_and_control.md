# 06. Calls, control flow and jobs

## 1. Function calls

1. Evaluate the callee once. For a method, retain the receiver while looking
   up the callable. Resolve overrides on the runtime object.
2. Evaluate arguments from left to right. Preserve the actual argument count
   and every supplied value across narrower type declarations.
3. Choose the receiver. A bound receiver wins over a later call receiver for
   ordinary calls. Create a fresh activation with shared captured bindings.
4. Execute the body. Propagate a return or exception through pending cleanup.

| Situation | Observation |
| --- | --- |
| [Two closures](../spec/functions/closure.txtar) | The increment and subsequent read both produce 1 |
| [Narrow then widen](../spec/functions/extra-param-through-narrow-type.txtar) | An omitted context produces x-1. A supplied one produces y7 |
| [Explicit receiver](../spec/functions/receiver.txtar) | call selects 2. Binding first keeps 1 |
| [Base reference](../spec/classes/dispatch.txtar) | The override calls the base method and adds 1, yielding 2 |

A typed fast call requires proof that it preserves these observations. Otherwise
use the shared callable's general entry point.

## 2. Leaving a protected region

Record the pending completion kind, value and any loop target. Execute the
finally block once. Normal completion resumes the saved action. A new abrupt
completion from finally replaces it. In [the return example](../spec/control/finally.txtar)
the saved value 1 is replaced by 2.

When breaking out of a for-of loop over a generator, call its return method
if present and finish cleanup before continuing after the loop. The
[iterator example](../spec/control/iterator-close.txtar) prints 1, close and
done on separate lines. The continuation cannot run before close.

## 3. Promise jobs

Queue reactions to already fulfilled promises for later execution. Finish
the current synchronous work, then drain jobs in first-in, first-out order.

| Event | Remaining jobs | Output so far |
| --- | --- | --- |
| Schedule first and second | first, second | empty |
| First logs 1 and schedules third | second, third | 1 |
| Second logs 2 | third | 1, 2 |
| Third logs 3 | empty | 1, 2, 3 |

See [nested jobs](../spec/async/jobs.txtar). This trace covers promise
reactions only. Timers, nextTick and unhandled rejection policy need separate
contracts before support is claimed.

## 4. Parameters and captured bindings

Store the actual argument vector separately from parameter bindings. Initialize
parameters left to right. For each omitted parameter use undefined. Run its
default initializer only for undefined. Later defaults can observe earlier
parameters. The rest parameter gets a fresh array containing the remaining
actual arguments. Do not pad arguments.length with defaulted parameters.

```js
function probe(x = 7, ...rest) {
  console.log(arguments.length, x, rest.length)
}
probe()
probe(undefined)
probe(null, 2, 3)
```
```text
0 7 0
1 7 0
3 null 2
```

A closure captures a binding cell. Two closures created in one invocation
share that cell. Separate invocations allocate separate cells. For a loop
declaring let, create the per-iteration binding before executing the update
expression. Capturing a single mutable Go variable for the entire loop
would make all callbacks observe the final value.

## 5. Call target lookup

For `receiver.method(arg())`, resolve the method before running arg.
If arg replaces that method, the ongoing call keeps the old callable.
The next call sees the replacement. Preserve the receiver independently
from the selected function. Arrow functions use their lexical receiver.

```js
const o = { label: "old", f(x) { return this.label + x } }
function change() { o.f = () => "new"; return "!" }
console.log(o.f(change()), o.f())
```
```text
old! new
```

For a base method reached through super, start lookup on the prototype of
the method's home object. Keep the derived instance as this. A direct call
to a Go function with a copied base struct would lose derived fields.

## 6. Completion records

Track kind, optional value and optional label. Use separate control
information for a thrown undefined and normal completion. Process handlers
from the innermost protected region outward.

| Pending action | Handler encountered | Next action |
| --- | --- | --- |
| Throw | Matching catch | Bind the thrown value and execute catch |
| Return, break or continue | Catch | Bypass catch |
| Any completion | Finally | Save pending action and execute cleanup once |
| Saved action | Cleanup finishes normally | Restore saved action |
| Saved action | Cleanup exits abruptly | Discard saved action and propagate new one |
| Continue to current for-of loop | Iterator boundary | Request the next element without closing |
| Break leaving for-of | Iterator boundary | Close before resuming after the loop |

Do not re-enter the same finally when its body throws. A thrown value
propagating out of a loop body takes precedence over a second exception
from iterator return. On an ordinary break, a throwing return replaces
the break. Natural exhaustion does not trigger another return call.

```js
function* items() {
  try { yield 1 } finally { throw new Error("cleanup") }
}
for (const fail of [false, true]) {
  try {
    for (const x of items()) {
      if (fail) throw new Error("body")
      break
    }
  } catch (e) { console.log(e.message) }
}
```
```text
cleanup
body
```

## 7. Async suspension

Calling an async function starts its body synchronously. An await saves
the continuation, including live bindings and pending handlers. Adopt the
awaited value using promise resolution. Resume through a reaction job even
for a plain value. Fulfillment supplies the expression result. Rejection
resumes with a throw at the await site. A return resolves the outer promise
and an uncaught throw rejects it.

```js
async function f() {
  console.log("start")
  await 0
  console.log("resume")
}
f().then(() => console.log("done"))
console.log("caller")
```
```text
start
caller
resume
done
```

An implementation may use Go workers for external I/O. Workers must enqueue
completion work on the owning runtime. They cannot independently resume
JavaScript frames and race their observable effects.
