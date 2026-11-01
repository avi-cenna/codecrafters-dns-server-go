package main

import (
	"fmt"
	"net"
)

func main() {

	// Note: this is just temporary logic so i can inspect what's going on
	//experiment()
	//return

	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		fmt.Println("Failed to resolve UDP address:", err)
		return
	}

	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		fmt.Println("Failed to bind to address:", err)
		return
	}
	defer udpConn.Close()

	buf := make([]byte, 512)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		//receivedData := string(buf[:size])
		fmt.Printf("Received %d bytes from %s: %x\n", size, source, buf[:size])

		// Create an empty response
		var response []byte
		header := DnsHeader{ID: 1234, QR: true}
		response = encodeDnsHeader(header)

		_, err = udpConn.WriteToUDP(response, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
