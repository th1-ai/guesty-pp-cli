// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"guesty-pp-cli/internal/store"

	"github.com/spf13/cobra"
)

func newSearchCmd(flags *rootFlags) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Full-text search across the local mirror (FTS5)",
		Long: `Runs an FTS5 MATCH query against the local SQLite mirror populated by
'sync'. Matches every resource (properties, contacts, integrations) and
returns id + title + a highlighted snippet.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.Open("")
			if err != nil {
				return err
			}
			defer st.Close()

			hits, err := st.SearchAll(args[0], limit)
			if err != nil {
				return err
			}
			if flags.asJSON || flags.agent {
				return writeJSON(cmd.OutOrStdout(), hits)
			}
			if len(hits) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "no results")
				return nil
			}
			for _, h := range hits {
				fmt.Fprintf(cmd.OutOrStdout(), "[%s] %s — %s\n  %s\n", h.Resource, h.ID, h.Title, h.Snippet)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "Max results to return")
	return cmd
}
