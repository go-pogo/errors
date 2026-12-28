// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"fmt"
	"strings"

	"golang.org/x/xerrors"
)

// A Wrapper provides context around another error. This error can be retrieved
// using [Unwrap].
type Wrapper interface {
	error
	xerrors.Wrapper
}

// Wrap creates a new error with additional context by wrapping the causing
// error cause with the provided [Msg] msg. The returned error also implements
// the [StackTracer], [Wrapper] and [Formatter] interfaces.
//
//	err = errors.Wrap(cause, ErrMyErrorMessage)
//	err = errors.Wrap(cause, "my error message")
//	err = errors.Wrap(cause, errors.Msg("my error message"))
//
// Wrap records a stack trace at the point it was called. Each call returns a
// distinct error value even if cause and msg are identical.
// Wrap will return nil when cause is nil.
func Wrap(cause error, msg Msg) error {
	if cause == nil {
		return nil
	}

	if msg == "" {
		panic("errors.Wrap: Msg should not be empty")
	}

	return newCommonError(1, true, &withCause{
		Msg:   msg,
		cause: cause,
	})
}

// Opaque is an alias of [xerrors.Opaque]. It returns an error with the same
// error formatting as err but that does not match err and cannot be unwrapped.
func Opaque(err error) error { return xerrors.Opaque(err) }

type withCause struct {
	Msg
	cause error
}

func (wc *withCause) Unwrap() error { return wc.cause }

func (wc *withCause) Is(target error) bool {
	if wc.Msg.Is(target) {
		return true
	}

	if a, ok := asAdapter[*withCause](target); ok {
		return wc.Msg.Is(a.Msg) && Is(wc.cause, a.cause)
	}
	return false
}

func (wc *withCause) Error() string {
	var b strings.Builder
	_, _ = b.WriteString(wc.Msg.String())
	_, _ = b.WriteString(": ")
	_, _ = b.WriteString(wc.cause.Error())
	return b.String()
}

// GoString prints the error in basic Go syntax.
func (wc *withCause) GoString() string {
	return fmt.Sprintf(
		"errors.withCause{Msg: %#v, cause: %#v}",
		wc.Msg,
		wc.cause,
	)
}
