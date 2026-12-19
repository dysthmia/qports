package cli

import (
	"github.com/dysthmia/qports.git/internal/output"
	"github.com/dysthmia/qports.git/internal/ports/service"
	"github.com/spf13/cobra"
)

func PortsDefaultCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "system",
		Aliases: []string{"sys"},
		Short:   "Display only System ports",
		Args:    cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := service.List()
			if err != nil {
				return err
			}
			entries, err = filterEntries(cmd, entries)
			if err != nil {
				return err
			}
			jsonOutput, err := cmd.Flags().GetBool("json")
			if err != nil {
				return err
			}
			if jsonOutput {
				return output.WriteSystemJSON(cmd.OutOrStdout(), entries)
			}
			return output.WriteSystemTable(cmd.OutOrStdout(), entries)
		},
	}
}
