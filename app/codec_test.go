package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_encodeDNSMessage(t *testing.T) {
	tests := []struct {
		name string
		msg  DNSMessage
		want []byte
	}{
		{
			"one question, one answer",
			DNSMessage{
				Header: DNSHeader{
					ID:      1234,
					QR:      false,
					Opcode:  3,
					RD:      true,
					Z:       2,
					RCode:   3,
					QDCount: 1,
					ANCount: 1,
				},
				Questions: []DNSQuestion{{
					Name:  []string{"foo", "io"},
					Type:  1,
					Class: 1,
				}},
				Answers: []DNSAnswer{{
					Question: DNSQuestion{
						Name:  []string{"foo", "io"},
						Type:  1,
						Class: 1,
					},
					TTL:   60,
					RData: []byte{8, 8, 8, 8},
				}},
			},
			[]byte{
				0x04, 0xD2, // ID
				0b0_0011_0_0_1,         // QR, Opcode, AA, TC, RD
				0b0_010_0011,           // RA, Z, RCode
				0, 1, 0, 1, 0, 0, 0, 0, // QDCount, ANCount, NSCount, ARCount
				// Question
				0x03, 'f', 'o', 'o', // Label
				0x02, 'i', 'o', // Label
				0x00,       // Null term
				0, 1, 0, 1, // Type, Class
				// Answer
				0x03, 'f', 'o', 'o', // Label
				0x02, 'i', 'o', // Label
				0x00,       // Null term
				0, 1, 0, 1, // Type, Class
				0, 0, 0, 60, // TTL
				0, 4, // RDLength
				8, 8, 8, 8, // RData
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := encodeDNSMessage(tt.msg)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_decodeDNSQuery(t *testing.T) {
	tests := []struct {
		name    string
		buf     []byte
		want    DNSMessage
		wantErr bool
	}{
		{
			"DNS Query message with pointer",
			[]byte{
				0x04, 0xD2, // ID
				0b0_0001_0_0_0,         // QR, Opcode, AA, TC, RD
				0b0_000_0000,           // RA, Z, RCode
				0, 2, 0, 0, 0, 0, 0, 0, // QDCount, ANCount, NSCount, ARCount
				0x03, 'f', 'o', 'o', // Label
				0x02, 'i', 'o', // Label
				0x00,       // Null term
				0, 1, 0, 1, // Type, Class
				0x03, 'b', 'a', 'r', // Label
				0b11 << 6, 16, // Pointer
				0, 1, 0, 1, // Type, Class
			},
			DNSMessage{
				Header: DNSHeader{
					ID:      1234,
					QR:      false,
					Opcode:  1,
					QDCount: 2,
				},
				Questions: []DNSQuestion{
					{
						Name:  []string{"foo", "io"},
						Type:  1,
						Class: 1,
					},
					{
						Name:  []string{"bar", "io"},
						Type:  1,
						Class: 1,
					},
				},
			},
			false,
		},
		{
			"pointer to a name that ends in a pointer",
			[]byte{
				0x04, 0xD2, 0, 0, // ID, flags
				0, 3, 0, 0, 0, 0, 0, 0, // QDCount, ANCount, NSCount, ARCount
				// offset 12
				3, 'c', 'o', 'm', 0,
				0, 1, 0, 1, // Type, Class
				// offset 21
				3, 'f', 'o', 'o', 0xC0, 12,
				0, 1, 0, 1, // Type, Class
				// offset 31. Type 5 shows the reader resumes after this pointer,
				// not after the one it was led to.
				3, 'b', 'a', 'r', 0xC0, 21,
				0, 5, 0, 1, // Type, Class
			},
			DNSMessage{
				Header: DNSHeader{ID: 1234, QDCount: 3},
				Questions: []DNSQuestion{
					{Name: []string{"com"}, Type: 1, Class: 1},
					{Name: []string{"foo", "com"}, Type: 1, Class: 1},
					{Name: []string{"bar", "foo", "com"}, Type: 5, Class: 1},
				},
			},
			false,
		},
		{
			"response with two answers",
			[]byte{
				0x04, 0xD2, // ID
				0b1_0000_0_0_1,         // QR, Opcode, AA, TC, RD
				0b1_000_0000,           // RA, Z, RCode
				0, 1, 0, 2, 0, 0, 0, 0, // QDCount, ANCount, NSCount, ARCount
				// Question, offset 12
				3, 'f', 'o', 'o', 2, 'i', 'o', 0,
				0, 1, 0, 1, // Type, Class
				// Answer 1
				0xC0, 12, 0, 1, 0, 1, // Name, Type, Class
				0, 0, 0, 60, 0, 4, // TTL, RDLength
				8, 8, 8, 8, // RData
				// Answer 2
				0xC0, 12, 0, 1, 0, 1, // Name, Type, Class
				0, 0, 0, 30, 0, 4, // TTL, RDLength
				8, 8, 4, 4, // RData
			},
			DNSMessage{
				Header: DNSHeader{ID: 1234, QR: true, RD: true, RA: true, QDCount: 1, ANCount: 2},
				Questions: []DNSQuestion{
					{Name: []string{"foo", "io"}, Type: 1, Class: 1},
				},
				Answers: []DNSAnswer{
					{
						Question: DNSQuestion{Name: []string{"foo", "io"}, Type: 1, Class: 1},
						TTL:      60,
						RData:    []byte{8, 8, 8, 8},
					},
					{
						Question: DNSQuestion{Name: []string{"foo", "io"}, Type: 1, Class: 1},
						TTL:      30,
						RData:    []byte{8, 8, 4, 4},
					},
				},
			},
			false,
		},
		{
			// Hangs if the hop limit breaks.
			"two pointers aimed at each other",
			[]byte{
				0x04, 0xD2, 0, 0, // ID, flags
				0, 1, 0, 0, 0, 0, 0, 0, // QDCount, ANCount, NSCount, ARCount
				0xC0, 14, // offset 12
				0xC0, 12, // offset 14
				0, 1, 0, 1, // Type, Class
			},
			DNSMessage{},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeDNSMessage(tt.buf)
			if tt.wantErr {
				require.Error(t, err)
				return // never compare a partial result
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_decodeDNSQuery_truncated(t *testing.T) {
	valid := []byte{
		0x04, 0xD2, 0, 0, // ID, flags
		0, 1, 0, 0, 0, 0, 0, 0, // QDCount, ANCount, NSCount, ARCount
		3, 'f', 'o', 'o', 2, 'i', 'o', 0,
		0, 1, 0, 1, // Type, Class
	}
	_, err := decodeDNSMessage(valid)
	require.NoError(t, err, "the full query must decode")

	// Every proper prefix of a valid query must fail to decode.
	for i := range valid {
		// valid[:i:i] caps capacity at i, so a reslice past the prefix panics
		// instead of silently reading the bytes that follow it in valid.
		_, err := decodeDNSMessage(valid[:i:i])
		assert.Errorf(t, err, "decodeDNSQuery(valid[:%d])", i)
	}
}
