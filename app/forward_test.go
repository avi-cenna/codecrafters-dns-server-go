//go:build intg

package main

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForwardDNSMessage_youtube(t *testing.T) {
	req := DNSMessage{
		Header: DNSHeader{
			ID:      123,
			QR:      false,
			RD:      true,
			QDCount: 1,
		},
		Questions: []DNSQuestion{
			{
				Name:  []string{"github", "com"},
				Type:  1, // type A
				Class: 1, // class IN
			},
			{
				Name:  []string{"youtube", "com"},
				Type:  1, // type A
				Class: 1, // class IN
			},
		},
	}

	resp, err := forwardDNSMessage(req, "8.8.8.8:53")
	require.NoError(t, err)
	t.Logf("resp = %+v", resp)

	assert.Equal(t, req.Header.ID, resp.Header.ID)
	assert.Equal(t, true, resp.Header.QR)
	assert.Equal(t, 0, int(resp.Header.RCode))
	require.GreaterOrEqual(t, len(resp.Answers), 2)
	for _, ans := range resp.Answers {
		assert.Len(t, ans.RData, 4)
		t.Logf("Received response IP address = %s", net.IP(ans.RData).String())
	}
}
