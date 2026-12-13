// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-pogo/errors/stacktrace"
	"golang.org/x/xerrors"
)

// A Formatter formats error messages and prints them to a [Printer].
// It is an alias of [xerrors.Formatter].
type Formatter = xerrors.Formatter

// A Printer prints a formatted error. It is an alias of [xerrors.Printer].
type Printer = xerrors.Printer

// FormatError calls the [FormatError] method of err with a [Printer] configured
// according to state and verb, and writes the result to state. It will wrap
// err if it is not a [Formatter], so it is capable of basic error formatting
// using [asFormatter].
func FormatError(err error, state fmt.State, verb rune) {
	if err == nil {
		return
	}

	xerrors.FormatError(asFormatter(err), state, verb)
}

func asFormatter(err error) Formatter {
	if err == nil {
		return nil
	}

	//goland:noinspection GoTypeAssertionOnErrors
	switch v := err.(type) {
	case Formatter:
		return v
	case MultiWrapper:
		return &multiError{MultiWrapper: v}
	default:
		return &commonError{adapter: &withError{err}}
	}
}

// PrintError prints the error with the provided [Printer] and formats and
// prints the error's stack frames.
func PrintError(p Printer, err error) {
	if err == nil {
		return
	}

	msg := err.Error()
	if u := Unwrap(err); u != nil {
		var found bool
		msg, found = strings.CutSuffix(msg, u.Error())
		if found {
			msg, _ = strings.CutSuffix(msg, ": ")
		}
	}

	p.Print(msg)
	if p.Detail() {
		printStack(p, stacktrace.Get(err))
	}
}

func printStack(p Printer, stack *stacktrace.StackTrace) {
	if stack == nil {
		return
	}

	if testing.Testing() {
		p.Printf("%-+v", stack)
	} else {
		p.Printf("%+v", stack)
	}
}

type msgerErr interface {
	error
	msg() Msg
}

func msgOnly(err error) string {
	msg := err.Error()
	if u := Unwrap(err); u != nil {
		var found bool
		msg, found = strings.CutSuffix(msg, u.Error())
		if found {
			msg, _ = strings.CutSuffix(msg, ": ")
		}
	}
	return msg
}
