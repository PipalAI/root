package cli

import (
	"context"
	"errors"
	"io"

	"github.com/PipalAI/pipal-root/internal/output"
	"github.com/PipalAI/pipal-root/internal/paths"
	"github.com/PipalAI/pipal-root/internal/system"
)

func storeSecret(
	ctx context.Context, s system.System, in io.Reader, w output.Writer, name string,
) error {
	const limit = 1 << 20
	if in == nil {
		return usage("No secret on standard input.")
	}
	data, err := io.ReadAll(io.LimitReader(in, limit+1))
	if cancelled := ctx.Err(); cancelled != nil {
		return cancelled
	}
	if err != nil {
		return errors.New("could not read secret from standard input")
	}
	if len(data) == 0 {
		return usage("No secret on standard input.")
	}
	if len(data) > limit {
		return usage("Secret input must be 1 byte to 1 MiB.")
	}
	if err := s.MkdirAll(paths.Secrets, 0755); err != nil {
		return errors.New("could not prepare the secret directory")
	}
	path := paths.Secrets + "/" + name
	if err := s.WriteFileAtomic(path, data, 0600, true); err != nil {
		return errors.New("could not store the secret at " + path)
	}
	return w.Text("Stored secret " + name + ".")
}
