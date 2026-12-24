package network

import (
	"math"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestMibIfRow2Layout(t *testing.T) {
	var row mibIfRow2
	var tbl mibIfTable2

	if got := unsafe.Offsetof(tbl.Table); got != 8 {
		t.Fatalf("MIB_IF_TABLE2.Table offset = %d, want 8", got)
	}
	if got := unsafe.Sizeof(row); got != 1352 {
		t.Fatalf("sizeof(MIB_IF_ROW2) = %d, want 1352", got)
	}

	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"InterfaceLuid", unsafe.Offsetof(row.InterfaceLuid), 0},
		{"InterfaceIndex", unsafe.Offsetof(row.InterfaceIndex), 8},
		{"InterfaceGuid", unsafe.Offsetof(row.InterfaceGuid), 12},
		{"Alias", unsafe.Offsetof(row.Alias), 28},
		{"Description", unsafe.Offsetof(row.Description), 542},
		{"Type", unsafe.Offsetof(row.Type), 1128},
		{"TunnelType", unsafe.Offsetof(row.TunnelType), 1132},
		{"MediaType", unsafe.Offsetof(row.MediaType), 1136},
		{"AccessType", unsafe.Offsetof(row.AccessType), 1144},
		{"Flags", unsafe.Offsetof(row.InterfaceAndOperStatusFlags), 1152},
		{"OperStatus", unsafe.Offsetof(row.OperStatus), 1156},
		{"AdminStatus", unsafe.Offsetof(row.AdminStatus), 1160},
		{"MediaConnectState", unsafe.Offsetof(row.MediaConnectState), 1164},
		{"InOctets", unsafe.Offsetof(row.InOctets), 1208},
		{"OutOctets", unsafe.Offsetof(row.OutOctets), 1280},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("offsetof(%s) = %d, want %d", c.name, c.got, c.want)
		}
	}
}

func TestFormatSpeed(t *testing.T) {
	cases := []struct {
		in   float64
		val  string
		unit string
	}{
		{-5, "0", "B/s"},
		{math.NaN(), "0", "B/s"},
		{math.Inf(1), "0", "B/s"},
		{0, "0", "B/s"},
		{512, "512", "B/s"},
		{1023, "1023", "B/s"},
		{1023.8, "1.00", "KB/s"},
		{1024, "1.00", "KB/s"},
		{1536, "1.50", "KB/s"},
		{10 * 1024, "10.0", "KB/s"},
		{42.75 * 1024, "42.8", "KB/s"},
		{1023.95 * 1024, "1.00", "MB/s"},
		{1.5 * 1024 * 1024, "1.50", "MB/s"},
		{256 * 1024 * 1024, "256", "MB/s"},
		{2.25 * 1024 * 1024 * 1024, "2.25", "GB/s"},
	}

	for _, tc := range cases {
		got := FormatSpeed(tc.in)
		if got.Value != tc.val || got.Unit != tc.unit {
			t.Errorf("FormatSpeed(%v) = %q %q, want %q %q", tc.in, got.Value, got.Unit, tc.val, tc.unit)
		}
	}
}

func TestFormatSpeedBits(t *testing.T) {
	cases := []struct {
		inBytesPerSec float64
		val           string
		unit          string
	}{
		{-1, "0", "bps"},
		{math.NaN(), "0", "bps"},
		{0, "0", "bps"},
		{100, "800", "bps"},
		{125, "1.00", "Kbps"},
		{1500000, "12.0", "Mbps"},   // 12 Mbps
		{3750000, "30.0", "Mbps"},   // 30 Mbps
		{125000000, "1.00", "Gbps"}, // 1 Gbps
	}

	for _, tc := range cases {
		got := FormatSpeedBits(tc.inBytesPerSec)
		if got.Value != tc.val || got.Unit != tc.unit {
			t.Errorf("FormatSpeedBits(%v) = %q %q, want %q %q", tc.inBytesPerSec, got.Value, got.Unit, tc.val, tc.unit)
		}
	}
}

func TestFormatBytes(t *testing.T) {
	cases := []struct {
		total uint64
		val   string
		unit  string
	}{
		{0, "0", "B"},
		{950, "950", "B"},
		{1024, "1.00", "KB"},
		{512 * 1024, "512", "KB"},
		{1536 * 1024, "1.50", "MB"},
		{12 * 1024 * 1024, "12.0", "MB"},
		{150 * 1024 * 1024, "150", "MB"},
		{2 * 1024 * 1024 * 1024, "2.00", "GB"},
		{3 * 1024 * 1024 * 1024 * 1024, "3.00", "TB"},
	}
	for _, tc := range cases {
		got := FormatBytes(tc.total)
		if got.Value != tc.val || got.Unit != tc.unit {
			t.Errorf("FormatBytes(%d) = %q %q, want %q %q", tc.total, got.Value, got.Unit, tc.val, tc.unit)
		}
	}
}

