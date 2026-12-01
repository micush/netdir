package device

import (
	"context"
	"strings"
	"testing"
)

func indirTools() map[string]any {
	return map[string]any{
		"list_nodes": []any{
			J{"addr": "in1:11162", "name": "in1", "reachable": true, "primary": true, "this_node": true, "version": "37"},
			J{"addr": "in2:11162", "name": "in2", "reachable": true, "primary": false, "this_node": false, "version": "37"}},
		"get_topology":   J{"gateways": []any{J{"group_id": 1, "vip4": "192.168.5.60/24", "password": "hunter2"}}},
		"nms_devices":    J{"devices": []any{J{"name": "switch1", "platform": "iosxe", "status": "ok", "cpu": 27.0}}},
		"nms_device":     J{"device": "switch1", "facts": J{"vendor": "Cisco", "serial": "FOC123"}, "status": "ok"},
		"nms_history":    J{"t": []any{1, 2}, "values": J{"cpu": []any{1, 2}}},
		"nms_events":     J{"events": []any{J{"device": "switch1", "severity": "bad", "text": "Gi1/0/1 down"}}},
		"nms_inventory":  J{"devices": []any{J{"name": "switch1", "platform": "iosxe"}}},
		"nms_device_add": J{"ok": true, "dry_run": true},
		"get_host_stats": flowdirHostStats(),
		"__list": []any{
			J{"name": "nms_devices", "description": "Managed devices", "inputSchema": J{"type": "object", "properties": J{"filter": J{"type": "string"}}}, "annotations": J{"readOnlyHint": true}},
			J{"name": "nms_device_add", "description": "Add a device", "inputSchema": J{"type": "object", "properties": J{"name": J{"type": "string"}, "platform": J{"type": "string"}, "dry_run": J{"type": "boolean"}}, "required": []any{"name"}},
				"annotations": J{"readOnlyHint": false, "destructiveHint": false}},
		},
	}
}

func TestIndirDriver(t *testing.T) {
	d, st := dirStub(t, indirTools())
	d.Platform = "indir"
	ctx := context.Background()
	drv := open(t, d, Credential{Token: "RWKEY"})
	f, err := drv.Facts(ctx)
	if err != nil || f.Vendor != "InsightDirector" || f.Hostname != "in1" || f.OSVersion != "v37" || !strings.Contains(f.Model, "2 node") {
		t.Fatalf("facts: %v %+v", err, f)
	}
	last := func() string { return st.calls[len(st.calls)-1] }
	cases := []struct{ cmd, want string }{
		{"show devices site=dc1 core status=problems", `{"filter":"site=dc1 core","status":"problems"}`},
		{"show device switch1 parts=interfaces,health interface=Gi1/0 max_routes=50", `"device":"switch1"`},
		{"show history device=switch1 kind=if key=GigabitEthernet1/0/1 range=1d points=200", `"key":"GigabitEthernet1/0/1"`},
		{"show events device=switch1 range=7d problems_only=true max=100", `"problems_only":true`},
		{"show inventory core", `{"filter":"core"}`},
		{"show host range=1d", `{"range":"1d"}`},
		{"show nodes", `{}`},
		{"show topology", `{}`},
	}
	for _, c := range cases {
		out, err := drv.Show(ctx, c.cmd)
		if err != nil || out == "" {
			t.Fatalf("%s: %v", c.cmd, err)
		}
		if !strings.Contains(last(), c.want) {
			t.Errorf("%s: called %s, want %s", c.cmd, last(), c.want)
		}
	}
	if !strings.Contains(st.calls[2], `"parts":"interfaces,health"`) || !strings.Contains(st.calls[2], `"max_routes":50`) {
		t.Errorf("device call %s", st.calls[2])
	}
	if out, _ := drv.Show(ctx, "show topology"); strings.Contains(out, "hunter2") {
		t.Error("a secret got through")
	}
	n := len(st.calls)
	for _, bad := range []string{"show device", "show history device=switch1", "show events problems_only=yes", "show devices status=a;b", "show search x", "show nodes extra"} {
		if _, err := drv.Show(ctx, bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if len(st.calls) != n {
		t.Error("a refused command reached InsightDirector")
	}
	// changes: not as a raw change, but as its own tools through the MCP passthrough, and only as a change
	if _, err := drv.(RawChanger).RawChange(ctx, Raw{Method: "SET", Body: `{"a":1}`}, false); err == nil || !strings.Contains(err.Error(), "device_mcp_write") {
		t.Errorf("raw change: %v", err)
	}
	mp := bareDriver(drv).(MCPPassthrough)
	if _, err := mp.MCPCall(ctx, "nms_device_add", map[string]any{"name": "sw9", "platform": "iosxe", "dry_run": true}, false); err == nil {
		t.Error("a write tool ran as a read")
	}
	if v, err := mp.MCPCall(ctx, "nms_device_add", map[string]any{"name": "sw9", "platform": "iosxe", "dry_run": true}, true); err != nil || v.(map[string]any)["ok"] != true {
		t.Errorf("add: %v %v", v, err)
	}
}

func TestIndirDefaultPort(t *testing.T) {
	if DefaultPort("indir") != 443 {
		t.Errorf("default port %d", DefaultPort("indir"))
	}
	if _, err := Open(Device{Name: "in", Platform: "indir", Address: "10.0.0.60"}, Credential{}); err == nil || !strings.Contains(err.Error(), "MCP key") {
		t.Errorf("no key: %v", err)
	}
}

// InsightDirector's devices with problems are its alerts: the device is purple on the Topology page, as for Observium.
func TestIndirAlerts(t *testing.T) {
	tools := indirTools()
	tools["nms_devices"] = J{"devices": []any{
		J{"name": "fw1", "platform": "fortios", "status": "bad", "detail": "dial tcp: i/o timeout"},
		J{"name": "core1", "platform": "eos", "status": "warn", "peers_down": 2.0},
		J{"name": "sw9", "platform": "iosxe", "status": "orphan"}}, "count": 3}
	d, st := dirStub(t, tools)
	d.Platform = "indir"
	drv := open(t, d, Credential{Token: "ROKEY"})
	ar, ok := bareDriver(drv).(AlertReporter)
	if !ok {
		t.Fatal("the indir driver does not report alerts")
	}
	got, err := ar.ActiveAlerts(context.Background())
	if err != nil || len(got) != 3 {
		t.Fatalf("alerts: %v %q", err, got)
	}
	if got[0] != "fw1: not answering — dial tcp: i/o timeout" || got[1] != "core1: some reads fail (2 routing sessions down)" || got[2] != "sw9: no node of its site answers" {
		t.Errorf("alerts: %q", got)
	}
	if c := st.calls[len(st.calls)-1]; !strings.Contains(c, `"status":"problems"`) {
		t.Errorf("asked %s", c)
	}
	if alertDetail("indir", 3) != "InsightDirector: 3 alerts" {
		t.Errorf("detail %q", alertDetail("indir", 3))
	}
	// the other collectors stay plain: they hold no alerts
	for _, p := range []string{"logdir", "flowdir", "filedir"} {
		d.Platform = p
		if _, ok := bareDriver(open(t, d, Credential{Token: "K"})).(AlertReporter); ok {
			t.Errorf("%s reports alerts", p)
		}
	}
}
