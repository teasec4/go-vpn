package interfaces

import "net"

type IPv4 struct { 
	Version        uint8 // IPv4/6
	IHL            uint8 // Internet Header Length 
	DSCP           uint8 // QoS (priority)
	ECN            uint8
	TotalLength    uint16 // IP header + data
	Identification uint16
	Flags          uint8 // 0 DM MF
	FragmentOffset uint16 // 8 bt only if MF
	TimeToLive     uint8 // how many "hop"
	Protocol       uint8 // ICMP TCP UDP
	HeaderChecksum uint16 // without payload
	SrcAddr        net.IP
	DestAddr       net.IP
}

type UDP struct {
	SrcPort  uint16
	DestPort uint16
	Length   uint16
	Checksum uint16
}

const (
	IPv4HeaderLength = 20
)
