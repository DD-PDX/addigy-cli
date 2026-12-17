// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

// scripts endpoints missing from the generated tree, transcribed from Addigy's
// live v2 spec (api.addigy.com/api/v2/documentation/godoc_swagger.json) on
// 2026-12-16. See endpoint_defs.go for how these become commands.
func init() {
	registerEndpointDefs(scriptsEndpointDefs, map[string]string{
		"oa community":         "Browse Addigy Community scripts and facts",
		"oa community facts":   "Browse Addigy Community facts",
		"oa community scripts": "Browse Addigy Community scripts",
	})
}

var scriptsEndpointDefs = []endpointDef{
	{
		Parent:   []string{"o", "scripts"},
		Name:     "create",
		Short:    "Create saved scripts in the script library",
		Long:     "Creates one or more saved scripts in the organization's script library. Creating a\nscript does not run it. Permission Required: Create Scripts.\n\nEndpoint: POST /o/{organization_id}/scripts (operationId CreateScripts).",
		Example:  "  addigy-cli o scripts create <organization_id> --commands '{}' --dry-run",
		Endpoint: "o.scripts.create",
		Method:   "POST",
		Path:     "/o/{organization_id}/scripts",
		Args:     []string{"organization_id"},
		Body: []epParam{
			{Flag: "commands", Key: "commands", Kind: epJSON, Required: true, Help: "Saved scripts to create"},
		},
	},
	{
		Parent:   []string{"o", "scripts"},
		Name:     "update",
		Short:    "Update a saved script in the script library",
		Long:     "Updates a saved script in the organization's script library. Send the full script,\nincluding the complete text. Permission Required: Edit Scripts.\n\nEndpoint: PUT /o/{organization_id}/scripts (operationId UpdateScript).",
		Example:  "  addigy-cli o scripts update <organization_id> --categories id1,id2 --id <id> --name <name> --text <text> --dry-run",
		Endpoint: "o.scripts.update",
		Method:   "PUT",
		Path:     "/o/{organization_id}/scripts",
		Args:     []string{"organization_id"},
		Body: []epParam{
			{Flag: "categories", Key: "categories", Kind: epList, Required: true, Help: "Categories of the script"},
			{Flag: "description", Key: "description", Kind: epString, Help: "Description of the script"},
			{Flag: "id", Key: "id", Kind: epString, Required: true, Help: "ID of the saved script"},
			{Flag: "name", Key: "name", Kind: epString, Required: true, Help: "Script name"},
			{Flag: "text", Key: "text", Kind: epString, Required: true, Help: "Script text, trimmed of leading and trailing whitespace"},
		},
	},
	{
		Parent:   []string{"oa", "community", "scripts"},
		Name:     "query",
		Short:    "Search Addigy Community scripts",
		Long:     "Searches or lists the scripts that Addigy users share in the Addigy Community, by text,\nID or author. Disabled scripts are excluded.\n\nEndpoint: POST /oa/community/scripts/query (operationId GetCommunityScripts).",
		Example:  "  addigy-cli oa community scripts query",
		Endpoint: "oa.community.scripts.query",
		Method:   "POST",
		Path:     "/oa/community/scripts/query",
		Body: []epParam{
			{Flag: "page", Key: "page", Kind: epInt, Required: true, Default: "1", Help: "Page to return, starting at 1"},
			{Flag: "per-page", Key: "per_page", Kind: epInt, Required: true, Default: "100", Help: "Number of items per page, from 1 to 100"},
			{Flag: "query", Key: "query", Kind: epJSON, Help: "Search text and filters"},
			{Flag: "sort-direction", Key: "sort_direction", Kind: epString, Required: true, Default: "asc", Help: "Sort direction"},
			{Flag: "sort-fields", Key: "sort_fields", Kind: epList, Help: "Fields to sort by, for example `name`, `number_of_copies` or `published_date`"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "community", "scripts"},
		Name:     "featured",
		Short:    "List featured Addigy Community scripts",
		Long:     "Lists the featured scripts that Addigy users share in the Addigy Community, in four\nlists: most copied, newest, highest rated and most voted.\n\nEndpoint: GET /oa/community/scripts/featured (operationId GetFeaturedCommunityScripts).",
		Example:  "  addigy-cli oa community scripts featured",
		Endpoint: "oa.community.scripts.featured",
		Method:   "GET",
		Path:     "/oa/community/scripts/featured",
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "community", "scripts"},
		Name:     "get",
		Short:    "Get one Addigy Community script",
		Long:     "Returns one community script by ID. A community script is a script that Addigy users\nshare in the Addigy Community.\n\nPass the `_id` field from `oa community scripts query` or `featured`. The item\nidentifier fields return HTTP 500 (verified 2026-12-17).\n\nEndpoint: GET /oa/community/scripts/{id} (operationId GetCommunityScript).",
		Example:  "  addigy-cli oa community scripts get <id>",
		Endpoint: "oa.community.scripts.get",
		Method:   "GET",
		Path:     "/oa/community/scripts/{id}",
		Args:     []string{"id"},
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "community", "facts"},
		Name:     "query",
		Short:    "Search Addigy Community facts",
		Long:     "Searches or lists the custom device facts that Addigy users share in the Addigy\nCommunity, by text, ID or author. Disabled facts are excluded.\n\nEndpoint: POST /oa/community/facts/query (operationId GetCommunityFacts).",
		Example:  "  addigy-cli oa community facts query",
		Endpoint: "oa.community.facts.query",
		Method:   "POST",
		Path:     "/oa/community/facts/query",
		Body: []epParam{
			{Flag: "page", Key: "page", Kind: epInt, Required: true, Default: "1", Help: "Page to return, starting at 1"},
			{Flag: "per-page", Key: "per_page", Kind: epInt, Required: true, Default: "100", Help: "Number of items per page, from 1 to 100"},
			{Flag: "query", Key: "query", Kind: epJSON, Help: "Search text and filters"},
			{Flag: "sort-direction", Key: "sort_direction", Kind: epString, Required: true, Default: "asc", Help: "Sort direction"},
			{Flag: "sort-fields", Key: "sort_fields", Kind: epList, Help: "Fields to sort by, for example `name`, `number_of_copies` or `published_date`"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "community", "facts"},
		Name:     "featured",
		Short:    "List featured Addigy Community facts",
		Long:     "Lists the featured custom device facts that Addigy users share in the Addigy Community,\nin four lists: most copied, newest, highest rated and most voted.\n\nEndpoint: GET /oa/community/facts/featured (operationId GetFeaturedCommunityFacts).",
		Example:  "  addigy-cli oa community facts featured",
		Endpoint: "oa.community.facts.featured",
		Method:   "GET",
		Path:     "/oa/community/facts/featured",
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "community", "facts"},
		Name:     "get",
		Short:    "Get one Addigy Community fact",
		Long:     "Returns one community fact by ID. A community fact is a custom device fact that Addigy\nusers share in the Addigy Community.\n\nPass the `_id` field from `oa community facts query` or `featured`. The item identifier\nfields return HTTP 500 (verified 2026-12-17).\n\nEndpoint: GET /oa/community/facts/{id} (operationId GetCommunityFact).",
		Example:  "  addigy-cli oa community facts get <id>",
		Endpoint: "oa.community.facts.get",
		Method:   "GET",
		Path:     "/oa/community/facts/{id}",
		Args:     []string{"id"},
		ReadOnly: true,
	},
}
