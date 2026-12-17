// Copyright 2026 joelcodess. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// Hand-added endpoints.
//
// The original generator dropped about 140 public operations that Addigy's v2
// spec already documented (verified against the 2026-05-07 Wayback copy).
// Rather than hand-copy the 100-line generated command body for each one, the
// missing operations are described declaratively in endpoints_<area>.go files
// and built by newEndpointDefCmd below. The resulting commands carry the same
// pp:endpoint / pp:method / pp:path (and mcp:read-only) annotations as the
// generated ones, so TestEndpointSmoke, TestManifestCoverage, `api`, `which`
// and the MCP cobra-tree walker treat them identically.
//
// Each endpoints_<area>.go file appends to endpointDefs from init(); RootCmd
// calls attachEndpointDefs once after the generated tree is built.

// epKind is how a flag value is parsed before it is sent.
type epKind int

const (
	epString epKind = iota // sent as-is
	epInt                  // JSON integer
	epNumber               // JSON number
	epBool                 // JSON boolean (query: "true"/"false")
	epList                 // JSON array of strings: accepts ["a","b"] or a,b
	epJSON                 // any JSON value (objects, arrays of objects)
)

// epParam is one query-string or body field exposed as a flag.
type epParam struct {
	Flag     string // flag name, kebab-case
	Key      string // wire name (query key or top-level body key)
	Kind     epKind
	Required bool
	Default  string // when set, the flag defaults to this and is always sent
	Help     string
}

// endpointDef describes one hand-added API operation.
type endpointDef struct {
	Parent   []string // command path under root, e.g. {"o", "devices"}
	Name     string   // leaf command name
	Short    string
	Long     string
	Example  string
	Endpoint string // pp:endpoint id, unique across the CLI
	Method   string
	Path     string
	Args     []string // path params, in order, taken as positionals
	Query    []epParam
	Body     []epParam
	// RawBody means the body has no fixed schema: it is taken whole from
	// --body or --stdin.
	RawBody bool
	// ReadOnly marks a pure read. It sets mcp:read-only, and a POST is sent
	// through client.PostQuery, which skips the mutation prompt but refuses any
	// path not on the client's read-only allowlist (TestEndpointDefsWellFormed
	// checks every ReadOnly POST is on it).
	ReadOnly bool
	// Sensitive marks a read that returns secrets (passwords, tokens). It is
	// never cached on disk or written to the local store, and is not marked
	// mcp:read-only so MCP hosts ask before calling it.
	Sensitive bool
	// BodyOnDelete sends Body as JSON on a DELETE instead of as query params.
	BodyOnDelete bool
}

// groupShorts gives help text to parent groups that attachEndpointDefs has to
// create because the generated tree had no command at that path.
var groupShorts = map[string]string{}

var endpointDefs []endpointDef

func registerEndpointDefs(defs []endpointDef, groups map[string]string) {
	endpointDefs = append(endpointDefs, defs...)
	for k, v := range groups {
		groupShorts[k] = v
	}
}

// attachEndpointDefs adds every hand-added command to the tree, creating any
// missing parent groups. Sorted so registration order is deterministic.
func attachEndpointDefs(root *cobra.Command, flags *rootFlags) {
	defs := append([]endpointDef(nil), endpointDefs...)
	sort.SliceStable(defs, func(i, j int) bool {
		a := strings.Join(append(append([]string{}, defs[i].Parent...), defs[i].Name), " ")
		b := strings.Join(append(append([]string{}, defs[j].Parent...), defs[j].Name), " ")
		return a < b
	})
	for _, d := range defs {
		parent := root
		for i, seg := range d.Parent {
			parent = childGroup(parent, seg, strings.Join(d.Parent[:i+1], " "))
		}
		parent.AddCommand(newEndpointDefCmd(flags, d))
	}
}

func childGroup(parent *cobra.Command, name, fullPath string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	short := groupShorts[fullPath]
	if short == "" {
		short = "Manage " + strings.ReplaceAll(name, "-", " ")
	}
	g := &cobra.Command{Use: name, Short: short}
	parent.AddCommand(g)
	return g
}

// endpointResource is the resource label used in output envelopes and the
// local-store write-through: the first command segment after o/oa.
func (d endpointDef) endpointResource() string {
	for _, p := range d.Parent {
		if p != "o" && p != "oa" {
			return p
		}
	}
	return d.Name
}

