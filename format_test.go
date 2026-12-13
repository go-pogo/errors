// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	stderrors "errors"
	"fmt"
	"testing"

	"github.com/go-pogo/errors/internal"
	"github.com/stretchr/testify/assert"
)

//func TestWithFormatter(t *testing.T) {
//	t.Run("nil", func(t *testing.T) {
//		assert.Exactly(t, nil, asFormatter(nil))
//	})
//
//	t.Run("std error", func(t *testing.T) {
//		err := stderrors.New("some err")
//		have := asFormatter(err)
//		assert.Implements(t, (*Formatter)(nil), have)
//		//assert.Same(t, err, Unembed(have))
//	})
//
//	tests := map[string]error{
//		"error":    New("whoops"),
//		"multiErr": newMultiError(ErrMultipleErrors, []error{New("hi"), stderrors.New("there")}, 0),
//		//"with exit code": WithExitCode(New("cause"), 1),
//		"with formatter": asFormatter(New("cause")),
//		"with stack":     WithStack(fmt.Errorf("failure: %w", stderrors.New("my bad"))),
//	}
//
//	for name, have := range tests {
//		t.Run(name, func(t *testing.T) {
//			assert.Implements(t, (*Formatter)(nil), have)
//		})
//	}
//}

func TestFormatError(t *testing.T) {
	tests := map[string]struct {
		err                                 error
		wantError, wantDetails, wantNoTrace string
	}{
		"error": {
			err:         New("whoops"),
			wantError:   "whoops",
			wantDetails: "whoops:\n    github.com/go-pogo/errors.TestFormatError\n    \tformat_test.go:49",
			wantNoTrace: "whoops",
		},
		"wrap std error": {
			err:         Wrap(stderrors.New("some err"), "wrapped"),
			wantError:   "wrapped: some err",
			wantDetails: "wrapped:\n    github.com/go-pogo/errors.TestFormatError\n    \tformat_test.go:55\n  - some err",
			wantNoTrace: "wrapped:\n  - some err",
		},
		"wrap std wrap": {
			err: func() error {
				err := fmt.Errorf("whoops: %w", stderrors.New("some err"))
				return Wrap(err, "wrapped")
			}(),
			wantError:   "wrapped: whoops: some err",
			wantDetails: "wrapped:\n    github.com/go-pogo/errors.TestFormatError\n    \tformat_test.go:64\n    github.com/go-pogo/errors.TestFormatError.func1\n    \tformat_test.go:63\n  - whoops:\n  - some err",
			wantNoTrace: "wrapped:\n  - whoops:\n  - some err",
		},
		"wrap wrap": {
			err: func() error {
				err := New("some err")
				err = Wrap(err, "failure")
				return Wrap(err, "whoops")
			}(),
			wantError: "whoops: failure: some err",
			wantDetails: "whoops:" +
				"\n    github.com/go-pogo/errors.TestFormatError" +
				"\n    \tformat_test.go:74" +
				"\n    github.com/go-pogo/errors.TestFormatError.func2" +
				"\n    \tformat_test.go:73" +
				"\n  - failure:" +
				"\n    github.com/go-pogo/errors.TestFormatError.func2" +
				"\n    \tformat_test.go:72" +
				"\n  - some err:" +
				"\n    github.com/go-pogo/errors.TestFormatError.func2" +
				"\n    \tformat_test.go:71",
			wantNoTrace: "whoops:\n  - failure:\n  - some err",
		},
		"multi err": {
			err: func() error {
				err1 := New("oh noes")
				err2 := New("some err")
				return Join(err1, err2)
			}(),
			wantError: "multiple errors occurred:\n[1/2] oh noes\n[2/2] some err",
			wantDetails: "multiple errors occurred:" +
				"\n    github.com/go-pogo/errors.TestFormatError" +
				"\n    \tformat_test.go:94" +
				"\n    github.com/go-pogo/errors.TestFormatError.func3" +
				"\n    \tformat_test.go:93" +
				"\n    " +
				"\n    [1/2] oh noes:" +
				"\n        github.com/go-pogo/errors.TestFormatError.func3" +
				"\n        \tformat_test.go:91" +
				"\n    [2/2] some err:" +
				"\n        github.com/go-pogo/errors.TestFormatError.func3" +
				"\n        \tformat_test.go:92",
			wantNoTrace: "multiple errors occurred:\n    [1/2] oh noes\n    [2/2] some err",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// without details
			t.Run("plain", func(t *testing.T) {
				assert.Exactly(t, tc.wantError, tc.err.Error())
				assert.Exactly(t, tc.wantError, fmt.Sprintf("%v", tc.err))
			})
			// with (notrace) details
			t.Run("details", func(t *testing.T) {
				have := fmt.Sprintf("%+v", tc.err)
				if internal.NoTraceEnabled() {
					assert.Exactly(t, tc.wantNoTrace, have)
				} else {
					assert.Exactly(t, tc.wantDetails, have)
				}
			})
		})
	}
}

/*func TestPrintError(t *testing.T) {
	tests := map[string]struct {
		err  error
		want string
	}{
		"nil": {},
		"std error": {
			err:  stderrors.New("some err"),
			want: "some err",
		},
		"error": {
			err:  New("oh noes"),
			want: "oh noes",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var printer fmtStateHelper
			PrintError(&printer, tc.err)
			assert.Exactly(t, tc.want, printer.String())

			printer.Reset()
			printer.flags = "+"
			PrintError(&printer, tc.err)
			have := printer.String()
			assert.Truef(t, strings.HasPrefix(have, tc.want), "should have prefix `%s`", tc.want)
		})
	}
}*/

/*type fmtStateHelper struct {
	flags string
	bytes.Buffer
}

func (h *fmtStateHelper) Width() (int, bool) { return 0, false }

func (h *fmtStateHelper) Precision() (int, bool) { return 0, false }

func (h *fmtStateHelper) Flag(f int) bool {
	return strings.ContainsRune(h.flags, rune(f))
}

//func (h *fmtStateHelper) Detail() bool { return h.Flag('+') }

//func (h *fmtStateHelper) Print(args ...any) {
//	_, _ = fmt.Fprint(h, args...)
//}
//
//func (h *fmtStateHelper) Printf(f string, args ...any) {
//	_, _ = fmt.Fprintf(h, f, args...)
//}
*/
