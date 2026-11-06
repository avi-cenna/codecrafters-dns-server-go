//go:build blackbox

package main_test

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startServer builds and launches the server for the duration of one test.
// The kill lives in t.Cleanup because cleanups run even when the test panics,
// unlike code after m.Run() in TestMain, which a panic skips (orphaning the
// server on port 2053).
func startServer(t *testing.T) {
	t.Helper()
	// Fail fast if something (e.g. a `just run` server) already holds 2053.
	// Otherwise our server can't bind and every case talks to the stale one.
	probe, err := net.ListenPacket("udp", "127.0.0.1:2053")
	require.NoError(t, err, "port 2053 is busy, is another server running?")
	require.NoError(t, probe.Close(), "Failed to close port probe")

	// t.TempDir is removed by its own cleanup, which runs after ours (LIFO).
	bin := t.TempDir() + "/dns-server"
	out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput()
	require.NoError(t, err, "go build failed:\n%s", out)

	server := exec.Command(bin)
	server.Stdout = os.Stdout
	server.Stderr = os.Stderr
	require.NoError(t, server.Start(), "Server failed to start")
	t.Cleanup(func() {
		assert.NoError(t, server.Process.Kill(), "Failed to kill server process")
		// Wait reaps the killed process. Its error is always "signal: killed"
		// here, so ignore it.
		_ = server.Wait()
	})
}

func TestSmoke(t *testing.T) {
	startServer(t)
	// e38: QDCount=1 but no question bytes follow, so decoding fails. Append a
	// real question (like the commented-out one below).
	req := []byte{
		0x03, 0xA1, // ID
		0b0_0000_0_0_0,         // QR, Opcode, AA, TC, RD
		0b0_000_0000,           // RA, Z, RCode
		0, 1, 0, 0, 0, 0, 0, 0, // QDCount, ANCount, NSCount, ARCount
	}
	wantHdr := []byte{
		0x03, 0xA1, // ID
		0b1_0000_0_0_0,         // QR, Opcode, AA, TC, RD
		0b0_000_0000,           // RA, Z, RCode
		0, 1, 0, 1, 0, 0, 0, 0, // QDCount, ANCount, NSCount, ARCount
	}
	//[]byte{
	//Question
	//12, 'c', 'o', 'd', 'e', 'c', 'r', 'a', 'f', 't', 'e', 'r', 's', // Label
	//2, 'i', 'o', // Label
	//0x00,       // Null term
	//0, 1, 0, 1, // Type, Class
	//Answer
	//12, 'c', 'o', 'd', 'e', 'c', 'r', 'a', 'f', 't', 'e', 'r', 's', // Label
	//2, 'i', 'o', // Label
	//0x00,       // Null term
	//0, 1, 0, 1, // Type, Class
	//0, 0, 0, 60, 0, 4, // TTL, RDLength
	//0x08, 0x08, 0x08, 0x08, // RData
	//},
	//},
	//}
	got := exchange(t, req)
	// Length first: got[:12] panics on a shorter reply.
	require.Greater(t, len(got), 12, "expected more than 12 bytes in response")
	assert.Equal(t, wantHdr, got[:12])
}

func exchange(t *testing.T, request []byte) []byte {
	t.Helper() // failures report the caller's line, not a line in here
	conn, err := net.Dial("udp", "127.0.0.1:2053")
	require.NoError(t, err, "Error connecting to server")
	// A UDP close has nothing useful to report, so its error is ignored.
	defer func() { _ = conn.Close() }()
	for range 20 {
		// While the server is still starting, the kernel answers with ICMP
		// "port unreachable", which surfaces as ECONNREFUSED on the next
		// Write or Read. Retry on it either way.
		_, err := conn.Write(request)
		if errors.Is(err, syscall.ECONNREFUSED) {
			continue
		}
		require.NoError(t, err, "Error writing to server")
		err = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		require.NoError(t, err, "Error setting read deadline")
		buf := make([]byte, 512)
		n, err := conn.Read(buf)
		if errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, syscall.ECONNREFUSED) {
			continue
		}
		require.NoError(t, err, "Error reading from server")
		return buf[:n]
	}
	require.FailNow(t, "Server didn't answer")
	return nil // unreachable, but the compiler can't tell FailNow never returns
}
