// Copyright (c) 2023, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
)

const ErrFatal Msg = "fatal"

// ExitCoder interfaces provide access to an exit code.
type ExitCoder interface {
	error
	ExitCode() int
}

// FatalOnErr prints the error to [os.Stderr] and exits the program with an
// exit code that is not 0. When errs error chain contains an [ExitCoder],
// its exit code is used, otherwise it defaults to 1.
func FatalOnErr(err error) {
	if err == nil {
		return
	}

	slog.Default().Error(
		ErrFatal.String(),
		slog.Any("error", err),
	)

	//_, _ = fmt.Fprintf(os.Stderr, "\n%s: %+v\n", ErrFatal, err)
	os.Exit(GetExitCodeOr(err, 1))
}

// GetExitCode returns the exit status code from the first found [ExitCoder] in
// errs error chain. It defaults to 0 when none is found.
func GetExitCode(err error) int {
	code, _ := getExitCode(err)
	return code
}

// GetExitCodeOr returns the exit status code from the first found [ExitCoder]
// in errs error chain. It returns the provided value or when none is found.
func GetExitCodeOr(err error, or int) int {
	if code, ok := getExitCode(err); ok {
		return code
	}
	return or
}

func getExitCode(err error) (int, bool) {
	if err == nil {
		return 0, false
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if e, ok := err.(ExitCoder); ok {
		return e.ExitCode(), true
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if w, ok := err.(Wrapper); ok {
		return getExitCode(w.Unwrap())
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if m, ok := err.(MultiWrapper); ok {
		for _, e := range m.Unwrap() {
			if code, ok := getExitCode(e); ok {
				return code, ok
			}
		}
	}

	return 0, false
}

var (
	_ adapter        = (*FatalError)(nil)
	_ msgerErr       = (*FatalError)(nil)
	_ ExitCoder      = (*FatalError)(nil)
	_ Wrapper        = (*FatalError)(nil)
	_ slog.LogValuer = (*FatalError)(nil)
)

// FatalError implements the [ExitCoder] interface and includes a causing error
// [FatalError.Cause] and an exit status code [FatalError.Code].
type FatalError struct {
	Msg
	// Cause is the error that caused the [FatalError].
	Cause error
	// Code is an exit status code and is returned via [FatalError.ExitCode].
	Code int
}

func (fe *FatalError) msg() Msg {
	if fe.Msg == "" {
		return ErrFatal
	}
	return fe.Msg
}

func (fe *FatalError) ExitCode() int { return fe.Code }

func (fe *FatalError) Unwrap() error { return fe.Cause }

func (fe *FatalError) Is(target error) bool {
	if fe.msg().Is(target) {
		return true
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if t, ok := target.(*FatalError); ok {
		if (fe.Cause == nil && t.Cause != nil) ||
			fe.Code != t.Code ||
			!fe.msg().Is(t.msg()) {
			return false
		}

		return fe.Cause == nil || errIs(fe.Cause, t.Cause)
	}
	return false
}

func (fe *FatalError) As(target any) bool {
	//goland:noinspection GoTypeAssertionOnErrors
	if t, ok := target.(**FatalError); ok {
		*t = fe
		return true
	}
	return false
}

func (fe *FatalError) LogValue() slog.Value {
	attrs := make([]slog.Attr, 0, 3)
	attrs = append(attrs, slog.String("msg", fe.msg().String()))

	if fe.Cause != nil {
		attrs = append(attrs, slog.String("cause", fe.Cause.Error()))
	}
	if fe.Code != 0 {
		attrs = append(attrs, slog.Int("code", fe.Code))
	}
	return slog.GroupValue(attrs...)
}

func (fe *FatalError) Error() string {
	if fe.Cause == nil && fe.Code == 0 {
		return fe.msg().Error()
	}

	var b strings.Builder
	_, _ = b.WriteString(fe.msg().String())

	if fe.Code != 0 {
		_, _ = b.WriteString("(")
		_, _ = b.WriteString(strconv.Itoa(fe.Code))
		_, _ = b.WriteString(")")
	}
	if fe.Cause != nil {
		_, _ = b.WriteString(": ")
		_, _ = b.WriteString(fe.Cause.Error())
	}
	return b.String()
}

func (fe *FatalError) GoString() string {
	var b strings.Builder
	_, _ = b.WriteString("errors.FatalError{")

	//goland:noinspection GoDirectComparisonOfErrors
	if fe.Msg != "" && fe.Msg != ErrFatal {
		_, _ = b.WriteString("Msg: ")
		_, _ = b.WriteString(fe.msg().GoString())
		_, _ = b.WriteString(", ")
	}

	_, _ = b.WriteString("Code: ")
	_, _ = b.WriteString(strconv.Itoa(fe.Code))
	_, _ = b.WriteString(", Cause: ")
	writeErrGoString(&b, fe.Cause)
	_, _ = b.WriteString("}")
	return b.String()
}
