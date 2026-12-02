package main

import (
	"bytes"
	"testing"
)

func TestEncodeName(t *testing.T) {
	got := encodeName("codecrafters.io")
	want := append([]byte("\x0ccodecrafters\x02io"), 0)
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestParseAndRespondHeader(t *testing.T) {
	// Standard query: ID=0x1234, OPCODE=0, RD=1 (0x0100)
	req := Header{ID: 0x1234, Flags: 0x0100, QDCount: 1}.Bytes()
	resp := parseHeader(handlePacket(req))
	if resp.ID != 0x1234 || resp.Flags != 0x8100 || resp.QDCount != 1 || resp.ANCount != 1 {
		t.Fatalf("unexpected resp header: %+v", resp)
	}

	// Non-standard OPCODE=2, RD=0 -> QR=1, OPCODE=2, RCODE=4 (0x9004)
	req2 := Header{ID: 0xabcd, Flags: 2 << 11, QDCount: 1}.Bytes()
	resp2 := parseHeader(handlePacket(req2))
	if resp2.ID != 0xabcd || resp2.Flags != 0x9004 {
		t.Fatalf("unexpected resp2 header: %+v", resp2)
	}
}
