package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_buildPlaceholderResponse(t *testing.T) {
	tests := []struct {
		name      string
		opcode    uint8
		wantRCode uint8
	}{
		{"standard query", 0, 0},
		{"other opcodes are not implemented", 2, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			foo := DNSQuestion{Name: []string{"foo", "io"}, Type: 1, Class: 1}
			bar := DNSQuestion{Name: []string{"bar", "io"}, Type: 1, Class: 1}
			resp := buildPlaceholderResponse(DNSMessage{
				Header:    DNSHeader{ID: 1234, Opcode: tt.opcode, RD: true, QDCount: 2},
				Questions: []DNSQuestion{foo, bar},
			})

			assert.Equal(t, uint16(1234), resp.Header.ID)
			assert.True(t, resp.Header.QR)
			assert.Equal(t, tt.opcode, resp.Header.Opcode)
			assert.True(t, resp.Header.RD)
			assert.Equal(t, tt.wantRCode, resp.Header.RCode)
			assert.Equal(t, []DNSQuestion{foo, bar}, resp.Questions)
			require.Len(t, resp.Answers, 2)
			assert.Equal(t, foo, resp.Answers[0].Question)
			assert.Equal(t, bar, resp.Answers[1].Question)
		})
	}
}

// The upstream resolver only takes one question per packet, so a two-question
// query is split, and the replies are merged back into one message.
func Test_splitAndMergeMessages(t *testing.T) {
	foo := DNSQuestion{Name: []string{"foo", "io"}, Type: 1, Class: 1}
	bar := DNSQuestion{Name: []string{"bar", "io"}, Type: 1, Class: 1}

	split := splitMessage(DNSMessage{
		Header:    DNSHeader{ID: 1234, RD: true, QDCount: 2},
		Questions: []DNSQuestion{foo, bar},
	})
	require.Len(t, split, 2)
	assert.Equal(t, []DNSQuestion{foo}, split[0].Questions)
	assert.Equal(t, []DNSQuestion{bar}, split[1].Questions)

	fooAns := DNSAnswer{Question: foo, TTL: 60, RData: []byte{8, 8, 8, 8}}
	barAns := DNSAnswer{Question: bar, TTL: 60, RData: []byte{8, 8, 4, 4}}
	hdr := DNSHeader{ID: 1234, QR: true, RD: true, QDCount: 1, ANCount: 1}
	merged := mergeMessages([]DNSMessage{
		{Header: hdr, Questions: []DNSQuestion{foo}, Answers: []DNSAnswer{fooAns}},
		{Header: hdr, Questions: []DNSQuestion{bar}, Answers: []DNSAnswer{barAns}},
	})
	assert.Equal(t, uint16(1234), merged.Header.ID)
	assert.Equal(t, []DNSQuestion{foo, bar}, merged.Questions)
	assert.Equal(t, []DNSAnswer{fooAns, barAns}, merged.Answers)
}
