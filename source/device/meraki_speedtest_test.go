package device

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMerakiSpeedtest(t *testing.T) {
	oldPoll := merakiPingPoll
	merakiPingPoll = time.Millisecond
	t.Cleanup(func() { merakiPingPoll = oldPoll })
	var sent []string
	model := "MX68"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/api/v1/devices/Q2MX-1111-2222")
		switch {
		case r.Method == "GET" && p == "":
			_ = json.NewEncoder(w).Encode(J{"model": model})
		case r.Method == "POST" && p == "/liveTools/speedTest":
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			j, _ := json.Marshal(b)
			sent = append(sent, string(j))
			w.WriteHeader(201)
			_ = json.NewEncoder(w).Encode(J{"speedTestId": "9", "status": "new"})
		case r.Method == "GET" && p == "/liveTools/speedTest/9":
			_ = json.NewEncoder(w).Encode(J{"speedTestId": "9", "status": "complete", "results": J{"speeds": J{"average": 123.45}}})
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(srv.Close)
	host, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	pn, _ := strconv.Atoi(port)
	drv := openMeraki(t, Device{Name: "mx", Platform: "meraki", Address: host, Port: pn, Insecure: true,
		Options: map[string]string{"serial": "Q2MX-1111-2222"}}, "KEY")
	ctx := context.Background()
	out, err := drv.Show(ctx, "show speedtest interface=wan2")
	if err != nil || !strings.Contains(out, "123.45") || !strings.Contains(out, `"Mbps"`) {
		t.Fatalf("%q %v", out, err)
	}
	if _, err := drv.Show(ctx, "show speedtest"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(sent, " ") != `{"interface":"wan2"} {}` {
		t.Fatalf("sent %v", sent)
	}
	for _, bad := range []string{"show speedtest interface=lan", "show speedtest count=2", "show speedtest serial=Q2AA-BBBB-CCCC"} {
		if _, err := drv.Show(ctx, bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	model = "MS225-24P"
	if _, err := drv.Show(ctx, "show speedtest"); err == nil || !strings.Contains(err.Error(), "MX appliances") {
		t.Errorf("a switch: %v", err)
	}
	if len(sent) != 2 {
		t.Errorf("a refused command ran a test: %v", sent)
	}
	if !SlowShow("show speedtest") || SlowShow("show ping h") || SlowShow("show devices") {
		t.Error("SlowShow")
	}
}
