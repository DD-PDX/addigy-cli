// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// newMonitoringAlertsQueryCmd wraps POST /oa/monitoring/alerts/query
// (operationId GetReceivedAlertsByFilter). Unlike `monitoring list`
// (GET /monitoring/received-alerts, status-only), it filters by name, device,
// id, category, remediation status and date. Missing from the original spec
// snapshot; added by hand from the live Addigy spec.
func newMonitoringAlertsQueryCmd(flags *rootFlags) *cobra.Command {
	var page, perPage int
	var nameContains, statuses, agentIds, ids, category, remediationStatus string
	var startDate, endDate, sortField, sortDirection string
	var stdinBody bool

	cmd := &cobra.Command{
		Use:   "alerts-query",
		Short: "Find received alerts by name, device, status or date",
		Long: "Lists received alerts with filters. --statuses accepts Unattended,\n" +
			"Acknowledged, Resolved, or Open (Unattended + Acknowledged).\n" +
			"--name-contains is a case-insensitive regular expression.",
		Example: "  addigy-cli monitoring alerts-query --name-contains filevault --statuses Open --agent",
		Annotations: map[string]string{
			"pp:endpoint":   "monitoring.alerts-query",
			"pp:method":     "POST",
			"pp:path":       "/oa/monitoring/alerts/query",
			"mcp:read-only": "true",
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			path := "/oa/monitoring/alerts/query"
			var body map[string]any
			if stdinBody {
				stdinData, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("reading stdin: %w", err)
				}
				if err := json.Unmarshal(stdinData, &body); err != nil {
					return fmt.Errorf("parsing stdin JSON: %w", err)
				}
			} else {
				// page and per_page are required by the API, so they are always sent.
				body = map[string]any{"page": page, "per_page": perPage}
				query := map[string]any{}
				for key, val := range map[string]string{
					"name_contains":      nameContains,
					"category":           category,
					"remediation_status": remediationStatus,
					"start_date":         startDate,
					"end_date":           endDate,
				} {
					if val != "" {
						query[key] = val
					}
				}
				for key, val := range map[string]string{
					"statuses":  statuses,
					"agent_ids": agentIds,
					"ids":       ids,
				} {
					if val != "" {
						query[key] = parseIDListFlag(val)
					}
				}
				if len(query) > 0 {
					body["query"] = query
				}
				// The spec marks sort_field/sort_direction optional, but the live API
				// answers "Invalid request" unless both are present (verified
				// 2026-12-16), so they always carry a default. The API also inverts
				// direction ("asc" returns newest first), so the default is "asc" to
				// give the newest-first order callers expect.
				body["sort_field"] = sortField
				body["sort_direction"] = sortDirection
			}
			data, statusCode, err := c.Post(path, body)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return emitPostResult(cmd, flags, data, statusCode, path, "monitoring")
		},
	}
	cmd.Flags().IntVar(&page, "page", 1, "Page to return, starting at 1")
	cmd.Flags().IntVar(&perPage, "per-page", 100, "Items per page, 1 to 100")
	cmd.Flags().StringVar(&nameContains, "name-contains", "", "Case-insensitive regex the alert name must match")
	cmd.Flags().StringVar(&statuses, "statuses", "", "Statuses: Unattended, Acknowledged, Resolved, Open (comma-separated or JSON array)")
	cmd.Flags().StringVar(&agentIds, "agent-ids", "", "Only alerts from these agent ids (comma-separated or JSON array)")
	cmd.Flags().StringVar(&ids, "ids", "", "Only these received alert ids (comma-separated or JSON array)")
	cmd.Flags().StringVar(&category, "category", "", "Monitoring item category (exact match)")
	cmd.Flags().StringVar(&remediationStatus, "remediation-status", "", "Pending, Done or Failed")
	cmd.Flags().StringVar(&startDate, "start-date", "", "Start of date range, YYYY-MM-DD")
	cmd.Flags().StringVar(&endDate, "end-date", "", "End of date range, YYYY-MM-DD (inclusive)")
	cmd.Flags().StringVar(&sortField, "sort-field", "created_date", "Field to sort by, such as created_date or name")
	cmd.Flags().StringVar(&sortDirection, "sort-direction", "asc", "asc or desc, passed through as-is; the API inverts it, so asc = newest first")
	cmd.Flags().BoolVar(&stdinBody, "stdin", false, "Read request body as JSON from stdin")
	return cmd
}
