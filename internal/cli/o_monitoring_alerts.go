// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// receivedAlertActionPath is the one endpoint behind acknowledge/mute/resolve.
// It was missing from the spec snapshot this CLI was generated from (the live
// Addigy spec lists it as operationId PerformReceivedAlertAction).
const receivedAlertActionPath = "/o/{organization_id}/monitoring/alerts/{action}"

// newOMonitoringAlertsCmd groups the received-alert status actions. Each
// action is its own subcommand rather than an {action} positional so the
// allowed values are explicit in --help and invalid actions fail at parse time.
func newOMonitoringAlertsCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "alerts",
		Short: "Acknowledge, mute or resolve received alerts",
	}
	cmd.AddCommand(newOMonitoringAlertsActionCmd(flags, "acknowledge",
		"Acknowledge received alerts",
		"Marks the alerts Acknowledged. They stay open."))
	cmd.AddCommand(newOMonitoringAlertsActionCmd(flags, "mute",
		"Mute received alerts for a number of days",
		"Acknowledges the alerts and mutes them for --days-to-mute days."))
	cmd.AddCommand(newOMonitoringAlertsActionCmd(flags, "resolve",
		"Resolve received alerts",
		"Marks the alerts Resolved and closes any Addigy ticket linked to them.\n"+
			"Tickets created in external systems by a webhook are not closed."))
	return cmd
}

func newOMonitoringAlertsActionCmd(flags *rootFlags, action, short, long string) *cobra.Command {
	var bodyAlertIds string
	var bodyDaysToMute int
	var stdinBody bool

	example := "  addigy-cli o monitoring alerts " + action + " 550e8400-e29b-41d4-a716-446655440000 \\\n" +
		"    --alert-ids 6564d1f2a9e1c2b3d4e5f601"
	if action == "mute" {
		example += " --days-to-mute 7"
	}

	cmd := &cobra.Command{
		Use:   action + " <organization_id>",
		Short: short,
		Long: long + "\n\n" +
			"Every id in --alert-ids must still be open: the API rejects the request if\n" +
			"any of them is already resolved. Requires the Update Alert Status permission.\n" +
			"Preview with --dry-run before sending.",
		Example: example,
		Annotations: map[string]string{
			"pp:endpoint": "monitoring.alerts." + action,
			"pp:method":   "POST",
			"pp:path":     receivedAlertActionPath,
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if !stdinBody && !flags.dryRun {
				if !cmd.Flags().Changed("alert-ids") {
					return usageErr(fmt.Errorf("required flag \"%s\" not set", "alert-ids"))
				}
				if action == "mute" && bodyDaysToMute <= 0 {
					return usageErr(fmt.Errorf("--days-to-mute must be greater than 0 for mute"))
				}
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			path := replacePathParam(receivedAlertActionPath, "organization_id", args[0])
			path = replacePathParam(path, "action", action)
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
				body = map[string]any{}
				if bodyAlertIds != "" {
					body["alert_ids"] = parseIDListFlag(bodyAlertIds)
				}
				// days_to_mute only means something to mute; sending it with
				// acknowledge/resolve would just be noise in the request.
				if action == "mute" && bodyDaysToMute > 0 {
					body["days_to_mute"] = bodyDaysToMute
				}
			}
			data, statusCode, err := c.Post(path, body)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			return emitPostResult(cmd, flags, data, statusCode, path, "monitoring")
		},
	}
	cmd.Flags().StringVar(&bodyAlertIds, "alert-ids", "", "Received alert ids: JSON array or comma-separated list")
	if action == "mute" {
		cmd.Flags().IntVar(&bodyDaysToMute, "days-to-mute", 0, "Number of days to mute the alerts (required, > 0)")
	}
	cmd.Flags().BoolVar(&stdinBody, "stdin", false, "Read request body as JSON from stdin")
	return cmd
}
