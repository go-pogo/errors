// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stacktrace

import (
	stderrors "errors"
	"testing"

	"github.com/go-pogo/errors/internal"
	"github.com/stretchr/testify/assert"
)

func TestEnabled(t *testing.T) {
	t.Run("enabled", func(t *testing.T) {
		internal.EnableStackTrace()
		if internal.NoTraceEnabled() {
			assert.False(t, Enabled())
		} else {
			assert.True(t, Enabled())
		}
	})
	t.Run("disabled", func(t *testing.T) {
		internal.DisableStackTrace()
		defer internal.EnableStackTrace()
		assert.False(t, Enabled())
	})
}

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
