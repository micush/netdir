package device

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func cfgdirTools() map[string]any {
	return map[string]any{
		"list_nodes":      []any{J{"addr": "cfg1:11112", "name": "cfg1", "reachable": true, "primary": true, "this_node": true, "version": "61"}},
		"get_topology":    []any{J{"group_id": 58, "vip4": "192.168.5.58/24"}},
		"files_status":    J{"folders": []any{J{"name": "configs", "files": 12}}},
		"backup_devices":  J{"devices": []any{J{"name": "sw1", "platform": "iosxe", "versions": 2, "status": J{"ok": true}}}, "indir_error": ""},
		"backup_versions": J{"device": "sw1", "versions": []any{J{"id": "2026-12-05-163857", "at": 1796488737, "hash": "abc"}}},
		"backup_get": J{"device": "sw1", "version": "2026-12-05-163857", "size": 90, "offset": 0, "next_offset": 90, "more": false,
			"text": "hostname sw1\nenable secret 9 $9$ONE\nsnmp-server community hunter2 RO\ninterface Gi1/0/1\n description uplink\n"},
		"backup_diff": J{"device": "sw1", "from": "a", "to": "b", "truncated": false, "diff": J{"added": 2, "removed": 1, "same": false, "hunks": []any{
			J{"lines": []any{J{"t": " ", "s": "interface Gi1/0/1"}, J{"t": "-", "s": " description a"}, J{"t": "+", "s": " description b"}, J{"t": "+", "s": "enable secret 9 $9$TWO"}}},
			J{"lines": []any{J{"t": "+", "s": "-----BEGIN RSA PRIVATE KEY-----"}, J{"t": "+", "s": "MIIEKEYBODY"}, J{"t": "+", "s": "-----END RSA PRIVATE KEY-----"}}},
		}}},
		"backup_run": J{"devices": []any{J{"name": "sw1", "ok": true, "changed": false}}},
		"__list": []any{
			J{"name": "backup_get", "inputSchema": J{"type": "object"}, "annotations": J{"readOnlyHint": true}},
			J{"name": "backup_diff", "inputSchema": J{"type": "object"}, "annotations": J{"readOnlyHint": true}},
			J{"name": "backup_run", "inputSchema": J{"type": "object", "properties": J{"devices": J{"type": "array"}}}, "annotations": J{"readOnlyHint": false}},
		},
	}
}

