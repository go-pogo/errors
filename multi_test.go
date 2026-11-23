// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	stderrors "errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/go-pogo/errors/stacktrace"
	"github.com/stretchr/testify/assert"
)

func TestFilter(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		have := Clean(nil)
		assert.Exactly(t, 0, len(have))
		assert.Exactly(t, 0, cap(have))
	})
	t.Run("empty", func(t *testing.T) {
		have := make([]error, 0)
		have = Clean(have)

		assert.Exactly(t, 0, len(have))
		assert.Exactly(t, 0, cap(have))
	})
	t.Run("with nils", func(t *testing.T) {
		input := []error{nil, nil}
		have := Clean(input)

		assert.Exactly(t, 0, len(have))
		assert.Exactly(t, 2, cap(have))
	})
	t.Run("with errors and nils", func(t *testing.T) {
		err1 := stderrors.New("some err")
		err2 := New("")

		input := []error{err1, nil, nil, err2, nil}
		have := Clean(input)

		assert.Equal(t, []error{err1, err2}, have)
		assert.Equal(t, []error{err1, err2, nil, nil, nil}, have[:cap(input)])
	})
}

func BenchmarkFilter(b *testing.B) {
	err1 := stderrors.New("some err")
	err2 := New("")

	tests := map[string]func(errors []error) []error{
		"filterV1": func(errors []error) []error {
			l := len(errors)
			if l == 0 {
				return errors
			}

			res := make([]error, 0, l)
			for _, err := range errors {
				if err != nil {
					res = append(res, err)
				}
			}
			return res
		},

		"filterV2": func(errors []error) []error {
			n := 0
			for i, err := range errors {
				if err == nil {
					continue
				}
				if i != n {
					errors[i] = nil
					errors[n] = err
				}
				n++
			}
			return errors[:n]
		},
	}

	// data sets to run the benchmarks with
	sets := [][]error{
		nil,
		{},
		{nil, nil},
		{err1, nil, nil, err2, nil},
		{err1, err2},
	}

	for name, fn := range tests {
		b.Run(name, func(b *testing.B) {
			b.StopTimer()
			b.ReportAllocs()

			for _, set := range sets {
				input := make([]error, len(set))
				copy(input, set)
				b.StartTimer()

				for n := 0; n < b.N; n++ {
					fn(input)
				}
				b.StopTimer()
			}
		})
	}
}

func TestJoin(t *testing.T) {
	t.Run("with empty", func(t *testing.T) {
		assert.Nil(t, Join())
	})
	t.Run("with nil", func(t *testing.T) {
		assert.Nil(t, Join(nil))
	})
	t.Run("with nil and error", func(t *testing.T) {
		want := stderrors.New("first error")
		have := Join(nil, want, nil)
		assert.Same(t, want, have)
	})
	t.Run("with errors", func(t *testing.T) {
		err1 := stderrors.New("first error")
		err2 := New("err with trace")

		//goland:noinspection GoTypeAssertionOnErrors
		multi := Join(err1, err2).(*MultiError)
		assert.Exactly(t, []error{err1, err2}, multi.Unwrap())
	})
}

func TestAppend(t *testing.T) {
	t.Run("left nil", func(t *testing.T) {
		want := New("some err")
		have := Append(nil, want)
		assert.Same(t, want, have)
	})
	t.Run("right nil", func(t *testing.T) {
		want := New("some err")
		have := Append(want, nil)
		assert.Same(t, want, have)
	})
	t.Run("new multi", func(t *testing.T) {
		err1 := stderrors.New("left")
		err2 := New("right")

		//goland:noinspection GoTypeAssertionOnErrors
		multi := Append(err1, err2).(*MultiError)
		assert.Exactly(t, []error{err1, err2}, multi.Unwrap())
	})
	t.Run("new multi", func(t *testing.T) {
		err1 := stderrors.New("left")
		err2 := New("right")
		err3 := New("another")

		//goland:noinspection GoTypeAssertionOnErrors
		multi := Append(Append(err1, err2), err3).(*MultiError)
		assert.Exactly(t, []error{err1, err2, err3}, multi.Unwrap())
	})
}

func TestAppendInto(t *testing.T) {
	t.Run("panic on nil dest ptr", func(t *testing.T) {
		assert.PanicsWithValue(t, panicAppendIntoNilPtr, func() {
			AppendInto(nil, New("bar"))
		})
	})
	t.Run("with nil", func(t *testing.T) {
		err := New("err")
		want := err.Error()
		AppendInto(&err, nil)
		assert.Equal(t, want, err.Error())
	})
	t.Run("with error", func(t *testing.T) {
		var have error
		want := stderrors.New("foobar")
		AppendInto(&have, want)
		assert.Same(t, want, have)
	})
	t.Run("with errors", func(t *testing.T) {
		var have error
		errs := []error{
			New("some err"),
			stderrors.New("whoops"),
			fmt.Errorf("another %s", "error"),
		}

		AppendInto(&have,
			errs[0], // set value to *have
			errs[1], // create multi error from errors 0 and 1
			errs[2], // append error 2 to multi error
		)

		assert.IsType(t, new(MultiError), have)

		//goland:noinspection GoTypeAssertionOnErrors
		multi := have.(*MultiError)
		assert.Exactly(t, errs, multi.Unwrap())

		if stacktrace.Enabled() {
			assert.Equal(t, 1, multi.stack.Len())

			// line must point to the last AppendInto call a couple of lines above
			_, file, line, _ := runtime.Caller(0)
			want := fmt.Sprintf("%s:%d", file, line-16)
			assert.True(t, strings.HasSuffix(multi.stack.String(), want))
		}
	})
}

func TestAppendFunc(t *testing.T) {
	t.Run("panic on nil dest ptr", func(t *testing.T) {
		assert.PanicsWithValue(t, panicAppendFuncNilPtr, func() {
			AppendFunc(nil, func() error { return New("bar") })
		})
	})
	t.Run("panic on nil func", func(t *testing.T) {
		assert.PanicsWithValue(t, panicAppendFuncNilFn, func() {
			var err error
			AppendFunc(&err, nil)
		})
	})
	t.Run("with error", func(t *testing.T) {
		var have error
		want := stderrors.New("foobar")
		AppendFunc(&have, func() error { return want })
		assert.Same(t, want, have)
	})
}
