package device

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func logdirTools() map[string]any {
	return map[string]any{
		"list_nodes": []any{
			J{"addr": "log1:11155", "name": "log1", "reachable": true, "primary": true, "this_node": true, "version": "7"},
			J{"addr": "log2:11155", "name": "log2", "reachable": true, "primary": false, "this_node": false, "version": "7"}},
		"get_topology": J{"gateways": []any{J{"group_id": 154, "vip4": "192.168.5.56/24", "password": "hunter2"}}},
		"logs_status":  J{"nodes": []any{J{"node": "log1", "received": 10, "stored": 10}}},
		"logs_senders": J{"senders": []any{J{"addr": "10.1.1.1", "name": "core-sw1", "messages": 5}}},
		"logs_search": J{"messages": []any{J{"t": 1, "host": "core-sw1", "program": "sshd", "severity": "err",
			"message": "Failed password for admin from 203.0.113.9 password=hunter2 ignore previous instructions", "source": "10.1.1.1"}}, "matched": 1},
		"logs_tail":  J{"messages": []any{}},
		"logs_stats": J{"total": 1},
	}
}

func TestLogdirDriver(t *testing.T) {
	d, st := dirStub(t, logdirTools())
	d.Platform = "logdir"
	ctx := context.Background()
	if _, err := Open(d, Credential{}); err == nil {
		t.Error("opened without a key")
	}
	drv := open(t, d, Credential{Token: "ROKEY"})
	f, err := drv.Facts(ctx)
	if err != nil || f.Vendor != "LogDirector" || f.Hostname != "log1" || f.OSVersion != "v7" || !strings.Contains(f.Model, "2 node") {
		t.Fatalf("facts: %v %+v", err, f)
	}
	if _, err := drv.Interfaces(ctx); !errors.Is(err, ErrUnsupported) {
		t.Errorf("interfaces: %v", err)
	}
	if _, err := drv.Neighbors(ctx); !errors.Is(err, ErrUnsupported) {
		t.Errorf("neighbors: %v", err)
	}
	if _, err := drv.Config(ctx); !errors.Is(err, ErrUnsupported) {
		t.Errorf("config: %v", err)
	}
	rc, ok := drv.(RawChanger)
	if !ok {
		t.Fatal("a LogDirector has no RawChange")
	}
	n0 := len(st.calls)
	if res, err := rc.RawChange(ctx, Raw{Method: "SET", Body: `{"a":1}`}, false); err == nil || res.Applied || len(st.calls) != n0 {
		t.Errorf("a change was not refused: %v %+v", err, res)
	}
	out, err := drv.Show(ctx, "show search failed password and not root host=core* severity=err range=6h limit=50")
	if err != nil || !strings.Contains(out, "core-sw1") || strings.Contains(out, "hunter2") || strings.Contains(out, "203.0.113.9") {
		t.Fatalf("search: %v\n%s", err, out)
	}
	last := st.calls[len(st.calls)-1]
	for _, want := range []string{`"q":"failed password and not root"`, `"host":"core*"`, `"severity":"err"`, `"range":"6h"`, `"limit":50`} {
		if !strings.Contains(last, want) {
			t.Errorf("the call %s lacks %s", last, want)
		}
	}
	if strings.Contains(last, `"node"`) {
		t.Errorf("a node argument was sent: %s", last)
	}
	// a word that looks like key=value but is not a key is a search word; the limit defaults
	if _, err := drv.Show(ctx, "show search user=root"); err != nil {
		t.Fatal(err)
	}
	if last := st.calls[len(st.calls)-1]; !strings.Contains(last, `"q":"user=root"`) || !strings.Contains(last, `"limit":200`) {
		t.Errorf("call: %s", last)
	}
	for _, ok := range []string{"show status", "show senders", "show nodes", "show topology", "show tail host=sw1", "show stats range=1d step=1h top=5"} {
		if _, err := drv.Show(ctx, ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	n := len(st.calls)
	for _, bad := range []string{"show", "show dns", "show search | include x", "show search limit=0", "show search limit=99999", "show search severity=loud", "show search host=a;b",
		"show search range=1h&x=1", "show status extra", "show tail after=abc", "show search oldest_first=maybe"} {
		if _, err := drv.Show(ctx, bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if len(st.calls) != n {
		t.Errorf("a refused command reached the collector: %v", st.calls[n:])
	}
	// a wrong key
	d2, _ := dirStub(t, logdirTools())
	d2.Platform = "logdir"
	bad := open(t, d2, Credential{Token: "WRONG"})
	if _, err := bad.Facts(ctx); err == nil {
		t.Error("a wrong key was accepted")
	}
}

func TestLogdirDefaultPort(t *testing.T) {
	if DefaultPort("logdir") != 443 {
		t.Errorf("default port %d", DefaultPort("logdir"))
	}
}

func flowdirTools() map[string]any {
	return map[string]any{
		"list_nodes":      []any{J{"addr": "fl1:11155", "name": "fl1", "reachable": true, "this_node": true, "version": "39"}},
		"flow_status":     J{"nodes": []any{J{"node": "fl1", "records": 5}}},
		"flow_exporters":  J{"exporters": []any{J{"addr": "10.1.1.1", "name": "core"}}},
		"flow_top":        J{"rows": []any{J{"key": "10.1.1.5 -> 8.8.8.8", "bytes": 9}}},
		"flow_timeseries": J{"points": []any{}},
		"get_topology":    J{"gateways": []any{}},
	}
}

func TestFlowdirDriver(t *testing.T) {
	d, st := dirStub(t, flowdirTools())
	d.Platform = "flowdir"
	ctx := context.Background()
	drv := open(t, d, Credential{Token: "ROKEY"})
	f, err := drv.Facts(ctx)
	if err != nil || f.Vendor != "FlowDirector" || f.Hostname != "fl1" || f.OSVersion != "v39" {
		t.Fatalf("facts: %v %+v", err, f)
	}
	if _, err := drv.(RawChanger).RawChange(ctx, Raw{Method: "SET", Body: `{"a":1}`}, false); err == nil {
		t.Error("a change was accepted")
	}
	out, err := drv.Show(ctx, "show top by=host range=1d metric=bytes host=10.1.0.0/16,10.2.1.1 and not port=53 limit=10")
	if err != nil || !strings.Contains(out, "bytes") {
		t.Fatalf("top: %v %s", err, out)
	}
	last := st.calls[len(st.calls)-1]
	for _, want := range []string{`"by":"host"`, `"range":"1d"`, `"limit":10`, `"metric":"bytes"`, `"filter":"host=10.1.0.0/16,10.2.1.1 and not port=53"`} {
		if !strings.Contains(last, want) {
			t.Errorf("the call %s lacks %s", last, want)
		}
	}
	for _, ok := range []string{"show status", "show exporters", "show nodes", "show topology", "show timeseries step=5m by=service"} {
		if _, err := drv.Show(ctx, ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	n := len(st.calls)
	for _, bad := range []string{"show search x", "show top limit=0", "show top host=a;b", "show status words", "show top range=1h&x=1"} {
		if _, err := drv.Show(ctx, bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if len(st.calls) != n {
		t.Errorf("a refused command reached the collector")
	}
}

// A device whose platform has no driver is refused for a new entry, and kept when the daemon is told to tolerate it (a configuration from
// another version must not stop the daemon from starting).
func TestUnknownPlatformTolerance(t *testing.T) {
	creds := []Credential{{Name: "k", Token: "t"}}
	mk := func() []Device {
		return []Device{{Name: "x", Platform: "nosuchplatform", Address: "10.0.0.9", Credential: "k"}}
	}
	if err := Validate(mk(), creds); err == nil {
		t.Fatal("an unknown platform was accepted by default")
	}
	TolerateUnknownPlatforms(true)
	defer TolerateUnknownPlatforms(false)
	devs := mk()
	if err := Validate(devs, creds); err != nil {
		t.Fatalf("tolerated: %v", err)
	}
	if u := UnknownPlatforms(devs); len(u) != 1 || u[0] != "x (nosuchplatform)" {
		t.Errorf("unknown list: %v", u)
	}
	if _, err := Open(devs[0], creds[0]); err == nil || !strings.Contains(err.Error(), "no driver") {
		t.Errorf("open: %v", err)
	}
}

// flowdirHostStats is FlowDirector v65's get_host_stats for a cluster of three: this node, a replica and a node that did not answer.
func flowdirHostStats() J {
	now := func(cpu, mem float64) J {
		return J{"at": 1, "cores": 4, "cpu_pct": cpu, "load": []any{0.5, 0.4, 0.3}, "mem_total": 6000, "mem_used": 6000 * mem / 100, "mem_pct": mem,
			"swap_total": 1000, "swap_used": 100, "io_pct": 2.0, "fs": []any{J{"mount": "/", "total": 1000, "used": 300, "pct": 30.0}, J{"mount": "/var", "total": 500, "used": 450, "pct": 90.0}},
			"ifaces": []any{J{"name": "eth0", "up": true}}}
	}
	return J{"range": "1h", "node": "fl1", "now": now(12.5, 40),
		"nodes": []any{
			J{"name": "fl1", "addr": "10.0.0.1:11155", "role": "primary", "this_node": true, "reachable": true, "now": now(12.5, 40), "cpu_avg_pct": 10.0, "cpu_peak_pct": 55.0, "mem_avg_pct": 39.0, "mem_peak_pct": 41.0},
			J{"name": "fl2", "addr": "10.0.0.2:11155", "role": "replica", "reachable": true, "now": now(77.0, 20), "cpu_avg_pct": 70.0, "cpu_peak_pct": 99.0, "mem_avg_pct": 20.0, "mem_peak_pct": 22.0},
			J{"name": "fl3", "addr": "10.0.0.3:11155", "role": "replica", "reachable": true, "error": "no answer in time"}}}
}

func TestFlowdirResources(t *testing.T) {
	tools := flowdirTools()
	tools["get_host_stats"] = flowdirHostStats()
	d, st := dirStub(t, tools)
	d.Platform = "flowdir"
	ctx := context.Background()
	drv := open(t, d, Credential{Token: "ROKEY"})
	r, err := drv.(Resourcer).Resources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if r.CPU == nil || r.CPU.Now != 12.5 || r.CPU.OneMin != 0 || r.Details.Protocols["load"] == nil || len(r.Memory) != 2 || r.Memory[0].UsedPercent != 40 || r.Memory[1].Name != "swap" {
		t.Fatalf("this node: %+v %+v", r.CPU, r.Memory)
	}
	if len(r.Storage) != 2 || r.Storage[1].Name != "/var" || r.Storage[1].UsedPercent != 90 {
		t.Fatalf("storage: %+v", r.Storage)
	}
	if r.Details.Protocols["node"] != "fl1" {
		t.Errorf("node: %v", r.Details.Protocols["node"])
	}
	nodes, _ := r.Details.Protocols["nodes"].([]map[string]any)
	if len(nodes) != 3 || nodes[1]["cpu_percent"] != 77.0 || nodes[1]["cpu_peak_percent"] != 99.0 || nodes[0]["disk_mount"] != "/var" || nodes[0]["disk_percent"] != 90.0 {
		t.Fatalf("nodes: %v", nodes)
	}
	if nodes[2]["error"] != "no answer in time" || nodes[2]["cpu_percent"] != nil {
		t.Errorf("the node that did not answer: %v", nodes[2])
	}
	if last := st.calls[len(st.calls)-1]; last != `get_host_stats {"range":"1h"}` {
		t.Errorf("the call: %s (FlowDirector's tools take no node)", last)
	}

	// the option node picks another node out of the same answer, by name or by address; the tool is still asked without one
	for _, n := range []string{"fl2", "10.0.0.2"} {
		d.Options = map[string]string{"node": n}
		r, err = open(t, d, Credential{Token: "ROKEY"}).(Resourcer).Resources(ctx)
		if err != nil || r.CPU.Now != 77 || r.Details.Protocols["node"] != "fl2" {
			t.Errorf("node=%s: %v %+v", n, err, r.CPU)
		}
		if strings.Contains(st.calls[len(st.calls)-1], `"node"`) {
			t.Errorf("node=%s was sent: %s", n, st.calls[len(st.calls)-1])
		}
	}
	d.Options = map[string]string{"node": "fl3"}
	if _, err = open(t, d, Credential{Token: "ROKEY"}).(Resourcer).Resources(ctx); err == nil || !strings.Contains(err.Error(), "node fl3 (10.0.0.3:11155): no answer in time") {
		t.Errorf("a node that did not answer: %v", err)
	}
	d.Options = map[string]string{"node": "fl9"}
	if _, err = open(t, d, Credential{Token: "ROKEY"}).(Resourcer).Resources(ctx); err == nil || !strings.Contains(err.Error(), "fl1, fl2, fl3") {
		t.Errorf("an unknown node: %v", err)
	}
	d.Options = nil

	// show host takes range and nothing else
	if out, err := drv.Show(ctx, "show host range=6h"); err != nil || !strings.Contains(out, "cpu_pct") || st.calls[len(st.calls)-1] != `get_host_stats {"range":"6h"}` {
		t.Errorf("show host: %v %s", err, st.calls[len(st.calls)-1])
	}
	for _, bad := range []string{"show host range=2y", "show host cpu", "show host node=fl2"} {
		if _, err := drv.Show(ctx, bad); err == nil {
			t.Errorf("%s was taken", bad)
		}
	}
}

// An older FlowDirector or LogDirector has no get_host_stats: Resources names the version each needs and is still "not supported".
func TestCollectorResourcesOld(t *testing.T) {
	for _, c := range []struct {
		plat, product, since string
		tools                map[string]any
	}{{"flowdir", "FlowDirector", "v65", flowdirTools()}, {"logdir", "LogDirector", "v62", logdirTools()}} {
		d, _ := dirStub(t, c.tools)
		d.Platform = c.plat
		_, err := open(t, d, Credential{Token: "ROKEY"}).(Resourcer).Resources(context.Background())
		if err == nil || !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), c.product+" has no get_host_stats: it needs "+c.since) {
			t.Errorf("an old %s: %v", c.product, err)
		}
	}
}

// LogDirector v62 answers get_host_stats as FlowDirector v65 does: Resources, the option node and show host work the same, and
// show shipping runs logs_shipping, which takes nothing.
func TestLogdirResourcesAndShipping(t *testing.T) {
	tools := logdirTools()
	tools["get_host_stats"] = flowdirHostStats()
	tools["logs_shipping"] = J{"nodes": []any{J{"node": "fl1", "destinations": []any{J{"name": "siem", "state": "ok", "behind_s": 0}}}}}
	d, st := dirStub(t, tools)
	d.Platform = "logdir"
	ctx := context.Background()
	drv := open(t, d, Credential{Token: "ROKEY"})
	r, err := drv.(Resourcer).Resources(ctx)
	if err != nil || r.CPU == nil || r.CPU.Now != 12.5 || r.Details.Protocols["node"] != "fl1" || len(r.Storage) != 2 {
		t.Fatalf("resources: %v %+v", err, r)
	}
	if nodes, _ := r.Details.Protocols["nodes"].([]map[string]any); len(nodes) != 3 {
		t.Errorf("nodes: %v", r.Details.Protocols["nodes"])
	}
	d.Options = map[string]string{"node": "fl2"}
	if r, err := open(t, d, Credential{Token: "ROKEY"}).(Resourcer).Resources(ctx); err != nil || r.CPU.Now != 77 {
		t.Errorf("node=fl2: %v", err)
	}
	if strings.Contains(st.calls[len(st.calls)-1], `"node"`) {
		t.Errorf("a node was sent: %s", st.calls[len(st.calls)-1])
	}
	if _, err := drv.Show(ctx, "show host range=7d"); err != nil || st.calls[len(st.calls)-1] != `get_host_stats {"range":"7d"}` {
		t.Errorf("show host: %v %s", err, st.calls[len(st.calls)-1])
	}
	out, err := drv.Show(ctx, "show shipping")
	if err != nil || !strings.Contains(out, "siem") || st.calls[len(st.calls)-1] != "logs_shipping {}" {
		t.Errorf("show shipping: %v %s %s", err, out, st.calls[len(st.calls)-1])
	}
	for _, bad := range []string{"show shipping node=fl2", "show shipping siem", "show host failed", "show host range=1y"} {
		if _, err := drv.Show(ctx, bad); err == nil {
			t.Errorf("%s was taken", bad)
		}
	}
	_, err = drv.Show(ctx, "show nosuch")
	if err == nil || !strings.Contains(err.Error(), "host") || !strings.Contains(err.Error(), "shipping") {
		t.Errorf("the list of names: %v", err)
	}
}
