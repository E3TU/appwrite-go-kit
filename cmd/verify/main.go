// Command verify checks a self-hosted Appwrite deployment against the
// configuration in the environment.
//
// It is the only binary in this module and the only place that reads
// environment variables: env.go parses them, and the library packages stay
// env-free.
package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	if err := dispatch(os.Args[1:]); err != nil {
		if errors.Is(err, errNoArgs) {
			usage()
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "verify:", err)
		os.Exit(1)
	}
}

var errNoArgs = errors.New("no subcommand given")

// dispatch routes subcommands. serve lives in the reference app; this binary
// only checks a deployment.
func dispatch(args []string) error {
	if len(args) == 0 {
		return errNoArgs
	}

	switch args[0] {
	case "verify":
		return verify()
	case "help", "-h", "--help":
		usage()
		return nil
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `usage: go run ./cmd/verify <command>

commands:
  verify   check connectivity and configured resource ids
  help     show this help
`)
}
