// Copyright (c) 2026, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"testing"

	"github.com/go-pogo/errors/errtest"
	"github.com/stretchr/testify/assert"
)

type adapterTest[T adapter] struct {
	subject      T
	wantUnwrap   error
	matchIs      map[string]error
	wantError    string
	wantGoString string
}

func testAdapterIs[T adapter](t *testing.T,
	tests map[string]adapterTest[T],
	fn func(shouldMatch bool, name string, err T, target error),
) {
	errtest.DisableStackTrace()
	defer errtest.EnableStackTrace()

	for name1, tc1 := range tests {
		for name2, target := range tc1.matchIs {
			t.Run(name1+"~="+name2, func(t *testing.T) {
				assert.ErrorIs(t, tc1.subject, target)
			})
		}

		for name2, tc2 := range tests {
			match := name1 == name2
			sep := "=="

			if !match {
				sep = "!="
			}

			fn(match, joinStr(name1, sep, name2), tc1.subject, tc2.subject)
		}
	}
}
