package main

import (
	"encoding/binary"
	"fmt"
)

const (
	u16Width = 2
	u32Width = 4
)

type DnsMessage struct {
	Header    DnsHeader
	Questions []DnsQuestion
	Answers   []DnsAnswer
}

// DnsHeader represents the header of a DNS packet. It contains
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
	TTL      uint32
	// e38: the encoder ignores RDLength (it uses len(RData)). Remove the field
	// and anything that still sets it (main.go).
	RDLength uint16
	RData    []byte
}

// e38: this comment only mentions shifts and widths; cover bit flags and masks.
// e38: the *Width consts below are masks, not widths. Rename them to opcodeMask,
// zMask and rCodeMask, along with their uses.
// Define shifts and widths for header fields which are smaller than one byte
const (
	qrBit       uint8 = 1 << 7
	aaBit       uint8 = 1 << 2
	tcBit       uint8 = 1 << 1
	rdBit       uint8 = 1 << 0
	raBit       uint8 = 1 << 7
	opcodeShift       = 3
	opcodeWidth       = 0b1111
	zShift            = 4
	zWidth            = 0b111
	rCodeShift        = 0
	rCodeWidth        = 0b1111
)

// --------
// Encoding
// --------

// encodeDnsMessage encodes a DNS message into a byte slice.
func encodeDnsMessage(m DnsMessage) []byte {
	var buf []byte
	buf = encodeDnsHeader(buf, m.Header, len(m.Questions), len(m.Answers))
	for _, q := range m.Questions {
		buf = encodeDnsQuestion(buf, q)
	}
	for _, ans := range m.Answers {
		buf = encodeDnsAnswer(ans, buf)
	}
	return buf
}

func encodeDnsHeader(buf []byte, h DnsHeader, qdCnt, anCnt int) []byte {
	buf = binary.BigEndian.AppendUint16(buf, h.ID)

	var b byte
	if h.QR {
		b |= qrBit
	}
	b |= (h.Opcode & opcodeWidth) << opcodeShift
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
	b |= (h.Z & zWidth) << zShift
	b |= (h.RCode & rCodeWidth) << rCodeShift
	buf = append(buf, b)

	buf = binary.BigEndian.AppendUint16(buf, uint16(qdCnt))
	buf = binary.BigEndian.AppendUint16(buf, uint16(anCnt))
	buf = binary.BigEndian.AppendUint16(buf, h.NSCount)
	buf = binary.BigEndian.AppendUint16(buf, h.ARCount)

	return buf
}

func encodeDnsQuestion(buf []byte, q DnsQuestion) []byte {
	for _, label := range q.Name {
		buf = append(buf, uint8(len(label)))
		buf = append(buf, []byte(label)...)
	}
	buf = append(buf, 0x00)
	buf = binary.BigEndian.AppendUint16(buf, q.Type)
	buf = binary.BigEndian.AppendUint16(buf, q.Class)
	return buf
}

func encodeDnsAnswer(ans DnsAnswer, buf []byte) []byte {
	buf = encodeDnsQuestion(buf, ans.Question)
	buf = binary.BigEndian.AppendUint32(buf, ans.TTL)
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(ans.RData)))
	buf = append(buf, ans.RData...)
	return buf
}

// --------
// Decoding
// --------

// decodeDnsMessage decodes a byte slice into a DnsMessage.
func decodeDnsMessage(buf []byte) (DnsMessage, error) {
	reader := dnsReader{msg: buf}
	msg := DnsMessage{}
	msg.Header = reader.header()

	for range msg.Header.QDCount {
		if reader.bad {
			break
		}
		msg.Questions = append(msg.Questions, reader.question())
	}

	for range msg.Header.ANCount {
		if reader.bad {
			break
		}
		msg.Answers = append(msg.Answers, reader.answer())
	}

	if reader.bad {
		return DnsMessage{}, fmt.Errorf("malformed DNS message, len=%d", len(reader.msg))
	}

	return msg, nil
}

