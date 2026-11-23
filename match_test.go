// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	stderrors "errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

type customError struct{}

func (ce *customError) Error() string { return "this is a custom error" }

// test if the root cause error matches all wrapping errors in the chain
func TestIs(t *testing.T) {
	t.Run("wrapped", func(t *testing.T) {
		cause := stderrors.New("root cause")
		stacked := WithStack(cause)
		wrapped := Wrap(stacked, "second")

		// both upgrades should match with the original error
		assert.ErrorIs(t, stacked, cause)
		assert.ErrorIs(t, wrapped, cause)
	})

	//t.Run("multi", func(t *testing.T) {
	//	internal.DisableTraceStack()
	//	defer internal.EnableTraceStack()
	//
	//	err1 := stderrors.New("some err")
	//	err2 := New("whoops")
	//	multi := newMultiError(ErrMultipleErrors, []error{err2, err1}, 0)
	//	assert.True(t, Is(multi, err1))
	//	assert.True(t, Is(multi, err2))
	//	assert.False(t, Is(multi, stderrors.New("some err")))
	//})
}

//func TestAs(t *testing.T) {
//	internal.DisableTraceStack()
//	defer internal.EnableTraceStack()
//}
