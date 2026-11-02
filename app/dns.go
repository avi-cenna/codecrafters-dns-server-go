package main

import (
	"encoding/binary"
	"fmt"
)

func foo() int {
	return 2
}

type DnsMessage struct {
	Header    DnsHeader
	Questions []DnsQuestion
	Answers   []DnsAnswer
}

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

// e38: test gap: nothing pins the flag bit positions. The tester (this stage)
// and your black-box cases only ever set QR, so a wrong shift on Opcode, RD or
// RCode passes today. experiment() is halfway to a unit test: set each field
// to a distinctive value and assert the bytes you derive by hand from the
// RFC 1035 4.1.1 diagram, not from this function's output.
func experiment() {
	h := DnsHeader{
		ID: 65, QR: false, Opcode: 3, AA: true, TC: false, RD: true,
		RCode: 4,
	}
	pkt := encodeDnsHeader(h, nil)
	fmt.Printf("%08b", pkt)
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

func encodeDnsHeader(h DnsHeader, buf []byte) []byte {
	buf = binary.BigEndian.AppendUint16(buf, h.ID)

	var b byte
	b |= boolToUint8(h.QR) << QRShift
	b |= (h.Opcode & OpcodeWidth) << OpcodeShift
	b |= boolToUint8(h.AA) << 2
	b |= boolToUint8(h.TC) << 1
	b |= boolToUint8(h.RD) << 0
	buf = append(buf, b)

	b = 0
	b |= boolToUint8(h.RA) << 7
	b |= (h.Z & 0b111) << 4
	b |= (h.RCode & 0b1111) << 0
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

func boolToUint8(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}
