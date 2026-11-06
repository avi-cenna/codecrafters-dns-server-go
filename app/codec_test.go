package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_encodeDnsMessage(t *testing.T) {
	tests := []struct {
		name string
		msg  DnsMessage
		want []byte
	}{
		{
			"temp",
			DnsMessage{
				Header: DnsHeader{
					ID:      1234,
					QR:      false,
					Opcode:  3,
					RD:      true,
					Z:       2,
					RCode:   3,
					QDCount: 1,
					ANCount: 1,
					NSCount: 2,
					ARCount: 3,
				},
				Questions: []DnsQuestion{{
					Name:  []string{"foo", "io"},
					Type:  1,
					Class: 1,
				}},
				Answers: []DnsAnswer{{
					Question: DnsQuestion{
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
				0, 1, 0, 1, 0, 2, 0, 3, // QDCount, ANCount, NSCount, ARCount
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
			got := encodeDnsMessage(tt.msg)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_decodeDnsQuery(t *testing.T) {
	tests := []struct {
		name    string
		buf     []byte
		want    DnsMessage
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
			DnsMessage{
				Header: DnsHeader{
					ID:      1234,
					QR:      false,
					Opcode:  1,
					QDCount: 2,
				},
				Questions: []DnsQuestion{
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
		// e38: add a pointer-chain case (no error). QDCount=3; question 3's
		// pointer lands on question 2's name, which has its own pointer:
		//   header:    0x04, 0xD2, 0, 0, 0, 3, 0, 0, 0, 0, 0, 0
		//   offset 12: 3, 'c', 'o', 'm', 0, 0, 1, 0, 1
		//   offset 21: 3, 'f', 'o', 'o', 0xC0, 0x0C, 0, 1, 0, 1
		//   offset 31: 3, 'b', 'a', 'r', 0xC0, 0x15, 0, 5, 0, 1
		// Question 3 is bar.foo.com, Type=5, Class=1. Resuming after the last
		// pointer instead of the first would give Type=1 (byte 27, not 37).
		// e38: add a pointer-cycle case (want an error). Two pointers aim at
		// each other:
		//   header:    0x04, 0xD2, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
		//   offset 12: 0xC0, 0x0E
		//   offset 14: 0xC0, 0x0C
		// Without the hop limit this hangs, so run it with go test -timeout 5s.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeDnsMessage(tt.buf)
			if tt.wantErr {
				require.Error(t, err)
				return // never compare a partial result
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_decodeDnsQuery_truncated(t *testing.T) {
	// e38: fill in a complete, valid one-question query.
	valid := []byte{}
	if len(valid) == 0 {
		t.Skip("Test_decodeDnsQuery_truncated: valid is empty, fill it in")
	}
	// Every proper prefix of a valid query must fail to decode.
	for i := range valid {
		// valid[:i:i] caps capacity at i, so a reslice past the prefix panics
		// instead of silently reading the bytes that follow it in valid.
		_, err := decodeDnsMessage(valid[:i:i])
		assert.Errorf(t, err, "decodeDnsQuery(valid[:%d])", i)
	}
}

// e38: old tests, kept only as a source of byte slices. Delete this block once
// the cases are copied into the tables above.
// func Test_encodeDnsHeader(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		hdr  DnsHeader
// 		want []byte
// 	}{
// 		{"DnsHeader #1", DnsHeader{
// 			ID:      1234,
// 			QR:      false,
// 			Opcode:  3,
// 			AA:      false,
// 			TC:      false,
// 			RD:      true,
// 			RA:      false,
// 			Z:       2,
// 			RCode:   3,
// 			QDCount: 0,
// 			ANCount: 1,
// 			NSCount: 0,
// 			ARCount: 1,
// 		}, []byte{
// 			0x04, 0xD2, // ID
// 			0b0_0011_0_0_1,         // QR, Opcode, AA, TC, RD
// 			0b0_010_0011,           // RA, Z, RCode
// 			0, 0, 0, 1, 0, 0, 0, 1, // QDCount, et al.
// 		}},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := encodeDnsHeader(tt.hdr, nil); !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }
//
// func Test_encodeDnsQuestion(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		q    DnsQuestion
// 		want []byte
// 	}{
// 		{"DnsQuestion #1", DnsQuestion{
// 			Name:  []string{"google", "com"},
// 			Type:  1,
// 			Class: 1,
// 		}, []byte{
// 			0x06, 'g', 'o', 'o', 'g', 'l', 'e', // Label
// 			0x03, 'c', 'o', 'm', // Label
// 			0x00,       // Null term
// 			0, 1, 0, 1, // Type, Class
// 		}},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := encodeDnsQuestion(tt.q, nil); !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }
//
// func Test_encodeDnsAnswer(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		ans  DnsAnswer
// 		want []byte
// 	}{
// 		{"DnsAnswer #1", DnsAnswer{
// 			Question: DnsQuestion{
// 				Name:  []string{"google", "com"},
// 				Type:  1,
// 				Class: 1,
// 			},
// 			TTL:      60,
// 			RDLength: 4,
// 			RData:    []byte{0x08, 0x08, 0x08, 0x08},
// 		}, []byte{
// 			0x06, 'g', 'o', 'o', 'g', 'l', 'e', // Label
// 			0x03, 'c', 'o', 'm', // Label
// 			0x00,       // Null term
// 			0, 1, 0, 1, // Type, Class
// 			0, 0, 0, 60, 0, 4, // TTL, RDLength
// 			0x08, 0x08, 0x08, 0x08, // RData
// 		}},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := encodeDnsAnswer(tt.ans, nil); !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }
//
// func Test_decodeDnsHeader(t *testing.T) {
// 	tests := []struct {
// 		name    string
// 		msg     []byte
// 		want    DnsHeader
// 		wantErr bool
// 	}{
// 		{"DnsHeader #1",
// 			false,
// 		},
// 		{"DnsHeader #2 - malformed",
// 			[]byte{
// 				0x04, 0xD2, // ID
// 			},
// 			DnsHeader{},
// 			true,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			reader := DnsReader{msg: tt.msg}
// 			got := reader.header()
// 			if reader.bad != tt.wantErr {
// 				t.Errorf("decodeDnsHeader() error = %v, wantErr %v", reader.bad, tt.wantErr)
// 				return
// 			}
// 			if !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("decodeDnsHeader()\ngot = %v,\nwant %v", got, tt.want)
// 			}
// 		})
// 	}
// }
//
// func Test_decodeDnsQuestion(t *testing.T) {
// 	tests := []struct {
// 		name    string
// 		buf     []byte
// 		want    DnsQuestion
// 		wantErr bool
// 	}{
// 		{
// 			"DNS Question #1",
// 			false,
// 		},
// 		{
// 			"DNS Question #2 - malformed",
// 			[]byte{
// 				0x03, 'f', 'o', 'o', // Label
// 				0x02, 'i', 'o', // Label
// 			},
// 			DnsQuestion{},
// 			true,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got, err := decodeDnsQuestion(tt.buf)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("decodeDnsQuestion() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			if !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("decodeDnsQuestion() got = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }
