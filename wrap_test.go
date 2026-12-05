// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"testing"

	"github.com/go-pogo/errors/errtest"
	"github.com/stretchr/testify/assert"
)

//func wrapTests() map[string]adapterTest[*withCause] {
//	return map[string]adapterTest[*withCause]{
//		"full": {
//			subject: &withCause{"some cause", Msg("some msg")},
//			matchIs: map[string]error{
//				"msg":  Msg("some msg"),
//				"wrap": Wrap(Msg("some cause"), "some msg"),
//			},
//			wantError: "some msg: some cause",
//			wantGoString: fmt.Sprintf(
//				`errors.withCause(Msg: %s, cause: %s)`,
//				Msg("some msg").GoString(),
//				Msg("some cause").GoString(),
//			),
//		},
//	}
//}

func TestWrap(t *testing.T) {
	errtest.DisableStackTrace()
	defer errtest.EnableStackTrace()

	t.Run("nil cause", func(t *testing.T) {
		assert.Nil(t, Wrap(nil, "some err"))
	})
	t.Run("with cause", func(t *testing.T) {
		const cause = Msg("some cause")
		have := Wrap(cause, "some err")

		assert.NotNil(t, have)
		assert.Equal(t, cause, Unwrap(have))
		assert.ErrorIs(t, have, Msg("some err"))
		assert.ErrorIs(t, have, Wrap(cause, "some err"))
	})
}
