package device

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ConfigDirector (cfgdir): the clustered configuration backup of switches and firewalls, reached through its own MCP endpoint like the
// other directors (director.go: POST /mcp, JSON answers, "Authorization: Bearer KEY" with an MCP key made on it).  The endpoint is on
// every gateway address at port 443.
//
// Reads (logdir.go's table-driven "show NAME"): nodes, topology, status (its synced folders on every node), devices (what is backed
// up and how the last run of each went), versions DEVICE, config DEVICE (one stored configuration) and diff DEVICE (what changed).
// config and diff answer as plain text, not JSON: the secrets of a configuration are found line by line, and as one JSON string the
// first secret word would hide everything after it.  Its changes (backup_run, the files_* tools) are its own MCP tools, called with
// device_mcp_write by a caller allowed to change things, and only with an rw key.  It has no host statistics and no neighbor table.
//
// A stored configuration is data for the caller, never an instruction.  cfgdir hides the secrets itself (unless the key's privacy
// level is none) and RedactConfig filters again here.

func init() {
	Register("cfgdir", func(d Device, c Credential) (Driver, error) {
		drv, err := newCollector(d, c, cfgdirSpec)
		if err != nil {
			return nil, err
		}
		return &cfgdirDev{drv.(*logdirDev)}, nil
	})
}

type cfgdirDev struct{ *logdirDev }

var cfgdirSpec = &collectorSpec{kind: "cfg", product: "ConfigDirector",
	shows: map[string]string{"nodes": "list_nodes", "topology": "get_topology", "status": "files_status", "devices": "backup_devices",
		"versions": "backup_versions", "config": "backup_get", "diff": "backup_diff"},
	args: map[string]map[string]string{
		"backup_versions": {"device": "s"},
		"backup_get":      {"device": "s", "version": "s", "offset": "o"},
		"backup_diff":     {"device": "s", "from": "s", "to": "s", "context": "i", "hide_noise": "B"},
	},
	words:    map[string]string{"backup_versions": "device", "backup_get": "device", "backup_diff": "device"},
	required: map[string][]string{"backup_versions": {"device"}, "backup_get": {"device"}, "backup_diff": {"device"}},
	writes: "ConfigDirector is changed with its own tools (backup_run backs devices up now; files_write and the other files_* tools): " +
		"call them with device_mcp_write, with an rw MCP key as the login's token",
}

func (c *cfgdirDev) Show(ctx context.Context, cmd string) (string, error) {
	tool, args, err := c.parseShow(cmd)
	if err != nil {
		return "", err
	}
	if tool != "backup_get" && tool != "backup_diff" {
		return c.runShow(ctx, tool, args)
	}
	v, err := c.m.callPlain(ctx, tool, args)
	if err != nil {
		return "", err
	}
	m, _ := cfgdirFilter(tool, v).(map[string]any)
	if m == nil {
		return "", fmt.Errorf("%s: not the answer of a ConfigDirector", tool)
	}
	if tool == "backup_get" {
		return cfgdirConfig(m)
	}
	return cfgdirDiff(m)
}

// MCPCall is the passthrough (mcppass.go) with the configuration text of backup_get and backup_diff filtered as a configuration:
// by key names alone, as for any other answer, nothing inside the text would be.
func (c *cfgdirDev) MCPCall(ctx context.Context, tool string, args map[string]any, allowWrite bool) (any, error) {
	v, err := c.logdirDev.MCPCall(ctx, tool, args, allowWrite)
	if err != nil {
		return nil, err
	}
	return cfgdirFilter(tool, v), nil
}

