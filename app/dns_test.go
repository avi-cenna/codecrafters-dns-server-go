package main

import (
	"reflect"
	"testing"
)

func Test_encodeDnsHeader(t *testing.T) {
	tests := []struct {
		name string
		hdr  DnsHeader
		want []byte
	}{
		{"DnsHeader #1", DnsHeader{
			ID:      1234,
			QR:      false,
			Opcode:  3,
			AA:      false,
			TC:      false,
			RD:      true,
			RA:      false,
			Z:       2,
			RCode:   3,
			QDCount: 0,
			ANCount: 1,
			NSCount: 0,
			ARCount: 1,
		}, []byte{
			0x04, 0xD2, // ID
			0b0_0011_0_0_1,         // QR, Opcode, AA, TC, RD
			0b0_010_0011,           // RA, Z, RCode
			0, 0, 0, 1, 0, 0, 0, 1, // QDCount, et al.
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := encodeDnsHeader(tt.hdr, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_encodeDnsQuestion(t *testing.T) {
	tests := []struct {
		name string
		q    DnsQuestion
		want []byte
	}{
		{"DnsQuestion #1", DnsQuestion{
			Name:  []string{"google", "com"},
			Type:  1,
			Class: 1,
		}, []byte{
			0x06, 'g', 'o', 'o', 'g', 'l', 'e', // Label
			0x03, 'c', 'o', 'm', // Label
			0x00,       // Null term
			0, 1, 0, 1, // Type, Class
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := encodeDnsQuestion(tt.q, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_encodeDnsAnswer(t *testing.T) {
	tests := []struct {
		name string
		ans  DnsAnswer
		want []byte
	}{
		{"DnsAnswer #1", DnsAnswer{
			Question: DnsQuestion{
				Name:  []string{"google", "com"},
				Type:  1,
				Class: 1,
			},
			TTL:      60,
			RDLength: 4,
			RData:    []byte{0x08, 0x08, 0x08, 0x08},
		}, []byte{
			0x06, 'g', 'o', 'o', 'g', 'l', 'e', // Label
			0x03, 'c', 'o', 'm', // Label
			0x00,       // Null term
			0, 1, 0, 1, // Type, Class
			0, 0, 0, 60, 0, 4, // TTL, RDLength
			0x08, 0x08, 0x08, 0x08, // RData
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := encodeDnsAnswer(tt.ans, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_decodeDnsHeader(t *testing.T) {
	tests := []struct {
		name    string
		args    []byte
		want    DnsHeader
		wantErr bool
	}{
		{"DnsHeader #1",
			[]byte{
				0x04, 0xD2, // ID
				0b0_0011_0_0_1,         // QR, Opcode, AA, TC, RD
				0b0_010_0011,           // RA, Z, RCode
				0, 0, 0, 1, 0, 0, 0, 1, // QDCount, et al.
			},
			DnsHeader{
				ID:      1234,
				QR:      false,
				Opcode:  3,
				RD:      true,
				Z:       2,
				RCode:   3,
				ANCount: 1,
				ARCount: 1,
			},
			false,
		},
		{"DnsHeader #2 - malformed",
			[]byte{
				0x04, 0xD2, // ID
			},
			DnsHeader{},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeDnsHeader(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("decodeDnsHeader() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("decodeDnsHeader()\ngot = %v,\nwant %v", got, tt.want)
			}
		})
	}
}

func Test_decodeDnsQuestion(t *testing.T) {
	tests := []struct {
		name    string
		buf     []byte
		want    DnsQuestion
		wantErr bool
	}{
		{
			"DNS Question #1",
			[]byte{
				0x03, 'f', 'o', 'o', // Label
				0x02, 'i', 'o', // Label
				0x00,       // Null term
				0, 1, 0, 1, // Type, Class
			},
			DnsQuestion{
				Name:  []string{"foo", "io"},
				Type:  1,
				Class: 1,
			},
			false,
		},
		{
			"DNS Question #2 - malformed",
			[]byte{
				0x03, 'f', 'o', 'o', // Label
				0x02, 'i', 'o', // Label
			},
			DnsQuestion{},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeDnsQuestion(tt.buf)
			if (err != nil) != tt.wantErr {
				t.Errorf("decodeDnsQuestion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("decodeDnsQuestion() got = %v, want %v", got, tt.want)
			}
		})
	}
}
