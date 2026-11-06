// Learning tests: small runnable explorations of APIs
// Run: go test -v -count=1 ./learning
package learning

import (
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A 2-bit code: one of four values. Go has no enum keyword; the idiom is a
// named integer type plus iota constants (iota counts 0, 1, 2, ... in a const
// block).
type Code uint8

const (
	CodeA Code = iota // 0b00
	CodeB             // 0b01
	CodeC             // 0b10
	CodeD             // 0b11
)

// Pack a 2-bit code and a 6-bit number (0..63) into one byte:
//
//	bit:  7 6 5 4 3 2 1 0
//	      c c v v v v v v
func TestExplorePackCodeAndU6(t *testing.T) {
	code := CodeC
	var v uint8 = 42 // 0b10_1010, must fit in 6 bits

	// Mask each field to its width before combining, so an out-of-range value
	// can't spill into the neighbouring field.
	// Go precedence: << >> & share one level, above | and ==, so this reads
	// (code&0b11)<<6 | (v & 0b11_1111) with no extra parens. C differs here.
	packed := uint8(code&0b11)<<6 | v&0b11_1111
	fmt.Printf("packed = %08b (0x%02x)\n", packed, packed)

	// Unpack: shift the field down to bit 0, then mask to its width. The top
	// field needs no mask: >> 6 drops the low bits and fills zeros from the
	// left (unsigned types always zero-fill).
	gotCode := Code(packed >> 6)
	gotV := packed & 0b11_1111
	fmt.Printf("code=%d v=%d\n", gotCode, gotV)

	// assert.Equal compares types too: an untyped 42 becomes int, which never
	// equals a uint8, so the expected values are converted explicitly.
	assert.Equal(t, uint8(0b10_101010), packed)
	assert.Equal(t, CodeC, gotCode)
	assert.Equal(t, uint8(42), gotV)
}

// A field in the middle of a byte: the same shift-and-mask, with a nonzero offset.
// Here a 3-bit value sits at bits 6..4.
func TestExploreMidByteField(t *testing.T) {
	var v uint8 = 0b101
	packed := (v & 0b111) << 4 // mask to width, then shift into place
	fmt.Printf("packed = %08b\n", packed)

	got := packed >> 4 & 0b111 // shift down, then mask to width
	assert.Equal(t, uint8(0b0101_0000), packed)
	assert.Equal(t, v, got)
}

// Multi-byte integers: byte order matters once a value spans more than one byte.
func TestExploreByteOrder(t *testing.T) {
	var id uint16 = 1234 // 0x04d2

	big := make([]byte, 2)
	binary.BigEndian.PutUint16(big, id)
	little := make([]byte, 2)
	binary.LittleEndian.PutUint16(little, id)
	fmt.Printf("big-endian:    % x\n", big)    // 04 d2: most significant first
	fmt.Printf("little-endian: % x\n", little) // d2 04

	// Reading bytes back into a number: same idea, in reverse.
	fmt.Println("decoded:", binary.BigEndian.Uint16([]byte{0x04, 0xd2}))

	// Since Go 1.19 there's an append form, handy when building a packet:
	pkt := binary.BigEndian.AppendUint16(nil, id)
	fmt.Printf("appended:      % x\n", pkt)

	assert.Equal(t, []byte{0x04, 0xd2}, big)
}

// Command-line flags with the std flag package. In main you'd declare the flag on
// the global set and call flag.Parse(), which reads os.Args[1:]:
//
//	resolver := flag.String("resolver", "", "upstream DNS server, ip:port")
//	flag.Parse()
//
// A test can't use the global set (go test owns it and has already parsed
// its own -test.* flags), so build a private FlagSet and hand it the args.
func TestExploreFlags(t *testing.T) {
	for _, args := range [][]string{
		{"--resolver", "8.8.8.8:53"},
		{"-resolver=8.8.8.8:53"}, // one or two dashes, space or '=': all the same
		{},                       // flag absent: you get the default
	} {
		fs := flag.NewFlagSet("dns-server", flag.ContinueOnError)
		// String returns a *string that Parse fills in later.
		resolver := fs.String("resolver", "", "upstream DNS server, ip:port")
		require.NoError(t, fs.Parse(args), "Parse(%q)", args)
		fmt.Printf("args=%q -> resolver=%q, leftover=%q\n", args, *resolver, fs.Args())
	}

	// An unknown flag is an error. With ContinueOnError Parse returns it; the
	// global set uses ExitOnError, so the program prints usage and exits 2.
	fs := flag.NewFlagSet("dns-server", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // silence the usage text Parse prints on error
	assert.Error(t, fs.Parse([]string{"--nope"}), "want an error for an unknown flag")
}