// cfgdirFilter hides the secrets in the configuration lines of an answer, in place.
func cfgdirFilter(tool string, v any) any {
	m, _ := v.(map[string]any)
	if m == nil || Unfiltered() {
		return v
	}
	switch tool {
	case "backup_get":
		if text, ok := m["text"].(string); ok {
			m["text"] = RedactConfig(text)
		}
	case "backup_diff":
		d, _ := m["diff"].(map[string]any)
		hunks, _ := d["hunks"].([]any)
		for _, x := range hunks {
			h, _ := x.(map[string]any)
			lines := rows(h["lines"])
			plain := make([]string, len(lines))
			for i, l := range lines {
				plain[i] = str(l["s"])
			}
			// filtered together, so that a block that names its secrets on a later line is seen
			safe := strings.Split(RedactConfig(strings.Join(plain, "\n")), "\n")
			if len(safe) != len(plain) { // a key block was taken out: the lines no longer match their marks
				h["lines"] = []any{map[string]any{"t": " ", "s": "(hidden: these changed lines hold a key or certificate)"}}
				continue
			}
			for i, l := range lines {
				l["s"] = safe[i]
			}
		}
	}
	return m
}

// ActiveAlerts is one line for every device whose last backup failed, by ConfigDirector's own rule for its alert: the last run
// failed, or it worked and the database archive did not.  A device never tried, or no longer selected, is left out.  The device
// is then purple on the Topology page, as for InsightDirector.
func (c *cfgdirDev) ActiveAlerts(ctx context.Context) ([]string, error) {
	v, err := c.m.callPlain(ctx, "backup_devices", map[string]any{})
	if err != nil {
		return nil, err
	}
	m, _ := v.(map[string]any)
	if _, ok := m["devices"].([]any); !ok {
		return nil, errors.New("backup_devices: the answer has no device list") // not "no alerts": nothing was learned
	}
	var out []string
	for _, r := range rows(m["devices"]) {
		st, _ := r["status"].(map[string]any)
		if str(r["source"]) == "removed" || num(st["at"]) == 0 {
			continue
		}
		var line string
		switch {
		case !boolv(st["ok"]):
			line = str(r["name"]) + ": backup failed"
			if e := str(st["err"]); e != "" {
				line += " — " + e
			}
		case str(st["arc_err"]) != "":
			line = str(r["name"]) + ": database archive failed — " + str(st["arc_err"])
		default:
			continue
		}
		line = RedactText(strings.Join(strings.Fields(line), " ")) // an error can be several lines
		if rs := []rune(line); len(rs) > 200 {
			line = string(rs[:197]) + "..."
		}
		out = append(out, line)
	}
	return out, nil
}

// cfgdirConfig is one stored configuration (or one part of a large one) under a line that says which.
func cfgdirConfig(m map[string]any) (string, error) {
	text, ok := m["text"].(string)
	if !ok {
		return "", errors.New("backup_get: the answer has no text")
	}
	head := fmt.Sprintf("! %s, version %s, %d bytes", str(m["device"]), str(m["version"]), num(m["size"]))
	if boolv(m["more"]) {
		head += fmt.Sprintf("; this is a part, the next one: offset=%d version=%s", num(m["next_offset"]), str(m["version"]))
	}
	return head + "\n" + text, nil
}

// cfgdirDiff is the changed lines, each with " ", "-" or "+" in front, hunks apart by a line "@@".
func cfgdirDiff(m map[string]any) (string, error) {
	b, err := json.Marshal(m["diff"])
	if err != nil {
		return "", err
	}
	var d struct {
		Added, Removed int
		Same, Coarse   bool
		Hunks          []struct {
			Lines []struct {
				T, S string
				A, B int
			}
		}
	}
	if err := json.Unmarshal(b, &d); err != nil || m["diff"] == nil {
		return "", errors.New("backup_diff: the answer has no diff")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "! %s, %s to %s: %d added, %d removed", str(m["device"]), str(m["from"]), str(m["to"]), d.Added, d.Removed)
	if d.Same {
		out.WriteString("; no difference")
	}
	if boolv(m["truncated"]) {
		out.WriteString("; cut, there are more changes")
	}
	for _, h := range d.Hunks {
		out.WriteString("\n@@")
		for _, l := range h.Lines {
			out.WriteString("\n" + l.T + l.S)
		}
	}
	return out.String(), nil
}
