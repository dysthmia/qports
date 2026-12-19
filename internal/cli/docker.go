package cli

import (
	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/output"
	"github.com/spf13/cobra"
)

func DockerDefaultCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "docker",
		Aliases: []string{"d"},
		Short:   "Display Docker container ports",
		Args:    cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			containers, err := docker.GetDockerContainers()
			if err != nil {
				return err
			}
			containers, err = filterContainers(cmd, containers)
			if err != nil {
				return err
			}
			jsonOutput, err := cmd.Flags().GetBool("json")
			if err != nil {
				return err
			}
			if jsonOutput {
				return output.WriteDockerJSON(cmd.OutOrStdout(), containers)
			}
			return output.WriteDockerTable(cmd.OutOrStdout(), containers)
		},
	}
}
