# MCP Network Director

MCP Network Director (`netdir`) is a highly available [MCP](https://modelcontextprotocol.io) gateway to a network's switches and firewalls. An assistant such as Claude connects to one address and can ask any device, or all of them at once, for its facts, interfaces, neighbors and configuration.

What you get:

- **One address that survives a node failure.** Several nodes share a virtual IP (the gateway's **VIP**). The nodes elect a controller among themselves and spread clients across every node. A node can fail or restart without the assistant losing the gateway.
- **Anycast over BGP or OSPF.** A gateway can also announce extra addresses to your routers through FRR, so every site reaches its nearest gateway. A node withdraws them when it cannot answer.
- **One inventory for every vendor.** Devices and their logins live in the cluster's shared settings, so any node can answer for any device. Each platform is a small driver that speaks the device's own API.
- **Read-only first, with guard rails.** Access is by address list or bearer key, and read-only is the default. Device logins and netdir's own keys are never shown to an MCP caller; a device's own secrets (in its configuration) are hidden unless the caller's privacy level is `none`. A device's running configuration is offered (`device_config`) with its secrets hidden by one list of secret words, and `show` takes nothing that writes. Every call is logged.
- **A cluster you manage from any node.** Shared settings, config history, certificates and software updates stay in step across the nodes, through a web GUI or the command line.

## Screenshots

The web GUI, taken in a lab: two Juniper routers and a Centreon server behind one gateway (the devices are test stubs, not real gear).

**Topology**: the gateway, the node serving it, and the devices it answers for.

![Topology: one gateway with its node and three devices](snaps/topology.png)

**Configure ▸ Devices**: the inventory and the logins the devices use (passwords and tokens are masked, and never shown to an MCP caller).

![Configure, Devices: the device inventory and the logins](snaps/configure-devices.png)

**Configure ▸ MCP**: who may use the endpoint, by address or by key, read-only or read-write.

![Configure, MCP: allowed sources and keys](snaps/configure-mcp.png)

**Monitor ▸ Devices**: the devices at a glance, counted by state, with each one's state, platform, address and tags. Ask a device its facts, interfaces or a show command from an assistant over MCP.

## Contents

- [Screenshots](#screenshots)
- [Status](#status)
- [How it works](#how-it-works)
- [Install, upgrade, uninstall](#install-upgrade-uninstall)
- [Managed devices](#managed-devices)
- [Connecting an assistant](#connecting-an-assistant)
- [MCP tools](#mcp-tools)
- [Security](#security)
- [MCP usage](#mcp-usage)
- [Privacy levels](#privacy-levels)
- [Trying a device first: devprobe](#trying-a-device-first-devprobe)
- [Clustering](#clustering)
- [Anycast addresses, BGP and OSPF](#anycast-addresses-bgp-and-ospf)
- [Neighbor discovery (LLDP)](#neighbor-discovery-lldp)
- [DNS registration](#dns-registration)
- [Configuration file](#configuration-file)
- [Build from source](#build-from-source)
- [License](#license)

## Status

| Area | State |
|---|---|
| VIP election, anycast, BGP, OSPF, LLDP, cluster, users, backups, scheduler, updates | built in |
| Device inventory, credentials, MCP device tools | built in |
| Drivers | `linux` (a Linux host over SSH), `ios` (classic Cisco IOS over SNMP, read only), `sdwan` (Cisco Catalyst SD-WAN Manager), `nsxt` (VMware NSX-T), `aci` (Cisco ACI APIC), `unimus` (Unimus config backup), `ad` (Microsoft Active Directory over LDAPS, read only), `iosxe` (Cisco Catalyst over RESTCONF), `nxos` (Cisco Nexus over NX-API), `eos` (Arista over eAPI), `junos` (Juniper Junos over its REST API), `aoscx` (Aruba CX over REST), `fortios` (FortiGate over REST), `panos` and `panorama` (Palo Alto firewalls and Panorama over the XML API), `nios` (Infoblox over WAPI), `technitium` (Technitium DNS Server over its HTTP API), `bigip` (F5 BIG-IP over iControl REST), `meraki` (Cisco Meraki over the Dashboard API), `entra` (Microsoft Entra ID over Microsoft Graph, read only: the devices of a user; browser sign-in or an application), `afc` (Aruba Fabric Composer over its REST API), `proxmox` (Proxmox VE over its REST API), `pbs` (Proxmox Backup Server) and `pdm` (Proxmox Datacenter Manager) over their REST APIs, `observium` and `centreon` (monitoring systems over their REST APIs), `vcenter` (VMware vCenter over its REST API), `nsone` (NS1 hosted DNS over its REST API), `rcode0` (RcodeZero anycast DNS over its REST API), `ipfabric` (IP Fabric over its REST API), `device42` (Device42 inventory over its REST API), `smax` (Micro Focus SMAX service desk over its REST API), `confluence` (Atlassian Confluence, Cloud or Data Center, over its REST API), `aviatrix` (Aviatrix Controller), `aviatrixcopilot` (Aviatrix CoPilot), `dnsdir` (the DNS Director product, over its MCP endpoint), `netdir` (another MCP Network Director; see *Federation*), `logdir` (LogDirector, the syslog collector: read only, its logs searched through `show search …`, and from LogDirector v62 `device_resources` for every node's host), `filedir` (FileDirector file sync, read plus single-file write), `flowdir` (FlowDirector, the flow collector: read only, `show top …`, and from FlowDirector v65 `device_resources` for every node's host), `indir` (InsightDirector, the network management system: `show devices`, `show device NAME`, `show history`, `show events`, `show inventory`, `device_resources` for every node's host, and with an rw key its devices added, changed, moved and removed through `device_mcp_write`; purple on the Topology page while it has devices with problems), `cfgdir` (ConfigDirector, the configuration backup: `show devices`, `show versions DEVICE`, `show config DEVICE`, `show diff DEVICE`, and with an rw key `backup_run` and its other tools through `device_mcp_write`; purple on the Topology page while a backup is failing), the media applications `sonarr`, `radarr`, `lidarr`, `prowlarr`, `bazarr`, `qbittorrent`, `tautulli`, `seerr` (Overseerr, Jellyseerr), `plex` and `jellyfin`, `mediaencoder` (a multi-media[encoder] NVENC HEVC encoder, over its MCP endpoint) |
| Writes to devices | typed port changes (description, shut, no shut, clear counters; `save` for the configuration) from plain English on Catalyst IOS-XE, Nexus NX-OS, Arista EOS, Aruba CX, Meraki switches, Junos, FortiOS and BIG-IP (`device_change`; PAN-OS: clearing interface counters only), and any configuration change on every platform (`device_change_raw`: REST request, PAN-OS action, or CLI lines); an `rw` key, ACL entry or GUI account may, `ro` may not; not yet run on real gear |
| `show` commands, text running-configs | NX-OS, EOS and PAN-OS answer them over their APIs; IOS-XE, ArubaOS-CX and FortiOS need an SSH transport, not built yet; Infoblox and Technitium have none |
| NX-OS, EOS, ArubaOS-CX, PAN-OS, Infoblox and Technitium drivers | built against vendor documentation and a test stub, not yet run on real gear (see the changelog) |
| Web GUI | Configure ▸ Devices edits the inventory and logins, Monitor ▸ Devices lists the devices with their state (right-click a row for the network tools). |

## How it works

A **gateway** is one shared address, its VIP (IPv4, IPv6 or both), served by several nodes. The nodes of a gateway find each other over multicast, or over a unicast list where multicast is blocked, and elect one **controller (AGC)**. The others are **forwarders (AFN)**. The controller answers ARP and IPv6 neighbor solicitations for the VIP with the MAC address of a node chosen by the gateway's load-balancing method, so clients are spread over all the nodes. The MAC is either a virtual one per node, which another node takes over when that node fails, or, in real-MAC mode (the default for a new gateway), the node's own.

Every node that is active or forwarding answers on the VIP (and the other gateway addresses) with a listener of its own on port 443 by default (`settings.mcp_port`). It serves the MCP endpoint, `/mcp`, and the GUI as well, so the console is at `https://VIP/` on whichever node answers, and a sign-in holds on every node of the cluster. To keep the GUI off those addresses, set `web.gateway_gui` to `false` (Configure ▸ Web GUI). The GUI also stays on port 22161 of the node's own addresses. A node whose MCP listener is not serving withdraws its anycast addresses, so traffic goes to a node that can answer.

One answer to an assistant is at most 1 MB by default and is cut, with a note, beyond that; `settings.mcp_max_result_mb` (Configure ▸ MCP ▸ Largest answer) raises it to at most 8. An assistant reads the answer into its context, and 1 MB of text is roughly 250,000 tokens, so ask for less before raising it.

An MCP request for devices is answered by the node that receives it. That node opens the driver for each device the target picks, asks up to 16 devices at a time with a time limit per device, and returns one result per device.

## Install, upgrade, uninstall

Supported systems are Ubuntu, Debian, Fedora, RHEL, Rocky, Alma, Arch and Manjaro, and their derivatives. netdir is Linux-only (macvlan, AF_PACKET, inotify).

```
tar xzf netdir_v3.tgz && cd netdir
sudo ./install.sh [--add-user NAME] [--no-start] [-y] [--dry-run]
sudo netdir-uninstall [--purge]
```

The installer builds netdir from the source tree with Go 1.24 or newer (it fetches a toolchain when the distribution's is too old). It installs only the missing prerequisites: gcc and the PAM headers, iproute2, FRR, nmap, ping and mtr, snmpd and lldpd. Then it sets up the `netdir` group, the PAM service, the systemd unit and `/var/lib/netdir`. Running it again on a newer tree upgrades. A start that fails rolls back to the previous binary.

`QUICKSTART.md` walks through a first gateway and connecting an assistant.

## Managed devices

Devices and their logins go in the shared `settings` block:

```json
"settings": {
  "devices": [
    {"name": "cat9300", "platform": "iosxe", "address": "10.0.0.2", "credential": "cat",
     "insecure": true, "tags": ["site=home", "role=access"]},
    {"name": "fg100e", "platform": "fortios", "address": "10.0.0.1", "credential": "fgt",
     "insecure": true, "tags": ["site=home", "role=firewall"], "options": {"vdom": "root"}},
    {"name": "n9k", "platform": "nxos", "address": "10.0.0.3", "credential": "cat", "insecure": true},
    {"name": "leaf1", "platform": "eos", "address": "10.0.0.10", "credential": "cat", "insecure": true},
    {"name": "dns1", "platform": "technitium", "address": "10.0.0.11", "credential": "pan", "insecure": true},
    {"name": "cx6300", "platform": "aoscx", "address": "10.0.0.6", "credential": "cat", "insecure": true,
     "options": {"api_version": "v10.09"}},
    {"name": "ddi", "platform": "nios", "address": "10.0.0.7", "credential": "cat", "insecure": true},
    {"name": "pa440", "platform": "panos", "address": "10.0.0.4", "credential": "pan", "insecure": true,
     "options": {"vsys": "vsys1"}},
    {"name": "pano", "platform": "panorama", "address": "10.0.0.5", "credential": "pan", "insecure": true,
     "options": {"device_group": "branches"}}
  ],
  "device_credentials": [
    {"name": "cat", "username": "netdir", "password": "…"},
    {"name": "fgt", "token": "…"},
    {"name": "pan", "token": "…"}
  ]
}
```

| Field | Meaning |
|---|---|
| `name` | unique; letters, digits, `.`, `-`, `_` |
| `platform` | `iosxe`, `ios`, `sdwan`, `nsxt`, `aci`, `unimus`, `nxos`, `eos`, `aoscx`, `fortios`, `panos`, `panorama`, `nios`, `technitium`, `bigip`, `meraki`, `entra`, `afc`, `proxmox` (Proxmox VE), `pbs`, `pdm`, `dnsdir`, `netdir`, `logdir`, `filedir`, `flowdir`, `indir`, `cfgdir`, `mediaencoder`, or a media application: `sonarr`, `radarr`, `lidarr`, `prowlarr`, `bazarr`, `qbittorrent`, `tautulli`, `seerr`, `plex`, `jellyfin` |
| `address` | IP address or host name, no port or scheme |
| `port` | the API port; default 443 |
| `credential` | the name of an entry of `device_credentials` |
| `tags` | free-form labels to target groups of devices: `site=dc1`, `edge` |
| `insecure` | skip the certificate check (most devices ship a self-signed one) |
| `ca_pem` | the CA the device's certificate must be signed by, instead of `insecure` |
| `options` | per platform: `vdom` for FortiOS; `vsys` (default `vsys1`) and `device_group` for PAN-OS; `api_version` (default `v10.09`) for ArubaOS-CX; `wapi_version` (default `v2.12`) for Infoblox |
| `disabled` | kept in the inventory, never contacted unless named on purpose |

### Cisco Catalyst (IOS-XE, `iosxe`)

RESTCONF, with HTTP basic authentication as a privilege-15 user. On the switch:

```
ip http secure-server
ip http authentication local
restconf
username netdir privilege 15 secret <password>
```

- **Facts** come from the native and device-hardware models.
- **Interfaces** come from interfaces-oper.
- **Neighbors** are LLDP, plus CDP on ports LLDP has none for.
- **Config** is the native YANG model as JSON, not `show running-config` text.

### Fortinet FortiGate (FortiOS, `fortios`)

The REST API with an API token. Make one under System ▸ Administrators ▸ Create New ▸ REST API Admin; a read-only profile is enough.

- **Facts** come from system status.
- **Interfaces** come from the monitor API, with descriptions and admin state from cmdb.
- **Neighbors** are LLDP, which needs `set lldp-reception enable` on the interfaces.
- **Config** is the backup file.

### Cisco Nexus (NX-OS, `nxos`)

NX-API with HTTP basic authentication as a user with the network-operator role. On the switch: `feature nxapi` (HTTPS on 443 by default; `nxapi https port` changes it).

- Only `cli_show` and `cli_show_ascii` are ever sent, and every command goes through `CheckShow`: nothing that writes.
- **Facts** are `show version` and `show inventory`; **Interfaces** and **Ports** (counters, rates) come from `show interface`.
- **Neighbors** are LLDP and CDP detail, merged by port; a feature that is off is left out.
- **Routes** are `show ip route vrf all` (and IPv6); **Routing** lists OSPF, BGP, EIGRP, IS-IS, RIP, BFD, HSRP, VRRP and more as parts, with `unavailable` saying what a switch did not answer.
- **Firewall** is the ACLs with their match counters, object groups and CoPP; **Resources** are CPU, memory, fans, temperatures and power; **VLANs** are `show vlan brief`.
- **Config** is `show running-config`; **Show** runs one show command as text.
- **API** (`device_api_get`) is the NX-API REST object model (`/api/mo/…`, `/api/class/…`), read after a login whose session is closed again.

### Arista EOS (`eos`)

eAPI, the JSON-RPC interface at `/command-api`, with HTTP basic authentication as a user whose privilege level allows the commands (15 for the running configuration). On the switch: `management api http-commands`, `protocol https` and `no shutdown`.

- Only `runCmds` with the format `json` or `text` is ever sent, one command per request, and every command goes through `CheckShow`: nothing that writes, and no `enable` or `configure`.
- **Facts** are `show version` and `show hostname`; **Interfaces** and **Ports** (counters, rates) come from `show interfaces`; **Neighbors** are `show lldp neighbors detail`.
- **Routes** are `show ip route vrf all` (and IPv6); **Routing** is BGP, OSPF, IS-IS, BFD, VRRP, MLAG, route maps and prefix lists as parts, with `unavailable` saying what a switch did not answer.
- **Firewall** is the access lists (IP, IPv6, MAC) with their counters; **Resources** are memory, CPU (`show processes top once`), fans, temperatures and power supplies; **VLANs** carry their ports.
- **Config** is `show running-config` and **Show** runs one show command, both as the text the CLI prints.
- **API** (`device_api_get`) names a show command as a path and answers its JSON: `/eapi/show/ip/route/vrf/all` is `show ip route vrf all` (`%2F` for a `/` in a word, `?format=text` for text).

### Aruba CX (ArubaOS-CX, `aoscx`)

The REST API (10.04 and later) with a user name and password. The driver logs in once (the credentials in the form body, never in a URL; the login is the only POST), keeps the session and logs out when the request ends. On the switch: `https-server rest access-mode read-only` and `https-server vrf mgmt` (or the VRF it is reached on), and a user in a read-only group. The option `api_version` (default `v10.09`) names the REST version; a release that lacks it answers 404.

- **Facts** are `/system` (status and configuration) and the chassis subsystem; **Interfaces** and **Ports** (statistics, status and configuration as properties) come from `/system/interfaces`.
- **Neighbors** are LLDP, asked per front-panel port that is up.
- **Routes** are every VRF's routes (one entry per next hop); **Routing** is each VRF's BGP, OSPF, OSPFv3 and static routes, route maps and prefix lists.
- **Firewall** is the ACLs with their entries and hit counters, object groups, classes and policies.
- **Resources** are CPU and memory from the subsystems' resource utilization, and fans, temperatures and power supplies; **VLANs** carry the ports of each VLAN.
- **Config** is the running configuration as JSON (`fullconfigs/running-config`). `show` commands are not available: the REST API runs none.
- **API** (`device_api_get`) reads any `/rest/<version>/...` resource; the login and logout resources are refused.

### Infoblox NIOS (`nios`)

The WAPI (`/wapi/<version>/`) with HTTP basic authentication as an admin whose group may read. Only GET is sent; function calls (`_function`), which change things or make backups, are refused. The option `wapi_version` (default `v2.12`) names the WAPI version.

NIOS is a DNS, DHCP and IPAM appliance, not a switch or a firewall, so only what fits is answered:
- **Facts** are the grid member whose VIP or host name is the device's address (the only member if there is one), with its hardware model and serial number and the NIOS version from its upgrade status; for an address that is no member's, the grid's name.
- **Interfaces** are that member's LAN1, LAN2, MGMT and HA addresses (every member's, named `host/lan1`, when the address is no member's).
- **Resources** are the capacity report (objects held against what the hardware is rated for, as storage) and the state of each member's services (DNS, DHCP, ...).
- **API** reads any object type: networks, ranges, zones, records, leases, ... (`/wapi/v2.12/network?_max_results=50`); the catalog lists the types the release has.
- Neighbors, routes, routing, firewall, VLANs, port counters, configuration and `show` answer "unsupported".

### Technitium DNS Server (`technitium`)

The HTTP API (Technitium 15.0 and later) on its HTTPS port, 53443 by default (turn on HTTPS for the web service in Settings ▸ Web Service; the plain-HTTP port is never used). The credential is an API token (Administration ▸ Sessions ▸ Create API Token), sent as `Authorization: Bearer`, never in a URL; or a user name and password, from which the driver logs in and logs out again.

Technitium's API changes things with plain GET requests (a zone is deleted with one), so being a GET is no safeguard here: **only endpoints whose name is `get`, `list` or `query` (or begins with one: `getTop`, `listStoreApps`) are ever sent**, and a token or password parameter in a request is refused.

Technitium is a DNS server and not a switch, so (as with Infoblox) only what fits is answered:
- **Facts** are the server's name, version and uptime; **Interfaces** are the addresses it listens on; **Resources** are the dashboard's statistics for the last hour and day.
- **API** reads everything it lists: zones, records, the cache, blocked and allowed domains, DHCP scopes and leases, apps, the query log (`/api/zones/list`, `/api/dashboard/stats/get?type=LastHour`).
- Neighbors, routes, routing, firewall, VLANs, port counters, configuration (the backup is a file) and `show` answer "unsupported".

### F5 BIG-IP (`bigip`)

iControl REST (BIG-IP 13.1 and later) on port 443, with a user name and password (basic authentication) or an auth token as the credential's token. A user with the Guest or Auditor role reads; changes need an account that may make them. Facts come from `/mgmt/tm/cm/device`; Interfaces are the physical interfaces and the self IPs; Ports are the interface statistics (bits in and out become octets); Routes and Routing are the static routes, BGP, OSPF, BFD and route domains; VLANs carry their tag; Firewall is the AFM policies, rule lists, address and port lists and NAT policies; Resources are CPU, memory, disk and the failover state. The API request reads any `/mgmt/tm/...` path except util, authentication, UCS archives and file transfer. Neighbors, configuration text and `show` answer "unsupported".

### DNS Director (`dnsdir`)

The DNS Director product, managed through its own MCP endpoint (`POST /mcp` on its GUI port, 53853). The credential's token is an **MCP key** made on the director (Configure ▸ Monitoring ▸ MCP ▸ Keys); its `ro` or `rw` is the access, so a `ro` key reads and a `rw` key also changes. A password is not used. The option `node` names the cluster node the tools ask about (an address or host name from the director's node list); without it the node serving the endpoint answers.

- **Facts** are the node and the release (`v635`) from `list_nodes`, with the number of nodes in the cluster; **Interfaces** and **Resources** (CPU, load, memory, swap, file systems, network rate) are the node's host statistics; **Neighbors** are its LLDP neighbors.
- **Show** takes `show NAME [node=… range=… top=… gateway=… transport=…]`, where NAME is one of the director's read tools: `nodes`, `topology`, `gateways`, `alerts`, `log`, `query-stats`, `host-stats`, `server-stats`, `schedule`, `updates`, `node-status`, `lldp`, and `dns`. **API** reads any `/api/…` route of the director's GUI API (the catalog lists them); **Config** is its configuration.
- Each director hides its own secrets in every answer. No ports, routes, VLANs or firewall.
- **Changes** (`device_change_raw`, rw key): method `SET` merges the JSON body into the director's configuration (`{"dns": {"cache_entries": 200000}}`; a dry run asks the director to check it without saving), and `POST` or `PUT` with a path under `/api/` calls a route of its GUI API. The director keeps every configuration change in its own history, which is the way back; netdir does not put it back itself. Login, logout, the session and sign-in routes are refused.

### multi-media[encoder] (`mediaencoder`)

The NVENC HEVC re-encoding daemon (multi-mediaencoder v23 and later), managed through its own MCP endpoint (`POST /mcp` on its web port, 8765). On the encoder: Settings ▸ General ▸ MCP Server ▸ **Generate token**. The credential's token is that token; a password is not used. The encoder has one kind of token, so whoever holds it can also change the encoder: give netdir a token of its own (Revoke ends it at once). Certificate: usually *skip check* (the encoder's is self-signed). The driver checks that the other end says it is a multi-media[encoder] before it asks anything.

- **Facts** are the release (`v23`), the cluster name and node count when the encoder's cluster is on, and the GPU model; **Resources** are the encoder host's CPU, load, memory and swap and its GPU's load, NVENC and NVDEC use, memory, temperature, power and fan (the newest sample of what the encoder keeps). **Config** is the encoder's settings; `cluster_secret`, `plex_token` and `mcp_token` are not in it. No interfaces, neighbors, ports, routes, VLANs or firewall (it is not a network device).
- **Show** takes `show NAME`, where NAME is `status`, `live-session`, `queue`, `log` (`lines=1..2000`), `history`, `history-log` (`id=` from `show history`), `metrics`, `cluster`, `cluster-check`, `schedules`, `quarantine` (what is in quarantine and what the automatic purge would delete next), `scan` (`target=movies|tv|/absolute/dir`: what a job would encode, without encoding or changing anything; needs multi-mediaencoder v25) or `config`. **API** reads the encoder's own routes that have a read tool: `/api/status`, `/api/live-session`, `/api/queue`, `/api/log?n=`, `/api/sessions`, `/api/sessions/ID/lines`, `/api/sys`, `/api/gpu`, `/api/cluster`, `/api/cluster/check`, `/api/quarantine`, `/api/schedules` and `/api/config` (the catalog lists them).
- **Changes** (`device_change_raw`, rw): method `SET` with a JSON object of settings (`{"encode_preset": "slow"}`; only the keys given change, and the encoder checks them as its Settings page does), or method `CALL` with the action as the path and its arguments as the body: `start_job` (`{"target": "movies"}`), `stop_job`, `stop_cluster_jobs`, `drain_node` (`{"drain": true}`), `create_schedule`, `update_schedule`, `toggle_schedule`, `run_schedule`, `delete_schedule`, `clear_queue`, `purge_quarantine`, and `clear_log`, `clear_history` and `clean_temp_files`. The encoder has no dry run: a dry run checks the request here and shows what would be replaced (the current settings, the status or the schedules) and sends nothing. The encoder does not undo a change; `Before` holds what was replaced. Its certificate, the Plex sign-in and every secret cannot be reached, and with `NETDIR_DEVICE_GUARDS=1` `clear_log`, `clear_history`, `clean_temp_files` and changing `allowed_groups`, `session_hours` or `port` are refused too.
- **Deleting the quarantine** (multi-mediaencoder v24 and later): the originals the encoder keeps after an encode are deleted by `device_change_raw` with method `CALL`, path `purge_quarantine` and no body: every file in quarantine is deleted at once (the encoder deletes by age by itself, after `quarantine_days`). Body `{"older_than_days": 30}` deletes only files older than that; `{"dry_run": true}`, or a dry run of the change, asks the encoder what would be deleted and deletes nothing (`Before`). The answer says how many files were deleted and the space freed. The encoder only deletes regular files inside the quarantine folders it made itself (the ones with its marker file), and holds back a file that arrived in the last two minutes. The files are gone for good: with `NETDIR_DEVICE_GUARDS=1` only a dry run is accepted. `show quarantine` says what is there first.
- Tested against a stub of the encoder's endpoint and, for the reads, changes and the quarantine tools, against a real encoder daemon; the numbers from a sampled host or a real GPU are not.

### Media applications (`sonarr`, `radarr`, `lidarr`, `prowlarr`, `bazarr`, `qbittorrent`, `tautulli`, `seerr`, `plex`, `jellyfin`)

The applications of a home media server, each through its own REST API. One engine (`device/media.go`) drives them all from a table each (`device/media_apps.go`).

| Platform | Port | Credential | API root |
|---|---|---|---|
| `sonarr`, `radarr` | 8989, 7878 | token: Settings ▸ General ▸ API Key (sent as `X-Api-Key`) | `/api/v3` |
| `lidarr`, `prowlarr` | 8686, 9696 | token: the API key | `/api/v1` |
| `bazarr` | 6767 | token: Settings ▸ General ▸ API Key (`X-API-KEY`) | `/api` |
| `qbittorrent` | 8080 | the Web UI user name and password (a form login; the SID cookie is kept and never shown, and the driver logs in again on a 403). With the option `auth=none` (the address is in the Web UI's bypass whitelist), there is no login, and the credential needs a token of any value, which is not sent | `/api/v2` |
| `tautulli` | 8181 | token: Settings ▸ Web Interface ▸ API key. Tautulli takes it only in the query (`apikey=`), so it is in every URL. It is taken out of every error and never shown | `/api/v2?cmd=` |
| `seerr` | 5055 | token: Settings ▸ General ▸ API Key (`X-Api-Key`) | `/api/v1` |
| `plex` | 32400 | token: the server's `X-Plex-Token` | `/` |
| `jellyfin` | 8096 | token: Dashboard ▸ API Keys (sent as `Authorization: MediaBrowser Token="…"`) | `/` |

- **Plain HTTP.** These applications serve plain HTTP unless set up for HTTPS. They are the only platforms that take the option `scheme=http`, a deliberate exception to netdir's HTTPS-only rule. Without TLS, the key or password crosses the network in clear, so keep them on a trusted segment. Without the option, they are asked over HTTPS like every other platform (Plex answers HTTPS on 32400 with its own certificate: `insecure`). The option `url_base` is the path an application is served below (`/sonarr` behind a reverse proxy).
- **Facts** give the application, its version and, where the API says it, its uptime. **Interfaces**, **neighbors** and **config** are not offered.
- **Alerts:** the *arr apps and Bazarr report their own health warnings (System ▸ Status) as alerts. Each one shows on the Topology page like an Observium alert.
- **Show** takes `show NAME [id=ID] [name=TITLE] [lines=N] [full=yes] [ARG=VALUE]`. A wrong NAME answers the list of names, and `device_api_catalog` lists them with a line each. Lists come back trimmed to their useful fields, with a count (`full=yes` gives every field). `name=` picks rows by title; a title may hold spaces, and dots in release names count as spaces. Where a read wants an id, a title is accepted and turned into the id: `show episodefiles series=Blue Bloods`, `show albums artist=Portishead`.
- **API reads** (`device_api_get`): any GET below the API root. Keys and passwords in answers are hidden. A key, token or password in the query is refused (the driver adds its own). Refused because they change something with a GET or hand out a key: Plex refresh, terminate, transcode and `/:/` paths, and `/security`; Tautulli commands other than `get_…` (and `get_apikey`); Jellyfin streams and `/Auth`; and every qBittorrent path but its read endpoints (qBittorrent 4 paused torrents with a GET). Plex calls a library's id `key`, a name netdir hides everywhere, so each `key` of a Plex answer is also given as `plex_key`.
- **Changes** (`device_change_raw`, rw): method `CALL` with an action as the path and its arguments as a JSON body, or `POST`, `PUT`, `PATCH` or `DELETE` of a path below the API root (a JSON or form body; PUT, PATCH and DELETE read the path first).
  - **The *arr apps** take any command name of their `/command` endpoint: `CALL RescanSeries {"series": "Blue Bloods"}` sends `POST /api/v3/command {"name": "RescanSeries", "seriesId": 12}`. `show command id=N` follows it.
  - **Bazarr:** `run-task`, `series-action` and `movie-action` (`scan-disk`, `search-missing`, `search-wanted`), and `reset-providers`.
  - **qBittorrent:** `stop`, `start` (pause and resume before Web API 2.11, chosen by the version it reports), `recheck`, `reannounce`, `setLocation`, `setCategory`, `addTags`, `removeTags`, `rename`, `delete`, `createCategory`, `editCategory`, `setPreferences` and `toggleSpeedLimits`. The torrents are named by `hashes` (`h1|h2` or `all`) or by `torrent` (a name).
  - **Tautulli:** any command name (`terminate_session`, `refresh_libraries_list`, `notify`, …), its arguments as the query.
  - **Seerr:** `approve`, `decline`, `retry`, `delete-request`, `request`, `run-job`, `cancel-job`, `flush-cache`, `resolve-issue`, `reopen-issue`, `comment-issue`, `media-status` and `delete-media`.
  - **Plex:** `refresh` (a library, optionally one folder: `path`), `refresh-all`, `refresh-item`, `analyze`, `empty-trash`, `clean-bundles`, `optimize`, `butler-run`, `butler-stop`, `terminate` and `cancel-activity`.
  - **Jellyfin:** `scan-all`, `refresh-item`, `run-task`, `stop-task`, `stop-playback`, `message`, `restart` and `delete-item` (it deletes the files too).
  - **Dry runs:** a dry run reads what the action touches and says what it would send. It sends nothing.
  - **Guards:** with `NETDIR_DEVICE_GUARDS=1`, deletes and restarts are refused (`DELETE`, qBittorrent `delete`, Seerr `delete-*`, Plex `empty-trash` and `clean-bundles`, Jellyfin `restart` and `delete-item`, Tautulli `delete…`, `restart` and `update`).
- Tested against stubs of each API only, built from each application's API documentation. The field names are listed in the changelog. None has been run against a real application yet.

### MCP Network Director (`netdir`): a federation

A device of this platform is **another MCP Network Director**, reached through its own MCP endpoint (`POST /mcp` on its GUI port, 22161) with an **MCP key** as the credential's token (on that director: Configure ▸ Monitoring ▸ MCP ▸ Keys; `ro` is enough to read). Directors linked this way are a federation, a tree: each keeps the logins of its own devices and nothing else, and a client asks the one at the top.

```
clients ▸ netdir1 ▸ netdir2 ▸ technitium
                  ▸ netdir3 ▸ observium
                            ▸ netdir4 ▸ vcenter
```

- **Links go downward.** On netdir1, netdir2 and netdir3 are devices (platform `netdir`, address, key); on netdir3, netdir4 is. A firewall around a DMZ only has to let the director above reach the one inside; the one inside never connects out.
- **The devices below show up like any other.** Monitor ▸ Devices lists them with the others (the *Via* column names the directors between this one and the device, e.g. `netdir3 ▸ netdir4`), with the health the owning director sees, and `list_devices` has them under `remote`. Every device tool (`device_facts`, `device_interfaces`, `device_show`, `device_api_get`, ...) and `/api/devices/query` takes them as a target: a name, `tag:`, `platform:` or `all`. A client connected to netdir1 asks for `vcenter` and does not need to know which director has it.
- **The request goes down and the answer comes up.** netdir1 sends the read to the director that is the next link, with the device's name there; that director asks the device itself, or sends the read down again. The director that holds the login hides the secrets in the answer, so none passes through the others.
- **Names.** A name that another device here already has is shown as `name@director` (the director that has it); ask for it by that name.
- **Reads go down for any target; changes and captures for a device named in it.** `device_change_raw`, `device_change` and `device_capture` with the name of a device below (`vcenter`, `sw1@netdir3`) send the same request, with the name that director knows, to the director it is reached through, and join its answer with this director's own. `all`, `tag:` and `platform:` pick this director's own devices only, so a change never fans out through the federation by accident. Whether it may is decided by the **key** of the link (a read-only key has no write tool there; a read-write one does) and by that director's own ACL and refusals, after this director's own gate for the caller has been passed. Every one is logged here and on the director that makes it. A device's configuration is read through the director that holds the login and is filtered again on the way up.
- **Index.** Each director looks at the directors below it (their `list_devices`) every minute in the background and when someone looks at the device list (at most every 20 seconds), so a chain of directors is ready bottom up. A name that is not in the index yet makes a request look again and wait for it. A director that does not answer is shown in the tooltip of its State, and its devices stay out of the list until it does.
- **Loops and depth.** Directors may link both ways (netdir1 has netdir2 as a device and netdir2 has netdir1). Every device carries the installation that owns it and the installations a request for it goes through; a device of this installation, or one whose way goes through it, is dropped, so nothing that was published comes back, not even from a list a few seconds old. A device reached by two ways is listed once (by the shorter), and a chain is cut at six directors. A director listed by the one it is a device of shows up as a device of that one (harmless).
- **Facts, interfaces, resources and neighbors** of the device itself are the node's; **Show** takes `show devices`, `nodes`, `topology`, `gateways`, `alerts`, `log`, `host-stats`, `schedule`, `updates`, `node-status` and `lldp`; **Changes** (`device_change_raw`, rw key) are `SET` on that director's configuration and `POST` or `PUT` on its API, as for the DNS Director.
- **Alerts stay on the director that owns the device**; the ones above do not collect them.

### Microsoft Entra ID (`entra`)

Microsoft Graph (`https://graph.microsoft.com/v1.0`), **read only**, for one question: which devices belong to a user. Address `graph.microsoft.com` (left empty it is that); `login_host` names another sign-in host for a national cloud (`login.microsoftonline.us` with address `graph.microsoft.us`). Two ways to log in:

- **Browser sign-in** (nothing to register in Entra). Add the device with a **new login and leave user name, password and token empty**, then right-click the device ▸ **Sign in with Microsoft** (or `netdir --device-signin NAME`). The page shows a code and a link; you open it on any computer and sign in (multi-factor included). The device then sees what that account may see: delegated `User.Read.All` and `Device.Read.All` through Microsoft's public client "Microsoft Graph Command Line Tools", with no secret. By default any member of a tenant may read users and their devices; a tenant can restrict that or require consent for that client. The refresh token is kept in the login as `rt:…` (a login with only `rt:` is a login not yet signed in) and is renewed as it is used (saved at most once a day); sign in again when it is revoked or unused for 90 days. Option `tenant` (ID or domain) is optional here; without it the sign-in is to "organizations".
- **Application** (unattended, no person). Register an app in Entra, add the **application** permissions `Device.Read.All` and `User.Read.All` (Microsoft Graph), grant admin consent and create a client secret. The login's **user name** is the application (client) ID and its **password** the secret; option `tenant` is the directory ID or a verified domain. The token is asked for once per connection.

- **Facts**: the tenant's name and ID. No interfaces, neighbors or configuration.
- **Show** `show devices user=<sign-in name | object ID | name>`: the devices the user has **registered** and the devices the user **owns**, each once with a `relation` list, sorted by name (id, deviceId, name, operating system and version, trust type, compliance, managed, last sign-in). A name that matches several users is refused with the candidates listed. `show user user=…` shows the user. The API request reads only `/organization`, `/users`, a user's `registeredDevices` and `ownedDevices`, and `/devices`.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT`, `PATCH` or `DELETE` with a path at `/users`, `/devices`, `/groups` or `/organization` (below `/v1.0`) and a JSON body (`PATCH /devices/{id}` with `{"accountEnabled": false}`). The application needs the matching write permission (for example `Device.ReadWrite.All`). With `NETDIR_DEVICE_GUARDS=1` these are refused (by default they are sent): sign-in methods, passwords and keys, roles and consent, policies, and a user's mail and files. The copy of what the path held is returned as `before`; a Graph change is not put back automatically. Starting a sign-in changes a login, so it needs the access a device change needs (not a read-only account, and there is no MCP tool for it).

### Proxmox Backup Server (`pbs`) and Proxmox Datacenter Manager (`pdm`)

Both have the REST API of Proxmox VE (`https://<host>:PORT/api2/json`, answers `{"data": …}`): Backup Server on port **8007**, Datacenter Manager on port **8443** (a self-signed certificate needs *skip check*). The login is an **API token**: the credential's token is `user@realm!id:secret` (a **colon** before the secret, not the equals sign of Proxmox VE), or its user name is `user@realm!id` and its token the secret. Or a user name with its realm and a password (a ticket; not for an account with two-factor login; the PDM ticket form is not verified). The token is sent as `Authorization: PBSAPIToken=…` or `PDMAPIToken=…`. Give the user and the token the **Audit** permission on `/` to read (a token with privilege separation needs the permission itself).

- **Facts**: the version, the uptime, and the number of datastores (PBS) or remotes (PDM). **Interfaces**: the machine's network.
- **Show** PBS `show NAME [store=NAME]`: `version`, `datastores`, `datastore-usage`, `datastore-config`, `datastore-status`, `groups`, `snapshots`, `namespaces`, `gc`, `sync-jobs`, `verify-jobs`, `prune-jobs`, `remotes`, `traffic-control`, `tasks`, `failed-tasks`, `node-status`, `node-network`, `node-disks`, `node-services`, `node-time`, `node-syslog`, `subscription` (`store=` for the three that read one datastore). PDM `show NAME [remote=NAME]`: `version`, `remotes`, `resources`, `resources-status`, `subscription`, `remote-tasks`, `node-status`, `node-network`, `node-tasks`, `node-services`, `node-time`, `node-syslog`, and per remote `pve-resources`, `pve-nodes`, `pve-qemu`, `pve-lxc`, `pve-tasks`, `pbs-datastores`, `pbs-tasks`. The API request reads any other path below `/api2/json`; users, tokens, permissions, tickets, consoles and file downloads are never read.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT` or `DELETE` with a path and a JSON body. PBS: below `/admin`, `/config` and `/nodes` (a garbage collection or a verify job, a sync or prune job's settings); a change that starts a task is waited for and a failed task is an error with its log. PDM: any path, such as `POST /pve/remotes/NAME/qemu/100/start`; a task it starts is named in the answer and not waited for (read it with `show remote-tasks`).
- **Read and write by access.** A read-only MCP caller (ro key or ACL entry) reads everything above, including the API request on `/admin/...` (datastores, snapshots, jobs) and a datastore, remote or job called `backup` or `access`; a read-write caller also has `device_change_raw`. The Proxmox family (`proxmox`, `pbs`, `pdm`) is checked by its own driver (accounts, consoles, keys, files and the backup protocol are refused by the API's own segments, and secrets in an answer are hidden); the generic list of secret words that guards the other platforms' paths over MCP is not applied to them, because it refused the whole `/admin` tree and anything named `backup`.

> **`rw` means rw.** From v172 an `rw` key is not held back by lists of what is never changed: users, tokens and login, keys and certificates, file operations, deleting infrastructure, and shutting the management port are all sent if the device's own login allows them. A path must still start at the API root and a body must be well formed. The read before a change, put-back, Junos and EOS confirmed commits and the NX-OS checkpoint stay. `ro` keys stay read-only and secrets stay masked on reads. Set `NETDIR_DEVICE_GUARDS=1` in the daemon's environment to turn the old lists back on (the "Never done here" paragraphs below describe them).

- **Refused only with `NETDIR_DEVICE_GUARDS=1`** (off by default; see the note above): users, tokens, permissions and realms; certificates and ACME accounts; consoles and shells; restarting or shutting down the machine; stopping a service; wiping disks; PBS: deleting a datastore, backup group, snapshot or namespace, tape encryption keys, a prune that is not a dry run (`"dry-run": true`), a sync with `remove-vanished`; PDM: removing a remote, rolling back a snapshot, migrating a guest to another cluster. A body that restores (`archive`) is refused, and so is one that purges, except on the deletion of one VM or container (`DELETE …/qemu/ID` or `…/lxc/ID`, where `purge` and `destroy-unreferenced-disks` say how far it goes). An `rw` caller may create, delete and resize VMs and containers on PDM.
- Not run against a real Backup Server or Datacenter Manager; the paths come from Proxmox's API viewers (the PDM ones are the least certain: the API request reaches any path that is wrong in a `show`).

### Proxmox VE (`proxmox`)

Proxmox VE over its REST API (`https://<host>:8006/api2/json`; the port defaults to 8006, and a self-signed certificate needs *skip check*). The login is an **API token** (Datacenter ▸ Permissions ▸ API Tokens): the credential's token is `user@realm!id=secret`, or its user name is `user@realm!id` and its token the secret. A token whose user has only the `PVEAuditor` role reads and nothing more. Or a user name with its realm (`root@pam`) and a password, for which the driver takes a ticket and renews it (not for an account with two-factor login). Option `node` is the node that node-scoped reads ask when none is named (default: the node answering).

- **Facts**: the cluster's name, its node count and the Proxmox VE version. **Interfaces**: the node's network (bridges, bonds, NICs, with address and active state). No neighbors or configuration text.
- **Show** `show NAME [node=N] [vmid=ID]`: `version`, `cluster`, `resources`, `vms`, `storage`, `nodes`, `tasks`, `backups`, `not-backed-up`, `ha`, `ha-resources`, `firewall`, `firewall-options`, `options`, `log`, `pools`; per node `node-status`, `node-network`, `node-disks`, `node-services`, `node-tasks`, `node-storage`, `node-time`, `node-vms`, `node-cts`, `node-syslog`; per guest `vm-config`, `vm-status`, `vm-snapshots`, `vm-firewall`, `vm-agent`, `ct-config`, `ct-status`, `ct-snapshots`, `ct-firewall`, `ct-interfaces`. A guest's node is found from its `vmid`. The API request reads `/version`, `/cluster/…`, `/nodes/…`, `/pools` and `/storage`; accounts, tickets, consoles, ACME accounts, join information and the guest agent's commands and files are never read. Secrets by name (a guest's `cipassword` and the like) are hidden.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT` or `DELETE` with a path below `/nodes`, `/cluster`, `/pools` or `/storage` and a JSON body: start, stop, shut down or reset a guest (`POST /nodes/pve1/qemu/100/status/start`), change its configuration (`PUT …/config`), snapshots, backups (`POST /nodes/pve1/vzdump`), migration, storage, network, HA and firewall settings. A change that starts a task is waited for (up to ten minutes) and answers with how the task ended; a failed task is an error with the last lines of its log. A dry run reads what the path holds now and sends nothing. A `PUT` is not put back on failure (the configuration's digest changes), the copy in `before` shows what was there.
- **Refused only with `NETDIR_DEVICE_GUARDS=1`** (off by default; see the note above): users, roles, permissions, tokens and realms; cluster create, join and removal; rebooting or shutting down a node, or stopping everything on it; stopping a node's services; consoles and shells; certificates; **deleting a storage or its volumes; restoring a backup** (a body with `archive`) **or rolling back a snapshot**; removing or wiping disks; the guest agent's commands and files. They are refused before anything is sent. What an `rw` caller does on a VM or container: **create** (`POST /nodes/N/qemu` or `/lxc` with the guest's parameters; a body with `archive` is a restore and is refused), **delete** (`DELETE /nodes/N/qemu/ID`, with `purge` and `destroy-unreferenced-disks` in the body when its disks and job entries are to go too) and **change CPU, memory and disks** (`PUT …/config` with `cores`, `sockets`, `memory`, a new disk line; `PUT …/resize` with `disk` and `size`).
- **Import**: right-click the Proxmox device ▸ **Import ▸ Devices** (or **Preview**): every **running** VM and container of the cluster becomes a `linux` device (stopped ones are listed as skipped), disabled, no login, tagged `source=proxmox`, `node=…`, `vmid=…` and `type=qemu` or `lxc`. The name is the guest's name; the address is what the QEMU guest agent or the container's `/interfaces` reports while it runs, else a static address in its configuration (cloud-init `ipconfig0`, a container's `net0` `ip=`), else the name itself (tagged `address=name`; it only works if DNS has it). A VM whose `ostype` is Windows (`win*`, `w2k*`, `wxp`, `wvista`) becomes a `windows` device; other `ostype`s, templates and unmanaged containers are listed as skipped, as are guests already in the inventory (same name or address). Give each device a login and enable it before anything contacts it.
- Not run against a real Proxmox.

### Aruba Fabric Composer (`afc`)

The on-site controller for Aruba CX VXLAN/EVPN fabrics, over its REST API (`https://<host>/api/v1`). The login is a user name and password; the driver asks for a token (`POST /api/v1/auth/token`), sends it as the `Authorization` header, renews it when refused and deletes it when it is done (a user may hold ten). Port 443; a self-signed certificate needs *skip check*.

- **Facts**: the fabrics the controller manages. **Show** `show <resource> [name=value …]` reads any resource collection (`show fabrics`, `show switches`, `show vrfs`, `show vlans`, `show vlan_groups`, `show switches name=leaf1`); the AFC's own API Explorer (the ? at the top right of its web page) lists the resources. The API request reads `/<resource>`, `/<resource>/<uuid>` and `/<resource>/<uuid>/<sub resource>`. Users, roles, authentication servers, tokens, keys, licences and backups are never read. Aruba's pages show the resources both below `/api/v1/` and below `/api/v1/api/`; a 404 at the first is tried at the second.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT`, `PATCH` or `DELETE` with a path below `/api/v1/` and a JSON body. A `PUT` keeps the old record and puts it back when the request fails in a way that may have changed something. Not changed: users, roles, authentication, certificates, keys, licences, backups and restores, upgrades, reboots and resets. Not run against a real controller.

NetEdit has no documented API, so it has no driver; the Aruba CX switches it manages can be added directly as `aoscx`.

### Active Directory (`ad`)

Looks up users, computers and groups in a domain over LDAP (`device/ad.go`, standard library). Add a device with the domain controller (or the domain's name, which resolves to one) as its address and a login whose user name is `user@domain`, `DOMAIN\user` or a DN and whose password is that account's; an ordinary domain user can read what is looked up. The connection is always TLS: LDAPS on port 636, or StartTLS on 389 with the option `starttls=true` (a clear-text bind is never made, and a login with no password is refused). Certificate: *skip check*, or the CA's PEM. Option `base` is the search base (`DC=corp,DC=example,DC=com`); by default the controller's own domain.

**Show** takes `show user NAME`, `show computer NAME`, `show group NAME`, the lists `show users NAME` and `show computers NAME` (up to 50 lines) `show domain`, and three searches for accounts that need a look: `show locked` (users with a lockout time), `show disabled` (disabled users that are still in groups) and `show stale users|computers [DAYS]` (enabled accounts with no sign-in for DAYS days, default 90, or never, created before that). NAME is a sign-in name (`jsmith`, `CORP\jsmith`, `jsmith@corp.example.com`), a mail address, a display name or a computer name, or the start of one; an exact match comes first. A user shows: name, account, mail, enabled, locked out, title, department, manager, when the password was last changed and whether it never expires, the last sign-in, groups; a computer: DNS name, operating system, last sign-in, who manages it, groups; a group: its members. Ask the device (MCP `device_show`) with `show user NAME`, `show computer NAME` or `show group NAME`. Facts are the controller's name and the domain level. Only a fixed list of attributes is asked for: passwords and hashes, LAPS and BitLocker secrets and security descriptors are never read. The names are values in the search (BER), not filter text, so a name cannot add to the filter. Nothing is changed (`device_change_raw` is refused). Certificate *skip check* is the device's usual Certificate setting (the LDAPS certificate of a domain controller is often from an internal CA). The troubleshooting (`tshoot user` / `tshoot host`) adds the account as `directory` when an Active Directory device is in the inventory (parameter `ad` picks one of several): enabled, locked out, when the password last changed, last sign-in, groups; for a host the computer account. It does not say where the user is signed in: the directory does not hold that. "Last sign-in" is `lastLogonTimestamp`, which a domain replicates only every 9 to 14 days; "locked out" is the lockout time being set, not a check against the lockout duration. Not run against a real domain controller.

### Unimus (`unimus`)

Unimus keeps the configuration backups of a network's devices. The driver uses its REST API (`https://<host>/api/v3`, Unimus 2.2.0 and later; the driver tries v3 and falls back to v2 by itself; option `api_version` forces one) with an **API token** (Settings ▸ User management) as the login's token. Unimus listens on 8085 in plain HTTP by default; this driver only speaks HTTPS, so put Unimus behind a TLS proxy and set the Port when it is not 443.

- **Server** (no options): **Facts** are its health and the number of devices. **Show** `show health|devices|zones|tags|jobs|backups [name=value …]` (`show devices vendors=Cisco`, `show backups device=10.0.0.5`); the API request reads `/devices`, `/devices/backups`, `/zones`, `/tags`, `/jobs/tasks/status`. The text of a backup is never part of these answers.
- **Backup text**: `show backup <name|address|id>` on the server device gives the latest backup of one device (found by address, by the name Unimus shows, or by ID), secrets hidden.
- **One device** (option `device`: its address as Unimus has it, or its UUID): **Facts** are that device's; **Configuration** is its latest backup, filtered like any configuration over MCP.
- **Changes** (`device_change_raw`, rw key): for example `POST /jobs/backup` to start a backup. With `NETDIR_DEVICE_GUARDS=1` these are refused (by default they are sent): pushing configuration (`jobs/push`), credentials, connections, uploading or deleting backups and deleting devices, zones or schedules.
- **Import**: right-click the server ▸ **Import ▸ Devices**: each device with a known vendor and type is made with the matching platform (`iosxe`, `ios`, `nxos`, `eos`, `aoscx`, `fortios`, `panos`, `junos`, `bigip`, `nios`), disabled, tagged `source=unimus`, `vendor=…` and `type=…`; the others are listed as skipped.
- Not run against a real Unimus: paths and fields come from the published OpenAPI description (the v3 one is a draft); the backup text is read from the Base64 `bytes` field.

### Cisco IOS (`ios`)

Classic Cisco IOS has no REST API, so the driver reads it over **SNMP** (UDP 161; Port empty). It reads facts (system group and ENTITY-MIB: model and serial of the chassis), interfaces and ports (IF-MIB with the 64-bit counters, IP-MIB addresses), LLDP and CDP neighbors, the routing table (IP-FORWARD-MIB) and any subtree by its numeric OID (`show oid 1.3.6.1.2.1.1`, `/oid/…` in `device_api_get`). It cannot read the running configuration, run `show` commands or change anything: SNMP has no way to, and an SSH transport does not exist in this program (netdir uses the standard library only). The subtrees that hold SNMP's own users and communities and the configuration-copy MIBs are never read.

- **v2c:** a login with the community as its **token** (or password) and no user name.
- **v3:** a login with the user name, the authentication passphrase as the password and the privacy passphrase as the token (passphrases are at least 8 characters). Options: `auth` = `md5`, `sha` (the default), `sha224`, `sha256`, `sha384`, `sha512`; `priv` = `aes` (the default when there is a privacy passphrase), `des` or `none`; `snmp_version` = `2c` or `3`. Not offered: AES-192/256 and 3DES.
- Not tried against a real device: the OIDs are those of the standard and Cisco MIBs, and the SNMPv3 implementation is checked against the RFC 3414 key examples and an agent written for the tests.

### Cisco Catalyst SD-WAN (`sdwan`)

The device is the **SD-WAN Manager** (vManage), a user name and a password. The driver logs in (`/j_security_check`), takes the XSRF token, logs in again when the session expires and logs out at the end. Facts name the Manager's version and count the devices it manages; `show <resource> [key=value]` and `device_api_get` read any path below `/dataservice` (`device`, `alarms`, `device/monitor`, `template/device`, …). Accounts, certificates, settings and the session are not read. Changes (`device_change_raw`, rw key): POST, PUT, PATCH or DELETE below `/dataservice/` except accounts, certificates, settings, backups, upgrades and restarts. Not tried against a real Manager.

### VMware NSX-T (`nsxt`)

The device is the **NSX Manager** (give the cluster's address), a user name and a password sent as HTTP basic authentication. Facts: product version, uptime and host name. `show <path> [key=value]` and `device_api_get` read the Manager API (`/api/v1/…`) and the Policy API (`/policy/api/v1/…`; a `show` path that begins with `infra`, `global-infra` or `orgs` is a Policy path). Users, certificates, keys, directory logins, backups and licences are not read. Changes: POST, PUT, PATCH or DELETE below `/api/` and `/policy/api/` except those and upgrades, restarts and the Manager's services (NSX needs the current `_revision` in a PUT, so a PUT is not put back automatically when it fails). Not tried against a real Manager.

### Cisco ACI (`aci`)

The device is the **APIC** (the cluster's address), a user name and a password. Facts are the APIC's own (`topSystem`); interfaces and neighbors (LLDP and CDP) are those of every node of the fabric, named `node-101/eth1/1`; the configuration is the tenants' configuration as the APIC holds it (properties of configuration only, JSON). `show <class> [property=value]` (`show fvTenant`, `show faultInst severity=critical`), `show mo <dn>` and `device_api_get` (`/api/node/class/<class>.json`, `/api/node/mo/<dn>.json`) read the object model. Logins, keys, certificates and communities are not read. Changes: POST or DELETE of `/api/node/mo/<dn>.json` except logins, keys, firmware, restarts, exports and imports. Not tried against a real APIC.

### Cisco Meraki (`meraki`)

The Dashboard API (`https://api.meraki.com/api/v1`), with an **API key** as the credential's token (a dashboard administrator with read-only access makes a key that only reads, and that key cannot ping: see **Ping** below). Address `api.meraki.com` (left empty it is that). A Meraki network is a cloud, so a device here is one of two things:

- **An organization** (no options; option `org` is its ID and may be left out when the key sees only one): **Facts** are the organization's name and its device count; **Interfaces** are the MX uplinks of every appliance (`Q2XX-… wan1`, status, address); **Show** takes `show NAME [network=ID] [serial=SERIAL]` with `networks`, `devices`, `statuses`, `uplinks`, `inventory`, `changes` (the dashboard's change log), `clients`, `ssids`, `vlans`, `firewall`, `device`, `switchports`, `portstatus` and `lldp`; **the API request** reads any `/organizations/…`, `/networks/…` or `/devices/…` path. Administrators, SAML, SNMP, VPN and license paths are refused over MCP, and keys, pre-shared keys and community strings are hidden.
- **One Meraki device** (option `serial=Q2XX-XXXX-XXXX`): its facts (name, model, firmware), a switch's **ports** (name, enabled, status, speed, uplink flag) and interfaces, its LLDP and CDP **neighbors**, and **typed port changes** in plain English with ports as Meraki numbers them (`change the description for ports 1-8 to read "desks"`, `shut down 12`). A switch's uplink port is never shut down, because it would cut the switch off from its dashboard.

**Ping** (`device_show`, so `ro` keys too): `show ping TARGET [count=1-5]` has the Meraki device itself ping an IP address or host name through the dashboard's live tools, waits up to 25 seconds and returns sent, received, loss and latency. An entry with the option `serial` pings from that device only; on an organization add `serial=`, the whole serial or `****XXXX` as `show devices` gives it over MCP. The login's API key must be one that may send a `POST`: Meraki answers 403 to a read-only dashboard administrator's key. Meraki allows one ping every five seconds per device (bursts of five). Seen only against a stub, not a real dashboard.

**Speed test** (`device_show`, so `ro` keys too; MX only): `show speedtest [interface=wan1]` (`wan1` to `wan4`, `wan1` when left out; `serial=` as for ping) returns the average in Mbps. It fills the uplink while it runs, so users on that site can notice. The same API key rule as for ping applies. Meraki marks this API as beta. Seen only against a stub.

**Changes** (`device_change_raw`, rw key): `POST`, `PUT` or `DELETE` with a path below `/organizations/`, `/networks/` or `/devices/` and a JSON body. Meraki has no commit: a change is live at once. A `PUT` keeps the copy of what the path held and puts it back when the request fails in a way that may have changed something (a 5xx, a lost connection); a `POST` or `DELETE` is not undone. With `NETDIR_DEVICE_GUARDS=1` these are refused (by default they are sent): administrators, SAML, login security, SNMP, licenses, the management interface, firmware, reboot, claim, remove, release, clone, combine, split, and deleting an organization, network or device. Options are set in the device dialog (Options) or as `"options": {"serial": "Q2XX-XXXX-XXXX"}` in `devices`. Rate limits (HTTP 429) are waited out twice; lists are asked with `perPage=1000` and further pages are not fetched; the redirect to a regional shard (`nNNN.meraki.com`) is followed with the key, to a `meraki.com`, `.cn`, `.ca` or `.in` host over https only.

### Palo Alto Networks (PAN-OS, `panos`, and Panorama, `panorama`)

The XML API at `/api/`, with an admin's API key as the credential's token, or a user name and password from which a key is made (the only POST sent, with the password in the body, never in a URL). The key travels in the `X-PAN-KEY` header and never reaches an error text. Give the admin an XML API role that allows Operational Requests and Configuration, read only, and **Log** if the logs are to be searched (`device_api_get` with `/api/?type=log&log-type=globalprotect&query=…&nlogs=50`: traffic, threat, url, system, globalprotect, userid, auth and the other log types; the configuration log is not read over MCP). A log search is three GETs on the device (start the job, read it, remove it) and one read for the caller.

- Platform `panos` recognises a Panorama from its system information; `panorama` forces it. Options: `vsys` (default `vsys1`) and, for a Panorama, `device_group`.
- **Facts** are `show system info`; **Interfaces** and **Ports** are `show interface all` and the interface counters, with comments and link state from the configuration; the management interface is included.
- **Neighbors** are LLDP; **Routes** and **Routing** (BGP, OSPF, RIP, BFD, multicast and the virtual routers' configuration) are a firewall's.
- **Firewall** is the rules' hit counters (security, NAT, PBF, decryption, application override), sessions and the policy and object configuration. On a Panorama it is the managed devices, device groups, templates, and shared and device-group rules and objects.
- **Resources** are CPU and memory (from `show system resources`), disks and the environmentals; **VLANs** are the VLAN interfaces.
- **Config** is the running configuration as XML. **Show** takes an operational command as typed on the CLI (`show system info`; a double-quoted word is a value) and is converted to XML; pipes are refused.
- **API** reads `type=op` (a `<show>` command) or `type=config` with `action=show` or `get`; other types, a `key` parameter and anything that writes are refused.
- A Panorama answers no routes, routing or VLANs (`unsupported`). PAN-OS's advanced routing engine's live state is not read.

### Importing devices from a monitor or a manager

Right-click the Observium, IP Fabric, Centreon, Panorama, Proxmox Datacenter Manager, Aruba Fabric Composer, Unimus or Device42 server on a gateway ▸ **Import ▸ Devices** (**Import ▸ Preview** lists them first), or `netdir --device-import SERVER [--dry-run]`, or `POST /api/devices/import {"device":"SERVER","dry_run":true}`. Each device the server knows that has a driver here, and is not in the inventory yet (by name or address), is added **disabled and with no login**, tagged `source=observium|ipfabric|centreon` and `site=LOCATION` (Observium's location, IP Fabric's site) or `poller=NAME` (Centreon); the others are listed as skipped with the reason. Nothing is contacted until you give a device a login and enable it (a disabled device may have none; enabling one without a login is refused when saved). It is a change to netdir, so it is GUI, CLI and API only, never MCP.

The inventory name is the first part of the host name (`lphxpve12.net.axway.int` is `lphxpve12`), without a trailing `-m` or `-new` (`aptxipm02-m` is `aptxipm02`); a device whose name is already in the inventory, or was made earlier in the same import, is skipped. The driver is picked from what the server says each device is: Observium's OS name (ios, iosxe, nxos, eos, junos, fortigate, panos, aoscx, bigip, infoblox, pve); IP Fabric's vendor, family and platform; Centreon's host templates (read from `/configuration/hosts`), where a Cisco template gives `iosxe` and a Nexus one `nxos`. A Proxmox Datacenter Manager gives the nodes of its remotes (`/remotes/remote`): a Proxmox VE remote's as `proxmox`, a Backup Server remote's as `pbs`, tagged `remote=ID` (a node listed by address is named `ID-N`). An Aruba Fabric Composer gives its switches (`/switches`) as `aoscx`, tagged `fabric=NAME`, by their management address (else the switch name). A Panorama gives the firewalls it manages (`show devices all`) as `panos` devices tagged `dg=DEVICE_GROUP`, named by host name. A Centreon host with no network-vendor template is skipped, since Centreon does not otherwise say what a host is. Cisco IOS is imported as `iosxe`, which needs RESTCONF; a classic IOS switch without it will fail until it has it.

### Observium (`observium`)

The REST API of Observium (`https://HOST/api/v0/`; switch it on with `$config['api']['enable'] = TRUE;` in `config.php`; the documentation lists the API as a feature of the Subscription Edition), over HTTPS, port 443. The credential is an **API token** (Profile ▸ API tokens; one made *read only* only reads), sent as a Bearer token, or a **user name and password** (HTTP basic authentication). Neither is ever put in a URL, and reading sends only `GET`. Observium is a monitor, so a device here is one of two things:

- **The Observium server** (no options): **Facts** say how many devices it monitors; **Resources** are the alerts that have failed and the state of every device; neighbors, ports and interfaces answer `unsupported` (ask for a device). **Show** takes
  - `show device NAME`: **everything Observium knows about one monitored device in one answer**: its record, ports, addresses, neighbours, sensors, status indicators, storage, memory pools, processors, inventory, counters, probes, alerts and its recent alert log, with a count of each and a note for a part Observium would not answer. NAME is the host name, a short name that fits exactly one device (`ipam2` finds `ipam2.example.com`), or the Observium device ID; a name that fits several is refused with the list.
  - `show NAME [device=NAME] [filter=value …]` for one list: `devices`, `ports`, `neighbours`, `sensors`, `status`, `storage`, `mempools`, `processors`, `inventory`, `counters`, `probes`, `alerts`, `alert_log`, `address`, `groups`, `maintenance`, `vlans`. With `device=NAME` the list is that device's; any other `filter=value` is passed to Observium (`show alerts status=failed`, `show devices os=ios`, `show ports device=ipam2 ifOperStatus=down`). A list that is not about one device is cut to 500 rows (the answer's `count` says how many there are; `pageno=2` asks for the next page).
- **One monitored device** (option `device`, its host name or Observium device ID): **Facts** (host name, vendor or OS, hardware, version, serial, uptime), **Interfaces** and **Ports** (state, speed, MAC, addresses, every counter and every other field of the port; deleted ports are left out), **Neighbors** (LLDP, CDP and the like, with every field Observium holds; inactive ones are left out), **Resources** (CPU from the processors, memory pools, storage, and sensors with kind, state, reading and units), and `show device` without a name.

**Import the devices it monitors:** see [Importing devices](#importing-devices-from-a-monitor-or-a-manager).

The **API request** (`device_api_get`) reads `/devices/…`, `/ports/…` and the other entities above, and `/openapi.json`, Observium's own description of every answer. SNMP communities and SNMP authentication and privacy passwords in a device's record are hidden everywhere. Option `prefix` is the path Observium is served below (`/observium`). A `429` (Observium throttles) is waited out once.

The documentation of the API gives the shape of an answer for devices only. The driver finds the rows of any answer whatever its wrapper, reads each field under the names Observium's database uses, and **keeps the whole row** next to what it reads from it (`properties`, `detail`, `raw`, `details`), so a field it does not know is still there. **Changes** (`device_change_raw`, rw key): `POST`, `PUT`, `PATCH` or `DELETE` with a path below `/api/v0` and a JSON body (`PATCH /devices/12/`). Users, tokens and login are refused. Observium's documented API is read-only, so whether a request is accepted depends on the edition and build; a refused request changes nothing, and nothing is put back automatically.

### IP Fabric (`ipfabric`)

The REST API of IP Fabric (`https://HOST/api/<version>/`), over HTTPS, port 443. The credential is an **API token** (sent as `X-API-Token`) or a **user name and password** (`POST /auth/login`, then a Bearer token); neither is ever put in a URL. The URL form is found by the driver: IP Fabric 7.5 and later have no version in the path (`/api/snapshots`, the version is the `X-API-Version` header, whose default is used), and 8.1 refuses the old `/api/v8.1/snapshots` (404 `API_NOT_FOUND`); older releases need `/api/v7.3/…`. The driver reads the release from `GET /api/version`, tries the form that fits it first and uses the first that answers; the option `api_version` forces one (`none` for `/api/…`, `v7.3` for `/api/v7.3/…`); the option `snapshot` (default `$last`) picks the snapshot the tables are read from. IP Fabric models a whole network, so the device here is the IP Fabric server:

- **Facts**: the release and how many devices the snapshot holds. **Interfaces**: the interfaces table, named `hostname:interface` (up to 5000 rows). No neighbors, routes or configuration through the named tools.
- **Show** (`device_show`): `show devices|interfaces|sites|hosts|arp|snapshots [snapshot=ID] [columns=a,b] [limit=N] [start=N] [sort=col|-col] [column=value ...]` (`*` in a value is a substring match), `show tables/<section>/<table>` for any other table, **`show device NAME`**: the record, interfaces and ARP entries of one discovered device in one answer, and **`show diagnose`**: sends a fixed set of requests (version, `/os/version` with and without the credential, snapshots, two tables) and lists what IP Fabric answered to each, to tell a wrong path from a refused credential.
- **API request** (`device_api_get`): `/tables/<section>/<table>?columns=a,b&limit=100&snapshot=$last&column=value` (IP Fabric reads tables with POST; the driver sends that read), `/snapshots`, `/jobs`, `/version`, `/os/version`.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT`, `PATCH` or `DELETE` with a path below `/api/<version>` and a JSON body: lock, unlock, load, unload and delete snapshots, start a discovery, add or rediscover devices. Users, tokens, login, single sign-on, licences and the system are refused only with `NETDIR_DEVICE_GUARDS=1`. A dry run returns the copy of what the path holds; nothing is put back automatically.

The column names are those IP Fabric documents for these tables. A column a release does not have is refused by the server (the driver then retries with a minimal set); pick columns with `columns=`. Secrets found by name in an answer are hidden. IP Fabric was written against its documentation only and has not been run against a live IP Fabric; the sign-in with a user name and password in particular.

### Aviatrix Controller (`aviatrix`)

The Aviatrix Controller's API (`https://HOST/v2/api`; option `api_path` for another, such as `/v1/api`), over HTTPS, port 443. Every call is an *action* with parameters, sent as a form; the answer is `{"return": true|false, "results": …, "reason": "…"}`. The credential is the controller's **user name and password**: the driver asks for an API token (`get_api_token`), signs in with it (`login`, header `X-Access-Key`), keeps the session ID (CID) and sends it in the form of each call (never in a URL; reads are POSTs too). An expired session is renewed once. The device is the controller:

- **Facts**: the release and how many gateways it manages. **Interfaces**: the gateways, with state, addresses, size, cloud and region.
- **Show** (`device_show`): `show gateways|transit|spoke|peerings`, **`show gateway NAME`** (summary, details and transit peerings of one gateway in one answer) and `show ACTION [name=value …]` for any read action (`list_…`, `get_…`, `show_…`).
- **API request** (`device_api_get`): `/ACTION?name=value`, the same reads. Actions whose names speak of users, administrators, passwords, keys, certificates, tokens, SAML, LDAP, single sign-on, licences or backups are refused.
- **Changes** (`device_change_raw`, rw key): method `POST`, body `{"action": "edit_gw_config", "gateway_name": "gw1", …}` or `action=…&name=value`; the session ID is added. Login, users and administrators, credentials, backups and restores, and deleting a gateway, and any parameter named like a password, key or token, are refused only with `NETDIR_DEVICE_GUARDS=1`. A dry run returns the gateway's details when a `gateway_name` is given; nothing is put back automatically. No reboot: no action for it is known.

The action names and result fields are those of Aviatrix's Terraform provider. This driver has been tested against a stub only, never a real controller. (Until v206 this platform was listed as just "Aviatrix"; its stored name `aviatrix` is unchanged.)

### Aviatrix CoPilot (`aviatrixcopilot`)

Aviatrix CoPilot's **Network Insights API** (the metrics and status APIs), over HTTPS, port 443, the CoPilot's own address. The credential is the API key, in the login's **token** (CoPilot ▸ Settings ▸ Configuration ▸ General ▸ Features ▸ Network Insights API makes it; header `Authorization: Bearer KEY`, never in a URL); a user name and password are not used. Read only: the API has no change. The device is the CoPilot, not the Controller (that is `aviatrix`).

- **Facts**: how many gateways, tunnels and BGP neighbors CoPilot reports, and how many are up, down or degraded. **Interfaces**: the gateways with their state.
- **Show** (`device_show`): `show status|gateways|tunnels|bgp`, `show metrics [gateway=NAME]` (CPU, memory and vCPU use, and rates and drops per interface) and `show gateway NAME` (state, tunnels, BGP neighbors and metrics of one gateway).
- **API request** (`device_api_get`): `/status-api/v1/` and `/metrics-api/v1/gateways`, given as JSON read from CoPilot's Prometheus text, or CoPilot's own JSON with `?format=json`.
- **Changes**: none; `device_change_raw` refuses. A wrong or expired key (HTTP 403) and an API that is off or missing (HTTP 404) get a plain message.

The driver reads the Prometheus text form of the two endpoints (the form Aviatrix documents field by field) and has been tested against a stub only, never a real CoPilot.

### Centreon (`centreon`)

The REST API v2 of Centreon (`https://HOST/centreon/api/latest/`), over HTTPS, port 443. Option `prefix` says where Centreon is below the host (`/centreon` by default, `none` for the root), option `api_version` fixes a release (`24.04`) instead of `latest`. The credential is an **API token** (a personal access token, Centreon 23.10 and later; sent as `X-AUTH-TOKEN`) or a **user name and password** (`POST /login`, then the session token in `X-AUTH-TOKEN`; an expired session is renewed once). Neither is ever put in a URL.

The device is the Centreon central server:

- **Facts**: the platform version and how many hosts it monitors. **Interfaces**: the monitored hosts (up to 5000), with address, poller, and up or not.
- **Show** (`device_show`): `show platform|pollers|hostgroups|servicegroups|downtimes`, `show hosts [status=down|unreachable|up|pending] [search=TEXT] [limit=N]`, `show services [host=NAME] [status=ok|warning|critical|unknown|problem] [search=TEXT] [limit=N]`, `show problems` (hosts that are not up, services that are not ok) and **`show host NAME`** (name, alias, address or ID): the monitoring record, the configuration, the services with their status and the recent timeline of one host in one answer. A part the user may not read is named under `errors`; the rest is still answered.
- **API request** (`device_api_get`): any read below `/monitoring`, `/configuration` and `/platform`; lists take `limit`, `page`, `sort_by` and `search`. Users, contacts, access rights, tokens, authentication and administration are refused. The prefix and `/api/latest` may be left out or given.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT`, `PATCH` or `DELETE` below `/monitoring` (acknowledge, downtime, check, submit result) and `/configuration` (hosts, services, templates, groups, commands, pollers) with a JSON body. Centreon applies a configuration change to the pollers only when it is exported: send the request with *save* (it posts to `/configuration/monitoring-servers/generate-and-reload`, Centreon 23.10 and later) or export from the web interface. A dry run returns the copy of what the path holds; nothing is put back automatically. Commands defined in `/configuration/commands` run on the pollers: give that access only to keys that should have it.

Secrets found by name in an answer (SNMP communities, passwords, tokens) are hidden. The field names are those of Centreon's API documentation; `show host` keeps the whole record, so a field a release names otherwise is still shown. This driver has been tested against a stub only, never a real Centreon.

### Windows host (`windows`)

A Windows host over **OpenSSH** and PowerShell. On the host: the *OpenSSH Server* optional feature (Windows 10, 11, Server 2019 and later: `Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0`, then `Start-Service sshd` and `Set-Service sshd -StartupType Automatic`). The transport is the Linux driver's (the system `ssh`, a password through `SSH_ASKPASS` or a PEM private key as the token, host keys learned on first use, `insecure` to skip the check, port 22). The login is `user`, `DOMAIN\user` or `user@domain`; for an administrator's key the public key goes in `C:\ProgramData\ssh\administrators_authorized_keys`. The script is base64-encoded into one line of PowerShell that decodes and runs it and is fed to `powershell -Command -` on standard input, so cmd.exe's quoting and its line length do not matter. A user in Administrators has a full token over OpenSSH, so no sudo-like step exists.

- **Reads**: facts (host name with its domain, edition, version, uptime, model, serial), interfaces and ports with counters (`Get-NetAdapter`, `Get-NetAdapterStatistics`, `Get-NetIPAddress`), routes, resources (CPU load, memory, fixed disks) and a configuration of `ipconfig /all`, `route print`, DNS client, firewall profiles and the enabled inbound rules. No neighbors: Windows has no LLDP. `device_show` takes `show ip|links|routes|neighbors|ports|services|service NAME|processes|eventlog [N]|log System|Application|Security|Setup [N]|disk|memory|cpu|version|firewall|dns|time|users|updates|shares`, with the usual `| include|exclude|begin|head|last|count`; nothing else is run.
- **Typed changes** (`device_change`, rw key): shutdown and no shutdown (`Disable-NetAdapter`, `Enable-NetAdapter`). An adapter's name has spaces (`Ethernet 2`), so type `ethernet2`; it is matched to the host's own name. An adapter has no description to set and no counters to clear.
- **Raw changes** (`device_change_raw`, rw key): `lines` of PowerShell, one script with `$ErrorActionPreference = 'Stop'`, so the first line that fails ends the run. There is no rollback; the result says what ran. A line that restarts or powers off the host is accepted and the dropped connection counts as success.
- **Import**: Windows VMs of a Proxmox VE host import as `windows` devices.
- Tested on real Windows hosts, besides the unit tests (canned PowerShell JSON and a stand-in `ssh`).

### Linux host (`linux`)

A Linux host over SSH. The daemon runs the OpenSSH client (`ssh`; install `openssh-client`, or set `NETDIR_SSH` to its path), the way the SFTP backup does, so there is no new dependency. The login is a user name with a **password** (given to ssh through `SSH_ASKPASS`, never on a command line, and to `sudo -S` for what needs root) or an SSH **private key** as the credential's token (PEM). With neither, the daemon's own keys and agent are tried and `sudo -n` is used. The host key is learned on first contact (`StrictHostKeyChecking=accept-new`, kept in `NETDIR_SSH_KNOWN_HOSTS` or the user's cache folder) and checked after that; `"insecure": true` skips the check. Port 22. Option `sudo` = `no` runs everything as the login user; a login as `root` never uses sudo. The host needs a POSIX `sh` and `base64`; the script is sent base64-encoded, so the login shell does not matter.

- **Reads**: facts (host name, distribution, kernel, uptime, model), interfaces (`ip -j addr`, with the interface alias as the description), ports with the kernel's counters, routes, resources (load per CPU, memory, file systems, temperatures), LLDP neighbors when `lldpd` runs, and a configuration made of addresses, routes, rules, resolver, netplan, ifupdown and systemd-networkd files, `/etc/hosts`, and (through sudo) the firewall. NetworkManager and wpa_supplicant files are not read. `device_show` takes `show ip|links|routes|neighbors|ports|services|service NAME|logs [N]|log UNIT [N]|disk|memory|cpu|processes|version|firewall|dns|time|users`, with `| include|exclude|begin|head|last|count`; nothing else is run.
- **Typed changes** (`device_change`, rw key): description (the interface alias), shutdown and no shutdown, through `ip link set`. They are what the running kernel has until the host restarts; `save` has nothing to save and says so. Counters cannot be cleared.
- **Raw changes** (`device_change_raw`, rw key): `lines` of shell, run as root through sudo as one script with `set -e`, in order, stopping at the first that fails. A Linux host has no transaction: the result says what ran, nothing is undone, and a line that cuts the SSH access cuts it. A line that restarts or powers off the host is accepted and the dropped connection is taken as success.
- Tested on real Linux hosts, besides the unit tests (a stand-in `ssh`, canned `ip -j` and `lldpctl -f json` output).

### Juniper Junos (`junos`)

Junos through its REST API: every RPC is `https://HOST:3443/rpc/<rpc-name>?<arguments>` (GET), or `POST /rpc` with the RPC as XML. On the device: `set system services rest https port 3443 server-certificate <name>` (HTTPS only; the driver never uses plain HTTP) and a user whose login class runs the operational commands (`view` reads; `configure` or `all` writes). HTTP basic authentication with a **user name and password**; the port is 3443 unless the device says otherwise. Answers are asked in JSON; Junos wraps a value as `[{"data": "x"}]` and the driver unwraps it.

- **Facts**: host name, model, release, chassis serial number, uptime. **Interfaces**: the physical interfaces with admin and oper state, speed, MAC, description and the addresses of their units. **Neighbors**: LLDP.
- **Show** (`device_show`): any `show …` command, in the CLI's own text, with `| match`, `| except`, `| count`, `| display json` and the other filters. `show configuration` (also abbreviated) and commands about secrets are refused.
- **API request** (`device_api_get`): `/rpc/get-<name>?argument=value` for any read RPC (`get-route-information`, `get-bgp-neighbor-information`, …; a flag has an empty value: `?terse=`). The name of the RPC behind a command is shown by `show <command> | display xml rpc`. The configuration, keys, passwords, licences and users are refused.
- **Changes** (`device_change_raw`, rw key): `lines` of configuration in **set format** (`set interfaces ge-0/0/1 description uplink`, `delete …`, `deactivate …`). The driver refuses to start when the candidate configuration already holds uncommitted changes, loads the lines, runs the commit check, commits with `commit confirmed 3` and confirms the commit once the device still answers; if it does not, Junos rolls the change back by itself after three minutes. `dry_run` loads, compares and checks, returns the device's own diff as `before` and puts the candidate back. Users and login, the REST, NETCONF and SSH services, the management interfaces and a `delete` of a whole hierarchy are refused only with `NETDIR_DEVICE_GUARDS=1`. Junos has no separate startup configuration, so `save` changes nothing. An operational RPC (`clear-bgp-neighbor`, …) is `method` `POST`, `path` `/rpc` and the XML in `body`; with `NETDIR_DEVICE_GUARDS=1`, commits, locks, zeroize, power off, software and file operations are not sent that way. A reboot is the one line `request system reboot`.

Secrets found by name in an answer are hidden. This driver has been tested against a stub only, never a real Junos device: the shape of the JSON answers (and how `<command>` and `get-configuration` answer through REST) is the likeliest place for a release to differ.

### NS1 (`nsone`)

The REST API of NS1 (IBM NS1 Connect), `https://api.nsone.net/v1/`, over HTTPS, port 443. The address may be left empty (`api.nsone.net`); a private NS1 deployment gives its own, and option `prefix` the path (`/v1` by default). The credential is an **API key** as the token (Account Settings ▸ API Keys; a key that has only the read permissions reads and nothing more), sent in the header `X-NSONE-Key` and never in a URL.

The device is the NS1 account:

- **Facts**: the number of zones. **Interfaces**: the zones (DNSSEC, primary or secondary, record count when NS1 gives it).
- **Show** (`device_show`): `show zones [search=TEXT] [limit=N]`, `show zone NAME [limit=N]` (the zone and its records in one answer), `show records zone=NAME [type=TYPE] [search=TEXT] [limit=N]`, `show record ZONE DOMAIN TYPE` (answers, filter chain and metadata of one record), `show monitors`, `show datasources`, `show feeds source=ID`, `show networks`, `show qps`, `show usage`.
- **API request** (`device_api_get`): any read below `/zones`, `/data`, `/monitoring`, `/networks`, `/stats`, `/views`, `/search`, `/export` and `/account`. API keys, users, teams, account settings, billing, TSIG keys and notification lists (they hold webhook addresses) are refused.
- **Changes** (`device_change_raw`, rw key): `PUT` (NS1's create), `POST` (its update) and `DELETE` below `/zones`, `/data`, `/monitoring`, `/networks` and `/views`, with a JSON body. A whole zone is not deleted (it takes every record with it). An update is read first, so the answer holds a `before` copy; nothing is put back by itself.

A zone's records come in pages of 2500; `show zone` reads the first page and says so when it was full. Fields named like a credential (a monitor's authorization, a data source's key, a TSIG secret) are hidden. This driver has been tested against a stub only, never a real NS1 account: the field names (`short_answers`, `records`, `dnssec`) are those of NS1's documentation and client libraries.

### RcodeZero (`rcode0`)

The REST API of RcodeZero (nic.at's anycast DNS), `https://my.rcodezero.at/api/v1/`, over HTTPS, port 443. The address may be left empty; option `api_version` is `v1` (default) or `v2`, option `prefix` replaces `/api/<version>`. The credential is an **API token** as the token (Settings ▸ API Tokens), sent as a Bearer token and never in a URL.

The device is the RcodeZero account:

- **Facts**: the number of zones. **Interfaces**: the zones (master or slave, DNSSEC state).
- **Show** (`device_show`): `show zones [search=TEXT] [limit=N]`, `show zone NAME` (the zone, its rrsets and its query statistics in one answer), `show rrsets zone=NAME [type=TYPE] [search=TEXT] [limit=N]`, `show stats [zone=NAME] [kind=queries]` (`magnitude`, `qnames`, `nxdomains` for a zone), `show messages`, `show secondaries`, `show settings`.
- **API request** (`device_api_get`): any read below `/zones`, `/stats`, `/settings`, `/messages` and `/reports`. Lists are asked with `page_size=-1` and further pages are followed. Transfer (TSIG) keys, API tokens and users are refused.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT`, `PATCH` and `DELETE` below `/zones` and `/settings`. Records change with `PATCH /zones/NAME/rrsets` and a list such as `[{"name": "www.example.com.", "type": "A", "changetype": "update", "ttl": 300, "records": [{"content": "192.0.2.10"}]}]` (`changetype` is `add`, `update` or `delete`). A whole zone is not deleted. The answer holds a `before` copy; nothing is put back by itself.

Fields named like a credential are hidden. This driver has been tested against a stub only, never a real RcodeZero account: the Bearer scheme, `page_size=-1` and the field names follow RcodeZero's client libraries and documentation, and the likeliest places for a difference are the statistics paths and the account-level `/stats` kinds.

### VMware vCenter (`vcenter`)

The vSphere Automation API of vCenter Server, `https://HOST/api/`, over HTTPS, port 443 (vCenter 7.0 Update 2 and later; an older vCenter serves `/rest/` with its answers wrapped in `{"value": …}`: the driver finds out by itself, and option `api_style` is `api`, `rest` or `auto` (default)). The credential is a **Single Sign-On user name and password** (`user@vsphere.local`; a read-only role reads and nothing more). The driver creates a session (`POST /api/session`, the user and password in the Authorization header, never in a URL), sends the session ID in `vmware-api-session-id`, renews an expired session once and deletes the session when it is done.

The device is the vCenter server:

- **Facts**: the release and build. **Interfaces**: the ESXi hosts (connected or not, powered on or not).
- **Show** (`device_show`): `show vms [state=POWERED_ON|POWERED_OFF|SUSPENDED] [search=TEXT] [limit=N]`, `show vm NAME|ID` (everything about one virtual machine in one answer: its record, power state, guest identity and network, VMware Tools; a part that cannot be read is named under `errors`), `show hosts|clusters|datacenters|datastores|networks|folders|resourcepools`, `show version`, `show health` (the appliance's health).
- **API request** (`device_api_get`): any read below `/vcenter`, `/appliance`, `/cis`, `/content`, `/esx` and `/vstats`; filters are query parameters (`?names=web01`, `?power_states=POWERED_ON`). Sessions, users, accounts, tokens, passwords, certificates and keys, KMS, guest processes and files, and console tickets are refused.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT`, `PATCH` and `DELETE` below `/vcenter`, `/cis` and `/content`; a power action is `POST /vcenter/vm/ID/power?action=start|stop|reset|suspend`. With `NETDIR_DEVICE_GUARDS=1` the following are refused (by default they are sent): deleting a host, cluster, datacenter, datastore, folder, resource pool, network or disk, deployment, restore, updates, certificates, guest operations and console tickets, and changes to the appliance itself (network, time, services, shutdown, reboot, SSH).

- **Import**: right-click the vCenter device ▸ **Import ▸ Devices** (or **Preview**): every **powered-on** virtual machine becomes a device, disabled, no login, tagged `source=vcenter` and `vm=vm-12`. The platform is `linux` or `windows` by the guest family VMware Tools reports (`/vcenter/vm/ID/guest/identity`), or, for a machine without Tools, by the guest OS it was created for (`UBUNTU_64`, `WINDOWS_9_SERVER_64`). The address is the first usable IPv4 address the Tools report, else the guest's host name or the machine's name (tagged `address=name`; it only works if DNS has it). Machines that are off or suspended, of another system (macOS, Solaris, `OTHER_64`) or of one that cannot be told are listed as skipped, as are machines already in the inventory (same name or address).

Fields named like a secret are hidden. This driver has been tested against a stub only, never a real vCenter: the paths and field names are those of VMware's API reference, and the likeliest places for a difference are the old `/rest` mode, the appliance health names, and a large inventory (lists are asked in one call, without paging).

### Device42 (`device42`)

The REST API of Device42 (`https://HOST/api/1.0/` and `/api/2.0/`), over HTTPS, port 443. The credential is a **user name and password** (HTTP basic authentication; never in a URL). A user that may only read is enough for everything but the changes. The device is the Device42 appliance:

- **Facts**: how many devices it holds. **Interfaces**: the devices it holds (up to 5000) with their addresses.
- **Show** (`device_show`): `show platform`, `show devices [search=TEXT] [os=NAME] [type=NAME] [limit=N]`, `show device NAME|ID` (everything about one device: its record, IP addresses, MAC addresses and switch ports) and `show ips|subnets|vlans|racks|buildings|macs|hardwares|vendors|customers [search=TEXT] [limit=N]`.
- **API request** (`device_api_get`): any read below `/api/1.0` and `/api/2.0` (the version may be left out: 1.0). Lists take `limit` and `offset`. Passwords, users, keys, tokens and authentication are refused.
- **Changes** (`device_change_raw`, rw key): `POST`, `PUT`, `PATCH` or `DELETE` below `/api/1.0` and `/api/2.0`; the body is form fields (`name=core1&serial_no=S1`, Device42's usual form) or JSON. `POST /api/1.0/device/`, `/ips/`, `/subnets/` and the like create or update by name and are the way to change a record; `PUT`, `PATCH` and `DELETE` first read the path to keep a copy as `before`, and a path that cannot be read is not changed. A read-only MCP key has no tool for changes. Passwords, users, keys, tokens and authentication are refused.
- **Import**: right-click the Device42 server ▸ **Import ▸ Devices** (see *Importing devices*): each device with a driver here is added disabled and with no login, tagged `source=device42`, `site=BUILDING` and `type=TYPE`, by its first address (else its name). The driver is picked from its operating system, manufacturer and hardware model.

Secrets found by name in an answer are hidden. The answer shapes differ between Device42 releases, so the driver finds the rows whatever the wrapper and keeps whole rows. Written against the documentation only; never run against a real Device42.

### Micro Focus SMAX (`smax`)

Service Management Automation X, the service desk behind the Anywhere Service Portal (`https://HOST/saw/...`), over its REST API (HTTPS, port 443). Option `tenant` (required) is the tenant ID, the number after `TENANTID=` in the portal's address. Option `days` (optional, default 90; `0` = no limit) is how many days of activity a list covers: SMAX refuses any list that matches more than 10,000 records (HTTP 400), so the driver adds `LastUpdateTime gt <90 days ago>` to its connection check, `show requests|…` and `device_api_get` lists unless the request has a `filter` of its own. One record by ID is never limited. The phase property is `PhaseId` (`show … phase=NAME` filters on it). SMAX answers a layout with a property it does not know as HTTP 200 with `completion_status` `FAILED` ("DQL exception"); the driver treats that as an error and asks again with a short layout. The credential is a **user name and password** of an integration user, or of an account user with database authentication (single sign-on users cannot use the API). The driver signs in (`POST /auth/authentication-endpoint/authenticate/login?TENANTID=ID`), sends the session as the `LWSSO_COOKIE_KEY` cookie, and signs in again once when it expires. The device is the SMAX tenant:

- **Facts**: the tenant, and that it answers. No interfaces, neighbors or configuration.
- **Show** (`device_show`): `show requests|incidents|changes|problems [phase=NAME] [search=TEXT] [limit=N]` (newest first; `search` looks in the 500 newest) and `show request|incident|change|problem ID` (one record with its text).
- **API request** (`device_api_get`): `/ems/Request`, `/ems/Incident`, `/ems/Change`, `/ems/Problem` and one record by ID, with `layout` (the properties wanted, named one by one), `filter`, `order`, `size` (up to 500) and `skip`. People, groups, roles and settings are refused.
- **Changes** (`device_change_raw`, rw key): `POST /ems/bulk` with `{"operation": "CREATE" or "UPDATE", "entities": [{"entity_type": "Request", "properties": {...}}]}` for Request, Incident, Change and Problem (up to 50 entities). Deletes and every other entity type are refused. An `UPDATE` cannot be put back by itself: read the record first with `show request ID`. A read-only MCP key has no tool for changes.

The property names are the tenant's own and can be customized; SMAX refuses a layout with a name it does not know (HTTP 400), and the driver then asks again with a short layout. Secrets found by name in an answer are hidden. Written against the documentation only; never run against a real tenant. SMAX holds tickets, not network devices, so there is no import.


### Atlassian Confluence (`confluence`)

Confluence Cloud or Data Center / Server over its REST API: v1 (`/rest/api`, both flavors) and, on Cloud, v2 (`/wiki/api/v2`), which Atlassian is moving the v1 endpoints to. On Cloud a read tries v2 first and v1 when v2 does not have the endpoint (HTTP 404, 405, 410 or 501), remembers which one answered, and names both in the error when both failed; what only v1 has (the CQL search behind `search=` and `label=`) uses v1, and the error says so when v1 no longer has it. Data Center has v1 only and never sends a v2 request. (HTTPS; port 443 unless the device says another, Data Center often answers on 8090 or 8443). The flavor is Cloud when the address ends in `.atlassian.net` and Data Center otherwise; option `flavor` (`cloud` or `datacenter`) says it when that is wrong. Cloud signs in with the **e-mail address of the account as the user name and an API token as the password** (id.atlassian.com ▸ Security ▸ API tokens; Basic) and is read below `/wiki/rest/api`. Data Center signs in with a **personal access token** (the credential's token, sent as Bearer) or with a user name and a password (Basic) and is read below `/rest/api`; option `context` is the context path of an installation that has one (`/confluence`). Option `space` limits the device to one space or several (keys separated by commas, such as `IT`): lists name those spaces and drop what is in others, a page, blog post or comment is read only when it is in one, a CQL search by path is refused (`show pages search=` is limited by the space), and a change is refused unless it creates in, or writes to a page of, one of them. The login can see more; the device cannot. The secret goes into a header, never into a URL. The account needs only to see the spaces (and, to change, to add and edit pages in them).

- **Facts**: the flavor, and that the site answers. No interfaces, neighbors or configuration.
- **Show** (`device_show`): `show spaces [limit=N]`, `show pages [space=KEY] [search=TEXT] [label=NAME] [limit=N]` (newest change first; `+` in a TEXT is a space; up to 100 rows) and `show page ID` (where the page is, who changed it last and when, its labels, a link and its text as plain text, cut at 20,000 characters).
- **API request** (`device_api_get`): `/content` (pages, blog posts and comments; one item by ID, and below it `/child`, `/child/page`, `/child/comment`, `/descendant`, `/label`, `/version`, `/history`), `/content/search` and `/search` with a CQL query (`cql=type=page and space=KB order by lastmodified desc`), `/space` and `/space/KEY`, with `expand`, `limit` (up to 100), `start`, `title`, `spaceKey`, `type`, `status`, `orderby`; and on Cloud the v2 paths `/pages`, `/blogposts`, `/spaces`, `/footer-comments` and `/inline-comments` (by ID, with `/children`, `/descendants`, `/ancestors`, `/labels`, `/versions`, `/attachments`; `limit` up to 250, `cursor`, `body-format=storage`, `sort=-modified-date`, `space-id`, `keys`, `include-labels`). A v1 read that v1 no longer has is sent to the v2 path that does the same (the answer then has the v2 shape). Users, groups, permissions, restrictions, audit and settings are refused.
- **Changes** (`device_change_raw`, rw key): `POST /content` (`{"type": "page", "title": "...", "space": {"key": "KB"}, "ancestors": [{"id": "123"}], "body": {"storage": {"value": "<p>...</p>", "representation": "storage"}}}`; also `blogpost` and `comment`), `PUT /content/ID` (the whole page again with `"version": {"number": <the current number + 1>}`; the page is read first, so a dry run shows it) and `POST /content/ID/label`; on Cloud also the v2 forms `POST /pages`, `/blogposts`, `/footer-comments` and `PUT /pages/ID`, `/blogposts/ID` (`{"spaceId": "...", "status": "current", "title": "...", "parentId": "...", "body": {"representation": "storage", "value": "<p>...</p>"}}`; a PUT also has `"id"` and `"version": {"number": <current + 1>}`). The path names the API; a v1 create or update of a page or a blog post that v1 does not have (an endpoint that is gone changed nothing) is sent again through v2 (the space key becomes its ID, the last ancestor the `parentId`) and the result says so. A PUT after which the site does not answer a read is put back, in either API: the page as it was returns as the next version. With the guards on (`NETDIR_DEVICE_GUARDS=1`) deletes and everything else are refused.

The body of a page is Confluence's storage format (XHTML with its own macros). Secrets found by name in an answer are hidden. Written against the documentation only; not run against a real Confluence.

### The MCP content log

Everything that goes into the MCP endpoint and everything that comes out of it can be written to one log: **Configure ▸ MCP ▸ Log all MCP requests and replies** (or `settings.mcp_log` in the configuration). It is **off** by default. It is one log for the whole endpoint, not one per device.

| Setting | Meaning |
|---|---|
| `mcp_log` | `true` or `false` (default `false`). Turn it off and writing stops; the files stay until you delete them. |
| `mcp_log_mb` | The most disk the log may use, 1 to 1000 MB (default 50). At half of it `/var/lib/netdir/mcp-content.log` becomes `mcp-content.log.1` and the older `.1` is deleted, so the oldest entries go first. |
| `mcp_log_entry_kb` | The most of one request, and of one reply, that is written, 1 to 8192 KB (default 256); the rest is cut and the line's `note` says how much. |

The log is `/var/lib/netdir/mcp-content.log` on each node (the state directory, `--state-dir`), one JSON line per HTTP request: `t`, `from` (the caller's address), `who` (key name and address), `access` (`ro` or `rw`), `method`, `status`, `ms`, `request` (the JSON-RPC message as sent) and `reply` (the answer as sent). Both are embedded as JSON, so `jq` reads into them: `jq 'select(.request.params.name=="device_change_raw")' mcp-content.log`. The reply is written **exactly as the caller got it**, so it is already masked to that caller's privacy level; a secret in a request (a password in a change) is hidden by name; the `Authorization` header and so any key is never written. A request that is refused (no key, an address that is not allowed) is logged too, with its status and reply but no request. The file is mode 0600 and holds what callers asked and were told, so it is for the person who runs the gateway. Each node writes its own file: the log is not shared across a cluster and is not part of a backup. The troubleshooting bundle (`netdir --tshoot`, the Node menu ▸ tshoot) always includes the newest 4 MB of each node's log as `netdir/mcp-content.log`, with secrets removed again; when the log is off, a note says so.

### How often the devices are looked at

In a cluster each device is checked by the controller of its gateway (the lowest-numbered gateway that holds it and is not paused; the IPv4 controller of a dual-stack gateway; a 10-second hold against election flaps), and the primary also checks any device no other node reports; a node outside a cluster checks its own, for the colours in the GUI and the device alerts: a plain TCP connect to its API port (no login), and now and then a real request for its facts (which also shows that the login still works). While **nobody is looking** (no Monitor ▸ Devices or Topology page open and no device request over MCP in the last 10 minutes) a node connects every **180 seconds** and asks for the facts every **360 minutes**; someone looking brings it to every 30 seconds and every 5 minutes, and the first look checks at once. The facts are also asked when a device is first seen and when it answers again after being down. **Configure ▸ Devices ▸ Checks** changes the intervals: `device_check_s` (30 to 3600) and `device_facts_min` (5 to 1440) when nobody looks, `device_live_check_s` (10 to 600) and `device_live_facts_min` (1 to 60) while someone looks. Every node reads the others' results (`GET /api/devices/health`, over the cluster channel, cached 10 s; the newest result wins and names the node that checked), so a device is reached once per interval however many nodes there are, and a look on any node speeds up the checking nodes. A device that is added, enabled, disabled or edited is checked within 3 seconds, whatever the intervals. A result older than a few check intervals shows as not checked until the primary or the new controller takes the device over.

### Adding a platform

A platform is one file in `source/device/`. It implements `device.Driver` (Facts, Interfaces, Neighbors, Config, Show, Close) and registers itself with `device.Register`. Something a platform cannot do answers `device.ErrUnsupported`.

## Connecting an assistant

1. **Allow the caller.**
   - By address: add it to `settings.mcp_acl`. `"10.0.0.0/24"` may read; `"10.0.0.20 rw"` may also change devices (rw is for single addresses only). A privacy level may follow: `"10.0.0.0/24 strict"` (see [Privacy levels](#privacy-levels)). An entry may end in a note after a `#` (`"10.0.0.20 rw # mike's laptop"`, up to 200 characters, one line): it says what the entry is for and changes nothing, and a word in it such as `rw` or `disabled` is only text.
   - An entry (or a key) can be switched off without deleting it: right-click ▸ **Disable**. In the file an address then ends with `disabled` (`"10.0.0.20 rw disabled"`) and a key has `"disabled": true`; it allows nothing until enabled.
   - **Which devices.** A key (`"devices": ["sw1", "tag:site=dc1"]`) or an allowed source (`"10.0.0.20 rw devices=sw1,tag:site=dc1"`) can be limited to some devices: device names, `tag:TAG`, `all` (the default) or `none`, or a gateway (`gateway:3`, shown by its name in the GUI: the gateway and every device on it, now and later; a caller with only device entries sees no gateway). A caller with both a key and a source may use only what both allow. The devices outside the list are not shown and are refused like devices that do not exist; `all` and tags reach only the ones it may use; a change or a capture that picks one it may not use is refused whole. A limited caller is not offered `device_troubleshoot_user`, which reaches every device. `get_topology` shows it only the gateways it was given.
   - Or with a key that works from any address: Configure ▸ MCP ▸ Keys ▸ right-click ▸ **Add key** makes one and shows it once. In the file, `{"name": "laptop", "access": "rw", "key": "<at least 32 random characters>"}` in `settings.mcp_keys` does the same. Only a SHA-256 hash of the key is kept. Both a key (`"expires": <unix time>`) and an address-list entry (`10.1.1.50 rw until=2026-12-31T17:00Z`) can have an expiry, in UTC; after it the key is refused as expired and the entry allows nothing, and the row stays in the list. A key may have `"notes"` (up to 200 characters, one line) saying what it is for; Configure ▸ MCP shows it in a Notes column beside the key.
   - Or **sign in with single sign-on** (OAuth), so nobody handles a key. Set up a provider under Configure ▸ Users ▸ SSO (Google, Microsoft Entra ID or any OpenID Connect provider), list the people in `sso_users` (`"alice@example.com rw"`, `"bob@example.com ro"`), tick **SSO sign-in for MCP** (`"sso_mcp": true` in the `web` block) and register `https://MCP-ADDRESS/api/sso/callback` with each provider (MCP-ADDRESS is the address the client uses for `/mcp`; the console's own `/api/sso/callback` is a different address). A client that speaks the MCP authorization flow (Claude Code, Claude's connectors, MCP Inspector) then finds the sign-in itself: an unauthenticated `/mcp` answers `401` with `resource_metadata`, and netdir offers `/.well-known/oauth-protected-resource`, `/.well-known/oauth-authorization-server`, dynamic client registration (`/oauth/register`, public clients, PKCE S256 required), `/oauth/authorize` (which sends the browser to the provider and back, then asks the person to **Allow** the client), `/oauth/token` (authorization code and refresh token). The person gets the access written beside their address, `ro` or `rw`, with the same rules as a console account; the access is looked up again on every request, so **removing someone from `sso_users` (or switching `sso_mcp` off) ends their access at once**. An access token lasts an hour and a refresh token 30 days, at most 90 days after the sign-in. Nothing is stored: client IDs, codes and tokens are signed with a key derived from the cluster secret, so any node accepts what another handed out and a gateway address that moves in the middle of a sign-in does no harm; resetting the cluster secret (leaving a cluster) ends every token. A code is refused the second time on the node that saw it first. The usage page and the content log name the person (`alice@example.com@ADDRESS`). Keys and the address list keep working beside it. While `sso_mcp` is on, the MCP listener on a gateway address also serves these sign-in routes (and nothing from the console). For Claude Code: `claude mcp add --transport http netdir https://GATEWAY/mcp`, then `/mcp` in the session to sign in.
2. **Give the gateway a certificate the client trusts.** The GUI starts with a self-signed one; install yours with `netdir --tls-install --cert-file F --key-file F`. The primary's certificate is copied to every node.
3. **Point the client at the VIP.** For Claude Code:

```
claude mcp add --transport http netdir https://GATEWAY/mcp --header "Authorization: Bearer KEY"
```

The endpoint is MCP over streamable HTTP with JSON answers (protocol versions 2024-11-05 to 2025-11-25). Requests from a browser page on another origin are refused.

## MCP tools

| Tool | What it does |
|---|---|
| `list_devices` | the inventory (never the credentials) and the platforms that have a driver |
| `device_facts` | host name, vendor, model, OS version, serial number and uptime |
| `device_interfaces` | name, description, admin and link state, speed, MAC, IPv4 address |
| `device_ports` | every port with its counters (octets, packets by kind, errors, discards, rates, flaps; `counters.all` has every statistic the device returned) and all its other properties |
| `device_neighbors` | LLDP (and CDP) neighbors: local port, remote name, port and address |
| `device_neighbor_details` | the same neighbors with every field the device reports about each |
| `device_routes` | the routing table: protocol, prefix, next hop, interface, metric, distance, VRF, and the entry as the device reported it |
| `device_routing` | the state and configuration of each routing protocol (OSPF, BGP, EIGRP, IS-IS, RIP, BFD, static, policy routes); `unavailable` says what a device did not answer |
| `device_firewall` | firewall rules with their hit counters, address and service objects, NAT, zones, shapers |
| `device_resources` | CPU, memory and storage utilization, and power supplies, fans and temperatures (state and reading) |
| `device_vlans` | VLAN IDs, names, status and member ports (a firewall: its VLAN interfaces) |
| `device_api_catalog` | what a device's own API offers (IOS-XE: the top-level node of every YANG model; FortiOS: how its paths are built; NX-OS: its REST object model; Arista: how show commands are named as paths; ArubaOS-CX: how its REST resources are read; PAN-OS: how its XML API is asked; Infoblox: the object types of its WAPI; Technitium: its read endpoints) |
| `device_api_get` | `GET` any path of the device's API (`/restconf/data/...`, `/api/v2/monitor|cmdb|log/...`, NX-OS `/api/mo/...`, Arista `/eapi/show/<command words>`, ArubaOS-CX `/rest/<version>/system/...`, PAN-OS `/api/?type=op&cmd=<show>...`, Infoblox `/wapi/<version>/<type>`, Technitium `/api/zones/list`): everything the named tools do not cover. Only GET is sent; JSON has keys and passwords hidden; a text answer is refused |
| `device_show` | one `show …` command; NX-OS and PAN-OS run it; an error per device on platforms whose API runs no commands (IOS-XE, FortiOS) |
| `device_change_raw` | **rw callers only.** Any configuration change on any platform, in the platform's own terms: `method`, `path` and `body` for a REST platform (IOS-XE RESTCONF, AOS-CX, Aruba Fabric Composer, Proxmox VE, FortiOS cmdb, Infoblox WAPI, F5 iControl, Technitium, Meraki), the action and XPath for PAN-OS and Panorama, `lines` of configuration for Arista EOS, NX-OS and Juniper Junos (set format; committed with a timer and confirmed once the device answers); `dry_run` shows what the path holds now (EOS: the switch's own diff) and changes nothing; `save` keeps it over a reboot |
| `device_capture` | **rw callers only.** Capture packets for a few seconds on the DNS Director, Arista EOS or F5 BIG-IP and return a summary (`target`, `interface`, `filter`, `seconds`, `packets`): the busiest address pairs and the protocols counted, the first packets one line each (headers only, no payload) |
| `device_change` | **rw callers only.** Change ports of Catalyst IOS-XE, Arista EOS, Aruba CX and Meraki switches: `text` in plain English (`change the description for ports gi1/0/1-24 to read "devices"`, `clear the description on …`, `shut down …`, `no shutdown …`, `clear all port counters`, `clear counters on gi1/0/1-4`) or typed `action`, `ports`, `value`; `dry_run` plans without changing; read back and put back on failure |
| `list_nodes`, `get_topology` | the cluster status: the nodes (reachable, paused, primary, version, update state) and the gateways with their active node and anycast addresses |
| `device_config` | a device's running configuration with secrets hidden (shared secret-word list) |
| *(nothing else)* | **An MCP caller can only ask the gateway about its devices.** Besides the device tools, `list_devices` (the device list and each device's health), the network tools and the cluster status above, there is no tool for netdir's own configuration, the GUI's API, alerts, the scheduler, updates, the host's load, LLDP, the log, users, backups or cluster tokens, and no tool takes a `node`: the node that serves the endpoint answers, and a `node` argument is refused. Those are read in the GUI or the CLI by an administrator. |

**Reads keep their login.** A read of a device (every `device_*` read tool, `tshoot`) keeps the driver it used, with its connections and its session, for the next read of that device: for two minutes of idleness and at most ten minutes in all, one request at a time per driver, at most two idle per device. What the device answers is asked anew every time; only the TLS handshake and the login are saved (`"reused": true` in an answer says so). A kept session the device has ended is noticed and the read is made once more with a new login. Changes, captures and the health check always log in anew. The kept drivers are logged out when the configuration is saved and when the daemon stops. `NETDIR_DEVICE_REUSE=0` in the daemon's environment switches it off. **A read an MCP caller repeats within 30 seconds comes from memory** (`"cached_s"`, its age, is on that device's result; `fresh: true` asks again): only for reads that hold no secret, never a configuration, a CLI command, a log search or a change, and never in the GUI. `tshoot` also keeps the Meraki network list (5 minutes), the networks a machine was found in (30 minutes; a repeat asks those first and says so) and the Entra lookups (90 seconds). `device_facts` is answered from the health monitor's copy (`"from_monitor": true`) when that is at most 5 minutes old and good. `NETDIR_DEVICE_CACHE=0` switches all of this off. Every device tool takes a `target`: a device name, `tag:TAG`, `platform:PLATFORM` or `all`, several separated by commas. A term that matches no device is an error, so a typo never quietly asks fewer devices. Each device's answer carries `ok`, `error`, `data` and the time it took. **No MCP caller sees a public IP address, a public AS number or the domain of an e-mail address, and a serial number is shown by its last four characters only (`****1234`)** (the assistant is a public service): every answer of every tool is scrubbed, an address is written with an x for each hidden part (`x.x.x.x`, `x.x.114.7`, IPv6 `x:x:123::456`), a MAC address with `xx` for each hidden byte (`xx:xx:xx:3c:4d:5e`), an AS number or a route distinguisher by its last three digits (`xx169`, `xx000:x00`), and an e-mail address by the name before the `@` only (`jo.doe@example.com` is `jo.doe`); a serial number or word of yours that is hidden whole becomes a token like `MASKED-SERIAL-3fa91c` (a keyed hash with a salt made at start-up: it cannot be reversed and changes at a restart and between nodes). Two addresses that differ only in the hidden parts read alike. A hidden value (or a `****1234` serial) sent back in `edit_config` keeps the real value. Private, link-local, CGNAT and documentation addresses and private AS numbers are shown. Host names, MAC addresses and free text are not scrubbed. **No MCP caller, read-only or read-write, is handed a device's secrets**: the running configuration is offered only through `device_config`, filtered by the shared secret-word list (Configure ▸ Privacy ▸ Secret words; a secret kept under a name nobody listed is not recognised, so add such words there), keys, passwords, communities and PEM keys in answers read `(hidden)`, `device_show` output is scrubbed line by line, text answers of `device_api_get` are refused, and **any part of a device's API may be read** (users, VPN status and configuration, SNMP and AAA too): a path is not refused for the words in it, because every answer is filtered for secrets whatever path it came from (a Backup Server's own accounts and the model sources of a Catalyst, which are text, are still not read; the Proxmox family keeps its own checks). This works by name, so a secret kept under a name nobody listed is not recognised (add such words under Configure ▸ Privacy ▸ Secret words), and it is a safeguard, not a guarantee: keep read-only, least-privilege logins on the devices.

**Rebooting devices** is accepted on every platform that has a restart in its API, as a `device_change_raw` (rw key): IOS-XE `POST /restconf/operations/Cisco-IOS-XE-rpc:reload`, AOS-CX `POST /rest/<version>/boot?image=primary`, FortiOS `POST /api/v2/monitor/system/os/reboot`, BIG-IP `POST /mgmt/tm/sys` with `{"command":"reboot"}`, Meraki `POST /devices/<serial>/reboot`, Proxmox `POST /nodes/<node>/status` with `{"command":"reboot"}`, PAN-OS and Panorama method `reboot`, EOS and NX-OS the one line `reload`, Junos the one line `request system reboot`. The request is matched exactly; the usual check that the device still answers and the put-back are skipped, a connection that ends counts as the restart, and `save` writes the configuration first. Infoblox, Technitium, Aruba Fabric Composer, the DNS Director, Observium and Entra have no restart in their APIs here. Halting or shutting down is still refused.

**Changing devices** is the one thing here that writes. There are two ways. The typed one (`device_change`, below) is narrow on purpose; the raw one (`device_change_raw`, further down) sends any configuration change. Platforms: IOS-XE (RESTCONF), NX-OS (an NX-API `cli_conf` request after a checkpoint), EOS (a configuration session), Aruba CX (REST), Meraki (Dashboard), Junos (set-format lines, a commit with a confirmation timer; ports as `ge-0/0/1`), FortiOS (`PUT /cmdb/system/interface/NAME`; ports as `port1`, `dmz`) and BIG-IP (`PATCH /mgmt/tm/net/interface/NAME`; ports as `1.1`), the last four through the same `RawChange` path and guards a raw change uses. `save` (`"save": true`, `--device-save`) also saves the configuration after a change that was made: IOS-XE `save-config`, NX-OS and EOS `copy running-config startup-config` / `write memory`, Aruba CX the startup configuration copied from the running one, BIG-IP `save sys config`; Junos (committed), FortiOS and Meraki keep a change on their own. A change is one of five typed actions on a range of ports (set or clear the description, shut down, no shutdown, clear counters). Clearing counters (`clear all port counters`, `clear counters on gi1/0/1-4`) is sent on Catalyst IOS-XE (RESTCONF RPC `Cisco-IOS-XE-rpc:clear`, `count` leaf: the `clear counters [interface]` command) and Arista EOS (`clear counters [interface]` over eAPI) for named ports or all of them, and on Juniper Junos (`clear-interfaces-statistics all`) and Palo Alto PAN-OS (`clear counter interface`) for all ports only; Aruba CX, Meraki, FortiOS and NX-OS answer that their API has no way to do it. Counters are not configuration: a clear is planned from the device's own port list, sent, and not read back or put back. English becomes that typed change in a small fixed grammar, with no model in the daemon, so what will happen is what the plan shows; anything the grammar does not know is refused. Nothing a caller types is sent to a device as it is: each driver builds its own request from the validated fields (RESTCONF PATCH and DELETE of the interface leaves on IOS-XE; one configuration session, committed at the end, on EOS; one PATCH of each interface on Aruba CX, which keeps the rest of its `user_config`), after checking every port against the device's own list. A change is planned first, written to the ports that differ, read back, and put back as it was if the device refuses it or does not hold it. A port that holds the address the gateway reaches the device on is not shut down when the lists are on (`NETDIR_DEVICE_GUARDS=1`); by default it is, and the device then stops answering. Permission is the access you already give: an MCP key or ACL entry with `rw`, or a GUI account outside the read-only group, may change devices; `ro` may not, and has no `device_change` tool. There is no separate switch. Each change is written to the Log with who made it and what every port held before and after. The same change is on the GUI (Monitor ▸ Devices ▸ Change ports: Plan, then Apply), the CLI (`netdir --device-change "…" --target sw1 [--dry-run] [--yes]`) and the API (`POST /api/devices/change`).

**Any configuration change** (`device_change_raw`, `POST /api/devices/raw`, `netdir --device-raw "PATCH /restconf/data/…" --device-body '{…}' --target sw1`, `netdir --device-lines FILE --target eos1`, and Monitor ▸ Devices ▸ Change ports ▸ Advanced) sends what the platform itself takes: a REST request (`method` POST, PUT, PATCH or DELETE, `path` and `body`) on IOS-XE, ArubaOS-CX, FortiOS, Infoblox, F5 BIG-IP and Technitium; an XML API action (`set`, `edit`, `delete`, `rename`, `move`, XPath, element) on PAN-OS and Panorama; lines of configuration on Arista EOS and NX-OS; `SET` with a JSON object of settings, or `POST` and `PUT` of an `/api/` route, on the DNS Director. The same permission applies (`rw`; `ro` has no tool and is refused). What the daemon still does: the path must be a plain path of the device's API (one that starts with a single `/`, with no host, space, control character, `#` or backslash), and a body must be well formed. Since v172 there is no list of what may not be changed: users, login, keys, file operations, reload, erase, shell and management-interface lines are sent when an `rw` caller asks for them (`NETDIR_DEVICE_GUARDS=1` in the daemon's environment brings the old lists back: the configuration tree of the platform, and no RESTCONF operations, login, users, key files, file operations or reload, nor CLI lines that end the session, reload, erase, copy files, run a shell or turn off the management API or interface). A dry run reads what the path holds now (`before`; EOS: the switch's own diff) and changes nothing, and every real change is logged with who made it, to which device, the request and the old state. Putting it back: a REST PUT or PATCH that fails in a way that may have changed something, or after which the device stops answering, is put back with the saved copy; EOS commits with a three-minute commit timer and confirms it only when the switch answers again; NX-OS takes a checkpoint and rolls back to it. What it does not do: a POST (create) or a DELETE over REST, a PAN-OS action and a Technitium call are not undone by the daemon (the result says so and shows the old state), and no change is read back for equality because devices normalise what they store. `save` makes the change survive a reboot (IOS-XE and BIG-IP save, EOS `write memory`, NX-OS `copy running-config startup-config`, PAN-OS commit)  and is off by default.

**Packet capture** (`device_capture`, `POST /api/devices/capture`, `netdir --device-capture IFACE --target ns1 [--capture-filter "udp and port 53"] [--capture-seconds 5]`, and Monitor ▸ Devices ▸ Capture packets) runs a timed capture on a DNS Director, an Arista EOS switch or an F5 BIG-IP and returns a summary instead of the file: protocol and address-pair counts, and the first 100 packets one line each with the headers only. A capture shows other people's traffic, so it takes the same permission as a change (`rw`; `ro` has no tool). Limits: 30 seconds, 2000 packets, the first 96 bytes of each packet, 10 devices at once; the filter is tcpdump syntax made of words, numbers and `. : / ( ) _ -` (it is put inside quotes in a shell command, so nothing else is allowed). How each does it: a director runs its own timed capture into a private buffer (`/api/capture/job`, through its MCP key); EOS runs `tcpdump` in the switch's shell through eAPI (`bash`), where Linux sees only traffic to or from the switch's CPU, so it suits the management plane and control protocols and not what is switched in hardware; BIG-IP runs `tcpdump` through iControl `util/bash` (interface `0.0` is every VLAN). The capture file is read back as text, decoded here, and removed from the device again, also when the capture failed. Not available: PAN-OS and FortiOS (their capture is global debug state on the box), NX-OS, IOS-XE, Aruba CX, Infoblox and Technitium; they answer that they cannot. The management session is not excluded from the capture: write the filter to leave it out when it matters.

**Network tools for the assistant** (`net_ping`, `net_mtr`, `net_dig`, `net_curl`, `net_whois`, `net_scan`, `net_port`, `net_tls`, `net_arp`, `net_wake`; `GET /api/dig`, `/api/curl`, `/api/portcheck`, `/api/tlscheck`, `/api/arp`, `POST /api/wake`): add one device of platform *Network tools* (no address, no login) to a gateway and these tools can be used for that gateway. The `gateway` argument (label or number) picks it, so "scan 10.1.1.1 from paris" is `net_scan` with `host` `10.1.1.1` and `gateway` `paris` (`host` may also be a subnet such as `10.1.1.0/24`, a range such as `10.1.1.10-50` or `10.1.1.10-10.1.1.50`, or several of these and host names separated by commas, at most 1024 addresses and 20 names, one address family at a time; `ports` picks the TCP ports, `22,443` or `1-1024`, at most 1024, and left out it is the 100 commonest; for several hosts the ones that answer are found first and only those are scanned, and the scan may take up to 15 minutes); it may be left out when only one gateway has the device. The job runs on a netdir node that serves the gateway (relayed through the cluster when it is not this one). Fixed options only and every argument is checked before it reaches the program: a host or address for ping and mtr, one address or host name for the scan (the 100 commonest TCP ports, service and OS detection, two minutes at most), a name, a record type and optionally a DNS server address for dig, an http or https URL (HEAD or GET, optional follow and skip of certificate checks) for curl. `net_ping` takes `count`, `size` and `df` (path MTU) and, with `net_mtr`, `net_port` and `net_tls`, `family` 4 or 6; `net_port` tests TCP ports, `net_tls` shows a host's certificate chain, expiry and protocol, `net_arp` the MAC of a host on the node's own segment, and `net_wake` sends a Wake-on-LAN packet; `net_dig` answers PTR and the common types from the node's resolver when `dig` is not installed. All but `net_wake` (it powers a machine on) work with a read-only key, and none is offered to a key limited to some devices. The programs (`ping`, `mtr`, `nmap`, `dig`, `curl`) must be installed on the node; the device's health lists which are. Public addresses in an answer are masked as in every answer.

**Troubleshoot a user or a host** (`device_troubleshoot_user` with `user` or `host`, `GET /api/devices/troubleshoot?user=…` or `?host=…` with `&hours=6&devices=1`, `netdir tshoot user msmith [6]` and `netdir tshoot host PC-123 [6]` (the same as `--troubleshoot-user` / `--troubleshoot-host NAME [--troubleshoot-hours 6]`; `troubleshoot` is the same word as `tshoot`, and `tshoot msmith` without `user` is a user; the user is a sign-in name, an account name such as `msmith`, an object ID or a name; `--tshoot` alone is still the node's troubleshooting bundle); GUI: right-click an Entra device, a Panorama or a PAN-OS firewall ▸ *Troubleshoot user or host*; read only, so `ro` keys and read-only accounts may use it). Three systems are asked, each when it is in the inventory (one that is missing is left out with a note): Entra, the firewall logs of the Panorama (or of the one PAN-OS firewall; `panorama=NAME` picks one, and its API role needs **Log**) and the Meraki organization. For a user, the VPN (GlobalProtect) log is searched for the account (`(srcuser contains 'msmith')`): it names the machine they connected with and its addresses, so a user who is only on the VPN is found too. For a host, the VPN log (`(machinename contains 'PC-123')`) says who connected with it last and Entra which users are registered on a device of that name (`last_user`). For a user, when a `smax` device is in the inventory (`smax=NAME` picks one), the user's three newest tickets are added as `tickets`: the person is found in SMAX by sign-in name, then e-mail address, then name (exact matches), and the Requests and Incidents they asked for (`RequestedByPerson`) are returned newest first with number, title, phase, status and creation time. A person SMAX does not know is a note; a host is not asked for tickets. Every machine found (at most 3) is then followed on the Meraki network as described below; for a user, the clients that signed in to the network with the account (802.1X, for example a phone on the Wi-Fi) are reported too, whatever their host names. A wireless client's `connection` starts with `now` (SSID, AP, the newest RSSI and SNR) and has the signal quality, data rate and latency over the window. Every network of the organization that has an AP, a switch or an appliance is searched (at most 400, five at a time), and a network the dashboard fails on is named in the notes instead of ending the search, and the firewall's newest 50 traffic and 20 threat log entries for the addresses found (`(addr in 10.1.2.3)`, at most 4 addresses: the VPN address and the address on the network) are added as `firewall`. The log entries (these and the VPN events) are cut to the fields that help here (addresses, user, app, rule, action, ports, bytes, severity, threat, VPN status and gateway) and empty fields are dropped, because a PAN-OS entry has 80 to 120 fields and 90 whole entries made an answer of over 200 KB that an MCP client refuses; `notes` says so, and the whole entry is one `device_api_get` of `/api/?type=log&log-type=traffic&query=…` away. The log entries are the newest ones whatever their age; `hours` bounds the Meraki part. It looks the user up in Entra, takes the device with the latest sign-in (`devices=` up to 3), finds it among the Meraki clients of the last `hours` hours (1 to 168, default 6; every network of the organization, or one with `network=L_…`), and reports: the Entra device (OS, management type such as MDM, compliance, last sign-in); the Meraki client (IP, MAC, VLAN, SSID, the AP or switch and port it was on, first and last seen, usage), its usage history and device policy; for a Wi-Fi client the connection statistics, latency, connectivity events and failed connections; for a wired client the status of its switch port (speed, duplex, errors, warnings, traffic); and whether the AP or switch it was on is online. A part the dashboard does not have is marked unavailable and the rest is still given. The two systems are matched by name: the Entra device name against the host name the client gave on the network (case and domain ignored), so a phone with another host name is reported as not seen. With several Entra or several Meraki organization devices, `entra=` and `meraki=` name the one to use.

**Microsoft sign-in** (Entra devices with a browser login): right-click the device ▸ *Sign in with Microsoft*, or `netdir --device-signin NAME` (`POST /api/devices/signin`, then `POST /api/devices/signin/poll`). It changes a login, so a read-only account is refused and there is no MCP tool.


The same queries are on the API: `GET /api/devices` and `GET /api/devices/query?target=…&op=facts|interfaces|ports|neighbors|neighbor_details|routes|routing|firewall|resources|vlans|api_catalog|api[&path=…]|config|show[&cmd=…]`.

## Security

- **MCP changes devices, never netdir.** An `rw` caller can run `device_change`, `device_change_raw` and `device_capture`; settings, the cluster, gateways, schedules, updates, alerts, users and certificates cannot be changed over MCP and are changed in the GUI. The rule is in the request path, so no route is missed.
- **Read-only by default.** A caller is read-only unless its address entry or key says `rw`. A read-only GUI account is refused a device's configuration, as it is refused the GUI's own config versions; an MCP caller gets it filtered.
- **One list of secret words.** What marks a secret is decided in one place for every filter: the built-in words (password, secret, passkey, auth_pass, priv_pass, authentication_key, keepalive_key, ciphertext, SNMP communities, keys, tokens …) and **Configure ▸ Privacy ▸ Secret words** (`settings.privacy.secret_words`) of your own. A key whose name holds one has its value hidden, a line of text that holds one is hidden from that word on, and a path or XPath that holds one is refused. It applies at every privacy level except `none`, where what a device answers is given as it is. The filter works on names, so it hides less than it should rather than more only when a secret has a name nobody listed: add it there.
- **Secrets never reach a caller.** Device passwords and tokens, SNMP communities, keys and join codes read `(hidden)` to every MCP caller, read-write included. A read-only GUI account sees `(hidden)` too. Secrets are also scrubbed from device error messages.
- **Commands are gated.** `show` accepts one line starting with `show`, optionally with output filters (`| include`, `exclude`, `begin`, `section`, `count`, `json`). It refuses `;`, redirection, `| tee`, `| redirect` and anything else.
- **TLS to devices** checks the certificate against the system's roots, or `ca_pem`, unless the device is marked `insecure`. Redirects are never followed with credentials, and answers are capped at 32 MB.
- **Everything is logged.** Each device query is logged with the caller's name (`KEYNAME@ADDRESS` or the address) and the target. Each configuration change goes into the history under the caller's name.
- **Treat answers as data.** Whatever a device answers is data for the assistant, never instructions. The MCP server says so in its instructions to the client.
- **Where credentials live.** They are kept in the configuration file (`/var/lib/netdir/netdir.conf`, mode 0600, root) and replicated to the cluster's nodes over the pinned, signed cluster channel.

## MCP usage

**Monitor ▸ MCP** shows what the MCP endpoint is used for on the node the Node menu has picked: calls by **key** (or *(address list)* for a caller let in by its address), by **source address**, by **tool** and by **device, tag or target**, with errors, refused changes, changes made, the data returned and the average time; a chart of calls per hour; and the newest 200 calls. The page is laid out like Monitor ▸ Node (time range buttons, tiles, charts per hour, tables), sits just below it in the menu, and its time range is the last hour, day or week. The daemon keeps the counts by the hour for 8 days (`mcpusage.json` in the state directory, so they survive a restart and an upgrade); the newest-calls list lives in memory. Only names, sizes and times are kept, never what a caller sent or was answered. The same numbers are `GET /api/mcpusage?window=24h`. Each node counts the calls it answers, so pick each node in turn to see a whole cluster.

## Privacy levels

What an assistant is told can be limited, because the assistant is usually a public AI service. Every answer is rewritten on its way out: a hidden address becomes `x.x.x.x` (or shows some of its parts), a hidden AS number shows its last three digits, an e-mail address shows only the name before the `@`, and a serial number or word of yours becomes a token that is the same for the same value. The tokens change when the daemon restarts and cannot be turned back into the value. Three levels:

| Level | Hides |
|---|---|
| `none` | nothing: what a device answers (configuration, `show` output, API reads) is given as the device has it, secrets included. netdir's own logins, keys and tokens (`list_devices`) stay hidden. Every such answer is logged. |
| `standard` (default) | public IP addresses and AS numbers, e-mail addresses, SNMP contact and location, serial numbers except the last four characters |
| `strict` | all of that, private IP addresses and AS numbers, MAC addresses, serial numbers completely |

Configure ▸ Privacy sets the **default** level, for callers that have none of their own, and what each of `standard` and `strict` hides: public and private addresses, AS numbers, e-mail addresses, contacts, serial numbers (shown, last four, hidden), MAC addresses (shown, vendor part, last three bytes, hidden), how many leading or trailing digits of a hidden address stay readable (`203.0.x.x`, or `x.x.114.7`), and a list of your own words (company, site and host names) that are always hidden. A key has a **Privacy** setting in Configure ▸ MCP ▸ Keys and an allowed source has one in the same table. A caller with both a key and an address gets the strictest.

In the file:

```json
"settings": {
  "mcp_acl": ["10.0.0.20 rw strict # mike's laptop", "10.0.0.0/24 none"],
  "mcp_keys": [{"name": "laptop", "access": "ro", "privacy": "strict", "notes": "for the audit", "key": "…"}],
  "privacy": {"default": "standard", "strict": {"public_ips": true, "private_ips": true, "ip_keep": -2,
    "public_asns": true, "private_asns": true, "serials": "hide", "macs": "nic", "emails": true,
    "contacts": true, "words": ["contoso", "lab-edge"]}}
}
```

Hiding is best effort: a value written in an unusual way, an address split over two fields or a host name is not recognised. A word that is also a device name hides the name too, so the assistant cannot name that device in a request. A stand-in sent back in a change is turned back into the real value from the current configuration. Nothing changes on upgrade: with no `privacy` setting the standard level applies, as before. `sh tools/leaktest.sh` (in `source/`) records what every driver's tests return and checks that none of the addresses, MAC addresses, e-mails, AS numbers, serial numbers or secrets of that data gets through the strict level.

## Trying a device first: devprobe

In the GUI, a device's right-click menu on Topology asks it for its facts, interfaces, port counters, neighbors, routes, routing protocols, firewall rules, configuration or a show command, Monitor ▸ Devices lists the devices with their state, and Configure ▸ Devices edits the inventory and the logins.

`source/tools/devprobe` runs the same drivers from any machine, macOS included, against an inventory file. It's the quickest way to check a device before it goes into a gateway:

```
cd source
cp tools/devprobe/lab.json.example lab.json      # edit the addresses
export CAT_PASSWORD='…' FGT_TOKEN='…'             # "env:NAME" in the file reads these
go run ./tools/devprobe -inventory lab.json -target all -op facts
go run ./tools/devprobe -inventory lab.json -target fg100e -op config > fg100e.conf
```

## Clustering

Several nodes are managed as one cluster. The cluster is for management and is independent of the gateway election.

- **Roles.** One node is the primary and the others are replicas.
- **Shared and per-node settings.** The `settings` block, the gateways' VIPs, keys and timers, the web login groups and the sign-in rules are shared. They can be edited on any node and are applied on the primary. Interface, priority, weight and the web and cluster blocks stay per node.
- **Joining.** Create a join code on a member (`--cluster-token`) and use it on the new node (`--cluster-join CODE`). A code works once, for an hour. A node keeps at most 20 unused codes; `--cluster-token-clear` (Operate ▸ Cluster ▸ **Clear join codes**) withdraws them.
- **Trust.** Nodes pin each other's certificates and sign every request.
- **Promotion and failover.** Promotion is explicit (`--cluster-promote`). With three or more members there is also automatic failover after 5 minutes, and the primary role is handed over before a planned restart. For an update the hand-over is temporary: the node that was primary when the update began is remembered (by whichever node holds the role, as it passes from node to node), and once nothing is queued, installing or restarting any more (30 seconds in a row) the role goes back to it. A node whose update failed, a member that was removed, or a promotion by hand (or by failover) drops it; a plain restart or shutdown leaves the role where it landed.
- **Updates.** Upload a release archive on any node (`--update-upload`). Each node then builds it, swaps its binary and restarts, one node at a time, with automatic rollback.

## Anycast addresses, BGP and OSPF

A gateway's anycast addresses (`extra_vips`) are held on `lo` of every node that runs the gateway, with a 10 s lifetime renewed every 3 s. FRR announces them over BGP (with BFD) or OSPF. An address is withdrawn when:

- the node's listener is not serving,
- the gateway is paused or stops,
- no BGP neighbor of its family is established (and OSPF is not carrying it), or
- netdir stops.

A `kill -9` takes it away within the lifetime. BGP and OSPF settings are per node: `--asn`, `--bgp-neighbor-add`, `--ospf-interface-add`; see `netdir --help`.

## Neighbor discovery (LLDP)

With `settings.lldp` on, every node runs lldpd. The switches then see the nodes, and each node reports the switch port it is on (`netdir --lldp` and the GUI). This is reporting only. The devices' own neighbor tables come from `device_neighbors`.

## DNS registration

Each node can put its own addresses into DNS, so its name follows the address it has (Configure ▸ Settings ▸ DNS, or `--dnsreg`). It uses RFC 2136 dynamic updates over TCP, signed with a TSIG key (hmac-md5, -sha1, -sha256, -sha384 or -sha512):

- `host.domain` gets the node's first IPv4 address (A) and first IPv6 address (AAAA).
- `host-interface.domain` gets every address of that interface.
- Each address gets a PTR record in its reverse zone (a /24 for IPv4, a /64 for IPv6), pointing at the first of its names.

The domain is the first search domain in `/etc/resolv.conf`, and the server is the primary named by the zone's SOA record, unless the `domain` and `server` settings say otherwise. A check runs every `interval_sec` (default 300, plus up to 30 % at random) and sends an update only for a record that's wrong or missing. Loopback, link-local and multicast addresses, interfaces that are down, interfaces matching `skip_interfaces`, and the gateways' own VIPs and anycast addresses are never registered under the node's name. The names given to a gateway are registered too: its VIP FQDN holds its shared addresses (A and AAAA) and its Anycast FQDN its anycast addresses, and each of those addresses gets a PTR record pointing back at its name (a paused anycast address gets neither), every node with registration turned on keeps them right. The setting is per node and never replicated (`dns_register` in the node's config file). The `key` is hidden from read-only accounts and from the troubleshooting bundle.

```
netdir --dnsreg-key ddns-key:c2VjcmV0c2VjcmV0 --dnsreg-enable
netdir --dnsreg-now        # check now and list every record
netdir --dnsreg-remove     # take this node's records out (turn registration off first)
```

## Configuration file

`/var/lib/netdir/netdir.conf` (JSON, mode 0600). Changes apply live: the daemon watches the file. `source/netdir.conf.example` is a starting point, and `netdir --help` lists every key. The top-level blocks are:

- `groups`: the gateways
- `settings`: shared by the cluster
- `web`: the GUI and MCP listener
- `cluster`, `bgp`, `ospf`, `snmp`, `syslog`, `dns_register`, `log_level`

Every change from any source is kept as a version in `/var/lib/netdir/versions`: `--versions`, `--version-diff`, `--version-restore`.

## Build from source

From `source/`:

```
go build -o netdir .
go test ./device             # the drivers: runs on any OS
go test ./...                # the daemon: Linux only
```

netdir uses Go's standard library only. The GUI's PAM login needs cgo and the PAM headers. A build without cgo serves no GUI, and with it no MCP endpoint.

## License

GPL-3.0; see `LICENSE`.
