// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"

	"guesty-pp-cli/internal/store"

	"github.com/spf13/cobra"
)

// stats is an insight command: it aggregates the local mirror with COUNT and
// GROUP BY style queries and returns derived numbers the raw API never gives
// you in one call.
func newStatsCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Aggregate counts across the local mirror (COUNT/GROUP BY)",
		Long: `Reports row counts per resource (properties, contacts, integrations) and
the most-recent sync timestamp. Sourced entirely from the local SQLite mirror —
no API calls. Useful for monitoring drift between local and remote.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.Open("")
			if err != nil {
				return err
			}
			defer st.Close()

			counts, err := st.CountByResource()
			if err != nil {
				return err
			}

			// SUM total across resources from the per-resource COUNT.
			total := 0
			for _, n := range counts {
				total += n
			}

			// GROUP BY resource on sync_state to attach last-run age.
			ages := map[string]int64{}
			states, err := st.AllSyncStatus()
			if err != nil {
				return err
			}
			for _, s := range states {
				ages[s.Resource] = s.LastRun.Unix()
			}

			out := struct {
				Total     int              `json:"total_rows"`
				PerType   map[string]int   `json:"rows_by_resource"`
				LastSync  map[string]int64 `json:"last_sync_unix"`
			}{Total: total, PerType: counts, LastSync: ages}

			if flags.asJSON || flags.agent {
				return writeJSON(cmd.OutOrStdout(), out)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Total rows: %d\n", total)
			for k, v := range counts {
				fmt.Fprintf(cmd.OutOrStdout(), "  %-15s %d\n", k, v)
			}
			return nil
		},
	}
}
