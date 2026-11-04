//go:build blackbox

package main_test

import (
	"bytes"
	"errors"
	"net"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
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
	if err != nil {
		t.Fatalf("port 2053 is busy, is another server running? %s", err)
	}
	if err := probe.Close(); err != nil {
		t.Fatalf("Failed to close port probe: %s", err)
	}

	// t.TempDir is removed by its own cleanup, which runs after ours (LIFO).
	bin := t.TempDir() + "/dns-server"
	out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %s\n%s", err, out)
	}

	server := exec.Command(bin)
	server.Stdout = os.Stdout
	server.Stderr = os.Stderr
	if err := server.Start(); err != nil {
		t.Fatalf("Server failed to start: %s", err)
	}
	t.Cleanup(func() {
		if err := server.Process.Kill(); err != nil {
			t.Errorf("Failed to kill server process: %s", err)
		}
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
	gotHdr := got[:12]
	if !bytes.Equal(gotHdr, wantHdr) {
		t.Errorf("\ngot  % x\nwant % x", gotHdr, wantHdr)
	}
	if len(got) <= 12 {
		t.Error("expected more than 12 bytes in response", got, wantHdr)
	}
}

func exchange(t *testing.T, request []byte) []byte {
	t.Helper() // failures report the caller's line, not a line in here
	conn, err := net.Dial("udp", "127.0.0.1:2053")
	if err != nil {
		t.Fatalf("Error connecting to server: %v", err)
	}
	// A UDP close has nothing useful to report, so its error is ignored.
	defer func() { _ = conn.Close() }()
	for range 20 {
		// While the server is still starting, the kernel answers with ICMP
		// "port unreachable", which surfaces as ECONNREFUSED on the next
		// Write or Read. Retry on it either way.
		_, err := conn.Write(request)
		if errors.Is(err, syscall.ECONNREFUSED) {
			continue
		} else if err != nil {
			t.Fatalf("Error writing to server: %v", err)
		}
		err = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		if err != nil {
			t.Fatalf("Error setting read deadline: %v", err)
		}
		buf := make([]byte, 512)
		n, err := conn.Read(buf)
		if err == nil {
			return buf[:n]
		} else if errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, syscall.ECONNREFUSED) {
			continue
		} else {
			t.Fatalf("Error reading from server: %v", err)
		}
	}
	t.Fatalf("Server didn't answer")
	return nil
}
