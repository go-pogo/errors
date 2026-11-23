package stacktrace

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatFrame(t *testing.T) {
	_, f, _, _ := runtime.Caller(0)

	const relFilePath = "blackrock" + string(os.PathSeparator) + "beast.go"

	frame := Frame{
		Function: "getNeighbor",
		File:     filepath.Join(filepath.Dir(f), relFilePath),
		Line:     665,
	}

	t.Run("%d", func(t *testing.T) {
		var state fmtStateHelper
		FormatFrame(frame, &state, 'd')
		assert.Exactly(t, "665", state.String())
	})
	t.Run("%n", func(t *testing.T) {
		var state fmtStateHelper
		FormatFrame(frame, &state, 'n')
		assert.Exactly(t, frame.Function, state.String())
	})
	t.Run("%s", func(t *testing.T) {
		var state fmtStateHelper
		FormatFrame(frame, &state, 's')
		assert.Exactly(t, frame.File, state.String())
	})

	t.Run("%-s", func(t *testing.T) {
		state := fmtStateHelper{flags: "-"}
		FormatFrame(frame, &state, 's')
		assert.Exactly(t, relFilePath, state.String())
	})

	t.Run("%v", func(t *testing.T) {
		var state fmtStateHelper
		FormatFrame(frame, &state, 'v')

		f := fmtFrameHelper{frame}
		assert.Equal(t,
			fmt.Sprintf("%n\n\t%s", f, f),
			state.String(),
		)
	})
	t.Run("%-v", func(t *testing.T) {
		state := fmtStateHelper{flags: "-"}
		FormatFrame(frame, &state, 'v')

		f := fmtFrameHelper{frame}
		assert.Equal(t,
			fmt.Sprintf("%n\n\t%-s", f, f),
			state.String(),
		)
	})
	t.Run("%+v", func(t *testing.T) {
		state := fmtStateHelper{flags: "+"}
		FormatFrame(frame, &state, 'v')

		f := fmtFrameHelper{frame}
		assert.Equal(t,
			fmt.Sprintf("%v:%d", f, f),
			state.String(),
		)
	})
	t.Run("%-+v", func(t *testing.T) {
		state := fmtStateHelper{flags: "-+"}
		FormatFrame(frame, &state, 'v')

		f := fmtFrameHelper{frame}
		assert.Equal(t,
			fmt.Sprintf("%-v:%d", f, f),
			state.String(),
		)
	})
}

var _ fmt.Formatter = (*fmtFrameHelper)(nil)

type fmtFrameHelper struct{ Frame }

func (h fmtFrameHelper) Format(state fmt.State, verb rune) {
	FormatFrame(h.Frame, state, verb)
}

var (
	_ fmt.State = (*fmtStateHelper)(nil)
	//_ Printer   = (*fmtStateHelper)(nil)
)

type fmtStateHelper struct {
	flags string
	strings.Builder
}

func (sh *fmtStateHelper) Width() (int, bool) { return 0, false }

func (sh *fmtStateHelper) Precision() (int, bool) { return 0, false }

func (sh *fmtStateHelper) Flag(f int) bool {
	return strings.ContainsRune(sh.flags, rune(f))
}

//func (sh *fmtStateHelper) Detail() bool { return sh.Flag('+') }
//
//func (sh *fmtStateHelper) Print(args ...any) {
//	_, _ = fmt.Fprint(sh, args...)
//}
//
//func (sh *fmtStateHelper) Printf(f string, args ...any) {
//	_, _ = fmt.Fprintf(sh, f, args...)
//}