func newEndpointDefCmd(flags *rootFlags, d endpointDef) *cobra.Command {
	use := d.Name
	for _, a := range d.Args {
		use += " <" + a + ">"
	}
	annotations := map[string]string{
		"pp:endpoint": d.Endpoint,
		"pp:method":   d.Method,
		"pp:path":     d.Path,
	}
	if d.ReadOnly && !d.Sensitive {
		annotations["mcp:read-only"] = "true"
	}

	qvals := make([]*string, len(d.Query))
	bvals := make([]*string, len(d.Body))
	var rawBody string
	var stdinBody bool
	hasBody := len(d.Body) > 0 || d.RawBody

	cmd := &cobra.Command{
		Use:         use,
		Short:       d.Short,
		Long:        d.Long,
		Example:     d.Example,
		Annotations: annotations,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(d.Args) > 0 && len(args) == 0 {
				return cmd.Help()
			}
			if len(args) < len(d.Args) {
				return usageErr(fmt.Errorf("expected %d argument(s): %s", len(d.Args), strings.Join(d.Args, ", ")))
			}
			if !flags.dryRun {
				for _, p := range d.Query {
					if p.Required && p.Default == "" && !cmd.Flags().Changed(p.Flag) {
						return usageErr(fmt.Errorf("required flag \"%s\" not set", p.Flag))
					}
				}
				if !stdinBody && !cmd.Flags().Changed("body") {
					for _, p := range d.Body {
						if p.Required && p.Default == "" && !cmd.Flags().Changed(p.Flag) {
							return usageErr(fmt.Errorf("required flag \"%s\" not set", p.Flag))
						}
					}
					if d.RawBody {
						return usageErr(fmt.Errorf("this endpoint takes a free-form JSON body: pass --body or --stdin"))
					}
				}
			}

			path := d.Path
			for i, a := range d.Args {
				path = replacePathParam(path, a, args[i])
			}

			params := map[string]string{}
			for i, p := range d.Query {
				if cmd.Flags().Changed(p.Flag) || p.Default != "" {
					params[p.Key] = *qvals[i]
				}
			}

			var body map[string]any
			var bodyAny any
			if hasBody {
				switch {
				case stdinBody:
					raw, err := io.ReadAll(os.Stdin)
					if err != nil {
						return fmt.Errorf("reading stdin: %w", err)
					}
					if err := json.Unmarshal(raw, &bodyAny); err != nil {
						return fmt.Errorf("parsing stdin JSON: %w", err)
					}
				case cmd.Flags().Changed("body"):
					if err := json.Unmarshal([]byte(rawBody), &bodyAny); err != nil {
						return usageErr(fmt.Errorf("parsing --body JSON: %w", err))
					}
				default:
					body = map[string]any{}
					for i, p := range d.Body {
						if !cmd.Flags().Changed(p.Flag) && p.Default == "" {
							continue
						}
						v, err := parseEpValue(p, *bvals[i])
						if err != nil {
							return usageErr(err)
						}
						body[p.Key] = v
					}
					bodyAny = body
				}
			}

			c, err := flags.newClient()
			if err != nil {
				return err
			}

			if d.Method == "GET" {
				if d.Sensitive {
					// Secrets bypass the response cache and the local store.
					data, _, err := c.Request("GET", path, params, nil)
					if err != nil {
						return classifyAPIError(err, flags)
					}
					return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
				}
				data, prov, err := resolveRead(cmd.Context(), c, flags, d.endpointResource(), false, path, params, nil)
				if err != nil {
					return classifyAPIError(err, flags)
				}
				return emitGetResult(cmd, flags, data, prov)
			}

			var sendBody any
			if hasBody && (d.Method != "DELETE" || d.BodyOnDelete) {
				sendBody = bodyAny
			}
			if d.Method == "DELETE" && !d.BodyOnDelete && body != nil {
				// DELETE body fields travel as query params unless the
				// endpoint takes a JSON body.
				for k, v := range body {
					params[k] = fmt.Sprintf("%v", v)
				}
			}
			if len(params) == 0 {
				params = nil
			}
			var data json.RawMessage
			var statusCode int
			if d.ReadOnly && d.Method == "POST" {
				// POST reads go through PostQuery, which only sends paths on the
				// client's read-only allowlist (/query, or readOnlySearchPaths/
				// readOnlySearchTemplates) and so skips the mutation prompt.
				data, statusCode, err = c.PostQuery(path, params, sendBody)
			} else {
				data, statusCode, err = c.Request(d.Method, path, params, sendBody)
			}
			if err != nil {
				if d.Method == "DELETE" {
					return classifyDeleteError(err, flags)
				}
				return classifyAPIError(err, flags)
			}
			return emitWriteResult(cmd, flags, data, statusCode, path, d.endpointResource(), strings.ToLower(d.Method))
		},
	}

	for i, p := range d.Query {
		qvals[i] = new(string)
		cmd.Flags().StringVar(qvals[i], p.Flag, p.Default, epHelp(p))
	}
	for i, p := range d.Body {
		bvals[i] = new(string)
		addEpFlag(cmd, bvals[i], p)
	}
	if hasBody {
		cmd.Flags().StringVar(&rawBody, "body", "", "Whole request body as JSON (overrides the field flags)")
		cmd.Flags().BoolVar(&stdinBody, "stdin", false, "Read request body as JSON from stdin")
	}
	return cmd
}

