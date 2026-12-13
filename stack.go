// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"github.com/go-pogo/errors/stacktrace"
)

// StackTracer is an error which implements [stacktrace.StackTracer].
type StackTracer interface {
	error
	stacktrace.StackTracer
}

const panicWithStackUseNew = "errors.WithStack: use errors.New instead"

// WithStack gets a stack trace at the point WithStack was called and adds it
// to the error. If err is nil, WithStack returns nil.
func WithStack(err error) StackTracer {
	if err == nil {
		return nil
	}

	//goland:noinspection GoTypeAssertionOnErrors
	switch x := err.(type) {
	case Msg:
		panic(panicWithStackUseNew)

	case StackTracer:
		return x

	case MultiWrapper:
		me := &multiError{
			MultiWrapper: x,
		}
		if stacktrace.Enabled() {
			me.stack = stacktrace.Callers(1)
			skipFrames(me.stack.Len(), x.Unwrap()...)
		}
		return me

	case adapter:
		return newCommonError(1, true, x)

	default:
		return newCommonError(1, true, &withError{err})
	}
}

func skipFrames(skip int, errs ...error) {
	for _, err := range errs {
		if st := stacktrace.Get(err); st != nil {
			st.Skip(skip - 1)
		}
	}
}
