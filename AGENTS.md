# One task per session

Use English for code, tests and project documents. Keep the user's language for replies.

1. Find the requested ID in [the queue](docs/TASKS.md). With no ID, take the
   first unblocked unchecked row whose dependencies are complete. Confirm the prerequisite
   files and tests exist. Report a missing dependency by ID.
2. Read the matching heading in the linked file. Start with its listed paths,
   their tests and the matching chapter in [the specification](docs/README.md).
   Paths are relative to the repository root. Create missing outputs.
3. State the expected observation in one sentence. Add a failing test first.
   For setup or research, record the initial state and produce the listed evidence.
4. Implement one behavior. Stay inside the listed paths plus adjacent tests,
   the named fixture and the queue. If another change is needed, write a small
   prerequisite card and leave the original open. Never weaken an assertion.
5. Run the card check and the common checks in its file. Use a fresh temporary
   directory for every build. Run large suites sequentially. Report skipped checks.
6. Mark only the completed row with [x] after checks pass. Keep evidence in tests
   or the named report. Leave a short handoff using the format below.

```text
Task and status
Changed paths
Example and actual result
Checks run and outcomes
Open issue or next ready ID
```

## If a test fails

Reduce it to one observable difference. Classify it as parsing, evaluation
order, representation, runtime, binding or build. Check the same operation
through a direct reference and an alias. Fix the owning layer. Never special-case
an application path, test name or literal output. Preserve the original failure
as a regression case. Keep unrelated refactors separate.

A missing tool or unavailable private fixture is a blocker for the affected check.
Record the command and error. Never claim an unrun check passed.

## Regression checks

Run `python3 scripts/check_plan.py` and `python3 scripts/catalog.py` on every change. Run
`python3 scripts/oracle.py` for corpus or behavior changes. After T01 also
run `go test ./...`. Check that focused tests actually ran. Use the [core suite](spec/README.md) as the contract for observable behavior. Never auto-update expected output after a failure.
Use offline mocks for host operations. Keep Node replay, native baseline and
optimized outcomes separate. Read only the relevant catalog rows and cases.
A blocked independent task may be skipped with a recorded reason.

For numbered chapter changes, run `python3 scripts/check_examples.py` after reviewing the executable examples.
