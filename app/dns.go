package main

import (
	"encoding/binary"
	"fmt"
)

type DnsMessage struct {
	Header    DnsHeader
	Questions []DnsQuestion
	Answers   []DnsAnswer
}

// DnsHeader represent the header of a DNS packet. It contains
// 12 bytes and has the following structure per RFC 1035:
//
//	                                1  1  1  1  1  1
//	  0  1  2  3  4  5  6  7  8  9  0  1  2  3  4  5
//	+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
//	|                      ID                       |
//	+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
//	|QR|   Opcode  |AA|TC|RD|RA|   Z    |   RCODE   |
//	+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
//	|                    QDCOUNT                    |
//	+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
//	|                    ANCOUNT                    |
//	+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
//	|                    NSCOUNT                    |
//	+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
//	|                    ARCOUNT                    |
//	+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
type DnsHeader struct {
	ID      uint16
	QR      bool
	Opcode  uint8
	AA      bool
	TC      bool
	RD      bool
	RA      bool
	Z       uint8
	RCode   uint8
	QDCount uint16
	ANCount uint16
	NSCount uint16
	ARCount uint16
}

type DnsQuestion struct {
	Name  []string
	Type  uint16
	Class uint16
}

type DnsAnswer struct {
	Question DnsQuestion
	//Name     []string
	//Type     uint16
	//Class    uint16
	TTL      uint32
	RDLength uint16
	RData    []byte
}

// Define shifts and widths for header fields which are smaller than one byte
const (
	QRShift     = 7
	OpcodeShift = 3
	OpcodeWidth = 0b1111
	AAShift     = 2
	TCShift     = 1
	RDShift     = 0
	RAShift     = 7
	ZShift      = 4
	ZWidth      = 0b111
	RCodeShift  = 0
	RCodeWidth  = 0b1111
)

func encodeDnsMessage(m DnsMessage) []byte {
	var buf []byte
	buf = encodeDnsHeader(m.Header, buf)
	for _, q := range m.Questions {
		buf = encodeDnsQuestion(q, buf)
	}
	for _, ans := range m.Answers {
		buf = encodeDnsAnswer(ans, buf)
	}
	return buf
}

const (
	qrBit uint8 = 1 << 7
	aaBit uint8 = 1 << 2
	tcBit uint8 = 1 << 1
	rdBit uint8 = 1 << 0
	raBit uint8 = 1 << 7
)

func encodeDnsHeader(h DnsHeader, buf []byte) []byte {
	buf = binary.BigEndian.AppendUint16(buf, h.ID)

	var b byte
	if h.QR {
		b |= qrBit
	}
	b |= (h.Opcode & OpcodeWidth) << OpcodeShift
	if h.AA {
		b |= aaBit
	}
	if h.TC {
		b |= tcBit
	}
	if h.RD {
		b |= rdBit
	}
	buf = append(buf, b)

	b = 0
	if h.RA {
		b |= raBit
	}
	b |= (h.Z & ZWidth) << ZShift
	b |= (h.RCode & RCodeWidth) << RCodeShift
	buf = append(buf, b)

	buf = binary.BigEndian.AppendUint16(buf, h.QDCount)
	buf = binary.BigEndian.AppendUint16(buf, h.ANCount)
	buf = binary.BigEndian.AppendUint16(buf, h.NSCount)
	buf = binary.BigEndian.AppendUint16(buf, h.ARCount)

	return buf
}

func encodeDnsQuestion(q DnsQuestion, buf []byte) []byte {
	for _, label := range q.Name {
		buf = append(buf, uint8(len(label)))
		buf = append(buf, []byte(label)...)
	}
	if len(q.Name) > 0 {
		buf = append(buf, 0x00)
	}
	buf = binary.BigEndian.AppendUint16(buf, q.Type)
	buf = binary.BigEndian.AppendUint16(buf, q.Class)
	return buf
}

func encodeDnsAnswer(ans DnsAnswer, buf []byte) []byte {
	buf = encodeDnsQuestion(ans.Question, buf)
	buf = binary.BigEndian.AppendUint32(buf, ans.TTL)
	buf = binary.BigEndian.AppendUint16(buf, ans.RDLength)
	buf = append(buf, ans.RData...)
	return buf
}

// TODO: n1 clean this up
const headerLen = 12

func decodeDnsQuery(buf []byte) (DnsMessage, error) {
	cur := 0
	msg := DnsMessage{}
	hdr, err := decodeDnsHeader(buf)
	if err != nil {
		return DnsMessage{}, err
	}
	msg.Header = hdr
	cur += headerLen

	// todo(me) this need to loop, and decodeDnsQ needs to return bytes read
	q, err := decodeDnsQuestion(buf[cur:])
	if err != nil {
		return DnsMessage{}, err
	}
	msg.Questions = []DnsQuestion{q}

	return msg, nil
}

func decodeDnsHeader(buf []byte) (DnsHeader, error) {
	if len(buf) < 12 {
		return DnsHeader{}, fmt.Errorf("expected header to contain at least 12 bytes")
	}
	hdr := DnsHeader{}

	hdr.ID = binary.BigEndian.Uint16(buf)

	var b byte
	b = buf[2]
	hdr.QR = b&qrBit != 0
	hdr.Opcode = (b >> OpcodeShift) & OpcodeWidth
	hdr.AA = b&aaBit != 0
	hdr.TC = b&tcBit != 0
	hdr.RD = b&rdBit != 0

	b = buf[3]
	hdr.RA = b&raBit != 0
	hdr.Z = (b >> ZShift) & ZWidth
	hdr.RCode = (b >> RCodeShift) & RCodeWidth

	buf = buf[4:]
	hdr.QDCount = binary.BigEndian.Uint16(buf)
	buf = buf[2:]
	hdr.ANCount = binary.BigEndian.Uint16(buf)
	buf = buf[2:]
	hdr.NSCount = binary.BigEndian.Uint16(buf)
	buf = buf[2:]
	hdr.ARCount = binary.BigEndian.Uint16(buf)

	return hdr, nil
}

func decodeDnsQuestion(buf []byte) (DnsQuestion, error) {
	cur := 0
	q := DnsQuestion{}

	for {
		if cur >= len(buf) {
			return DnsQuestion{}, fmt.Errorf("malformed DNS question: unterminated name")
		}
		if buf[cur] == 0x00 {
			cur++
			break
		}
		n := int(buf[cur])
		cur++
		if cur+n > len(buf) {
			return DnsQuestion{}, fmt.Errorf("malformed DNS question: label overruns buffer")
		}
		label := string(buf[cur : cur+n])
		q.Name = append(q.Name, label)
		cur += n
	}

	if len(buf[cur:]) < 4 {
		return DnsQuestion{}, fmt.Errorf("malformed DNS question: missing Type/Class")
	}
	q.Type = binary.BigEndian.Uint16(buf[cur:])
	cur += 2
	q.Class = binary.BigEndian.Uint16(buf[cur:])

	return q, nil
}
