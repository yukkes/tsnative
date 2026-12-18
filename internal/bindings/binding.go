package bindings

import "fmt"

// KeyAdapter receives own enumerable keys in JavaScript enumeration order.
type KeyAdapter func([]string) string
type Registry map[string]map[string]KeyAdapter

func (r Registry) Resolve(pkg, member string) (KeyAdapter, error) {
	f := r[pkg][member]
	if f == nil {
		return nil, fmt.Errorf("no adapter for %q export %q", pkg, member)
	}
	return f, nil
}
