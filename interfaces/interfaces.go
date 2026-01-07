package interfaces

import "net"

// IPv4 represents an IPv4 packet header (20 bytes minimum).
// Fields correspond directly to the IPv4 header format as per RFC 791.
type IPv4 struct {
	Version        uint8  // IP version (4 for IPv4)
	IHL            uint8  // Internet Header Length in 32-bit words
	DSCP           uint8  // Differentiated Services Code Point (QoS)
	ECN            uint8  // Explicit Congestion Notification
	TotalLength    uint16 // Total packet length including header and data
	Identification uint16 // Unique identifier for packet fragments
	Flags          uint8  // Control flags (DF, MF, Reserved)
	FragmentOffset uint16 // Offset of fragment in original packet
	TimeToLive     uint8  // TTL - decremented by each router
	Protocol       uint8  // Protocol number (6=TCP, 17=UDP, etc.)
	HeaderChecksum uint16 // Checksum of header only
	SrcAddr        net.IP // Source IP address (4 bytes for IPv4)
	DestAddr       net.IP // Destination IP address (4 bytes for IPv4)
}

// UDP represents a UDP packet header (8 bytes).
// Fields correspond to the UDP header format as per RFC 768.
type UDP struct {
	SrcPort  uint16 // Source port number
	DestPort uint16 // Destination port number
	Length   uint16 // UDP header + data length
	Checksum uint16 // Optional checksum (0 if not used)
}

const (
	IPv4HeaderLength = 20 // Minimum IPv4 header size in bytes
)
