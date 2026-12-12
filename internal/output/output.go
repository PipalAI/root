// Package output renders CLI reports and filters sensitive text in reports and command logs.
// Report headings can use color when the output stream is a terminal.
package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/PipalAI/pipal-root/internal/system"
)

// Writer sends report lines and diagnostics to the streams supplied to New.
type Writer struct {
	out, stderr io.Writer
	color       bool
}

// New enables heading color only for a terminal when noColor is false and NO_COLOR is unset.
func New(sys system.Facts, out, stderr io.Writer, noColor bool) Writer {
	w := Writer{out: out, stderr: stderr}
	if !noColor {
		_, disabled := sys.Getenv("NO_COLOR")
		w.color = !disabled && sys.IsTerminal(out)
	}
	return w
}

// Heading writes a redacted heading with the selected terminal color.
func (w Writer) Heading(s string) error {
	text := Redact(s)
	if w.color {
		text = "\x1b[38;2;143;188;152m" + text + "\x1b[0m"
	}
	_, err := fmt.Fprintln(w.out, text)
	return err
}

// Text writes redacted report text with one trailing newline.
func (w Writer) Text(s string) error {
	return writeText(w.out, s)
}

// Error writes a redacted diagnostic with one trailing newline.
func (w Writer) Error(s string) error {
	return writeText(w.stderr, s)
}

// CommandLog writes one quoted, redacted record per command.
func CommandLog(dest io.Writer) func([]string) error {
	return func(argv []string) error {
		line := QuoteCommand(argv) + "\n"
		n, err := io.WriteString(dest, line)
		if err == nil && n != len(line) {
			return io.ErrShortWrite
		}
		return err
	}
}

func writeText(dest io.Writer, text string) error {
	_, err := fmt.Fprintln(dest, strings.TrimRight(Redact(text), "\n"))
	return err
}
