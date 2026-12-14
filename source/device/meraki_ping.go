package device

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// show ping TARGET [serial=SERIAL] [count=N]: a Meraki device pings a host, through the dashboard's live tools.  The API takes
// it as a POST that starts a job, read back with GET.  It changes nothing, so it is a show: a read-only netdir caller may run
// it, while device_change_raw (any POST) stays for rw callers.  It is the only POST a read sends, to this one fixed path, with
// only the checked target and count.  Meraki itself refuses the POST to a key that may only read.

const merakiPingUse = "show ping TARGET [serial=SERIAL] [count=1-5], TARGET an IP address or a host name"

var (
	merakiPingHostRE = regexp.MustCompile(`^(?i)[a-z0-9_]([a-z0-9_-]{0,62})(\.[a-z0-9_]([a-z0-9_-]{0,62}))*\.?$`)
	merakiJobIDRE    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	merakiTailRE     = regexp.MustCompile(`^\*{4}[A-Z0-9-]{4}$`) // a serial as an MCP caller is shown it
)

// How often a ping job is asked for, and for how long (below the 30 s a device has for a request); variables so tests are quick.
var (
	merakiPingPoll = time.Second
	merakiPingWait = 25 * time.Second
)

// ping runs "show ping"; f is what follows the two words.
func (m *meraki) ping(ctx context.Context, f []string) (string, error) {
	if len(f) == 0 {
		return "", errors.New(merakiPingUse)
	}
	target := f[0]
	if a, err := netip.ParseAddr(target); err == nil {
		if a.Zone() != "" {
			return "", errors.New(merakiPingUse)
		}
	} else if len(target) > 253 || !merakiPingHostRE.MatchString(target) {
		return "", errors.New(merakiPingUse)
	}
	body := map[string]any{"target": target}
	serial := ""
	for _, kv := range f[1:] {
		k, v, _ := strings.Cut(kv, "=")
		switch k {
		case "serial":
			serial = strings.ToUpper(v)
			if !merakiSerialRE.MatchString(serial) && !merakiTailRE.MatchString(serial) {
				return "", fmt.Errorf("%q: serial=Q2XX-XXXX-XXXX, or ****XXXX as show devices gives it", kv)
			}
		case "count":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 5 {
				return "", fmt.Errorf("%q: count is 1 to 5", kv)
			}
			body["count"] = n
		default:
			return "", fmt.Errorf("%q: %s", kv, merakiPingUse)
		}
	}
	serial, err := m.liveSource(ctx, "ping", serial)
	if err != nil {
		return "", err
	}
	job, err := m.liveJob(ctx, "ping", "/devices/"+serial+"/liveTools/ping", "pingId", body, merakiPingWait)
	if err != nil {
		return "", err
	}
	return liveAnswer(job), nil
}

// liveJob starts a live tool with a POST to path and reads the job until it is complete or failed, for at most limit.
func (m *meraki) liveJob(ctx context.Context, what, path, idKey string, body any, limit time.Duration) (map[string]any, error) {
	b, err := m.do(ctx, http.MethodPost, path, body)
	if err != nil {
		var se *statusError
		if errors.As(err, &se) && se.Code == http.StatusForbidden {
			return nil, fmt.Errorf("the dashboard refused the %s: the API key of this device's login must be one that may run live tools (a read-only dashboard administrator's key only reads): %w", what, err)
		}
		return nil, err
	}
	var job map[string]any
	if err := json.Unmarshal(b, &job); err != nil {
		return nil, fmt.Errorf("%s: the answer is not JSON", what)
	}
	id := str(job[idKey])
	if !merakiJobIDRE.MatchString(id) {
		return nil, fmt.Errorf("%s: the dashboard gave no job ID", what)
	}
	wait, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	for {
		st := str(job["status"])
		if st == "complete" || st == "failed" {
			return job, nil
		}
		unfinished := fmt.Errorf("%s %s was sent but had no result in time (status %q): the device may be offline or slow to check in", what, id, st)
		if sleepCtx(wait, merakiPingPoll) != nil {
			return nil, unfinished
		}
		v, err := m.get(wait, path+"/"+id)
		if err != nil {
			if wait.Err() != nil {
				return nil, unfinished
			}
			return nil, err
		}
		o, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s: the dashboard's answer is not a job", what)
		}
		job = o
	}
}

// liveAnswer is a finished job as text, without its callback and address.
func liveAnswer(job map[string]any) string {
	delete(job, "callback")
	delete(job, "url")
	out, _ := json.MarshalIndent(Redact(job), "", "  ")
	return RedactText(string(out))
}

// liveSource is the serial of the device a live tool (what) runs on.  An entry with the option serial is that device only; an
// organization's entry names one of the organization's devices, in full or by the last four characters.
func (m *meraki) liveSource(ctx context.Context, what, asked string) (string, error) {
	tail := strings.TrimPrefix(asked, "****")
	if m.serial != "" {
		if asked == "" || asked == m.serial || merakiTailRE.MatchString(asked) && strings.HasSuffix(m.serial, tail) {
			return m.serial, nil
		}
		return "", errors.New("this entry is one Meraki device and runs " + what + " on it only: leave serial out")
	}
	if asked == "" {
		return "", fmt.Errorf("show %s on an organization needs serial=SERIAL (show devices lists them)", what)
	}
	org, err := m.orgID(ctx)
	if err != nil {
		return "", err
	}
	v, err := m.get(ctx, "/organizations/"+org+"/devices?perPage=1000&serial="+url.QueryEscape(tail))
	if err != nil {
		return "", err
	}
	var found []string
	for _, d := range rows(v) {
		s := strings.ToUpper(str(d["serial"]))
		if merakiSerialRE.MatchString(s) && (s == asked || merakiTailRE.MatchString(asked) && strings.HasSuffix(s, tail)) {
			found = append(found, s)
		}
	}
	switch len(found) {
	case 0:
		return "", errors.New("no device of this organization has that serial")
	case 1:
		return found[0], nil
	}
	return "", errors.New("several devices end in those characters: give the whole serial, or add the device as its own entry with the option serial")
}
