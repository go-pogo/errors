// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	stderrors "errors"
	"testing"

	"golang.org/x/xerrors"
)

func BenchmarkNewError(b *testing.B) {
	const str = "some error"
	const msg = Msg(str)

	b.Run("New(Msg)", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = New(msg)
		}
	})
	b.Run("New(string)", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = New(str)
		}
	})

	b.Run("stdlib", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = stderrors.New(str)
		}
	})
	b.Run("xerrors", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = xerrors.New(str)
		}
	})
}
