// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

// facts endpoints missing from the generated tree, transcribed from Addigy's
// live v2 spec (api.addigy.com/api/v2/documentation/godoc_swagger.json) on
// 2026-12-16. See endpoint_defs.go for how these become commands.
func init() {
	registerEndpointDefs(factsEndpointDefs, map[string]string{})
}

var factsEndpointDefs = []endpointDef{
	{
		Parent:   []string{"o", "facts"},
		Name:     "list",
		Short:    "List available device facts",
		Long:     "Lists every device fact the organization can read: built-in Addigy facts, custom facts,\nand Watchman Monitoring and Addigy Shield facts when those integrations are enabled.\nAddigy Shield facts also require the Addigy Shield feature.\n\nEndpoint: GET /o/{organization_id}/facts (operationId GetAvailableFacts).",
		Example:  "  addigy-cli o facts list <organization_id>",
		Endpoint: "o.facts.list",
		Method:   "GET",
		Path:     "/o/{organization_id}/facts",
		Args:     []string{"organization_id"},
		ReadOnly: true,
	},
	{
		Parent:   []string{"o", "facts"},
		Name:     "get-custom",
		Short:    "Get a custom fact",
		Long:     "Returns one custom fact by ID, with its script for each OS. Permission Required: View\nCustom Facts.\n\nEndpoint: GET /o/{organization_id}/facts/custom/{id} (operationId GetCustomFact).",
		Example:  "  addigy-cli o facts get-custom <organization_id> <id>",
		Endpoint: "o.facts.get-custom",
		Method:   "GET",
		Path:     "/o/{organization_id}/facts/custom/{id}",
		Args:     []string{"organization_id", "id"},
		ReadOnly: true,
	},
	{
		Parent:   []string{"o", "facts"},
		Name:     "custom-usage",
		Short:    "Get where a custom fact is used",
		Long:     "Returns where a custom fact is used: its policies and their child policies, and the\nmonitoring items, scheduled reports, integrations and saved device table configurations\nthat read it. Permission Required: View Custom Facts.\n\nEndpoint: GET /o/{organization_id}/facts/custom/{id}/usage (operationId GetCustomFactUsage).",
		Example:  "  addigy-cli o facts custom-usage <organization_id> <id>",
		Endpoint: "o.facts.custom-usage",
		Method:   "GET",
		Path:     "/o/{organization_id}/facts/custom/{id}/usage",
		Args:     []string{"organization_id", "id"},
		ReadOnly: true,
	},
}
