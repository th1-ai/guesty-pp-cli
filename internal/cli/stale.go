// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"
	"time"

	"guesty-pp-cli/internal/store"

	"github.com/spf13/cobra"
)

// stale is a workflow command. It uses the local store to find rows whose
// synced_at is older than --days and prints their IDs so you can refresh
// or diff them. Demonstrates store-backed compound logic the raw API can't
// answer in one call.
func newStaleCmd(flags *rootFlags) *cobra.Command {
	var resource string
	var days int
	cmd := &cobra.Command{
		Use:   "stale",
		Short: "List locally cached rows older than --days (workflow)",
		Long: `Queries the local SQLite mirror for rows whose synced_at is older than the
--days cutoff. Pair with 'sync --only <resource>' to refresh just the stale
ids without re-pulling everything.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.Open("")
			if err != nil {
				return err
			}
			defer st.Close()

			ids, err := st.StaleRows(resource, time.Duration(days)*24*time.Hour)
			if err != nil {
				return err
			}

			if flags.asJSON || flags.agent {
				return writeJSON(cmd.OutOrStdout(), map[string]any{
					"resource": resource,
					"days":     days,
					"count":    len(ids),
					"ids":      ids,
				})
			}
			if len(ids) == 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "no %s rows older than %d days\n", resource, days)
				return nil
			}
			for _, id := range ids {
				fmt.Fprintln(cmd.OutOrStdout(), id)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&resource, "resource", "properties", "Which resource to check (properties|contacts|integrations)")
	cmd.Flags().IntVar(&days, "days", 7, "Stale threshold in days")
	return cmd
}
