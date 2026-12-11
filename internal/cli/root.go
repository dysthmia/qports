package cli

import (
	"os"

	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/output"
	"github.com/dysthmia/qports.git/internal/ports/service"
	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "qports",
		Short: "Display information about network ports",
		Long:  "qports is a Linux CLI utility for inspecting network sockets, processes and Docker containers.",

		Version: "0.1.0",

		Args: cobra.NoArgs,

		SilenceUsage:  true,
		SilenceErrors: true,

		RunE: func(cmd *cobra.Command, args []string) error {
			containers, err := docker.GetDockerContainers()
			if err != nil {
				return err
			}

			entries, err := service.List()
			if err != nil {
				return err
			}

			if err := output.WriteTable(os.Stdout, entries, containers); err != nil {
				return err
			}

			return nil
		},
	}

	return cmd
}
