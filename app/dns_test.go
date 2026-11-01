package main

import (
	"reflect"
	"testing"
)

func Test_foo(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{", ", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := foo(); got != tt.want {
				t.Errorf("foo() = %v, want %v", got, tt.want)
			}
		})
	}
}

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
			if got := encodeDnsHeader(tt.h); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("encodeDnsHeader() = %v, want %v", got, tt.want)
			}
		})
	}
}
