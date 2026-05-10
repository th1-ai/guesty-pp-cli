// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"
	"os"
	"time"

	"guesty-pp-cli/internal/store"
)

// CacheReport is the agent-consumable freshness surface emitted by doctor's
// cache section. Each entry maps to one row of sync_state in the local store.
type CacheReport struct {
	Path          string                  `json:"path"`
	SchemaVersion int                     `json:"schema_version"`
	Resources     []CacheResourceFreshness `json:"resources"`
}

type CacheResourceFreshness struct {
	Resource string `json:"resource"`
	RowCount int    `json:"row_count"`
	AgeSecs  int64  `json:"age_seconds"`
	Stale    bool   `json:"stale"`
	Error    string `json:"error,omitempty"`
}

// collectCacheReport opens the local mirror and returns its current freshness
// state. Used by 'doctor' to surface schema gating + per-resource staleness
// without exposing raw SQL to the operator.
func collectCacheReport() (*CacheReport, error) {
	st, err := store.Open("")
	if err != nil {
		return nil, err
	}
	defer st.Close()

	states, err := st.AllSyncStatus()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	staleAfter := 24 * time.Hour
	report := &CacheReport{
		Path:          st.Path,
		SchemaVersion: store.StoreSchemaVersion,
	}
	for _, s := range states {
		report.Resources = append(report.Resources, CacheResourceFreshness{
			Resource: s.Resource,
			RowCount: s.RowCount,
			AgeSecs:  int64(now.Sub(s.LastRun).Seconds()),
			Stale:    now.Sub(s.LastRun) > staleAfter,
			Error:    s.LastError,
		})
	}
	return report, nil
}

// renderCacheReport prints a human-readable cache section for the doctor
// command. JSON-mode callers use the CacheReport struct directly.
func renderCacheReport(r *CacheReport) {
	fmt.Fprintf(os.Stdout, "  Cache: %s (schema v%d)\n", r.Path, r.SchemaVersion)
	if len(r.Resources) == 0 {
		fmt.Fprintln(os.Stdout, "    no sync history yet — run 'guesty-pp-cli sync'")
		return
	}
	for _, res := range r.Resources {
		state := "fresh"
		if res.Stale {
			state = "STALE"
		}
		fmt.Fprintf(os.Stdout, "    %-15s rows=%d age=%s %s %s\n",
			res.Resource, res.RowCount, time.Duration(res.AgeSecs)*time.Second, state, res.Error)
	}
}
