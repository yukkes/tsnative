package repr

type Storage uint8

const (
	Dynamic Storage = iota
	Native
	Hybrid
)

type Facts struct{ Unknown, Metadata, IncompatibleWrite, UnknownKey bool }
type Decision struct {
	Storage Storage
	Reason  string
}
type Capabilities map[Storage]bool

func Choose(f Facts, c Capabilities) Decision {
	switch {
	case f.Unknown || f.UnknownKey || f.IncompatibleWrite:
		return Decision{Dynamic, "unbounded effects or writes"}
	case f.Metadata && c[Hybrid]:
		return Decision{Hybrid, "presence or order observed"}
	case !f.Metadata && c[Native]:
		return Decision{Native, "closed shape and compatible writes"}
	default:
		return Decision{Dynamic, "specialization unavailable"}
	}
}

type Matrix struct{ Box, Unbox, Read, Write, Call, Identity, Enumeration, Delete, Prototype string }

func (m Matrix) Complete() bool {
	for _, cell := range []string{m.Box, m.Unbox, m.Read, m.Write, m.Call, m.Identity, m.Enumeration, m.Delete, m.Prototype} {
		if cell == "" {
			return false
		}
	}
	return true
}

var Baseline = Matrix{
	Box: "N/A: always a runtime pointer", Unbox: "N/A: always a runtime pointer",
	Read: "rt.TestObject", Write: "rt.TestObject", Identity: "rt.TestObject", Delete: "rt.TestObject",
	Call: "N/A: non-callable objects", Enumeration: "N/A: enumeration rejected by front", Prototype: "N/A: only own fields are accepted",
}

var ClosedStrings = Matrix{
	Box: "N/A: no escaping values", Unbox: "N/A: no dynamic inputs",
	Read: "spec.TestDifferential", Write: "spec.TestDifferential", Identity: "spec.TestDifferential",
	Enumeration: "N/A: no observations", Call: "N/A: plain object", Delete: "N/A: fixed fields", Prototype: "N/A: initialized own properties only",
}
