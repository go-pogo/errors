// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !notrace

package internal

import (
	"sync/atomic"
	"testing"
)

// stackTraceDisabled indicates whether stack tracing is disabled when
// running test cases.
var stackTraceDisabled atomic.Bool

func StackTraceEnabled() bool {
	return !testing.Testing() || !stackTraceDisabled.Load()
}

func EnableStackTrace() { stackTraceDisabled.Store(false) }

func DisableStackTrace() { stackTraceDisabled.Store(true) }

func NoTraceEnabled() bool { return false }