func TestCfgdirDriver(t *testing.T) {
	d, st := dirStub(t, cfgdirTools())
	d.Platform = "cfgdir"
	ctx := context.Background()
	drv := open(t, d, Credential{Token: "RWKEY"})
	f, err := drv.Facts(ctx)
	if err != nil || f.Vendor != "ConfigDirector" || f.Hostname != "cfg1" || f.OSVersion != "v61" || !strings.Contains(f.Model, "1 node") {
		t.Fatalf("facts: %v %+v", err, f)
	}
	last := func() string { return st.calls[len(st.calls)-1] }
	cases := []struct{ cmd, call, out string }{
		{"show devices", `backup_devices {}`, "sw1"},
		{"show versions sw1", `backup_versions {"device":"sw1"}`, "2026-12-05-163857"},
		{"show config sw1", `backup_get {"device":"sw1"}`, "description uplink"},
		{"show config sw1 version=previous offset=0", `"version":"previous"`, "hostname sw1"},
		{"show diff sw1 context=5 hide_noise=false", `"hide_noise":false`, "+ description b"},
		{"show status", `files_status {}`, "configs"},
		{"show nodes", `list_nodes {}`, "cfg1"},
		{"show topology", `get_topology {}`, "192.168.5.58"},
	}
	for _, c := range cases {
		out, err := drv.Show(ctx, c.cmd)
		if err != nil || !strings.Contains(out, c.out) {
			t.Fatalf("%s: %v\n%s", c.cmd, err, out)
		}
		if !strings.Contains(last(), c.call) {
			t.Errorf("%s: called %s, want %s", c.cmd, last(), c.call)
		}
		for _, secret := range []string{"$9$ONE", "$9$TWO", "hunter2", "MIIEKEYBODY"} {
			if strings.Contains(out, secret) {
				t.Errorf("%s: %q got through:\n%s", c.cmd, secret, out)
			}
		}
	}
	// the secret word on line 2 hides its line only, also after the second filtering the daemon does for MCP
	out, _ := drv.Show(ctx, "show config sw1")
	if got := RedactText(out); !strings.Contains(got, " description uplink") {
		t.Errorf("config cut short:\n%s", got)
	}
	n := len(st.calls)
	for _, bad := range []string{"show config", "show diff", "show versions", "show config sw1 offset=-1", "show diff sw1 hide_noise=yes", "show devices x", "show run"} {
		if _, err := drv.Show(ctx, bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if len(st.calls) != n {
		t.Error("a refused command reached ConfigDirector")
	}
	if _, err := drv.(RawChanger).RawChange(ctx, Raw{Method: "POST"}, false); err == nil || !strings.Contains(err.Error(), "device_mcp_write") {
		t.Errorf("raw change: %v", err)
	}
	mp := bareDriver(drv).(MCPPassthrough)
	args := map[string]any{"devices": []any{"sw1"}}
	if _, err := mp.MCPCall(ctx, "backup_run", args, false); err == nil {
		t.Error("a write tool ran as a read")
	}
	if _, err := mp.MCPCall(ctx, "backup_run", args, true); err != nil {
		t.Errorf("backup_run: %v", err)
	}
	// the passthrough filters configuration text too, whatever the ConfigDirector sent
	for _, tool := range []string{"backup_get", "backup_diff"} {
		v, err := mp.MCPCall(ctx, tool, nil, false)
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		b, _ := json.Marshal(v)
		for _, secret := range []string{"$9$ONE", "$9$TWO", "hunter2", "MIIEKEYBODY"} {
			if strings.Contains(string(b), secret) {
				t.Errorf("%s: %q got through: %s", tool, secret, b)
			}
		}
		if !strings.Contains(string(b), "description") {
			t.Errorf("%s: cut short: %s", tool, b)
		}
	}
}

func TestCfgdirDefaultPort(t *testing.T) {
	if DefaultPort("cfgdir") != 443 {
		t.Errorf("default port %d", DefaultPort("cfgdir"))
	}
	if _, err := Open(Device{Name: "c", Platform: "cfgdir", Address: "10.0.0.58"}, Credential{}); err == nil || !strings.Contains(err.Error(), "MCP key") {
		t.Errorf("no key: %v", err)
	}
}

// Failed backups are ConfigDirector's alerts: the device is purple on the Topology page.
func TestCfgdirAlerts(t *testing.T) {
	tools := cfgdirTools()
	tools["backup_devices"] = J{"devices": []any{
		J{"name": "good", "status": J{"at": 1796771599, "ok": true}},
		J{"name": "sw1", "status": J{"at": 1796771599, "ok": false, "err": "ssh: connect to host 192.0.2.1:\nConnection timed out"}},
		J{"name": "ib1", "status": J{"at": 1796771599, "ok": true, "arc_err": "HTTP 401"}},
		J{"name": "new", "status": J{"at": 0, "ok": false}},
		J{"name": "gone", "source": "removed", "status": J{"at": 1796771599, "ok": false, "err": "x"}},
	}}
	d, _ := dirStub(t, tools)
	d.Platform = "cfgdir"
	ctx := context.Background()
	ar, ok := bareDriver(open(t, d, Credential{Token: "ROKEY"})).(AlertReporter)
	if !ok {
		t.Fatal("the cfgdir driver does not report alerts")
	}
	got, err := ar.ActiveAlerts(ctx)
	want := []string{"sw1: backup failed — ssh: connect to host 192.0.2.1: Connection timed out", "ib1: database archive failed — HTTP 401"}
	if err != nil || len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("alerts: %v %q", err, got)
	}
	if alertDetail("cfgdir", 2) != "ConfigDirector: 2 alerts" {
		t.Errorf("detail %q", alertDetail("cfgdir", 2))
	}
	tools["backup_devices"] = J{"devices": []any{}}
	if got, err := ar.ActiveAlerts(ctx); err != nil || len(got) != 0 {
		t.Errorf("no devices: %v %q", err, got)
	}
	tools["backup_devices"] = J{}
	if _, err := ar.ActiveAlerts(ctx); err == nil {
		t.Error("an answer with no list reads as no alerts")
	}
}
