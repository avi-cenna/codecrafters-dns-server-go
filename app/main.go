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

		requestMsg, err := DecodeDnsMessage(buf[:size])
		if err != nil {
			fmt.Println("Error parsing request:", err)
			continue
		}
		fmt.Printf("Received %d bytes from %s: %x\n", size, source, buf[:size])
		fmt.Printf("Received header with id=%d\n", requestMsg.Header.ID)

		if len(requestMsg.Questions) == 0 {
			fmt.Println("Received empty question list, skipping.")
			continue
		}
		response := buildResponse(requestMsg)

		_, err = udpConn.WriteToUDP(response, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}

func buildResponse(req DnsMessage) []byte {
	var answers []DnsAnswer
	questions := req.Questions
	for _, q := range questions {
		ans := DnsAnswer{
			Question: q,
			TTL:      60,
			RDLength: 4,
			RData:    []byte{0x08, 0x08, 0x08, 0x08},
		}
		answers = append(answers, ans)
	}
	respMsg := DnsMessage{
		Header: DnsHeader{
			ID:      req.Header.ID,
			QR:      true,
			Opcode:  req.Header.Opcode,
			RD:      req.Header.RD,
			QDCount: uint16(len(questions)),
			ANCount: uint16(len(answers)),
		},
		Questions: questions,
		Answers:   answers,
	}
	if req.Header.Opcode != 0 {
		respMsg.Header.RCode = 4
	}

	return EncodeDnsMessage(respMsg)
}