type dnsReader struct {
	msg []byte
	pos int
	bad bool
}

func (r *dnsReader) header() DnsHeader {
	hdr := DnsHeader{}

	hdr.ID = r.eatUint16()

	b := r.eatByte()
	hdr.QR = b&qrBit != 0
	hdr.Opcode = (b >> opcodeShift) & opcodeWidth
	hdr.AA = b&aaBit != 0
	hdr.TC = b&tcBit != 0
	hdr.RD = b&rdBit != 0

	b = r.eatByte()
	hdr.RA = b&raBit != 0
	hdr.Z = (b >> zShift) & zWidth
	hdr.RCode = (b >> rCodeShift) & rCodeWidth

	hdr.QDCount = r.eatUint16()
	hdr.ANCount = r.eatUint16()
	hdr.NSCount = r.eatUint16()
	hdr.ARCount = r.eatUint16()

	return hdr
}

func (r *dnsReader) question() DnsQuestion {
	return DnsQuestion{
		Name:  r.name(),
		Type:  r.eatUint16(),
		Class: r.eatUint16(),
	}
}

func (r *dnsReader) answer() DnsAnswer {
	question := DnsQuestion{
		Name:  r.name(),
		Type:  r.eatUint16(),
		Class: r.eatUint16(),
	}
	ttl := r.eatUint32()
	rdLen := r.eatUint16()
	var rData []byte
	if r.bytesRemaining() < int(rdLen) {
		r.bad = true
	} else {
		rData = r.msg[r.pos : r.pos+int(rdLen)]
	}
	return DnsAnswer{
		Question: question,
		TTL:      ttl,
		RDLength: rdLen,
		RData:    rData,
	}
}

// TODO: (me) move this
const (
	maxPointerHops int    = 64
	ptrHighMask    uint8  = 0xC0
	ptrLowMask     uint16 = 0x3FFF
)

func (r *dnsReader) name() []string {
	var name []string
	resume := -1
	hops := 0

	for !r.bad {
		b := r.peekByte()
		if b == 0 {
			break
		}
		// e38: optional: top bits 01 and 10 are reserved, but they pass as long
		// labels here. Consider setting r.bad for them.
		if b < ptrHighMask { // label
			name = append(name, r.label())
			continue
		}

		// pointer
		ptr := r.eatUint16() & ptrLowMask
		if resume < 0 {
			resume = r.pos
		}
		hops++
		if hops > maxPointerHops {
			r.bad = true
			break
		}
		r.pos = int(ptr)
	}

	if resume > 0 {
		r.pos = resume
	} else {
		r.eatByte() // consume the null terminator
	}

	return name
}

func (r *dnsReader) label() string {
	n := int(r.eatByte())
	if r.bytesRemaining() < n {
		r.bad = true
		return ""
	}
	label := string(r.msg[r.pos : r.pos+n])
	r.pos += n
	return label
}

func (r *dnsReader) bytesRemaining() int {
	return len(r.msg) - r.pos
}

func (r *dnsReader) peekByte() byte {
	if r.bytesRemaining() < 1 {
		r.bad = true
		return 0x00
	}
	return r.msg[r.pos]
}

func (r *dnsReader) eatByte() byte {
	if r.bytesRemaining() < 1 {
		r.bad = true
		return 0
	}
	value := r.msg[r.pos]
	r.pos++
	return value
}

func (r *dnsReader) eatUint16() uint16 {
	if r.bytesRemaining() < u16Width {
		r.bad = true
		return 0
	}
	value := binary.BigEndian.Uint16(r.msg[r.pos:])
	r.pos += u16Width
	return value
}

func (r *dnsReader) eatUint32() uint32 {
	if r.bytesRemaining() < u32Width {
		r.bad = true
		return 0
	}
	value := binary.BigEndian.Uint32(r.msg[r.pos:])
	r.pos += u32Width
	return value
}
