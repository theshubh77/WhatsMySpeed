package network

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	ifOperStatusUp uint32 = 1

	// Windows IF_TYPE constants from ipifcons.h.
	ifTypeEthernetCsmacd   uint32 = 6
	ifTypeSoftwareLoopback uint32 = 24
	ifTypePropVirtual      uint32 = 53
	ifTypeIEEE80211        uint32 = 71
	ifTypeTunnel           uint32 = 131
	ifTypeWWANPP           uint32 = 243
	ifTypeWWANPP2          uint32 = 244

	// Windows TUNNEL_TYPE / NET_IF_ACCESS_TYPE / ADMIN / MEDIA constants from ifdef.h & ntddndis.h.
	tunnelTypeNone                uint32 = 0
	ndisMediumWan                 uint32 = 12
	ndisMediumTunnel              uint32 = 15
	ndisMediumLoopback            uint32 = 17
	ndisMediumIP                  uint32 = 19
	netIfAccessLoopback           uint32 = 1
	netIfAccessPointToPoint       uint32 = 3
	netIfAdminStatusUp            uint32 = 1
	mediaConnectStateDisconnected uint32 = 2

	flagHardwareInterface uint8 = 1 << 0
	flagFilterInterface   uint8 = 1 << 1
	flagConnectorPresent  uint8 = 1 << 2
	flagNotMediaConnected uint8 = 1 << 4

	// Ignore sub-50ms duplicate sample intervals (e.g., rapid timer/UI wakes) so transient
	// NDIS batch flushes are not amplified into huge false speed spikes.
	minSampleElapsedSec = 0.05
	// Sanity bound per interface (400 Gbps) to reject corrupt/uninitialized counter jumps.
	maxInterfaceBytesPerSec = 50_000_000_000.0
)

var (
	modIphlpapi      = windows.NewLazySystemDLL("iphlpapi.dll")
	procGetIfTable2  = modIphlpapi.NewProc("GetIfTable2")
	procFreeMibTable = modIphlpapi.NewProc("FreeMibTable")
)

// mibIfRow2 mirrors Windows MIB_IF_ROW2 from netioapi.h.
type mibIfRow2 struct {
	InterfaceLuid               uint64
	InterfaceIndex              uint32
	InterfaceGuid               windows.GUID
	Alias                       [257]uint16
	Description                 [257]uint16
	PhysicalAddressLength       uint32
	PhysicalAddress             [32]byte
	PermanentPhysicalAddress    [32]byte
	Mtu                         uint32
	Type                        uint32
	TunnelType                  uint32
	MediaType                   uint32
	PhysicalMediumType          uint32
	AccessType                  uint32
	DirectionType               uint32
	InterfaceAndOperStatusFlags uint8
	OperStatus                  uint32
	AdminStatus                 uint32
	MediaConnectState           uint32
	NetworkGuid                 windows.GUID
	ConnectionType              uint32
	TransmitLinkSpeed           uint64
	ReceiveLinkSpeed            uint64
	InOctets                    uint64
	InUcastPkts                 uint64
	InNUcastPkts                uint64
	InDiscards                  uint64
	InErrors                    uint64
	InUnknownProtos             uint64
	InUcastOctets               uint64
	InMulticastOctets           uint64
	InBroadcastOctets           uint64
	OutOctets                   uint64
	OutUcastPkts                uint64
	OutNUcastPkts               uint64
	OutDiscards                 uint64
	OutErrors                   uint64
	OutUcastOctets              uint64
	OutMulticastOctets          uint64
	OutBroadcastOctets          uint64
	OutQLen                     uint64
}

// mibIfTable2 mirrors Windows MIB_IF_TABLE2 from netioapi.h.
type mibIfTable2 struct {
	NumEntries uint32
	_          uint32 // natural 8-byte alignment padding for Table[0].InterfaceLuid
	Table      [1]mibIfRow2
}

