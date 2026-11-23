// Copyright (c) 2026, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errtest

import (
	"testing"

	"github.com/go-pogo/errors/internal"
)

const (
	panicEnableStackTrace  = "errtest: EnableStackTrace may only be called during tests"
	panicDisableStackTrace = "errtest: DisableStackTrace may only be called during tests"
)

// EnableStackTrace (re-)enables capturing stack traces when the program is
// created using "go test" and build tag "notrace" is not set.
func EnableStackTrace() {
	if !testing.Testing() {
		panic(panicEnableStackTrace)
	}
	internal.EnableStackTrace()
}

// DisableStackTrace disables capturing stack traces when the program is created
// using "go test" and build tag "notrace" is not set.
func DisableStackTrace() {
	if !testing.Testing() {
		panic(panicDisableStackTrace)
	}
	internal.DisableStackTrace()
}
