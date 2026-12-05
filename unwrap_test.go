// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnwrapAll(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		assert.Empty(t, UnwrapAll(nil))
	})
}

//func TestCause(t *testing.T) {
//}

//func TestIsCause(t *testing.T) {
//}
