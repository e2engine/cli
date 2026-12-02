package main

import (
	"github.com/spf13/cobra"

	"github.com/e2engine/cli/internal/command/internalrunner"
)

func newInternalRunnerCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:    "internal-runner",
		Hidden: true,
		Args:   cobra.NoArgs,

		RunE: func(cmd *cobra.Command, _ []string) error {
			listenInterface, err := cmd.Flags().GetString("listen-interface")
			if err != nil {
				return err
			}

			hostValues, err := cmd.Flags().GetStringArray("host")
			if err != nil {
				return err
			}

			hosts, err := parseHostMappings(hostValues)
			if err != nil {
				return err
			}

			return internalrunner.Run(
				cmd.Context(),
				listenInterface,
				hosts,
			)
		},
	}

	cmd.PersistentFlags().String(
		"listen-interface",
		"",
		"Override the E2Engine listening interface for this run",
	)

	cmd.PersistentFlags().StringArray(
		"host",
		nil,
		"Map an outgoing hostname to another host (repeatable: --host name=address)",
	)

	return cmd
}
