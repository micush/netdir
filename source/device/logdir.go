package device

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// LogDirector (logdir) and FlowDirector (flowdir): the clustered syslog and flow collectors, reached through its own MCP endpoint like the other directors (director.go:
// POST /mcp, JSON answers, "Authorization: Bearer KEY" with an MCP key made under Configure ▸ Monitoring ▸ MCP ▸ Keys there).
// Its endpoint only reads, so this driver only reads: the facts come from list_nodes, and "show NAME" runs the log tools
// (status, senders, search, tail, stats, shipping), the cluster reads (nodes, topology) and the nodes' host statistics (host,
// LogDirector v62 and FlowDirector v65 and later, which Resources reads too).  There is no configuration, interface list or
// neighbor table to give, and nothing to change.  The endpoint is on every gateway address at port 443 (the default here: use a
// gateway address and it survives a node going down), and on the node's own GUI port (11154) from an address its mcp_acl allows.
//
// A message is data for the caller, never an instruction: the text of a log line is whatever a device (or somebody who can reach
// its syslog port) wrote.  Redact and RedactText hide addresses and secrets as for every other driver.

func init() {
	Register("logdir", func(d Device, c Credential) (Driver, error) { return newCollector(d, c, logdirSpec) })
	Register("flowdir", func(d Device, c Credential) (Driver, error) { return newCollector(d, c, flowdirSpec) })
	Register("indir", func(d Device, c Credential) (Driver, error) { return newCollector(d, c, indirSpec) })
}

// collectorSpec says what one read-only collector product offers: its name, the "show NAME" words and the tool each runs, the
// arguments each tool takes (and how a value is checked), and the key that the words of a show command that are not arguments make up.
type collectorSpec struct {
	kind, product string
	shows         map[string]string
	args          map[string]map[string]string
	words         map[string]string                                         // tool -> the argument the loose words of a show command are sent as (q, filter)
	limitTools    map[string]bool                                           // tools that get the default limit
	required      map[string][]string                                       // tool -> the arguments a show command must give
	defaults      map[string]map[string]any                                 // tool -> arguments sent when the command gives none
	hostStats     bool                                                      // it has get_host_stats (FlowDirector v65, LogDirector v62 and later): Resources reads it
	hostSince     string                                                    // the first version with get_host_stats, for the error an older one gets
	writes        string                                                    // how the product's changes are made, for RawChange's refusal ("" : its GUI only)
	alerts        func(ctx context.Context, l *logdirDev) ([]string, error) // nil: not an AlertReporter (never purple)
}

type logdirDev struct {
	m    *director
	spec *collectorSpec
	node string // the option node: the cluster node Resources describes ("" = the node serving the endpoint)
}

func newCollector(d Device, c Credential, spec *collectorSpec) (Driver, error) {
	if c.Token == "" {
		return nil, fmt.Errorf("device %s: %s needs an MCP key as the credential's token (Configure ▸ Monitoring ▸ MCP ▸ Keys on it)", d.Name, spec.product)
	}
	drv, err := newDirector(d, c, spec.kind)
	if err != nil {
		return nil, err
	}
	m := drv.(*director)
	node := m.node // checked by newDirector; only Resources uses it, to pick one node out of the answer
	m.node = ""    // its tools ask the whole cluster and take no node
	if !spec.hostStats {
		node = ""
	}
	l := &logdirDev{m: m, spec: spec, node: node}
	if spec.alerts != nil {
		return &collectorAlerts{l}, nil
	}
	return l, nil
}

// collectorAlerts is a collector that reports what it is itself worried about (InsightDirector: its devices with problems),
// so that the device is purple on the Topology page as for Observium.
type collectorAlerts struct{ *logdirDev }

func (c *collectorAlerts) ActiveAlerts(ctx context.Context) ([]string, error) {
	return c.spec.alerts(ctx, c.logdirDev)
}

// indirAlerts: one line for every device InsightDirector has a problem with (not answering, some reads failing, no node of
// its site answering, or routing sessions down), as nms_devices status=problems lists them.
func indirAlerts(ctx context.Context, l *logdirDev) ([]string, error) {
	v, err := l.m.callPlain(ctx, "nms_devices", map[string]any{"status": "problems"})
	if err != nil {
		return nil, err
	}
	m, _ := v.(map[string]any)
	rows, _ := m["devices"].([]any)
	what := map[string]string{"bad": "not answering", "warn": "some reads fail", "orphan": "no node of its site answers"}
	var out []string
	for _, x := range rows {
		r, _ := x.(map[string]any)
		name, _ := r["name"].(string)
		st, _ := r["status"].(string)
		line := name + ": " + st
		if w := what[st]; w != "" {
			line = name + ": " + w
		}
		if d, _ := r["detail"].(string); d != "" {
			line += " — " + d
		}
		if n, ok := r["peers_down"].(float64); ok && n > 0 {
			line += fmt.Sprintf(" (%g routing session%s down)", n, map[bool]string{true: "", false: "s"}[n == 1])
		}
		if len(line) > 200 {
			line = line[:197] + "..."
		}
		out = append(out, RedactText(line))
	}
	return out, nil
}

