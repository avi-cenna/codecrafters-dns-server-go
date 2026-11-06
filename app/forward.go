package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"time"
)

const maxRetries = 3

// forwardDnsMessage forwards the DNS message to an external server. It splits multiple
// questions into separate packets, and then merges responses together,
// per CodeCrafters requirements.
func forwardDnsMessage(msg DnsMessage, address string) (DnsMessage, error) {
	conn, err := net.Dial("udp", address)
	if err != nil {
		return DnsMessage{}, err
	}
	defer func() { _ = conn.Close() }()

	var responses []DnsMessage

	for _, m := range splitMessage(msg) {
		encodedRequest := encodeDnsMessage(m)
		resp1, err := forwardSplitPkt(conn, encodedRequest)
		if err != nil {
			return DnsMessage{}, err
		}
		responses = append(responses, resp1)
	}

	return mergeMessages(responses), nil
}

// forwardSplitPkt forward exactly one question to the external resolver
func forwardSplitPkt(conn net.Conn, pkt []byte) (DnsMessage, error) {
	for range maxRetries {
		_, err := conn.Write(pkt)
		if err != nil {
			return DnsMessage{}, err
		}
		err = conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		if err != nil {
			return DnsMessage{}, err
		}
		buf := make([]byte, 512)
		n, err := conn.Read(buf)
		if err == nil {
			return decodeDnsMessage(buf[:n])
		} else if errors.Is(err, os.ErrDeadlineExceeded) {
			continue
		} else {
			break
		}
	}

	return DnsMessage{}, fmt.Errorf("no reply after %d tries", maxRetries)
}

func splitMessage(msg DnsMessage) []DnsMessage {
	var result []DnsMessage
	for _, q := range msg.Questions {
		split := DnsMessage{
			Header:    msg.Header,
			Questions: []DnsQuestion{q},
		}
		result = append(result, split)
	}
	return result
}

func mergeMessages(messages []DnsMessage) DnsMessage {
	if len(messages) == 0 {
		return DnsMessage{}
	}
	var result DnsMessage
	result.Header = messages[0].Header
	for _, msg := range messages {
		if msg.Header.RCode != 0 {
			result.Header.RCode = msg.Header.RCode
		}
		result.Questions = append(result.Questions, msg.Questions...)
		result.Answers = append(result.Answers, msg.Answers...)
	}
	return result
}
