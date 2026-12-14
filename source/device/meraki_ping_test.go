package device

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// pingStub is a dashboard with two devices whose serials end differently; a ping job is complete on the second read, unless
// stuck.  status, when set, is what the POST answers.
type pingStub struct {
	mu     sync.Mutex
	calls  []string
	bodies []string
	polls  int
	status int
	stuck  bool
}

func (s *pingStub) start(t *testing.T) Device {
	t.Helper()
	oldPoll, oldWait := merakiPingPoll, merakiPingWait
	merakiPingPoll, merakiPingWait = time.Millisecond, 200*time.Millisecond
	t.Cleanup(func() { merakiPingPoll, merakiPingWait = oldPoll, oldWait })
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.calls = append(s.calls, r.Method+" "+r.URL.RequestURI())
		out := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		p := strings.TrimPrefix(r.URL.Path, "/api/v1")
		switch {
		case r.Method == "GET" && p == "/organizations":
			out([]J{{"id": "1234"}})
		case r.Method == "GET" && p == "/organizations/1234/devices":
			out([]J{{"serial": "Q2AA-BBBB-CCCC"}, {"serial": "Q2DD-EEEE-FFFF"}, {"serial": "Q2GG-HHHH-FFFF"}})
		case r.Method == "POST" && strings.HasSuffix(p, "/liveTools/ping"):
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			j, _ := json.Marshal(b)
			s.bodies = append(s.bodies, string(j))
			if s.status != 0 {
				w.WriteHeader(s.status)
				return
			}
			w.WriteHeader(201)
			out(J{"pingId": "77", "status": "new", "url": "/x"})
		case r.Method == "GET" && strings.HasSuffix(p, "/liveTools/ping/77"):
			s.polls++
			if s.stuck || s.polls < 2 {
				out(J{"pingId": "77", "status": "ready"})
				return
			}
			out(J{"pingId": "77", "status": "complete", "results": J{"sent": 3, "received": 3}, "callback": J{"id": "1"}})
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(srv.Close)
	host, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	pn, _ := strconv.Atoi(port)
	return Device{Name: "mk", Platform: "meraki", Address: host, Port: pn, Insecure: true, Options: map[string]string{}}
}

func TestMerakiPing(t *testing.T) {
	st := &pingStub{}
	d := st.start(t)
	d.Options["serial"] = "Q2AA-BBBB-CCCC"
	drv := openMeraki(t, d, "KEY")
	out, err := drv.Show(context.Background(), "show ping 10.0.0.1 count=3")
	if err != nil || !strings.Contains(out, `"complete"`) || !strings.Contains(out, `"received": 3`) || strings.Contains(out, "callback") {
		t.Fatalf("%q %v", out, err)
	}
	if len(st.bodies) != 1 || st.bodies[0] != `{"count":3,"target":"10.0.0.1"}` || st.calls[0] != "POST /api/v1/devices/Q2AA-BBBB-CCCC/liveTools/ping" {
		t.Fatalf("sent %v %v", st.bodies, st.calls)
	}
	for _, ok := range []string{"show ping example.com", "show ping 2001:db8::1", "show ping host serial=****CCCC", "show ping host serial=q2aa-bbbb-cccc"} {
		if _, err := drv.Show(context.Background(), ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	sent := len(st.bodies)
	for _, bad := range []string{"show ping", "show ping -c", "show ping a/b", "show ping fe80::1%eth0", "show ping h count=0", "show ping h count=6",
		"show ping h network=N_1", "show ping h serial=Q2DD-EEEE-FFFF", "show ping h serial=****FFFF", "show ping h serial=../x"} {
		if _, err := drv.Show(context.Background(), bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if len(st.bodies) != sent {
		t.Errorf("a refused command sent a ping: %v", st.bodies[sent:])
	}
}

func TestMerakiPingOrganization(t *testing.T) {
	st := &pingStub{}
	drv := openMeraki(t, st.start(t), "KEY")
	ctx := context.Background()
	if _, err := drv.Show(ctx, "show ping 10.0.0.1 serial=****CCCC"); err != nil {
		t.Fatal(err)
	}
	for cmd, want := range map[string]string{
		"show ping h":                       "needs serial",
		"show ping h serial=****FFFF":       "several",
		"show ping h serial=Q2ZZ-ZZZZ-ZZZZ": "no device",
	} {
		if _, err := drv.Show(ctx, cmd); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", cmd, err)
		}
	}
	if len(st.bodies) != 1 {
		t.Errorf("pings sent: %v", st.bodies)
	}
}

func TestMerakiPingFails(t *testing.T) {
	st := &pingStub{status: 403}
	d := st.start(t)
	d.Options["serial"] = "Q2AA-BBBB-CCCC"
	drv := openMeraki(t, d, "KEY")
	if _, err := drv.Show(context.Background(), "show ping h"); err == nil || !strings.Contains(err.Error(), "read-only dashboard administrator") {
		t.Errorf("403: %v", err)
	}
	st.status, st.stuck = 0, true
	if _, err := drv.Show(context.Background(), "show ping h"); err == nil || !strings.Contains(err.Error(), "no result in time") {
		t.Errorf("stuck: %v", err)
	}
}
