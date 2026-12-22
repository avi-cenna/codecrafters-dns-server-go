package main

import (
	"flag"
	"fmt"
	"log"
	"net"
)

func main() {

	resolver := flag.String("resolver", "", "upstream DNS server, ip:port")
	flag.Parse()

	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		log.Fatalln("Failed to resolve UDP address:", err)
	}

	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatalln("Failed to bind to address:", err)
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

		requestMsg, err := decodeDNSMessage(buf[:size])
		fmt.Printf("Received %d bytes from %s: %x\n", size, source, buf[:size])
		if err != nil {
			fmt.Println("Error parsing request:", err)
			continue
		}

		if len(requestMsg.Questions) == 0 {
			fmt.Println("Received empty question list, skipping.")
			continue
		}
		var respMsg DNSMessage
		if *resolver == "" {
			respMsg = buildPlaceholderResponse(requestMsg)
		} else {
			respMsg, err = forwardDNSMessage(requestMsg, *resolver)
			if err != nil {
				fmt.Println("Error forwarding request:", err)
				continue
			}
		}

		_, err = udpConn.WriteToUDP(encodeDNSMessage(respMsg), source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}

func buildPlaceholderResponse(req DNSMessage) DNSMessage {
	var answers []DNSAnswer
	questions := req.Questions
	for _, q := range questions {
		ans := DNSAnswer{
			Question: q,
			TTL:      60,
			RData:    []byte{0x08, 0x08, 0x08, 0x08},
		}
		answers = append(answers, ans)
	}
	respMsg := DNSMessage{
		Header: DNSHeader{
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

	return respMsg
}
