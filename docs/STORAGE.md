# Object storage decision

Go 1.27.5 on Linux amd64, Intel Xeon Platinum 8573C, two logical CPUs.
Run `go test ./internal/prototype/... -bench . -benchmem -count=5`.
Both pointer implementations passed TestIdentity, including null and the
subsequent string write. Both used 0 B/op and 0 allocs/op after setup.

| Storage | Five runs, ns per loop with two write/read pairs |
| --- | --- |
| Record | 47.02, 56.04, 47.88, 50.11, 49.92 |
| Shared slots | 57.39, 66.27, 68.83, 61.39, 68.51 |

Use shared slots for general objects. The faster record hardcodes a key and
needs a fallback for each incompatible write. Indexed slots can grow and
track deletion without duplicating the value or changing object identity.
Revisit records when analysis proves a closed shape and compatible writes.
This microbenchmark excludes object creation and general key workloads.
