package rt

import "testing"

func TestCaptureErrorTypedBoundary(t *testing.T) {
	if _, ok := CaptureError(func() {}); ok {
		t.Fatal("normal completion reached handler")
	}
	e, ok := CaptureError(func() { Raise("RangeError", Null) })
	if !ok || e.Name().Text() != "RangeError" || e.Message().Text() != "null" {
		t.Fatal(e, ok)
	}
	again, ok := CaptureError(e.Rethrow)
	if !ok || again != e {
		t.Fatal("rethrow changed exception", again, ok)
	}
	_, ok = CaptureError(func() {
		_, raised := CaptureError(func() { Raise("Error", String("old")) })
		if !raised {
			t.Fatal("inner throw did not reach inner handler")
		}
		Raise("TypeError", String("replacement"))
	})
	if !ok {
		t.Fatal("handler throw did not leave inner boundary")
	}
}

func TestCaptureErrorDoesNotCatchGoPanic(t *testing.T) {
	sentinel := new(int)
	defer func() {
		if got := recover(); got != sentinel {
			t.Fatalf("Go panic changed or lost: %v", got)
		}
	}()
	CaptureError(func() { panic(sentinel) })
	t.Fatal("Go panic was swallowed")
}
