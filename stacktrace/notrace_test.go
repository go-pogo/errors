// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build notrace

package stacktrace

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnabled(t *testing.T) {
	t.Run("try enable", func(t *testing.T) {
		internal.EnableStackTrace()
		assert.False(t, Enabled())
	})
	t.Run("disabled", func(t *testing.T) {
		internal.DisableStackTrace()
		defer internal.EnableStackTrace()
		assert.False(t, Enabled())
	})
}
