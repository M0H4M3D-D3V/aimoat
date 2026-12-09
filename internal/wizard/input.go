package wizard

import (
	"bufio"
	"io"

	"github.com/charmbracelet/huh"
)

// Input, when set, is used by every question in plain mode. It hands out one line
// per read, so piped answers reach each question in turn instead of the first
// question's buffer swallowing them all.
var Input io.Reader

// NewLineReader wraps r so each Read returns at most one line. onEOF runs when the
// input ends; plain-mode questions would otherwise ask again forever.
func NewLineReader(r io.Reader, onEOF func()) io.Reader {
	return &lineReader{br: bufio.NewReader(r), onEOF: onEOF}
}

type lineReader struct {
	br    *bufio.Reader
	rest  []byte
	onEOF func()
}

func (l *lineReader) Read(p []byte) (int, error) {
	if len(l.rest) == 0 {
		line, err := l.br.ReadBytes('\n')
		if len(line) == 0 {
			if err == io.EOF && l.onEOF != nil {
				l.onEOF()
			}
			return 0, err
		}
		l.rest = line
	}
	n := copy(p, l.rest)
	l.rest = l.rest[n:]
	return n, nil
}

// Output, when set, receives the forms' screen output (used by tests).
var Output io.Writer

// prep applies plain mode and the shared input/output to a form.
func prep(f *huh.Form, accessible bool) *huh.Form {
	f = f.WithAccessible(accessible)
	if Input != nil {
		f = f.WithInput(Input)
	}
	if Output != nil {
		f = f.WithOutput(Output)
	}
	return f
}
