package main

import (
	"reflect"
	"testing"
)

func Test_encodeDnsHeader(t *testing.T) {
	tests := []struct {
		name string
		h    DnsHeader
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
			if got := encodeDnsHeader(tt.h, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_encodeDnsQuestion(t *testing.T) {
	tests := []struct {
		name string
		h    DnsQuestion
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
			if got := encodeDnsQuestion(tt.h, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
			}
		})
	}
}
