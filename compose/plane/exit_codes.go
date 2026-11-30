package plane

import (
	"fmt"
	"io"
)

// Serve's exit codes, the command's own (cmd/axlr-bots).
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// fail reports an error on stderr and returns the error exit code.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "axlr-bots:", err)
	return exitError
}
