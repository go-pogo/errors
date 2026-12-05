// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func msgTests() map[string]adapterTest[Msg] {
	return map[string]adapterTest[Msg]{
		"zero": {
			wantError:    "",
			wantGoString: `errors.Msg("")`,
		},
		"msg1": {
			subject:      "foobar",
			wantError:    "foobar",
			wantGoString: `errors.Msg("foobar")`,
		},
		"msg2": {
			subject:      "qux xoo",
			wantError:    "qux xoo",
			wantGoString: `errors.Msg("qux xoo")`,
		},
	}
}

func TestMsg_Is(t *testing.T) {
	testAdapterIs(t, msgTests(), func(shouldMatch bool, name string, err Msg, target error) {
		if shouldMatch {
			t.Run(name, func(t *testing.T) {
				// test Msg == Msg
				assert.ErrorIs(t, err, target)

				// test Msg == *Msg
				ptr := new(Msg)
				*ptr = target.(Msg)
				assert.True(t, err.Is(ptr))
			})
		} else {
			t.Run(name, func(t *testing.T) {
				assert.NotErrorIs(t, err, target)
			})
		}
	})
}

func TestNew_Is(t *testing.T) {
	testAdapterIs(t, msgTests(), func(shouldMatch bool, name string, err Msg, target error) {
		if shouldMatch {
			t.Run(name, func(t *testing.T) {
				assert.ErrorIs(t, New(err), target)
			})
		} else {
			t.Run(name, func(t *testing.T) {
				assert.NotErrorIs(t, err, target)
			})
		}
	})
}

func TestMsg_As(t *testing.T) {
	const want = Msg("hi there")
	var have Msg
	assert.ErrorAs(t, want, &have)
	assert.Equal(t, want, have)

	// As for errors created via New should behave exactly like Msg.As
	t.Run("New_As", func(t *testing.T) {
		var have Msg
		assert.ErrorAs(t, New(want), &have)
		assert.Equal(t, want, have)
	})
}

func TestMsg_String(t *testing.T) {
	for name, tc := range msgTests() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.wantError, tc.subject.String())
		})
	}
}

func TestMsg_Error(t *testing.T) {
	tests := msgTests()
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.wantError, tc.subject.Error())
		})
	}

	// Error output of errors created via New should match those of Msg.Error
	t.Run("New_Error", func(t *testing.T) {
		for name, tc := range tests {
			t.Run(name, func(t *testing.T) {
				assert.Equal(t, tc.wantError, New(tc.subject).Error())
			})
		}
	})
}

func TestMsg_GoString(t *testing.T) {
	for name, tc := range msgTests() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.wantGoString, tc.subject.GoString())
		})
	}
}

func TestNew_GoString(t *testing.T) {
	for name, tc := range msgTests() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t,
				fmt.Sprintf("errors.commonError(%s)", tc.wantGoString),
				fmt.Sprintf("%#v", New(tc.subject)),
			)
		})
	}
}
