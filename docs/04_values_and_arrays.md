# 04. Values and arrays

## 1. Property lookup

A lookup returns a presence flag and a value. For own data properties on a
plain object, use the following table. The read column assumes no inherited key.

| Stored state | Present | Read | Object.hasOwn |
| --- | --- | --- | --- |
| No property | false | undefined | false |
| Explicit undefined | true | undefined | true |
| Explicit null | true | null | true |
| Empty string | true | "" | true |

Deleting an own field clears presence. Assigning undefined sets presence.
Never infer presence from the zero value of a Go field. See
[the presence case](../spec/objects/presence.txtar).

## 2. Primitives

| Operation | Required result | Example |
| --- | --- | --- |
| Strict equality on NaN | False even against itself | [Numbers](../spec/values/numbers.txtar) |
| Object.is on negative and positive zero | False. Preserve the sign through lowering | [Signed zero](../spec/values/numbers.txtar) |
| String length and charCodeAt | Count UTF-16 code units | [UTF-16](../spec/values/utf16.txtar) |
| String iteration | A valid surrogate pair yields one code point | [Iteration](../spec/values/utf16.txtar) |
| String.raw | Keep the backslash and following n as two characters | [Raw template](../spec/values/raw.txtar) |

For 😀 the length is 2, the first unit is 55357 and spreading the string
produces one element. A byte count of 4 and a rune count of 1 both give
the wrong length. Use helpers when native string operations would disagree.

## 3. Arrays

Track identity, length and occupied indices separately. For `[, undefined]`,
length is 2. Index 0 is absent and index 1 exists. Both reads yield undefined
when there is no inherited entry. The in operator observes the difference.
See [sparse indices](../spec/arrays/hole.txtar).

When b aliases a, pushing through b writes the element at the old length and
increments the shared length. A later read through a observes both changes.
Copying a Go slice header can leave a stale length even with a shared backing
array. See [shared array storage](../spec/arrays/shared.txtar).

## 4. Conversion rules for the core runtime

A value carries a kind and a payload. Undefined and null have distinct kinds
and no payload. Keep the number payload as binary64, including signed zero.
A reference payload identifies its backing object. A lookup's presence bit
belongs to the lookup result and is never itself a JavaScript value.

| Input | Boolean context | Nullish fallback `x ?? d` | Default parameter `x = d` |
| --- | --- | --- | --- |
| undefined | false | d | d |
| null | false | d | null |
| false | false | false | false |
| 0 or negative zero | false | x | x |
| NaN | false | x | x |
| Empty string | false | x | x |
| Object or empty array | true | x | x |

Evaluate a fallback expression only when selected. For optional access
`a?.[key()]`, evaluate a once. If nullish, return undefined before calling
key. A missing property on a non-nullish base still evaluates the key.

```js
let calls = 0
function key() { calls++; return "x" }
const missing = null
console.log(missing?.[key()] ?? "none", calls)
console.log(({ x: 0 })?.[key()] ?? "none", calls)
```
```text
none 0
0 1
```

## 5. Which equality operation to use

| Pair | Strict equality | Object.is | SameValueZero |
| --- | --- | --- | --- |
| NaN, NaN | false | true | true |
| +0, -0 | true | false | true |
| null, undefined | false | false | false |
| Two names for one object | true | true | true |
| Two fresh empty objects | false | false | false |

Compare strings by their UTF-16 code-unit sequence. Do not normalize Unicode.
For future Map and Set keys use SameValueZero. A Go map keyed by raw float64
does not by itself implement the NaN case. Reference comparisons must not
walk properties or invoke user code.

## 6. Indexed writes and length

For ordinary arrays with writable length and configurable elements, hold
a length and a mapping from occupied indices to values. Dense storage can
replace the mapping when it preserves exactly the same observations.

1. Check whether the property name is a canonical array index using the
   range in [chapter 05](05_objects.md). An ordinary property such as
   "01" leaves length unchanged.
2. Writing index i marks it occupied and sets length to max(length, i + 1).
   Intervening slots stay absent. Deleting an index leaves length unchanged.
3. Increasing length creates no occupied entries. Reducing length removes
   occupied entries at or above the new length. Validate the requested length
   before mutating storage. Fractional or negative numeric lengths throw RangeError.
4. Array iteration reads each index. In the absence of inherited elements,
   spreading a sparse array creates present undefined entries for holes.
   Array.map skips missing indices and preserves holes in its result.

```js
const a = []
a[2] = 7
a["01"] = 8
console.log(a.length, 0 in a, 0 in [...a], 0 in a.map(x => x))
delete a[2]
console.log(a.length, 2 in a)
a.length = 1
console.log(a.length, a["01"])
```
```text
3 false true false
3 false
1 8
```

## 7. String indexing

A valid high and low surrogate pair occupies two positions. Indexed access
returns one code unit even if it is an isolated surrogate. An out-of-range
index yields undefined, charAt yields an empty string and charCodeAt yields
NaN. Keep isolated units intact across slicing and concatenation. Converting
through a Go rune sequence can replace isolated units with U+FFFD.

```js
const s = "😀"
console.log(s[0].charCodeAt(0), s[1].charCodeAt(0), s[0] + s[1] === s)
console.log(s[2] === undefined, s.charAt(2) === "", Number.isNaN(s.charCodeAt(2)))
```
```text
55357 56832 true
true true true
```
