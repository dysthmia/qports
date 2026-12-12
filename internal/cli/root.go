package cli

import (
	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/output"
	"github.com/dysthmia/qports.git/internal/ports/service"
	"github.com/spf13/cobra"
)

// TODO : 	--tcp 			v 0.3.0
// TODO: 	--udp			v 0.3.0
// TODO: 	--ipv4 [i4]		v 0.4.0
// TODO: 	--ipv6 [i6]		v 0.4.0
//
// TODO : 	--pid			v 0.5.0
// TODO: 	--process		v 0.6.0
// TODO: 	--sort			v 0.9.0

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "qports",
		Short: "Display information about network ports",
		Long:  "qports is a Linux CLI utility for inspecting network sockets, processes and Docker containers.",

		Version: "0.2.0",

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

			jsonOutput, err := cmd.Flags().GetBool("json")
			if err != nil {
				return err
			}

			if jsonOutput {
				return output.WriteJSON(cmd.OutOrStdout(), entries, containers)
			}

			return output.WriteTable(cmd.OutOrStdout(), entries, containers)
		},
	}

	cmd.PersistentFlags().Bool("json", false, "Output in JSON format")

	return cmd
}
