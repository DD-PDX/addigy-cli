// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/joelcodess/addigy-cli/internal/client"
	"github.com/spf13/cobra"
)

// TestEndpointDefsWellFormed checks the declarative tables: unique endpoint
// ids, positional args that match the path placeholders, and no hand-added
// command that shadows an existing command of the same name.
func TestEndpointDefsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	placeholder := regexp.MustCompile(`\{([^}]+)\}`)
	for _, d := range endpointDefs {
		if seen[d.Endpoint] {
			t.Errorf("duplicate endpoint id %q", d.Endpoint)
		}
		seen[d.Endpoint] = true
		var want []string
		for _, m := range placeholder.FindAllStringSubmatch(d.Path, -1) {
			want = append(want, m[1])
		}
		if strings.Join(want, ",") != strings.Join(d.Args, ",") {
			t.Errorf("%s: Args %v do not match path placeholders %v", d.Endpoint, d.Args, want)
		}
		if d.ReadOnly && d.Method == "POST" {
			// PostQuery refuses anything off the client's allowlist, so an
			// unlisted read would fail at runtime; catch it here.
			if p := placeholder.ReplaceAllString(d.Path, "x"); !client.IsReadOnlyPost(p) {
				t.Errorf("%s: ReadOnly POST %s is not on the client's read-only allowlist", d.Endpoint, d.Path)
			}
		}
		if d.Sensitive && d.Method != "GET" {
			t.Errorf("%s: Sensitive only applies to GET", d.Endpoint)
		}
	}

	// cobra silently accepts two children with the same name; only the first
	// is reachable. Fail instead.
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		names := map[string]bool{}
		for _, sub := range c.Commands() {
			if names[sub.Name()] {
				t.Errorf("duplicate command %q under %q", sub.Name(), c.CommandPath())
			}
			names[sub.Name()] = true
			walk(sub)
		}
	}
	walk(RootCmd())
}

type recordedRequest struct {
	method string
	path   string
	query  string
	body   string
}

// withTestDefs registers extra defs for one test and starts a mock API.
func withTestDefs(t *testing.T, defs []endpointDef) (func() *recordedRequest, func()) {
	t.Helper()
	saved := endpointDefs
	endpointDefs = append(append([]endpointDef(nil), saved...), defs...)
	t.Cleanup(func() { endpointDefs = saved })

	var mu sync.Mutex
	var last *recordedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		last = &recordedRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, body: string(b)}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok": true}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ADDIGY_CONFIG", t.TempDir()+"/config.toml")
	t.Setenv("ADDIGY_BASE_URL", srv.URL)
	t.Setenv("ADDIGY_DOCUMENTATION_API_KEY", "test-key")
	get := func() *recordedRequest { mu.Lock(); defer mu.Unlock(); return last }
	reset := func() { mu.Lock(); last = nil; mu.Unlock() }
	return get, reset
}

func runRoot(args ...string) error {
	root := RootCmd()
	root.SetArgs(append(args, "--json", "--no-cache", "--data-source", "live", "--rate-limit", "1000"))
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	return root.Execute()
}

var testDefs = []endpointDef{
	{
		Parent: []string{"zz-test"}, Name: "read-post", Endpoint: "zz.read-post",
		Method: "POST", Path: "/o/{organization_id}/things/query", Args: []string{"organization_id"},
		Body:     []epParam{{Flag: "page", Key: "page", Kind: epInt, Required: true, Default: "1"}},
		ReadOnly: true,
	},
	{
		Parent: []string{"zz-test"}, Name: "write", Endpoint: "zz.write",
		Method: "POST", Path: "/o/{organization_id}/things/assign", Args: []string{"organization_id"},
		Body: []epParam{
			{Flag: "ids", Key: "ids", Kind: epList, Required: true},
			{Flag: "count", Key: "count", Kind: epInt},
			{Flag: "enabled", Key: "enabled", Kind: epBool},
			{Flag: "filter", Key: "filter", Kind: epJSON},
		},
	},
	{
		Parent: []string{"zz-test"}, Name: "put-query", Endpoint: "zz.put-query",
		Method: "PUT", Path: "/things",
		Query: []epParam{{Flag: "external-id", Key: "external_id", Kind: epString, Required: true}},
		Body:  []epParam{{Flag: "name", Key: "name", Kind: epString}},
	},
	{
		Parent: []string{"zz-test"}, Name: "delete-body", Endpoint: "zz.delete-body",
		Method: "DELETE", Path: "/things/exclusions", BodyOnDelete: true,
		Body: []epParam{{Flag: "cve-id", Key: "cve_id", Kind: epString, Required: true}},
	},
}

func TestEndpointDefRequests(t *testing.T) {
	last, reset := withTestDefs(t, testDefs)

	// A POST read is sent without --yes even in non-interactive mode, with
	// the default page value included.
	reset()
	if err := runRoot("zz-test", "read-post", "org1", "--no-input"); err != nil {
		t.Fatalf("read-only POST refused: %v", err)
	}
	if r := last(); r == nil || r.path != "/api/v2/o/org1/things/query" || !strings.Contains(r.body, `"page":1`) {
		t.Fatalf("read-only POST sent %+v", r)
	}

	// A write without --yes in non-interactive mode is refused, nothing sent.
	reset()
	if err := runRoot("zz-test", "write", "org1", "--ids", "a,b", "--no-input"); err == nil {
		t.Fatal("write without --yes should be refused")
	}
	if last() != nil {
		t.Fatal("refused write still reached the API")
	}

	// Typed body values: list, int, bool, JSON.
	reset()
	if err := runRoot("zz-test", "write", "org1", "--ids", "a,b", "--count", "3", "--enabled",
		"--filter", `{"x":1}`, "--yes"); err != nil {
		t.Fatalf("write: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(last().body), &body); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if ids, ok := body["ids"].([]any); !ok || len(ids) != 2 {
		t.Errorf("ids = %#v, want 2-element array", body["ids"])
	}
	if body["count"] != float64(3) || body["enabled"] != true {
		t.Errorf("count/enabled = %#v/%#v", body["count"], body["enabled"])
	}
	if f, ok := body["filter"].(map[string]any); !ok || f["x"] != float64(1) {
		t.Errorf("filter = %#v", body["filter"])
	}

	// Missing required flag is a usage error and sends nothing.
	reset()
	if err := runRoot("zz-test", "write", "org1", "--yes"); err == nil {
		t.Fatal("missing --ids should fail")
	}
	if last() != nil {
		t.Fatal("usage error still reached the API")
	}

	// PUT with a query param keeps it in the query string.
	reset()
	if err := runRoot("zz-test", "put-query", "--external-id", "e1", "--name", "n", "--yes"); err != nil {
		t.Fatalf("put-query: %v", err)
	}
	if r := last(); r.method != "PUT" || r.query != "external_id=e1" || !strings.Contains(r.body, `"name":"n"`) {
		t.Errorf("put-query sent %+v", r)
	}

	// DELETE with BodyOnDelete sends JSON, not query params.
	reset()
	if err := runRoot("zz-test", "delete-body", "--cve-id", "CVE-1", "--yes"); err != nil {
		t.Fatalf("delete-body: %v", err)
	}
	if r := last(); r.method != "DELETE" || r.query != "" || !strings.Contains(r.body, `"cve_id":"CVE-1"`) {
		t.Errorf("delete-body sent %+v", r)
	}
}
