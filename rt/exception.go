package rt

import (
	"fmt"
	"os"
)

type jsException struct {
	name, message, text string
}

func (e jsException) Name() Value    { return String(e.name) }
func (e jsException) Message() Value { return String(e.message) }
func (e jsException) Rethrow()       { panic(e) }

// CaptureError executes a synchronous protected block, catching only
// the typed JavaScript exception. A Go panic continues unchanged.
// The generated handler runs after this function returns.
func CaptureError(body func()) (caught jsException, ok bool) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		e, js := r.(jsException)
		if !js {
			panic(r)
		}
		caught, ok = e, true
	}()
	body()
	return
}

// Raise carries the semantic name and message, not a fabricated JS
// stack. An undefined Error constructor argument means no message.
func Raise(name string, message Value) { RaiseWithStack(name, message, "") }

// ErrorStack returns the captured user-source frames. It does not invent native
// Go frames or Node engine frames for a standalone program.
func ErrorStack(name, message, frames Value) Value {
	head := name.text
	if message.kind != UndefinedKind {
		if text := message.primitiveString(); text != "" {
			head = concat(head, ": "+text)
		}
	}
	return String(concat(head, frames.text))
}

func RaiseWithStack(name string, message Value, frames string) {
	msg := ""
	if message.kind != UndefinedKind {
		msg = message.primitiveString()
	}
	panic(jsException{name: name, message: msg, text: displayText(ErrorStack(String(name), String(msg), String(frames)).text)})
}

// ExitOnUncaught is deferred by the generated command. Programmer
// errors in the Go runtime remain Go panics, not JavaScript exceptions.
func ExitOnUncaught() {
	r := recover()
	if r == nil {
		return
	}
	e, ok := r.(jsException)
	if !ok {
		panic(r)
	}
	fmt.Fprintln(os.Stderr, e.text)
	os.Exit(1)
}
