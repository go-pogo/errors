// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stacktrace

import (
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/go-pogo/errors/internal"
)

// Enabled indicates whether stack tracing is enabled or not. It always returns
// false when the program is compiled with build tag "notrace", or true
// otherwise. Note that
//
// When running tests without the "notrace" build tag, stack tracing can be
// disabled or (re-)enabled using [errtest.DisableStackTrace] and
// [errtest.EnableStackTrace].
func Enabled() bool { return internal.StackTraceEnabled() }

// Get returns a [StackTrace] if v is a [StackTracer] or nil otherwise.
func Get(v any) *StackTrace {
	//goland:noinspection GoTypeAssertionOnErrors
	if st, ok := v.(StackTracer); ok {
		return st.StackTrace()
	}
	return nil
}

// StackTracer interfaces provides access to a [stacktrace.StackTrace].
type StackTracer interface {
	StackTrace() *StackTrace
}

// Printer is an alias of [xerrors.Printer].
//type Printer = xerrors.Printer

var _ slog.LogValuer = (*Frame)(nil)

// Frame is an alias of [runtime.Frame].
type Frame runtime.Frame

func (f Frame) LogValue() slog.Value {
	attrs := make([]slog.Attr, 0, 3)

	if f.Function != "" {
		attrs = append(attrs, slog.String("func", f.Function))
	}
	if f.File != "" {
		attrs = append(attrs, slog.String("file", f.File))
	}
	if f.Line != 0 {
		attrs = append(attrs, slog.Int("line", f.Line))
	}
	return slog.GroupValue(attrs...)
}

// StackTrace provides access to a stack of trace [Frame]s.
type StackTrace struct {
	mut    sync.RWMutex
	pcs    *stack
	frames []Frame

	// skip n pcs when formatting with [Format], so overlapping pcs from
	// previous errors are not printed.
	skip int
}

func New(frames ...Frame) *StackTrace {
	return &StackTrace{
		frames: frames,
	}
}

func Callers(skipFrames uint) *StackTrace {
	return &StackTrace{
		pcs: callers(int(skipFrames) + 1),
	}
}

func (st *StackTrace) Skip(skip int) {
	if st == nil || st.Len() < skip {
		return
	}

	st.mut.Lock()
	defer st.mut.Unlock()

	if skip < 0 {
		st.skip = st.Len() - skip
	} else if st.Len() < skip {
		st.skip = skip - 1
	} else {
		st.skip = skip // todo: is dit correct?
	}
}

// Len returns the amount of captured frames.
func (st *StackTrace) Len() int {
	if st == nil {
		return 0
	}
	if st.frames != nil {
		return len(st.frames)
	}
	return st.pcs.len()
}

// Frames returns a slice of [Frame]s.
func (st *StackTrace) Frames() []Frame {
	if st == nil {
		return nil
	}

	st.mut.RLock()
	if st.frames != nil {
		defer st.mut.RUnlock()
	} else {
		st.mut.RUnlock()
		st.mut.Lock()
		defer st.mut.Unlock()
		st.frames = st.pcs.frames()
	}

	return st.frames
}

// String returns a formatted string of the complete stack trace.
func (st *StackTrace) String() string {
	if st == nil {
		return ""
	}

	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "%+s", st)
	return b.String()
}

type stack []uintptr

func callers(skip int) *stack {
	skip += 1

	const framesDepth = 16
	var buf [framesDepth]uintptr
	pcs := make([]uintptr, 0, framesDepth)

	for {
		n := runtime.Callers(skip, buf[:])
		if n == 0 {
			break
		}

		pcs = append(pcs, buf[:n]...)
		skip += n

		if n < framesDepth {
			break
		}
	}

	// ignore runtime.main (src/runtime/proc.go)
	// ignore runtime.goexit (src/runtime/asm_*.s)
	if n := len(pcs); n > 2 {
		n -= 2
		pcs = pcs[:n]

		if testing.Testing() && n > 4 {
			n -= 4
			pcs = pcs[:n]
		}
	}

	var st stack = pcs[:]
	return &st
}

func (s stack) len() int { return len([]uintptr(s)) }

func (s stack) frames() []Frame {
	var pcs []uintptr = s
	res := make([]Frame, 0, len(pcs))
	frames := runtime.CallersFrames(pcs[:])

	for {
		fr, more := frames.Next()
		res = append(res, Frame(fr))

		if !more {
			break
		}
	}
	return res
}
