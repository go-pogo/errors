// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/go-pogo/errors/stacktrace"
	"golang.org/x/xerrors"
)

var (
	_ adapter  = (*Msg)(nil)
	_ msgerErr = (*Msg)(nil)
)

// Msg is a string alias which can also be used as a basic error. This is
// particularly useful for defining constants of known errors in your library
// or application.
//
//	const ErrMyErrorMessage = errors.Msg("my error message")
//	const ErrJustAnother    = errors.Msg("just another error")
//
// A new error can be constructed from any Msg with [New] and is considered to
// be equal when comparing with [Is].
//
//	err := errors.New(ErrMyErrorMessage)
//	errors.Is(err, ErrMyErrorMessage) // true
type Msg string

func (m Msg) msg() Msg { return m }

// String returns the error message as a string.
func (m Msg) String() string { return string(m) }

func (m Msg) Is(target error) bool {
	//goland:noinspection GoTypeAssertionOnErrors
	switch t := target.(type) {
	case Msg:
		return m == t
	case *Msg:
		return m == *t
	default:
		return false
	}
}

func (m Msg) As(target any) bool {
	//goland:noinspection GoTypeAssertionOnErrors
	if t, ok := target.(*Msg); ok {
		*t = m
		return true
	}
	return false
}

// Error returns the error message as a string.
func (m Msg) Error() string { return string(m) }

// GoString prints the error in basic Go syntax.
func (m Msg) GoString() string {
	return joinStr(`errors.Msg("`, string(m), `")`)
}

// New creates a new error which implements the [StackTracer] and [Formatter]
// interfaces and accepts an argument [Msg] msg:
//
//	err := errors.New(ErrMyErrorMessage)
//	err := errors.New("my error message")
//	err := errors.New(errors.Msg("my error message"))
//
// New records a stack trace at the point it was called. Each call returns a
// distinct error value even if msg is identical. It will return nil if msg is
// empty. Use [WithStack] to wrap an existing error with a [StackTracer] and
// [Formatter]. It will panic when an empty [Msg] is provided.
func New(msg Msg) error { return newCommonError(1, false, msg) }

type isserErr interface {
	error
	Is(target error) bool
}

type asserErr interface {
	error
	As(target any) bool
}

type adapter interface {
	error
	isserErr
	asserErr
	fmt.GoStringer
}

var (
	_ Wrapper        = (*commonError)(nil)
	_ StackTracer    = (*commonError)(nil)
	_ Formatter      = (*commonError)(nil)
	_ fmt.Formatter  = (*commonError)(nil)
	_ fmt.GoStringer = (*commonError)(nil)
)

type commonError struct {
	adapter
	stack *stacktrace.StackTrace
}

func newCommonError(skip uint, inChain bool, a adapter) *commonError {
	ce := &commonError{
		adapter: a,
	}
	if stacktrace.Enabled() {
		ce.stack = stacktrace.Callers(skip + 2)
		if inChain {
			skipFrames(ce.stack.Len(), ce.Unwrap())
		}
	}
	return ce
}

func asAdapter[T adapter](err error) (T, bool) {
	//goland:noinspection GoTypeAssertionOnErrors
	if ce, ok := err.(*commonError); ok {
		if a, ok := ce.adapter.(T); ok {
			return a, true
		}
	}
	return *new(T), false
}

func (ce *commonError) Unwrap() error { return Unwrap(ce.adapter) }

func (ce *commonError) StackTrace() *stacktrace.StackTrace { return ce.stack }

func (ce *commonError) Format(f fmt.State, verb rune) {
	switch verb {
	case 's':
		//goland:noinspection GoTypeAssertionOnErrors
		if m, ok := ce.adapter.(msgerErr); ok {
			_, _ = io.WriteString(f, m.msg().String())
			return
		}
		_, _ = io.WriteString(f, msgOnly(ce.adapter))

	default:
		xerrors.FormatError(ce, f, verb)
	}
}

func (ce *commonError) FormatError(p Printer) error {
	//goland:noinspection GoTypeAssertionOnErrors
	switch a := ce.adapter.(type) {
	case msgerErr:
		p.Print(a.msg().String())
		if p.Detail() {
			printStack(p, ce.stack)
		}

	default:
		PrintError(p, ce)
	}

	return WithFormatter(ce.Unwrap())
}

func (ce *commonError) GoString() string {
	return joinStr(`errors.commonError(`, ce.adapter.GoString(), `)`)
}

// withError forwards calls to Unwrap, Is, As to the underlying error making it
// compatible with the adapter interface.
type withError struct{ error }

func (we *withError) Unwrap() error { return Unwrap(we.error) }

func (we *withError) Is(target error) bool { return errIs(we.error, target) }

// errIs is a shallow variant of errors.Is.
func errIs(err, target error) bool {
	//goland:noinspection GoDirectComparisonOfErrors
	if target != nil && reflect.TypeOf(target).Comparable() && err == target {
		return true
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if x, ok := err.(isserErr); ok && x.Is(target) {
		return true
	}
	return false
}

func (we *withError) As(target any) bool { return errAs(we.error, target) }

// errAs is a shallow variant of errors.As.
func errAs(err error, target any) bool {
	if t := reflect.TypeOf(target); t.Kind() == reflect.Pointer {
		if reflect.TypeOf(err).AssignableTo(t.Elem()) {
			reflect.ValueOf(target).Elem().Set(reflect.ValueOf(err))
			return true
		}
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if x, ok := err.(asserErr); ok {
		return x.As(target)
	}
	return false
}

func (we *withError) GoString() string {
	return joinErrGoString(`errors.withError("`, we.error, `")`)
}

func joinStr(s1, s2, s3 string) string {
	var b strings.Builder
	b.Grow(len(s1) + len(s2) + len(s3))

	_, _ = b.WriteString(s1)
	_, _ = b.WriteString(s2)
	_, _ = b.WriteString(s3)
	return b.String()
}

func joinErrGoString(s1 string, err error, s3 string) string {
	var b strings.Builder
	b.Grow(len(s1) + len(s3))

	_, _ = b.WriteString(s1)
	writeErrGoString(&b, err)
	_, _ = b.WriteString(s3)
	return b.String()
}

func writeErrGoString(w io.StringWriter, err error) {
	if err == nil {
		_, _ = w.WriteString("<nil>")
		return
	}
	if x, ok := err.(fmt.GoStringer); ok {
		_, _ = w.WriteString(x.GoString())
		return
	}

	_, _ = w.WriteString(`"`)
	_, _ = w.WriteString(err.Error())
	_, _ = w.WriteString(`"`)
}
