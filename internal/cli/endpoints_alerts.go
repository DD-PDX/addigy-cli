// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

// alerts endpoints missing from the generated tree, transcribed from Addigy's
// live v2 spec (api.addigy.com/api/v2/documentation/godoc_swagger.json) on
// 2026-12-16. See endpoint_defs.go for how these become commands.
func init() {
	registerEndpointDefs(alertsEndpointDefs, map[string]string{
		"oa alerts":       "Received alert statistics",
		"oa alerts stats": "Count received alerts by level, name, status, remediation or user",
	})
}

var alertsEndpointDefs = []endpointDef{
	{
		Parent:   []string{"oa", "alerts", "stats"},
		Name:     "levels",
		Short:    "Count received alerts by level",
		Long:     "Counts the alerts that devices raised from monitoring items, grouped by level: `warning`\nor `critical`.\n\nEndpoint: POST /oa/alerts/stats/levels/query (operationId GetReceivedAlertLevelsStats).",
		Example:  "  addigy-cli oa alerts stats levels",
		Endpoint: "oa.alerts.stats.levels",
		Method:   "POST",
		Path:     "/oa/alerts/stats/levels/query",
		Body: []epParam{
			{Flag: "agent-ids", Key: "agent_ids", Kind: epList, Help: "Return only alerts raised on these devices, by Addigy agent ID"},
			{Flag: "category", Key: "category", Kind: epString, Help: "Return only alerts in this monitoring item category"},
			{Flag: "end-date", Key: "end_date", Kind: epString, Help: "End of the date range, as `YYYY-MM-DD`"},
			{Flag: "ids", Key: "ids", Kind: epList, Help: "Return only these received alert IDs"},
			{Flag: "name-contains", Key: "name_contains", Kind: epString, Help: "Case-insensitive regular expression that the alert name must match"},
			{Flag: "remediation-status", Key: "remediation_status", Kind: epString, Help: "Return only alerts whose automatic remediation is in this state"},
			{Flag: "start-date", Key: "start_date", Kind: epString, Help: "Start of the date range, as `YYYY-MM-DD`"},
			{Flag: "statuses", Key: "statuses", Kind: epList, Help: "Return only alerts in these statuses"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "alerts", "stats"},
		Name:     "names",
		Short:    "Count received alerts per monitoring item",
		Long:     "Counts the alerts that devices raised, grouped by monitoring item, with the total and\nresolved counts.\n\nEndpoint: POST /oa/alerts/stats/names/query (operationId GetReceivedAlertNamesStats).",
		Example:  "  addigy-cli oa alerts stats names",
		Endpoint: "oa.alerts.stats.names",
		Method:   "POST",
		Path:     "/oa/alerts/stats/names/query",
		Body: []epParam{
			{Flag: "agent-ids", Key: "agent_ids", Kind: epList, Help: "Return only alerts raised on these devices, by Addigy agent ID"},
			{Flag: "category", Key: "category", Kind: epString, Help: "Return only alerts in this monitoring item category"},
			{Flag: "end-date", Key: "end_date", Kind: epString, Help: "End of the date range, as `YYYY-MM-DD`"},
			{Flag: "ids", Key: "ids", Kind: epList, Help: "Return only these received alert IDs"},
			{Flag: "name-contains", Key: "name_contains", Kind: epString, Help: "Case-insensitive regular expression that the alert name must match"},
			{Flag: "remediation-status", Key: "remediation_status", Kind: epString, Help: "Return only alerts whose automatic remediation is in this state"},
			{Flag: "start-date", Key: "start_date", Kind: epString, Help: "Start of the date range, as `YYYY-MM-DD`"},
			{Flag: "statuses", Key: "statuses", Kind: epList, Help: "Return only alerts in these statuses"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "alerts", "stats"},
		Name:     "remediations",
		Short:    "Count received alerts by remediation result",
		Long:     "Counts the alerts that devices raised, grouped by remediation result: `Done` or\n`Failed`. Alerts without remediation, or with a `Pending` remediation, are excluded.\n\nEndpoint: POST /oa/alerts/stats/remediations/query (operationId GetReceivedAlertRemediationStats).",
		Example:  "  addigy-cli oa alerts stats remediations",
		Endpoint: "oa.alerts.stats.remediations",
		Method:   "POST",
		Path:     "/oa/alerts/stats/remediations/query",
		Body: []epParam{
			{Flag: "agent-ids", Key: "agent_ids", Kind: epList, Help: "Return only alerts raised on these devices, by Addigy agent ID"},
			{Flag: "category", Key: "category", Kind: epString, Help: "Return only alerts in this monitoring item category"},
			{Flag: "end-date", Key: "end_date", Kind: epString, Help: "End of the date range, as `YYYY-MM-DD`"},
			{Flag: "ids", Key: "ids", Kind: epList, Help: "Return only these received alert IDs"},
			{Flag: "name-contains", Key: "name_contains", Kind: epString, Help: "Case-insensitive regular expression that the alert name must match"},
			{Flag: "remediation-status", Key: "remediation_status", Kind: epString, Help: "Return only alerts whose automatic remediation is in this state"},
			{Flag: "start-date", Key: "start_date", Kind: epString, Help: "Start of the date range, as `YYYY-MM-DD`"},
			{Flag: "statuses", Key: "statuses", Kind: epList, Help: "Return only alerts in these statuses"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "alerts", "stats"},
		Name:     "statuses",
		Short:    "Count received alerts by status",
		Long:     "Counts the alerts that devices raised, grouped by status, with the average time in\nseconds to acknowledge and to resolve them.\n\nEndpoint: POST /oa/alerts/stats/statuses/query (operationId GetReceivedAlertStatusesStats).",
		Example:  "  addigy-cli oa alerts stats statuses",
		Endpoint: "oa.alerts.stats.statuses",
		Method:   "POST",
		Path:     "/oa/alerts/stats/statuses/query",
		Body: []epParam{
			{Flag: "agent-ids", Key: "agent_ids", Kind: epList, Help: "Return only alerts raised on these devices, by Addigy agent ID"},
			{Flag: "category", Key: "category", Kind: epString, Help: "Return only alerts in this monitoring item category"},
			{Flag: "end-date", Key: "end_date", Kind: epString, Help: "End of the date range, as `YYYY-MM-DD`"},
			{Flag: "ids", Key: "ids", Kind: epList, Help: "Return only these received alert IDs"},
			{Flag: "name-contains", Key: "name_contains", Kind: epString, Help: "Case-insensitive regular expression that the alert name must match"},
			{Flag: "remediation-status", Key: "remediation_status", Kind: epString, Help: "Return only alerts whose automatic remediation is in this state"},
			{Flag: "start-date", Key: "start_date", Kind: epString, Help: "Start of the date range, as `YYYY-MM-DD`"},
			{Flag: "statuses", Key: "statuses", Kind: epList, Help: "Return only alerts in these statuses"},
		},
		ReadOnly: true,
	},
	{
		Parent:   []string{"oa", "alerts", "stats"},
		Name:     "users",
		Short:    "Count resolved alerts per user",
		Long:     "Counts the resolved alerts that devices raised, grouped by who resolved them.\n\nEndpoint: POST /oa/alerts/stats/users/query (operationId GetReceivedAlertUsersStats).",
		Example:  "  addigy-cli oa alerts stats users",
		Endpoint: "oa.alerts.stats.users",
		Method:   "POST",
		Path:     "/oa/alerts/stats/users/query",
		Body: []epParam{
			{Flag: "agent-ids", Key: "agent_ids", Kind: epList, Help: "Return only alerts raised on these devices, by Addigy agent ID"},
			{Flag: "category", Key: "category", Kind: epString, Help: "Return only alerts in this monitoring item category"},
			{Flag: "end-date", Key: "end_date", Kind: epString, Help: "End of the date range, as `YYYY-MM-DD`"},
			{Flag: "ids", Key: "ids", Kind: epList, Help: "Return only these received alert IDs"},
			{Flag: "name-contains", Key: "name_contains", Kind: epString, Help: "Case-insensitive regular expression that the alert name must match"},
			{Flag: "remediation-status", Key: "remediation_status", Kind: epString, Help: "Return only alerts whose automatic remediation is in this state"},
			{Flag: "start-date", Key: "start_date", Kind: epString, Help: "Start of the date range, as `YYYY-MM-DD`"},
			{Flag: "statuses", Key: "statuses", Kind: epList, Help: "Return only alerts in these statuses"},
		},
		ReadOnly: true,
	},
}
