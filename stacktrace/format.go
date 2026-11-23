package stacktrace

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

// FormatFrame formats the [Frame] according to the provided verb and flag,
// and writes it to the [fmt.State]. The following verbs are supported:
//
//	%d    source line
//	%n    function name
//	%s    source file path
//	%v    function name and path of source file separated by \n\t,
//	      equivalent to %n\n\t%s
//
// Format accepts flags that alter the printing of some verbs, as follows:
//
//	%-s   source file path, relative to current working directory
//	%-v   function name and source file path (relative to current working
//	      directory) separated by \n\t, equivalent to %n\n\t%-s
//	%+v   function name, source file path and source line, equivalent to %v:%d
//	%-+v  function name, source file path (relative to current working
//	      directory) and source line, equivalent to %-v:%d
func FormatFrame(fr Frame, state fmt.State, verb rune) {
	switch verb {
	case 'v':
		_, _ = io.WriteString(state, unknownOnEmpty(fr.Function))
		_, _ = io.WriteString(state, "\n\t")
		_, _ = io.WriteString(state, fmtFilePath(fr, state.Flag('-')))

		if state.Flag('+') {
			_, _ = io.WriteString(state, ":")
			_, _ = io.WriteString(state, strconv.Itoa(fr.Line))
		}
	case 's':
		_, _ = io.WriteString(state, fmtFilePath(fr, state.Flag('-')))
	case 'd':
		_, _ = io.WriteString(state, strconv.Itoa(fr.Line))
	case 'n':
		_, _ = io.WriteString(state, unknownOnEmpty(fr.Function))
	}
}

func fmtFilePath(fr Frame, flag bool) string {
	if fr.File == "" {
		return unknown
	}
	if !flag {
		return fr.File
	}

	// try to make path relative to working directory
	// on any error, fallback to original path
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, fr.File); err == nil {
			return rel
		}
	}
	return fr.File
}

var _ fmt.Formatter = (*StackTrace)(nil)

// Format formats the [StackTrace.Frames] according to the [fmt.Formatter]
// interface. It supports the following verbs:
//
//	%s    write all frames
//	%v    skip n frames according to [StackTrace.Skip]
//	      and write remaining frames in reverse order
//
// Each [Frame] is formatted using [FormatFrame] and verb %v, passing along
// any provided flags. See [FormatFrame] to see which flags are supported with
// verb %v.
func (st *StackTrace) Format(state fmt.State, verb rune) {
	switch verb {
	case 's':
		for i, fr := range st.Frames() {
			if i != 0 {
				_, _ = state.Write([]byte("\n"))
			}
			FormatFrame(fr, state, 'v')
		}
	case 'v':
		frames := st.Frames()

		// print in reverse order, which makes more sense
		// when printing stack traces from errors
		n := len(frames) - 1 - st.skip
		for i := n; i >= 0; i-- {
			if i != n {
				_, _ = state.Write([]byte("\n"))
			}
			FormatFrame(frames[i], state, 'v')
		}
	}
}

const unknown = "unknown"

func unknownOnEmpty(str string) string {
	if str == "" {
		return unknown
	}
	return str
}
