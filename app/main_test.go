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

func TestMain(m *testing.M) {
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

	// e38: if a `just run` server already holds 2053, this one fails to bind,
	// prints an error and exits 0 (checked), and every case silently talks to
	// the stale process instead. How could TestMain notice its own server died?
	// Look at what exit code main uses on failure, and at server.Wait.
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

func TestServer(t *testing.T) {
	cases := []struct {
		name    string
		request []byte
		want    []byte
	}{
		// e38: these still expect an empty reply (the stage 1 behaviour). The
		// current stage spells out the exact header the server must send back,
		// so that's a case you can write straight from the spec. Nothing in here
		// checks the new stage yet.
		{"foo", []byte{0x00, 0x01}, []byte{}},
		{"fizzbuzz", []byte{0x00, 0x02}, []byte{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := exchange(t, tc.request)
			if !bytes.Equal(got, tc.want) {
				t.Errorf("\ngot  % x\nwant % x", got, tc.want)
			}
		})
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
