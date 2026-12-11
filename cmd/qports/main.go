package main

import (
	"fmt"
	"os"

	"github.com/dysthmia/qports.git/internal/cli"
)

func main() {
	cmd := cli.NewRootCommand()

	// Docker
	cmd.AddCommand(cli.DockerDefaultCommand())

	// System
	cmd.AddCommand(cli.PortsDefaultCommand())

	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
