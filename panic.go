// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"fmt"
	"log/slog"
	"strings"
)

const ErrPanic Msg = "panic"

// PanicOnErr panics when err is not nil.
func PanicOnErr(err error) {
	if err != nil {
		panic(err)
	}
}

// WrapPanic wraps a panicking sequence with the given prefix.
// It then panics again.
func WrapPanic(prefix string) {
	r := recover()
	if r == nil {
		return
	}

	var b strings.Builder
	b.Grow((len(prefix) + 2) * 2)

	_, _ = b.WriteString(prefix)
	_, _ = b.WriteString(": ")
	_, _ = fmt.Fprintf(&b, "%s", r)
	panic(b.String())
}

// Must panics when any of the given args is a non-nil error.
// Its message is the error message of the first encountered error.
func Must(args ...any) {
	for _, arg := range args {
		if err, ok := arg.(error); ok && err != nil {
			panic(fmt.Sprintf("errors.Must: %+v", err))
		}
	}
}

// CatchPanic recovers from a panic and wraps it in an error. It then calls
// [AppendInto] with the provided dest *error and wrapped panic.
// Use [CatchPanic] directly with defer. It is not possible to use [CatchPanic]
// inside a deferred function, like:
//
//	defer func(){ CatchPanic(&err }()
func CatchPanic(dest *error) {
	if r := recover(); r != nil {
		AppendInto(dest, WithStack(&PanicError{
			Msg:   ErrPanic,
			Value: r,
		}))
	}
}

var (
	_ adapter        = (*PanicError)(nil)
	_ msgerErr       = (*PanicError)(nil)
	_ Wrapper        = (*PanicError)(nil)
	_ slog.LogValuer = (*PanicError)(nil)
)

type PanicError struct {
	Msg
	Value any
}

func (pe *PanicError) msg() Msg {
	if pe.Msg == "" {
		return ErrPanic
	}
	return pe.Msg
}

func (pe *PanicError) Unwrap() error {
	if e, ok := pe.Value.(error); ok {
		return e
	}
	return nil
}

func (pe *PanicError) Is(target error) bool {
	if pe.msg().Is(target) {
		return true
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if t, ok := target.(*PanicError); ok {
		if !pe.msg().Is(t.msg()) {
			return false
		}
		if cause := pe.Unwrap(); cause != nil {
			return errIs(cause, t.Unwrap())
		}
		return pe.Value == t.Value
	}
	return false
}

func (pe *PanicError) As(target any) bool {
	//goland:noinspection GoTypeAssertionOnErrors
	if t, ok := target.(**PanicError); ok {
		*t = pe
		return true
	}
	return false
}

func (pe *PanicError) LogValue() slog.Value {
	attrs := make([]slog.Attr, 0, 2)
	attrs = append(attrs, slog.String("msg", pe.msg().String()))

	if cause := pe.Unwrap(); cause != nil {
		attrs = append(attrs, slog.String("cause", cause.Error()))
	} else {
		attrs = append(attrs, slog.Any("value", pe.Value))
	}
	return slog.GroupValue(attrs...)
}

func (pe *PanicError) Error() string {
	if pe.Value == nil {
		return pe.msg().String()
	}

	var b strings.Builder
	_, _ = b.WriteString(pe.msg().String())
	_, _ = b.WriteString(": ")

	switch v := pe.Value.(type) {
	case string:
		_, _ = b.WriteString(v)
	case error:
		_, _ = b.WriteString(v.Error())
	default:
		_, _ = fmt.Fprintf(&b, "%v", pe.Value)
	}
	return b.String()
}

// GoString prints the error in basic Go syntax.
func (pe *PanicError) GoString() string {
	var b strings.Builder
	_, _ = b.WriteString("errors.PanicError{")

	//goland:noinspection GoDirectComparisonOfErrors
	if pe.Msg != "" && pe.Msg != ErrPanic {
		_, _ = b.WriteString("Msg: ")
		_, _ = b.WriteString(pe.msg().GoString())
		_, _ = b.WriteString(", ")
	}

	_, _ = b.WriteString("Value: ")
	switch v := pe.Value.(type) {
	case string:
		_, _ = b.WriteString(`"`)
		_, _ = b.WriteString(v)
		_, _ = b.WriteString(`"}`)
	default:
		_, _ = fmt.Fprintf(&b, "%#v}", pe.Value)
	}

	return b.String()
}
