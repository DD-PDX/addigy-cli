// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package mcp

import "testing"

// TestCodeOrchEndpointIDsUnique guards the hand-added registry: an id that
// collides with a generated one would make addigy_execute pick the first match.
func TestCodeOrchEndpointIDsUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, ep := range codeOrchEndpoints {
		if seen[ep.ID] {
			t.Errorf("duplicate code-orchestration endpoint id %q", ep.ID)
		}
		seen[ep.ID] = true
	}
	for id := range codeOrchDeleteWithBody {
		if !seen[id] {
			t.Errorf("codeOrchDeleteWithBody names unknown endpoint %q", id)
		}
	}
	for id := range codeOrchBodyQueryKeys {
		if !seen[id] {
			t.Errorf("codeOrchBodyQueryKeys names unknown endpoint %q", id)
		}
	}
}
