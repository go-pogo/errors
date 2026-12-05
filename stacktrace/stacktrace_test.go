// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stacktrace

import (
	stderrors "errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGet(t *testing.T) {
	tests := map[string]error{
		"with nil":       nil,
		"with std error": stderrors.New(""),
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Nil(t, Get(tc))
		})
	}
}