func TestMonitorDeltaAndWrapProtection(t *testing.T) {
	now := time.Unix(1000, 0)
	step := 0
	snapshots := [][]interfaceCounters{
		{{luid: 1, inOctets: 1000, outOctets: 500}},
		{{luid: 1, inOctets: 3000, outOctets: 1500}},
		// Counter reset on luid 1 + new interface luid 2 appears
		{{luid: 1, inOctets: 100, outOctets: 50}, {luid: 2, inOctets: 9000, outOctets: 4000}},
		// Both increment cleanly
		{{luid: 1, inOctets: 1100, outOctets: 550}, {luid: 2, inOctets: 10000, outOctets: 4500}},
	}

	m := newMonitorWithDeps(
		func() ([]interfaceCounters, error) {
			rows := snapshots[step]
			step++
			return rows, nil
		},
		func() time.Time { return now },
	)

	s0, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if s0.DownloadBytesPerSec != 0 || s0.UploadBytesPerSec != 0 {
		t.Fatalf("first sample should be zero baseline, got %+v", s0)
	}

	now = now.Add(2 * time.Second)
	s1, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if s1.DownloadBytesPerSec != 1000 || s1.UploadBytesPerSec != 500 || s1.DownloadBytes != 2000 || s1.UploadBytes != 1000 {
		t.Fatalf("unexpected s1: %+v", s1)
	}

	now = now.Add(1 * time.Second)
	s2, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if s2.DownloadBytesPerSec != 0 || s2.UploadBytesPerSec != 0 || s2.DownloadBytes != 0 || s2.UploadBytes != 0 {
		t.Fatalf("counter reset/new NIC should not spike, got %+v", s2)
	}

	now = now.Add(1 * time.Second)
	s3, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if s3.DownloadBytesPerSec != 2000 || s3.UploadBytesPerSec != 1000 || s3.DownloadBytes != 2000 || s3.UploadBytes != 1000 {
		t.Fatalf("unexpected s3: %+v", s3)
	}
}

func TestLiveGetIfTable2(t *testing.T) {
	m := NewMonitor()
	s, err := m.Sample()
	if err != nil {
		t.Fatalf("live GetIfTable2 failed: %v", err)
	}
	t.Logf("Live active countable interfaces: %d", s.ActiveInterfaces)
}

func copyU16(dst []uint16, s string) {
	for i := 0; i < len(s) && i < len(dst)-1; i++ {
		dst[i] = uint16(s[i])
	}
}

func makeTestIfRow(alias, desc string, typ uint32, flags uint8) mibIfRow2 {
	row := mibIfRow2{
		OperStatus:                  ifOperStatusUp,
		Type:                        typ,
		InterfaceAndOperStatusFlags: flags,
	}
	copyU16(row.Alias[:], alias)
	copyU16(row.Description[:], desc)
	return row
}

func TestIsCountableInterfaceFiltersVirtualSwitches(t *testing.T) {
	// Real hardware NIC must always pass even if driver/alias mentions Hyper-V or a VPN label.
	hw := makeTestIfRow(
		"Tailscale Uplink",
		"Mellanox ConnectX Ethernet Adapter (Hyper-V SR-IOV)",
		ifTypeEthernetCsmacd,
		flagHardwareInterface|flagConnectorPresent,
	)
	if !isCountableInterface(&hw) {
		t.Fatal("expected hardware NIC to be countable")
	}

	// Non-hardware USB/tether, Bluetooth PAN, and WWAN cellular adapters should pass.
	usb := makeTestIfRow("USB Ethernet", "Remote NDIS Compatible Device", ifTypeEthernetCsmacd, flagConnectorPresent)
	if !isCountableInterface(&usb) {
		t.Fatal("expected non-virtual RNDIS/tether adapter to be countable")
	}

	bt := makeTestIfRow("Bluetooth Network Connection", "Bluetooth Device (Personal Area Network)", ifTypeEthernetCsmacd, flagConnectorPresent)
	if !isCountableInterface(&bt) {
		t.Fatal("expected Bluetooth PAN adapter to be countable")
	}

	wwan := makeTestIfRow("Cellular", "Generic Mobile Broadband Adapter", ifTypeWWANPP, flagHardwareInterface|flagConnectorPresent)
	wwan.AccessType = netIfAccessPointToPoint
	if !isCountableInterface(&wwan) {
		t.Fatal("expected WWAN point-to-point cellular adapter to be countable")
	}

	// Non-hardware vEthernet / WSL / VMware / VPN adapters must be excluded to prevent double-counting.
	for _, name := range []string{
		"vEthernet (WSL (Hyper-V firewall))",
		"Hyper-V Virtual Ethernet Adapter",
		"VMware Network Adapter VMnet8",
		"VirtualBox Host-Only Ethernet Adapter",
		"Tailscale Tunnel",
		"Npcap Loopback Adapter",
	} {
		vRow := makeTestIfRow(name, "", ifTypeEthernetCsmacd, flagConnectorPresent)
		if isCountableInterface(&vRow) {
			t.Fatalf("virtual adapter %q should be excluded from physical counters", name)
		}
	}
}

