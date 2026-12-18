# Development tools

Use Linux amd64 with Go 1.27.5, Node 24.22.3 and Python 3. Install the
official Go and Node distributions on PATH. Check with `go version` and
`node --version`. From a fresh checkout run the following commands.

```sh
go mod download
python3 scripts/check_plan.py
python3 scripts/catalog.py
python3 scripts/oracle.py
go test -count=1 -v ./...
go build -o ./tsnative ./cmd/tsnative
```

The nested module in internal/front/shim accesses the internal parser at
microsoft/typescript-go revision 89d5d5b2849a0db0957065889ca58536fa6d2e4a.
The root module replaces only the shim with its in-tree path. No sibling
checkout is required. Go downloads dependencies on first use. The CLI
needs Go on PATH to build programs. For object programs, keep the original
checkout in place and build the compiler without -trimpath. The generated
module uses a local replacement for rt during development. The resulting executable runs alone.
