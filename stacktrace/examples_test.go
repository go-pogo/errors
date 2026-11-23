// Copyright (c) 2026, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stacktrace

import (
	"fmt"
)

func ExampleCallers() {
	run()
	// Output:
	// github.com/go-pogo/errors/stacktrace.run
	// 	examples_test.go:21
	// github.com/go-pogo/errors/stacktrace.ExampleCallers
	// 	examples_test.go:12
}

func run() {
	fmt.Printf("%-+s", Callers(1))
}
