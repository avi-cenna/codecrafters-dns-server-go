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

		question := DnsQuestion{
			Name:  []string{"codecrafters", "io"},
			Type:  1,
			Class: 1,
		}
		msg := DnsMessage{
			Header: DnsHeader{
				ID:      1234,
				QR:      true,
				QDCount: 1,
				ANCount: 1,
			},
			Questions: []DnsQuestion{question},
			Answers: []DnsAnswer{{
				Question: question,
				TTL:      60,
				RDLength: 4,
				RData:    []byte{0x08, 0x08, 0x08, 0x08},
			}},
		}
		response := encodeDnsMessage(msg)

		_, err = udpConn.WriteToUDP(response, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
