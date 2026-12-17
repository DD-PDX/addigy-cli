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

var codeOrchAddedEndpoints = []codeOrchEndpoint{
	{
		ID:         "o.devices.assign",
		Method:     "POST",
		Path:       "/o/{organization_id}/devices/assign",
		Summary:    "Assign devices to policies",
		Positional: []string{"organization_id"},
		keywords:   codeOrchKeywords("devices", "assign", "Assign devices to policies", "/o/{organization_id}/devices/assign"),
	},
	{
		ID:         "o.devices.unassign",
		Method:     "POST",
		Path:       "/o/{organization_id}/devices/unassign",
		Summary:    "Unassign devices from policies",
		Positional: []string{"organization_id"},
		keywords:   codeOrchKeywords("devices", "unassign", "Unassign devices from policies", "/o/{organization_id}/devices/unassign"),
	},
	{
		ID:         "o.devices.managed-users",
		Method:     "GET",
		Path:       "/o/{organization_id}/devices/{agent_id}/managed-users",
		Summary:    "List the managed admin accounts of a Mac",
		Positional: []string{"organization_id", "agent_id"},
		keywords:   codeOrchKeywords("devices", "managed-users", "List the managed admin accounts of a Mac", "/o/{organization_id}/devices/{agent_id}/managed-users"),
	},
	{
		ID:         "o.devices.rotate-managed-user-password",
		Method:     "PATCH",
		Path:       "/o/{organization_id}/devices/{agent_id}/managed-users",
		Summary:    "Rotate the password of a managed admin account",
		Positional: []string{"organization_id", "agent_id"},
		keywords:   codeOrchKeywords("devices", "rotate-managed-user-password", "Rotate the password of a managed admin account", "/o/{organization_id}/devices/{agent_id}/managed-users"),
	},
	{
		ID:         "o.devices.reveal-managed-user-password",
		Method:     "GET",
		Path:       "/o/{organization_id}/devices/{agent_id}/managed-users/{account_name}/password",
		Summary:    "Reveals the managed admin password associated with a specific device.",
		Positional: []string{"organization_id", "agent_id", "account_name"},
		keywords:   codeOrchKeywords("devices", "reveal-managed-user-password", "Reveals the managed admin password associated with a specific device.", "/o/{organization_id}/devices/{agent_id}/managed-users/{account_name}/password"),
	},
	{
		ID:         "o.devices.policy-assignments",
		Method:     "GET",
		Path:       "/o/{organization_id}/devices/{agent_id}/policy-assignments",
		Summary:    "List the policies of a device",
		Positional: []string{"organization_id", "agent_id"},
		keywords:   codeOrchKeywords("devices", "policy-assignments", "List the policies of a device", "/o/{organization_id}/devices/{agent_id}/policy-assignments"),
	},
	{
		ID:         "o.devices.tickets",
		Method:     "GET",
		Path:       "/o/{organization_id}/devices/{agent_id}/tickets",
		Summary:    "List a device's tickets",
		Positional: []string{"organization_id", "agent_id"},
		keywords:   codeOrchKeywords("devices", "tickets", "List a device's tickets", "/o/{organization_id}/devices/{agent_id}/tickets"),
	},
	{
		ID:         "o.devices.close-ticket",
		Method:     "PUT",
		Path:       "/o/{organization_id}/devices/{agent_id}/tickets/{ticket_id}/close",
		Summary:    "Close a device's ticket",
		Positional: []string{"organization_id", "agent_id", "ticket_id"},
		keywords:   codeOrchKeywords("devices", "close-ticket", "Close a device's ticket", "/o/{organization_id}/devices/{agent_id}/tickets/{ticket_id}/close"),
	},
	{
		ID:         "o.devices.delete",
		Method:     "DELETE",
		Path:       "/o/{organization_id}/devices/{sn}",
		Summary:    "Remove a device from Addigy",
		Positional: []string{"organization_id", "sn"},
		keywords:   codeOrchKeywords("devices", "delete", "Remove a device from Addigy", "/o/{organization_id}/devices/{sn}"),
	},
	{
		ID:         "o.temp-admins.schedule",
		Method:     "POST",
		Path:       "/o/{organization_id}/temp-admins/devices/{agent_id}/accounts/{account_name}",
		Summary:    "Schedule temporary admin rights for a Mac user",
		Positional: []string{"organization_id", "agent_id", "account_name"},
		keywords:   codeOrchKeywords("temp-admins", "schedule", "Schedule temporary admin rights for a Mac user", "/o/{organization_id}/temp-admins/devices/{agent_id}/accounts/{account_name}"),
	},
	{
		ID:         "o.temp-admins.cancel",
		Method:     "DELETE",
		Path:       "/o/{organization_id}/temp-admins/devices/{agent_id}/accounts/{account_name}",
		Summary:    "Cancel a TempAdmin session for a Mac user",
		Positional: []string{"organization_id", "agent_id", "account_name"},
		keywords:   codeOrchKeywords("temp-admins", "cancel", "Cancel a TempAdmin session for a Mac user", "/o/{organization_id}/temp-admins/devices/{agent_id}/accounts/{account_name}"),
	},
	{
		ID:         "o.tickets.notes",
		Method:     "GET",
		Path:       "/o/{organization_id}/tickets/{ticket_id}/notes",
		Summary:    "List the notes on a ticket",
		Positional: []string{"organization_id", "ticket_id"},
		keywords:   codeOrchKeywords("tickets", "notes", "List the notes on a ticket", "/o/{organization_id}/tickets/{ticket_id}/notes"),
	},
	{
		ID:         "o.tickets.add-note",
		Method:     "POST",
		Path:       "/o/{organization_id}/tickets/{ticket_id}/notes",
		Summary:    "Add a note to a ticket",
		Positional: []string{"organization_id", "ticket_id"},
		keywords:   codeOrchKeywords("tickets", "add-note", "Add a note to a ticket", "/o/{organization_id}/tickets/{ticket_id}/notes"),
	},
	{
		ID:         "o.facts.list",
		Method:     "GET",
		Path:       "/o/{organization_id}/facts",
		Summary:    "List available device facts",
		Positional: []string{"organization_id"},
		keywords:   codeOrchKeywords("facts", "list", "List available device facts", "/o/{organization_id}/facts"),
	},
	{
		ID:         "o.facts.get-custom",
		Method:     "GET",
		Path:       "/o/{organization_id}/facts/custom/{id}",
		Summary:    "Get a custom fact",
		Positional: []string{"organization_id", "id"},
		keywords:   codeOrchKeywords("facts", "get-custom", "Get a custom fact", "/o/{organization_id}/facts/custom/{id}"),
	},
	{
		ID:         "o.facts.custom-usage",
		Method:     "GET",
		Path:       "/o/{organization_id}/facts/custom/{id}/usage",
		Summary:    "Get where a custom fact is used",
		Positional: []string{"organization_id", "id"},
		keywords:   codeOrchKeywords("facts", "custom-usage", "Get where a custom fact is used", "/o/{organization_id}/facts/custom/{id}/usage"),
	},
	{
		ID:         "o.policies.rules",
		Method:     "GET",
		Path:       "/o/{organization_id}/policies/rules/",
		Summary:    "List all automatic policy assignment rules",
		Positional: []string{"organization_id"},
		keywords:   codeOrchKeywords("policies", "rules", "List all automatic policy assignment rules", "/o/{organization_id}/policies/rules/"),
	},
	{
		ID:         "o.policies.assign-os-user",
		Method:     "POST",
		Path:       "/o/{organization_id}/policies/{policy_id}/os-users/{asset_id}",
		Summary:    "Assign an OS user to a policy",
		Positional: []string{"organization_id", "policy_id", "asset_id"},
		keywords:   codeOrchKeywords("policies", "assign-os-user", "Assign an OS user to a policy", "/o/{organization_id}/policies/{policy_id}/os-users/{asset_id}"),
	},
	{
		ID:         "o.policies.unassign-os-user",
		Method:     "DELETE",
		Path:       "/o/{organization_id}/policies/{policy_id}/os-users/{asset_id}",
		Summary:    "Unassign an OS user from a policy",
		Positional: []string{"organization_id", "policy_id", "asset_id"},
		keywords:   codeOrchKeywords("policies", "unassign-os-user", "Unassign an OS user from a policy", "/o/{organization_id}/policies/{policy_id}/os-users/{asset_id}"),
	},
	{
		ID:         "o.policies.assign-smart-software",
		Method:     "POST",
		Path:       "/o/{organization_id}/policies/{policy_id}/smart-software/{asset_id}",
		Summary:    "Assign a Smart Software version to a policy",
		Positional: []string{"organization_id", "policy_id", "asset_id"},
		keywords:   codeOrchKeywords("policies", "assign-smart-software", "Assign a Smart Software version to a policy", "/o/{organization_id}/policies/{policy_id}/smart-software/{asset_id}"),
	},
	{
		ID:         "o.policies.unassign-smart-software",
		Method:     "DELETE",
		Path:       "/o/{organization_id}/policies/{policy_id}/smart-software/{asset_id}",
		Summary:    "Unassign a Smart Software version from a policy",
		Positional: []string{"organization_id", "policy_id", "asset_id"},
		keywords:   codeOrchKeywords("policies", "unassign-smart-software", "Unassign a Smart Software version from a policy", "/o/{organization_id}/policies/{policy_id}/smart-software/{asset_id}"),
	},
	{
		ID:         "o.policies.prebuilt-apps.create",
		Method:     "POST",
		Path:       "/o/{organization_id}/policies/prebuilt-apps/configurations",
		Summary:    "Add a Prebuilt App to a policy",
		Positional: []string{"organization_id"},
		keywords:   codeOrchKeywords("policies", "create", "Add a Prebuilt App to a policy", "/o/{organization_id}/policies/prebuilt-apps/configurations"),
	},
	{
		ID:         "o.policies.prebuilt-apps.get",
		Method:     "GET",
		Path:       "/o/{organization_id}/policies/prebuilt-apps/configurations/{id}",
		Summary:    "Get one Prebuilt App configuration",
		Positional: []string{"organization_id", "id"},
		keywords:   codeOrchKeywords("policies", "get", "Get one Prebuilt App configuration", "/o/{organization_id}/policies/prebuilt-apps/configurations/{id}"),
	},
	{
		ID:         "o.policies.prebuilt-apps.update",
		Method:     "PUT",
		Path:       "/o/{organization_id}/policies/prebuilt-apps/configurations/{id}",
		Summary:    "Update a Prebuilt App configuration",
		Positional: []string{"organization_id", "id"},
		keywords:   codeOrchKeywords("policies", "update", "Update a Prebuilt App configuration", "/o/{organization_id}/policies/prebuilt-apps/configurations/{id}"),
	},
	{
		ID:         "o.policies.prebuilt-apps.delete",
		Method:     "DELETE",
		Path:       "/o/{organization_id}/policies/prebuilt-apps/configurations/{id}",
		Summary:    "Remove a Prebuilt App from a policy",
		Positional: []string{"organization_id", "id"},
		keywords:   codeOrchKeywords("policies", "delete", "Remove a Prebuilt App from a policy", "/o/{organization_id}/policies/prebuilt-apps/configurations/{id}"),
	},
	{
		ID:         "oa.policies.prebuilt-apps-query",
		Method:     "POST",
		Path:       "/oa/policies/prebuilt-apps/configurations/query",
		Summary:    "List the catalog apps assigned to policies",
		Positional: []string{},
		keywords:   codeOrchKeywords("policies", "prebuilt-apps-query", "List the catalog apps assigned to policies", "/oa/policies/prebuilt-apps/configurations/query"),
	},
	{
		ID:         "o.os-users.delete",
		Method:     "DELETE",
		Path:       "/o/{organization_id}/os-users/{asset_id}",
		Summary:    "Delete an OS user",
		Positional: []string{"organization_id", "asset_id"},
		keywords:   codeOrchKeywords("os-users", "delete", "Delete an OS user", "/o/{organization_id}/os-users/{asset_id}"),
	},
}