func epHelp(p epParam) string {
	h := p.Help
	if p.Required {
		h += " (required)"
	}
	switch p.Kind {
	case epList:
		h += " [comma-separated or JSON array]"
	case epJSON:
		h += " [JSON]"
	}
	return strings.TrimSpace(h)
}

// addEpFlag registers a body flag with a type matching its kind so --help
// shows int/bool correctly. Values are kept as strings and converted at send
// time, so "not set" stays distinguishable from a zero value.
func addEpFlag(cmd *cobra.Command, dst *string, p epParam) {
	switch p.Kind {
	case epInt:
		def := 0
		if p.Default != "" {
			def, _ = strconv.Atoi(p.Default)
		}
		cmd.Flags().Var(newEpStringValue(dst, strconv.Itoa(def), "int"), p.Flag, epHelp(p))
	case epNumber:
		def := "0"
		if p.Default != "" {
			def = p.Default
		}
		cmd.Flags().Var(newEpStringValue(dst, def, "float64"), p.Flag, epHelp(p))
	case epBool:
		def := "false"
		if p.Default != "" {
			def = p.Default
		}
		cmd.Flags().Var(newEpStringValue(dst, def, "bool"), p.Flag, epHelp(p))
		cmd.Flags().Lookup(p.Flag).NoOptDefVal = "true"
	default:
		cmd.Flags().StringVar(dst, p.Flag, p.Default, epHelp(p))
	}
}

// epStringValue is a pflag.Value that stores the raw string but reports a
// typed name, so int/bool/float flags validate on Set and print their type.
type epStringValue struct {
	dst *string
	typ string
}

func newEpStringValue(dst *string, def, typ string) *epStringValue {
	*dst = def
	return &epStringValue{dst: dst, typ: typ}
}

func (v *epStringValue) String() string { return *v.dst }
func (v *epStringValue) Type() string   { return v.typ }
func (v *epStringValue) Set(s string) error {
	switch v.typ {
	case "int":
		if _, err := strconv.Atoi(s); err != nil {
			return fmt.Errorf("must be an integer")
		}
	case "float64":
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			return fmt.Errorf("must be a number")
		}
	case "bool":
		if _, err := strconv.ParseBool(s); err != nil {
			return fmt.Errorf("must be true or false")
		}
	}
	*v.dst = s
	return nil
}

func parseEpValue(p epParam, raw string) (any, error) {
	switch p.Kind {
	case epInt:
		return strconv.Atoi(raw)
	case epNumber:
		return strconv.ParseFloat(raw, 64)
	case epBool:
		return strconv.ParseBool(raw)
	case epList:
		return parseIDListFlag(raw), nil
	case epJSON:
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return nil, fmt.Errorf("--%s must be JSON: %w", p.Flag, err)
		}
		return v, nil
	default:
		return raw, nil
	}
}

// emitGetResult renders a GET response the way the generated read commands
// do: provenance on stderr, provenance-wrapped JSON when piped, a table on a
// TTY.
func emitGetResult(cmd *cobra.Command, flags *rootFlags, data json.RawMessage, prov DataProvenance) error {
	{
		var countItems []json.RawMessage
		_ = json.Unmarshal(data, &countItems)
		printProvenance(cmd, len(countItems), prov)
	}
	if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.csv && !flags.quiet && !flags.plain) {
		filtered := data
		if flags.selectFields != "" {
			filtered = filterFields(filtered, flags.selectFields)
		} else if flags.compact {
			filtered = compactFields(filtered)
		}
		wrapped, err := wrapWithProvenance(filtered, prov)
		if err != nil {
			return err
		}
		return printOutput(cmd.OutOrStdout(), wrapped, true)
	}
	if wantsHumanTable(cmd.OutOrStdout(), flags) {
		var items []map[string]any
		if json.Unmarshal(data, &items) == nil && len(items) > 0 {
			if err := printAutoTable(cmd.OutOrStdout(), items); err != nil {
				return err
			}
			if len(items) >= 25 {
				fmt.Fprintf(os.Stderr, "\nShowing %d results. To narrow: add --json --select, or filter flags.\n", len(items))
			}
			return nil
		}
	}
	return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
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
	return emitWriteResult(cmd, flags, data, statusCode, path, resource, "post")
}

// emitWriteResult is emitPostResult for any method; action is the lowercase
// method name shown in the JSON envelope.
func emitWriteResult(cmd *cobra.Command, flags *rootFlags, data json.RawMessage, statusCode int, path, resource, action string) error {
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
			"action":   action,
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
