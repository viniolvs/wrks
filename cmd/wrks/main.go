package main

import (
	"fmt"
	"os"

	"github.com/viniolvs/wrks/internal/cli"
)

// version is overridden at build time with -ldflags.
var version = "dev"

func main() {
	cmd := cli.NewRootCmd(version)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), err)
		os.Exit(1)
	}
}
