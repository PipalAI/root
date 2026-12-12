package cli

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"

	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/system"
)

func confirm(
	ctx context.Context, s system.Facts, in io.Reader, out io.Writer, w output.Writer, yes bool,
) error {
	if yes {
		return nil
	}
	// IsTerminal accepts a writer. A terminal input file implements both stream interfaces.
	input, ok := in.(io.Writer)
	if !ok || !s.IsTerminal(input) || !s.IsTerminal(out) {
		return errors.New("confirmation requires a terminal. Review " + paths.Command + " plan, " +
			"then run apply --yes")
	}
	if err := w.Prompt("Apply these changes? [y/N]"); err != nil {
		return err
	}
	answer := make(chan bool, 1)
	go func() {
		line, err := bufio.NewReader(confirmationInput{in}).ReadString('\n')
		v := strings.ToLower(strings.TrimSpace(line))
		answer <- err == nil && (v == "y" || v == "yes")
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case ok := <-answer:
		if !ok {
			return errors.New("changes were declined")
		}
		return nil
	}
}

type confirmationInput struct{ source io.Reader }

// Read caps each request at one byte so setup actions receive everything after the newline.
func (in confirmationInput) Read(p []byte) (int, error) {
	return in.source.Read(p[:min(len(p), 1)])
}
