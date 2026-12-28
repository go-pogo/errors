// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"fmt"
	"strings"

	"github.com/go-pogo/errors/internal"
	"github.com/go-pogo/errors/stacktrace"
	"golang.org/x/xerrors"
)

const ErrMultipleErrors Msg = "multiple errors occurred"

// MultiWrapper provides context around multiple other errors. These can be
// retrieved using [UnwrapMulti].
type MultiWrapper interface {
	error
	// Unwrap returns the next errors in the branching error chain.
	// If there are no next errors, Unwrap returns nil.
	Unwrap() []error
}

// UnwrapMulti is the [Unwrap] version for errors which implement
// [MultiWrapper]. It returns the result of calling the Unwrap method on err,
// if errs type contains an Unwrap method in the form of "Unwrap() []error".
// Otherwise, UnwrapMulti returns nil.
func UnwrapMulti(err error) []error {
	//goland:noinspection GoTypeAssertionOnErrors
	if m, ok := err.(MultiWrapper); ok {
		return m.Unwrap()
	}
	return nil
}

// Clean returns a slice of errors without nil values in between them. It
// returns the slice with the length of the amount of non-nil errors but keeps
// its original capacity.
func Clean(errors []error) []error {
	n := 0
	for i, err := range errors {
		if err == nil {
			continue
		}
		if i != n {
			errors[i] = nil
			errors[n] = err
		}
		n++
	}
	return errors[:n]
}

// Join returns a [MultiWrapper] when more than one non-nil errors are provided.
// It returns a single error when only one error is passed, and nil if no
// non-nil errors are provided.
func Join(errs ...error) error {
	if len(errs) == 0 {
		return nil
	}

	errs = Clean(errs)
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	}

	return newMultiError(ErrMultipleErrors, errs, 2)
}

// Append creates a [MultiWrapper] from two non-nil errors. If left is already a
// multi error created via this package, the other error is appended to it.
// If either of the errors is nil, the other error is returned.
func Append(left, right error) error {
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if m, ok := left.(*MultiError); ok {
		m.append(right)
		return m
	}

	return newMultiError(ErrMultipleErrors, []error{left, right}, 2)
}

const (
	panicAppendIntoNilPtr = "errors.AppendInto: dest must not be a nil pointer"
	panicAppendFuncNilPtr = "errors.AppendFunc: dest must not be a nil pointer"
	panicAppendFuncNilFn  = "errors.AppendFunc: fn must not be nil"
)

// AppendInto appends multiple non-nil errors to a single multi error dest.
// When the value of dest is nil and errs only contains a single error, its
// value is set to the value of dest.
//
// Important: when using [AppendInto] with defer, the pointer to the dest error
// must be a named return variable. For additional details see
// https://golang.org/ref/spec#Defer_statements.
func AppendInto(dest *error, errs ...error) (errored bool) {
	if dest == nil {
		panic(panicAppendIntoNilPtr)
	}

	var multi *MultiError
	for _, err := range errs {
		if err == nil {
			continue
		}
		if multi != nil {
			multi.append(err)
			continue
		}

		//goland:noinspection GoTypeAssertionOnErrors
		if *dest == nil {
			*dest = err
		} else if m, ok := (*dest).(*MultiError); ok {
			multi = m
			multi.append(err)
		} else {
			multi = newMultiError(ErrMultipleErrors, []error{*dest, err}, 2)
			*dest = multi
		}
	}
	return multi != nil
}

// AppendFunc appends the non-nil error result of fn to dest using
// [AppendInto].
func AppendFunc(dest *error, fn func() error) {
	if dest == nil {
		panic(panicAppendFuncNilPtr)
	}
	if fn == nil {
		panic(panicAppendFuncNilFn)
	}
	AppendInto(dest, fn())
}

var (
	_ MultiWrapper   = (*MultiError)(nil)
	_ StackTracer    = (*MultiError)(nil)
	_ Formatter      = (*MultiError)(nil)
	_ fmt.Formatter  = (*MultiError)(nil)
	_ fmt.GoStringer = (*MultiError)(nil)

	_ MultiWrapper   = (*multiError)(nil)
	_ StackTracer    = (*multiError)(nil)
	_ Formatter      = (*multiError)(nil)
	_ fmt.Formatter  = (*multiError)(nil)
	_ fmt.GoStringer = (*multiError)(nil)
)

// MultiError is an error which unwraps into multiple underlying errors.
type MultiError struct {
	Msg
	errs  []error
	stack *stacktrace.StackTrace
}

