package rt

import (
	"fmt"
	"os"
)

type jsException struct {
	name, message string
}

// Raise carries the semantic name and message, not a fabricated JS
// stack. An undefined Error constructor argument means no message.
func Raise(name string, message Value) {
	text := ""
	if message.kind != UndefinedKind {
		text = displayText(message.primitiveString())
	}
	panic(jsException{name: name, message: text})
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
	if e.message == "" {
		fmt.Fprintln(os.Stderr, e.name)
	} else {
		fmt.Fprintf(os.Stderr, "%s: %s\n", e.name, e.message)
	}
	os.Exit(1)
}
