# 05. Objects and property order

## 1. Identity and copying

| Operation | Outer identity | Nested references | Example |
| --- | --- | --- | --- |
| Assign a to b | Shared | Shared | [Write through b](../spec/objects/alias-write.txtar) |
| Write through the original | Shared | Shared | [Read through b](../spec/objects/alias-read.txtar) |
| Assert a wider type | Shared, including added fields | Shared | [Downcast](../spec/objects/downcast-mutate.txtar) |
| Spread into a fresh literal | New | Shared | [Shallow copy](../spec/objects/spread-copy.txtar) |
| structuredClone on plain objects and arrays | New | Cloned | [Dynamic key and clone](../spec/objects/structured-clone-keyed-write.txtar) |

Given an object with a dynamically added array field, clone it and then change
the original array. The clone still reads 2 while the original reads 3.
A clone that visits only statically declared fields loses the array altogether.

## 2. Read, write and delete

For an ordinary data property, consult own storage first. If absent, continue
on the prototype chain when supported. Stop on a present undefined. Reading an
accessor invokes its getter exactly once with the original receiver. A skipped
short-circuit operand invokes nothing. See [getter effects](../spec/objects/getter.txtar).

For writable own fields, replacing the value keeps its position. Creating a
field marks it present and records its insertion. Removing a configurable
field drops its position. Deleting an already missing field has no further
effect. Preserve all sibling fields. See [optional deletion](../spec/objects/delete-optional.txtar).

## 3. Enumeration

For Object.keys, collect enumerable own string keys. Emit canonical array
indices from 0 through 4294967294 in ascending numeric order. Then emit other
strings in creation order. The strings "01" and "4294967295" are ordinary
keys. Exclude symbols. Never rely on Go map iteration.

| Action | Object.keys result |
| --- | --- |
| Insert b, a, 10, 2 | 2,10,b,a |
| Delete b | 2,10,a |
| Insert b again | 2,10,a,b |

See [reinsertion](../spec/objects/reinsert.txtar). For the string-keyed
examples below, spread reads properties in enumeration order. JSON visits
the resulting object's enumerable own strings.

## 4. Where order becomes visible

| Boundary | Required observation |
| --- | --- |
| [Generic dictionary](../spec/objects/generic-record-order.txtar) | Moving a spread changes z,x,y to x,y,z |
| [Generic intersection](../spec/objects/generic-options-order.txtar) | limit precedes description |
| [Dictionary result](../spec/objects/spread-into-index-signature-order.txtar) | type precedes the supplied options in JSON |
| [Imported observer](../spec/bindings/package-observes-keys.txtar) | The adapter sees the order used by the caller |

Carry these observations back to the allocation even when a type parameter
has been resolved to a concrete shape.

## 5. Ordinary object state

Use one backing identity for each live object. A practical baseline contains
the following logical fields. The storage experiment in T13–T15 can change
their physical layout.

| Field | Initial state | Update rule |
| --- | --- | --- |
| Identity | Fresh | Stable for the lifetime of the object |
| Prototype | Ordinary object prototype or explicitly null | Follow for inherited lookup |
| Own properties | Empty | Map keys to data or accessor descriptors |
| String insertion order | Empty | Add on creation and remove on successful deletion |
| Extensible | True for a new literal | Blocks addition when false |

A data descriptor holds value and writable. An accessor descriptor holds
getter and setter. Both carry enumerable and configurable. A normal field
created by a literal has all three data flags true. If supporting
Object.defineProperty, omitted flags for a new field default to false.
Omitted flags on a redefinition retain their old values.

## 6. Lookup with an inherited getter

Keep the original receiver separate from the object currently searched.

```text
read(receiver, key):
    cursor = receiver
    while cursor is not null:
        descriptor = ownDescriptor(cursor, key)
        if descriptor exists:
            if data: return descriptor.value
            if getter missing: return undefined
            return call(getter, receiver, [])
        cursor = prototype(cursor)
    return undefined
```

A presence test walks descriptors without reading the value. Object.hasOwn
stops after the first object. The in operator follows the prototype. Neither
operation invokes an ordinary getter.

```js
let reads = 0
const parent = { get label() { reads++; return this.name } }
const child = Object.create(parent)
child.name = "child"
console.log(Object.hasOwn(child, "label"), "label" in child, reads)
console.log(child.label, reads)
```
```text
false true 0
child 1
```

## 7. Mutation decision table

Apply this table to ordinary assignment with the object itself as receiver.
The first applicable descriptor is the nearest one on its prototype chain.

| Condition | Action | New own key? |
| --- | --- | --- |
| Writable own data property | Replace value in its existing slot | No |
| Inherited writable data property | Create an own data property if extensible | Yes on success |
| Accessor with setter | Call setter with receiver and assigned value | No automatic slot |
| Getter only or non-writable property | Fail the write | No |
| No descriptor | Create an own property if extensible | Yes on success |

On strict assignment failure throw TypeError. Reflect.set returns false
for a refused ordinary write. A setter exception propagates. Never catch it
and retry with a new field. For strict deletion of a non-configurable own
property throw TypeError. Deleting an inherited property does not delete it
on the prototype.

```js
const parent = { x: 1 }
const child = Object.create(parent)
child.x = 2
console.log(parent.x, child.x, Object.hasOwn(child, "x"))
delete child.x
console.log(child.x, Object.hasOwn(child, "x"), "x" in child)
```
```text
1 2 true
1 false true
```

## 8. Spread with side effects

For each spread source, skip null and undefined. For an object, take its
ordered own key list once. For each key, recheck the current own descriptor.
Skip a removed or non-enumerable key. Read an eligible key once and create
a data property on the target. An overwritten key keeps its original position.
Ordinary spread includes enumerable symbol keys after strings when symbols
are supported. Object.keys excludes symbols.

```js
const source = {
  get a() { delete this.b; this.c = 3; return 1 },
  b: 2
}
const copy = { ...source }
console.log(Object.keys(copy).join(","), Object.keys(source).join(","))
console.log(Object.getOwnPropertyDescriptor(copy, "a").value)
```
```text
a a,c
1
```

The initial list contains a and b. Reading a removes b and adds c. The
descriptor check skips b and the original list never included c.

## 9. Graph copying and JSON

For structuredClone on plain data, allocate a destination before visiting
its children and memoize the source-to-destination identity pair. Reuse the
memoized result on every repeated edge. Preserve array length and holes.
Keep the memo table local to one clone call.

```js
const shared = { n: 1 }
const a = { x: shared, y: shared }
a.self = a
const b = structuredClone(a)
console.log(b !== a, b.self === b, b.x === b.y, b.x !== shared)
```
```text
true true true true
```

For JSON.stringify on plain data without a replacer, omit object properties
whose value is undefined and emit null for the corresponding array positions.
Serialize non-finite numbers as null. Reject cycles with TypeError. Track
only active ancestors for cycle detection so shared siblings serialize twice.
Custom toJSON hooks, exotic descriptors and Proxy traps require their own
support before enabling shortcuts that bypass their effects.
