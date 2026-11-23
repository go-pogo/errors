// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetExitCodeOr(t *testing.T) {
	tests := map[string]struct {
		err  error
		or   int
		want int
	}{
		"nil": {},
		"no code": {
			err:  New("some error without exit code"),
			or:   1337,
			want: 1337,
		},
		"with code": {
			err:  &FatalError{Code: 665},
			want: 665,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Exactly(t, tc.want, GetExitCodeOr(tc.err, tc.or))
		})
	}
}

func TestFatalError_ExitCode(t *testing.T) {
	t.Run("no code", func(t *testing.T) {
		assert.Equal(t, 0, new(FatalError).ExitCode())
	})
	t.Run("with code", func(t *testing.T) {
		assert.Equal(t, 665, (&FatalError{Code: 665}).ExitCode())
	})
}

func fatalErrorTests() map[string]adapterTest[*FatalError] {
	return map[string]adapterTest[*FatalError]{
		"zero": {
			subject:      new(FatalError),
			matchIs:      map[string]error{"default msg": ErrFatal},
			wantError:    ErrFatal.String(),
			wantGoString: "errors.FatalError{Code: 0, Cause: <nil>}",
		},
		"with msg": {
			subject:      &FatalError{Msg: "some msg"},
			matchIs:      map[string]error{"custom msg": Msg("some msg")},
			wantError:    "some msg",
			wantGoString: `errors.FatalError{Msg: errors.Msg("some msg"), Code: 0, Cause: <nil>}`,
		},
		"with cause": {
			subject:      &FatalError{Cause: Msg("some cause")},
			wantError:    ErrFatal.String() + ": some cause",
			wantGoString: `errors.FatalError{Code: 0, Cause: errors.Msg("some cause")}`,
		},
		"with code": {
			subject:      &FatalError{Code: 1},
			wantError:    ErrFatal.String() + "(1)",
			wantGoString: "errors.FatalError{Code: 1, Cause: <nil>}",
		},
		"full": {
			subject:      &FatalError{Code: 665, Cause: Msg("some cause")},
			matchIs:      map[string]error{"default msg": ErrFatal},
			wantError:    ErrFatal.String() + "(665): some cause",
			wantGoString: `errors.FatalError{Code: 665, Cause: errors.Msg("some cause")}`,
		},
		"full custom": {
			subject:      &FatalError{Msg: "some msg", Code: 1337, Cause: Msg("some cause")},
			matchIs:      map[string]error{"custom msg": Msg("some msg")},
			wantError:    "some msg(1337): some cause",
			wantGoString: `errors.FatalError{Msg: errors.Msg("some msg"), Code: 1337, Cause: errors.Msg("some cause")}`,
		},
	}
}

func TestFatalError_Is(t *testing.T) {
	testAdapterIs(t, fatalErrorTests(),
		func(shouldMatch bool, name string, err *FatalError, target error) {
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

func TestFatalError_As(t *testing.T) {
	want := &FatalError{Cause: &PanicError{}}
	var have *FatalError

	assert.ErrorAs(t, want, &have)
	assert.Same(t, want, have)
}

func TestFatalError_Error(t *testing.T) {
	for name, tc := range fatalErrorTests() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.wantError, tc.subject.Error())
		})
	}
}

func TestFatalError_GoString(t *testing.T) {
	for name, tc := range fatalErrorTests() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.wantGoString, tc.subject.GoString())
		})
	}
}
