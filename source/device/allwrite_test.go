package device

import "testing"

// every platform can be changed with device_change_raw: a new driver that cannot is a compile error here, and a new platform that is
// not listed fails the test.
var _ = []RawChanger{(*afc)(nil), (*aoscx)(nil), (*bigip)(nil), (*director)(nil), (*filedirDev)(nil), (*entra)(nil), (*eos)(nil), (*fortios)(nil), (*iosxe)(nil),
	(*meraki)(nil), (*nios)(nil), (*nxos)(nil), (*observium)(nil), (*panos)(nil), (*proxmox)(nil), (*pbs)(nil), (*pdm)(nil), (*technitium)(nil), (*ipfabric)(nil), (*aviatrix)(nil), (*avCoPilot)(nil), (*centreon)(nil), (*junos)(nil), (*nsone)(nil), (*rcode0)(nil), (*vcenter)(nil), (*ios)(nil), (*sdwan)(nil), (*nsxt)(nil), (*aci)(nil), (*unimus)(nil), (*device42)(nil), (*smax)(nil), (*confluence)(nil), (*ad)(nil), (*tools)(nil), (*linux)(nil), (*windows)(nil), (*mediaencoder)(nil), (*logdirDev)(nil), (*cfgdirDev)(nil), (*media)(nil), (*mediaAlerts)(nil)}

func TestEveryPlatformIsWritable(t *testing.T) {
	covered := map[string]bool{"afc": true, "aoscx": true, "bigip": true, "dnsdir": true, "ntpdir": true, "netdir": true, "entra": true, "eos": true, "fortios": true,
		"iosxe": true, "ipfabric": true, "aviatrix": true, "aviatrixcopilot": true, "centreon": true, "junos": true, "nsone": true, "rcode0": true, "vcenter": true, "meraki": true, "nios": true, "nxos": true, "observium": true, "panos": true, "panorama": true, "proxmox": true, "pbs": true, "pdm": true, "technitium": true, "ios": true, "sdwan": true, "nsxt": true, "aci": true, "unimus": true, "device42": true, "smax": true, "confluence": true, "ad": true, "tools": true, "linux": true, "windows": true, "mediaencoder": true, "logdir": true, "filedir": true, "flowdir": true, "indir": true, "cfgdir": true,
		"sonarr": true, "radarr": true, "lidarr": true, "prowlarr": true, "bazarr": true, "qbittorrent": true, "tautulli": true, "seerr": true, "plex": true, "jellyfin": true}
	for _, p := range Platforms() {
		if !covered[p] {
			t.Errorf("platform %s is not in the list of writable drivers: give it a RawChange and add it here", p)
		}
		delete(covered, p)
	}
	for p := range covered {
		t.Errorf("platform %s is listed but not registered", p)
	}
}
