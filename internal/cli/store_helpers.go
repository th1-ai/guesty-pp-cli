// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"io"
)

// writeJSON encodes v as indented JSON to w. Used by sync/search/export and
// the workflow/insight commands when --json or --agent is set.
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