func TestIsCountableInterfaceVPNAndTunnelEdgeCases(t *testing.T) {
	cases := []struct {
		name string
		row  mibIfRow2
		want bool
	}{
		{
			name: "unknown L3 TUN VPN caught by point-to-point access",
			row: func() mibIfRow2 {
				r := makeTestIfRow("AcmeVPN", "AcmeCorp PrivateLink Adapter", ifTypeEthernetCsmacd, flagConnectorPresent)
				r.AccessType = netIfAccessPointToPoint
				return r
			}(),
			want: false,
		},
		{
			name: "broken TAP-Windows claiming hardware flag",
			row:  makeTestIfRow("OpenVPN TAP", "TAP-Windows Adapter V9", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "OpenVPN DCO virtual adapter",
			row:  makeTestIfRow("OpenVPN Data Channel Offload", "OpenVPN Data Channel Offload", ifTypeEthernetCsmacd, flagConnectorPresent),
			want: false,
		},
		{
			name: "NordLynx tunnel",
			row:  makeTestIfRow("NordLynx", "NordLynx Tunnel", ifTypeEthernetCsmacd, flagConnectorPresent),
			want: false,
		},
		{
			name: "ProtonVPN tunnel",
			row:  makeTestIfRow("ProtonVPN", "ProtonVPN Tunnel", ifTypeEthernetCsmacd, flagConnectorPresent),
			want: false,
		},
		{
			name: "Cloudflare WARP virtual adapter",
			row:  makeTestIfRow("CloudflareWARP", "Cloudflare WARP Virtual Adapter", ifTypeEthernetCsmacd, flagConnectorPresent),
			want: false,
		},
		{
			name: "Mullvad tunnel",
			row:  makeTestIfRow("Mullvad", "Mullvad Tunnel", ifTypeEthernetCsmacd, flagConnectorPresent),
			want: false,
		},
		{
			name: "Cisco AnyConnect proprietary virtual type",
			row:  makeTestIfRow("Cisco AnyConnect", "Cisco AnyConnect Virtual Miniport Adapter", ifTypePropVirtual, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "GlobalProtect PANGP with hardware flag",
			row:  makeTestIfRow("Ethernet 4", "PANGP Virtual Ethernet Adapter Secure", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Windows PPP VPN interface",
			row:  makeTestIfRow("Work VPN", "WAN Miniport (SSTP)", 23, flagConnectorPresent),
			want: false,
		},
		{
			name: "IP tunnel flagged via TunnelType despite Ethernet ifType",
			row: func() mibIfRow2 {
				r := makeTestIfRow("Corporate Tunnel", "Generic IP Adapter", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent)
				r.TunnelType = 14 // TUNNEL_TYPE_TEREDO
				return r
			}(),
			want: false,
		},
		{
			name: "Loopback access type claiming Ethernet hardware flag",
			row: func() mibIfRow2 {
				r := makeTestIfRow("Loopback", "Generic Adapter", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent)
				r.AccessType = netIfAccessLoopback
				return r
			}(),
			want: false,
		},
		{
			name: "Npcap Loopback claiming hardware flag",
			row:  makeTestIfRow("Ethernet 9", "Npcap Loopback Adapter", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Wi-Fi Direct Mobile Hotspot virtual AP",
			row:  makeTestIfRow("Local Area Connection* 10", "Microsoft Wi-Fi Direct Virtual Adapter", ifTypeIEEE80211, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Disconnected MediaConnectState on active physical NIC",
			row: func() mibIfRow2 {
				r := makeTestIfRow("Ethernet", "Realtek PCIe GbE Family Controller", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent)
				r.MediaConnectState = mediaConnectStateDisconnected
				return r
			}(),
			want: false,
		},
		{
			name: "Win 10 TAP-Win32 adapter claiming hardware flag",
			row:  makeTestIfRow("Ethernet 5", "TAP-Win32 Adapter V9", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Zscaler SASE adapter with Broadcast access",
			row:  makeTestIfRow("Zscaler", "Zscaler Network Adapter", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Kaspersky Security Data Escort Adapter",
			row:  makeTestIfRow("Kaspersky VPN", "Kaspersky Security Data Escort Adapter", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Hotspot Shield AnchorFree virtual adapter",
			row:  makeTestIfRow("Hotspot Shield", "AnchorFree TAP-Windows Adapter", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Cato Client virtual adapter",
			row:  makeTestIfRow("Cato", "Cato Client Virtual Adapter", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Hardware NIC containing Authenticator text must not false-match cato",
			row:  makeTestIfRow("Ethernet", "Intel(R) Ethernet Controller (802.1X Authenticator)", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: true,
		},
		{
			name: "NdisMediumIP non-WWAN L3 TUN adapter",
			row: func() mibIfRow2 {
				r := makeTestIfRow("CustomTUN", "Generic Kernel Tunnel", ifTypeEthernetCsmacd, flagConnectorPresent)
				r.MediaType = ndisMediumIP
				return r
			}(),
			want: false,
		},
		{
			name: "WWAN 4G/5G MBIM adapter with NdisMediumIP remains countable",
			row: func() mibIfRow2 {
				r := makeTestIfRow("Cellular", "Fibocom L850-GL 4G LTE", ifTypeWWANPP2, flagHardwareInterface|flagConnectorPresent)
				r.MediaType = ndisMediumIP
				r.AccessType = netIfAccessPointToPoint
				return r
			}(),
			want: true,
		},
		{
			name: "Win 10 Hosted Network Virtual Adapter SoftAP",
			row:  makeTestIfRow("Local Area Connection* 14", "Microsoft Hosted Network Virtual Adapter", ifTypeIEEE80211, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "NotMediaConnected flag set on physical NIC",
			row:  makeTestIfRow("Ethernet", "Realtek PCIe GbE Family Controller", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent|flagNotMediaConnected),
			want: false,
		},
		{
			name: "AdminStatus down on active physical NIC",
			row: func() mibIfRow2 {
				r := makeTestIfRow("Ethernet", "Realtek PCIe GbE Family Controller", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent)
				r.AdminStatus = 2
				return r
			}(),
			want: false,
		},
		{
			name: "Microsoft Failover Cluster Virtual Adapter",
			row:  makeTestIfRow("Cluster", "Microsoft Failover Cluster Virtual Adapter", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Check Point Endpoint Security VPN",
			row:  makeTestIfRow("VPN", "Check Point Virtual Network Adapter For Endpoint VPN Client", ifTypeEthernetCsmacd, flagHardwareInterface|flagConnectorPresent),
			want: false,
		},
		{
			name: "Localized Pseudo-Interface without hardware flag",
			row:  makeTestIfRow("Pseudo-Interface 2", "Generic Kernel Pseudo-Interface", ifTypeEthernetCsmacd, flagConnectorPresent),
			want: false,
		},
		{
			name: "Physical Wi-Fi NIC remains countable alongside VPNs",
			row:  makeTestIfRow("Wi-Fi", "Intel(R) Wi-Fi 6E AX211 160MHz", ifTypeIEEE80211, flagHardwareInterface|flagConnectorPresent),
			want: true,
		},
	}

	for _, tc := range cases {
		if got := isCountableInterface(&tc.row); got != tc.want {
			t.Fatalf("%s: got countable=%v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestIsCountableInterfaceVMHostVsGuest(t *testing.T) {
	guestNICs := []struct {
		alias string
		desc  string
		flags uint8
	}{
		{"Ethernet", "Microsoft Hyper-V Network Adapter", flagConnectorPresent},
		{"Ethernet", "Microsoft Hyper-V Network Adapter #2", flagHardwareInterface | flagConnectorPresent},
		{"Ethernet0", "vmxnet3 Ethernet Adapter", flagConnectorPresent},
		{"Ethernet", "Red Hat VirtIO Ethernet Adapter", flagConnectorPresent},
		{"Ethernet", "Parallels VirtIO Ethernet Adapter", flagConnectorPresent},
		{"Ethernet 2", "Intel(R) PRO/1000 MT Desktop Adapter", flagHardwareInterface | flagConnectorPresent},
	}
	for _, g := range guestNICs {
		row := makeTestIfRow(g.alias, g.desc, ifTypeEthernetCsmacd, g.flags)
		if !isCountableInterface(&row) {
			t.Fatalf("guest VM NIC %q (%q) with flags=0x%02x should be countable", g.alias, g.desc, g.flags)
		}
	}

	hostSwitches := []struct {
		alias string
		desc  string
		flags uint8
	}{
		{"vEthernet (Default Switch)", "Hyper-V Virtual Ethernet Adapter", flagConnectorPresent},
		{"vEthernet (External)", "Hyper-V Virtual Ethernet Adapter #2", flagHardwareInterface | flagConnectorPresent},
		{"vEthernet (DockerNAT)", "Hyper-V Virtual Ethernet Adapter #3", flagConnectorPresent},
		{"VMware Network Adapter VMnet8", "VMware Virtual Ethernet Adapter for VMnet8", flagHardwareInterface | flagConnectorPresent},
		{"VirtualBox Host-Only Network", "VirtualBox Host-Only Ethernet Adapter", flagHardwareInterface | flagConnectorPresent},
		{"Parallels Shared", "Parallels Shared Networking Adapter", flagHardwareInterface | flagConnectorPresent},
		{"Network Bridge", "MAC Bridge Miniport", flagHardwareInterface | flagConnectorPresent},
		{"NIC Team", "Microsoft Network Adapter Multiplexor Driver", flagHardwareInterface | flagConnectorPresent},
	}
	for _, h := range hostSwitches {
		row := makeTestIfRow(h.alias, h.desc, ifTypeEthernetCsmacd, h.flags)
		if isCountableInterface(&row) {
			t.Fatalf("host switch/bridge %q (%q) with flags=0x%02x should be excluded", h.alias, h.desc, h.flags)
		}
	}
}

func TestMonitorWithVPNAndPhysicalAdapter(t *testing.T) {
	now := time.Unix(2000, 0)
	step := 0

	physical := makeTestIfRow("Wi-Fi", "Intel(R) Wi-Fi 6E AX211", ifTypeIEEE80211, flagHardwareInterface|flagConnectorPresent)
	physical.InterfaceLuid = 100
	vpn := makeTestIfRow("NordLynx", "NordLynx Tunnel", ifTypeEthernetCsmacd, flagConnectorPresent)
	vpn.InterfaceLuid = 200
	vpn.AccessType = netIfAccessPointToPoint

	filterRows := func(rows []*mibIfRow2) []interfaceCounters {
		out := make([]interfaceCounters, 0, len(rows))
		for _, r := range rows {
			if isCountableInterface(r) {
				out = append(out, interfaceCounters{
					luid:      r.InterfaceLuid,
					inOctets:  r.InOctets,
					outOctets: r.OutOctets,
				})
			}
		}
		return out
	}

	m := newMonitorWithDeps(func() ([]interfaceCounters, error) {
		step++
		switch step {
		case 1:
			physical.InOctets, physical.OutOctets = 10_000_000, 1_000_000
			vpn.InOctets, vpn.OutOctets = 9_500_000, 900_000
			return filterRows([]*mibIfRow2{&physical, &vpn}), nil
		case 2:
			// Both physical NIC and VPN advance by ~10 MB/s down, 2 MB/s up: must count once.
			physical.InOctets, physical.OutOctets = 20_000_000, 3_000_000
			vpn.InOctets, vpn.OutOctets = 19_500_000, 2_900_000
			return filterRows([]*mibIfRow2{&physical, &vpn}), nil
		default:
			// VPN disconnects mid-stream; physical NIC continues at 5 MB/s down, 1 MB/s up.
			physical.InOctets, physical.OutOctets = 25_000_000, 4_000_000
			return filterRows([]*mibIfRow2{&physical}), nil
		}
	}, func() time.Time { return now })

	if _, err := m.Sample(); err != nil {
		t.Fatal(err)
	}

	now = now.Add(1 * time.Second)
	s2, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if s2.ActiveInterfaces != 1 || s2.DownloadBytesPerSec != 10_000_000 || s2.UploadBytesPerSec != 2_000_000 {
		t.Fatalf("expected 1x speed without VPN double-counting, got %+v", s2)
	}

	now = now.Add(1 * time.Second)
	s3, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if s3.ActiveInterfaces != 1 || s3.DownloadBytesPerSec != 5_000_000 || s3.UploadBytesPerSec != 1_000_000 {
		t.Fatalf("expected clean transition when VPN disconnects, got %+v", s3)
	}
}

func TestMonitorMicroIntervalAndCounterGlitchProtection(t *testing.T) {
	now := time.Unix(3000, 0)
	var inOctets uint64 = 1_000_000
	var outOctets uint64 = 500_000
	var readErr error

	m := newMonitorWithDeps(func() ([]interfaceCounters, error) {
		if readErr != nil {
			return nil, readErr
		}
		return []interfaceCounters{{luid: 1, inOctets: inOctets, outOctets: outOctets}}, nil
	}, func() time.Time { return now })

	if _, err := m.Sample(); err != nil {
		t.Fatal(err)
	}

	// Normal 1s window: 2 MB/s down, 1 MB/s up.
	now = now.Add(1 * time.Second)
	inOctets += 2_000_000
	outOctets += 1_000_000
	s1, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if s1.DownloadBytesPerSec != 2_000_000 || s1.UploadBytesPerSec != 1_000_000 {
		t.Fatalf("unexpected s1: %+v", s1)
	}

	// Sub-50ms duplicate tick (+10ms) with a 100 KB burst must not amplify to 10 MB/s or wipe baseline.
	now = now.Add(10 * time.Millisecond)
	inOctets += 100_000
	sBurst, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if sBurst.DownloadBytesPerSec != 2_000_000 {
		t.Fatalf("expected sub-50ms tick to preserve last valid rate (2 MB/s), got %+v", sBurst)
	}

	// Completing the 1s window (+990ms from s1) accounts for the full second cleanly.
	now = now.Add(990 * time.Millisecond)
	inOctets += 900_000 // total 1,000,000 over 1.000s since s1
	s2, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(s2.DownloadBytesPerSec-1_000_000) > 1.0 {
		t.Fatalf("expected 1 MB/s over intact 1s window, got %+v", s2)
	}

	// Corrupt driver jump (> 50 GB/s) must be dropped instead of producing a fake terabit spike.
	now = now.Add(1 * time.Second)
	inOctets += 200_000_000_000
	sGlitch, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if sGlitch.DownloadBytesPerSec != 0 {
		t.Fatalf("expected implausible counter jump to be ignored, got %+v", sGlitch)
	}

	// Read error resets baseline so recovery does not spike.
	now = now.Add(1 * time.Second)
	readErr = errForcedRead
	if _, err := m.Sample(); err == nil {
		t.Fatal("expected error")
	}

	readErr = nil
	now = now.Add(1 * time.Second)
	inOctets += 5_000_000
	sRecover, err := m.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if sRecover.DownloadBytesPerSec != 0 {
		t.Fatalf("expected clean baseline reset after error recovery, got %+v", sRecover)
	}
}

var errForcedRead = errString("forced read error")

type errString string

func (e errString) Error() string { return string(e) }

func TestFormatSpeedWithOptions(t *testing.T) {
	// Default auto/auto matches existing helpers verbatim.
	for _, sample := range []float64{0, 512, 1024, 1500000, 125000000} {
		opts := FormatOptions{Scale: UnitScaleAuto, Decimals: AutoDecimals}
		if got, want := FormatSpeedWithOptions(sample, opts), FormatSpeed(sample); got != want {
			t.Errorf("bytes auto(%v) = %+v, want %+v", sample, got, want)
		}
		if got, want := FormatSpeedBitsWithOptions(sample, opts), FormatSpeedBits(sample); got != want {
			t.Errorf("bits auto(%v) = %+v, want %+v", sample, got, want)
		}
	}

	byteCases := []struct {
		name string
		bps  float64
		opts FormatOptions
		val  string
		unit string
	}{
		{"zero locked MB auto dec", 0, FormatOptions{Scale: UnitScaleMega, Decimals: AutoDecimals}, "0.00", "MB/s"},
		{"neg locked KB dec2", -10, FormatOptions{Scale: UnitScaleKilo, Decimals: 2}, "0.00", "KB/s"},
		{"NaN locked GB dec1", math.NaN(), FormatOptions{Scale: UnitScaleGiga, Decimals: 1}, "0.0", "GB/s"},
		{"Inf locked MB dec0", math.Inf(1), FormatOptions{Scale: UnitScaleMega, Decimals: 0}, "0", "MB/s"},
		{"small noise locked MB dec2", 500, FormatOptions{Scale: UnitScaleMega, Decimals: 2}, "0.00", "MB/s"},
		{"1.5 MB locked KB stays KB", 1.5 * 1024 * 1024, FormatOptions{Scale: UnitScaleKilo, Decimals: 0}, "1536", "KB/s"},
		{"1.5 MB locked KB dec1", 1.5 * 1024 * 1024, FormatOptions{Scale: UnitScaleKilo, Decimals: 1}, "1536.0", "KB/s"},
		{"12.34 MB locked MB dec2", 12.34 * 1024 * 1024, FormatOptions{Scale: UnitScaleMega, Decimals: 2}, "12.34", "MB/s"},
		{"12.34 MB locked MB dec1", 12.34 * 1024 * 1024, FormatOptions{Scale: UnitScaleMega, Decimals: 1}, "12.3", "MB/s"},
		{"560 MB locked MB auto dec", 560 * 1024 * 1024, FormatOptions{Scale: UnitScaleMega, Decimals: AutoDecimals}, "560", "MB/s"},
		{"auto scale dec0 promotes boundary", 1023.9, FormatOptions{Scale: UnitScaleAuto, Decimals: 0}, "1", "KB/s"},
		{"auto scale dec2 promotes boundary", 1023.996 * 1024, FormatOptions{Scale: UnitScaleAuto, Decimals: 2}, "1.00", "MB/s"},
		{"auto scale dec2 base", 500, FormatOptions{Scale: UnitScaleAuto, Decimals: 2}, "500.00", "B/s"},
	}
	for _, tc := range byteCases {
		got := FormatSpeedWithOptions(tc.bps, tc.opts)
		if got.Value != tc.val || got.Unit != tc.unit {
			t.Errorf("%s: got %q %q, want %q %q", tc.name, got.Value, got.Unit, tc.val, tc.unit)
		}
	}

	bitCases := []struct {
		name string
		bps  float64
		opts FormatOptions
		val  string
		unit string
	}{
		{"noise 0.004 Mbps dec2", 500, FormatOptions{Scale: UnitScaleMega, Decimals: 2}, "0.00", "Mbps"},
		{"560 Mbps locked Mbps dec0", 70_000_000, FormatOptions{Scale: UnitScaleMega, Decimals: 0}, "560", "Mbps"},
		{"560 Mbps locked Kbps dec0", 70_000_000, FormatOptions{Scale: UnitScaleKilo, Decimals: 0}, "560000", "Kbps"},
		{"1.25 Gbps locked Mbps dec1", 156_250_000, FormatOptions{Scale: UnitScaleMega, Decimals: 1}, "1250.0", "Mbps"},
		{"1.25 Gbps locked Gbps dec2", 156_250_000, FormatOptions{Scale: UnitScaleGiga, Decimals: 2}, "1.25", "Gbps"},
		{"zero locked Mbps dec2", 0, FormatOptions{Scale: UnitScaleMega, Decimals: 2}, "0.00", "Mbps"},
	}
	for _, tc := range bitCases {
		got := FormatSpeedBitsWithOptions(tc.bps, tc.opts)
		if got.Value != tc.val || got.Unit != tc.unit {
			t.Errorf("%s: got %q %q, want %q %q", tc.name, got.Value, got.Unit, tc.val, tc.unit)
		}
	}
}

func TestSortAdaptersOrder(t *testing.T) {
	adapters := []AdapterInfo{
		{GUID: "{4}", Alias: "ZeroTier", Connected: false, IsVirtualOrVPN: true},
		{GUID: "{3}", Alias: "Wi-Fi", Connected: false, IsVirtualOrVPN: false},
		{GUID: "{2}", Alias: "WireGuard", Connected: true, IsVirtualOrVPN: true},
		{GUID: "{1}", Alias: "USB Ethernet", Connected: true, IsVirtualOrVPN: false},
		{GUID: "{0}", Alias: "Ethernet", Connected: true, IsVirtualOrVPN: false},
	}
	sortAdapters(adapters)
	want := []string{"Ethernet", "USB Ethernet", "WireGuard", "Wi-Fi", "ZeroTier"}
	for i, name := range want {
		if adapters[i].DisplayName() != name {
			t.Fatalf("index %d: got %q, want %q (all=%+v)", i, adapters[i].DisplayName(), name, adapters)
		}
	}
}

func TestMonitorTargetAdapterSwitchingAndSelection(t *testing.T) {
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	var inA, inB, inVPN uint64
	const (
		guidA       = "{AAAA-1111}"
		guidVPN     = "{CCCC-3333}"
		guidOffline = "{DDDD-4444}"
	)
	m := &Monitor{
		lastByLUID: make(map[uint64]interfaceCounters),
		nowFn:      func() time.Time { return now },
		readTargetFn: func(target string) ([]interfaceCounters, error) {
			switch target {
			case "":
				return []interfaceCounters{
					{luid: 1, inOctets: inA},
					{luid: 2, inOctets: inB},
				}, nil
			case guidA:
				return []interfaceCounters{{luid: 1, inOctets: inA}}, nil
			case guidVPN:
				return []interfaceCounters{{luid: 3, inOctets: inVPN}}, nil
			default:
				return nil, nil
			}
		},
	}

	// Auto mode sums A and B.
	s, err := m.Sample()
	if err != nil || s.DownloadBytesPerSec != 0 || s.ActiveInterfaces != 2 {
		t.Fatalf("initial auto sample unexpected: %+v err=%v", s, err)
	}
	now = now.Add(time.Second)
	inA += 1000
	inB += 500
	inVPN += 3000
	s, err = m.Sample()
	if err != nil || s.DownloadBytesPerSec != 1500 {
		t.Fatalf("auto delta = %v, want 1500", s.DownloadBytesPerSec)
	}

	// Switching to guidA resets baseline so first sample is 0 (no spike).
	m.SetTargetAdapter(strings.ToLower(guidA))
	if m.TargetAdapter() != guidA {
		t.Fatalf("expected normalized target %q, got %q", guidA, m.TargetAdapter())
	}
	now = now.Add(time.Second)
	inA += 9999
	s, err = m.Sample()
	if err != nil || s.DownloadBytesPerSec != 0 || s.ActiveInterfaces != 1 {
		t.Fatalf("post-switch baseline sample unexpected: %+v err=%v", s, err)
	}
	now = now.Add(time.Second)
	inA += 2000
	inB += 5000
	s, err = m.Sample()
	if err != nil || s.DownloadBytesPerSec != 2000 {
		t.Fatalf("locked A delta = %v, want 2000", s.DownloadBytesPerSec)
	}

	// Locking to VPN tracks only VPN.
	m.SetTargetAdapter(guidVPN)
	_, _ = m.Sample()
	now = now.Add(time.Second)
	inA += 8000
	inVPN += 4000
	s, err = m.Sample()
	if err != nil || s.DownloadBytesPerSec != 4000 {
		t.Fatalf("locked VPN delta = %v, want 4000", s.DownloadBytesPerSec)
	}

	// Offline/missing adapter returns 0 cleanly without falling back.
	m.SetTargetAdapter(guidOffline)
	_, _ = m.Sample()
	now = now.Add(time.Second)
	inA += 9000
	s, err = m.Sample()
	if err != nil || s.DownloadBytesPerSec != 0 || s.ActiveInterfaces != 0 {
		t.Fatalf("offline adapter sample unexpected: %+v err=%v", s, err)
	}
}

func TestListAdaptersLiveSmoke(t *testing.T) {
	list, err := ListAdapters()
	if err != nil {
		t.Fatalf("ListAdapters failed: %v", err)
	}
	seenOffline := false
	for _, a := range list {
		if a.GUID == "" || a.GUID == "{00000000-0000-0000-0000-000000000000}" {
			t.Fatalf("adapter has invalid GUID: %+v", a)
		}
		if !a.Connected {
			seenOffline = true
		} else if seenOffline {
			t.Fatalf("expected connected adapters sorted before offline adapters: %+v", list)
		}
	}
	t.Logf("ListAdapters returned %d selectable adapters", len(list))
}

func TestMonitorSampleDiscardsStaleTargetChange(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	var m *Monitor
	m = &Monitor{
		targetGUID: "{OLD-1111}",
		lastByLUID: make(map[uint64]interfaceCounters),
		nowFn:      func() time.Time { return now },
		readTargetFn: func(target string) ([]interfaceCounters, error) {
			// Simulate concurrent target switch while reading counters for OLD.
			m.SetTargetAdapter("{NEW-2222}")
			return []interfaceCounters{{luid: 1, inOctets: 99999}}, nil
		},
	}
	s, err := m.Sample()
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if s.DownloadBytesPerSec != 0 || s.ActiveInterfaces != 0 || m.initialized || len(m.lastByLUID) != 0 {
		t.Fatalf("expected stale sample discarded without initializing baseline, got sample=%+v init=%v len=%d", s, m.initialized, len(m.lastByLUID))
	}
}
