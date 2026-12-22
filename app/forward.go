package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"time"
)

const maxRetries = 3

// forwardDNSMessage forwards the DNS message to an external server. It splits multiple
// questions into separate packets, and then merges responses together,
// per CodeCrafters requirements.
func forwardDNSMessage(msg DNSMessage, address string) (DNSMessage, error) {
	var responses []DNSMessage

	for _, m := range splitMessage(msg) {
		datagram := encodeDNSMessage(m)
		resp1, err := forwardSplitPkt(datagram, address)
		if err != nil {
			return DNSMessage{}, err
		}
		responses = append(responses, resp1)
	}

	return mergeMessages(responses), nil
}

// forwardSplitPkt forwards exactly one question to the external resolver
func forwardSplitPkt(pkt []byte, address string) (DNSMessage, error) {
	conn, err := net.Dial("udp", address)
	if err != nil {
		return DNSMessage{}, err
	}
	defer func() { _ = conn.Close() }()

	for range maxRetries {
		_, err := conn.Write(pkt)
		if err != nil {
			return DNSMessage{}, err
		}
		err = conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		if err != nil {
			return DNSMessage{}, err
		}
		buf := make([]byte, 512)
		n, err := conn.Read(buf)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			continue
		}
		if err != nil {
			return DNSMessage{}, err
		}
		return decodeDNSMessage(buf[:n])
	}

	return DNSMessage{}, fmt.Errorf("no reply after %d tries", maxRetries)
}

func splitMessage(msg DNSMessage) []DNSMessage {
	var result []DNSMessage
	for _, q := range msg.Questions {
		split := DNSMessage{
			Header:    msg.Header,
			Questions: []DNSQuestion{q},
		}
		result = append(result, split)
	}
	return result
}

func mergeMessages(messages []DNSMessage) DNSMessage {
	if len(messages) == 0 {
		return DNSMessage{}
	}
	var result DNSMessage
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
