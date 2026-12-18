# Task queue

Start at the first ready row. Each link opens one card. A checked row means its checks passed.
See [workflow](../AGENTS.md) and the milestones below.

| Done | Task | Requires |
| --- | --- | --- |
| [x] | [C01 Index core contracts](../spec/README.md) | None |
| [x] | [C02 Replay the core suite on Node](../scripts/oracle.py) | C01 |
| [ ] | [B01 Record the pinned baseline environment](CARDS.md#b01) | C02 |
| [ ] | [B02 Measure the reference build](CARDS.md#b02) | B01 |
| [x] | [T01 Bootstrap Go](CARDS.md#t01) | C02 |
| [x] | [A01 Enforce package direction](CARDS.md#a01) | T01 |
| [x] | [A02 Account for all outcomes](CARDS.md#a02) | A01 |
| [x] | [T02 Pin the parser](CARDS.md#t02) | A02 |
| [x] | [T03 Define ordered operations](CARDS.md#t03) | T02 |
| [x] | [T04 Lower string output](CARDS.md#t04) | T03 |
| [x] | [T05 Emit Go](CARDS.md#t05) | T04 |
| [x] | [G01 Define typed Go nodes](CARDS.md#g01) | T05 |
| [x] | [T06 Build a binary](CARDS.md#t06) | G01 |
| [x] | [T07 Wire the CLI](CARDS.md#t07) | T06 |
| [x] | [G02 Switch to typed printing](CARDS.md#g02) | T07 |
| [x] | [A03 Guard deterministic output](CARDS.md#a03) | G02 |
| [x] | [T08 Compare with Node](CARDS.md#t08) | A03 |
| [x] | [T09 Verify static linking](CARDS.md#t09) | T08 |
| [x] | [T10 Automate the first gate](CARDS.md#t10) | T09 |
| [x] | [T11 Record alias hazards](CARDS.md#t11) | T10 |
| [x] | [T12 Represent absence](CARDS.md#t12) | T11 |
| [x] | [T13 Prototype shared slots](CARDS.md#t13) | T12 |
| [x] | [T14 Prototype a struct](CARDS.md#t14) | T13 |
| [x] | [T15 Choose object storage](CARDS.md#t15) | T14 |
| [x] | [T16 Implement plain objects](CARDS.md#t16) | T15 |
| [x] | [T17 Link the runtime](CARDS.md#t17) | T16 |
| [x] | [T18 Extend the IR](CARDS.md#t18) | T17 |
| [x] | [R01 Propagate alias sets](CARDS.md#r01) | T18 |
| [x] | [R02 Model unknown effects](CARDS.md#r02) | R01 |
| [x] | [R03 Choose storage with reasons](CARDS.md#r03) | R02 |
| [x] | [R04 Validate the operation matrix](CARDS.md#r04) | R03 |
| [x] | [T19 Lower const aliases](CARDS.md#t19) | R04 |
| [x] | [R05 Lower baseline object calls](CARDS.md#r05) | T19 |
| [x] | [T20 Emit object operations](CARDS.md#t20) | R05 |
| [x] | [T21 Promote alias fixtures](CARDS.md#t21) | T20 |
| [x] | [L01 Replay the deletion contract](CARDS.md#l01) | T21 |
| [x] | [L02 Add the key order family](CARDS.md#l02) | L01 |
| [x] | [L03 Track generic observers](CARDS.md#l03) | L02 |
| [x] | [L04 Preserve extra arguments](CARDS.md#l04) | L03 |
| [x] | [L05 Distinguish a sparse hole](CARDS.md#l05) | L04 |
| [x] | [E01 Close an iterator on break](CARDS.md#e01) | L05 |
| [x] | [E02 Order promise jobs](CARDS.md#e02) | E01 |
| [x] | [M01 Resolve shared modules](CARDS.md#m01) | E02 |
| [x] | [M02 Partition module cycles](CARDS.md#m02) | M01 |
| [x] | [M03 Reject unknown adapters](CARDS.md#m03) | M02 |
| [x] | [O01 Specialize one closed object](CARDS.md#o01) | M03 |
| [x] | [O02 Compare execution modes](CARDS.md#o02) | O01 |
| [x] | [O03 Detect size regressions](CARDS.md#o03) | O02 |
| [x] | [N01 Numeric values](CARDS.md#n01) | T21 |
| [x] | [N02 Presence and deletion](CARDS.md#n02) | T21 |
| [x] | [N03 Array storage](CARDS.md#n03) | L05 |
| [x] | [N04 UTF-16 operations](CARDS.md#n04) | N03 |
| [x] | [N05 Object widening and copies](CARDS.md#n05) | N01, N03 |
| [x] | [N06 Key order](CARDS.md#n06) | N02 |
| [ ] | [N07 Callable arguments](CARDS.md#n07) | N01, L04 |
| [ ] | [N08 Enumeration observers](CARDS.md#n08) | N05, N06, N07 |
| [ ] | [N09 Receiver dispatch](CARDS.md#n09) | N07 |
| [ ] | [N10 Abrupt completion](CARDS.md#n10) | N07, E01 |
| [ ] | [N11 Promise reactions](CARDS.md#n11) | N07, E02 |
| [ ] | [N12 Module initialization](CARDS.md#n12) | M02 |
| [ ] | [V01 Compare tsc](CARDS.md#v01) | O03 |
| [ ] | [V02 Compare Pi](CARDS.md#v02) | V01 |
| [ ] | [V03 Report release evidence](CARDS.md#v03) | V02, B02 |

B02 may run independently after B01. Continue to T01 if reference inputs are unavailable. Later family cards are starting points. Apply the expansion rule below before claiming phase completion.

## Milestones

Phase numbers describe ownership. A small executable slice crosses
several phases before broad language coverage.

| Phase | Deliverable | Exit evidence |
| --- | --- | --- |
| P0 | Corpus and baseline | Every core case replayed on Node, baseline report with exact inputs and gaps |
| P1 | Test and architecture checks | CI detects one forbidden dependency and one missing result in negative tests |
| P2 | Semantic IR | Located diagnostics, definition checks, evaluation order and reproducible string program |
| P3 | Runtime | Both object prototypes measured, identity and absence tests pass for chosen storage |
| P4 | Shared analysis | Aliases propagate effects to a fixed point. Unknown calls block specialization |
| P5 | Representation decisions | Native, hybrid and dynamic choices have reasons. Unproved choices use the baseline |
| P6 | Go lowering and build | Deterministic output, isolated static execution and both alias directions |
| P7 | Language | Numeric, collection, function and class families compared with Node |
| P8 | Control transfer | Exceptions, iterator closing and async traces match Node |
| P9 | Modules and host | Binding key order, module identity and isolated API tests pass |
| P10 | Optimization | Differential checks pass before accepting measured gains |
| P11 | Applications | Full denominator report and matched performance comparison |

## Expansion rule

The first 21 T cards and the additional cards in the queue define the first
slices. Later rows start a family. Before closing its phase, group remaining
catalog IDs by operation and add a card for each missing behavior. Use batches
of at most five related fixtures. Record deferred IDs and blockers. The phase
stays open until its exit evidence exists. Revisit a case when its last
dependency lands. Keep the corpus denominator fixed across phases.

For example, before handling all generic objects, test a literal passed
through a generic dictionary and observed with Object.keys. Next introduce
a variable, then an intersection and finally an external observer. Run the
four order cases in the corpus together after every change.

## Review points

* Before production storage, compare slot and struct prototypes against the same
  mutations. Reject copies on casts. Record any unsupported operation.
* Before expanding syntax, demonstrate a closed object and an escaped alias
  through the same analysis and planner. Test the unsafe alternative.
* Before a release, run [the scorecard](08_verification.md). Publish failures and
  unsupported features with the results. A missing measurement stays unknown.