func NewMultiError(msg Msg, errs []error) *MultiError {
	return newMultiError(msg, errs, 1)
}

func newMultiError(msg Msg, errs []error, skip uint) *MultiError {
	me := &MultiError{
		Msg:  msg,
		errs: errs,
	}
	if stacktrace.Enabled() {
		me.stack = stacktrace.Callers(skip + 1)
		skipFrames(me.stack.Len(), errs...)
	}
	return me
}

func (m *MultiError) Append(err error) {
	if err != nil {
		m.append(err)
	}
}

func (m *MultiError) append(err error) {
	if skip := m.stack.Len(); skip > 0 {
		stacktrace.Get(err).Skip(skip)
	}
	m.errs = append(m.errs, err)
}

func (m *MultiError) WithMessage(msg Msg) { m.Msg = msg }

func (m *MultiError) msg() Msg {
	if m.Msg == "" {
		return ErrMultipleErrors
	}
	return m.Msg
}

func (m *MultiError) Unwrap() []error { return m.errs }

func (m *MultiError) Error() string {
	if len(m.errs) == 1 {
		//goland:noinspection GoDirectComparisonOfErrors
		if m.Msg == "" || m.Msg == ErrMultipleErrors {
			return m.errs[0].Error()
		}

		var b strings.Builder
		_, _ = b.WriteString(m.msg().String())
		_, _ = b.WriteString(": ")
		_, _ = b.WriteString(m.errs[0].Error())
		return b.String()
	}

	return fmt.Sprintf("%v", m)
}

type multiError struct {
	MultiWrapper
	stack *stacktrace.StackTrace
}

func (m *multiError) Is(target error) bool { return errIs(m.MultiWrapper, target) }

func (m *multiError) As(target any) bool { return errAs(m.MultiWrapper, target) }

func (m *MultiError) StackTrace() *stacktrace.StackTrace { return m.stack }

func (m *multiError) StackTrace() *stacktrace.StackTrace { return m.stack }

// Format uses [xerrors.FormatError] to call the [FormatError] method of the
// error with a [Printer] configured according to f and verb, and writes the
// result to f.
func (m *MultiError) Format(s fmt.State, verb rune) {
	xerrors.FormatError(m, s, verb)
}

func (m *multiError) Format(s fmt.State, verb rune) {
	xerrors.FormatError(m, s, verb)
}

// FormatError prints a summary of the encountered errors to p.
func (m *MultiError) FormatError(p Printer) error {
	printMultiError(p, m.msg().String(), m.stack, m.errs)
	return nil
}

func (m *multiError) FormatError(p Printer) error {
	printMultiError(p, m.Error(), m.stack, m.Unwrap())
	return nil
}

func (m *MultiError) GoString() string {
	var b strings.Builder
	_, _ = b.WriteString("errors.MultiError{")

	var needsCloseBrace bool
	//goland:noinspection GoDirectComparisonOfErrors
	if m.Msg != "" && m.Msg != ErrMultipleErrors {
		_, _ = fmt.Fprintf(&b, "Msg: %#v, errs: {", m.Msg)
		needsCloseBrace = true
	}

	l := len(m.errs) - 1
	for i, err := range m.errs {
		_, _ = fmt.Fprintf(&b, "%#v", err)
		if i < l {
			_, _ = b.WriteString(", ")
		}
	}
	if needsCloseBrace {
		_, _ = b.WriteString("}")
	}

	_, _ = b.WriteString("}")
	return b.String()
}

// GoString prints the error in basic Go syntax.
func (m *multiError) GoString() string {
	return fmt.Sprintf("errors.multiError(%#v)", m.MultiWrapper)
}

type flaggerPrinter interface {
	Printer
	Flag(c int) bool
}

func printMultiError(p Printer, msg string, stack *stacktrace.StackTrace, errs []error) {
	const (
		fmtPlain   = "\n[%d/%d] %v"
		fmtDetails = "\n[%d/%d] %+v"
	)

	format := fmtPlain

	p.Print(msg, ":")
	if !internal.NoTraceEnabled() && (p.(fmt.State).Flag('+') || p.(flaggerPrinter).Flag('+')) {
		format = fmtDetails

		p.Print("\n")
		printStack(p, stack)
		p.Print("\n")
	}

	size := len(errs)
	for i, err := range errs {
		p.Printf(format, i+1, size, err)
	}
}
