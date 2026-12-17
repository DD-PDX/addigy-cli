// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package mcp

// Hand-added endpoints (see internal/cli/endpoint_defs.go), registered for
// addigy_search / addigy_execute. Kept out of code_orch.go so the generated
// registry stays untouched.
func init() {
	codeOrchEndpoints = append(codeOrchEndpoints, codeOrchAddedEndpoints...)
}

// codeOrchDeleteWithBody lists DELETE endpoints that take a JSON body rather
// than query params.
var codeOrchDeleteWithBody = map[string]bool{}

// codeOrchBodyQueryKeys lists body-method endpoints (PUT/POST/PATCH) that also
// take query params; the named params are sent in the query string.
var codeOrchBodyQueryKeys = map[string][]string{}

var codeOrchAddedEndpoints = []codeOrchEndpoint{}
