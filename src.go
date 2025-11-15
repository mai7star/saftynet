package safetynet

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/go-stack/stack"
)

type PanicError struct {
	v         any
	Callstack stack.CallStack
}

func NewPanicError(v any) PanicError {
	return PanicError{
		v:         v,
		Callstack: callstack(),
	}
}

func (e PanicError) Error() string {
	switch v := e.v.(type) {
	case error:
		return fmt.Errorf("panic: %w", v).Error()
	default: // with fmt.Stringer
		return fmt.Sprintf("panic: %+v", v)
	}
}

func (e PanicError) Unwrap() error {
	switch v := e.v.(type) {
	case error:
		return v
	default:
		return fmt.Errorf("%+v", v)
	}
}

func (e PanicError) String() string {
	return fmt.Sprintf("%v", e)
}

func (e PanicError) Format(s fmt.State, verb rune) {
	if verb == 'v' {
		io.WriteString(s, "traces:\n")

		for _, call := range e.Callstack {
			io.WriteString(s, fmt.Sprintf("\t%+n()\n\t\t%+v\n", call, call))
		}
	}
}

func (e PanicError) MarshalJSON() ([]byte, error) {
	type entry struct {
		File string `json:"file"`
		Line int    `json:"line"`
		Func string `json:"func"`
	}

	entries := make([]entry, 0, len(e.Callstack))
	for _, call := range e.Callstack {
		entries = append(entries, entry{
			File: fmt.Sprintf("%+s()", call),
			Line: call.Frame().Line,
			Func: fmt.Sprintf("%+n", call),
		})
	}

	return json.Marshal(entries)
}

func Rescue(err *error) {
	if v := recover(); v != nil {
		*err = NewPanicError(v)
	}
}

func callstack() stack.CallStack {
	trace := stack.Trace()

	var found bool
	for _, c := range trace {
		if found {
			return trace.TrimBelow(c)
		}
		if c.Frame().Function == "runtime.gopanic" {
			found = true
		}
	}

	return trace
}
