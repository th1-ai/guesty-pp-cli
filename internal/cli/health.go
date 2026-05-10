// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"
	"time"

	"guesty-pp-cli/internal/store"

	"github.com/spf13/cobra"
)

// health is an insight command. It reports per-resource sync recency from the
// store using GROUP BY-style aggregation so you can see at a glance what is
// stale, what is current, and what last errored.
func newHealthCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "health",
		Short: "Sync health: per-resource freshness and last error (insight)",
		Long: `Reads sync_state from the local mirror and reports last_run, row_count, and
last_error for each tracked resource. Pure local query — no API calls.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.Open("")
			if err != nil {
				return err
			}
			defer st.Close()

			states, err := st.AllSyncStatus()
			if err != nil {
				return err
			}

			type entry struct {
				Resource  string `json:"resource"`
				AgeSecs   int64  `json:"age_seconds"`
				RowCount  int    `json:"row_count"`
				LastError string `json:"last_error,omitempty"`
			}
			now := time.Now()
			out := []entry{}
			for _, s := range states {
				out = append(out, entry{
					Resource:  s.Resource,
					AgeSecs:   int64(now.Sub(s.LastRun).Seconds()),
					RowCount:  s.RowCount,
					LastError: s.LastError,
				})
			}

			if flags.asJSON || flags.agent {
				return writeJSON(cmd.OutOrStdout(), out)
			}
			if len(out) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "no sync history yet — run 'guesty-pp-cli sync'")
				return nil
			}
			for _, e := range out {
				fmt.Fprintf(cmd.OutOrStdout(), "%-15s rows=%d age=%s err=%q\n",
					e.Resource, e.RowCount, time.Duration(e.AgeSecs)*time.Second, e.LastError)
			}
			return nil
		},
	}
}
