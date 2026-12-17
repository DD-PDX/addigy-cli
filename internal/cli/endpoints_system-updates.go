// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

// system-updates endpoints missing from the generated tree, transcribed from Addigy's
// live v2 spec (api.addigy.com/api/v2/documentation/godoc_swagger.json) on
// 2026-12-16. See endpoint_defs.go for how these become commands.
func init() {
	registerEndpointDefs(systemUpdatesEndpointDefs, map[string]string{
		"o ddm": "Declarative Device Management status",
	})
}

var systemUpdatesEndpointDefs = []endpointDef{
	{
		Parent:   []string{"system-updates"},
		Name:     "installed-ddm",
		Short:    "Get the OS updates a device installed through DDM",
		Long:     "Returns the OS updates a device installed through DDM, newest first, with one entry per\nOS build. If neither `from` nor `to` is set, returns the full history. Permission\nRequired: View System Updates Settings.\n\nEndpoint: GET /system-updates/installed/ddm (operationId GetDeviceInstalledDdmSystemUpdates).",
		Example:  "  addigy-cli system-updates installed-ddm --device-uuid <device_uuid>",
		Endpoint: "system-updates.installed-ddm",
		Method:   "GET",
		Path:     "/system-updates/installed/ddm",
		Query: []epParam{
			{Flag: "device-uuid", Key: "device_uuid", Kind: epString, Required: true, Help: "UDID of the device"},
			{Flag: "from", Key: "from", Kind: epString, Help: "Only return updates installed at or after this RFC3339 timestamp, for example 2026-03-15T19:02:31..."},
			{Flag: "to", Key: "to", Kind: epString, Help: "Only return updates installed at or before this RFC3339 timestamp, for example 2026-06-15T19:02:3..."},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"system-updates"},
		Name:     "device-updates",
		Short:    "Get the OS updates Apple offers a device",
		Long:     "Returns the OS updates and Rapid Security Responses that the Apple software catalog\noffers a device, newer than its current OS version. Permission Required: View Devices.\n\nEndpoint: GET /system-updates/updates (operationId GetDeviceOsUpdates).",
		Example:  "  addigy-cli system-updates device-updates --agent-id <agent_id>",
		Endpoint: "system-updates.device-updates",
		Method:   "GET",
		Path:     "/system-updates/updates",
		Query: []epParam{
			{Flag: "agent-id", Key: "agent_id", Kind: epString, Required: true, Help: "Addigy agent ID of the device"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"system-updates"},
		Name:     "catalog",
		Short:    "Get all OS updates in the Apple catalog",
		Long:     "Returns all available OS updates for macOS, iOS and iPadOS from the Apple software\ncatalog, with the hardware models each one supports. Requires only a valid API key.\n\nEndpoint: GET /system-updates/updates/available (operationId GetAvailableOsUpdates).",
		Example:  "  addigy-cli system-updates catalog",
		Endpoint: "system-updates.catalog",
		Method:   "GET",
		Path:     "/system-updates/updates/available",
		ReadOnly: true,
	},
	{
		Parent:   []string{"o", "ddm-updates"},
		Name:     "effective-setting",
		Short:    "Get the software update setting that applies to a device",
		Long:     "Returns the policy whose software update setting governs DDM updates for a device's OS.\nPermission Required: View Devices.\n\nEndpoint: GET /o/{organization_id}/ddm-updates/devices/effective-setting (operationId GetDeviceEffectiveSoftwareUpdateSetting).",
		Example:  "  addigy-cli o ddm-updates effective-setting <organization_id> --agent-id <agent_id> --os-type <os_type>",
		Endpoint: "o.ddm-updates.effective-setting",
		Method:   "GET",
		Path:     "/o/{organization_id}/ddm-updates/devices/effective-setting",
		Args:     []string{"organization_id"},
		Query: []epParam{
			{Flag: "agent-id", Key: "agent_id", Kind: epString, Required: true, Help: "Addigy agent ID of the device"},
			{Flag: "os-type", Key: "os_type", Kind: epString, Required: true, Help: "One of macOS, iOS, iPadOS, tvOS (case-sensitive)"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"o", "ddm-updates"},
		Name:     "pending-updates",
		Short:    "Get the pending DDM software updates of devices",
		Long:     "Returns the pending software update that each device reports in its declarative device\nmanagement status report. The response is keyed by device UDID. Devices with no pending\nupdate are omitted. Permission Required: View Devices.\n\nEndpoint: POST /o/{organization_id}/ddm-updates/devices/status/pending-updates (operationId GetDevicesPendingUpdates).",
		Example:  "  addigy-cli o ddm-updates pending-updates <organization_id> --device-uuids id1,id2",
		Endpoint: "o.ddm-updates.pending-updates",
		Method:   "POST",
		Path:     "/o/{organization_id}/ddm-updates/devices/status/pending-updates",
		Args:     []string{"organization_id"},
		Body: []epParam{
			{Flag: "device-uuids", Key: "device_uuids", Kind: epList, Required: true, Help: "UDIDs of the devices to check"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"o", "ddm"},
		Name:     "device-statuses",
		Short:    "Get the DDM status reports of devices",
		Long:     "Returns the Declarative Device Management (DDM) status reports of the organization's\ndevices. Permission Required: View Devices.\n\nEndpoint: POST /o/{organization_id}/ddm/devices/statuses (operationId GetDeviceStatuses).",
		Example:  "  addigy-cli o ddm device-statuses <organization_id>",
		Endpoint: "o.ddm.device-statuses",
		Method:   "POST",
		Path:     "/o/{organization_id}/ddm/devices/statuses",
		Args:     []string{"organization_id"},
		Body: []epParam{
			{Flag: "after", Key: "after", Kind: epString, Help: "Cursor for the next page, from the `X-Next-After` header of the previous response"},
			{Flag: "include-user-channel", Key: "includeUserChannel", Kind: epBool, Help: "Whether to also return user-channel entries, which have a `user_id`"},
			{Flag: "limit", Key: "limit", Kind: epInt, Help: "Maximum number of status reports per page, 1 to 2000"},
			{Flag: "policy-ids", Key: "policyIds", Kind: epList, Help: "Policy IDs whose devices to return"},
			{Flag: "statuses", Key: "statuses", Kind: epList, Help: "Status sections to include, such as `device` or `softwareUpdate`"},
			{Flag: "udids", Key: "udids", Kind: epList, Help: "UDIDs of the devices to return"},
		},
		ReadOnly: true,
	},
}
