// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"
	"os"

	"guesty-pp-cli/internal/store"

	"github.com/spf13/cobra"
)

func newExportCmd(flags *rootFlags) *cobra.Command {
	var resource, output string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Dump a synced resource to JSONL",
		Long: `Streams every row of a domain table from the local SQLite mirror as JSONL
to stdout (or to --output). Pair with 'sync' to take periodic snapshots, then
diff or replay them downstream.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.Open("")
			if err != nil {
				return err
			}
			defer st.Close()

			out := os.Stdout
			if output != "" {
				f, err := os.Create(output)
				if err != nil {
					return err
				}
				defer f.Close()
				out = f
			}

			n, err := st.ExportJSONL(resource, out)
			if err != nil {
				return err
			}
			if !flags.quiet {
				fmt.Fprintf(cmd.ErrOrStderr(), "exported %d rows from %s\n", n, resource)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&resource, "resource", "properties", "Which resource to export (properties|contacts|integrations)")
	cmd.Flags().StringVar(&output, "output", "", "Output file (default stdout)")
	return cmd
}
