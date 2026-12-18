package repr

import "testing"

func TestDecision(t *testing.T) {
	for _, tc := range []struct {
		facts Facts
		want  Storage
	}{{Facts{}, Native}, {Facts{Metadata: true}, Hybrid}, {Facts{Unknown: true}, Dynamic}} {
		d := Choose(tc.facts, Capabilities{Native: true, Hybrid: true})
		if d.Storage != tc.want || d.Reason == "" {
			t.Fatal(d)
		}
		if Choose(tc.facts, nil).Storage != Dynamic {
			t.Fatal("disabled choice")
		}
	}
}
func TestMatrix(t *testing.T) {
	if !Baseline.Complete() {
		t.Fatal(Baseline)
	}
	m := Baseline
	m.Read = ""
	if m.Complete() {
		t.Fatal("missing read")
	}
}