// SpeedSample represents instantaneous upload and download speeds and exact byte deltas since the prior tick.
type SpeedSample struct {
	DownloadBytesPerSec float64
	UploadBytesPerSec   float64
	DownloadBytes       uint64
	UploadBytes         uint64
	ActiveInterfaces    int
	Timestamp           time.Time
}

type interfaceCounters struct {
	luid      uint64
	inOctets  uint64
	outOctets uint64
}

type counterSnapshotFn func() ([]interfaceCounters, error)

// Monitor tracks cumulative interface octets and computes per-second upload/download rates.
type Monitor struct {
	mu          sync.Mutex
	initialized bool
	lastTime    time.Time
	lastSample  SpeedSample
	lastByLUID  map[uint64]interfaceCounters
	readFn      counterSnapshotFn
	nowFn       func() time.Time
}

// NewMonitor creates a Monitor backed by Windows GetIfTable2.
func NewMonitor() *Monitor {
	return newMonitorWithDeps(readWindowsCounters, time.Now)
}

func newMonitorWithDeps(readFn counterSnapshotFn, nowFn func() time.Time) *Monitor {
	return &Monitor{
		lastByLUID: make(map[uint64]interfaceCounters),
		readFn:     readFn,
		nowFn:      nowFn,
	}
}

// Reset clears previous interface baselines so the next Sample call starts fresh.
func (m *Monitor) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.initialized = false
	m.lastSample = SpeedSample{}
	clear(m.lastByLUID)
}

// Sample reads current interface counters and returns bytes/sec since the previous Sample.
func (m *Monitor) Sample() (SpeedSample, error) {
	rows, err := m.readFn()
	now := m.nowFn()

	m.mu.Lock()
	defer m.mu.Unlock()

	if err != nil {
		m.initialized = false
		m.lastSample = SpeedSample{}
		clear(m.lastByLUID)
		return SpeedSample{Timestamp: now}, err
	}

	current := make(map[uint64]interfaceCounters, len(rows))
	for _, r := range rows {
		current[r.luid] = r
	}

	if !m.initialized {
		m.lastByLUID = current
		m.lastTime = now
		m.initialized = true
		m.lastSample = SpeedSample{
			ActiveInterfaces: len(current),
			Timestamp:        now,
		}
		return m.lastSample, nil
	}

	elapsed := now.Sub(m.lastTime).Seconds()
	// Guard against system sleep/suspend spikes or clock jumps.
	if elapsed <= 0 || elapsed > 10.0 {
		m.lastByLUID = current
		m.lastTime = now
		m.lastSample = SpeedSample{
			ActiveInterfaces: len(current),
			Timestamp:        now,
		}
		return m.lastSample, nil
	}

	// Preserve the current baseline if called again within a tiny burst window.
	if elapsed < minSampleElapsedSec {
		return SpeedSample{
			DownloadBytesPerSec: m.lastSample.DownloadBytesPerSec,
			UploadBytesPerSec:   m.lastSample.UploadBytesPerSec,
			ActiveInterfaces:    len(current),
			Timestamp:           now,
		}, nil
	}

	maxPlausibleDelta := uint64(maxInterfaceBytesPerSec * elapsed)
	var deltaIn, deltaOut uint64
	for luid, cur := range current {
		prev, ok := m.lastByLUID[luid]
		if !ok {
			continue
		}
		if cur.inOctets >= prev.inOctets {
			d := cur.inOctets - prev.inOctets
			if d <= maxPlausibleDelta {
				deltaIn += d
			}
		}
		if cur.outOctets >= prev.outOctets {
			d := cur.outOctets - prev.outOctets
			if d <= maxPlausibleDelta {
				deltaOut += d
			}
		}
	}

	m.lastByLUID = current
	m.lastTime = now
	m.lastSample = SpeedSample{
		DownloadBytesPerSec: float64(deltaIn) / elapsed,
		UploadBytesPerSec:   float64(deltaOut) / elapsed,
		DownloadBytes:       deltaIn,
		UploadBytes:         deltaOut,
		ActiveInterfaces:    len(current),
		Timestamp:           now,
	}

	return m.lastSample, nil
}

