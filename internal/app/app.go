package app

import (
	"fmt"
	"io"
)

const usage = `Usage: git-backpocket [flags]

No commands are available yet.

Flags:
  -h, --help  show this help
`

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, `git-backpocket: no command given; run "git-backpocket --help" for usage`)
		return 2
	}
	switch args[0] {
	case "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "git-backpocket: unknown command %q; run \"git-backpocket --help\" for usage\n", args[0])
		return 2
	}
}
