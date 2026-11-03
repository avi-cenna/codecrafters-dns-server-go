package main

import (
	"fmt"
	"log"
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
	defer func() {
		err := udpConn.Close()
		if err != nil {
			log.Fatalln("Failed to close UDP connection:", err)
		}
	}()

	buf := make([]byte, 512)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		requestMsg, err := decodeDnsQuery(buf[:size])
		if err != nil {
			fmt.Println("Error parsing request:", err)
			break
		}
		fmt.Printf("Received %d bytes from %s: %x\n", size, source, buf[:size])
		fmt.Printf("Received header with id=%d\n", requestMsg.Header.ID)

		// todo(me) clean this up
		question := requestMsg.Questions[0]
		respMsg := DnsMessage{
			Header: DnsHeader{
				ID:      requestMsg.Header.ID,
				QR:      true,
				Opcode:  requestMsg.Header.Opcode,
				RD:      requestMsg.Header.RD,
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
		if requestMsg.Header.Opcode != 0 {
			respMsg.Header.RCode = 4
		}
		response := encodeDnsMessage(respMsg)

		_, err = udpConn.WriteToUDP(response, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