var (
	// Unambiguous virtual, VPN, loopback, bridge, and host-switch driver descriptions.
	// Checked even when flagHardwareInterface is set because some third-party VPN/TAP
	// and loopback drivers misreport themselves as physical adapters.
	virtualAndVPNDriverDescriptions = []string{
		"hyper-v virtual",
		"hyper-v network switch",
		"failover cluster",
		"netft",
		"vmware virtual ethernet",
		"vmware network adapter",
		"virtualbox host-only",
		"parallels host-only",
		"parallels shared",
		"mac bridge miniport",
		"network adapter multiplexor",
		"wi-fi direct virtual",
		"hosted network virtual",
		"wan miniport",
		"npcap",
		"winpcap",
		"km-test",
		"microsoft loopback",
		"loopback adapter",
		"wintun",
		"wireguard",
		"tailscale",
		"zerotier",
		"tap-windows",
		"tap-win",
		"tap0901",
		"tap-nordvpn",
		"tap-protonvpn",
		"tuntap",
		"wintap",
		"openvpn",
		"ovpn-dco",
		"nordlynx",
		"nordvpn",
		"nordwhisper",
		"protonvpn",
		"cloudflarewarp",
		"cloudflare warp",
		"mullvad",
		"surfshark",
		"expressvpn",
		"windscribe",
		"private internet access",
		"amnezia",
		"anyconnect",
		"cisco secure client",
		"pangp",
		"globalprotect",
		"fortinet",
		"fortissl",
		"forticlient",
		"endpoint security vpn",
		"check point",
		"pulse secure",
		"ivanti",
		"juniper network",
		"softether",
		"vpn client adapter",
		"hamachi",
		"radmin vpn",
		"netextender",
		"zscaler",
		"netskope",
		"cato client",
		"cato vpn",
		"cato networks",
		"cato sdp",
		"citrix virtual",
		"kaspersky security data escort",
		"hotspot shield",
		"anchorfree",
		"netbird",
		"hiddify",
		"nekobox",
		"teamviewer vpn",
		"shrew soft",
		"barracuda vpn",
		"barracuda network access",
		"barracuda virtual",
		"sophos ssl",
		"sophos tap",
		"sophos connect",
		"sophos vpn",
		"watchguard",
		"strongswan",
		"openconnect",
		"sing-tun",
		"sing-box",
		"clash",
		"mihomo",
		"nekoray",
		"tun2socks",
		"v2ray",
		"xray",
		"shadowsocks",
		"outline-tap",
		"outline tun",
		"teredo",
		"isatap",
		"6to4",
		"ip-https",
		"kernel debug",
		"sstp",
		"ikev2",
		"l2tp",
		"pptp",
		"pppoe",
	}

	// Broader switch, host-only, and container labels applied only when flagHardwareInterface is 0
	// so legitimate hardware NICs with custom user aliases are never hidden.
	nonHardwareVirtualPatterns = []string{
		"vethernet",
		"virtual switch",
		"default switch",
		"virtual adapter",
		"wsl",
		"vmnet",
		"host-only",
		"dockernat",
		"docker",
		"loopback",
		"network bridge",
		"virtual ethernet",
		"pseudo-interface",
		"tunnel",
		"vpn",
	}
)

