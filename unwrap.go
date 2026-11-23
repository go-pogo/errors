// Copyright (c) 2020, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errors

import (
	stderrors "errors"
)

// Unwrap is an alias of [errors.Unwrap]. It returns the result of calling the
// Unwrap method on err, if err's type contains an Unwrap method in the form of
// "Unwrap() error". Otherwise, Unwrap returns nil.
func Unwrap(err error) error { return stderrors.Unwrap(err) }

// UnwrapAll walks through all errors in the chain which can be unwrapped using
// [Unwrap]. It returns a slice of errors, starting with the supplied error and
// ending with the last error which can be unwrapped.
func UnwrapAll(err error) []error {
	res := make([]error, 0, 6)
	for {
		//nolint:staticcheck
		if err == nil {
			break
		}
		res = append(res, err)
		err = Unwrap(err)
	}
	return res
}

// Cause walks through all errors in the chain which can be unwrapped using
// [Unwrap], and returns the last error.
func Cause(err error) error {
	for {
		unwrapped := Unwrap(err)
		if unwrapped == nil {
			break
		}

		err = unwrapped
	}
	return err
}

// IsCause indicates if error is the root cause of err's error chain.
func IsCause(err error) bool {
	return Unwrap(err) == nil || len(UnwrapMulti(err)) == 0
}

// Is reports whether any error in err's chain matches target. It is fully
// compatible with both [errors.Is] and [xerrors.Is].
//
// An error is considered to match a target if it is equal to that target or if
// it implements a method Is(error) bool such that Is(target) returns true.
func Is(err, target error) bool { return stderrors.Is(err, target) }

// As is an alias of [errors.As]. It finds the first error in err's chain that
// matches target, and if so, sets target to that error value and returns true.
func As(err error, target any) bool {
	//goland:noinspection GoErrorsAs
	return err != nil && stderrors.As(err, target)
}