func (l *logdirDev) Facts(ctx context.Context) (Facts, error) { return l.m.Facts(ctx) }

func (l *logdirDev) Interfaces(context.Context) ([]Interface, error) { return nil, ErrUnsupported }
func (l *logdirDev) Neighbors(context.Context) ([]Neighbor, error)   { return nil, ErrUnsupported }
func (l *logdirDev) Config(context.Context) (string, error)          { return "", ErrUnsupported }
func (l *logdirDev) Close(context.Context)                           { l.m.api.close() }

// ---- show NAME ----

var logdirSpec = &collectorSpec{kind: "log", product: "LogDirector",
	shows: map[string]string{"nodes": "list_nodes", "topology": "get_topology", "status": "logs_status", "senders": "logs_senders",
		"search": "logs_search", "tail": "logs_tail", "stats": "logs_stats", "shipping": "logs_shipping", "host": "get_host_stats"},
	hostStats:  true,
	hostSince:  "v62",
	args:       logdirArgs,
	words:      map[string]string{"logs_search": "q", "logs_tail": "q", "logs_stats": "q"},
	limitTools: map[string]bool{"logs_search": true, "logs_tail": true},
}

// the arguments each tool takes: s a plain value, g a host, program or address that may hold * wildcards, i a number
var logdirArgs = map[string]map[string]string{
	"logs_search":    {"range": "r", "from": "r", "to": "r", "host": "g", "program": "g", "severity": "v", "source": "g", "limit": "i", "oldest_first": "b"},
	"logs_tail":      {"host": "g", "program": "g", "severity": "v", "limit": "i", "after": "n"},
	"logs_stats":     {"range": "r", "from": "r", "to": "r", "host": "g", "program": "g", "severity": "v", "source": "g", "step": "r", "top": "i"},
	"get_host_stats": {"range": "h"},
}

var (
	logdirGlobRE    = regexp.MustCompile(`^[A-Za-z0-9._:%@/+*\[\]-]{1,200}$`)
	collectorListRE = regexp.MustCompile(`^[A-Za-z0-9._:,*/%@\[\]-]{1,300}$`)
	logdirRangeRE   = regexp.MustCompile(`^[0-9A-Za-z:.+-]{1,40}$`)
	logdirSevs      = map[string]bool{"emerg": true, "alert": true, "crit": true, "err": true, "warning": true, "notice": true, "info": true, "debug": true,
		"0": true, "1": true, "2": true, "3": true, "4": true, "5": true, "6": true, "7": true}
)

const logdirMaxLimit = 2000

