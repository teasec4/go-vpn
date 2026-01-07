package main

import (
	"log"
	"net"
	"sync/atomic"
	"vpn/utils"

	"github.com/songgao/water"
)

func main() {
	// Create TUN interface for the server side of the VPN tunnel
	// IP: 10.0.6.1, Peer: 10.0.6.2
	tun := utils.CreateTUN("10.0.6.1", "10.0.6.2", "utun6")
	log.Println("Interface Name:", tun.Name())

	// Start the UDP socket server in a separate goroutine
	go socketServer(tun)

	// Keep the main goroutine alive indefinitely
	select {}
}

// socketServer sets up a UDP socket listening on port 8080 and establishes
// bidirectional forwarding between UDP and TUN interface.
func socketServer(incomingTun *water.Interface) {
	// Resolve UDP address and create listening socket
	addr, err := net.ResolveUDPAddr("udp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	log.Println("Listening on: ", addr)

	// Store the remote client address atomically (will be set by first incoming packet)
	var remoteAddress atomic.Value

	// Start two goroutines for bidirectional forwarding
	go readFromUdpToTun(conn, incomingTun, &remoteAddress)
	go readFromTunToUdp(incomingTun, conn, &remoteAddress)

	// Keep the goroutine alive indefinitely
	select {}
}

// readFromUdpToTun reads packets from the UDP socket and writes them to the TUN interface.
// This handles incoming traffic from the VPN client.
func readFromUdpToTun(conn *net.UDPConn, tun *water.Interface, remoteAddr *atomic.Value) {
	buf := make([]byte, 65535) // Buffer for maximum IPv4 packet size

	for {
		// Read packet from UDP socket
		n, clientAddress, err := conn.ReadFromUDP(buf)
		if err != nil {
			log.Println("read error:", err)
			continue
		}

		// Parse the IPv4 header for logging
		packet := utils.ParseIPv4(buf[:n])
		log.Printf("Read from UDP: %+v", packet)

		// Store the client address for sending responses
		remoteAddr.Store(clientAddress)

		// Write the packet to the TUN interface
		if _, err := tun.Write(buf[:n]); err != nil {
			log.Println("error writing to TUN:", err)
		}
		log.Printf("Wrote to %s: %+v", tun.Name(), packet)
	}
}

// readFromTunToUdp reads packets from the TUN interface and writes them back to the UDP socket.
// This handles outgoing traffic from the TUN interface back to the VPN client.
func readFromTunToUdp(tun *water.Interface, conn *net.UDPConn, remoteAddr *atomic.Value) {
	buf := make([]byte, 65535) // Buffer for maximum IPv4 packet size

	for {
		// Read packet from TUN interface
		n, err := tun.Read(buf)
		if err != nil {
			log.Printf("Error reading from %s: %v\n", tun.Name(), err)
			continue
		}

		// Parse the IPv4 header for logging
		packet := utils.ParseIPv4(buf[:n])
		log.Printf("Read from %s: %+v", tun.Name(), packet)

		// Send packet back to the client via UDP
		if clientAddress, ok := remoteAddr.Load().(*net.UDPAddr); ok && clientAddress != nil {
			if _, err := conn.WriteToUDP(buf[:n], clientAddress); err != nil {
				log.Printf("Error writing to %s: %v", clientAddress, err)
				continue
			}
			log.Printf("Wrote back to %s via UDP.", clientAddress)
		}
	}
}
