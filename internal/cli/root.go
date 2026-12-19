package cli

import (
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

		Version: "1.0.0",

		Args: cobra.NoArgs,

		SilenceUsage:  true,
		SilenceErrors: true,

		PersistentPreRunE: func(cmd *cobra.Command, args []string) error { _, _, err := options(cmd); return err },

		RunE: func(cmd *cobra.Command, args []string) error {
			containers, err := docker.GetDockerContainers()
			if err != nil {
				return err
			}

			entries, err := service.List()
			if err != nil {
				return err
			}

			entries, err = filterEntries(cmd, entries)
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
				return output.WriteJSON(cmd.OutOrStdout(), entries, containers)
			}

			return output.WriteTable(cmd.OutOrStdout(), entries, containers)
		},
	}

	cmd.AddCommand(InfoCommand(), KillCommand())
	cmd.PersistentFlags().Int("pid", 0, "Filter system sockets by process PID")
	cmd.PersistentFlags().String("process", "", "Filter system sockets by exact process name")
	cmd.PersistentFlags().Bool("json", false, "Output in JSON format")
	cmd.PersistentFlags().Bool("tcp", false, "Show TCP sockets")
	cmd.PersistentFlags().Bool("udp", false, "Show UDP sockets")
	cmd.PersistentFlags().Bool("ipv4", false, "Show IPv4 sockets")
	cmd.PersistentFlags().Bool("i4", false, "Alias for --ipv4")
	cmd.PersistentFlags().Bool("ipv6", false, "Show IPv6 sockets")
	cmd.PersistentFlags().Bool("i6", false, "Alias for --ipv6")
	cmd.PersistentFlags().String("sort", "", "Sort by port, port-desc, address, or address-desc")

	return cmd
}
