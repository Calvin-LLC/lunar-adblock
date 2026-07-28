package cdp

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestParseWSURL(t *testing.T) {
	host, path, err := parseWSURL("ws://127.0.0.1:9222/devtools/page/one?x=1")
	if err != nil {
		t.Fatal(err)
	}
	if host != "127.0.0.1:9222" || path != "/devtools/page/one?x=1" {
		t.Fatalf("got host=%q path=%q", host, path)
	}

	for _, value := range []string{"", "http://127.0.0.1/ws", "ws://127.0.0.1"} {
		if _, _, err := parseWSURL(value); err == nil {
			t.Fatalf("parseWSURL(%q) succeeded", value)
		}
	}
}

func TestReadServerFrame_handlesPartialAndExtendedFrames(t *testing.T) {
	for _, payload := range [][]byte{bytes.Repeat([]byte("a"), 125), bytes.Repeat([]byte("b"), 126), bytes.Repeat([]byte("c"), 65536)} {
		frame := serverFrame(payload)
		for split := 0; split < len(frame); split++ {
			if _, consumed, err := readServerFrame(frame[:split]); err != nil || consumed != 0 {
				t.Fatalf("partial frame split %d: payload=%d consumed=%d err=%v", split, len(payload), consumed, err)
			}
		}
		got, consumed, err := readServerFrame(frame)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, payload) || consumed != len(frame) {
			t.Fatalf("decoded frame payload=%d consumed=%d want=%d", len(got), consumed, len(frame))
		}
	}
}

func TestReadServerFrame_rejectsUnsupportedFrames(t *testing.T) {
	for _, firstByte := range []byte{0x01, 0x89, 0x88} {
		if _, _, err := readServerFrame([]byte{firstByte, 0}); err == nil {
			t.Fatalf("opcode/frame 0x%x was accepted", firstByte)
		}
	}
}

func serverFrame(payload []byte) []byte {
	var header []byte
	switch {
	case len(payload) < 126:
		header = []byte{0x81, byte(len(payload))}
	case len(payload) < 65536:
		header = []byte{0x81, 126, 0, 0}
		binary.BigEndian.PutUint16(header[2:], uint16(len(payload)))
	default:
		header = make([]byte, 10)
		header[0] = 0x81
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:], uint64(len(payload)))
	}
	return append(header, payload...)
}
