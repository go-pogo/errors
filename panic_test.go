// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	stderrors "errors"
	"testing"

	"github.com/go-pogo/errors/errtest"
	"github.com/stretchr/testify/assert"
)

func TestWrapPanic(t *testing.T) {
	t.Run("without panic", func(t *testing.T) {
		defer func() {
			assert.Nil(t, recover())
		}()

		defer WrapPanic("wrapped")
	})

	t.Run("with panic", func(t *testing.T) {
		defer func() {
			assert.Equal(t, "wrapped: panic!", recover())
		}()

		defer WrapPanic("wrapped")
		panic("panic!")
	})
}

func TestMust(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		defer func() {
			assert.Nil(t, recover())
		}()

		var err error
		Must(true, err)
	})

	t.Run("panic on error", func(t *testing.T) {
		const errStr = "foo error"
		defer func() {
			assert.Contains(t, recover(), errStr)
		}()

		Must(false, New(errStr))
	})
}

func TestCatchPanic(t *testing.T) {
	errtest.DisableStackTrace()
	defer errtest.EnableStackTrace()

	t.Run("no panic", func(t *testing.T) {
		var have error
		func() {
			defer CatchPanic(&have)
		}()
		assert.Nil(t, have)
	})
	t.Run("with panic", func(t *testing.T) {
		const wantValue = "paniek!!"
		err := func() (err error) {
			defer CatchPanic(&err)
			panic(wantValue)
		}()

		var have *PanicError
		assert.True(t, As(err, &have))
		assert.Equal(t, ErrPanic, have.Msg)
		assert.Equal(t, wantValue, have.Value)
	})
	t.Run("append PanicError", func(t *testing.T) {
		have := New("some err")
		func() {
			defer CatchPanic(&have)
			panic("whoops")
		}()

		assert.Implements(t, (*MultiWrapper)(nil), have)
		assert.ErrorIs(t, have, &PanicError{Value: "whoops"})
	})
}

func panicErrorTests() map[string]adapterTest[*PanicError] {
	return map[string]adapterTest[*PanicError]{
		"zero": {
			subject:      new(PanicError),
			matchIs:      map[string]error{"default msg": ErrPanic},
			wantError:    ErrPanic.String(),
			wantGoString: "errors.PanicError{Value: <nil>}",
		},
		"with msg": {
			subject:      &PanicError{Msg: "paniek!"},
			matchIs:      map[string]error{"custom msg": Msg("paniek!")},
			wantError:    "paniek!",
			wantGoString: `errors.PanicError{Msg: errors.Msg("paniek!"), Value: <nil>}`,
		},
		"full": {
			subject:      &PanicError{Value: "some value"},
			wantError:    "panic: some value",
			wantGoString: `errors.PanicError{Value: "some value"}`,
		},
		"full custom": {
			subject:      &PanicError{Msg: "paniek!", Value: Msg("some value")},
			wantUnwrap:   Msg("some value"),
			wantError:    "paniek!: some value",
			wantGoString: `errors.PanicError{Msg: errors.Msg("paniek!"), Value: errors.Msg("some value")}`,
		},
	}
}

func TestPanicError_Unwrap(t *testing.T) {
	t.Run("no cause", func(t *testing.T) {
		assert.Nil(t, new(PanicError).Unwrap())
	})
	t.Run("with cause", func(t *testing.T) {
		want := stderrors.New("some err")
		assert.Same(t, want, (&PanicError{Value: want}).Unwrap())
	})
}

func TestPanicError_Is(t *testing.T) {
	testAdapterIs(t, panicErrorTests(),
		func(shouldMatch bool, name string, err *PanicError, target error) {
			if shouldMatch {
				t.Run(name, func(t *testing.T) {
					assert.ErrorIs(t, err, target)
				})
			} else {
				t.Run(name, func(t *testing.T) {
					assert.NotErrorIs(t, err, target)
				})
			}
		})
}

func TestPanicError_As(t *testing.T) {
	want := &PanicError{Value: &FatalError{}}
	var have *PanicError

	assert.ErrorAs(t, want, &have)
	assert.Same(t, want, have)
}

func TestPanicError_Error(t *testing.T) {
	for name, tc := range panicErrorTests() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.wantError, tc.subject.Error())
		})
	}
}

func TestPanicError_GoString(t *testing.T) {
	for name, tc := range panicErrorTests() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.wantGoString, tc.subject.GoString())
		})
	}
}
