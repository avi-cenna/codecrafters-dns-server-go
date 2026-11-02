package main_test

import (
	"bytes"
	"errors"
	"log"
	"net"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// TODO: n2 something got messsed up where a server stray was left running. why? need
// to make sure this doesn't happen again
func TestMain(m *testing.M) {
	// Fail fast if something (e.g. a `just run` server) already holds 2053.
	// Otherwise our server can't bind and every case talks to the stale one.
	probe, err := net.ListenPacket("udp", "127.0.0.1:2053")
	if err != nil {
		log.Fatalf("port 2053 is busy, is another server running? %s", err)
	}
	probe.Close()

	tempDir, err := os.MkdirTemp("", "dns")
	if err != nil {
		log.Fatalf("Temp dir: %s", err)
	}
	bin := tempDir + "/dns-server"
	buildCmd := exec.Command("go", "build", "-o", bin, ".")
	out, err := buildCmd.CombinedOutput()
	if err != nil {
		log.Fatalf("go build failed: %s\n%s", err, out)
	}

	server := exec.Command(bin)
	server.Stdout = os.Stdout
	server.Stderr = os.Stderr
	err = server.Start()
	if err != nil {
		log.Fatalf("Server failed to start: %s", err)
	}
	code := m.Run()
	err = server.Process.Kill()
	if err != nil {
		log.Fatalf("Failed to kill server process: %s", err)
	}
	// Wait reaps the killed process. Its error is always "signal: killed" here,
	// so ignore it.
	_ = server.Wait()

	os.RemoveAll(tempDir)
	os.Exit(code)
}

func TestSmoke(t *testing.T) {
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
	defer conn.Close()
	for range 20 {
		conn.Write(request)
		conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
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
