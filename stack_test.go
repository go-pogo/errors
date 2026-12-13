// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	stderrors "errors"
	"fmt"
	"testing"

	"github.com/go-pogo/errors/stacktrace"
	"github.com/stretchr/testify/assert"
)

func TestWithStack(t *testing.T) {
	t.Run("with nil", func(t *testing.T) {
		assert.Nil(t, WithStack(nil))
	})
	t.Run("with std error", func(t *testing.T) {
		err := stderrors.New("some err")
		have := WithStack(err)
		assert.ErrorIs(t, have, err)

		if !stacktrace.Enabled() {
			return
		}
		if !assert.Len(t, have.StackTrace().Frames(), 1) {
			fmt.Printf("\n%+v\n", have)
		}
	})
	t.Run("with error", func(t *testing.T) {
		err := New("some err")
		have := WithStack(err)
		assert.Same(t, err, have)
	})
	t.Run("with Msg", func(t *testing.T) {
		assert.PanicsWithValue(t, panicWithStackUseNew, func() {
			_ = WithStack(Msg("something"))
		})
	})
}

func TestGetStackTrace(t *testing.T) {
	t.Run("with nil", func(t *testing.T) {
		assert.Nil(t, stacktrace.Get(nil))
	})
	t.Run("with std error", func(t *testing.T) {
		assert.Nil(t, stacktrace.Get(stderrors.New("err")))
	})

	//tests := map[string]error{
	//	"with error":                New("err"),
	//	"with std error with stack": WithStack(stderrors.New("err")),
	//}
	//
	//for name, err := range tests {
	//	t.Run(name, func(t *testing.T) {
	//		f := stacktrace.Get(err)
	//		assert.Equal(t, f.Len(), uint(1), f.String())
	//		assert.Contains(t, f.String(), "trace_test.go:")
	//	})
	//}
}