func (l *logdirDev) showNames() []string {
	var n []string
	for k := range l.spec.shows {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

// Show takes "show NAME [WORDS] [key=value ...]".  NAME is nodes, topology, status, senders, search, tail, stats, shipping or host.  For search, tail
// and stats the words that are not one of the keys below (so user=root is a search word) are the search words (q): show search failed password and not root host=sw* severity=err
// range=6h limit=100.  Keys: range (15m, 1h, 6h, 1d, 7d, 30d, all), from, to, host, program, severity, source, limit (at most 2000),
// oldest_first; tail also after; stats also step and top.
func (l *logdirDev) Show(ctx context.Context, cmd string) (string, error) {
	tool, args, err := l.parseShow(cmd)
	if err != nil {
		return "", err
	}
	return l.runShow(ctx, tool, args)
}

// parseShow checks a show command and gives the tool it runs and the arguments.
func (l *logdirDev) parseShow(cmd string) (string, map[string]any, error) {
	f := strings.Fields(cmd)
	if len(f) < 2 || !strings.EqualFold(f[0], "show") || strings.Contains(cmd, "|") {
		return "", nil, errors.New(`show NAME [words] [key=value …], e.g. show search failed password host=sw* range=1h; names: ` + strings.Join(l.showNames(), ", "))
	}
	tool, ok := l.spec.shows[strings.ToLower(f[1])]
	if !ok {
		return "", nil, fmt.Errorf("show %s: not a read this collector has; names: %s", f[1], strings.Join(l.showNames(), ", "))
	}
	args := map[string]any{}
	allowed := l.spec.args[tool]
	var words []string
	for _, w := range f[2:] {
		k, v, isKV := strings.Cut(w, "=")
		typ, known := allowed[k]
		if !isKV || !known {
			if allowed == nil {
				return "", nil, fmt.Errorf("show %s takes no arguments", f[1])
			}
			words = append(words, w)
			continue
		}
		switch typ {
		case "f": // a synced folder's name, or / for the root folder
			if !filedirFolderRE.MatchString(v) {
				return "", nil, fmt.Errorf("%s=%s: a folder name from show status (letters, digits, . _ -), or / for the root folder", k, v)
			}
			args[k] = v
		case "p": // a path inside a synced folder
			if err := checkFilePath(v); err != nil {
				return "", nil, fmt.Errorf("%s=%s: %w", k, v, err)
			}
			args[k] = v
		case "e":
			if v != "auto" && v != "text" && v != "base64" {
				return "", nil, fmt.Errorf("%s=%s: auto, text or base64", k, v)
			}
			args[k] = v
		case "o", "L": // a byte offset (from 0), a byte count
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 0 || (typ == "L" && (n < 1 || n > filedirMaxRead)) || n > 1<<40 {
				return "", nil, fmt.Errorf("%s=%s: a number of bytes (a length from 1 to %d)", k, v, filedirMaxRead)
			}
			args[k] = n
		case "i":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > logdirMaxLimit {
				return "", nil, fmt.Errorf("%s=%s: a number from 1 to %d", k, v, logdirMaxLimit)
			}
			args[k] = n
		case "w": // the time of a deletion in the trash, as the listing gives it
			if !trashWhenRE.MatchString(v) {
				return "", nil, fmt.Errorf("%s=%s: a deletion's time as show trash lists it", k, v)
			}
			args[k] = v
		case "m": // minutes a link lasts
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 1440 {
				return "", nil, fmt.Errorf("%s=%s: minutes, 1 to 1440", k, v)
			}
			args[k] = n
		case "n":
			if _, err := strconv.ParseInt(v, 10, 64); err != nil {
				return "", nil, fmt.Errorf("%s=%s: a time in milliseconds since 1970", k, v)
			}
			args[k] = v
		case "v":
			if !logdirSevs[strings.ToLower(v)] {
				return "", nil, fmt.Errorf("severity=%s: emerg, alert, crit, err, warning, notice, info or debug", v)
			}
			args[k] = strings.ToLower(v)
		case "B": // a boolean argument, sent as one
			if v != "true" && v != "false" {
				return "", nil, fmt.Errorf("%s=%s: true or false", k, v)
			}
			args[k] = v == "true"
		case "b":
			if v != "true" && v != "false" {
				return "", nil, fmt.Errorf("%s=%s: true or false", k, v)
			}
			args[k] = v
		case "h": // get_host_stats: the window of the averages and peaks
			if !flowHostRanges[v] {
				return "", nil, fmt.Errorf("%s=%s: 15m, 1h, 6h, 1d, 7d or 30d", k, v)
			}
			args[k] = v
		case "r":
			if !logdirRangeRE.MatchString(v) {
				return "", nil, fmt.Errorf("%s=%s: a range such as 15m, 1h, 1d or all, or a time", k, v)
			}
			args[k] = v
		case "l":
			if !collectorListRE.MatchString(v) {
				return "", nil, fmt.Errorf("%s=%s: names, addresses or networks, comma separated", k, v)
			}
			args[k] = v
		default:
			if !logdirGlobRE.MatchString(v) {
				return "", nil, fmt.Errorf("%s=%s: a name or address, with * wildcards if you like", k, v)
			}
			args[k] = v
		}
	}
	if len(words) > 0 {
		key := l.spec.words[tool]
		if key == "" {
			return "", nil, fmt.Errorf("show %s takes key=value arguments only", f[1])
		}
		q := strings.Join(words, " ")
		if len(q) > 300 {
			return "", nil, errors.New("the search words are longer than 300 characters")
		}
		if strings.ContainsAny(q, ";|&<>$`\\") || strings.ContainsAny(q, "\x00\r\n\t") {
			return "", nil, errors.New("the search words: no ; | & < > $ ` or \\")
		}
		args[key] = q
	}
	for _, k := range l.spec.required[tool] {
		if _, has := args[k]; !has {
			return "", nil, fmt.Errorf("show %s needs %s=…", f[1], k)
		}
	}
	for k, v := range l.spec.defaults[tool] {
		if _, has := args[k]; !has {
			args[k] = v
		}
	}
	if _, has := args["limit"]; !has && l.spec.limitTools[tool] {
		args["limit"] = 200 // the answer lands in a caller's context: ask for what the collector's own default is, not more
	}
	return tool, args, nil
}

func (l *logdirDev) runShow(ctx context.Context, tool string, args map[string]any) (string, error) {
	v, err := l.m.callPlain(ctx, tool, args)
	if err != nil {
		return "", err
	}
	b, _ := json.MarshalIndent(Redact(v), "", "  ")
	return RedactText(string(b)), nil
}

// RawChange: nothing, as for classic IOS: the collector's MCP endpoint only reads, whatever the key's access.
func (l *logdirDev) RawChange(_ context.Context, _ Raw, dry bool) (RawResult, error) {
	if l.spec.writes != "" {
		return RawResult{DryRun: dry}, errors.New(l.spec.writes)
	}
	return RawResult{DryRun: dry}, errors.New(l.spec.product + "'s MCP endpoint only reads: its settings are changed in its own GUI")
}

// InsightDirector (indir): the clustered network management system, whose MCP endpoint is shaped like the collectors' (an MCP
// key, port 443 of a gateway address, tools that ask the whole cluster and take no node).  show devices [WORDS] [status=…] lists
// the devices it polls; show device NAME [parts=interfaces,health,…] [interface=…] [max_routes=N] is one device's last poll;
// show history device=… kind=if|health|sensors|probe [key=…] [range=…] [points=N] its figures over time; show events [device=…]
// [range=…] [problems_only=true] [max=N] what changed; show inventory [WORDS] the inventory as configured; show nodes, topology and
// host [range=…] the cluster.  Its changes (nms_device_add, nms_device_change, nms_device_move, nms_device_remove, each with
// dry_run) are its own MCP tools, called with device_mcp_write by a caller allowed to change things, and only with an rw key.
var indirSpec = &collectorSpec{kind: "in", product: "InsightDirector",
	shows: map[string]string{"nodes": "list_nodes", "topology": "get_topology", "host": "get_host_stats", "devices": "nms_devices",
		"device": "nms_device", "history": "nms_history", "events": "nms_events", "inventory": "nms_inventory"},
	hostStats: true,
	hostSince: "v37",
	args: map[string]map[string]string{
		"get_host_stats": {"range": "h"},
		"nms_devices":    {"status": "s"},
		"nms_device":     {"device": "s", "parts": "l", "interface": "s", "max_routes": "i"},
		"nms_history":    {"device": "s", "kind": "s", "key": "s", "range": "r", "points": "i"},
		"nms_events":     {"device": "s", "range": "r", "problems_only": "B", "max": "i"},
		"nms_inventory":  {},
	},
	words:    map[string]string{"nms_devices": "filter", "nms_device": "device", "nms_inventory": "filter"},
	alerts:   indirAlerts,
	required: map[string][]string{"nms_device": {"device"}, "nms_history": {"device", "kind"}},
	writes: "InsightDirector's devices are changed with its own tools (nms_device_add, nms_device_change, nms_device_move, " +
		"nms_device_remove, each with dry_run): call them with device_mcp_write, with an rw MCP key as the login's token",
}

// FlowDirector (flowdir): the clustered NetFlow, IPFIX and sFlow collector, the same way, and from v65 its nodes' host statistics:
// show host [range=15m|1h|6h|1d|7d|30d] and Resources (get_host_stats).  show top|timeseries take the report keys
// (by, range, from, to, metric, limit, dedupe, step) and everything else is the filter expression, whose terms are name=value (exporter,
// host, src, dst, port, proto, interface, as) with AND, OR, NOT and brackets: show top by=host range=1d host=10.1.*.* and not port=53; show status, exporters, nodes and topology take none.
var flowReport = map[string]string{"by": "s", "range": "r", "from": "r", "to": "r", "metric": "s", "limit": "i", "dedupe": "s"}

var flowdirSpec = &collectorSpec{kind: "flow", product: "FlowDirector",
	shows: map[string]string{"nodes": "list_nodes", "topology": "get_topology", "status": "flow_status", "exporters": "flow_exporters",
		"top": "flow_top", "timeseries": "flow_timeseries", "host": "get_host_stats"},
	hostStats: true,
	hostSince: "v65",
	args: map[string]map[string]string{
		"get_host_stats": {"range": "h"},
		"flow_top":       flowReport,
		"flow_timeseries": func() map[string]string {
			m := map[string]string{"step": "r"}
			for k, v := range flowReport {
				m[k] = v
			}
			return m
		}(),
	},
	words:      map[string]string{"flow_top": "filter", "flow_timeseries": "filter"},
	limitTools: map[string]bool{},
}

// The product's MCP tools, all of them (mcppass.go).
func (l *logdirDev) MCPTools(ctx context.Context) ([]MCPTool, error) { return l.m.MCPTools(ctx) }
func (l *logdirDev) MCPCall(ctx context.Context, tool string, args map[string]any, allowWrite bool) (any, error) {
	return l.m.MCPCall(ctx, tool, args, allowWrite)
}

// ---- Resources: FlowDirector's get_host_stats (v65 and later) ----

var flowHostRanges = map[string]bool{"15m": true, "1h": true, "6h": true, "1d": true, "7d": true, "30d": true}

// Resources is one cluster node's machine, as FlowDirector measures it (Monitor ▸ Host there): the node the option node names, else
// the node serving the endpoint.  Details.Protocols also has "node" (which one this is) and "nodes": every node of the cluster in
// one line each (CPU, memory and the fullest filesystem now, the average and peak of CPU and memory over the last hour, or why it did
// not answer), so one call covers the whole cluster.  LogDirector (v62 and later) answers the same way.
func (l *logdirDev) Resources(ctx context.Context) (Resources, error) {
	if !l.spec.hostStats {
		return Resources{}, ErrUnsupported
	}
	v, err := l.m.callPlain(ctx, "get_host_stats", map[string]any{"range": "1h"})
	if err != nil {
		if strings.Contains(err.Error(), "unknown tool") {
			return Resources{}, fmt.Errorf("%s has no get_host_stats: it needs %s or later (%w)", l.spec.product, l.spec.hostSince, ErrUnsupported)
		}
		return Resources{}, err
	}
	h, _ := v.(map[string]any)
	nodes := rows(h["nodes"])
	var pick map[string]any
	if l.node != "" {
		var names []string
		for _, n := range nodes {
			addr := str(n["addr"])
			if strings.EqualFold(str(n["name"]), l.node) || addr == l.node || strings.HasPrefix(addr, l.node+":") {
				pick = n
			}
			names = append(names, str(n["name"]))
		}
		if pick == nil {
			return Resources{}, fmt.Errorf("option node %q is not a node of this cluster: %s", l.node, strings.Join(names, ", "))
		}
	} else {
		for _, n := range nodes {
			if boolv(n["this_node"]) {
				pick = n
			}
		}
	}
	now, _ := h["now"].(map[string]any)
	name := str(h["node"])
	if pick != nil {
		name = str(pick["name"])
		now, _ = pick["now"].(map[string]any)
		if now == nil {
			why, label := firstOf(str(pick["error"]), "not reachable"), name
			if a := str(pick["addr"]); a != "" {
				label += " (" + a + ")" // two nodes can have the same host name
			}
			return Resources{}, fmt.Errorf("node %s: %s", label, why)
		}
	}
	if now == nil {
		return Resources{}, errors.New("get_host_stats: no current reading")
	}
	r := resourcesFromHostNow(now)
	r.Details.Protocols["node"] = name
	r.Details.Protocols["nodes"] = flowHostSummary(nodes)
	return r, nil
}

// flowHostSummary is the cluster in one entry per node, small enough to read at a glance.
func flowHostSummary(nodes []map[string]any) []map[string]any {
	out := []map[string]any{}
	for _, n := range nodes {
		e := map[string]any{"name": n["name"], "role": n["role"], "this_node": boolv(n["this_node"]), "reachable": boolv(n["reachable"])}
		if now, ok := n["now"].(map[string]any); ok {
			e["cpu_percent"], e["cores"], e["load"] = now["cpu_pct"], now["cores"], now["load"]
			e["mem_percent"], e["mem_used"], e["mem_total"] = now["mem_pct"], now["mem_used"], now["mem_total"]
			if st := num(now["swap_total"]); st > 0 {
				e["swap_percent"] = num(now["swap_used"]) * 100 / st
			}
			disk, mount := -1.0, ""
			for _, f := range rows(now["fs"]) {
				if p := flt(f["pct"]); p > disk {
					disk, mount = p, str(f["mount"])
				}
			}
			if mount != "" {
				e["disk_percent"], e["disk_mount"] = disk, mount
			}
			e["io_percent"] = now["io_pct"]
		}
		for _, k := range []string{"cpu_avg_pct", "cpu_peak_pct", "mem_avg_pct", "mem_peak_pct", "error"} {
			if v, ok := n[k]; ok {
				e[strings.Replace(k, "_pct", "_percent", 1)] = v
			}
		}
		out = append(out, e)
	}
	return out
}
