//go:build intg

package main

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForwardDnsMessage_youtube(t *testing.T) {
	req := DnsMessage{
		Header: DnsHeader{
			ID:      123,
			QR:      false,
			RD:      true,
			QDCount: 1,
		},
		Questions: []DnsQuestion{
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

	resp, err := forwardDnsMessage(req, "8.8.8.8:53")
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
