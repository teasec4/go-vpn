package utils

import (
	"encoding/binary"
	"log"
	"net"
	"os/exec"
	"vpn/interfaces"

	"github.com/songgao/water"
)

// ParseIPv4 parses raw IPv4 header bytes into an IPv4 structure.
// Expects at least 20 bytes representing a valid IPv4 header.
// Extracts fields using bit masking and big-endian integer decoding.
func ParseIPv4(packet []byte) interfaces.IPv4 {
	pkt := interfaces.IPv4{
		// Byte 0: Version (top 4 bits) and IHL (bottom 4 bits)
		Version: (packet[0] & 0xF0) >> 4,
		IHL:     (packet[0] & 0x0F),

		// Byte 1: DSCP (top 6 bits) and ECN (bottom 2 bits)
		DSCP: (packet[1] & 0b11111100) >> 2,
		ECN:  (packet[1] & 0x03),

		// Bytes 2-3: Total packet length (big-endian)
		TotalLength: binary.BigEndian.Uint16(packet[2:4]),

		// Bytes 4-5: Identification field (big-endian)
		Identification: binary.BigEndian.Uint16(packet[4:6]),

		// Bytes 6-7: Flags (top 3 bits) and Fragment Offset (bottom 13 bits)
		Flags:          (packet[6] & 0b11100000) >> 5,
		FragmentOffset: binary.BigEndian.Uint16(packet[6:8]) & 0x1FFF,

		// Byte 8: Time To Live
		TimeToLive: packet[8],

		// Byte 9: Protocol (TCP=6, UDP=17, ICMP=1, etc.)
		Protocol: packet[9],

		// Bytes 10-11: Header checksum (big-endian)
		HeaderChecksum: binary.BigEndian.Uint16(packet[10:12]),

		// Bytes 12-15: Source IP address
		SrcAddr: net.IP(packet[12:16]),

		// Bytes 16-19: Destination IP address
		DestAddr: net.IP(packet[16:20]),
	}
	return pkt
}

// CreateTUN creates and configures a TUN (layer 3) virtual network interface.
// Parameters:
//   - ipAddr: The IP address to assign to the TUN interface (e.g., "192.168.1.1")
//   - peer: The peer IP address (other end of the tunnel)
//   - tunName: The desired interface name (e.g., "utun0", "tun0")
//
// Returns a water.Interface for reading/writing IP packets.
// Requires root/sudo privileges to create the interface.
func CreateTUN(ipAddr string, peer string, tunName string) *water.Interface {
	// Configure TUN interface parameters
	cfg := water.Config{
		DeviceType: water.TUN, // Use TUN mode (Layer 3) not TAP (Layer 2)
		PlatformSpecificParams: water.PlatformSpecificParams{
			Name: tunName,
		},
	}

	// Create the virtual interface
	iface, err := water.New(cfg)
	if err != nil {
		log.Fatal("Failed to create TUN:", err)
	}

	log.Println("Allocated TUN interface:", iface.Name())

	// Configure the interface with IP address and bring it up
	// Uses ifconfig command (macOS/Linux)
	cmds := [][]string{
		{"ifconfig", iface.Name(), ipAddr, peer, "up"},
	}

	// Execute configuration commands
	for _, cmd := range cmds {
		out, err := exec.Command(cmd[0], cmd[1:]...).CombinedOutput()
		if err != nil {
			log.Fatalf("Failed to run %v: %v, output: %s", cmd, err, string(out))
		}
	}

	log.Printf("TUN %s configured with %s <-> %s", iface.Name(), ipAddr, peer)
	return iface
}
