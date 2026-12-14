package device

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// show speedtest [serial=SERIAL] [interface=wanN]: an MX appliance measures an uplink, through the dashboard's live tools
// (POST, then GET, as show ping).  Read-only netdir callers may run it.  It fills the uplink while it runs, so it is never
// run by anything but this command.  Meraki marks the API as beta.

const merakiSpeedUse = "show speedtest [serial=SERIAL] [interface=wan1|wan2|wan3|wan4], on an MX"

// merakiSpeedWait is how long a speed test is waited for: below the 60 s a Network Director above waits for an answer.
var merakiSpeedWait = 50 * time.Second

// SlowShow says whether a show command takes longer than a read, so it gets the longer time limit.
func SlowShow(cmd string) bool {
	f := strings.Fields(cmd)
	return len(f) >= 2 && strings.EqualFold(f[0], "show") && strings.EqualFold(f[1], "speedtest")
}

// speedtest runs "show speedtest"; f is what follows the two words.
func (m *meraki) speedtest(ctx context.Context, f []string) (string, error) {
	body := map[string]any{}
	serial := ""
	for _, kv := range f {
		k, v, _ := strings.Cut(kv, "=")
		switch k {
		case "serial":
			serial = strings.ToUpper(v)
			if !merakiSerialRE.MatchString(serial) && !merakiTailRE.MatchString(serial) {
				return "", fmt.Errorf("%q: serial=Q2XX-XXXX-XXXX, or ****XXXX as show devices gives it", kv)
			}
		case "interface":
			if !slices.Contains([]string{"wan1", "wan2", "wan3", "wan4"}, v) {
				return "", fmt.Errorf("%q: interface is wan1, wan2, wan3 or wan4", kv)
			}
			body["interface"] = v
		default:
			return "", fmt.Errorf("%q: %s", kv, merakiSpeedUse)
		}
	}
	serial, err := m.liveSource(ctx, "speedtest", serial)
	if err != nil {
		return "", err
	}
	v, err := m.get(ctx, "/devices/"+serial)
	if err != nil {
		return "", err
	}
	o, _ := v.(map[string]any)
	if model := str(o["model"]); !strings.HasPrefix(strings.ToUpper(model), "MX") {
		return "", errors.New("show speedtest is for MX appliances; this device is " + firstOf(model, "of an unknown model"))
	}
	job, err := m.liveJob(ctx, "speedtest", "/devices/"+serial+"/liveTools/speedTest", "speedTestId", body, merakiSpeedWait)
	if err != nil {
		return "", err
	}
	job["unit"] = "Mbps"
	return liveAnswer(job), nil
}
