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
	fmt.Printf("args=%q -> resolver=%q, leftover=%q\n", "", *resolver, flag.Args())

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

	// TODO: n2 is it safe to reuse this buf?
	// e38: yes. Each request is fully handled and its reply sent before the
	// next ReadFromUDP overwrites buf. It would break if a request outlived
	// the iteration, e.g. go handle(requestMsg): RData aliases buf.
	buf := make([]byte, 512)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		requestMsg, err := decodeDnsMessage(buf[:size])
		if err != nil {
			fmt.Println("Error parsing request:", err)
			continue
		}
		fmt.Printf("Received %d bytes from %s: %x\n", size, source, buf[:size])

		if len(requestMsg.Questions) == 0 {
			fmt.Println("Received empty question list, skipping.")
			continue
		}
		var respMsg DnsMessage
		if *resolver == "" {
			respMsg = buildDummyResponse(requestMsg)
		} else {
			respMsg, err = forwardDnsMessage(requestMsg, *resolver)
			if err != nil {
				fmt.Println("Error forwarding request:", err)
				continue
			}
		}

		_, err = udpConn.WriteToUDP(encodeDnsMessage(respMsg), source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}

func buildDummyResponse(req DnsMessage) DnsMessage {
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

	return respMsg
}