func matchesAnySubstring(text string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func isCountableIfType(typ uint32) bool {
	switch typ {
	case ifTypeEthernetCsmacd, ifTypeIEEE80211, ifTypeWWANPP, ifTypeWWANPP2:
		return true
	default:
		return false
	}
}

func isWWANIfType(typ uint32) bool {
	return typ == ifTypeWWANPP || typ == ifTypeWWANPP2
}

func isVirtualOrVPNDriverDescription(lowerDesc string) bool {
	return matchesAnySubstring(lowerDesc, virtualAndVPNDriverDescriptions)
}

func isVirtualSwitchOrPseudoAdapter(alias, desc string) bool {
	lowerAlias := strings.ToLower(alias)
	lowerDesc := strings.ToLower(desc)
	if matchesAnySubstring(lowerAlias, virtualAndVPNDriverDescriptions) ||
		matchesAnySubstring(lowerDesc, virtualAndVPNDriverDescriptions) {
		return true
	}
	combined := lowerAlias + " " + lowerDesc
	return matchesAnySubstring(combined, nonHardwareVirtualPatterns)
}

func isCountableInterface(row *mibIfRow2) bool {
	if row.OperStatus != ifOperStatusUp {
		return false
	}
	if row.AdminStatus > netIfAdminStatusUp {
		return false
	}
	if row.MediaConnectState == mediaConnectStateDisconnected {
		return false
	}
	if row.InterfaceAndOperStatusFlags&flagNotMediaConnected != 0 {
		return false
	}
	if !isCountableIfType(row.Type) {
		return false
	}
	if row.TunnelType != tunnelTypeNone {
		return false
	}
	switch row.MediaType {
	case ndisMediumWan, ndisMediumTunnel, ndisMediumLoopback:
		return false
	case ndisMediumIP:
		if !isWWANIfType(row.Type) {
			return false
		}
	}
	if row.AccessType == netIfAccessLoopback {
		return false
	}
	// L3 VPN TUN adapters and Windows WAN Miniports report Point-to-Point access on
	// non-WWAN links; reject them generically to stop VPN double-counting.
	if row.AccessType == netIfAccessPointToPoint && !isWWANIfType(row.Type) {
		return false
	}
	// Exclude NDIS Light-Weight Filters / WFP filter layers stacked on top of NICs.
	if row.InterfaceAndOperStatusFlags&flagFilterInterface != 0 {
		return false
	}
	// Prefer hardware NICs or connected endpoints to avoid virtual/pseudo bloat.
	if row.InterfaceAndOperStatusFlags&(flagHardwareInterface|flagConnectorPresent) == 0 {
		return false
	}

	desc := windows.UTF16ToString(row.Description[:])
	// Always check immutable driver descriptions so VPN/TAP/loopback drivers that omit
	// NCF_VIRTUAL still do not double-count traffic.
	if isVirtualOrVPNDriverDescription(strings.ToLower(desc)) {
		return false
	}

	// Avoid double-counting internal Hyper-V/WSL/Docker/VM/VPN switches when not hardware NICs.
	if row.InterfaceAndOperStatusFlags&flagHardwareInterface == 0 {
		alias := windows.UTF16ToString(row.Alias[:])
		if isVirtualSwitchOrPseudoAdapter(alias, desc) {
			return false
		}
	}
	return true
}

func readWindowsCounters() ([]interfaceCounters, error) {
	var tablePtr *mibIfTable2
	r1, _, _ := procGetIfTable2.Call(uintptr(unsafe.Pointer(&tablePtr)))
	if r1 != 0 {
		return nil, fmt.Errorf("GetIfTable2 failed with status 0x%x", r1)
	}
	if tablePtr == nil {
		return nil, nil
	}
	defer procFreeMibTable.Call(uintptr(unsafe.Pointer(tablePtr)))

	n := int(tablePtr.NumEntries)
	if n == 0 {
		return nil, nil
	}

	rows := unsafe.Slice(&tablePtr.Table[0], n)
	counters := make([]interfaceCounters, 0, n)
	for i := range rows {
		row := &rows[i]
		if !isCountableInterface(row) {
			continue
		}
		counters = append(counters, interfaceCounters{
			luid:      row.InterfaceLuid,
			inOctets:  row.InOctets,
			outOctets: row.OutOctets,
		})
	}
	return counters, nil
}
