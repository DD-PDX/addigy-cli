// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Pin the endpoint annotations for the hand-added alert commands so a typo
// can't silently send requests to the wrong URL.
func TestOMonitoringAlerts_Annotations(t *testing.T) {
	root := newRootCmd(&rootFlags{})
	cases := []struct {
		path     []string
		wantPath string
	}{
		{[]string{"o", "monitoring", "alerts", "acknowledge"}, receivedAlertActionPath},
		{[]string{"o", "monitoring", "alerts", "mute"}, receivedAlertActionPath},
		{[]string{"o", "monitoring", "alerts", "resolve"}, receivedAlertActionPath},
		{[]string{"monitoring", "alerts-query"}, "/oa/monitoring/alerts/query"},
	}
	for _, tc := range cases {
		c := findCmd(root, tc.path...)
		if c == nil {
			t.Fatalf("command %q not wired into the tree", strings.Join(tc.path, " "))
		}
		if got := c.Annotations["pp:method"]; got != "POST" {
			t.Errorf("%s: pp:method = %q, want POST", strings.Join(tc.path, " "), got)
		}
		if got := c.Annotations["pp:path"]; got != tc.wantPath {
			t.Errorf("%s: pp:path = %q, want %q", strings.Join(tc.path, " "), got, tc.wantPath)
		}
	}
}

// captureRequest runs the CLI against a loopback server and returns the
// request path and decoded JSON body it sent.
func captureRequest(t *testing.T, args ...string) (string, map[string]any) {
	t.Helper()
	var gotPath string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ADDIGY_CONFIG", t.TempDir()+"/config.toml")
	t.Setenv("ADDIGY_BASE_URL", srv.URL)
	t.Setenv("ADDIGY_DOCUMENTATION_API_KEY", "test-key")

	root := RootCmd()
	root.SetArgs(append(args, "--json", "--yes", "--no-cache", "--rate-limit", "1000"))
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	if err := root.Execute(); err != nil {
		t.Fatalf("command failed: %v", err)
	}
	return gotPath, gotBody
}

// The {action} path segment must carry the subcommand name, and the body
// must be the documented AlertActionRequest shape.
func TestOMonitoringAlertsResolve_RequestShape(t *testing.T) {
	path, body := captureRequest(t, "o", "monitoring", "alerts", "resolve", "org-1", "--alert-ids", "a1, a2")
	if path != "/api/v2/o/org-1/monitoring/alerts/resolve" {
		t.Errorf("path = %s", path)
	}
	want := map[string]any{"alert_ids": []any{"a1", "a2"}}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestOMonitoringAlertsMute_SendsDays(t *testing.T) {
	path, body := captureRequest(t, "o", "monitoring", "alerts", "mute", "org-1", "--alert-ids", `["a1"]`, "--days-to-mute", "7")
	if path != "/api/v2/o/org-1/monitoring/alerts/mute" {
		t.Errorf("path = %s", path)
	}
	if body["days_to_mute"] != float64(7) {
		t.Errorf("days_to_mute = %v, want 7", body["days_to_mute"])
	}
}

// Required-flag checks fire before any client is built, so these are
// deterministic regardless of local config.
func TestOMonitoringAlerts_RequiredFlags(t *testing.T) {
	cases := []struct {
		args    []string
		wantErr string
	}{
		{[]string{"o", "monitoring", "alerts", "resolve", "org-1"}, "alert-ids"},
		{[]string{"o", "monitoring", "alerts", "mute", "org-1", "--alert-ids", "a1"}, "days-to-mute"},
	}
	for _, tc := range cases {
		root := newRootCmd(&rootFlags{})
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(tc.args)
		err := root.Execute()
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%v: err = %v, want mention of %q", tc.args, err, tc.wantErr)
		}
	}
}

func TestMonitoringAlertsQuery_RequestShape(t *testing.T) {
	_, body := captureRequest(t, "monitoring", "alerts-query", "--name-contains", "filevault", "--statuses", "Open")
	want := map[string]any{
		"page":     float64(1),
		"per_page": float64(100),
		// Always sent: the live API rejects the query without both.
		"sort_field":     "created_date",
		"sort_direction": "asc", // API inverts: asc = newest first
		"query": map[string]any{
			"name_contains": "filevault",
			"statuses":      []any{"Open"},
		},
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}
