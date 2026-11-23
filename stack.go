// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"github.com/go-pogo/errors/stacktrace"
)

// StackTracer is an alias of [stacktrace.StackTrace].
type StackTracer interface {
	error
	stacktrace.StackTracer
}

// WithStack gets a stack trace at the point WithStack was called and adds it
// to the error. If err is nil, WithStack returns nil.
func WithStack(err error) StackTracer {
	if err == nil {
		return nil
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if st, ok := err.(StackTracer); ok {
		if !stacktrace.Enabled() || st.StackTrace() != nil {
			return st
		}

		// add stack to errors which were created without
		switch v := st.(type) {
		case *multiError:
			if v.stack == nil {
				v.stack = stacktrace.Callers(1)
				skipFrames(v.stack.Len(), v.Unwrap()...)
			}
		case *commonError:
			if v.stack == nil {
				v.stack = stacktrace.Callers(1)
				skipFrames(v.stack.Len(), v.Unwrap())
			}

			//default:
			// todo: wrap when stacktracer returns nil?
			//st.StackTrace() == nil
		}
		return st
	}

	//goland:noinspection GoTypeAssertionOnErrors
	if mw, ok := err.(MultiWrapper); ok {
		me := &multiError{
			MultiWrapper: mw,
		}
		if stacktrace.Enabled() {
			me.stack = stacktrace.Callers(1)
			skipFrames(me.stack.Len(), mw.Unwrap()...)
		}
		return me
	}

	var a adapter
	//goland:noinspection GoTypeAssertionOnErrors
	if x, ok := err.(adapter); ok {
		a = x // no need to wrap the adapter with a forwarding adapter
	} else {
		a = &withError{err}
	}

	return newCommonError(1, true, a)
}

func skipFrames(skip int, errs ...error) {
	for _, err := range errs {
		if st := stacktrace.Get(err); st != nil {
			st.Skip(skip - 1)
		}
	}
}
