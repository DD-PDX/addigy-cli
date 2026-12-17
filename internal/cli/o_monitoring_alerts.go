// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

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

// parseIDListFlag accepts either a JSON array (["a","b"]) or a bare
// comma-separated list (a,b), matching `o devices commands run --agent-ids`.
func parseIDListFlag(raw string) []string {
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err == nil {
		return ids
	}
	ids = []string{}
	for _, p := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(p); s != "" {
			ids = append(ids, s)
		}
	}
	return ids
}

// emitPostResult renders a POST response the same way the generated
// commands do (table on a TTY, JSON envelope otherwise), so hand-added
// commands behave identically under --json/--agent/--select/--dry-run.
func emitPostResult(cmd *cobra.Command, flags *rootFlags, data json.RawMessage, statusCode int, path, resource string) error {
	if wantsHumanTable(cmd.OutOrStdout(), flags) {
		var items []map[string]any
		if json.Unmarshal(data, &items) == nil && len(items) > 0 {
			if err := printAutoTable(cmd.OutOrStdout(), items); err == nil {
				return nil
			}
		} else {
			var wrapped struct {
				Data []map[string]any `json:"data"`
			}
			if json.Unmarshal(data, &wrapped) == nil && len(wrapped.Data) > 0 {
				if err := printAutoTable(cmd.OutOrStdout(), wrapped.Data); err == nil {
					return nil
				}
			}
		}
	}
	if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.csv && !flags.quiet && !flags.plain) {
		if flags.quiet {
			return nil
		}
		filtered := data
		if flags.selectFields != "" {
			filtered = filterFields(filtered, flags.selectFields)
		} else if flags.compact {
			filtered = compactFields(filtered)
		}
		envelope := map[string]any{
			"action":   "post",
			"resource": resource,
			"path":     path,
			"status":   statusCode,
			"success":  statusCode >= 200 && statusCode < 300,
		}
		if flags.dryRun {
			envelope["dry_run"] = true
			envelope["status"] = 0
			envelope["success"] = false
		}
		if len(filtered) > 0 {
			var parsed any
			if err := json.Unmarshal(filtered, &parsed); err == nil {
				envelope["data"] = parsed
			}
		}
		envelopeJSON, err := json.Marshal(envelope)
		if err != nil {
			return err
		}
		return printOutput(cmd.OutOrStdout(), json.RawMessage(envelopeJSON), true)
	}
	return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
}
