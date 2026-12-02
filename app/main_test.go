package main

import (
	"bytes"
	"testing"
)

func TestEncodeDecodeName(t *testing.T) {
	enc := encodeName("codecrafters.io")
	want := append([]byte("\x0ccodecrafters\x02io"), 0)
	if !bytes.Equal(enc, want) {
		t.Fatalf("encode: got %x, want %x", enc, want)
	}
	got, next := decodeName(enc, 0)
	if got != "codecrafters.io" || next != len(enc) {
		t.Fatalf("decode: got (%q, %d), want (%q, %d)", got, next, "codecrafters.io", len(enc))
	}
}

func TestParseAndRespondQuestion(t *testing.T) {
	req := Message{
		Header:    Header{ID: 0x1234, Flags: 0x0100},
		Questions: []Question{{Name: "example.com", Type: 1, Class: 1}},
	}.Bytes()
	resp := handlePacket(req)

	h := parseHeader(resp)
	if h.ID != 0x1234 || h.Flags != 0x8100 || h.QDCount != 1 || h.ANCount != 1 {
		t.Fatalf("unexpected header: %+v", h)
	}
	qs, off := parseQuestions(resp, h.QDCount)
	if len(qs) != 1 || qs[0].Name != "example.com" || qs[0].Type != 1 || qs[0].Class != 1 {
		t.Fatalf("unexpected questions: %+v", qs)
	}
	ansName, _ := decodeName(resp, off)
	if ansName != "example.com" {
		t.Fatalf("unexpected answer name: %q", ansName)
	}
}

func TestResponseFlagsOpcode(t *testing.T) {
	if got := responseFlags(2 << 11); got != 0x9004 {
		t.Fatalf("got %04x, want 9004", got)
	}
}
