package cli

import (
	"os"

	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/output"
	"github.com/spf13/cobra"
)

func DockerDefaultCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "docker",
		Short: "Display Docker container ports",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			containers, err := docker.GetDockerContainers()
			if err != nil {
				return err
			}
			if err := output.WriteDockerTable(os.Stdout, containers); err != nil {
				return err
			}
			return nil
		},
	}
}
